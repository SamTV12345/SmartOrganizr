-- The context archive owns club_score, club_score_part and club_score_part_choice.

-- name: CreateScore :exec
INSERT INTO club_score (id, club_id, title, composer, arranger) VALUES (?, ?, ?, ?, ?);

-- name: UpdateScore :exec
UPDATE club_score SET title = ?, composer = ?, arranger = ? WHERE id = ? AND club_id = ?;

-- name: DeleteScore :execrows
DELETE FROM club_score WHERE id = ? AND club_id = ?;

-- name: GetScore :one
SELECT * FROM club_score WHERE id = ? AND club_id = ?;

-- name: ListScores :many
SELECT sqlc.embed(s), (SELECT COUNT(*) FROM club_score_part p WHERE p.score_id = s.id) AS part_count
FROM club_score s WHERE s.club_id = ? ORDER BY s.title;

-- name: LockScore :one
SELECT id FROM club_score WHERE id = ? FOR UPDATE;

-- name: NextPosition :one
SELECT CAST(COALESCE(MAX(position) + 1, 0) AS SIGNED) FROM club_score_part WHERE score_id = ?;

-- name: CreatePart :exec
INSERT INTO club_score_part (id, score_id, name, section_fk, position, size_bytes, content) VALUES (?, ?, ?, ?, ?, ?, ?);

-- name: UpdatePart :exec
UPDATE club_score_part SET name = ?, section_fk = ? WHERE id = ? AND score_id = ?;

-- name: DeletePart :execrows
DELETE FROM club_score_part WHERE id = ? AND score_id = ?;

-- Lists of parts never load the PDF.
-- name: ListParts :many
SELECT id, score_id, name, section_fk, position, size_bytes FROM club_score_part WHERE score_id = ? ORDER BY position, name;

-- name: ListPartsOfClub :many
SELECT p.id, p.score_id, p.name, p.section_fk, p.position, p.size_bytes
FROM club_score_part p JOIN club_score s ON s.id = p.score_id
WHERE s.club_id = ? ORDER BY p.score_id, p.position, p.name;

-- name: HasPart :one
SELECT EXISTS(SELECT 1 FROM club_score_part p JOIN club_score s ON s.id = p.score_id WHERE p.id = ? AND p.score_id = ? AND s.club_id = ?);

-- name: GetContent :one
SELECT p.content FROM club_score_part p JOIN club_score s ON s.id = p.score_id WHERE p.id = ? AND s.club_id = ?;

-- name: Choose :exec
INSERT INTO club_score_part_choice (score_id, user_id, part_id) VALUES (?, ?, ?) ON DUPLICATE KEY UPDATE part_id = VALUES(part_id);

-- name: ListChoices :many
SELECT c.score_id, c.part_id FROM club_score_part_choice c JOIN club_score s ON s.id = c.score_id WHERE c.user_id = ? AND s.club_id = ?;
