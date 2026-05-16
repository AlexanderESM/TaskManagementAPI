-- name: ListTasksByProject :many
SELECT *
FROM tasks
WHERE project_id = $1
ORDER BY created_at DESC;
