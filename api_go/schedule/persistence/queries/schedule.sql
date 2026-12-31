-- The context schedule owns club_events, club_event_response, club_event_program,
-- club_absence, club_reminder_settings, club_event_reminder, club_rehearsal_hint*,
-- club_substitute_*, events and ical_sync.

-- name: GetEvent :one
SELECT * FROM club_events WHERE id = ? AND club_id = ?;

-- name: ListEvents :many
SELECT * FROM club_events WHERE club_id IN (sqlc.slice('clubs')) AND start_date > sqlc.arg(since) ORDER BY start_date;

-- name: CountSeries :many
SELECT series_id, COUNT(*) AS size FROM club_events WHERE club_id = ? AND series_id IS NOT NULL GROUP BY series_id;

-- name: CreateEvent :exec
INSERT INTO club_events (id, club_id, summary, description, location, geo_date_x, geo_date_y, event_type, start_date, end_date,
                         created_by_user_id, section_fk, series_id)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: UpdateEvent :exec
UPDATE club_events
SET summary = ?, description = ?, location = ?, geo_date_x = ?, geo_date_y = ?, event_type = ?, start_date = ?, end_date = ?,
    section_fk = ?, updated_at = CURRENT_TIMESTAMP
WHERE id = ? AND club_id = ?;

-- name: SetCancelled :exec
UPDATE club_events SET cancelled = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ? AND club_id = ?;

-- name: DeleteEvent :exec
DELETE FROM club_events WHERE id = ? AND club_id = ?;

-- name: DeleteSeries :exec
DELETE FROM club_events WHERE series_id = ? AND club_id = ?;

-- ---- answers

-- name: GiveAnswer :exec
INSERT INTO club_event_response (event_id, user_id, status, reason, responded_at) VALUES (?, ?, ?, ?, CURRENT_TIMESTAMP)
ON DUPLICATE KEY UPDATE status = VALUES(status), reason = VALUES(reason), responded_at = CURRENT_TIMESTAMP;

-- name: ListAnswers :many
SELECT event_id, user_id, status, reason FROM club_event_response WHERE event_id IN (sqlc.slice('events'));

-- name: ListAnswersBy :many
SELECT event_id, status, reason FROM club_event_response WHERE user_id = ? AND event_id IN (sqlc.slice('events'));

-- name: CountAnswers :many
SELECT event_id, status, COUNT(*) AS answers FROM club_event_response WHERE event_id IN (sqlc.slice('events')) GROUP BY event_id, status;

-- ---- statistics: events that took place, and those with a yes

-- name: CountHeld :many
SELECT section_fk, COUNT(*) AS total, COUNT(CASE WHEN start_date >= sqlc.arg(window_start) THEN 1 END) AS in_window
FROM club_events WHERE club_id = sqlc.arg(club_id) AND cancelled = 0 AND start_date < sqlc.arg(now)
GROUP BY section_fk;

-- name: CountAttended :many
SELECT r.user_id, e.section_fk, COUNT(*) AS total, COUNT(CASE WHEN e.start_date >= sqlc.arg(window_start) THEN 1 END) AS in_window
FROM club_event_response r JOIN club_events e ON e.id = r.event_id
WHERE e.club_id = sqlc.arg(club_id) AND e.cancelled = 0 AND e.start_date < sqlc.arg(now) AND r.status = 'YES'
GROUP BY r.user_id, e.section_fk;

-- ---- absences

-- name: CreateAbsence :exec
INSERT INTO club_absence (id, club_id, user_id, start_date, end_date, reason) VALUES (?, ?, ?, ?, ?, ?);

-- name: GetAbsence :one
SELECT * FROM club_absence WHERE id = ? AND club_id = ?;

-- name: DeleteAbsence :execrows
DELETE FROM club_absence WHERE id = ? AND club_id = ? AND user_id = ?;

-- name: ListAbsencesOf :many
SELECT * FROM club_absence WHERE club_id = ? AND user_id = ? ORDER BY start_date;

-- name: ListAbsences :many
SELECT * FROM club_absence WHERE club_id = ? AND end_date >= sqlc.arg(since) ORDER BY start_date;

-- ---- program

-- name: ListProgram :many
SELECT * FROM club_event_program WHERE event_id = ? ORDER BY position;

-- name: DeleteProgram :exec
DELETE FROM club_event_program WHERE event_id = ?;

-- name: CreateEntry :exec
INSERT INTO club_event_program (id, event_id, note_id, title, position, duration_minutes, note_text, score_id) VALUES (?, ?, ?, ?, ?, ?, ?, ?);

-- ---- what to practise

-- name: ListHints :many
SELECT sqlc.embed(h), EXISTS(SELECT 1 FROM club_rehearsal_hint_practiced p WHERE p.hint_id = h.id AND p.user_id = sqlc.arg(reader)) AS practiced
FROM club_rehearsal_hint h WHERE h.event_id = sqlc.arg(event_id) ORDER BY h.position, h.created_at, h.id;

-- name: GetHint :one
SELECT id FROM club_rehearsal_hint WHERE id = ? AND event_id = ?;

-- name: LockEvent :one
SELECT id FROM club_events WHERE id = ? FOR UPDATE;

-- name: NextHintPosition :one
SELECT CAST(COALESCE(MAX(position) + 1, 0) AS SIGNED) FROM club_rehearsal_hint WHERE event_id = ?;

-- name: CreateHint :exec
INSERT INTO club_rehearsal_hint (id, event_id, score_id, title, section_fk, bar_from, bar_to, hint_text, position) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: UpdateHint :exec
UPDATE club_rehearsal_hint SET score_id = ?, title = ?, section_fk = ?, bar_from = ?, bar_to = ?, hint_text = ? WHERE id = ? AND event_id = ?;

-- name: MoveHint :exec
UPDATE club_rehearsal_hint SET position = ? WHERE id = ? AND event_id = ?;

-- name: DeleteHint :execrows
DELETE FROM club_rehearsal_hint WHERE id = ? AND event_id = ?;

-- name: MarkPracticed :exec
INSERT INTO club_rehearsal_hint_practiced (hint_id, user_id) VALUES (?, ?) ON DUPLICATE KEY UPDATE practiced_at = practiced_at;

-- name: UnmarkPracticed :exec
DELETE FROM club_rehearsal_hint_practiced WHERE hint_id = ? AND user_id = ?;

-- ---- reminders

-- name: GetReminderHours :one
SELECT hours_before FROM club_reminder_settings WHERE club_id = ?;

-- name: SetReminderHours :exec
INSERT INTO club_reminder_settings (club_id, hours_before) VALUES (?, ?) ON DUPLICATE KEY UPDATE hours_before = VALUES(hours_before);

-- name: DeleteReminderHours :exec
DELETE FROM club_reminder_settings WHERE club_id = ?;

-- name: ListDueEvents :many
SELECT e.* FROM club_events e JOIN club_reminder_settings s ON s.club_id = e.club_id
WHERE e.cancelled = 0 AND e.start_date > sqlc.arg(now) AND e.start_date <= DATE_ADD(sqlc.arg(now), INTERVAL s.hours_before HOUR);

-- name: ListReminded :many
SELECT user_id, sent_at FROM club_event_reminder WHERE event_id = ?;

-- name: MarkReminded :exec
INSERT INTO club_event_reminder (event_id, user_id, sent_at) VALUES (?, ?, ?) ON DUPLICATE KEY UPDATE sent_at = VALUES(sent_at);

-- ---- substitutes

-- name: CreateRequest :exec
INSERT INTO club_substitute_request (id, event_id, name, instrument, email, message, token_hash) VALUES (?, ?, ?, ?, ?, ?, ?);

-- name: AddRequestPart :exec
INSERT INTO club_substitute_part (request_id, part_id) VALUES (?, ?);

-- name: ListRequests :many
SELECT * FROM club_substitute_request WHERE event_id = ? ORDER BY created_at, name;

-- name: GetRequest :one
SELECT * FROM club_substitute_request WHERE id = ? AND event_id = ?;

-- name: GetRequestByToken :one
SELECT sqlc.embed(r), sqlc.embed(e) FROM club_substitute_request r JOIN club_events e ON e.id = r.event_id
WHERE r.token_hash = ? AND r.status <> 'REVOKED';

-- name: ListRequestParts :many
SELECT request_id, part_id FROM club_substitute_part WHERE request_id IN (sqlc.slice('requests'));

-- name: AnswerRequest :exec
UPDATE club_substitute_request SET status = ?, comment = ?, responded_at = ? WHERE token_hash = ? AND status <> 'REVOKED';

-- name: ReplaceRequestToken :execrows
UPDATE club_substitute_request SET token_hash = ? WHERE id = ? AND event_id = ? AND status <> 'REVOKED';

-- name: RevokeRequest :exec
UPDATE club_substitute_request SET status = 'REVOKED' WHERE id = ? AND event_id = ?;

-- name: DeleteRequest :execrows
DELETE FROM club_substitute_request WHERE id = ? AND event_id = ?;

-- ---- other calendars

-- name: GetSubscription :one
SELECT * FROM ical_sync WHERE user_id_fk = ? AND type = ?;

-- name: CreateSubscription :exec
INSERT INTO ical_sync (id, user_id_fk, ical_url, type) VALUES (?, ?, ?, ?);

-- name: UpdateSubscription :exec
UPDATE ical_sync SET ical_url = ?, last_synced = NULL WHERE id = ?;

-- name: ListDueSubscriptions :many
SELECT * FROM ical_sync WHERE last_synced IS NULL OR last_synced < sqlc.arg(since);

-- name: MarkSynced :exec
UPDATE ical_sync SET last_synced = ? WHERE id = ?;

-- name: StoreAppointment :exec
REPLACE INTO events (uid, user_id_fk, summary, url, geo_date_x, geo_date_y, location, tz_id, description, start_date, end_date)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: ListAppointments :many
SELECT * FROM events WHERE user_id_fk = ? AND start_date > sqlc.arg(since) ORDER BY start_date;
