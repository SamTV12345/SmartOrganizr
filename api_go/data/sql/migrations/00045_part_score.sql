-- +goose Up
-- Read notes can belong to a piece of a library or to a part in a club's archive. The id is
-- the one of the piece or the part; they go away together.
-- +goose StatementBegin
ALTER TABLE note_score DROP FOREIGN KEY fk_note_score_element;
-- +goose StatementEnd
-- +goose StatementBegin
ALTER TABLE note_score
    CHANGE COLUMN note_id id VARCHAR(255) NOT NULL,
    ADD COLUMN note_id VARCHAR(255) NULL,
    ADD COLUMN part_id VARCHAR(36) NULL;
-- +goose StatementEnd
-- +goose StatementBegin
UPDATE note_score SET note_id = id, updated_at = updated_at;
-- +goose StatementEnd
-- +goose StatementBegin
ALTER TABLE note_score
    ADD CONSTRAINT fk_note_score_element FOREIGN KEY (note_id) REFERENCES elements (id) ON DELETE CASCADE,
    ADD CONSTRAINT fk_note_score_part FOREIGN KEY (part_id) REFERENCES club_score_part (id) ON DELETE CASCADE;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM note_score WHERE note_id IS NULL;
-- +goose StatementEnd
-- +goose StatementBegin
ALTER TABLE note_score DROP FOREIGN KEY fk_note_score_element, DROP FOREIGN KEY fk_note_score_part;
-- +goose StatementEnd
-- +goose StatementBegin
ALTER TABLE note_score DROP COLUMN note_id, DROP COLUMN part_id;
-- +goose StatementEnd
-- +goose StatementBegin
ALTER TABLE note_score CHANGE COLUMN id note_id VARCHAR(255) NOT NULL;
-- +goose StatementEnd
-- +goose StatementBegin
ALTER TABLE note_score ADD CONSTRAINT fk_note_score_element FOREIGN KEY (note_id) REFERENCES elements (id) ON DELETE CASCADE;
-- +goose StatementEnd
