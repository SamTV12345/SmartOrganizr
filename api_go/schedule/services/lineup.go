package services

import (
	"cmp"
	"context"
	"slices"
	"time"

	"api_go/kernel"
	"api_go/schedule/domain"

	"github.com/google/uuid"
)

// Planning tells who will probably be there: absences, the check of the sections and how
// often members come.
type Planning struct {
	events   *Events
	absences domain.Absences
	stats    domain.Statistics
}

func NewPlanning(events *Events, absences domain.Absences, stats domain.Statistics) *Planning {
	return &Planning{events, absences, stats}
}

// Report registers an absence of the user.
func (s *Planning) Report(ctx context.Context, club kernel.ClubID, user kernel.UserID, from, to, reason string) (domain.Absence, error) {
	if _, err := s.events.clubs.Member(ctx, club, user); err != nil {
		return domain.Absence{}, err
	}
	absence, err := domain.NewAbsence(domain.Absence{ID: uuid.NewString(), Club: club, User: user, Reason: reason}, from, to)
	if err != nil {
		return domain.Absence{}, err
	}
	if err := s.absences.Create(ctx, absence); err != nil {
		return domain.Absence{}, err
	}
	return s.absences.Get(ctx, club, absence.ID)
}

func (s *Planning) Withdraw(ctx context.Context, club kernel.ClubID, user kernel.UserID, id string) error {
	if _, err := s.events.clubs.Member(ctx, club, user); err != nil {
		return err
	}
	return s.absences.Delete(ctx, club, user, id)
}

func (s *Planning) MyAbsences(ctx context.Context, club kernel.ClubID, user kernel.UserID) ([]domain.Absence, error) {
	if _, err := s.events.clubs.Member(ctx, club, user); err != nil {
		return nil, err
	}
	return s.absences.Of(ctx, club, user)
}

type NamedAbsence struct {
	domain.Absence
	Name string
}

// Absences shows managers who is away.
func (s *Planning) Absences(ctx context.Context, club kernel.ClubID, user kernel.UserID) ([]NamedAbsence, error) {
	if _, err := manager(ctx, s.events.clubs, club, user); err != nil {
		return nil, err
	}
	absences, err := s.absences.List(ctx, club, time.Time{})
	if err != nil {
		return nil, err
	}
	roster, err := s.events.clubs.Roster(ctx, club)
	if err != nil {
		return nil, err
	}
	names := make(map[kernel.UserID]string, len(roster))
	for _, member := range roster {
		names[member.User] = member.Name
	}
	named := make([]NamedAbsence, 0, len(absences))
	for _, absence := range absences {
		named = append(named, NamedAbsence{absence, cmp.Or(names[absence.User], string(absence.User))})
	}
	return named, nil
}

// answered returns the members, what they said and who is away.
func (s *Planning) answered(ctx context.Context, event domain.Event) ([]domain.Member, []domain.Answer, domain.AbsentMembers, error) {
	roster, err := s.events.clubs.Roster(ctx, event.Club)
	if err != nil {
		return nil, nil, nil, err
	}
	answers, err := s.events.answers.Of(ctx, event.ID)
	if err != nil {
		return nil, nil, nil, err
	}
	absences, err := s.absences.List(ctx, event.Club, domain.Day(event.Start))
	return roster, answers, domain.AbsencesByUser(absences), err
}

func (s *Planning) Availability(ctx context.Context, club kernel.ClubID, user kernel.UserID, id kernel.EventID) ([]domain.Availability, error) {
	event, _, err := s.events.Any(ctx, club, user, id)
	if err != nil {
		return nil, err
	}
	roster, answers, absences, err := s.answered(ctx, event)
	return event.Availability(roster, answers, absences), err
}

// Lineups checks every event to come. How often it asks the database does not depend on
// how many there are.
func (s *Planning) Lineups(ctx context.Context, club kernel.ClubID, user kernel.UserID) ([]domain.Lineup, error) {
	if _, err := manager(ctx, s.events.clubs, club, user); err != nil {
		return nil, err
	}
	now := time.Now()
	events, err := s.events.events.List(ctx, []kernel.ClubID{club}, now)
	if err != nil {
		return nil, err
	}
	events = slices.DeleteFunc(events, func(event domain.Event) bool { return event.Cancelled })
	ids := make([]kernel.EventID, len(events))
	for i, event := range events {
		ids[i] = event.ID
	}
	answers, err := s.events.answers.OfAll(ctx, ids)
	if err != nil {
		return nil, err
	}
	sections, err := s.events.clubs.Sections(ctx, club)
	if err != nil {
		return nil, err
	}
	roster, err := s.events.clubs.Roster(ctx, club)
	if err != nil {
		return nil, err
	}
	absences, err := s.absences.List(ctx, club, domain.Day(now.UTC()))
	if err != nil {
		return nil, err
	}
	away, lineups := domain.AbsencesByUser(absences), make([]domain.Lineup, 0, len(events))
	for _, event := range events {
		lineups = append(lineups, event.Lineup(sections, roster, answers[event.ID], away))
	}
	return lineups, nil
}

// NamedLineup also says who plays, as far as the club lets managers see that.
type NamedLineup struct {
	domain.Lineup
	Members map[kernel.SectionID][]domain.Member // by name
	Hidden  bool                                 // somebody is left out
}

func (s *Planning) Lineup(ctx context.Context, club kernel.ClubID, user kernel.UserID, id kernel.EventID) (NamedLineup, error) {
	event, viewer, err := s.events.Managed(ctx, club, user, id)
	if err != nil {
		return NamedLineup{}, err
	}
	if event.Cancelled {
		return NamedLineup{}, domain.ErrLineupCancelled
	}
	known, err := s.events.clubs.Club(ctx, club)
	if err != nil {
		return NamedLineup{}, err
	}
	sections, err := s.events.clubs.Sections(ctx, club)
	if err != nil {
		return NamedLineup{}, err
	}
	roster, answers, absences, err := s.answered(ctx, event)
	if err != nil {
		return NamedLineup{}, err
	}
	lineup := NamedLineup{Lineup: event.Lineup(sections, roster, answers, absences), Members: map[kernel.SectionID][]domain.Member{}}
	slices.SortFunc(roster, func(a, b domain.Member) int { return cmp.Compare(a.Name, b.Name) })
	for _, member := range roster {
		counted := slices.ContainsFunc(lineup.Sections, func(s domain.SectionLineup) bool { return s.Section.ID == member.Section })
		switch {
		case !counted:
		case known.Feedback.Shows(viewer, member):
			lineup.Members[member.Section] = append(lineup.Members[member.Section], member)
		default:
			lineup.Hidden = true
		}
	}
	return lineup, nil
}

type Stats struct {
	Days     int
	Members  []domain.MemberStats
	Sections []domain.SectionStats
}

// Stats says how often members came, ever and in the last days.
func (s *Planning) Stats(ctx context.Context, club kernel.ClubID, user kernel.UserID, days int) (Stats, error) {
	if _, err := s.events.clubs.Member(ctx, club, user); err != nil {
		return Stats{}, err
	}
	roster, err := s.events.clubs.Roster(ctx, club)
	if err != nil {
		return Stats{}, err
	}
	now := time.Now()
	stats := Stats{Days: domain.StatsWindow(days)}
	counts, err := s.stats.Count(ctx, club, now.AddDate(0, 0, -stats.Days), now)
	if err != nil {
		return Stats{}, err
	}
	stats.Members, stats.Sections = counts.Stats(roster)
	return stats, nil
}
