package service

import (
	"api_go/controllers/dto"
	"api_go/db"
	"api_go/models"
	"database/sql"
	"errors"
	"sort"
	"time"
)

var ErrLineupCancelled = errors.New("a cancelled event has no lineup check")

// lineupBase is what every event of a club is checked against.
type lineupBase struct {
	sections []LineupSection
	members  []models.ClubMember
	lineup   []LineupMember
	absences map[string][]LineupAbsence
}

func (s *ClubEventService) loadLineupBase(clubID string, from time.Time) (lineupBase, error) {
	sectionRows, err := s.queries.ListClubSections(s.ctx, clubID)
	if err != nil {
		return lineupBase{}, err
	}
	members, err := s.members.GetAllMembersForClub(clubID)
	if err != nil {
		return lineupBase{}, err
	}
	absenceRows, err := s.queries.ListLineupAbsences(s.ctx, db.ListLineupAbsencesParams{
		ClubID: clubID, FromDay: calendarDay(from.UTC()),
	})
	if err != nil {
		return lineupBase{}, err
	}
	base := lineupBase{members: *members, absences: make(map[string][]LineupAbsence)}
	for _, r := range sectionRows {
		base.sections = append(base.sections, LineupSection{ID: r.ID, Name: r.Name, MinLineup: nullIntPtr(r.MinLineup)})
	}
	for _, m := range base.members {
		base.lineup = append(base.lineup, LineupMember{UserID: m.User.UserId, SectionID: m.SectionID})
	}
	for _, a := range absenceRows {
		base.absences[a.UserID] = append(base.absences[a.UserID], LineupAbsence{Start: a.StartDate, End: a.EndDate})
	}
	return base, nil
}

// ListLineup checks all upcoming, not cancelled events of a club (managers
// only). The number of queries does not depend on the number of events.
func (s *ClubEventService) ListLineup(clubID, userID string) ([]dto.EventLineupDto, error) {
	if err := s.requireManager(clubID, userID); err != nil {
		return nil, err
	}
	now := time.Now()
	events, err := s.queries.ListLineupEvents(s.ctx, db.ListLineupEventsParams{ClubID: clubID, Since: now})
	if err != nil {
		return nil, err
	}
	responseRows, err := s.queries.ListLineupResponses(s.ctx, db.ListLineupResponsesParams{ClubID: clubID, Since: now})
	if err != nil {
		return nil, err
	}
	base, err := s.loadLineupBase(clubID, now)
	if err != nil {
		return nil, err
	}
	responses := make(map[string]map[string]string, len(events))
	for _, r := range responseRows {
		if responses[r.EventID] == nil {
			responses[r.EventID] = map[string]string{}
		}
		responses[r.EventID][r.UserID] = r.Status
	}
	out := make([]dto.EventLineupDto, 0, len(events))
	for _, ev := range events {
		sections, unassigned := BuildLineup(
			LineupEvent{SectionID: ev.SectionFk.String, Start: ev.StartDate},
			base.sections, base.lineup, responses[ev.ID], base.absences,
		)
		out = append(out, lineupToDto(ev.ID, sections, unassigned))
	}
	return out, nil
}

// EventLineup checks one event and adds the members' names (managers only).
// Names follow the club's feedback visibility like the attendance matrix.
func (s *ClubEventService) EventLineup(clubID, userID, eventID string) (dto.EventLineupDto, error) {
	if err := s.requireManager(clubID, userID); err != nil {
		return dto.EventLineupDto{}, err
	}
	ev, err := s.queries.GetClubEventByID(s.ctx, db.GetClubEventByIDParams{ID: eventID, ClubID: clubID})
	if err != nil {
		return dto.EventLineupDto{}, err
	}
	if ev.Cancelled {
		return dto.EventLineupDto{}, ErrLineupCancelled
	}
	club, err := s.queries.FindClubByID(s.ctx, clubID)
	if err != nil {
		return dto.EventLineupDto{}, err
	}
	responseRows, err := s.queries.ListClubEventResponses(s.ctx, eventID)
	if err != nil {
		return dto.EventLineupDto{}, err
	}
	base, err := s.loadLineupBase(clubID, ev.StartDate)
	if err != nil {
		return dto.EventLineupDto{}, err
	}
	responses := make(map[string]string, len(responseRows))
	for _, r := range responseRows {
		responses[r.UserID] = r.Status
	}
	sections, unassigned := BuildLineup(
		LineupEvent{SectionID: ev.SectionFk.String, Start: ev.StartDate},
		base.sections, base.lineup, responses, base.absences,
	)
	out := lineupToDto(eventID, sections, unassigned)

	var viewer models.ClubMember
	for _, m := range base.members {
		if m.User.UserId == userID {
			viewer = m
		}
	}
	for i, section := range sections {
		for _, m := range base.members {
			answer, ok := section.Answers[m.User.UserId]
			if !ok {
				continue
			}
			if m.User.UserId != userID && !rowVisible(club.Club.FeedbackVisibility, true, viewer, m) {
				out.NamesHidden = true
				continue
			}
			out.Sections[i].Members = append(out.Sections[i].Members, dto.LineupMemberDto{
				UserID:      m.User.UserId,
				DisplayName: buildDisplayName(m.User.Firstname, m.User.Lastname, m.User.Username, m.User.UserId),
				Answer:      answer,
			})
		}
		rows := out.Sections[i].Members
		sort.Slice(rows, func(a, b int) bool { return rows[a].DisplayName < rows[b].DisplayName })
	}
	return out, nil
}

func lineupToDto(eventID string, sections []SectionLineup, unassigned int) dto.EventLineupDto {
	out := dto.EventLineupDto{
		EventID:         eventID,
		Sections:        make([]dto.LineupSectionDto, 0, len(sections)),
		UnassignedCount: unassigned,
	}
	for _, l := range sections {
		out.Sections = append(out.Sections, dto.LineupSectionDto{
			SectionID:   l.Section.ID,
			SectionName: l.Section.Name,
			MinLineup:   l.Section.MinLineup,
			YesCount:    l.Yes,
			MaybeCount:  l.Maybe,
			OpenCount:   l.Open,
			NoCount:     l.No,
			Status:      l.Status,
		})
	}
	return out
}

func nullIntPtr(v sql.NullInt32) *int {
	if !v.Valid {
		return nil
	}
	i := int(v.Int32)
	return &i
}
