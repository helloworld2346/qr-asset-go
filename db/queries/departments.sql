-- name: CreateDepartment :exec
INSERT INTO departments (id, name, code) VALUES (?, ?, ?);

-- name: GetDepartmentByID :one
SELECT id, name, code, created_at, is_deleted
FROM departments
WHERE id = ? AND is_deleted = 0
LIMIT 1;

-- name: GetDepartmentByCode :one
SELECT id, name, code, created_at, is_deleted
FROM departments
WHERE code = ? AND is_deleted = 0
LIMIT 1;

-- name: ListDepartments :many  
SELECT id, name, code, created_at, is_deleted  
FROM departments  
WHERE is_deleted = 0  
  AND (? = '' OR name LIKE ? OR code LIKE ?)  
ORDER BY name  
LIMIT ? OFFSET ?;  
  
-- name: CountDepartments :one  
SELECT COUNT(*) FROM departments  
WHERE is_deleted = 0  
  AND (? = '' OR name LIKE ? OR code LIKE ?);

-- name: UpdateDepartment :exec
UPDATE departments SET name = ?, code = ? WHERE id = ?;

-- name: DeleteDepartment :exec
UPDATE departments SET is_deleted = 1 WHERE id = ?;

-- name: CountUsersInDepartment :one
SELECT COUNT(*) FROM users WHERE department_id = ? AND is_deleted = 0;


-- name: CountAssetsInDepartment :one
SELECT COUNT(*) FROM assets WHERE department_id = ? AND is_deleted = 0;
