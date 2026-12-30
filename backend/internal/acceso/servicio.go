// Package acceso handles the shared password and the login sessions (ADR-06).
package acceso

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"

	"github.com/Magdalenagomezf/FlotaGuilhebe/backend/internal/db"
)

// duracionSesion is how long a device stays logged in.
const duracionSesion = 180 * 24 * time.Hour

// maxPassword is the longest password bcrypt can hash, in bytes.
const maxPassword = 72

var (
	// ErrPasswordIncorrecta means the password does not match the stored one.
	ErrPasswordIncorrecta = errors.New("contraseña incorrecta")
	// ErrSinPassword means no password was ever set, so nobody could log in.
	ErrSinPassword = errors.New("no password configured: set APP_PASSWORD")
)

// Servicio checks the password and keeps the sessions in PostgreSQL.
type Servicio struct {
	pool *pgxpool.Pool
	q    *db.Queries
}

// NewServicio returns a Servicio that uses pool.
func NewServicio(pool *pgxpool.Pool) *Servicio {
	return &Servicio{pool: pool, q: db.New(pool)}
}

// ConfigurarPassword makes password the one that opens the app. It is meant to
// run on every start: an empty or unchanged password keeps what is stored, and
// a new one also closes every open session.
func (s *Servicio) ConfigurarPassword(ctx context.Context, password string) error {
	hash, err := s.q.GetPasswordHash(ctx)
	configurada := err == nil
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("read password: %w", err)
	}
	if password == "" {
		if !configurada {
			return ErrSinPassword
		}
		return nil
	}
	if len(password) > maxPassword {
		return fmt.Errorf("APP_PASSWORD is longer than %d bytes", maxPassword)
	}
	if configurada && bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil {
		return nil
	}

	nuevo, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		if err := q.SetPasswordHash(ctx, string(nuevo)); err != nil {
			return fmt.Errorf("store password: %w", err)
		}
		if err := q.DeleteAllSesiones(ctx); err != nil {
			return fmt.Errorf("close sessions: %w", err)
		}
		return nil
	})
}

// Entrar opens a session and returns its token, or ErrPasswordIncorrecta.
func (s *Servicio) Entrar(ctx context.Context, password string) (string, error) {
	// bcrypt ignores everything past its limit, so a longer password can never be right.
	if len(password) > maxPassword {
		return "", ErrPasswordIncorrecta
	}
	hash, err := s.q.GetPasswordHash(ctx)
	if err != nil {
		return "", fmt.Errorf("read password: %w", err)
	}
	err = bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
		return "", ErrPasswordIncorrecta
	}
	if err != nil {
		return "", fmt.Errorf("check password: %w", err)
	}

	if err := s.q.DeleteSesionesVencidas(ctx); err != nil {
		return "", fmt.Errorf("clean up sessions: %w", err)
	}
	token := rand.Text()
	creadas, err := s.q.CreateSesion(ctx, db.CreateSesionParams{
		TokenHash:    hashToken(token),
		ExpiraEn:     time.Now().Add(duracionSesion),
		PasswordHash: hash,
	})
	if err != nil {
		return "", fmt.Errorf("store session: %w", err)
	}
	if creadas == 0 {
		return "", ErrPasswordIncorrecta // the password changed in the meantime
	}
	return token, nil
}

// Vigente reports whether token belongs to an open, unexpired session.
func (s *Servicio) Vigente(ctx context.Context, token string) (bool, error) {
	return s.q.SesionVigente(ctx, hashToken(token))
}

// Cerrar ends the session that token belongs to.
func (s *Servicio) Cerrar(ctx context.Context, token string) error {
	return s.q.DeleteSesion(ctx, hashToken(token))
}

// hashToken returns what is stored for a token. Tokens are long and random, so
// a fast hash is enough; bcrypt is only needed for the password.
func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
