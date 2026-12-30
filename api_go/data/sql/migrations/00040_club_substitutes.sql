-- +goose Up
-- Substitute requests (Aushilfen): a manager asks an external musician without
-- an account for one event. The link token is stored only as a SHA-256 hash.
-- club_substitute_part lists the archive parts released to exactly this request.
-- +goose StatementBegin
CREATE TABLE club_substitute_request (
    id           VARCHAR(36)   NOT NULL,
    event_id     VARCHAR(36)   NOT NULL,
    name         VARCHAR(120)  NOT NULL,
    instrument   VARCHAR(120)  NOT NULL,
    email        VARCHAR(254)  NULL,
    message      VARCHAR(1000) NULL,
    token_hash   CHAR(64)      NOT NULL,
    status       VARCHAR(16)   NOT NULL DEFAULT 'OPEN',
    comment      VARCHAR(500)  NULL,
    responded_at DATETIME      NULL,
    created_at   DATETIME      NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    UNIQUE KEY uniq_csr_token (token_hash),
    KEY idx_csr_event (event_id, created_at),
    CONSTRAINT fk_csr_event FOREIGN KEY (event_id) REFERENCES club_events (id) ON DELETE CASCADE
) COLLATE = utf8mb4_general_ci;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE TABLE club_substitute_part (
    request_id VARCHAR(36) NOT NULL,
    part_id    VARCHAR(36) NOT NULL,
    PRIMARY KEY (request_id, part_id),
    CONSTRAINT fk_csup_request FOREIGN KEY (request_id) REFERENCES club_substitute_request (id) ON DELETE CASCADE,
    CONSTRAINT fk_csup_part FOREIGN KEY (part_id) REFERENCES club_score_part (id) ON DELETE CASCADE
) COLLATE = utf8mb4_general_ci;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE club_substitute_part;
-- +goose StatementEnd
-- +goose StatementBegin
DROP TABLE club_substitute_request;
-- +goose StatementEnd
