-- +goose Up
-- Metronome tempo per piece and player. pdf_key addresses the PDF like in
-- sheet_annotation; rows are private to user_id.
-- +goose StatementBegin
CREATE TABLE note_tempo (
    user_id       VARCHAR(255) NOT NULL,
    pdf_key       VARCHAR(255) NOT NULL,
    bpm           INT          NOT NULL,
    beats_per_bar INT          NOT NULL,
    updated_at    DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (user_id, pdf_key),
    CONSTRAINT fk_note_tempo_user FOREIGN KEY (user_id) REFERENCES user (id) ON DELETE CASCADE
) COLLATE = utf8mb4_general_ci;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE note_tempo;
-- +goose StatementEnd
