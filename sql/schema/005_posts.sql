-- +goose Up
CREATE TABLE posts (
    id           UUID DEFAULT gen_random_uuid() PRIMARY KEY,
    created_at   TIMESTAMP    NOT NULL,
    updated_at   TIMESTAMP    NOT NULL,
    title        VARCHAR(250) NOT NULL,
    url          TEXT         UNIQUE NOT NULL,
    description  TEXT         NOT NULL,
    published_at TIMESTAMP    NOT NULL,
    feed_id      UUID         NOT NULL REFERENCES feeds(id) ON DELETE CASCADE
)
;

-- +goose Down
DROP TABLE posts
;