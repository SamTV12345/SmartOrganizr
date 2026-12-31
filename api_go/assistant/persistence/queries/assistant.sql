-- The context assistant owns ai_chat_session and ai_chat_message.

-- name: CreateSession :exec
INSERT INTO ai_chat_session (id, user_fk) VALUES (?, ?);

-- name: GetSession :one
SELECT * FROM ai_chat_session WHERE id = ? AND user_fk = ?;

-- name: ListSessions :many
SELECT * FROM ai_chat_session WHERE user_fk = ? ORDER BY updated_at DESC;

-- name: DeleteSession :exec
DELETE FROM ai_chat_session WHERE id = ?;

-- name: SetTitle :exec
UPDATE ai_chat_session SET title = ? WHERE id = ?;

-- name: Touch :exec
UPDATE ai_chat_session SET updated_at = CURRENT_TIMESTAMP WHERE id = ?;

-- name: CreateMessage :exec
INSERT INTO ai_chat_message (session_fk, role, content) VALUES (?, ?, ?);

-- name: ListMessages :many
SELECT * FROM ai_chat_message WHERE session_fk = ? ORDER BY created_at, id;
