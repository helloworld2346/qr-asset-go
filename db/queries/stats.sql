-- Dashboard stats (department scope: '' = all departments)

-- name: StatsCountAssets :one
SELECT COUNT(*) AS cnt FROM assets
WHERE is_deleted = 0 AND (? = '' OR department_id = ?);

-- name: StatsCountPrinted :one
SELECT COUNT(*) AS cnt FROM assets
WHERE is_deleted = 0 AND is_printed = 1 AND (? = '' OR department_id = ?);

-- name: StatsByStatus :many
SELECT status, COUNT(*) AS cnt FROM assets
WHERE is_deleted = 0 AND (? = '' OR department_id = ?)
GROUP BY status;

-- name: StatsByDepartment :many  
SELECT d.id, d.name, COUNT(a.id) AS cnt  
FROM departments d  
LEFT JOIN assets a ON a.department_id = d.id AND a.is_deleted = 0  
WHERE (? = '' OR d.id = ?)  
GROUP BY d.id, d.name  
ORDER BY cnt DESC;

-- name: StatsScansLast7Days :many
SELECT DATE(s.created_at) AS day, COUNT(*) AS cnt
FROM inventory_scans s
JOIN assets a ON a.id = s.asset_id
WHERE s.created_at >= DATE_SUB(CURDATE(), INTERVAL 6 DAY)
  AND (? = '' OR a.department_id = ?)
GROUP BY DATE(s.created_at);

-- name: StatsScansToday :one
SELECT COUNT(*) AS cnt
FROM inventory_scans s
JOIN assets a ON a.id = s.asset_id
WHERE DATE(s.created_at) = CURDATE()
  AND (? = '' OR a.department_id = ?);
