package service

import (
	"api_go/controllers/dto"
	"api_go/db"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

const (
	SubstituteOpen    = "OPEN"
	SubstituteYes     = "YES"
	SubstituteNo      = "NO"
	SubstituteRevoked = "REVOKED"

	maxSubstituteName    = 120
	maxSubstituteEmail   = 254
	maxSubstituteMessage = 1000
	maxSubstituteComment = 500
	maxSubstituteParts   = 50

	substituteTokenBytes = 32
	// Events without an end keep the link alive for a day after the start.
	substituteDefaultDuration = 24 * time.Hour
)

var (
	ErrSubstituteInput    = errors.New("name and instrument are required and all fields have a length limit")
	ErrSubstituteEmail    = errors.New("invalid email address")
	ErrSubstitutePart     = errors.New("part does not belong to this club")
	ErrSubstituteClosed   = errors.New("event no longer accepts answers")
	ErrSubstituteRevoked  = errors.New("request was revoked")
	ErrSubstituteAnswer   = errors.New("status must be YES or NO and the comment at most 500 characters")
	ErrSubstituteAccepted = errors.New("parts are available after accepting")
	ErrSubstituteNoEmail  = errors.New("request has no email address")
	ErrSubstituteMail     = errors.New("mail could not be sent")
	// ErrSubstituteNotFound covers unknown, replaced, expired and revoked links alike.
	ErrSubstituteNotFound = errors.New("not found")
)

// SubstituteMailer is the part of MailService substitute requests need (swappable in tests).
type SubstituteMailer interface {
	SendSubstituteRequestEmail(to, name, clubName, summary, location, instrument, message string, start time.Time, url string) error
}

// ClubSubstituteService lets managers ask external musicians without an
// account for one event. The public side is authorized by the link token only.
type ClubSubstituteService struct {
	queries *db.Queries
	ctx     context.Context
	members ClubMemberService
	mailer  SubstituteMailer
	appURL  string
	now     func() time.Time
}

func NewClubSubstituteService(queries *db.Queries, members ClubMemberService, mailer SubstituteMailer, appURL string) ClubSubstituteService {
	return ClubSubstituteService{queries: queries, ctx: context.Background(), members: members, mailer: mailer, appURL: strings.TrimRight(appURL, "/"), now: time.Now}
}

func newSubstituteToken() (token, hash string, err error) {
	buf := make([]byte, substituteTokenBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", "", err
	}
	token = hex.EncodeToString(buf)
	return token, hashSubstituteToken(token), nil
}

func hashSubstituteToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// substituteExpiry is the moment a link stops working: the end of the event.
func substituteExpiry(start time.Time, end sql.NullTime) time.Time {
	if end.Valid && end.Time.After(start) {
		return end.Time
	}
	return start.Add(substituteDefaultDuration)
}

// substituteCanAnswer: answers may change until the event starts, unless it is cancelled.
func substituteCanAnswer(start time.Time, cancelled bool, now time.Time) bool {
	return !cancelled && now.Before(start)
}

// optionalText trims v and checks its length in characters; ok is false when it is too long.
func optionalText(v string, limit int) (out sql.NullString, ok bool) {
	v = strings.TrimSpace(v)
	if utf8.RuneCountInString(v) > limit {
		return sql.NullString{}, false
	}
	return sql.NullString{String: v, Valid: v != ""}, true
}

func validSubstituteEmail(v string) bool {
	addr, err := mail.ParseAddress(v)
	return err == nil && addr.Address == v && !strings.ContainsAny(v, "\r\n")
}

// managedEvent checks the caller's role and that the event belongs to the club.
func (s *ClubSubstituteService) managedEvent(clubID, userID, eventID string) (db.ClubEvent, error) {
	role, err := s.members.GetRoleInClub(clubID, userID)
	if err != nil {
		return db.ClubEvent{}, ErrNoClubAccess
	}
	if !canManage(role) {
		return db.ClubEvent{}, ErrManageForbidden
	}
	return s.queries.GetClubEventByID(s.ctx, db.GetClubEventByIDParams{ID: eventID, ClubID: clubID})
}

func (s *ClubSubstituteService) link(requestID, token string) dto.SubstituteLinkDto {
	return dto.SubstituteLinkDto{RequestID: requestID, Token: token, URL: s.appURL + "/ui/substitute/" + token}
}

func (s *ClubSubstituteService) List(clubID, userID, eventID string) ([]dto.SubstituteRequestDto, error) {
	if _, err := s.managedEvent(clubID, userID, eventID); err != nil {
		return nil, err
	}
	rows, err := s.queries.ListSubstituteRequests(s.ctx, eventID)
	if err != nil {
		return nil, err
	}
	partRows, err := s.queries.ListSubstitutePartsForEvent(s.ctx, eventID)
	if err != nil {
		return nil, err
	}
	parts := map[string][]dto.SubstitutePartDto{}
	for _, p := range partRows {
		parts[p.RequestID] = append(parts[p.RequestID], dto.SubstitutePartDto{ID: p.ID, Name: p.Name, ScoreTitle: p.ScoreTitle})
	}
	out := make([]dto.SubstituteRequestDto, 0, len(rows))
	for _, r := range rows {
		item := dto.SubstituteRequestDto{
			ID: r.ID, Name: r.Name, Instrument: r.Instrument, Email: nullStringPtr(r.Email), Message: nullStringPtr(r.Message),
			Status: r.Status, Comment: nullStringPtr(r.Comment), RespondedAt: rfc3339Ptr(r.RespondedAt),
			CreatedAt: r.CreatedAt.Format(time.RFC3339), Parts: parts[r.ID],
		}
		if item.Parts == nil {
			item.Parts = []dto.SubstitutePartDto{}
		}
		out = append(out, item)
	}
	return out, nil
}

func rfc3339Ptr(v sql.NullTime) *string {
	if !v.Valid {
		return nil
	}
	formatted := v.Time.Format(time.RFC3339)
	return &formatted
}

// Create stores a request and returns its link. It never sends a mail.
func (s *ClubSubstituteService) Create(clubID, userID, eventID string, in dto.SubstituteRequestPostDto) (dto.SubstituteLinkDto, error) {
	ev, err := s.managedEvent(clubID, userID, eventID)
	if err != nil {
		return dto.SubstituteLinkDto{}, err
	}
	if !substituteCanAnswer(ev.StartDate, ev.Cancelled, s.now()) {
		return dto.SubstituteLinkDto{}, ErrSubstituteClosed
	}
	name, nameOK := optionalText(in.Name, maxSubstituteName)
	instrument, instrumentOK := optionalText(in.Instrument, maxSubstituteName)
	email, emailOK := optionalText(in.Email, maxSubstituteEmail)
	message, messageOK := optionalText(in.Message, maxSubstituteMessage)
	if !nameOK || !instrumentOK || !emailOK || !messageOK || !name.Valid || !instrument.Valid {
		return dto.SubstituteLinkDto{}, ErrSubstituteInput
	}
	if email.Valid && !validSubstituteEmail(email.String) {
		return dto.SubstituteLinkDto{}, ErrSubstituteEmail
	}
	partIDs, err := s.checkParts(clubID, in.PartIDs)
	if err != nil {
		return dto.SubstituteLinkDto{}, err
	}
	token, hash, err := newSubstituteToken()
	if err != nil {
		return dto.SubstituteLinkDto{}, err
	}
	id := uuid.NewString()
	if err := s.queries.CreateSubstituteRequest(s.ctx, db.CreateSubstituteRequestParams{
		ID: id, EventID: eventID, Name: name.String, Instrument: instrument.String, Email: email, Message: message, TokenHash: hash,
	}); err != nil {
		return dto.SubstituteLinkDto{}, err
	}
	for _, partID := range partIDs {
		if err := s.queries.AddSubstitutePart(s.ctx, db.AddSubstitutePartParams{RequestID: id, PartID: partID}); err != nil {
			// No transaction handle here: drop the half-written request instead.
			_, _ = s.queries.DeleteSubstituteRequest(s.ctx, db.DeleteSubstituteRequestParams{ID: id, EventID: eventID})
			return dto.SubstituteLinkDto{}, err
		}
	}
	return s.link(id, token), nil
}

// checkParts returns the distinct part ids after verifying each belongs to the club.
func (s *ClubSubstituteService) checkParts(clubID string, partIDs []string) ([]string, error) {
	if len(partIDs) == 0 {
		return nil, nil
	}
	if len(partIDs) > maxSubstituteParts {
		return nil, ErrSubstituteInput
	}
	rows, err := s.queries.ListClubScorePartsForClub(s.ctx, clubID)
	if err != nil {
		return nil, err
	}
	// true = still available, false = already taken by an earlier duplicate.
	known := make(map[string]bool, len(rows))
	for _, r := range rows {
		known[r.ID] = true
	}
	out := make([]string, 0, len(partIDs))
	for _, id := range partIDs {
		unused, ok := known[id]
		if !ok {
			return nil, ErrSubstitutePart
		}
		if unused {
			out = append(out, id)
			known[id] = false
		}
	}
	return out, nil
}

// Renew replaces the link; the previous one stops working immediately.
func (s *ClubSubstituteService) Renew(clubID, userID, eventID, requestID string) (dto.SubstituteLinkDto, error) {
	if _, err := s.managedEvent(clubID, userID, eventID); err != nil {
		return dto.SubstituteLinkDto{}, err
	}
	if _, err := s.queries.GetSubstituteRequest(s.ctx, db.GetSubstituteRequestParams{ID: requestID, EventID: eventID}); err != nil {
		return dto.SubstituteLinkDto{}, err
	}
	token, hash, err := newSubstituteToken()
	if err != nil {
		return dto.SubstituteLinkDto{}, err
	}
	n, err := s.queries.ReplaceSubstituteToken(s.ctx, db.ReplaceSubstituteTokenParams{TokenHash: hash, ID: requestID, EventID: eventID})
	if err != nil {
		return dto.SubstituteLinkDto{}, err
	}
	if n == 0 {
		return dto.SubstituteLinkDto{}, ErrSubstituteRevoked
	}
	return s.link(requestID, token), nil
}

func (s *ClubSubstituteService) Revoke(clubID, userID, eventID, requestID string) error {
	if _, err := s.managedEvent(clubID, userID, eventID); err != nil {
		return err
	}
	if _, err := s.queries.GetSubstituteRequest(s.ctx, db.GetSubstituteRequestParams{ID: requestID, EventID: eventID}); err != nil {
		return err
	}
	return s.queries.RevokeSubstituteRequest(s.ctx, db.RevokeSubstituteRequestParams{ID: requestID, EventID: eventID})
}

// Delete removes the request with all personal data.
func (s *ClubSubstituteService) Delete(clubID, userID, eventID, requestID string) error {
	if _, err := s.managedEvent(clubID, userID, eventID); err != nil {
		return err
	}
	n, err := s.queries.DeleteSubstituteRequest(s.ctx, db.DeleteSubstituteRequestParams{ID: requestID, EventID: eventID})
	if err != nil {
		return err
	}
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// SendMail mails the current link to the stored address, on explicit request
// only. The caller passes the token back because the server knows just its hash.
func (s *ClubSubstituteService) SendMail(clubID, userID, eventID, requestID, token string) error {
	ev, err := s.managedEvent(clubID, userID, eventID)
	if err != nil {
		return err
	}
	req, err := s.queries.GetSubstituteRequest(s.ctx, db.GetSubstituteRequestParams{ID: requestID, EventID: eventID})
	if err != nil {
		return err
	}
	if req.Status == SubstituteRevoked {
		return ErrSubstituteRevoked
	}
	if req.TokenHash != hashSubstituteToken(token) {
		return sql.ErrNoRows
	}
	if !substituteCanAnswer(ev.StartDate, ev.Cancelled, s.now()) {
		return ErrSubstituteClosed
	}
	if !req.Email.Valid {
		return ErrSubstituteNoEmail
	}
	club, err := s.queries.FindClubByID(s.ctx, clubID)
	if err != nil {
		return err
	}
	if err := s.mailer.SendSubstituteRequestEmail(req.Email.String, req.Name, club.Club.Name, ev.Summary, ev.Location.String,
		req.Instrument, req.Message.String, ev.StartDate, s.link(requestID, token).URL); err != nil {
		return ErrSubstituteMail
	}
	return nil
}

// byToken resolves a link. Every reason why it does not work looks the same.
func (s *ClubSubstituteService) byToken(token string) (db.GetSubstituteRequestByTokenHashRow, error) {
	if len(token) != hex.EncodedLen(substituteTokenBytes) {
		return db.GetSubstituteRequestByTokenHashRow{}, ErrSubstituteNotFound
	}
	r, err := s.queries.GetSubstituteRequestByTokenHash(s.ctx, hashSubstituteToken(token))
	if errors.Is(err, sql.ErrNoRows) {
		return r, ErrSubstituteNotFound
	}
	if err != nil {
		return r, err
	}
	if !s.now().Before(substituteExpiry(r.StartDate, r.EndDate)) {
		return db.GetSubstituteRequestByTokenHashRow{}, ErrSubstituteNotFound
	}
	return r, nil
}

// PublicView returns what the holder of the link may see.
func (s *ClubSubstituteService) PublicView(token string) (dto.SubstitutePublicDto, error) {
	r, err := s.byToken(token)
	if err != nil {
		return dto.SubstitutePublicDto{}, err
	}
	rows, err := s.queries.ListSubstituteParts(s.ctx, r.ID)
	if err != nil {
		return dto.SubstitutePublicDto{}, err
	}
	parts := []dto.SubstitutePartDto{}
	if r.Status == SubstituteYes {
		for _, p := range rows {
			parts = append(parts, dto.SubstitutePartDto{ID: p.ID, Name: p.Name, ScoreTitle: p.ScoreTitle})
		}
	}
	return dto.SubstitutePublicDto{
		ClubName: r.ClubName, Summary: r.Summary, StartDate: r.StartDate.Format(time.RFC3339), EndDate: rfc3339Ptr(r.EndDate),
		Location: nullStringPtr(r.Location), Instrument: r.Instrument, Message: nullStringPtr(r.Message),
		Cancelled: r.Cancelled, CanAnswer: substituteCanAnswer(r.StartDate, r.Cancelled, s.now()),
		Status: r.Status, Comment: nullStringPtr(r.Comment), PartCount: len(rows), Parts: parts,
	}, nil
}

// Answer accepts or declines; it can be changed until the event starts.
func (s *ClubSubstituteService) Answer(token string, in dto.SubstituteAnswerDto) (dto.SubstitutePublicDto, error) {
	r, err := s.byToken(token)
	if err != nil {
		return dto.SubstitutePublicDto{}, err
	}
	comment, ok := optionalText(in.Comment, maxSubstituteComment)
	if !ok || (in.Status != SubstituteYes && in.Status != SubstituteNo) {
		return dto.SubstitutePublicDto{}, ErrSubstituteAnswer
	}
	if !substituteCanAnswer(r.StartDate, r.Cancelled, s.now()) {
		return dto.SubstitutePublicDto{}, ErrSubstituteClosed
	}
	if err := s.queries.AnswerSubstituteRequest(s.ctx, db.AnswerSubstituteRequestParams{
		Status: in.Status, Comment: comment, RespondedAt: sql.NullTime{Time: s.now(), Valid: true}, TokenHash: hashSubstituteToken(token),
	}); err != nil {
		return dto.SubstitutePublicDto{}, err
	}
	return s.PublicView(token)
}

// PartPDF returns a released part, only after accepting.
func (s *ClubSubstituteService) PartPDF(token, partID string) (filename string, content []byte, err error) {
	r, err := s.byToken(token)
	if err != nil {
		return "", nil, err
	}
	if r.Status != SubstituteYes {
		return "", nil, ErrSubstituteAccepted
	}
	part, err := s.queries.GetSubstitutePartContent(s.ctx, db.GetSubstitutePartContentParams{RequestID: r.ID, PartID: partID})
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil, ErrSubstituteNotFound
	}
	if err != nil {
		return "", nil, err
	}
	return part.ScoreTitle + " - " + part.Name + ".pdf", part.Content, nil
}
