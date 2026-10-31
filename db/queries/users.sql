-- name: CreateUser :exec  
INSERT INTO users (id, username, full_name, password_hash, role, department_id)  
VALUES (?, ?, ?, ?, ?, ?);  
  
-- name: GetUserByUsername :one  
SELECT id, COALESCE(username, '') AS username, password_hash, department_id, is_locked, created_at, is_deleted, full_name, role  
FROM users  
WHERE username = ? AND is_deleted = 0  
LIMIT 1;  
  
-- name: GetUserByID :one  
SELECT id, COALESCE(username, '') AS username, password_hash, department_id, is_locked, created_at, is_deleted, full_name, role  
FROM users  
WHERE id = ? AND is_deleted = 0  
LIMIT 1;  
  
-- name: ListUsers :many  
SELECT id, COALESCE(username, '') AS username, password_hash, department_id, is_locked, created_at, is_deleted, full_name, role  
FROM users  
WHERE is_deleted = 0  
  AND (? = '' OR username LIKE ? OR full_name LIKE ?)  
ORDER BY created_at DESC  
LIMIT ? OFFSET ?;  
  
-- name: CountUsers :one  
SELECT COUNT(*) FROM users  
WHERE is_deleted = 0  
  AND (? = '' OR username LIKE ? OR full_name LIKE ?);  
  
-- name: DeleteUser :exec  
UPDATE users SET is_deleted = 1, username = NULL WHERE id = ?;  
  
-- name: LockUser :exec  
UPDATE users SET is_locked = 1 WHERE id = ?;  
  
-- name: UnlockUser :exec  
UPDATE users SET is_locked = 0 WHERE id = ?;  
  
-- name: UpdateUserPassword :exec  
UPDATE users SET password_hash = ? WHERE id = ?;  
  
-- name: UpdateUser :exec  
UPDATE users SET full_name = ?, role = ?, department_id = ? WHERE id = ?;  
  
-- name: InsertInvalidatedToken :exec  
INSERT IGNORE INTO invalidated_tokens (jti, expires_at) VALUES (?, ?);  
  
-- name: IsTokenInvalidated :one  
SELECT EXISTS(SELECT 1 FROM invalidated_tokens WHERE jti = ?);  
  
-- name: DeleteExpiredTokens :exec  
DELETE FROM invalidated_tokens WHERE expires_at < NOW();