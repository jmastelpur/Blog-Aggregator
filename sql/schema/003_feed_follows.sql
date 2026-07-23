-- +goose Up
CREATE TABLE feed_follows (
    id UUID PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    user_id UUID NOT NULL CONSTRAINT feed_follows_user_id_fkey REFERENCES users(id) ON DELETE CASCADE,
    feed_id UUID NOT NULL CONSTRAINT feed_follows_feed_id_fkey REFERENCES feeds(id) ON DELETE CASCADE,
    UNIQUE (user_id, feed_id)
);


-- +goose Down
DROP TABLE feed_follows;



