-- name: CreatePost :one
INSERT INTO posts (
    created_at,
    updated_at,
    title,
    url,
    description,
    published_at,
    feed_id
) VALUES (
    $1,
    $2,
    $3,
    $4,
    $5,
    $6,
    $7
)
RETURNING *
;

-- name: GetPostsForUser :many
SELECT p.*
     , f.name as feed_name
  FROM feed_follows ff
  JOIN feeds f ON f.id = ff.feed_id
  JOIN posts p ON p.feed_id = f.id
 WHERE ff.user_id = $1
 ORDER BY p.published_at
        , f.name
 LIMIT $2
;
