-- name: CreateFeed :one
INSERT INTO feeds (
    id,
    created_at,
    updated_at,
    name,
    url,
    user_id
) VALUES (
    $1,
    $2,
    $3,
    $4,
    $5,
    $6
)
RETURNING *
;

-- name: GetFeedByName :one
SELECT * 
  FROM feeds
 WHERE name = $1
;

-- name: GetFeedByUrl :one
SELECT * 
  FROM feeds
 WHERE url = $1
;

-- name: GetNextFeedToFetch :one
SELECT *
  FROM feeds
 ORDER BY last_fetched_at NULLS FIRST
        , id
 LIMIT 1
;

-- name: MarkFeedFetched :exec
UPDATE feeds
   SET last_fetched_at = Now()
     , updated_at = Now()
 WHERE id = $1
;

-- name: GetFeeds :many
SELECT f.*, u.name as user_name 
  FROM feeds f
  JOIN users u ON u.id = f.user_id
 ORDER BY f.name
;
