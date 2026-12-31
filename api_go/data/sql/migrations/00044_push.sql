-- +goose Up
-- Devices that get push notifications. The id is a hash of the endpoint, which is too
-- long for a key. The key pair identifies this server to the push services; it is made
-- once, because devices only accept messages signed with the key they subscribed with.
-- +goose StatementBegin
CREATE TABLE push_subscription (
    id         CHAR(64)      NOT NULL PRIMARY KEY,
    user_id    VARCHAR(255)  NOT NULL,
    endpoint   VARCHAR(1024) NOT NULL,
    p256dh     VARCHAR(255)  NOT NULL,
    auth       VARCHAR(255)  NOT NULL,
    language   VARCHAR(8)    NOT NULL,
    events     BOOLEAN       NOT NULL,
    messages   BOOLEAN       NOT NULL,
    created_at DATETIME      NOT NULL DEFAULT CURRENT_TIMESTAMP,
    KEY idx_push_subscription_user (user_id),
    CONSTRAINT fk_push_subscription_user FOREIGN KEY (user_id) REFERENCES user (id) ON DELETE CASCADE
) COLLATE = utf8mb4_general_ci;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE TABLE push_key (
    id          TINYINT      NOT NULL PRIMARY KEY,
    public_key  VARCHAR(255) NOT NULL,
    private_key VARCHAR(255) NOT NULL
) COLLATE = utf8mb4_general_ci;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE push_subscription;
-- +goose StatementEnd
-- +goose StatementBegin
DROP TABLE push_key;
-- +goose StatementEnd
