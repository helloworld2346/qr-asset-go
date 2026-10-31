-- name: CreateDepartment :exec  
INSERT INTO departments (id, name, code, code_prefix) VALUES (?, ?, ?, ?);  
  
-- name: GetDepartmentByID :one    
SELECT id, name, COALESCE(code, '') AS code, created_at, is_deleted, code_prefix, code_seq    
FROM departments    
WHERE id = ? AND is_deleted = 0    
LIMIT 1;    
    
-- name: GetDepartmentByCode :one    
SELECT id, name, COALESCE(code, '') AS code, created_at, is_deleted, code_prefix, code_seq    
FROM departments    
WHERE code = ? AND is_deleted = 0    
LIMIT 1;    
    
-- name: ListDepartments :many    
SELECT id, name, COALESCE(code, '') AS code, created_at, is_deleted, code_prefix, code_seq    
FROM departments    
WHERE is_deleted = 0    
  AND (? = '' OR name LIKE ? OR code LIKE ?)    
ORDER BY name    
LIMIT ? OFFSET ?;
  
-- name: CountAllDepartments :one  
SELECT COUNT(*) FROM departments;  
  
-- name: CountDepartments :one  
SELECT COUNT(*) FROM departments  
WHERE is_deleted = 0  
  AND (? = '' OR name LIKE ? OR code LIKE ?);
  
-- name: LockDepartmentSeq :one  
SELECT code_prefix, code_seq FROM departments  
WHERE id = ? AND is_deleted = 0 FOR UPDATE;  
  
-- name: BumpDepartmentSeq :exec  
UPDATE departments SET code_seq = code_seq + 1 WHERE id = ?;

-- name: UpdateDepartment :exec
UPDATE departments SET name = ?, code = ? WHERE id = ?;

-- name: DeleteDepartment :exec
UPDATE departments SET is_deleted = 1, code = NULL WHERE id = ?;

-- name: CountUsersInDepartment :one
SELECT COUNT(*) FROM users WHERE department_id = ? AND is_deleted = 0;


-- name: CountAssetsInDepartment :one
SELECT COUNT(*) FROM assets WHERE department_id = ? AND is_deleted = 0;
