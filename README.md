# FlotaGuilhebe

Gestión de flota de camiones para la empresa Guilhebe.

Monorepo con una API en Go (`backend/`) y una PWA en Vite + React + Tailwind (`frontend/`).

## Requisitos

- Go 1.24 o superior
- Node.js 22 o superior
- Docker con Docker Compose
- `make` (en Windows: `winget install ezwinports.make`, o usar los comandos de abajo a mano)

## Levantar el entorno local

```sh
make db          # PostgreSQL en localhost:5432 (usuario, clave y base: flota)
make dev-back    # API en http://localhost:8080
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
| `make dev-back`| `cd backend && go run ./cmd/server`           |
| `make dev-front`| `cd frontend && npm run dev`                 |
| `make test`    | `cd backend && go test ./...`                 |
| `make build`   | `cd frontend && npm ci && npm run build`, luego `cd backend && go build -o bin/server ./cmd/server` |

## Configuración

La API lee variables de entorno (ver `.env.example`):

| Variable       | Por defecto                                                   |
| -------------- | ------------------------------------------------------------- |
| `PORT`         | `8080`                                                        |
| `DATABASE_URL` | `postgres://flota:flota@localhost:5432/flota?sslmode=disable` |

## Estructura

```
backend/
  cmd/server/        # punto de entrada de la API
  internal/config/   # configuración por variables de entorno
  internal/servidor/ # rutas HTTP (/api/v1)
frontend/
  src/               # app React
docker-compose.yml   # PostgreSQL para desarrollo
```

Los módulos del dominio (`flota`, `mantenimiento`, `papeles`, `alertas`, etc.) se suman en `backend/internal/` a medida que avanzan los sprints, según el documento de arquitectura.
