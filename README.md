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

Para entrar a la app en local, la contraseña es `flota` (`make dev-back APP_PASSWORD=otra` la cambia).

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
| `make dev-back`| `cd backend && APP_PASSWORD=flota go run ./cmd/server` |
| `make dev-front`| `cd frontend && npm run dev`                 |
| `make lint`    | `docker run --rm -v "<ruta-al-repo>/backend:/app" -w /app golangci/golangci-lint:v2.16.0 golangci-lint run ./...` |
| `make test`    | `cd backend && TEST_DATABASE_URL=postgres://flota:flota@localhost:5433/postgres?sslmode=disable go test ./...`, luego `cd frontend && npm test` |
| `make build`   | `cd frontend && npm ci && npm run build`, copiar `frontend/dist/` a `backend/web/dist/`, luego `cd backend && go build -o bin/server ./cmd/server` |
| `make docker`  | `docker build -t flota-guilhebe .` |

## Base de datos

- Las migraciones viven en `backend/db/migrations/` (formato [goose](https://github.com/pressly/goose)) y van embebidas en el binario: no hace falta instalar goose.
- Para crear una nueva, agregá un archivo `NNNNN_descripcion.sql` con las secciones `-- +goose Up` y `-- +goose Down`.
- Las consultas viven en `backend/db/queries/`. Después de cambiarlas, corré `make sqlc`: [sqlc](https://sqlc.dev) genera el código Go en `backend/internal/db/` (no se edita a mano). Corre en Docker porque en Windows no compila fácil.
- Todas las fechas se guardan como `timestamptz` (UTC).

## Diseño (frontend)

- Los colores y tipografías de los prototipos están como tokens de Tailwind en `frontend/src/index.css` (`bg-sand`, `text-ink`, `text-muted`, `bg-brand-600`, `text-danger-700`, `bg-warning-50`, `font-display`, `rounded-card`, etc.). Usá siempre los tokens, nunca colores sueltos.
- Tipografías: Space Grotesk para títulos e Inter para el texto, incluidas en el build (no dependen de Google Fonts).
- Componentes base en `frontend/src/components/ui/`: `Card`, `Chip` y `Button`.
- Navegación: en el celular, barra inferior con Inicio, Flota, Cargar y Vencimientos; en la computadora (desde 1024 px), menú lateral con las mismas secciones. Las secciones se definen una sola vez en `components/layout/sections.ts`.
- La app se puede instalar en el celular: `public/manifest.webmanifest` + íconos en `public/icons/`.

## Acceso

- Se entra con una contraseña única, la de la variable `APP_PASSWORD`. Al arrancar, la API guarda su hash (bcrypt) en la tabla `configuracion`.
- **Para cambiar la contraseña:** cambiá `APP_PASSWORD` y reiniciá la API. Se cierran todas las sesiones abiertas.
- La primera vez, sin `APP_PASSWORD` la API no arranca. Después, si falta, sigue valiendo la contraseña guardada.
- La contraseña puede tener hasta 72 bytes (límite de bcrypt); con una más larga la API no arranca. En producción usá una larga y difícil de adivinar.
- Después de 10 contraseñas incorrectas desde la misma conexión, el login se bloquea para esa conexión hasta que pasen 15 minutos desde la primera. El conteo está en memoria: se pierde al reiniciar la API.
- **Si la app corre detrás de un proxy** (lo habitual en un hosting), definí `TRUSTED_PROXIES` con la cantidad de proxies que agregan la dirección del cliente a `X-Forwarded-For`, casi siempre `1`. Con `0`, todos los usuarios compartirían el mismo conteo; con un número de más, se podría esquivar el límite.
- La sesión dura 180 días en cada dispositivo (cookie `HttpOnly`, `Secure` y `SameSite=Lax`). En la base solo se guarda el hash del token.
- Todo lo que está bajo `/api` responde 401 sin sesión, salvo `GET /api/v1/salud` y `POST /api/v1/auth/login`. Los endpoints nuevos van dentro del grupo con sesión en `internal/servidor/router.go`.
- En el frontend, las llamadas a la API se hacen con `api()` de `src/api/cliente.ts`: si la sesión se cerró, la app vuelve sola al login.

## Tests

`make test` corre los tests del backend (unitarios y de integración contra la base) y los del frontend (Vitest + Testing Library, `cd frontend && npm test`). Los de integración crean una base temporal en el Postgres local (`make db` tiene que estar levantado) y la borran al terminar. Si `TEST_DATABASE_URL` no está definida, se saltean; con `go test -short ./...` también.

## Imagen Docker (producción)

Un solo `Dockerfile` en la raíz compila el frontend, lo embebe en el binario de Go y produce una imagen chica (~26 MB, sin shell, usuario no root).

```sh
docker build -t flota-guilhebe .
docker run -p 8080:8080 -e DATABASE_URL=postgres://usuario:clave@host:5432/base -e APP_PASSWORD=contraseña flota-guilhebe
```

Al arrancar, la app aplica las migraciones pendientes y sirve la API en `/api/v1` y la app en el resto de las rutas. Necesita `DATABASE_URL` y `APP_PASSWORD`, `TRUSTED_PROXIES` si hay un proxy adelante (ver [Acceso](#acceso)) y `PORT` si el hosting lo exige.

## CI

Cada PR y cada push a `main` corren [GitHub Actions](.github/workflows/ci.yml):

- **Backend:** lint (golangci-lint), chequeo de que el código de sqlc esté regenerado y los tests de Go con un PostgreSQL de servicio.
- **Frontend:** `npm ci`, `npm test` y `npm run build` (incluye el chequeo de tipos de TypeScript).
- **Docker:** construye la imagen de producción.

## Configuración

La API lee variables de entorno (ver `.env.example`):

| Variable       | Por defecto                                                   |
| -------------- | ------------------------------------------------------------- |
| `PORT`         | `8080`                                                        |
| `DATABASE_URL` | `postgres://flota:flota@localhost:5433/flota?sslmode=disable` |
| `APP_PASSWORD` | sin valor; obligatoria la primera vez (ver [Acceso](#acceso))    |
| `TRUSTED_PROXIES` | `0` (ver [Acceso](#acceso)) |

## Estructura

```
backend/
  cmd/server/        # punto de entrada de la API
  cmd/migrate/       # aplica las migraciones
  db/migrations/     # migraciones SQL (goose)
  db/queries/        # consultas SQL para sqlc
  internal/acceso/   # contraseña y sesiones
  internal/config/   # configuración por variables de entorno
  internal/database/ # conexión y migraciones
  internal/db/       # código generado por sqlc
  internal/respuesta/ # respuestas JSON de la API
  internal/servidor/ # rutas HTTP (/api/v1) y la app embebida
  web/               # embebe el build del frontend (web/dist)
frontend/
  public/            # manifest, íconos y favicon
  src/acceso/        # control de sesión y botón de cerrar sesión
  src/api/           # llamadas a la API
  src/components/ui/     # componentes base (Card, Chip, Button)
  src/components/layout/ # navegación y estructura común
  src/pages/         # una página por sección
  src/routes.tsx     # rutas de la app
Dockerfile           # imagen de producción
docker-compose.yml   # PostgreSQL para desarrollo
```

Los módulos del dominio (`flota`, `mantenimiento`, `papeles`, `alertas`, etc.) se suman en `backend/internal/` a medida que avanzan los sprints, según el documento de arquitectura.
