# FlotaGuilhebe

Gestión de flota de camiones para la empresa Guilhebe.

Monorepo con una API en Go (`backend/`) y una PWA en Vite + React + Tailwind (`frontend/`).

## Requisitos

- Go 1.26 o superior (si tenés una versión anterior, Go descarga la correcta solo)
- Node.js 22 o superior
- Docker con Docker Compose
- `make` (en Windows: `winget install ezwinports.make`, o usar los comandos de abajo a mano)

## Levantar el entorno local

```sh
make db          # PostgreSQL en localhost:5433 (usuario, clave y base: flota)
make migrate     # crea o actualiza las tablas
make dev-back    # API en http://localhost:8080 (aplica las migraciones al arrancar)
make dev-front   # App en http://localhost:5173 (las llamadas a /api van a la API)
```

La primera vez, instalá las dependencias del frontend con `cd frontend && npm install`.

Para comprobar que la API está viva:

```sh
curl http://localhost:8080/api/v1/salud   # {"estado":"ok"}
```

Sin `make`:

| Comando        | Equivalente                                   |
| -------------- | --------------------------------------------- |
| `make db`      | `docker compose up -d db`                     |
| `make migrate` | `cd backend && go run ./cmd/migrate up`       |
| `make migrate-down` | `cd backend && go run ./cmd/migrate down` |
| `make migrate-status` | `cd backend && go run ./cmd/migrate status` |
| `make sqlc`    | `docker run --rm -v "<ruta-al-repo>/backend:/src" -w /src sqlc/sqlc:1.31.1 generate` |
| `make dev-back`| `cd backend && go run ./cmd/server`           |
| `make dev-front`| `cd frontend && npm run dev`                 |
| `make lint`    | `docker run --rm -v "<ruta-al-repo>/backend:/app" -w /app golangci/golangci-lint:v2.16.0 golangci-lint run ./...` |
| `make test`    | `cd backend && TEST_DATABASE_URL=postgres://flota:flota@localhost:5433/postgres?sslmode=disable go test ./...` |
| `make build`   | `cd frontend && npm ci && npm run build`, copiar `frontend/dist/` a `backend/web/dist/`, luego `cd backend && go build -o bin/server ./cmd/server` |
| `make docker`  | `docker build -t flota-guilhebe .` |

## Base de datos

- Las migraciones viven en `backend/db/migrations/` (formato [goose](https://github.com/pressly/goose)) y van embebidas en el binario: no hace falta instalar goose.
- Para crear una nueva, agregá un archivo `NNNNN_descripcion.sql` con las secciones `-- +goose Up` y `-- +goose Down`.
- Las consultas viven en `backend/db/queries/`. Después de cambiarlas, corré `make sqlc`: [sqlc](https://sqlc.dev) genera el código Go en `backend/internal/db/` (no se edita a mano). Corre en Docker porque en Windows no compila fácil.
- Todas las fechas se guardan como `timestamptz` (UTC).

## Tests

`make test` corre los tests unitarios y los de integración contra la base. Los de integración crean una base temporal en el Postgres local (`make db` tiene que estar levantado) y la borran al terminar. Si `TEST_DATABASE_URL` no está definida, se saltean; con `go test -short ./...` también.

## Imagen Docker (producción)

Un solo `Dockerfile` en la raíz compila el frontend, lo embebe en el binario de Go y produce una imagen chica (~26 MB, sin shell, usuario no root).

```sh
docker build -t flota-guilhebe .
docker run -p 8080:8080 -e DATABASE_URL=postgres://usuario:clave@host:5432/base flota-guilhebe
```

Al arrancar, la app aplica las migraciones pendientes y sirve la API en `/api/v1` y la app en el resto de las rutas. Solo necesita `DATABASE_URL` (y `PORT` si el hosting lo exige).

## CI

Cada PR y cada push a `main` corren [GitHub Actions](.github/workflows/ci.yml):

- **Backend:** lint (golangci-lint), chequeo de que el código de sqlc esté regenerado y los tests de Go con un PostgreSQL de servicio.
- **Frontend:** `npm ci` y `npm run build` (incluye el chequeo de tipos de TypeScript).
- **Docker:** construye la imagen de producción.

## Configuración

La API lee variables de entorno (ver `.env.example`):

| Variable       | Por defecto                                                   |
| -------------- | ------------------------------------------------------------- |
| `PORT`         | `8080`                                                        |
| `DATABASE_URL` | `postgres://flota:flota@localhost:5433/flota?sslmode=disable` |

## Estructura

```
backend/
  cmd/server/        # punto de entrada de la API
  cmd/migrate/       # aplica las migraciones
  db/migrations/     # migraciones SQL (goose)
  db/queries/        # consultas SQL para sqlc
  internal/config/   # configuración por variables de entorno
  internal/database/ # conexión y migraciones
  internal/db/       # código generado por sqlc
  internal/servidor/ # rutas HTTP (/api/v1) y la app embebida
  web/               # embebe el build del frontend (web/dist)
frontend/
  src/               # app React
Dockerfile           # imagen de producción
docker-compose.yml   # PostgreSQL para desarrollo
```

Los módulos del dominio (`flota`, `mantenimiento`, `papeles`, `alertas`, etc.) se suman en `backend/internal/` a medida que avanzan los sprints, según el documento de arquitectura.
