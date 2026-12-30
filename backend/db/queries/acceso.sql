-- name: GetPasswordHash :one
SELECT password_hash FROM configuracion;

-- name: SetPasswordHash :exec
INSERT INTO configuracion (password_hash)
VALUES ($1)
ON CONFLICT ((true)) DO UPDATE SET password_hash = excluded.password_hash;

-- name: CreateSesion :execrows
-- Inserts nothing if the password changed since password_hash was read. The
-- lock makes a login wait for a password change that is being saved.
INSERT INTO sesion (token_hash, expira_en)
SELECT @token_hash, @expira_en
FROM configuracion
WHERE password_hash = @password_hash
FOR SHARE;

-- name: SesionVigente :one
SELECT EXISTS (
    SELECT 1 FROM sesion
    WHERE token_hash = $1 AND expira_en > now()
);

-- name: DeleteSesion :exec
DELETE FROM sesion
WHERE token_hash = $1;

-- name: DeleteSesionesVencidas :exec
DELETE FROM sesion
WHERE expira_en <= now();

-- name: DeleteAllSesiones :exec
DELETE FROM sesion;
