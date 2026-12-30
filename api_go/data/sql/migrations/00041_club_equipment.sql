-- +goose Up
-- Club equipment (Vereinsinventar): instruments, uniforms and other items owned
-- by the club, plus their loan history. Not to be confused with the sheet music
-- inventory (inventory_sweep / inventory_sighting).
-- +goose StatementBegin
CREATE TABLE club_equipment (
    id               VARCHAR(36)   NOT NULL,
    club_id          VARCHAR(255)  NOT NULL,
    kind             VARCHAR(16)   NOT NULL,
    name             VARCHAR(255)  NOT NULL,
    manufacturer     VARCHAR(255)  NULL,
    serial_number    VARCHAR(255)  NULL,
    inventory_number VARCHAR(100)  NULL,
    size             VARCHAR(50)   NULL,
    condition_note   VARCHAR(1000) NULL,
    next_maintenance DATE          NULL,
    retired          TINYINT(1)    NOT NULL DEFAULT 0,
    created_at       DATETIME      NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    UNIQUE KEY uniq_club_equipment_number (club_id, inventory_number),
    CONSTRAINT fk_club_equipment_club FOREIGN KEY (club_id) REFERENCES clubs (id) ON DELETE CASCADE
) COLLATE = utf8mb4_general_ci;
-- +goose StatementEnd
-- borrower_name is a snapshot, so a loan stays readable after the member left
-- the club or their account is gone. open_marker is 1 while the item is out and
-- NULL afterwards; the unique key therefore allows one open loan per item.
-- +goose StatementBegin
CREATE TABLE club_equipment_loan (
    id            VARCHAR(36)  NOT NULL,
    equipment_id  VARCHAR(36)  NOT NULL,
    user_id       VARCHAR(255) NULL,
    borrower_name VARCHAR(255) NOT NULL,
    lent_on       DATE         NOT NULL,
    due_on        DATE         NULL,
    returned_on   DATE         NULL,
    note          VARCHAR(500) NULL,
    created_at    DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
    open_marker   TINYINT GENERATED ALWAYS AS (IF(returned_on IS NULL, 1, NULL)) STORED,
    PRIMARY KEY (id),
    UNIQUE KEY uniq_club_equipment_open_loan (equipment_id, open_marker),
    KEY idx_club_equipment_loan_user (user_id),
    CONSTRAINT fk_cel_equipment FOREIGN KEY (equipment_id) REFERENCES club_equipment (id) ON DELETE CASCADE,
    CONSTRAINT fk_cel_user FOREIGN KEY (user_id) REFERENCES user (id) ON DELETE SET NULL
) COLLATE = utf8mb4_general_ci;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE club_equipment_loan;
-- +goose StatementEnd
-- +goose StatementBegin
DROP TABLE club_equipment;
-- +goose StatementEnd
