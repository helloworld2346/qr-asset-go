-- name: CreateUser :exec
INSERT INTO users (id, username, password_hash, role, department_id)
VALUES (?, ?, ?, ?, ?);

-- name: GetUserByUsername :one
SELECT id, username, password_hash, role, department_id, is_locked, created_at, is_deleted
FROM users
WHERE username = ? AND is_deleted = 0
LIMIT 1;

-- name: GetUserByID :one
SELECT id, username, password_hash, role, department_id, is_locked, created_at, is_deleted
FROM users
WHERE id = ? AND is_deleted = 0
LIMIT 1;

-- name: ListUsers :many
SELECT id, username, password_hash, role, department_id, is_locked, created_at, is_deleted
FROM users
WHERE is_deleted = 0
ORDER BY created_at DESC
LIMIT ? OFFSET ?;

-- name: CountUsers :one
SELECT COUNT(*) FROM users WHERE is_deleted = 0;

-- name: LockUser :exec
UPDATE users SET is_locked = 1 WHERE id = ?;

-- name: UnlockUser :exec
UPDATE users SET is_locked = 0 WHERE id = ?;

-- name: UpdateUserPassword :exec
UPDATE users SET password_hash = ? WHERE id = ?;

-- name: InsertInvalidatedToken :exec
INSERT IGNORE INTO invalidated_tokens (jti, expires_at) VALUES (?, ?);

-- name: IsTokenInvalidated :one
SELECT EXISTS(SELECT 1 FROM invalidated_tokens WHERE jti = ?);

-- name: DeleteExpiredTokens :exec
DELETE FROM invalidated_tokens WHERE expires_at < NOW();

-- name: CreateDepartment :exec
INSERT INTO departments (id, name, code) VALUES (?, ?, ?);

-- name: GetDepartmentByID :one
SELECT id, name, code, created_at, is_deleted
FROM departments
WHERE id = ? AND is_deleted = 0
LIMIT 1;

-- name: ListDepartments :many
SELECT id, name, code, created_at, is_deleted
FROM departments
WHERE is_deleted = 0
ORDER BY name;
