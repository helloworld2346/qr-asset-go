-- name: CreateAsset :exec
INSERT INTO assets (id, code, name, category_id, department_id, attributes, status, created_by)
VALUES (?, ?, ?, ?, ?, ?, ?, ?);

-- name: GetAssetByID :one  
SELECT id, COALESCE(code, '') AS code, name, category_id, department_id, location_id,  
       attributes, status, is_printed, created_by, created_at, is_deleted  
FROM assets WHERE id = ? AND is_deleted = 0;  
  
-- name: GetAssetByCode :one  
SELECT id, COALESCE(code, '') AS code, name, category_id, department_id, location_id,  
       attributes, status, is_printed, created_by, created_at, is_deleted  
FROM assets WHERE code = ? AND is_deleted = 0;  

-- name: CountAssets :one
SELECT COUNT(*) FROM assets
WHERE is_deleted = 0
  AND (? = '' OR department_id = ?)
  AND (? = '' OR category_id = ?)
  AND (? = '' OR status = ?)
  AND (? = '' OR name LIKE ?);
  
-- name: ListAssets :many  
SELECT id, COALESCE(code, '') AS code, name, category_id, department_id, location_id,  
       attributes, status, is_printed, created_by, created_at, is_deleted  
FROM assets  
WHERE is_deleted = 0  
  AND (? = '' OR department_id = ?)  
  AND (? = '' OR category_id = ?)  
  AND (? = '' OR status = ?)  
  AND (? = '' OR name LIKE ?)  
ORDER BY created_at DESC, id DESC  
LIMIT ? OFFSET ?;  

-- name: UpdateAsset :exec
UPDATE assets
SET name = ?, category_id = ?, attributes = ?
WHERE id = ? AND is_deleted = 0;

-- name: UpdateAssetStatus :exec
UPDATE assets SET status = ? WHERE id = ? AND is_deleted = 0;
  
-- name: SoftDeleteAsset :exec  
UPDATE assets SET is_deleted = 1, code = NULL WHERE id = ? AND is_deleted = 0;

-- name: MarkAssetPrinted :exec
UPDATE assets SET is_printed = 1 WHERE id = ? AND is_deleted = 0;

-- name: InsertStatusHistory :exec
INSERT INTO asset_status_histories (id, asset_id, old_status, new_status, note, changed_by)
VALUES (?, ?, ?, ?, ?, ?);

-- name: ListAssetStatusHistory :many
SELECT * FROM asset_status_histories
WHERE asset_id = ?
ORDER BY created_at DESC, id DESC;

