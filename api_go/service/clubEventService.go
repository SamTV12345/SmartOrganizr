package service

import (
	"api_go/controllers/dto"
	"api_go/db"
	"api_go/models"
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

var ErrNoClubAccess = errors.New("no club access")
var ErrManageForbidden = errors.New("insufficient role permissions")

type ClubEventService struct {
	queries *db.Queries
	ctx     context.Context
	members ClubMemberService
	hub     *NotificationHub
}

func NewClubEventService(queries *db.Queries, members ClubMemberService, hub *NotificationHub) ClubEventService {
	return ClubEventService{queries: queries, ctx: context.Background(), members: members, hub: hub}
}

// canManage mirrors controllers.canManageEvents (Admin/CoAdmin). Kept here to
// avoid a controller->service import cycle.
func canManage(role models.ClubRole) bool {
	return role == models.Admin || role == models.CoAdmin
}

func (s *ClubEventService) requireMember(clubID, userID string) (models.ClubRole, error) {
	role, err := s.members.GetRoleInClub(clubID, userID)
	if err != nil {
		return "", ErrNoClubAccess
	}
	return role, nil
}

func (s *ClubEventService) requireManager(clubID, userID string) error {
	role, err := s.requireMember(clubID, userID)
	if err != nil {
		return err
	}
	if !canManage(role) {
		return ErrManageForbidden
	}
	return nil
}

// eventAuthority is what the caller may do with events: the club-wide role plus
// the Registerführer relationship. It is loaded in one query.
type eventAuthority struct {
	role          models.ClubRole
	sectionID     string
	isSectionLead bool
}

func (s *ClubEventService) authority(clubID, userID string) (eventAuthority, error) {
	participant, err := s.members.GetParticipant(clubID, userID)
	if err != nil {
		return eventAuthority{}, ErrNoClubAccess
	}
	return eventAuthority{
		role:          models.ClubRole(participant.Role),
		sectionID:     participant.SectionFk.String,
		isSectionLead: participant.SectionLeader,
	}, nil
}

// mayManage reports whether the caller may create or change an event aimed at
// the given section. Leaders and co-leaders may do anything; a Registerführer
// may manage the events of their own section, but never club-wide ones — those
// concern members they do not lead.
func (a eventAuthority) mayManage(section sql.NullString) bool {
	if canManage(a.role) {
		return true
	}
	if !a.isSectionLead || a.sectionID == "" {
		return false
	}
	return section.Valid && section.String == a.sectionID
}

// requireEventAuthority is the section-aware replacement for requireManager.
// Passing both the current and the target section matters on edits: otherwise a
// Registerführer could push an event out of their section or pull a club-wide
// event into it.
func (s *ClubEventService) requireEventAuthority(clubID, userID string, sections ...sql.NullString) error {
	auth, err := s.authority(clubID, userID)
	if err != nil {
		return err
	}
	for _, section := range sections {
		if !auth.mayManage(section) {
			return ErrManageForbidden
		}
	}
	return nil
}

func parseRFC3339(value string) (sql.NullTime, error) {
	v := strings.TrimSpace(value)
	if v == "" {
		return sql.NullTime{}, nil
	}
	t, err := time.Parse(time.RFC3339, v)
	if err != nil {
		return sql.NullTime{}, err
	}
	return sql.NullTime{Time: t, Valid: true}, nil
}

func normalizeEventType(t string) string {
	switch strings.ToUpper(strings.TrimSpace(t)) {
	case "CONCERT":
		return "CONCERT"
	case "OTHER":
		return "OTHER"
	default:
		return "REHEARSAL"
	}
}

func normalizeStatus(s string) (string, error) {
	switch strings.ToUpper(strings.TrimSpace(s)) {
	case "YES":
		return "YES", nil
	case "NO":
		return "NO", nil
	case "MAYBE":
		return "MAYBE", nil
	default:
		return "", errors.New("status must be YES, NO or MAYBE")
	}
}

func nullableString(v *string) sql.NullString {
	if v == nil || strings.TrimSpace(*v) == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: *v, Valid: true}
}

func nullableFloat(v *float64) sql.NullFloat64 {
	if v == nil {
		return sql.NullFloat64{}
	}
	return sql.NullFloat64{Float64: *v, Valid: true}
}

// maxSeriesOccurrences is the hard cap on materialized occurrences per series.
const maxSeriesOccurrences = 52

// seriesOccurrenceStarts expands a recurrence into concrete start times
// (including the initial start). Frequencies advance via AddDate so MONTHLY
// respects calendar-month lengths. `until` is an inclusive upper bound.
func seriesOccurrenceStarts(start time.Time, frequency string, until time.Time) ([]time.Time, error) {
	var addYears, addMonths, addDays int
	switch strings.ToUpper(strings.TrimSpace(frequency)) {
	case "WEEKLY":
		addDays = 7
	case "BIWEEKLY":
		addDays = 14
	case "MONTHLY":
		addMonths = 1
	default:
		return nil, errors.New("repeat.frequency must be WEEKLY, BIWEEKLY or MONTHLY")
	}
	if !until.After(start) {
		return nil, errors.New("repeat.until must be after startDate")
	}
	starts := []time.Time{start}
	for next := start.AddDate(addYears, addMonths, addDays); !next.After(until); next = next.AddDate(addYears, addMonths, addDays) {
		starts = append(starts, next)
		if len(starts) > maxSeriesOccurrences {
			return nil, errors.New("a series may contain at most 52 occurrences")
		}
	}
	return starts, nil
}

// Create inserts a new event (manager only) and notifies all club members.
// With a repeat payload it materializes the whole series as independent event
// rows sharing one series id; members are notified once for the series.
func (s *ClubEventService) Create(clubID, userID string, in dto.ClubEventUpsertDto) (dto.ClubEventDto, error) {
	// The section is only known after resolveSection below, so authorization
	// happens there — see the requireEventAuthority call after it.
	start, err := parseRFC3339(in.StartDate)
	if err != nil || !start.Valid {
		return dto.ClubEventDto{}, errors.New("startDate must be a valid RFC3339 timestamp")
	}
	var end sql.NullTime
	if in.EndDate != nil {
		end, err = parseRFC3339(*in.EndDate)
		if err != nil {
			return dto.ClubEventDto{}, errors.New("endDate must be a valid RFC3339 timestamp")
		}
	}
	if strings.TrimSpace(in.Summary) == "" {
		return dto.ClubEventDto{}, errors.New("summary is required")
	}
	sectionFk, err := s.resolveSection(clubID, in.SectionID)
	if err != nil {
		return dto.ClubEventDto{}, err
	}
	if err := s.requireEventAuthority(clubID, userID, sectionFk); err != nil {
		return dto.ClubEventDto{}, err
	}

	starts := []time.Time{start.Time}
	var seriesID sql.NullString
	if in.Repeat != nil {
		until, err := parseRFC3339(in.Repeat.Until)
		if err != nil || !until.Valid {
			return dto.ClubEventDto{}, errors.New("repeat.until must be a valid RFC3339 timestamp")
		}
		starts, err = seriesOccurrenceStarts(start.Time, in.Repeat.Frequency, until.Time)
		if err != nil {
			return dto.ClubEventDto{}, err
		}
		seriesID = sql.NullString{String: uuid.NewString(), Valid: true}
	}
	var duration time.Duration
	if end.Valid {
		duration = end.Time.Sub(start.Time)
	}

	firstID := ""
	for _, occStart := range starts {
		occEnd := sql.NullTime{}
		if end.Valid {
			occEnd = sql.NullTime{Time: occStart.Add(duration), Valid: true}
		}
		id := uuid.NewString()
		if firstID == "" {
			firstID = id
		}
		if err := s.queries.CreateClubEvent(s.ctx, db.CreateClubEventParams{
			ID:              id,
			ClubID:          clubID,
			Summary:         in.Summary,
			Description:     nullableString(in.Description),
			Location:        nullableString(in.Location),
			GeoDateX:        nullableFloat(in.GeoDateX),
			GeoDateY:        nullableFloat(in.GeoDateY),
			EventType:       normalizeEventType(in.EventType),
			StartDate:       occStart,
			EndDate:         occEnd,
			CreatedByUserID: userID,
			SectionFk:       sectionFk,
			SeriesID:        seriesID,
		}); err != nil {
			return dto.ClubEventDto{}, err
		}
	}
	// One notification per series, not per occurrence.
	s.notifyMembers(sectionFk, NotificationEvent{
		Type: NotifClubEventCreated, ClubID: clubID, EventID: firstID, Preview: in.Summary,
		Actor: userID, Start: start.Time, Location: nullableString(in.Location).String,
	})
	return s.getOne(clubID, userID, firstID)
}

// resolveSection validates an optional section id against the club.
func (s *ClubEventService) resolveSection(clubID string, sectionID *string) (sql.NullString, error) {
	if sectionID == nil || *sectionID == "" {
		return sql.NullString{}, nil
	}
	if _, err := s.queries.FindClubSection(s.ctx, db.FindClubSectionParams{ID: *sectionID, ClubID: clubID}); err != nil {
		return sql.NullString{}, errors.New("section not found in this club")
	}
	return db.NewSQLNullString(*sectionID), nil
}

// Update edits an event (manager only).
func (s *ClubEventService) Update(clubID, userID, eventID string, in dto.ClubEventUpsertDto) (dto.ClubEventDto, error) {
	existing, err := s.queries.GetClubEventByID(s.ctx, db.GetClubEventByIDParams{ID: eventID, ClubID: clubID})
	if err != nil {
		return dto.ClubEventDto{}, errors.New("event not found")
	}
	if strings.TrimSpace(in.Summary) == "" {
		return dto.ClubEventDto{}, errors.New("summary is required")
	}
	start, err := parseRFC3339(in.StartDate)
	if err != nil || !start.Valid {
		return dto.ClubEventDto{}, errors.New("startDate must be a valid RFC3339 timestamp")
	}
	var end sql.NullTime
	if in.EndDate != nil {
		end, err = parseRFC3339(*in.EndDate)
		if err != nil {
			return dto.ClubEventDto{}, errors.New("endDate must be a valid RFC3339 timestamp")
		}
	}
	sectionFk, err := s.resolveSection(clubID, in.SectionID)
	if err != nil {
		return dto.ClubEventDto{}, err
	}
	// Both sides must be within the caller's authority: the section the event is
	// in today, and the one it would move to.
	if err := s.requireEventAuthority(clubID, userID, existing.SectionFk, sectionFk); err != nil {
		return dto.ClubEventDto{}, err
	}
	if err := s.queries.UpdateClubEvent(s.ctx, db.UpdateClubEventParams{
		Summary:     in.Summary,
		Description: nullableString(in.Description),
		Location:    nullableString(in.Location),
		GeoDateX:    nullableFloat(in.GeoDateX),
		GeoDateY:    nullableFloat(in.GeoDateY),
		EventType:   normalizeEventType(in.EventType),
		StartDate:   start.Time,
		EndDate:     end,
		SectionFk:   sectionFk,
		ID:          eventID,
		ClubID:      clubID,
	}); err != nil {
		return dto.ClubEventDto{}, err
	}
	location := nullableString(in.Location).String
	if change := eventChange(existing, start.Time, end, location); change != "" && !existing.Cancelled {
		s.notifyMembers(sectionFk, NotificationEvent{
			Type: NotifClubEventUpdated, ClubID: clubID, EventID: eventID, Preview: in.Summary,
			Actor: userID, Start: start.Time, Location: location, Change: change,
		})
	}
	return s.getOne(clubID, userID, eventID)
}

// eventChange tells what changed that people have to know, or "". Times are stored
// without fractions of a second.
func eventChange(before db.ClubEvent, start time.Time, end sql.NullTime, location string) string {
	same := func(a, b time.Time) bool { return a.Truncate(time.Second).Equal(b.Truncate(time.Second)) }
	switch {
	case !same(before.StartDate, start), before.EndDate.Valid != end.Valid, !same(before.EndDate.Time, end.Time):
		return EventMoved
	case strings.TrimSpace(before.Location.String) != strings.TrimSpace(location):
		return EventRelocated
	}
	return ""
}

// Cancel soft-cancels an event and notifies members.
func (s *ClubEventService) Cancel(clubID, userID, eventID string) error {
	ev, err := s.queries.GetClubEventByID(s.ctx, db.GetClubEventByIDParams{ID: eventID, ClubID: clubID})
	if err != nil {
		return errors.New("event not found")
	}
	if err := s.requireEventAuthority(clubID, userID, ev.SectionFk); err != nil {
		return err
	}
	if err := s.queries.SoftCancelClubEvent(s.ctx, db.SoftCancelClubEventParams{ID: eventID, ClubID: clubID}); err != nil {
		return err
	}
	s.notifyMembers(ev.SectionFk, NotificationEvent{
		Type: NotifClubEventCancelled, ClubID: clubID, EventID: eventID, Preview: ev.Summary,
		Actor: userID, Start: ev.StartDate, Location: ev.Location.String,
	})
	return nil
}

// Reinstate undoes a cancellation. Without it a mistakenly cancelled event
// stayed cancelled forever, since the server also refuses responses for it.
func (s *ClubEventService) Reinstate(clubID, userID, eventID string) error {
	ev, err := s.queries.GetClubEventByID(s.ctx, db.GetClubEventByIDParams{ID: eventID, ClubID: clubID})
	if err != nil {
		return errors.New("event not found")
	}
	if err := s.requireEventAuthority(clubID, userID, ev.SectionFk); err != nil {
		return err
	}
	if err := s.queries.ReinstateClubEvent(s.ctx, db.ReinstateClubEventParams{ID: eventID, ClubID: clubID}); err != nil {
		return err
	}
	// Reuses the "created" notification: the audience needs to know the event is
	// back on, and an open page has no separate type for a revoked cancellation.
	s.notifyMembers(ev.SectionFk, NotificationEvent{
		Type: NotifClubEventCreated, ClubID: clubID, EventID: eventID, Preview: ev.Summary,
		Actor: userID, Start: ev.StartDate, Location: ev.Location.String, Change: EventReinstated,
	})
	return nil
}

// Delete permanently removes an event (manager only). Deleting one occurrence
// of a series leaves the remaining occurrences untouched.
func (s *ClubEventService) Delete(clubID, userID, eventID string) error {
	ev, err := s.queries.GetClubEventByID(s.ctx, db.GetClubEventByIDParams{ID: eventID, ClubID: clubID})
	if err != nil {
		return errors.New("event not found")
	}
	if err := s.requireEventAuthority(clubID, userID, ev.SectionFk); err != nil {
		return err
	}
	return s.queries.DeleteClubEvent(s.ctx, db.DeleteClubEventParams{ID: eventID, ClubID: clubID})
}

// DeleteSeries permanently removes every occurrence of the series the given
// event belongs to (manager only). Events without a series are rejected.
func (s *ClubEventService) DeleteSeries(clubID, userID, eventID string) error {
	if err := s.requireManager(clubID, userID); err != nil {
		return err
	}
	ev, err := s.queries.GetClubEventByID(s.ctx, db.GetClubEventByIDParams{ID: eventID, ClubID: clubID})
	if err != nil {
		return errors.New("event not found")
	}
	if !ev.SeriesID.Valid {
		return errors.New("event is not part of a series")
	}
	_, err = s.queries.DeleteClubEventSeries(s.ctx, db.DeleteClubEventSeriesParams{
		SeriesID: ev.SeriesID, ClubID: clubID,
	})
	return err
}

// ListForClub returns a club's upcoming events with the caller's own response.
func (s *ClubEventService) ListForClub(clubID, userID string, since time.Time) ([]dto.ClubEventDto, error) {
	if _, err := s.requireMember(clubID, userID); err != nil {
		return nil, err
	}
	rows, err := s.queries.ListClubEventsForClub(s.ctx, db.ListClubEventsForClubParams{
		UserID: userID, ClubID: clubID, Since: since,
	})
	if err != nil {
		return nil, err
	}
	out := make([]dto.ClubEventDto, 0, len(rows))
	for _, r := range rows {
		out = append(out, dto.ClubEventDto{
			ID:             r.ID,
			ClubID:         r.ClubID,
			Summary:        r.Summary,
			Description:    r.Description.String,
			Location:       r.Location.String,
			GeoDateX:       nullFloatPtr(r.GeoDateX),
			GeoDateY:       nullFloatPtr(r.GeoDateY),
			EventType:      r.EventType,
			StartDate:      r.StartDate.Format(time.RFC3339),
			EndDate:        nullTimeRFC(r.EndDate),
			Cancelled:      r.Cancelled,
			SeriesID:       r.SeriesID.String,
			SectionID:      r.SectionFk.String,
			SectionName:    r.SectionName.String,
			MyStatus:       r.MyStatus.String,
			MyReason:       r.MyReason.String,
			YesCount:       int(r.YesCount),
			NoCount:        int(r.NoCount),
			MaybeCount:     int(r.MaybeCount),
			UndecidedCount: undecided(r.MemberCount, r.YesCount, r.NoCount, r.MaybeCount),
		})
	}
	// How long is this series? The frequency itself is not stored (occurrences
	// are independent rows sharing a series_id), so the size is what we can
	// honestly report — and it is what the UI badge needs.
	if sizes := s.seriesSizes(clubID); len(sizes) > 0 {
		for i := range out {
			if out[i].SeriesID != "" {
				out[i].SeriesCount = sizes[out[i].SeriesID]
			}
		}
	}
	return out, nil
}

// seriesSizes maps series id to number of occurrences for one club, in a single
// query. Returns nil on error — a missing badge is better than a failed list.
func (s *ClubEventService) seriesSizes(clubID string) map[string]int {
	rows, err := s.queries.CountClubEventsPerSeries(s.ctx, clubID)
	if err != nil {
		return nil
	}
	sizes := make(map[string]int, len(rows))
	for _, row := range rows {
		if row.SeriesID.Valid {
			sizes[row.SeriesID.String] = int(row.Occurrences)
		}
	}
	return sizes
}

// ListForUser returns native events across all of the caller's clubs.
func (s *ClubEventService) ListForUser(userID string, since time.Time) ([]dto.ClubEventDto, error) {
	rows, err := s.queries.ListClubEventsForUser(s.ctx, db.ListClubEventsForUserParams{
		UserID: userID, Since: since,
	})
	if err != nil {
		return nil, err
	}
	out := make([]dto.ClubEventDto, 0, len(rows))
	for _, r := range rows {
		out = append(out, dto.ClubEventDto{
			ID:             r.ID,
			ClubID:         r.ClubID,
			ClubName:       r.ClubName,
			Summary:        r.Summary,
			Description:    r.Description.String,
			Location:       r.Location.String,
			GeoDateX:       nullFloatPtr(r.GeoDateX),
			GeoDateY:       nullFloatPtr(r.GeoDateY),
			EventType:      r.EventType,
			StartDate:      r.StartDate.Format(time.RFC3339),
			EndDate:        nullTimeRFC(r.EndDate),
			Cancelled:      r.Cancelled,
			SeriesID:       r.SeriesID.String,
			SectionID:      r.SectionFk.String,
			SectionName:    r.SectionName.String,
			MyStatus:       r.MyStatus.String,
			MyReason:       r.MyReason.String,
			YesCount:       int(r.YesCount),
			NoCount:        int(r.NoCount),
			MaybeCount:     int(r.MaybeCount),
			UndecidedCount: undecided(r.MemberCount, r.YesCount, r.NoCount, r.MaybeCount),
		})
	}
	return out, nil
}

// ListForUserFeed returns raw event rows across all of the user's clubs for
// the ICS calendar feed. Unlike ListForUser it keeps cancelled events so the
// feed can emit STATUS:CANCELLED instead of silently dropping them.
func (s *ClubEventService) ListForUserFeed(userID string, since time.Time) ([]db.ListClubEventsForUserFeedRow, error) {
	return s.queries.ListClubEventsForUserFeed(s.ctx, db.ListClubEventsForUserFeedParams{
		UserID: userID, Since: since,
	})
}

// Respond upserts the caller's RSVP and notifies managers.
func (s *ClubEventService) Respond(clubID, userID, eventID string, in dto.ClubEventResponseDto) error {
	if _, err := s.requireMember(clubID, userID); err != nil {
		return err
	}
	ev, err := s.queries.GetClubEventByID(s.ctx, db.GetClubEventByIDParams{ID: eventID, ClubID: clubID})
	if err != nil {
		return errors.New("event not found")
	}
	if ev.Cancelled {
		return errors.New("cannot respond to a cancelled event")
	}
	if ev.SectionFk.Valid {
		// Section events collect responses from that section only — a Leiter
		// who doesn't play in the register isn't part of the audience either.
		participant, err := s.members.GetParticipant(clubID, userID)
		if err != nil || participant.SectionFk.String != ev.SectionFk.String {
			return errors.New("this event is limited to a section you are not part of")
		}
	}
	status, err := normalizeStatus(in.Status)
	if err != nil {
		return err
	}
	if err := s.queries.UpsertClubEventResponse(s.ctx, db.UpsertClubEventResponseParams{
		EventID: eventID, UserID: userID, Status: status, Reason: nullableString(in.Reason),
	}); err != nil {
		return err
	}
	s.notifyManagers(clubID, eventID, userID)
	return nil
}

// Attendance returns the matrix for an event, filtered by club visibility.
func (s *ClubEventService) Attendance(clubID, userID, eventID string) (dto.AttendanceDto, error) {
	role, err := s.requireMember(clubID, userID)
	if err != nil {
		return dto.AttendanceDto{}, err
	}
	ev, err := s.queries.GetClubEventByID(s.ctx, db.GetClubEventByIDParams{ID: eventID, ClubID: clubID})
	if err != nil {
		return dto.AttendanceDto{}, errors.New("event not found")
	}
	club, err := s.queries.FindClubByID(s.ctx, clubID)
	if err != nil {
		return dto.AttendanceDto{}, err
	}
	members, err := s.members.GetAllMembersForClub(clubID)
	if err != nil {
		return dto.AttendanceDto{}, err
	}
	responses, err := s.queries.ListClubEventResponses(s.ctx, eventID)
	if err != nil {
		return dto.AttendanceDto{}, err
	}

	// Section events only concern that section's members: the matrix, the
	// counts and the undecided denominator are all scoped to the audience.
	audience := make([]models.ClubMember, 0, len(*members))
	var viewer models.ClubMember
	for _, m := range *members {
		if m.User.UserId == userID {
			viewer = m
		}
		if !ev.SectionFk.Valid || m.SectionID == ev.SectionFk.String {
			audience = append(audience, m)
		}
	}
	inAudience := make(map[string]bool, len(audience))
	for _, m := range audience {
		inAudience[m.User.UserId] = true
	}

	// Index responses by user; count only audience responses (targeting may
	// have changed after people responded).
	byUser := make(map[string]db.ListClubEventResponsesRow, len(responses))
	var yes, no, maybe int
	for _, r := range responses {
		if !inAudience[r.UserID] {
			continue
		}
		byUser[r.UserID] = r
		switch r.Status {
		case "YES":
			yes++
		case "NO":
			no++
		case "MAYBE":
			maybe++
		}
	}
	undecidedCount := len(audience) - (yes + no + maybe)
	if undecidedCount < 0 {
		undecidedCount = 0
	}
	result := dto.AttendanceDto{
		EventID:        eventID,
		YesCount:       yes,
		NoCount:        no,
		MaybeCount:     maybe,
		UndecidedCount: undecidedCount,
		Rows:           []dto.AttendanceRowDto{},
	}

	isManager := canManage(role)
	for _, m := range audience {
		own := m.User.UserId == userID
		if !own && !rowVisible(club.Club.FeedbackVisibility, isManager, viewer, m) {
			continue
		}
		row := dto.AttendanceRowDto{
			UserID:      m.User.UserId,
			DisplayName: buildDisplayName(m.User.Firstname, m.User.Lastname, m.User.Username, m.User.UserId),
			Status:      "UNDECIDED",
		}
		if r, ok := byUser[m.User.UserId]; ok {
			row.Status = r.Status
			if own || rowVisible(club.Club.ReasonVisibility, isManager, viewer, m) {
				row.Reason = r.Reason.String
			}
		}
		result.Rows = append(result.Rows, row)
	}
	return result, nil
}

// rowVisible reports whether the viewer may see another member's row data
// given a club visibility token (as stored by the club create/settings form).
// Unknown, non-empty tokens fail safe to manager-only.
func rowVisible(token string, isManager bool, viewer, row models.ClubMember) bool {
	switch strings.ToLower(strings.TrimSpace(token)) {
	case "", "all", "all-members":
		return true
	case "leaders-and-authorized":
		return isManager || viewer.Authorized
	case "only-authorized":
		// Strictly the manager-granted flag: even a LEITER without it sees
		// only their own row (they can grant themselves the flag if needed).
		return viewer.Authorized
	case "managers":
		return isManager
	case "section":
		// Registerführer see the members of their own section; managers all.
		if isManager {
			return true
		}
		return viewer.SectionLeader && viewer.SectionID != "" && viewer.SectionID == row.SectionID
	case "self":
		return false
	default:
		return isManager
	}
}

// GetOne returns a single event for a club member, including cancelled or past
// events that the since-filtered lists no longer contain.
func (s *ClubEventService) GetOne(clubID, userID, eventID string) (dto.ClubEventDto, error) {
	return s.getOne(clubID, userID, eventID)
}

func (s *ClubEventService) getOne(clubID, userID, eventID string) (dto.ClubEventDto, error) {
	events, err := s.ListForClub(clubID, userID, time.Unix(0, 0))
	if err != nil {
		return dto.ClubEventDto{}, err
	}
	for _, e := range events {
		if e.ID == eventID {
			return e, nil
		}
	}
	ev, err := s.queries.GetClubEventByID(s.ctx, db.GetClubEventByIDParams{ID: eventID, ClubID: clubID})
	if err != nil {
		return dto.ClubEventDto{}, err
	}
	out := dto.ClubEventDto{
		ID: ev.ID, ClubID: ev.ClubID, Summary: ev.Summary, Description: ev.Description.String,
		Location: ev.Location.String, GeoDateX: nullFloatPtr(ev.GeoDateX), GeoDateY: nullFloatPtr(ev.GeoDateY),
		EventType: ev.EventType, StartDate: ev.StartDate.Format(time.RFC3339), EndDate: nullTimeRFC(ev.EndDate),
		Cancelled: ev.Cancelled, SeriesID: ev.SeriesID.String, SectionID: ev.SectionFk.String,
	}
	if ev.SectionFk.Valid {
		if section, err := s.queries.FindClubSection(s.ctx, db.FindClubSectionParams{ID: ev.SectionFk.String, ClubID: clubID}); err == nil {
			out.SectionName = section.Name
		}
	}
	return out, nil
}

// notifyMembers publishes to the event's audience: everyone for whole-club
// events, the section's members plus managers for section events.
func (s *ClubEventService) notifyMembers(sectionFk sql.NullString, event NotificationEvent) {
	if s.hub == nil {
		return
	}
	members, err := s.members.GetAllMembersForClub(event.ClubID)
	if err != nil {
		return
	}
	for _, m := range *members {
		if sectionFk.Valid && m.SectionID != sectionFk.String && !canManage(m.Role) {
			continue
		}
		s.hub.Publish(m.User.UserId, event)
	}
}

func (s *ClubEventService) notifyManagers(clubID, eventID, responderID string) {
	if s.hub == nil {
		return
	}
	members, err := s.members.GetAllMembersForClub(clubID)
	if err != nil {
		return
	}
	for _, m := range *members {
		if canManage(m.Role) && m.User.UserId != responderID {
			s.hub.Publish(m.User.UserId, NotificationEvent{
				Type: NotifClubEventResponse, ClubID: clubID, EventID: eventID,
			})
		}
	}
}

func undecided(memberCount, yes, no, maybe int64) int {
	v := memberCount - (yes + no + maybe)
	if v < 0 {
		return 0
	}
	return int(v)
}

func nullFloatPtr(v sql.NullFloat64) *float64 {
	if !v.Valid {
		return nil
	}
	f := v.Float64
	return &f
}

func nullTimeRFC(v sql.NullTime) string {
	if !v.Valid {
		return ""
	}
	return v.Time.Format(time.RFC3339)
}
