-- The context clubs owns clubs, address, club_participant, club_section, club_invitation,
-- club_pinboard_post, club_file, club_poll*, club_equipment*.

-- name: GetClub :one
SELECT sqlc.embed(clubs), sqlc.embed(address) FROM clubs JOIN address ON address.id = clubs.address_id WHERE clubs.id = ?;

-- name: ListClubsOfMember :many
SELECT sqlc.embed(clubs), sqlc.embed(address)
FROM clubs
         JOIN address ON address.id = clubs.address_id
         JOIN club_participant p ON p.club_id = clubs.id
WHERE p.user_id = ?;

-- name: CreateAddress :exec
INSERT INTO address (id, street, house_number, location, postal_code, country) VALUES (?, ?, ?, ?, ?, ?);

-- name: UpdateAddress :exec
UPDATE address SET street = ?, house_number = ?, location = ?, postal_code = ?, country = ?
WHERE id = (SELECT address_id FROM clubs WHERE clubs.id = ?);

-- name: DeleteAddress :exec
DELETE FROM address WHERE id = ?;

-- name: CreateClub :exec
INSERT INTO clubs (id, name, address_id, club_type, dates_visible_for_all_members, members_can_send_messages,
                   feedback_visibility, reason_visibility, confirmed_representative)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: UpdateClub :exec
UPDATE clubs
SET name = ?, club_type = ?, dates_visible_for_all_members = ?, members_can_send_messages = ?,
    feedback_visibility = ?, reason_visibility = ?
WHERE id = ?;

-- Everything else of a club goes with it (ON DELETE CASCADE).
-- name: DeleteClub :exec
DELETE FROM clubs WHERE id = ?;

-- name: DeleteInvitationsOfClub :exec
DELETE FROM club_invitation WHERE club_id = ?;

-- name: DeleteMembersOfClub :exec
DELETE FROM club_participant WHERE club_id = ?;

-- ---- members

-- name: AddMember :exec
INSERT IGNORE INTO club_participant (user_id, club_id, role) VALUES (?, ?, ?);

-- name: GetMember :one
SELECT sqlc.embed(p), s.name AS section_name
FROM club_participant p LEFT JOIN club_section s ON s.id = p.section_fk
WHERE p.club_id = ? AND p.user_id = ?;

-- name: ListMembers :many
SELECT sqlc.embed(p), s.name AS section_name
FROM club_participant p LEFT JOIN club_section s ON s.id = p.section_fk
WHERE p.club_id = ?;

-- name: ListMembershipsOf :many
SELECT sqlc.embed(p), s.name AS section_name
FROM club_participant p LEFT JOIN club_section s ON s.id = p.section_fk
WHERE p.user_id = ?;

-- name: LockMembers :many
SELECT * FROM club_participant WHERE club_id = ? FOR UPDATE;

-- name: UpdateMember :exec
UPDATE club_participant SET role = ?, authorized = ?, section_fk = ?, section_leader = ? WHERE club_id = ? AND user_id = ?;

-- name: DeleteMember :exec
DELETE FROM club_participant WHERE club_id = ? AND user_id = ?;

-- ---- sections

-- name: CreateSection :exec
INSERT INTO club_section (id, club_id, name) VALUES (?, ?, ?);

-- name: GetSection :one
SELECT * FROM club_section WHERE id = ? AND club_id = ?;

-- name: ListSections :many
SELECT s.id, s.name, s.min_lineup, COUNT(p.user_id) AS member_count
FROM club_section s LEFT JOIN club_participant p ON p.section_fk = s.id
WHERE s.club_id = ?
GROUP BY s.id, s.name, s.min_lineup
ORDER BY s.name;

-- name: RenameSection :exec
UPDATE club_section SET name = ? WHERE id = ? AND club_id = ?;

-- name: SetMinLineup :exec
UPDATE club_section SET min_lineup = ? WHERE id = ? AND club_id = ?;

-- name: DeleteSection :exec
DELETE FROM club_section WHERE id = ? AND club_id = ?;

-- ---- invitations

-- name: CreateInvitation :exec
INSERT INTO club_invitation (token, club_id, invited_email, invited_by_user_id, expires_at) VALUES (?, ?, ?, ?, ?);

-- name: GetInvitation :one
SELECT * FROM club_invitation WHERE token = ?;

-- name: ListPendingInvitations :many
SELECT * FROM club_invitation
WHERE club_id = ? AND accepted_at IS NULL AND expires_at > sqlc.arg(now)
ORDER BY created_at DESC;

-- name: DeleteInvitation :execrows
DELETE FROM club_invitation WHERE token = ? AND club_id = ?;

-- name: AcceptInvitation :execrows
UPDATE club_invitation SET accepted_at = ? WHERE token = ? AND accepted_at IS NULL;

-- ---- pinboard

-- name: CreatePost :exec
INSERT INTO club_pinboard_post (id, club_id, author_user_id, title, body, pinned) VALUES (?, ?, ?, ?, ?, ?);

-- name: UpdatePost :exec
UPDATE club_pinboard_post SET title = ?, body = ?, pinned = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ? AND club_id = ?;

-- name: DeletePost :exec
DELETE FROM club_pinboard_post WHERE id = ? AND club_id = ?;

-- name: GetPost :one
SELECT * FROM club_pinboard_post WHERE id = ? AND club_id = ?;

-- Posts written in the same second need the id, otherwise pages overlap and skip some.
-- name: ListPosts :many
SELECT * FROM club_pinboard_post WHERE club_id = ? ORDER BY pinned DESC, created_at DESC, id DESC LIMIT ? OFFSET ?;

-- name: ListRecentPosts :many
SELECT sqlc.embed(post), clubs.name AS club_name
FROM club_pinboard_post post
         JOIN club_participant p ON p.club_id = post.club_id AND p.user_id = ?
         JOIN clubs ON clubs.id = post.club_id
ORDER BY post.created_at DESC, post.id DESC
LIMIT ?;

-- ---- files

-- name: CreateFile :exec
INSERT INTO club_file (id, club_id, name, mime_type, size_bytes, content, uploaded_by_user_id) VALUES (?, ?, ?, ?, ?, ?, ?);

-- name: GetFile :one
SELECT * FROM club_file WHERE id = ? AND club_id = ?;

-- name: ListFiles :many
SELECT id, club_id, name, mime_type, size_bytes, uploaded_by_user_id, created_at FROM club_file WHERE club_id = ? ORDER BY created_at DESC;

-- name: DeleteFile :exec
DELETE FROM club_file WHERE id = ? AND club_id = ?;

-- ---- polls

-- name: CreatePoll :exec
INSERT INTO club_poll (id, club_id, question, created_by_user_id, multiple_choice, closes_at) VALUES (?, ?, ?, ?, ?, ?);

-- name: CreatePollOption :exec
INSERT INTO club_poll_option (id, poll_id, label, position) VALUES (?, ?, ?, ?);

-- name: GetPoll :one
SELECT * FROM club_poll WHERE id = ? AND club_id = ?;

-- name: ListPolls :many
SELECT * FROM club_poll WHERE club_id = ? ORDER BY created_at DESC;

-- name: ListPollOptions :many
SELECT o.id, o.poll_id, o.label, o.position,
       (SELECT COUNT(*) FROM club_poll_vote v WHERE v.option_id = o.id)                                       AS votes,
       (SELECT COUNT(*) FROM club_poll_vote v WHERE v.option_id = o.id AND v.user_id = sqlc.arg(viewer)) > 0 AS chosen
FROM club_poll_option o
WHERE o.poll_id IN (sqlc.slice('polls'))
ORDER BY o.position, o.id;

-- name: DeleteVotes :exec
DELETE FROM club_poll_vote WHERE poll_id = ? AND user_id = ?;

-- name: CreateVote :exec
INSERT INTO club_poll_vote (poll_id, option_id, user_id) VALUES (?, ?, ?);

-- name: ClosePoll :exec
UPDATE club_poll SET closed = 1 WHERE id = ? AND club_id = ?;

-- name: DeletePoll :execrows
DELETE FROM club_poll WHERE id = ? AND club_id = ?;

-- ---- equipment

-- name: ListItems :many
SELECT sqlc.embed(e), l.id AS loan_id, l.user_id, l.borrower_name, l.lent_on, l.due_on, l.note AS loan_note
FROM club_equipment e LEFT JOIN club_equipment_loan l ON l.equipment_id = e.id AND l.returned_on IS NULL
WHERE e.club_id = ?
ORDER BY e.retired, e.name, e.inventory_number, e.id;

-- name: GetItem :one
SELECT sqlc.embed(e), l.id AS loan_id, l.user_id, l.borrower_name, l.lent_on, l.due_on, l.note AS loan_note
FROM club_equipment e LEFT JOIN club_equipment_loan l ON l.equipment_id = e.id AND l.returned_on IS NULL
WHERE e.id = ? AND e.club_id = ?;

-- name: CreateItem :exec
INSERT INTO club_equipment (id, club_id, kind, name, manufacturer, serial_number, inventory_number, size, condition_note, next_maintenance, retired)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: UpdateItem :exec
UPDATE club_equipment
SET kind = ?, name = ?, manufacturer = ?, serial_number = ?, inventory_number = ?, size = ?, condition_note = ?, next_maintenance = ?, retired = ?
WHERE id = ? AND club_id = ?;

-- Lending and retiring lock the item, so that they do not happen at once.
-- name: LockItem :one
SELECT retired FROM club_equipment WHERE id = ? AND club_id = ? FOR UPDATE;

-- name: CountOpenLoans :one
SELECT COUNT(*) FROM club_equipment_loan WHERE equipment_id = ? AND returned_on IS NULL;

-- name: CreateLoan :exec
INSERT INTO club_equipment_loan (id, equipment_id, user_id, borrower_name, lent_on, due_on, note) VALUES (?, ?, ?, ?, ?, ?, ?);

-- name: GetLoan :one
SELECT l.* FROM club_equipment_loan l JOIN club_equipment e ON e.id = l.equipment_id
WHERE l.id = ? AND l.equipment_id = ? AND e.club_id = ?;

-- name: ListLoans :many
SELECT l.* FROM club_equipment_loan l JOIN club_equipment e ON e.id = l.equipment_id
WHERE l.equipment_id = ? AND e.club_id = ?
ORDER BY l.returned_on IS NULL DESC, l.lent_on DESC, l.created_at DESC;

-- name: ListBorrowed :many
SELECT sqlc.embed(e), sqlc.embed(l) FROM club_equipment_loan l JOIN club_equipment e ON e.id = l.equipment_id
WHERE e.club_id = ? AND l.user_id = ?
ORDER BY l.returned_on IS NULL DESC, l.lent_on DESC, l.created_at DESC;

-- name: ReturnLoan :execrows
UPDATE club_equipment_loan SET returned_on = ? WHERE id = ? AND returned_on IS NULL;
