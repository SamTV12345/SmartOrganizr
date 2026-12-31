-- +goose Up
-- The notes of a piece as MusicXML, read from photos or its PDF. music_xml keeps
-- the last good result while a new recognition is running or has failed.
-- +goose StatementBegin
CREATE TABLE note_score (
    note_id    VARCHAR(255) NOT NULL PRIMARY KEY,
    status     VARCHAR(16)  NOT NULL,
    error_code VARCHAR(16)  NOT NULL DEFAULT '',
    music_xml  LONGTEXT     NULL,
    updated_at DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    CONSTRAINT fk_note_score_element FOREIGN KEY (note_id) REFERENCES elements (id) ON DELETE CASCADE
) COLLATE = utf8mb4_general_ci;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE note_score;
-- +goose StatementEnd
