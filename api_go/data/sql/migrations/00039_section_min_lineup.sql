-- +goose Up
-- Minimum lineup per instrument section (Register) for the lineup check of
-- upcoming events. NULL = section is not checked. See docs/lineup-check.md.
-- +goose StatementBegin
ALTER TABLE club_section ADD COLUMN min_lineup INT NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE club_section DROP COLUMN min_lineup;
-- +goose StatementEnd
