-- Queries of the sheets context. It owns the tables note_score, sheet_annotation,
-- note_tempo and sheet_view, and of the table elements the columns pdf_content and number_of_pages.

-- name: GetNotes :one
SELECT status, error_code, music_xml, updated_at FROM note_score WHERE id = ?;

-- name: ListPartNotes :many
SELECT part_id, status, music_xml IS NOT NULL AS has_notes FROM note_score WHERE part_id IN (sqlc.slice('parts'));

-- name: InsertReading :execrows
INSERT IGNORE INTO note_score (id, note_id, part_id, status) VALUES (?, ?, ?, 'RUNNING');

-- name: RestartReading :execrows
UPDATE note_score SET status = 'RUNNING', error_code = '' WHERE id = ? AND status <> 'RUNNING';

-- name: FinishReading :exec
UPDATE note_score SET status = 'DONE', music_xml = ? WHERE id = ?;

-- name: FailReading :exec
UPDATE note_score SET status = 'FAILED', error_code = ? WHERE id = ?;

-- name: FailInterruptedReadings :exec
UPDATE note_score SET status = 'FAILED', error_code = 'FAILED' WHERE status = 'RUNNING';

-- name: CorrectNotes :exec
UPDATE note_score SET music_xml = ? WHERE id = ? AND status <> 'RUNNING' AND music_xml IS NOT NULL;

-- name: DeleteNotes :execrows
DELETE FROM note_score WHERE id = ? AND status <> 'RUNNING';

-- name: HasNotes :one
SELECT EXISTS(SELECT 1 FROM note_score WHERE id = ?);

-- name: GetPages :one
SELECT pdf_content FROM elements WHERE id = ? AND user_id_fk = ? AND type = 'note';

-- name: LockPages :one
SELECT pdf_content FROM elements WHERE id = ? AND user_id_fk = ? AND type = 'note' FOR UPDATE;

-- name: StorePages :exec
UPDATE elements SET pdf_content = ?, number_of_pages = ? WHERE id = ?;

-- name: RemovePages :exec
UPDATE elements SET pdf_content = NULL WHERE id = ?;

-- name: ListDrawings :many
SELECT page, data, updated_at FROM sheet_annotation WHERE user_id = ? AND pdf_key = ? ORDER BY page;

-- name: CountDrawings :one
SELECT COUNT(*) FROM sheet_annotation WHERE user_id = ?;

-- name: UpsertDrawing :exec
INSERT INTO sheet_annotation (user_id, pdf_key, page, data) VALUES (?, ?, ?, ?)
ON DUPLICATE KEY UPDATE data = VALUES(data);

-- name: DeleteDrawing :exec
DELETE FROM sheet_annotation WHERE user_id = ? AND pdf_key = ? AND page = ?;

-- name: DeleteDrawings :exec
DELETE FROM sheet_annotation WHERE user_id = ? AND pdf_key = ?;

-- name: GetTempo :one
SELECT bpm, beats_per_bar FROM note_tempo WHERE user_id = ? AND pdf_key = ?;

-- name: CountTempos :one
SELECT COUNT(*) FROM note_tempo WHERE user_id = ?;

-- name: UpsertTempo :exec
INSERT INTO note_tempo (user_id, pdf_key, bpm, beats_per_bar) VALUES (?, ?, ?, ?)
ON DUPLICATE KEY UPDATE bpm = VALUES(bpm), beats_per_bar = VALUES(beats_per_bar);

-- name: GetView :one
SELECT written_for, played_on, octaves, read_notes FROM sheet_view WHERE user_id = ? AND pdf_key = ?;

-- name: CountViews :one
SELECT COUNT(*) FROM sheet_view WHERE user_id = ?;

-- name: UpsertView :exec
INSERT INTO sheet_view (user_id, pdf_key, written_for, played_on, octaves, read_notes) VALUES (?, ?, ?, ?, ?, ?)
ON DUPLICATE KEY UPDATE written_for = VALUES(written_for), played_on = VALUES(played_on), octaves = VALUES(octaves), read_notes = VALUES(read_notes);
