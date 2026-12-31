-- The context library owns authors, elements, concert, note_in_concert, mappe_tag and
-- inventory_*. Of elements, pdf_content is written by the context sheets; only the export
-- of a folder reads it here, since it is large.

-- name: GetElement :one
SELECT id, user_id_fk, type, parent, name, description, composer_id_fk, arranger_id_fk, number_of_pages,
       (pdf_content IS NOT NULL AND pdf_content <> '') AS has_pdf, creation_date, wikidata_id, composition_year, genre, inventory_no
FROM elements WHERE id = ? AND user_id_fk = ? AND type = ?;

-- name: FindNotes :many
SELECT id, user_id_fk, type, parent, name, description, composer_id_fk, arranger_id_fk, number_of_pages,
       (pdf_content IS NOT NULL AND pdf_content <> '') AS has_pdf, creation_date, wikidata_id, composition_year, genre, inventory_no
FROM elements WHERE type = 'note' AND id IN (sqlc.slice('ids'));

-- name: ListFolders :many
SELECT id, user_id_fk, type, parent, name, description, composer_id_fk, arranger_id_fk, number_of_pages,
       (pdf_content IS NOT NULL AND pdf_content <> '') AS has_pdf, creation_date, wikidata_id, composition_year, genre, inventory_no
FROM elements WHERE type = 'folder' AND user_id_fk = ? ORDER BY name;

-- name: SearchFolders :many
SELECT id, user_id_fk, type, parent, name, description, composer_id_fk, arranger_id_fk, number_of_pages,
       (pdf_content IS NOT NULL AND pdf_content <> '') AS has_pdf, creation_date, wikidata_id, composition_year, genre, inventory_no
FROM elements WHERE type = 'folder' AND user_id_fk = sqlc.arg(owner) AND name LIKE CONCAT('%', sqlc.arg(text), '%')
ORDER BY name, id LIMIT ? OFFSET ?;

-- name: CountFolders :one
SELECT COUNT(*) FROM elements WHERE type = 'folder' AND user_id_fk = sqlc.arg(owner) AND name LIKE CONCAT('%', sqlc.arg(text), '%');

-- name: ListChildren :many
SELECT id, user_id_fk, type, parent, name, description, composer_id_fk, arranger_id_fk, number_of_pages,
       (pdf_content IS NOT NULL AND pdf_content <> '') AS has_pdf, creation_date, wikidata_id, composition_year, genre, inventory_no
FROM elements WHERE parent = ? AND user_id_fk = ? ORDER BY name;

-- name: SearchNotes :many
SELECT id, user_id_fk, type, parent, name, description, composer_id_fk, arranger_id_fk, number_of_pages,
       (pdf_content IS NOT NULL AND pdf_content <> '') AS has_pdf, creation_date, wikidata_id, composition_year, genre, inventory_no
FROM elements WHERE type = 'note' AND parent IS NOT NULL AND user_id_fk = sqlc.arg(owner) AND name LIKE CONCAT('%', sqlc.arg(text), '%')
ORDER BY name, id LIMIT ? OFFSET ?;

-- name: CountNotes :one
SELECT COUNT(*) FROM elements
WHERE type = 'note' AND parent IS NOT NULL AND user_id_fk = sqlc.arg(owner) AND name LIKE CONCAT('%', sqlc.arg(text), '%');

-- name: ListNotesOfAuthor :many
SELECT id, user_id_fk, type, parent, name, description, composer_id_fk, arranger_id_fk, number_of_pages,
       (pdf_content IS NOT NULL AND pdf_content <> '') AS has_pdf, creation_date, wikidata_id, composition_year, genre, inventory_no
FROM elements WHERE type = 'note' AND user_id_fk = sqlc.arg(owner) AND (composer_id_fk = sqlc.arg(author) OR arranger_id_fk = sqlc.arg(author))
ORDER BY name;

-- name: CreateElement :exec
INSERT INTO elements (id, type, user_id_fk, parent, name, description, composer_id_fk, arranger_id_fk, number_of_pages,
                      wikidata_id, composition_year, genre, creation_date)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NOW());

-- name: UpdateFolder :exec
UPDATE elements SET name = ?, description = ?, parent = ? WHERE id = ? AND user_id_fk = ? AND type = 'folder';

-- name: UpdateNote :exec
UPDATE elements SET name = ?, description = ?, composer_id_fk = ?, arranger_id_fk = ?, number_of_pages = ?
WHERE id = ? AND user_id_fk = ? AND type = 'note';

-- name: MoveNotes :exec
UPDATE elements SET parent = sqlc.arg(folder) WHERE type = 'note' AND user_id_fk = sqlc.arg(owner) AND id IN (sqlc.slice('ids'));

-- name: DeleteElement :exec
DELETE FROM elements WHERE id = ? AND user_id_fk = ?;

-- name: ListPDFs :many
SELECT pdf_content FROM elements
WHERE parent = ? AND user_id_fk = ? AND type = 'note' AND pdf_content IS NOT NULL AND pdf_content <> ''
ORDER BY name;

-- ---- authors

-- name: GetAuthor :one
SELECT * FROM authors WHERE id = ? AND user_id_fk = ?;

-- name: FindAuthors :many
SELECT * FROM authors WHERE user_id_fk = ? AND id IN (sqlc.slice('ids'));

-- name: ListAuthors :many
SELECT * FROM authors WHERE user_id_fk = ? ORDER BY name;

-- name: SearchAuthors :many
SELECT * FROM authors
WHERE user_id_fk = sqlc.arg(owner) AND (name LIKE CONCAT('%', sqlc.arg(text), '%') OR extra_information LIKE CONCAT('%', sqlc.arg(text), '%'))
ORDER BY name, id LIMIT ? OFFSET ?;

-- name: CountAuthors :one
SELECT COUNT(*) FROM authors
WHERE user_id_fk = sqlc.arg(owner) AND (name LIKE CONCAT('%', sqlc.arg(text), '%') OR extra_information LIKE CONCAT('%', sqlc.arg(text), '%'));

-- name: SuggestAuthors :many
SELECT * FROM authors WHERE user_id_fk = sqlc.arg(owner) AND name LIKE CONCAT('%', sqlc.arg(text), '%') ORDER BY name LIMIT 10;

-- name: ListAuthorsNamed :many
SELECT * FROM authors WHERE user_id_fk = ? AND name = ?;

-- name: GetAuthorByWikidata :one
SELECT * FROM authors WHERE user_id_fk = ? AND wikidata_id = ?;

-- name: CreateAuthor :exec
INSERT INTO authors (id, name, extra_information, user_id_fk, wikidata_id, birth_year, death_year) VALUES (?, ?, ?, ?, ?, ?, ?);

-- name: UpdateAuthor :exec
UPDATE authors SET name = ?, extra_information = ?, wikidata_id = ?, birth_year = ?, death_year = ? WHERE id = ? AND user_id_fk = ?;

-- name: DeleteNotesComposedBy :exec
DELETE FROM elements WHERE composer_id_fk = ? AND user_id_fk = ? AND type = 'note';

-- name: ForgetArranger :exec
UPDATE elements SET arranger_id_fk = NULL WHERE arranger_id_fk = ? AND user_id_fk = ?;

-- name: DeleteAuthor :exec
DELETE FROM authors WHERE id = ? AND user_id_fk = ?;

-- ---- concerts

-- name: GetConcert :one
SELECT * FROM concert WHERE id = ? AND user_id_fk = ?;

-- name: ListConcerts :many
SELECT * FROM concert WHERE user_id_fk = ? ORDER BY due_date DESC;

-- name: ListConcertNotes :many
SELECT note_id_fk FROM note_in_concert WHERE concert_id_fk = ? ORDER BY place_in_concert;

-- name: CreateConcert :exec
INSERT INTO concert (id, title, description, location, due_date, hints, user_id_fk) VALUES (?, ?, ?, ?, ?, ?, ?);

-- name: UpdateConcert :exec
UPDATE concert SET title = ?, description = ?, location = ?, due_date = ?, hints = ? WHERE id = ? AND user_id_fk = ?;

-- name: DeleteConcert :exec
DELETE FROM concert WHERE id = ? AND user_id_fk = ?;

-- name: AddConcertNote :exec
INSERT INTO note_in_concert (concert_id_fk, note_id_fk, place_in_concert) VALUES (?, ?, ?);

-- name: DeleteConcertNotes :exec
DELETE FROM note_in_concert WHERE concert_id_fk = ?;

-- name: RemoveFromConcerts :exec
DELETE FROM note_in_concert WHERE note_id_fk IN (sqlc.slice('ids'));

-- ---- inventory

-- name: GetSweep :one
SELECT s.*, e.name AS folder_name FROM inventory_sweep s JOIN elements e ON e.id = s.folder_fk WHERE s.id = ? AND s.user_fk = ?;

-- Timestamps have no fractions of a second, so the start decides among equals.
-- name: ListCompletedSweeps :many
SELECT s.*, e.name AS folder_name FROM inventory_sweep s JOIN elements e ON e.id = s.folder_fk
WHERE s.user_fk = ? AND s.completed_at IS NOT NULL
ORDER BY s.completed_at DESC, s.started_at DESC;

-- name: ListSightings :many
SELECT * FROM inventory_sighting WHERE sweep_fk IN (sqlc.slice('sweeps'));

-- name: CreateSweep :exec
INSERT INTO inventory_sweep (id, folder_fk, user_fk) VALUES (?, ?, ?);

-- name: CompleteSweep :exec
UPDATE inventory_sweep SET completed_at = CURRENT_TIMESTAMP WHERE id = ?;

-- name: CancelSweep :execrows
DELETE FROM inventory_sweep WHERE id = ? AND user_fk = ? AND completed_at IS NULL;

-- name: CreateSighting :execrows
INSERT IGNORE INTO inventory_sighting (sweep_fk, note_fk, matched_via, confidence, incomplete) VALUES (?, ?, ?, ?, ?);

-- name: ListLastSeen :many
SELECT i.note_fk, s.folder_fk, s.completed_at, e.name AS folder_name
FROM inventory_sighting i
         JOIN inventory_sweep s ON s.id = i.sweep_fk AND s.completed_at IS NOT NULL
         JOIN elements e ON e.id = s.folder_fk
WHERE i.note_fk IN (sqlc.slice('notes'))
ORDER BY s.completed_at DESC, s.started_at DESC;

-- name: GetNumber :one
SELECT inventory_no FROM elements WHERE id = ? AND user_id_fk = ?;

-- name: GiveNumber :exec
UPDATE elements e
SET e.inventory_no = (SELECT next.free FROM (SELECT COALESCE(MAX(taken.inventory_no), 0) + 1 AS free FROM elements taken WHERE taken.user_id_fk = sqlc.arg(owner)) AS next)
WHERE e.id = sqlc.arg(id) AND e.user_id_fk = sqlc.arg(owner) AND e.inventory_no IS NULL;

-- name: GetNoteByNumber :one
SELECT id FROM elements WHERE user_id_fk = ? AND inventory_no = ? AND type = 'note';

-- name: DeleteTag :exec
DELETE FROM mappe_tag WHERE folder_fk = ?;

-- name: CreateTag :exec
INSERT INTO mappe_tag (tag_id, folder_fk, user_fk) VALUES (?, ?, ?);

-- name: GetTag :one
SELECT folder_fk FROM mappe_tag WHERE tag_id = ? AND user_fk = ?;
