-- The context identity owns the table user.

-- name: FindUser :one
SELECT id, side_bar_collapsed, username, email, firstname, lastname, telephoneNumber, profile_picture FROM user WHERE id = ?;

-- name: FindUsers :many
SELECT id, username, email, firstname, lastname, telephoneNumber FROM user WHERE id IN (sqlc.slice('ids'));

-- name: FindUserByEmail :one
SELECT id, side_bar_collapsed, username, email, firstname, lastname, telephoneNumber, profile_picture FROM user WHERE email = ?;

-- name: CreateUser :exec
INSERT INTO user (id, username, side_bar_collapsed, email, firstname, lastname, telephoneNumber) VALUES (?, ?, ?, ?, ?, ?, ?);

-- name: UpdateUser :exec
UPDATE user SET username = ?, side_bar_collapsed = ?, email = ?, firstname = ?, lastname = ?, telephoneNumber = ? WHERE id = ?;

-- name: SetPicture :exec
UPDATE user SET profile_picture = ? WHERE id = ?;

-- name: GetFeedToken :one
SELECT ical_feed_token FROM user WHERE id = ?;

-- name: SetFeedToken :exec
UPDATE user SET ical_feed_token = ? WHERE id = ?;

-- name: FindUserByFeedToken :one
SELECT id FROM user WHERE ical_feed_token = ?;
