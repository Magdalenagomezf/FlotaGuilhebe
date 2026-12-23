# syntax=docker/dockerfile:1

# 1. Build the frontend.
FROM node:22-alpine AS frontend
WORKDIR /src/frontend
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

# 2. Build the Go binary with the frontend embedded (ADR-05).
FROM golang:1.26-alpine AS backend
WORKDIR /src/backend
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
COPY --from=frontend /src/frontend/dist/ ./web/dist/
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

# 3. Minimal runtime image: no shell, runs as a non-root user.
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=backend /out/server /server
ENV PORT=8080
EXPOSE 8080
ENTRYPOINT ["/server"]
