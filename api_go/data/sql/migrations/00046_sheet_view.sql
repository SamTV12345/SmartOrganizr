-- +goose Up
-- How a player wants to see the read notes of a sheet, the same on every device. pdf_key
-- addresses the sheet like in note_tempo; rows are private to user_id.
-- +goose StatementBegin
CREATE TABLE sheet_view (
    user_id     VARCHAR(255) NOT NULL,
    pdf_key     VARCHAR(255) NOT NULL,
    written_for VARCHAR(16)  NOT NULL,
    played_on   VARCHAR(16)  NOT NULL,
    octaves     INT          NOT NULL,
    read_notes  TINYINT(1)   NOT NULL,
    updated_at  DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (user_id, pdf_key),
    CONSTRAINT fk_sheet_view_user FOREIGN KEY (user_id) REFERENCES user (id) ON DELETE CASCADE
) COLLATE = utf8mb4_general_ci;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE sheet_view;
-- +goose StatementEnd
