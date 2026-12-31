-- +goose Up
-- Deleting a folder deletes its pieces through the database. That failed as soon as
-- one of them was part of a concert.
-- +goose StatementBegin
ALTER TABLE note_in_concert DROP FOREIGN KEY note_in_concert_note_id_fk;
-- +goose StatementEnd
-- +goose StatementBegin
ALTER TABLE note_in_concert
    ADD CONSTRAINT note_in_concert_note_id_fk FOREIGN KEY (note_id_fk) REFERENCES elements (id) ON DELETE CASCADE;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE note_in_concert DROP FOREIGN KEY note_in_concert_note_id_fk;
-- +goose StatementEnd
-- +goose StatementBegin
ALTER TABLE note_in_concert
    ADD CONSTRAINT note_in_concert_note_id_fk FOREIGN KEY (note_id_fk) REFERENCES elements (id);
-- +goose StatementEnd
