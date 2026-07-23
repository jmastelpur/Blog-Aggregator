-- +goose Up
CREATE TABLE feeds (
    id UUID PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    name TEXT NOT NULL,
    url TEXT NOT NULL UNIQUE,
    user_id UUID NOT NULL CONSTRAINT feeds_user_id_fkey REFERENCES users(id) ON DELETE CASCADE
);

-- +goose Down
DROP TABLE feeds;