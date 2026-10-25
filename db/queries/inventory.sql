-- name: CreateInventorySession :exec
INSERT INTO inventory_sessions (id, name, scope_type, scope_id, filter_category_id, started_by)  
VALUES (?, ?, ?, ?, ?, ?);  

-- name: GetInventorySessionByID :one
SELECT * FROM inventory_sessions WHERE id = ?;

-- name: CountInventorySessions :one  
SELECT COUNT(*) FROM inventory_sessions  
WHERE (? = '' OR scope_type = ?)  
  AND (? = '' OR scope_id = ?)  
  AND (? = '' OR name LIKE ?);  
  
-- name: ListInventorySessions :many  
SELECT * FROM inventory_sessions  
WHERE (? = '' OR scope_type = ?)  
  AND (? = '' OR scope_id = ?)  
  AND (? = '' OR name LIKE ?)  
ORDER BY created_at DESC, id DESC  
LIMIT ? OFFSET ?;

-- name: CloseInventorySession :exec
UPDATE inventory_sessions
SET status = 'CLOSED', ended_at = CURRENT_TIMESTAMP
WHERE id = ? AND status = 'OPEN';

-- name: InsertInventoryScan :exec
INSERT INTO inventory_scans (id, session_id, asset_id, is_unexpected, scanned_by)
VALUES (?, ?, ?, ?, ?);

-- name: ListSessionScans :many
SELECT s.*, a.code AS asset_code, a.name AS asset_name
FROM inventory_scans s JOIN assets a ON a.id = s.asset_id
WHERE s.session_id = ?
ORDER BY s.created_at DESC;

-- name: CountSessionScans :one
SELECT COUNT(*) FROM inventory_scans WHERE session_id = ?;

-- name: ListExpectedAssets :many
SELECT id, code, name, status FROM assets  
WHERE is_deleted = 0  
  AND ((? = 'DEPARTMENT' AND department_id = ?)  
    OR (? = 'CATEGORY' AND category_id = ?))  
  AND (? = '' OR category_id = ?);

-- name: ListScannedAssetIDs :many
SELECT asset_id FROM inventory_scans WHERE session_id = ?;
