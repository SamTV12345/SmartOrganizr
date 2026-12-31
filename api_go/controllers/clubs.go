package controllers

import (
	"api_go/auth"
	"api_go/clubs/domain"
	"api_go/clubs/services"
	"api_go/controllers/dto"
	"api_go/kernel"
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
)

// Clubs is the HTTP side of clubs, their members and what they keep together.
type Clubs struct {
	Clubs       *services.Clubs
	Members     *services.Members
	Sections    *services.Sections
	Invitations *services.Invitations
	Board       *services.Board
	Files       *services.Files
	Polls       *services.Polls
	Equipment   *services.Equipment
}

func member(c fiber.Ctx) kernel.UserID { return kernel.UserID(c.Params("memberUserId")) }

func section(c fiber.Ctx) kernel.SectionID { return kernel.SectionID(c.Params("sectionId")) }

func clubDto(club domain.Club) dto.ClubDto {
	return dto.ClubDto{ID: string(club.ID), BaseClubFields: dto.BaseClubFields{
		Name: club.Name, ClubType: club.Type, Location: club.Address.Location, Country: club.Address.Country, Street: club.Address.Street,
		PostalCode: club.Address.PostalCode, HouseNumber: club.Address.HouseNumber, DatesVisibleForAllMember: club.DatesVisibleForAll,
		MembersCanSendMessages: club.MembersCanSendMessages, FeedbackVisibility: club.FeedbackVisibility,
		ReasonVisibility: club.ReasonVisibility, ConfirmedRepresentative: club.ConfirmedRepresentative,
	}}
}

func clubFrom(id kernel.ClubID, in dto.ClubPostDto) domain.Club {
	return domain.Club{
		ID: id, Name: in.Name, Type: in.ClubType,
		Address:            domain.Address{Street: in.Street, HouseNumber: in.HouseNumber, Location: in.Location, PostalCode: in.PostalCode, Country: in.Country},
		DatesVisibleForAll: in.DatesVisibleForAllMember, MembersCanSendMessages: in.MembersCanSendMessages,
		FeedbackVisibility: in.FeedbackVisibility, ReasonVisibility: in.ReasonVisibility, ConfirmedRepresentative: in.ConfirmedRepresentative,
	}
}

// GetAllClubsForMe godoc
// @Summary  List clubs the current user belongs to
// @Tags     clubs
// @Produce  json
// @Param    userId  path  string  true  "User ID"
// @Success  200  {array}  dto.ClubDto
// @Router   /v1/clubs/{userId} [get]
func (h Clubs) GetAllClubsForMe(c fiber.Ctx) error {
	clubs, err := h.Clubs.Mine(c.Context(), user(c))
	return answer(c, each(clubs, clubDto), err)
}

// PostClub godoc
// @Summary  Create a new club (with the current user as admin)
// @Tags     clubs
// @Accept   json
// @Produce  json
// @Param    body  body  dto.ClubPostDto  true  "Club payload"
// @Success  200   {object} dto.ClubDto
// @Router   /v1/clubs [post]
func (h Clubs) PostClub(c fiber.Ctx) error {
	in, err := body[dto.ClubPostDto](c)
	if err != nil {
		return err
	}
	founded, err := h.Clubs.Found(c.Context(), user(c), clubFrom("", in))
	return answer(c, clubDto(founded), err)
}

// UpdateClub godoc
// @Summary  Update a club's settings (manager only)
// @Tags     clubs
// @Accept   json
// @Produce  json
// @Param    clubId  path  string           true  "Club ID"
// @Param    body    body  dto.ClubPostDto  true  "Club settings payload"
// @Success  200     {object} dto.ClubDto
// @Router   /v1/clubs/{clubId} [patch]
func (h Clubs) UpdateClub(c fiber.Ctx) error {
	in, err := body[dto.ClubPostDto](c)
	if err != nil {
		return err
	}
	changed, err := h.Clubs.Change(c.Context(), user(c), clubFrom(club(c), in))
	return answer(c, clubDto(changed), err)
}

// DeleteClub godoc
// @Summary  Delete a club and all of its data (LEITER only)
// @Tags     clubs
// @Param    clubId  path  string  true  "Club ID"
// @Success  204
// @Router   /v1/clubs/{clubId} [delete]
func (h Clubs) DeleteClub(c fiber.Ctx) error {
	return noContent(c, h.Clubs.Delete(c.Context(), user(c), club(c)))
}

// GetMyClubPermissions godoc
// @Summary  Get the current user's permissions inside a club
// @Tags     clubs
// @Produce  json
// @Param    clubId  path  string  true  "Club ID"
// @Success  200     {object} dto.ClubPermissionsDto
// @Router   /v1/clubs/{clubId}/me/permissions [get]
func (h Clubs) GetMyClubPermissions(c fiber.Ctx) error {
	membership, err := h.Members.Membership(c.Context(), club(c), user(c))
	return answer(c, permissionsDto(membership), err)
}

func permissionsDto(m domain.Membership) dto.ClubPermissionsDto {
	write := make(map[string]bool, len(domain.Areas))
	for _, area := range domain.Areas {
		write[string(area)] = m.Role.MayWrite(area)
	}
	return dto.ClubPermissionsDto{
		Role: string(m.Role), CanManageRoles: m.Role.Manages(), CanInviteMember: m.Role.MayInvite(), CanManageEvents: m.Role.Manages(),
		// Who leads a section manages its events, without being an event manager of the whole club.
		CanManageSectionEvents: m.LeadsSection && m.Section != "", MySectionID: string(m.Section), SectionWrite: write,
	}
}

// GetClubMembers godoc
// @Summary  List members of a club
// @Tags     clubs
// @Produce  json
// @Param    clubId  path  string  true  "Club ID"
// @Success  200     {array}  dto.ClubMemberDto
// @Router   /v1/clubs/{clubId}/members [get]
func (h Clubs) GetClubMembers(c fiber.Ctx) error {
	members, err := h.Members.List(c.Context(), club(c), user(c))
	return answer(c, each(members, func(m domain.Member) dto.ClubMemberDto {
		return dto.ClubMemberDto{
			UserID: string(m.User), Username: m.Person.Username, Email: m.Person.Email, Firstname: m.Person.Firstname, Lastname: m.Person.Lastname,
			Role: string(m.Role), Authorized: m.Authorized, SectionID: string(m.Section), SectionName: m.SectionName, SectionLeader: m.LeadsSection,
		}
	}), err)
}

// ExportClubMembersCSV godoc
// @Summary  Download club members as CSV
// @Tags     clubs
// @Produce  text/csv
// @Param    clubId  path  string  true  "Club ID"
// @Success  200     {file} file
// @Router   /v1/clubs/{clubId}/members/export [get]
func (h Clubs) ExportClubMembersCSV(c fiber.Ctx) error {
	members, err := h.Members.List(c.Context(), club(c), user(c))
	if err != nil {
		return problem(c, err)
	}
	rows := [][]string{{"Vorname", "Nachname", "E-Mail", "Mobiltelefon", "Geburtstag", "Land", "Postleitzahl", "Ort", "Straße", "Leiter", "Aktiv", "Registriert", "Id"}}
	for _, m := range members {
		rows = append(rows, []string{
			m.Person.Firstname, m.Person.Lastname, m.Person.Email, m.Person.Phone, "", "", "", "", "",
			yesNo(m.Role == domain.Leader), yesNo(true), yesNo(m.Person.Email != ""), string(m.User),
		})
	}
	var file bytes.Buffer
	writer := csv.NewWriter(&file)
	writer.Comma = ';'
	if err := writer.WriteAll(rows); err != nil {
		return problem(c, err)
	}
	c.Set("Content-Type", "text/csv; charset=utf-8")
	c.Set("Content-Disposition", "attachment; filename=Mitglieder.csv")
	return c.Send(file.Bytes())
}

func yesNo(value bool) string {
	if value {
		return "Ja"
	}
	return "Nein"
}

// PatchClubMemberRole godoc
// @Summary  Change a club member's role
// @Tags     clubs
// @Accept   json
// @Param    clubId        path  string                      true  "Club ID"
// @Param    memberUserId  path  string                      true  "Member user ID"
// @Param    body          body  dto.ClubMemberRolePatchDto  true  "Role payload"
// @Success  204
// @Router   /v1/clubs/{clubId}/members/{memberUserId}/role [patch]
func (h Clubs) PatchClubMemberRole(c fiber.Ctx) error {
	in, err := body[dto.ClubMemberRolePatchDto](c)
	if err != nil {
		return err
	}
	return noContent(c, h.Members.ChangeRole(c.Context(), club(c), user(c), member(c), in.Role))
}

// PatchClubMemberAuthorized godoc
// @Summary  Grant or revoke a member's "authorized" flag (managers only)
// @Tags     clubs
// @Accept   json
// @Param    clubId        path  string                            true  "Club ID"
// @Param    memberUserId  path  string                            true  "Member user ID"
// @Param    body          body  dto.ClubMemberAuthorizedPatchDto  true  "Authorized payload"
// @Success  204
// @Router   /v1/clubs/{clubId}/members/{memberUserId}/authorized [patch]
func (h Clubs) PatchClubMemberAuthorized(c fiber.Ctx) error {
	in, err := body[dto.ClubMemberAuthorizedPatchDto](c)
	if err != nil {
		return err
	}
	if in.Authorized == nil {
		return badRequest(errors.New("authorized is required"))
	}
	return noContent(c, h.Members.Authorize(c.Context(), club(c), user(c), member(c), *in.Authorized))
}

// PatchClubMemberSection godoc
// @Summary  Assign a member to a section and set the Registerführer flag (managers only)
// @Tags     clubs
// @Accept   json
// @Param    clubId        path  string                         true  "Club ID"
// @Param    memberUserId  path  string                         true  "Member user ID"
// @Param    body          body  dto.ClubMemberSectionPatchDto  true  "Section assignment"
// @Success  204
// @Router   /v1/clubs/{clubId}/members/{memberUserId}/section [patch]
func (h Clubs) PatchClubMemberSection(c fiber.Ctx) error {
	in, err := body[dto.ClubMemberSectionPatchDto](c)
	if err != nil {
		return err
	}
	var to kernel.SectionID
	if in.SectionID != nil {
		to = kernel.SectionID(*in.SectionID)
	}
	return noContent(c, h.Sections.Assign(c.Context(), club(c), user(c), member(c), to, in.SectionLeader))
}

// DeleteClubMember godoc
// @Summary  Remove a member from a club (managers only)
// @Tags     clubs
// @Param    clubId        path  string  true  "Club ID"
// @Param    memberUserId  path  string  true  "Member user ID"
// @Success  204
// @Router   /v1/clubs/{clubId}/members/{memberUserId} [delete]
func (h Clubs) DeleteClubMember(c fiber.Ctx) error {
	return noContent(c, h.Members.Remove(c.Context(), club(c), user(c), member(c)))
}

// LeaveClub godoc
// @Summary  Leave a club (the last LEITER must transfer the role first)
// @Tags     clubs
// @Param    clubId  path  string  true  "Club ID"
// @Success  204
// @Router   /v1/clubs/{clubId}/members/me [delete]
func (h Clubs) LeaveClub(c fiber.Ctx) error {
	return noContent(c, h.Members.Leave(c.Context(), club(c), user(c)))
}

// GetClubSections godoc
// @Summary  List a club's instrument sections (Register)
// @Tags     clubs
// @Produce  json
// @Param    clubId  path  string  true  "Club ID"
// @Success  200     {array}  dto.ClubSectionDto
// @Router   /v1/clubs/{clubId}/sections [get]
func (h Clubs) GetClubSections(c fiber.Ctx) error {
	sections, err := h.Sections.List(c.Context(), club(c), user(c))
	return answer(c, each(sections, sectionDto), err)
}

func sectionDto(s domain.Section) dto.ClubSectionDto {
	return dto.ClubSectionDto{ID: string(s.ID), Name: s.Name, MemberCount: s.Members, MinLineup: s.MinLineup}
}

// PostClubSection godoc
// @Summary  Create a section (managers only)
// @Tags     clubs
// @Accept   json
// @Produce  json
// @Param    clubId  path  string                    true  "Club ID"
// @Param    body    body  dto.ClubSectionUpsertDto  true  "Section payload"
// @Success  200     {object}  dto.ClubSectionDto
// @Router   /v1/clubs/{clubId}/sections [post]
func (h Clubs) PostClubSection(c fiber.Ctx) error {
	in, err := body[dto.ClubSectionUpsertDto](c)
	if err != nil {
		return err
	}
	created, err := h.Sections.Create(c.Context(), club(c), user(c), in.Name)
	return answer(c, sectionDto(created), err)
}

// PutClubSection godoc
// @Summary  Rename a section (managers only)
// @Tags     clubs
// @Accept   json
// @Param    clubId     path  string                    true  "Club ID"
// @Param    sectionId  path  string                    true  "Section ID"
// @Param    body       body  dto.ClubSectionUpsertDto  true  "Section payload"
// @Success  204
// @Router   /v1/clubs/{clubId}/sections/{sectionId} [put]
func (h Clubs) PutClubSection(c fiber.Ctx) error {
	in, err := body[dto.ClubSectionUpsertDto](c)
	if err != nil {
		return err
	}
	return noContent(c, h.Sections.Rename(c.Context(), club(c), user(c), section(c), in.Name))
}

// PutClubSectionMinLineup godoc
// @Summary  Set the minimum lineup of a section, null = no check (managers only)
// @Tags     clubs
// @Accept   json
// @Param    clubId     path  string                       true  "Club ID"
// @Param    sectionId  path  string                       true  "Section ID"
// @Param    body       body  dto.ClubSectionMinLineupDto  true  "Minimum lineup"
// @Success  204
// @Router   /v1/clubs/{clubId}/sections/{sectionId}/min-lineup [put]
func (h Clubs) PutClubSectionMinLineup(c fiber.Ctx) error {
	in, err := body[dto.ClubSectionMinLineupDto](c)
	if err != nil {
		return err
	}
	return noContent(c, h.Sections.SetMinLineup(c.Context(), club(c), user(c), section(c), in.MinLineup))
}

// DeleteClubSection godoc
// @Summary  Delete a section (managers only; members/events fall back to whole-club)
// @Tags     clubs
// @Param    clubId     path  string  true  "Club ID"
// @Param    sectionId  path  string  true  "Section ID"
// @Success  204
// @Router   /v1/clubs/{clubId}/sections/{sectionId} [delete]
func (h Clubs) DeleteClubSection(c fiber.Ctx) error {
	return noContent(c, h.Sections.Delete(c.Context(), club(c), user(c), section(c)))
}

// InviteClubMembers godoc
// @Summary  Invite users by email to a club
// @Tags     clubs
// @Accept   json
// @Produce  json
// @Param    clubId  path  string                true  "Club ID"
// @Param    body    body  dto.ClubInvitePostDto true  "Email payload"
// @Success  200     {object} dto.ClubInviteResultDto
// @Router   /v1/clubs/{clubId}/members/invite [post]
func (h Clubs) InviteClubMembers(c fiber.Ctx) error {
	return h.ImportClubMembersCSV(c)
}

// ImportClubMembersCSV godoc
// @Summary  Invite club members from a CSV upload (multipart "file")
// @Tags     clubs
// @Accept   multipart/form-data
// @Produce  json
// @Param    clubId  path  string  true  "Club ID"
// @Success  200     {object} dto.ClubInviteResultDto
// @Router   /v1/clubs/{clubId}/members/import [post]
func (h Clubs) ImportClubMembersCSV(c fiber.Ctx) error {
	emails, err := invitedEmails(c)
	if err != nil {
		return badRequest(err)
	}
	invited, err := h.Invitations.Invite(c.Context(), club(c), user(c), emails)
	return answer(c, dto.ClubInviteResultDto{AddedEmails: invited.Added, InvitedEmails: invited.Invited, FailedEmails: invited.Failed}, err)
}

// invitedEmails takes the addresses from JSON or from the column E-Mail of a CSV file.
func invitedEmails(c fiber.Ctx) ([]string, error) {
	var in dto.ClubInvitePostDto
	if err := c.Bind().Body(&in); err == nil && len(in.Emails) > 0 {
		return in.Emails, nil
	}
	header, err := c.FormFile("file")
	if err != nil {
		return nil, errors.New("no emails or csv file provided")
	}
	content, err := readUpload(header)
	if err != nil {
		return nil, err
	}
	reader := csv.NewReader(bytes.NewReader(content))
	reader.Comma = ';'
	rows, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("csv parse failed: %w", err)
	}
	if len(rows) == 0 {
		return nil, errors.New("csv is empty")
	}
	column := emailColumn(rows[0])
	if column < 0 {
		return nil, errors.New("csv requires an E-Mail column")
	}
	emails := make([]string, 0, len(rows))
	for _, row := range rows[1:] {
		emails = append(emails, row[column]) // the reader makes sure that all rows are equally long
	}
	return emails, nil
}

func emailColumn(header []string) int {
	for i, name := range header {
		switch strings.ToLower(strings.TrimSpace(strings.TrimPrefix(name, "\ufeff"))) {
		case "e-mail", "email", "e_mail":
			return i
		}
	}
	return -1
}

// GetClubInvitations godoc
// @Summary  List pending (not accepted, not expired) invitations of a club
// @Tags     clubs
// @Produce  json
// @Param    clubId  path  string  true  "Club ID"
// @Success  200     {array}  dto.ClubInvitationDto
// @Router   /v1/clubs/{clubId}/invitations [get]
func (h Clubs) GetClubInvitations(c fiber.Ctx) error {
	pending, err := h.Invitations.Pending(c.Context(), club(c), user(c))
	return answer(c, each(pending, func(i domain.Invitation) dto.ClubInvitationDto {
		return dto.ClubInvitationDto{
			Token: i.Token, InvitedEmail: i.Email, CreatedAt: i.CreatedAt.Format(time.RFC3339), ExpiresAt: i.ExpiresAt.Format(time.RFC3339),
		}
	}), err)
}

// DeleteClubInvitation godoc
// @Summary  Revoke a pending club invitation
// @Tags     clubs
// @Param    clubId        path  string  true  "Club ID"
// @Param    invitationId  path  string  true  "Invitation token"
// @Success  204
// @Router   /v1/clubs/{clubId}/invitations/{invitationId} [delete]
func (h Clubs) DeleteClubInvitation(c fiber.Ctx) error {
	return noContent(c, h.Invitations.Revoke(c.Context(), club(c), user(c), c.Params("invitationId")))
}

// GetPublicClubInvitation godoc
// @Summary  Get a public club invitation by token
// @Tags     public
// @Produce  json
// @Param    token  path  string  true  "Invitation token"
// @Success  200    {object} dto.ClubInvitationPublicDto
// @Router   /public/invitations/{token} [get]
func (h Clubs) GetPublicClubInvitation(c fiber.Ctx) error {
	invitation, inviting, err := h.Invitations.Show(c.Context(), c.Params("token"))
	return answer(c, dto.ClubInvitationPublicDto{
		Token: invitation.Token, ClubID: string(invitation.Club), ClubName: inviting.Name, InvitedEmail: invitation.Email,
		ExpiresAt: invitation.ExpiresAt.Format(time.RFC3339), IsAccepted: invitation.AcceptedAt != nil, IsExpired: invitation.IsExpired(time.Now()),
	}, err)
}

// AcceptClubInvitation godoc
// @Summary  Authenticated accept of a club invitation
// @Tags     invitations
// @Param    token  path  string  true  "Invitation token"
// @Success  204
// @Router   /v1/invitations/{token}/accept [post]
func (h Clubs) AcceptClubInvitation(c fiber.Ctx) error {
	loginEmail := ""
	if claims, ok := c.Locals("claims").(*auth.Claims); ok && claims != nil {
		loginEmail = claims.Email
	}
	return noContent(c, h.Invitations.Accept(c.Context(), c.Params("token"), user(c), loginEmail))
}

// CompletePublicClubInvitation godoc
// @Summary  Set password and complete a public invitation
// @Tags     public
// @Accept   json
// @Param    token  path  string                          true  "Invitation token"
// @Param    body   body  dto.ClubInvitationCompleteDto   true  "Completion payload"
// @Success  204
// @Router   /public/invitations/{token}/complete [post]
func (h Clubs) CompletePublicClubInvitation(c fiber.Ctx) error {
	in, err := body[dto.ClubInvitationCompleteDto](c)
	if err != nil {
		return err
	}
	return noContent(c, h.Invitations.SignUp(c.Context(), c.Params("token"), in.Password, in.ConfirmPassword, in.Firstname, in.Lastname))
}

// GetClubPinboard godoc
// @Summary  List pinboard posts of a club
// @Tags     pinboard
// @Produce  json
// @Param    clubId  path  string  true  "Club ID"
// @Success  200     {array}  dto.PinboardPostDto
// @Router   /v1/clubs/{clubId}/pinboard [get]
func (h Clubs) GetClubPinboard(c fiber.Ctx) error {
	limit, _ := strconv.Atoi(c.Query("limit"))
	offset, _ := strconv.Atoi(c.Query("offset"))
	posts, err := h.Board.List(c.Context(), club(c), user(c), domain.PageOfPosts(limit, offset))
	return answer(c, each(posts, postDto), err)
}

func postDto(p domain.Post) dto.PinboardPostDto {
	return dto.PinboardPostDto{
		ID: p.ID, ClubID: string(p.Club), ClubName: p.ClubName, AuthorID: string(p.Author), AuthorName: p.AuthorName, Title: p.Title,
		Body: p.Body, Pinned: p.Pinned, CreatedAt: p.CreatedAt.Format(time.RFC3339), UpdatedAt: p.UpdatedAt.Format(time.RFC3339),
	}
}

// GetRecentPinboardForUser godoc
// @Summary  List the most recent pinboard posts across the user's clubs
// @Tags     pinboard
// @Produce  json
// @Param    userId  path   string  true   "User ID"
// @Param    limit   query  int     false  "Max posts (default 10, max 50)"
// @Success  200     {array}  dto.PinboardPostDto
// @Router   /v1/users/{userId}/pinboard/recent [get]
func (h Clubs) GetRecentPinboardForUser(c fiber.Ctx) error {
	if kernel.UserID(c.Params("userId")) != user(c) {
		return fiber.NewError(fiber.StatusForbidden, "forbidden")
	}
	limit, _ := strconv.Atoi(c.Query("limit"))
	posts, err := h.Board.Recent(c.Context(), user(c), limit)
	return answer(c, each(posts, postDto), err)
}

// CreateClubPinboardPost godoc
// @Summary  Create a pinboard post
// @Tags     pinboard
// @Accept   json
// @Produce  json
// @Param    clubId  path  string                    true  "Club ID"
// @Param    body    body  dto.PinboardPostUpsertDto true  "Post payload"
// @Success  200     {object} dto.PinboardPostDto
// @Router   /v1/clubs/{clubId}/pinboard [post]
func (h Clubs) CreateClubPinboardPost(c fiber.Ctx) error {
	in, err := body[dto.PinboardPostUpsertDto](c)
	if err != nil {
		return err
	}
	post, err := h.Board.Publish(c.Context(), club(c), user(c), in.Title, in.Body, in.Pinned)
	return answer(c, postDto(post), err)
}

// UpdateClubPinboardPost godoc
// @Summary  Update a pinboard post
// @Tags     pinboard
// @Accept   json
// @Produce  json
// @Param    clubId  path  string                    true  "Club ID"
// @Param    postId  path  string                    true  "Post ID"
// @Param    body    body  dto.PinboardPostUpsertDto true  "Post payload"
// @Success  200     {object} dto.PinboardPostDto
// @Router   /v1/clubs/{clubId}/pinboard/{postId} [patch]
func (h Clubs) UpdateClubPinboardPost(c fiber.Ctx) error {
	in, err := body[dto.PinboardPostUpsertDto](c)
	if err != nil {
		return err
	}
	post, err := h.Board.Change(c.Context(), club(c), user(c), c.Params("postId"), in.Title, in.Body, in.Pinned)
	return answer(c, postDto(post), err)
}

// DeleteClubPinboardPost godoc
// @Summary  Delete a pinboard post
// @Tags     pinboard
// @Param    clubId  path  string  true  "Club ID"
// @Param    postId  path  string  true  "Post ID"
// @Success  204
// @Router   /v1/clubs/{clubId}/pinboard/{postId} [delete]
func (h Clubs) DeleteClubPinboardPost(c fiber.Ctx) error {
	return noContent(c, h.Board.Delete(c.Context(), club(c), user(c), c.Params("postId")))
}

// GetClubFiles godoc
// @Summary  List files of a club
// @Tags     clubFiles
// @Produce  json
// @Param    clubId  path  string  true  "Club ID"
// @Success  200     {array}  dto.ClubFileDto
// @Router   /v1/clubs/{clubId}/files [get]
func (h Clubs) GetClubFiles(c fiber.Ctx) error {
	files, err := h.Files.List(c.Context(), club(c), user(c))
	return answer(c, each(files, fileDto), err)
}

func fileDto(f domain.File) dto.ClubFileDto {
	return dto.ClubFileDto{
		ID: f.ID, ClubID: string(f.Club), Name: f.Name, MimeType: f.MimeType, SizeBytes: f.Size, UploadedById: string(f.Uploader),
		UploadedBy: f.UploaderName, CreatedAt: f.CreatedAt.Format(time.RFC3339),
	}
}

// UploadClubFile godoc
// @Summary  Upload a file to a club (multipart "file")
// @Tags     clubFiles
// @Accept   multipart/form-data
// @Produce  json
// @Param    clubId  path  string  true  "Club ID"
// @Success  200     {object} dto.ClubFileDto
// @Router   /v1/clubs/{clubId}/files [post]
func (h Clubs) UploadClubFile(c fiber.Ctx) error {
	if err := h.Files.MayWrite(c.Context(), club(c), user(c)); err != nil {
		return problem(c, err)
	}
	header, err := c.FormFile("file")
	if err != nil {
		return badRequest(errors.New("no file provided"))
	}
	content, err := readUpload(header)
	if err != nil {
		return problem(c, err)
	}
	file, err := h.Files.Upload(c.Context(), club(c), user(c), header.Filename, header.Header.Get("Content-Type"), content)
	return answer(c, fileDto(file), err)
}

// DownloadClubFile godoc
// @Summary  Download a club file
// @Tags     clubFiles
// @Param    clubId  path  string  true  "Club ID"
// @Param    fileId  path  string  true  "File ID"
// @Success  200     {file} file
// @Router   /v1/clubs/{clubId}/files/{fileId} [get]
func (h Clubs) DownloadClubFile(c fiber.Ctx) error {
	file, err := h.Files.Get(c.Context(), club(c), user(c), c.Params("fileId"))
	if err != nil {
		return problem(c, err)
	}
	c.Set("Content-Type", file.MimeType)
	c.Set("Content-Disposition", `attachment; filename="`+strings.ReplaceAll(file.Name, `"`, "'")+`"`)
	return c.Send(file.Content)
}

// DeleteClubFile godoc
// @Summary  Delete a club file
// @Tags     clubFiles
// @Param    clubId  path  string  true  "Club ID"
// @Param    fileId  path  string  true  "File ID"
// @Success  204
// @Router   /v1/clubs/{clubId}/files/{fileId} [delete]
func (h Clubs) DeleteClubFile(c fiber.Ctx) error {
	return noContent(c, h.Files.Delete(c.Context(), club(c), user(c), c.Params("fileId")))
}

// ListClubPolls godoc
// @Summary  List a club's polls with results
// @Tags     club-polls
// @Produce  json
// @Param    clubId  path  string  true  "Club ID"
// @Success  200     {array}  dto.ClubPollDto
// @Router   /v1/clubs/{clubId}/polls [get]
func (h Clubs) ListClubPolls(c fiber.Ctx) error {
	polls, err := h.Polls.List(c.Context(), club(c), user(c))
	return answer(c, each(polls, pollDto), err)
}

func pollDto(p domain.Poll) dto.ClubPollDto {
	return dto.ClubPollDto{
		ID: p.ID, ClubID: string(p.Club), Question: p.Question, MultipleChoice: p.Multiple, Closed: p.Closed, ClosesAt: optionalTime(p.ClosesAt),
		CreatedAt: p.CreatedAt.Format(time.RFC3339), CreatedBy: string(p.CreatedBy), TotalVotes: p.Votes(),
		Options: each(p.Options, func(o domain.Option) dto.ClubPollOptionDto {
			return dto.ClubPollOptionDto{ID: o.ID, Label: o.Label, Position: o.Position, VoteCount: o.Votes, VotedByMe: o.Chosen}
		}),
	}
}

// CreateClubPoll godoc
// @Summary  Create a poll (manager only)
// @Tags     club-polls
// @Accept   json
// @Produce  json
// @Param    clubId  path  string                true  "Club ID"
// @Param    body    body  dto.ClubPollCreateDto  true  "Poll payload"
// @Success  200     {object} dto.ClubPollDto
// @Router   /v1/clubs/{clubId}/polls [post]
func (h Clubs) CreateClubPoll(c fiber.Ctx) error {
	in, err := body[dto.ClubPollCreateDto](c)
	if err != nil {
		return err
	}
	closesAt, err := parseTime(in.ClosesAt)
	if err != nil {
		return problem(c, domain.ErrPollClosesTime)
	}
	poll, err := h.Polls.Create(c.Context(), club(c), user(c), in.Question, in.Options, in.MultipleChoice, closesAt)
	return answer(c, pollDto(poll), err)
}

// VoteClubPoll godoc
// @Summary  Cast or replace the caller's vote
// @Tags     club-polls
// @Accept   json
// @Param    clubId  path  string             true  "Club ID"
// @Param    pollId  path  string             true  "Poll ID"
// @Param    body    body  dto.ClubPollVoteDto true  "Ballot"
// @Success  204
// @Router   /v1/clubs/{clubId}/polls/{pollId}/vote [post]
func (h Clubs) VoteClubPoll(c fiber.Ctx) error {
	in, err := body[dto.ClubPollVoteDto](c)
	if err != nil {
		return err
	}
	return noContent(c, h.Polls.Vote(c.Context(), club(c), user(c), c.Params("pollId"), in.OptionIds))
}

// CloseClubPoll godoc
// @Summary  Close a poll (manager only)
// @Tags     club-polls
// @Param    clubId  path  string  true  "Club ID"
// @Param    pollId  path  string  true  "Poll ID"
// @Success  204
// @Router   /v1/clubs/{clubId}/polls/{pollId}/close [post]
func (h Clubs) CloseClubPoll(c fiber.Ctx) error {
	return noContent(c, h.Polls.Close(c.Context(), club(c), user(c), c.Params("pollId")))
}

// DeleteClubPoll godoc
// @Summary  Delete a poll (manager only)
// @Tags     club-polls
// @Param    clubId  path  string  true  "Club ID"
// @Param    pollId  path  string  true  "Poll ID"
// @Success  204
// @Router   /v1/clubs/{clubId}/polls/{pollId} [delete]
func (h Clubs) DeleteClubPoll(c fiber.Ctx) error {
	return noContent(c, h.Polls.Delete(c.Context(), club(c), user(c), c.Params("pollId")))
}

// ListClubEquipment godoc
// @Summary  List the club's equipment with open loans (manager only)
// @Tags     club-equipment
// @Produce  json
// @Param    clubId  path  string  true  "Club ID"
// @Success  200     {array}  dto.ClubEquipmentDto
// @Router   /v1/clubs/{clubId}/equipment [get]
func (h Clubs) ListClubEquipment(c fiber.Ctx) error {
	items, err := h.Equipment.List(c.Context(), club(c), user(c))
	return answer(c, each(items, itemDto), err)
}

func day(value *time.Time) string {
	if value == nil {
		return ""
	}
	return value.Format(domain.DayFormat)
}

func loanDto(l domain.Loan) dto.ClubEquipmentLoanDto {
	return dto.ClubEquipmentLoanDto{
		ID: l.ID, BorrowerName: l.Borrower, LentOn: day(&l.LentOn), DueOn: day(l.DueOn), ReturnedOn: day(l.ReturnedOn), Note: l.Note,
	}
}

func itemDto(i domain.Item) dto.ClubEquipmentDto {
	out := dto.ClubEquipmentDto{
		ID: i.ID, Kind: i.Kind, Name: i.Name, Manufacturer: i.Manufacturer, SerialNumber: i.SerialNumber, InventoryNumber: i.InventoryNumber,
		Size: i.Size, ConditionNote: i.ConditionNote, NextMaintenance: day(i.NextMaintenance), Retired: i.Retired,
	}
	if i.Loan != nil {
		loan := loanDto(*i.Loan)
		out.CurrentLoan = &loan
	}
	return out
}

// itemFrom reads what somebody typed about an item.
func itemFrom(c fiber.Ctx) (domain.Item, error) {
	in, err := body[dto.ClubEquipmentUpsertDto](c)
	if err != nil {
		return domain.Item{}, err
	}
	maintenance, err := domain.ParseDay("nextMaintenance", valueOf(in.NextMaintenance))
	return domain.Item{
		ID: c.Params("equipmentId"), Club: club(c), Kind: in.Kind, Name: in.Name, Manufacturer: valueOf(in.Manufacturer),
		SerialNumber: valueOf(in.SerialNumber), InventoryNumber: valueOf(in.InventoryNumber), Size: valueOf(in.Size),
		ConditionNote: valueOf(in.ConditionNote), NextMaintenance: maintenance, Retired: in.Retired,
	}, err
}

// ListMyClubEquipment godoc
// @Summary  List what the caller has borrowed from the club
// @Tags     club-equipment
// @Produce  json
// @Param    clubId  path  string  true  "Club ID"
// @Success  200     {array}  dto.MyClubEquipmentLoanDto
// @Router   /v1/clubs/{clubId}/equipment/mine [get]
func (h Clubs) ListMyClubEquipment(c fiber.Ctx) error {
	items, err := h.Equipment.Borrowed(c.Context(), club(c), user(c))
	return answer(c, each(items, func(i domain.Item) dto.MyClubEquipmentLoanDto {
		return dto.MyClubEquipmentLoanDto{
			ID: i.Loan.ID, Kind: i.Kind, Name: i.Name, Manufacturer: i.Manufacturer, SerialNumber: i.SerialNumber, InventoryNumber: i.InventoryNumber,
			Size: i.Size, LentOn: day(&i.Loan.LentOn), DueOn: day(i.Loan.DueOn), ReturnedOn: day(i.Loan.ReturnedOn),
		}
	}), err)
}

// CreateClubEquipment godoc
// @Summary  Add an item to the club's equipment (manager only)
// @Tags     club-equipment
// @Accept   json
// @Produce  json
// @Param    clubId  path  string                      true  "Club ID"
// @Param    body    body  dto.ClubEquipmentUpsertDto  true  "Item"
// @Success  200     {object}  dto.ClubEquipmentDto
// @Router   /v1/clubs/{clubId}/equipment [post]
func (h Clubs) CreateClubEquipment(c fiber.Ctx) error {
	item, err := itemFrom(c)
	if err != nil {
		return problem(c, err)
	}
	item, err = h.Equipment.Add(c.Context(), user(c), item)
	return answer(c, itemDto(item), err)
}

// UpdateClubEquipment godoc
// @Summary  Update or retire an item (manager only)
// @Tags     club-equipment
// @Accept   json
// @Produce  json
// @Param    clubId       path  string                      true  "Club ID"
// @Param    equipmentId  path  string                      true  "Equipment ID"
// @Param    body         body  dto.ClubEquipmentUpsertDto  true  "Item"
// @Success  200          {object}  dto.ClubEquipmentDto
// @Router   /v1/clubs/{clubId}/equipment/{equipmentId} [put]
func (h Clubs) UpdateClubEquipment(c fiber.Ctx) error {
	item, err := itemFrom(c)
	if err != nil {
		return problem(c, err)
	}
	item, err = h.Equipment.Change(c.Context(), user(c), item)
	return answer(c, itemDto(item), err)
}

// ListClubEquipmentLoans godoc
// @Summary  List an item's loan history (manager only)
// @Tags     club-equipment
// @Produce  json
// @Param    clubId       path  string  true  "Club ID"
// @Param    equipmentId  path  string  true  "Equipment ID"
// @Success  200          {array}  dto.ClubEquipmentLoanDto
// @Router   /v1/clubs/{clubId}/equipment/{equipmentId}/loans [get]
func (h Clubs) ListClubEquipmentLoans(c fiber.Ctx) error {
	loans, err := h.Equipment.Loans(c.Context(), club(c), user(c), c.Params("equipmentId"))
	return answer(c, each(loans, loanDto), err)
}

// LendClubEquipment godoc
// @Summary  Lend an item (manager only); 409 if it is already on loan or retired
// @Tags     club-equipment
// @Accept   json
// @Produce  json
// @Param    clubId       path  string                    true  "Club ID"
// @Param    equipmentId  path  string                    true  "Equipment ID"
// @Param    body         body  dto.ClubEquipmentLendDto  true  "Loan"
// @Success  200          {object}  dto.ClubEquipmentDto
// @Router   /v1/clubs/{clubId}/equipment/{equipmentId}/loans [post]
func (h Clubs) LendClubEquipment(c fiber.Ctx) error {
	in, err := body[dto.ClubEquipmentLendDto](c)
	if err != nil {
		return err
	}
	lentOn, err := domain.ParsePastDay("lentOn", in.LentOn, time.Now())
	if err != nil {
		return problem(c, err)
	}
	dueOn, err := domain.ParseDay("dueOn", valueOf(in.DueOn))
	if err != nil {
		return problem(c, err)
	}
	item, err := h.Equipment.Lend(c.Context(), club(c), user(c), domain.Loan{
		Item: c.Params("equipmentId"), User: kernel.UserID(valueOf(in.UserID)), Borrower: valueOf(in.BorrowerName),
		LentOn: lentOn, DueOn: dueOn, Note: valueOf(in.Note),
	})
	return answer(c, itemDto(item), err)
}

// ReturnClubEquipment godoc
// @Summary  Record the return of an item (manager only)
// @Tags     club-equipment
// @Accept   json
// @Produce  json
// @Param    clubId       path  string                      true  "Club ID"
// @Param    equipmentId  path  string                      true  "Equipment ID"
// @Param    loanId       path  string                      true  "Loan ID"
// @Param    body         body  dto.ClubEquipmentReturnDto  true  "Return"
// @Success  200          {object}  dto.ClubEquipmentDto
// @Router   /v1/clubs/{clubId}/equipment/{equipmentId}/loans/{loanId}/return [post]
func (h Clubs) ReturnClubEquipment(c fiber.Ctx) error {
	in, err := body[dto.ClubEquipmentReturnDto](c)
	if err != nil {
		return err
	}
	item, err := h.Equipment.Return(c.Context(), club(c), user(c), c.Params("equipmentId"), c.Params("loanId"), in.ReturnedOn)
	return answer(c, itemDto(item), err)
}
