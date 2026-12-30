-- +goose Up
-- Rehearsal preparation (Probenvorbereitung): practice hints per event. They
-- hang off the event, not off program rows: saving a program re-creates its
-- rows with new ids. The title is denormalized so a hint survives the deletion
-- of its archive score. section_fk NULL = meant for everybody.
-- +goose StatementBegin
CREATE TABLE club_rehearsal_hint (
    id         VARCHAR(36)   NOT NULL,
    event_id   VARCHAR(36)   NOT NULL,
    score_id   VARCHAR(36)   NULL,
    title      VARCHAR(255)  NOT NULL,
    section_fk VARCHAR(36)   NULL,
    bar_from   INT           NULL,
    bar_to     INT           NULL,
    hint_text  VARCHAR(1000) NOT NULL DEFAULT '',
    position   INT           NOT NULL DEFAULT 0,
    created_at DATETIME      NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    KEY idx_crh_event_position (event_id, position),
    CONSTRAINT fk_crh_event FOREIGN KEY (event_id) REFERENCES club_events (id) ON DELETE CASCADE,
    CONSTRAINT fk_crh_score FOREIGN KEY (score_id) REFERENCES club_score (id) ON DELETE SET NULL,
    CONSTRAINT fk_crh_section FOREIGN KEY (section_fk) REFERENCES club_section (id) ON DELETE SET NULL
) COLLATE = utf8mb4_general_ci;
-- +goose StatementEnd
-- Private per-member tick; never aggregated for the leadership.
-- +goose StatementBegin
CREATE TABLE club_rehearsal_hint_practiced (
    hint_id      VARCHAR(36)  NOT NULL,
    user_id      VARCHAR(255) NOT NULL,
    practiced_at DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (hint_id, user_id),
    CONSTRAINT fk_crhp_hint FOREIGN KEY (hint_id) REFERENCES club_rehearsal_hint (id) ON DELETE CASCADE
) COLLATE = utf8mb4_general_ci;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE club_rehearsal_hint_practiced;
-- +goose StatementEnd
-- +goose StatementBegin
DROP TABLE club_rehearsal_hint;
-- +goose StatementEnd
