package database_test

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/Magdalenagomezf/FlotaGuilhebe/backend/internal/database"
	"github.com/Magdalenagomezf/FlotaGuilhebe/backend/internal/db"
)

// freshDatabase creates an empty database on the server pointed to by
// TEST_DATABASE_URL and returns its connection string. It is dropped when the test ends.
func freshDatabase(t *testing.T) string {
	t.Helper()
	if testing.Short() {
		t.Skip("integration test skipped in -short mode")
	}
	adminURL := os.Getenv("TEST_DATABASE_URL")
	if adminURL == "" {
		t.Skip("TEST_DATABASE_URL not set; see README to run integration tests")
	}

	ctx := context.Background()
	admin, err := pgx.Connect(ctx, adminURL)
	if err != nil {
		t.Fatalf("connect admin: %v", err)
	}
	t.Cleanup(func() { admin.Close(context.Background()) })

	name := fmt.Sprintf("flota_test_%d", time.Now().UnixNano())
	if _, err := admin.Exec(ctx, "CREATE DATABASE "+name); err != nil {
		t.Fatalf("create database: %v", err)
	}
	t.Cleanup(func() {
		_, _ = admin.Exec(context.Background(), "DROP DATABASE IF EXISTS "+name+" WITH (FORCE)")
	})

	u, err := url.Parse(adminURL)
	if err != nil {
		t.Fatalf("parse TEST_DATABASE_URL: %v", err)
	}
	u.Path = "/" + name
	return u.String()
}

func TestMigrateCreatesInitialTables(t *testing.T) {
	dsn := freshDatabase(t)
	ctx := context.Background()

	if err := database.Migrate(ctx, dsn); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	// Running it again on an up-to-date database must be a no-op.
	if err := database.Migrate(ctx, dsn); err != nil {
		t.Fatalf("second Migrate: %v", err)
	}

	conn := connect(t, dsn)
	for _, table := range []string{"configuracion", "sesion", "camion", "chofer"} {
		var exists bool
		err := conn.QueryRow(ctx,
			"SELECT EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = $1)", table,
		).Scan(&exists)
		if err != nil || !exists {
			t.Errorf("table %q missing (err=%v)", table, err)
		}
	}

	var nonUTC int
	err := conn.QueryRow(ctx, `
		SELECT count(*) FROM information_schema.columns
		WHERE table_schema = 'public'
		  AND column_name IN ('creado_en', 'actualizado_en', 'expira_en')
		  AND data_type <> 'timestamp with time zone'`).Scan(&nonUTC)
	if err != nil {
		t.Fatalf("query column types: %v", err)
	}
	if nonUTC != 0 {
		t.Errorf("%d timestamp columns are not timestamptz", nonUTC)
	}
}

func TestQueriesAndConstraints(t *testing.T) {
	dsn := freshDatabase(t)
	ctx := context.Background()
	if err := database.Migrate(ctx, dsn); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	conn := connect(t, dsn)
	q := db.New(conn)

	tel := "3834000000"
	chofer, err := q.CreateChofer(ctx, db.CreateChoferParams{Nombre: "Juan", Telefono: &tel})
	if err != nil {
		t.Fatalf("CreateChofer: %v", err)
	}

	created, err := q.CreateCamion(ctx, db.CreateCamionParams{
		Patente:          "AB123CD",
		TieneOdometro:    true,
		ChoferHabitualID: &chofer.ID,
	})
	if err != nil {
		t.Fatalf("CreateCamion: %v", err)
	}
	got, err := q.GetCamion(ctx, created.ID)
	if err != nil {
		t.Fatalf("GetCamion: %v", err)
	}
	if got.Patente != "AB123CD" || got.Estado != "operativo" || !got.Activo {
		t.Errorf("unexpected camion: %+v", got)
	}
	if got.ChoferHabitualID == nil || *got.ChoferHabitualID != chofer.ID {
		t.Errorf("ChoferHabitualID = %v, want %v", got.ChoferHabitualID, chofer.ID)
	}

	t.Run("plate is unique regardless of case", func(t *testing.T) {
		_, err := q.CreateCamion(ctx, db.CreateCamionParams{Patente: "ab123cd"})
		assertPgCode(t, err, "23505")
	})

	t.Run("configuracion allows a single row", func(t *testing.T) {
		insert := "INSERT INTO configuracion (password_hash) VALUES ('x')"
		if _, err := conn.Exec(ctx, insert); err != nil {
			t.Fatalf("first row: %v", err)
		}
		_, err := conn.Exec(ctx, insert)
		assertPgCode(t, err, "23505")
	})

	t.Run("estado rejects unknown values", func(t *testing.T) {
		_, err := conn.Exec(ctx, "UPDATE camion SET estado = 'volando' WHERE id = $1", created.ID)
		assertPgCode(t, err, "23514")
	})

	t.Run("update refreshes actualizado_en", func(t *testing.T) {
		if _, err := conn.Exec(ctx, "UPDATE camion SET marca = 'Iveco' WHERE id = $1", created.ID); err != nil {
			t.Fatalf("update: %v", err)
		}
		after, err := q.GetCamion(ctx, created.ID)
		if err != nil {
			t.Fatalf("GetCamion: %v", err)
		}
		if !after.ActualizadoEn.After(created.ActualizadoEn) {
			t.Errorf("actualizado_en not refreshed: before %v, after %v", created.ActualizadoEn, after.ActualizadoEn)
		}
	})
}

func connect(t *testing.T, dsn string) *pgx.Conn {
	t.Helper()
	conn, err := pgx.Connect(context.Background(), dsn)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(func() { conn.Close(context.Background()) })
	return conn
}

func assertPgCode(t *testing.T, err error, code string) {
	t.Helper()
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		t.Fatalf("err = %v, want postgres error %s", err, code)
	}
	if pgErr.Code != code {
		t.Fatalf("postgres error code = %s, want %s (%s)", pgErr.Code, code, pgErr.Message)
	}
}
