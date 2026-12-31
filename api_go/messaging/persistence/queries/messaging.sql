-- The context messaging owns club_chat, club_chat_message, club_chat_read,
-- push_subscription and push_key.

-- name: CreateChat :exec
INSERT INTO club_chat (id, club_id, user_a_id, user_b_id) VALUES (?, ?, ?, ?);

-- name: FindChat :one
SELECT * FROM club_chat WHERE club_id = ? AND user_a_id = ? AND user_b_id = ?;

-- name: GetChat :one
SELECT * FROM club_chat WHERE id = ?;

-- name: ListChats :many
SELECT sqlc.embed(c), m.id AS last_id, m.content, m.sender_user_id, m.created_at AS last_at,
       (SELECT COUNT(*)
        FROM club_chat_message u
                 LEFT JOIN club_chat_read r ON r.chat_id = u.chat_id AND r.user_id = sqlc.arg(user_id)
        WHERE u.chat_id = c.id AND u.sender_user_id <> sqlc.arg(user_id)
          AND (r.last_read_at IS NULL OR u.created_at > r.last_read_at)) AS unread
FROM club_chat c
         LEFT JOIN club_chat_message m ON m.id = (SELECT l.id FROM club_chat_message l WHERE l.chat_id = c.id ORDER BY l.created_at DESC, l.id DESC LIMIT 1)
WHERE c.club_id = sqlc.arg(club_id) AND (c.user_a_id = sqlc.arg(user_id) OR c.user_b_id = sqlc.arg(user_id))
ORDER BY COALESCE(m.created_at, c.created_at) DESC;

-- name: CountUnread :many
SELECT c.club_id, COUNT(*) AS unread
FROM club_chat c
         JOIN club_chat_message m ON m.chat_id = c.id
         LEFT JOIN club_chat_read r ON r.chat_id = c.id AND r.user_id = sqlc.arg(user_id)
WHERE (c.user_a_id = sqlc.arg(user_id) OR c.user_b_id = sqlc.arg(user_id)) AND m.sender_user_id <> sqlc.arg(user_id)
  AND (r.last_read_at IS NULL OR m.created_at > r.last_read_at)
GROUP BY c.club_id;

-- name: MarkRead :exec
INSERT INTO club_chat_read (chat_id, user_id, last_read_at) VALUES (?, ?, NOW()) ON DUPLICATE KEY UPDATE last_read_at = NOW();

-- name: CreateMessage :exec
INSERT INTO club_chat_message (id, chat_id, sender_user_id, content) VALUES (?, ?, ?, ?);

-- Messages of the same second need the id to stay in order.
-- name: ListMessages :many
SELECT * FROM club_chat_message
WHERE chat_id = ? AND (sqlc.narg(before) IS NULL OR created_at < sqlc.narg(before))
ORDER BY created_at DESC, id DESC
LIMIT ?;

-- name: GetPushKey :one
SELECT public_key, private_key FROM push_key WHERE id = 1;

-- name: InsertPushKey :exec
INSERT IGNORE INTO push_key (id, public_key, private_key) VALUES (1, ?, ?);

-- name: SaveDevice :execrows
INSERT INTO push_subscription (id, user_id, endpoint, p256dh, auth, language, events, messages)
VALUES (?, ?, ?, ?, ?, ?, ?, ?)
ON DUPLICATE KEY UPDATE user_id = VALUES(user_id), p256dh = VALUES(p256dh), auth = VALUES(auth),
                        language = VALUES(language), events = VALUES(events), messages = VALUES(messages);

-- name: ListDevices :many
SELECT * FROM push_subscription WHERE user_id = ?;

-- name: DeleteDevice :exec
DELETE FROM push_subscription WHERE id = ? AND user_id = ?;
