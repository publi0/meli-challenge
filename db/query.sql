-- name: ListProducts :many
SELECT
  i.id,
  i.name,
  i.price,
  i.category,
  i.image,
  i.url,
  i.description,
  i.rating,
  i.specs
FROM items i
ORDER BY i.id;

-- name: GetProductsByIDs :many
SELECT
  i.id,
  i.name,
  i.price,
  i.category,
  i.image,
  i.url,
  i.description,
  i.rating,
  i.specs
FROM items i
WHERE i.id IN (sqlc.slice('ids'));
