-- name: CreateAuditLog :exec  
INSERT INTO audit_logs (id, actor_id, action, entity, entity_id, detail, created_at)  
VALUES (?, ?, ?, ?, ?, ?, NOW());  
  
-- name: ListAuditLogs :many  
SELECT id, actor_id, action, entity, entity_id, detail, created_at  
FROM audit_logs  
WHERE (? = '' OR actor_id = ?)  
  AND (? = '' OR entity = ?)  
  AND (? = '' OR action = ?)  
ORDER BY created_at DESC  
LIMIT ? OFFSET ?;  
  
-- name: CountAuditLogs :one  
SELECT COUNT(*) FROM audit_logs  
WHERE (? = '' OR actor_id = ?)  
  AND (? = '' OR entity = ?)  
  AND (? = '' OR action = ?);