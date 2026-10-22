-- ============ ATTRIBUTES (kho định nghĩa) ============

-- name: CreateAttribute :exec
INSERT INTO attributes (id, code, name, data_type, options, validation_regex)
VALUES (?, ?, ?, ?, ?, ?);

-- name: GetAttributeByID :one
SELECT id, code, name, data_type, options, validation_regex, created_at, is_deleted
FROM attributes
WHERE id = ? AND is_deleted = 0
LIMIT 1;

-- name: GetAttributeByCode :one
SELECT id, code, name, data_type, options, validation_regex, created_at, is_deleted
FROM attributes
WHERE code = ? AND is_deleted = 0
LIMIT 1;

-- name: ListAttributes :many
SELECT id, code, name, data_type, options, validation_regex, created_at, is_deleted
FROM attributes
WHERE is_deleted = 0
ORDER BY code
LIMIT ? OFFSET ?;

-- name: CountAttributes :one
SELECT COUNT(*) FROM attributes WHERE is_deleted = 0;

-- name: DeleteAttribute :exec
UPDATE attributes SET is_deleted = 1 WHERE id = ?;

-- name: CountCategoryAttributeUsage :one
SELECT COUNT(*) FROM category_attributes WHERE attribute_id = ?;

-- ============ CATEGORIES ============

-- name: CreateCategory :exec
INSERT INTO categories (id, name, code) VALUES (?, ?, ?);

-- name: GetCategoryByID :one
SELECT id, name, code, created_at, is_deleted
FROM categories
WHERE id = ? AND is_deleted = 0
LIMIT 1;

-- name: GetCategoryByCode :one
SELECT id, name, code, created_at, is_deleted
FROM categories
WHERE code = ? AND is_deleted = 0
LIMIT 1;

-- name: ListCategories :many
SELECT id, name, code, created_at, is_deleted
FROM categories
WHERE is_deleted = 0
ORDER BY name
LIMIT ? OFFSET ?;

-- name: CountCategories :one
SELECT COUNT(*) FROM categories WHERE is_deleted = 0;

-- name: UpdateCategory :exec
UPDATE categories SET name = ?, code = ? WHERE id = ?;

-- name: DeleteCategory :exec
UPDATE categories SET is_deleted = 1 WHERE id = ?;

-- name: CountAssetsInCategory :one
SELECT COUNT(*) FROM assets WHERE category_id = ? AND is_deleted = 0;

-- ============ CATEGORY_ATTRIBUTES (bộ thuộc tính của category) ============

-- name: UpsertCategoryAttribute :exec
INSERT INTO category_attributes (category_id, attribute_id, is_required, default_value, sort_order)
VALUES (?, ?, ?, ?, ?)
ON DUPLICATE KEY UPDATE
  is_required = VALUES(is_required),
  default_value = VALUES(default_value),
  sort_order = VALUES(sort_order);

-- name: RemoveCategoryAttribute :exec
DELETE FROM category_attributes WHERE category_id = ? AND attribute_id = ?;

-- name: ListCategoryAttributes :many
SELECT ca.category_id, ca.is_required, ca.default_value, ca.sort_order,
       a.id AS attribute_id, a.code, a.name, a.data_type, a.options, a.validation_regex
FROM category_attributes ca
JOIN attributes a ON a.id = ca.attribute_id AND a.is_deleted = 0
WHERE ca.category_id = ?
ORDER BY ca.sort_order;

-- name: CountAttributesInCategory :one
SELECT COUNT(*) FROM category_attributes WHERE category_id = ?;
