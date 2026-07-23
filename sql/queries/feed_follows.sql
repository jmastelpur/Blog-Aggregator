-- name: CreateFeedFollow :one
INSERT INTO feed_follows (id, user_id, feed_id)
VALUES (
    $1,
    $2,
    $3
)
RETURNING *;

-- name: CreatedFeedFollow :many
/*  It will be a deceptively complex SQL query. It should insert a feed follow record, but then return all the fields from the feed follow as well as the names of the linked user and feed. */
WITH inserted_feed_follow AS (
    INSERT INTO feed_follows (id, created_at, updated_at, user_id, feed_id)
    VALUES ($1, $2, $3, $4, $5)
    RETURNING *
)
SELECT nf.*, feeds.name AS feed_name, users.name AS user_name
FROM inserted_feed_follow nf
INNER JOIN users ON nf.user_id = users.id
INNER JOIN feeds ON nf.feed_id = feeds.id;



-- name: GetFeedFollowsForUser :many
/* It should return all the feed follows for a given user, and include the names of the feeds and user in the result. */
SELECT ff.*, u.name AS user_name, f.name AS feed_name
FROM feed_follows ff
INNER JOIN users u ON ff.user_id = u.id
INNER JOIN feeds f ON ff.feed_id = f.id
WHERE ff.user_id = $1;

-- name: DeleteFeedFollow :exec
/* It should delete a feed follow record for a given user and feed. */
DELETE FROM feed_follows
WHERE user_id = $1 AND feed_id = $2;


