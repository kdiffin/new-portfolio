-- name: GetCommentsBySlug :many
WITH RECURSIVE CommentHierarchy AS (
    SELECT id, name, content, slug, created_at, parent_id, 0 AS depth, printf('%020d', id) AS path
    FROM comments ch
    WHERE ch.parent_id IS NULL AND ch.slug = ?

    UNION ALL
    
    SELECT c.id, c.name, c.content, c.slug, c.created_at, c.parent_id, ch.depth + 1, ch.path || '.' || printf('%020d', c.id)
    FROM comments c
    JOIN CommentHierarchy ch ON c.parent_id = ch.id
) 
SELECT * FROM CommentHierarchy
ORDER BY path ASC, created_at DESC;
-- WITH RECURSIVE CommentHierarchy AS (
--     SELECT id, name, content, slug, created_at, parent_id, 0 AS depth, name as path
--     FROM comments ch
--     WHERE ch.parent_id IS NULL AND ch.slug = '/writing/2-types-of-work'
--     UNION ALL
    
--     SELECT c.id, c.name, c.content, c.slug, c.created_at, c.parent_id, ch.depth + 1, ch.path || ' > ' || c.name
--     FROM comments c
--     JOIN CommentHierarchy ch ON c.parent_id = ch.id
-- ) 
-- SELECT * FROM CommentHierarchy;


-- name: CreateComment :exec
INSERT INTO comments (name, content, slug, parent_id) VALUES (?, ?, ?, ?);
-- INSERT INTO comments (name, content, slug, parent_id) VALUES ('adem', 'yo waddup', '/writing/2-types-of-work', NULL);

-- name: DeleteComment :exec
DELETE FROM comments WHERE id = ?;

-- name: UpdateComment :exec
UPDATE comments SET content = ? WHERE id = ?;

-- name: RecordPageView :one
INSERT INTO page_stats (path, views, likes, dislikes)
VALUES (?, 1, 0, 0)
ON CONFLICT(path) DO UPDATE SET views = views + 1
RETURNING views, likes, dislikes;

-- name: UpdatePageReaction :one
INSERT INTO page_stats (path, views, likes, dislikes)
VALUES (?, 0, MAX(0, CAST(sqlc.arg(like_delta) AS INTEGER)), MAX(0, CAST(sqlc.arg(dislike_delta) AS INTEGER)))
ON CONFLICT(path) DO UPDATE SET
    likes = MAX(0, likes + CAST(sqlc.arg(like_delta) AS INTEGER)),
    dislikes = MAX(0, dislikes + CAST(sqlc.arg(dislike_delta) AS INTEGER))
RETURNING likes, dislikes;