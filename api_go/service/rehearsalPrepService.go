package service

import (
	"api_go/controllers/dto"
	"api_go/db"
	"api_go/models"
	"context"
	"database/sql"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
)

var (
	ErrHintTitle   = errors.New("hint needs a title of at most 255 characters")
	ErrHintText    = errors.New("hint text may have at most 1000 characters")
	ErrHintBars    = errors.New("bars must be between 1 and 9999, with from <= to")
	ErrHintScore   = errors.New("score does not belong to this club")
	ErrHintSection = errors.New("section does not belong to this club")
	ErrHintOrder   = errors.New("order must contain every hint of the event exactly once")
)

const maxHintBar = 9999

// RehearsalPrepService manages practice hints ("Probenvorbereitung") of a club
// event. Editing needs the same role as the program (Admin/CoAdmin); members
// who may see the event read the hints and tick them off privately.
type RehearsalPrepService struct {
	queries *db.Queries
	ctx     context.Context
	members ClubMemberService
}

func NewRehearsalPrepService(queries *db.Queries, members ClubMemberService) RehearsalPrepService {
	return RehearsalPrepService{queries: queries, ctx: context.Background(), members: members}
}

// requireVisibleEvent checks membership and that the event belongs to the club
// and is visible to the caller (same rule as ListClubEventsForClub). It returns
// the caller's section id. An invisible event looks like a missing one.
func (s *RehearsalPrepService) requireVisibleEvent(clubID, userID, eventID string) (string, error) {
	participant, err := s.members.GetParticipant(clubID, userID)
	if err != nil {
		return "", ErrNoClubAccess
	}
	event, err := s.queries.GetClubEventByID(s.ctx, db.GetClubEventByIDParams{ID: eventID, ClubID: clubID})
	if err != nil {
		return "", err
	}
	section := participant.SectionFk.String
	if event.SectionFk.Valid && event.SectionFk.String != section && !canManage(models.ClubRole(participant.Role)) {
		return "", sql.ErrNoRows
	}
	return section, nil
}

func (s *RehearsalPrepService) requireManagedEvent(clubID, userID, eventID string) error {
	role, err := s.members.GetRoleInClub(clubID, userID)
	if err != nil {
		return ErrNoClubAccess
	}
	if !canManage(role) {
		return ErrManageForbidden
	}
	_, err = s.queries.GetClubEventByID(s.ctx, db.GetClubEventByIDParams{ID: eventID, ClubID: clubID})
	return err
}

func (s *RehearsalPrepService) hintInEvent(eventID, hintID string) error {
	_, err := s.queries.FindRehearsalHint(s.ctx, db.FindRehearsalHintParams{ID: hintID, EventID: eventID})
	return err
}

// List returns all hints of an event in order, resolved for the caller.
func (s *RehearsalPrepService) List(clubID, userID, eventID string) ([]dto.RehearsalHintDto, error) {
	section, err := s.requireVisibleEvent(clubID, userID, eventID)
	if err != nil {
		return nil, err
	}
	rows, err := s.queries.ListRehearsalHints(s.ctx, db.ListRehearsalHintsParams{UserID: userID, EventID: eventID})
	if err != nil {
		return nil, err
	}
	out := make([]dto.RehearsalHintDto, 0, len(rows))
	if len(rows) == 0 {
		return out, nil
	}
	program := ClubEventProgramService{queries: s.queries, ctx: s.ctx, members: s.members}
	playlist, err := program.Playlist(clubID, userID, eventID)
	if err != nil {
		return nil, err
	}
	scores := ClubScoreService{queries: s.queries, ctx: s.ctx, members: s.members}
	selections, _, err := scores.memberSelections(clubID, userID)
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		hint := dto.RehearsalHintDto{
			ID: r.ID, ScoreID: nullStringPtr(r.ScoreID), Title: r.Title,
			SectionID: nullStringPtr(r.SectionFk), SectionName: nullStringPtr(r.SectionName),
			BarFrom: nullInt32Ptr(r.BarFrom), BarTo: nullInt32Ptr(r.BarTo), Text: r.HintText,
			Position:  int(r.Position),
			ForMe:     !r.SectionFk.Valid || r.SectionFk.String == section,
			Practiced: r.Practiced > 0,
		}
		if start := playlistStart(r.ScoreID.String, r.Title, playlist); start > 0 {
			hint.PlayStart = &start
		} else if part := selections[r.ScoreID.String].PartID; r.ScoreID.Valid && part != "" {
			hint.PartID = &part
		}
		out = append(out, hint)
	}
	return out, nil
}

// playlistStart finds the hint's piece in the event playlist and returns its
// 1-based place, or 0 when the play mode has nothing to show. The same archive
// score wins over an equal title; a title only counts if the entry is not a
// different score. "choosePart" is playable: the player offers the parts.
func playlistStart(scoreID, title string, playlist []dto.ClubEventPlaylistItemDto) int {
	playable := func(i dto.ClubEventPlaylistItemDto) bool { return i.PdfAvailable || i.Match == "choosePart" }
	if scoreID != "" {
		for i, item := range playlist {
			if item.ScoreID != nil && *item.ScoreID == scoreID && playable(item) {
				return i + 1
			}
		}
	}
	wanted := normalizeTitle(title)
	if wanted == "" {
		return 0
	}
	for i, item := range playlist {
		otherScore := scoreID != "" && item.ScoreID != nil && *item.ScoreID != scoreID
		if !otherScore && playable(item) && normalizeTitle(item.Title) == wanted {
			return i + 1
		}
	}
	return 0
}

// validateHintBars accepts no bars, a single bar ("from" only) or a range.
func validateHintBars(from, to *int) error {
	valid := func(v *int) bool { return v == nil || (*v >= 1 && *v <= maxHintBar) }
	if !valid(from) || !valid(to) || (from == nil && to != nil) {
		return ErrHintBars
	}
	if from != nil && to != nil && *from > *to {
		return ErrHintBars
	}
	return nil
}

// validatedHint is the checked and normalized form of an upsert payload.
type validatedHint struct {
	title, text      string
	scoreID, section sql.NullString
	barFrom, barTo   sql.NullInt32
}

func (s *RehearsalPrepService) validate(clubID string, in dto.RehearsalHintUpsertDto) (validatedHint, error) {
	out := validatedHint{title: strings.TrimSpace(in.Title), text: strings.TrimSpace(in.Text)}
	if err := validateHintBars(in.BarFrom, in.BarTo); err != nil {
		return out, err
	}
	out.barFrom, out.barTo = nullableInt32(in.BarFrom), nullableInt32(in.BarTo)
	if id := trimmedOrNil(in.ScoreID); id != nil {
		score, err := s.queries.GetClubScore(s.ctx, db.GetClubScoreParams{ID: *id, ClubID: clubID})
		if err != nil {
			return out, ErrHintScore
		}
		out.scoreID = sql.NullString{String: score.ID, Valid: true}
		if out.title == "" {
			out.title = score.Title
		}
	}
	if id := trimmedOrNil(in.SectionID); id != nil {
		section, err := s.queries.FindClubSection(s.ctx, db.FindClubSectionParams{ID: *id, ClubID: clubID})
		if err != nil {
			return out, ErrHintSection
		}
		out.section = sql.NullString{String: section.ID, Valid: true}
	}
	if out.title == "" || utf8.RuneCountInString(out.title) > 255 {
		return out, ErrHintTitle
	}
	if utf8.RuneCountInString(out.text) > 1000 {
		return out, ErrHintText
	}
	return out, nil
}

// Create appends a hint (manager only) and returns the updated list.
func (s *RehearsalPrepService) Create(clubID, userID, eventID string, in dto.RehearsalHintUpsertDto) ([]dto.RehearsalHintDto, error) {
	if err := s.requireManagedEvent(clubID, userID, eventID); err != nil {
		return nil, err
	}
	v, err := s.validate(clubID, in)
	if err != nil {
		return nil, err
	}
	pos, err := s.queries.NextRehearsalHintPosition(s.ctx, eventID)
	if err != nil {
		return nil, err
	}
	if err := s.queries.CreateRehearsalHint(s.ctx, db.CreateRehearsalHintParams{
		ID: uuid.NewString(), EventID: eventID, ScoreID: v.scoreID, Title: v.title, SectionFk: v.section,
		BarFrom: v.barFrom, BarTo: v.barTo, HintText: v.text, Position: int32(pos),
	}); err != nil {
		return nil, err
	}
	return s.List(clubID, userID, eventID)
}

// Update edits a hint in place (manager only); members' ticks are kept.
func (s *RehearsalPrepService) Update(clubID, userID, eventID, hintID string, in dto.RehearsalHintUpsertDto) ([]dto.RehearsalHintDto, error) {
	if err := s.requireManagedEvent(clubID, userID, eventID); err != nil {
		return nil, err
	}
	if err := s.hintInEvent(eventID, hintID); err != nil {
		return nil, err
	}
	v, err := s.validate(clubID, in)
	if err != nil {
		return nil, err
	}
	if err := s.queries.UpdateRehearsalHint(s.ctx, db.UpdateRehearsalHintParams{
		ScoreID: v.scoreID, Title: v.title, SectionFk: v.section,
		BarFrom: v.barFrom, BarTo: v.barTo, HintText: v.text, ID: hintID, EventID: eventID,
	}); err != nil {
		return nil, err
	}
	return s.List(clubID, userID, eventID)
}

// Reorder stores a new order (manager only). The ids must be exactly the
// event's hints, so a stale client cannot scramble a changed list.
func (s *RehearsalPrepService) Reorder(clubID, userID, eventID string, ids []string) ([]dto.RehearsalHintDto, error) {
	if err := s.requireManagedEvent(clubID, userID, eventID); err != nil {
		return nil, err
	}
	rows, err := s.queries.ListRehearsalHints(s.ctx, db.ListRehearsalHintsParams{UserID: userID, EventID: eventID})
	if err != nil {
		return nil, err
	}
	pending := make(map[string]bool, len(rows))
	for _, r := range rows {
		pending[r.ID] = true
	}
	if len(ids) != len(rows) {
		return nil, ErrHintOrder
	}
	for _, id := range ids {
		if !pending[id] {
			return nil, ErrHintOrder
		}
		delete(pending, id)
	}
	for i, id := range ids {
		if err := s.queries.UpdateRehearsalHintPosition(s.ctx, db.UpdateRehearsalHintPositionParams{Position: int32(i), ID: id, EventID: eventID}); err != nil {
			return nil, err
		}
	}
	return s.List(clubID, userID, eventID)
}

func (s *RehearsalPrepService) Delete(clubID, userID, eventID, hintID string) error {
	if err := s.requireManagedEvent(clubID, userID, eventID); err != nil {
		return err
	}
	n, err := s.queries.DeleteRehearsalHint(s.ctx, db.DeleteRehearsalHintParams{ID: hintID, EventID: eventID})
	if err != nil {
		return err
	}
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// SetPracticed sets or clears the caller's own private tick.
func (s *RehearsalPrepService) SetPracticed(clubID, userID, eventID, hintID string, practiced bool) error {
	if _, err := s.requireVisibleEvent(clubID, userID, eventID); err != nil {
		return err
	}
	if err := s.hintInEvent(eventID, hintID); err != nil {
		return err
	}
	if practiced {
		return s.queries.MarkRehearsalHintPracticed(s.ctx, db.MarkRehearsalHintPracticedParams{HintID: hintID, UserID: userID})
	}
	return s.queries.UnmarkRehearsalHintPracticed(s.ctx, db.UnmarkRehearsalHintPracticedParams{HintID: hintID, UserID: userID})
}
