-- +goose Up
CREATE TABLE posts (
    id UUID PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    title TEXT NOT NULL,
    url TEXT NOT NULL UNIQUE,
    summary TEXT,
    published_at TIMESTAMPTZ NOT NULL,
    feed_id UUID NOT NULL CONSTRAINT posts_feed_id_fkey REFERENCES feeds(id) ON DELETE CASCADE
);



-- +goose Down
DROP TABLE posts;