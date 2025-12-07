-- +goose Up
CREATE TABLE feed_follows (
    id            UUID DEFAULT gen_random_uuid() PRIMARY KEY,
    created_at    TIMESTAMP NOT NULL,
    updated_at    TIMESTAMP NOT NULL,
    user_id       UUID      NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    feed_id       UUID      NOT NULL REFERENCES feeds(id) ON DELETE CASCADE,
    UNIQUE (user_id, feed_id)
);

INSERT INTO feed_follows (
  created_at,
  updated_at,
  user_id,
  feed_id
)
SELECT created_at
     , updated_at
     , user_id
     , id
  FROM feeds;

-- +goose Down
DROP TABLE feed_follows;
