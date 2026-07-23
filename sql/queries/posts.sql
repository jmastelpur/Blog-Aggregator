-- name: CreatePost :one
INSERT INTO posts (id, created_at, updated_at, title, url, summary, published_at, feed_id)
VALUES (
    $1,
    $2,
    $3,
    $4,
    $5,
    $6,
    $7,
    $8
)
RETURNING *;

-- name: GetAllPostsForUser :many
/* Order reults by most recent first. This query should return all posts for a given user, which means it needs to join the posts table with the feeds table, and then filter by the user_id. 
Make the number of posts returned configurable.*/
SELECT p.*
FROM posts p
JOIN feeds f ON p.feed_id = f.id
WHERE f.user_id = $1
ORDER BY p.published_at DESC
LIMIT $2;



