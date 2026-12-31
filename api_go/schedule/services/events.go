package services

import (
	"context"
	"slices"
	"time"

	"api_go/kernel"
	"api_go/schedule/domain"

	"github.com/google/uuid"
)

type Events struct {
	events    domain.Events
	answers   domain.Answers
	clubs     Clubs
	announcer Announcer
}

func NewEvents(events domain.Events, answers domain.Answers, clubs Clubs, announcer Announcer) *Events {
	return &Events{events, answers, clubs, announcer}
}

// Visible returns an event the member may see. Others look as if they did not exist.
func (s *Events) Visible(ctx context.Context, club kernel.ClubID, user kernel.UserID, id kernel.EventID) (domain.Event, domain.Member, error) {
	member, err := s.clubs.Member(ctx, club, user)
	if err != nil {
		return domain.Event{}, member, err
	}
	event, err := s.events.Get(ctx, club, id)
	if err == nil && !event.VisibleTo(member) {
		err = domain.ErrEventNotFound
	}
	return event, member, err
}

// Any returns an event to every member of the club, also of other sections.
func (s *Events) Any(ctx context.Context, club kernel.ClubID, user kernel.UserID, id kernel.EventID) (domain.Event, domain.Member, error) {
	member, err := s.clubs.Member(ctx, club, user)
	if err != nil {
		return domain.Event{}, member, err
	}
	event, err := s.events.Get(ctx, club, id)
	return event, member, err
}

// manager lets only those pass who manage the whole club.
func manager(ctx context.Context, clubs Clubs, club kernel.ClubID, user kernel.UserID) (domain.Member, error) {
	member, err := clubs.Member(ctx, club, user)
	if err == nil && !member.Manages {
		err = domain.ErrMayNotManage
	}
	return member, err
}

// Managed returns an event to a manager of the whole club.
func (s *Events) Managed(ctx context.Context, club kernel.ClubID, user kernel.UserID, id kernel.EventID) (domain.Event, domain.Member, error) {
	member, err := manager(ctx, s.clubs, club, user)
	if err != nil {
		return domain.Event{}, member, err
	}
	event, err := s.events.Get(ctx, club, id)
	return event, member, err
}

// toChange returns an event to those who manage it, which includes whoever leads its section.
func (s *Events) toChange(ctx context.Context, club kernel.ClubID, user kernel.UserID, id kernel.EventID) (domain.Event, domain.Member, error) {
	event, member, err := s.Any(ctx, club, user, id)
	if err == nil && !member.MayManage(event.Section) {
		err = domain.ErrMayNotManage
	}
	return event, member, err
}

func (s *Events) checkSection(ctx context.Context, club kernel.ClubID, id kernel.SectionID) error {
	if id == "" {
		return nil
	}
	sections, err := s.clubs.Sections(ctx, club)
	if err == nil && !slices.ContainsFunc(sections, func(section domain.Section) bool { return section.ID == id }) {
		err = domain.ErrEventSection
	}
	return err
}

// Create plans an event, or a series that members hear about once.
func (s *Events) Create(ctx context.Context, user kernel.UserID, event domain.Event, repeat *domain.Repeat) (domain.Overview, error) {
	member, err := s.clubs.Member(ctx, event.Club, user)
	if err != nil {
		return domain.Overview{}, err
	}
	if event, err = domain.NewEvent(event); err != nil {
		return domain.Overview{}, err
	}
	if err := s.checkSection(ctx, event.Club, event.Section); err != nil {
		return domain.Overview{}, err
	}
	if !member.MayManage(event.Section) {
		return domain.Overview{}, domain.ErrMayNotManage
	}
	event.CreatedBy = user
	events := []domain.Event{event}
	if repeat != nil {
		event.Series = uuid.NewString()
		if events, err = repeat.Occurrences(event); err != nil {
			return domain.Overview{}, err
		}
	}
	for i := range events {
		events[i].ID = kernel.EventID(uuid.NewString())
	}
	if err := s.events.Create(ctx, events); err != nil {
		return domain.Overview{}, err
	}
	s.announce(ctx, domain.Created, events[0], user)
	return s.Get(ctx, event.Club, user, events[0].ID)
}

// Change needs the right to manage both the section the event had and the one it gets.
// Otherwise who leads a section could pull events of the whole club into it.
func (s *Events) Change(ctx context.Context, user kernel.UserID, changed domain.Event) (domain.Overview, error) {
	before, member, err := s.toChange(ctx, changed.Club, user, changed.ID)
	if err != nil {
		return domain.Overview{}, err
	}
	if changed, err = domain.NewEvent(changed); err != nil {
		return domain.Overview{}, err
	}
	if err := s.checkSection(ctx, changed.Club, changed.Section); err != nil {
		return domain.Overview{}, err
	}
	if !member.MayManage(changed.Section) {
		return domain.Overview{}, domain.ErrMayNotManage
	}
	if err := s.events.Change(ctx, changed); err != nil {
		return domain.Overview{}, err
	}
	if what := changed.Since(before); what != domain.Nothing && !before.Cancelled {
		s.announce(ctx, what, changed, user)
	}
	return s.Get(ctx, changed.Club, user, changed.ID)
}

func (s *Events) Cancel(ctx context.Context, club kernel.ClubID, user kernel.UserID, id kernel.EventID) error {
	return s.setCancelled(ctx, club, user, id, true, domain.Cancelled)
}

// Reinstate undoes a cancellation.
func (s *Events) Reinstate(ctx context.Context, club kernel.ClubID, user kernel.UserID, id kernel.EventID) error {
	return s.setCancelled(ctx, club, user, id, false, domain.Reinstated)
}

func (s *Events) setCancelled(ctx context.Context, club kernel.ClubID, user kernel.UserID, id kernel.EventID, cancelled bool, what domain.Happening) error {
	event, _, err := s.toChange(ctx, club, user, id)
	if err != nil {
		return err
	}
	if err := s.events.SetCancelled(ctx, event, cancelled); err != nil {
		return err
	}
	s.announce(ctx, what, event, user)
	return nil
}

// Delete removes one event, also if it belongs to a series.
func (s *Events) Delete(ctx context.Context, club kernel.ClubID, user kernel.UserID, id kernel.EventID) error {
	event, _, err := s.toChange(ctx, club, user, id)
	if err != nil {
		return err
	}
	return s.events.Delete(ctx, event)
}

func (s *Events) DeleteSeries(ctx context.Context, club kernel.ClubID, user kernel.UserID, id kernel.EventID) error {
	event, _, err := s.Managed(ctx, club, user, id)
	if err != nil {
		return err
	}
	if event.Series == "" {
		return domain.ErrNoSeries
	}
	return s.events.DeleteSeries(ctx, club, event.Series)
}

// announce tells everybody who can see the event.
func (s *Events) announce(ctx context.Context, what domain.Happening, event domain.Event, by kernel.UserID) {
	roster, err := s.clubs.Roster(ctx, event.Club)
	if err != nil {
		return
	}
	roster = slices.DeleteFunc(roster, func(member domain.Member) bool { return !event.VisibleTo(member) })
	s.announcer.Announce(ctx, usersOf(roster), what, event, by)
}

// List returns the events of a club, also the cancelled ones.
func (s *Events) List(ctx context.Context, club kernel.ClubID, user kernel.UserID, since time.Time) ([]domain.Overview, error) {
	member, err := s.clubs.Member(ctx, club, user)
	if err != nil {
		return nil, err
	}
	events, err := s.events.List(ctx, []kernel.ClubID{club}, since)
	if err != nil {
		return nil, err
	}
	return s.overviews(ctx, member, events)
}

func (s *Events) Get(ctx context.Context, club kernel.ClubID, user kernel.UserID, id kernel.EventID) (domain.Overview, error) {
	event, member, err := s.Visible(ctx, club, user, id)
	if err != nil {
		return domain.Overview{}, err
	}
	overviews, err := s.overviews(ctx, member, []domain.Event{event})
	if err != nil {
		return domain.Overview{}, err
	}
	return overviews[0], nil
}

// overviews leaves out what the member may not see. All events are of one club.
func (s *Events) overviews(ctx context.Context, member domain.Member, events []domain.Event) ([]domain.Overview, error) {
	events = slices.DeleteFunc(events, func(event domain.Event) bool { return !event.VisibleTo(member) })
	if len(events) == 0 {
		return []domain.Overview{}, nil
	}
	club, ids := events[0].Club, make([]kernel.EventID, len(events))
	for i, event := range events {
		ids[i] = event.ID
	}
	tallies, err := s.answers.Tallies(ctx, ids)
	if err != nil {
		return nil, err
	}
	mine, err := s.answers.By(ctx, member.User, ids)
	if err != nil {
		return nil, err
	}
	roster, err := s.clubs.Roster(ctx, club)
	if err != nil {
		return nil, err
	}
	sections, err := s.clubs.Sections(ctx, club)
	if err != nil {
		return nil, err
	}
	names := make(map[kernel.SectionID]string, len(sections))
	for _, section := range sections {
		names[section.ID] = section.Name
	}
	sizes, err := s.events.SeriesSizes(ctx, club)
	if err != nil {
		return nil, err
	}
	overviews := make([]domain.Overview, 0, len(events))
	for _, event := range events {
		overviews = append(overviews, domain.Overview{
			Event: event, SectionName: names[event.Section], SeriesSize: sizes[event.Series],
			Mine: mine[event.ID], Tally: tallies[event.ID], Audience: len(event.Audience(roster)),
		})
	}
	return overviews, nil
}

// ofUser returns the events of all clubs of a user by time.
func (s *Events) ofUser(ctx context.Context, user kernel.UserID, since time.Time) ([]domain.Event, map[kernel.ClubID]domain.Member, error) {
	memberships, err := s.clubs.Of(ctx, user)
	if err != nil || len(memberships) == 0 {
		return nil, memberships, err
	}
	clubs := make([]kernel.ClubID, 0, len(memberships))
	for club := range memberships {
		clubs = append(clubs, club)
	}
	events, err := s.events.List(ctx, clubs, since)
	return slices.DeleteFunc(events, func(event domain.Event) bool { return !event.VisibleTo(memberships[event.Club]) }), memberships, err
}

// Mine returns what takes place in any club of the user.
func (s *Events) Mine(ctx context.Context, user kernel.UserID, since time.Time) ([]domain.Overview, error) {
	events, memberships, err := s.ofUser(ctx, user, since)
	if err != nil {
		return nil, err
	}
	byClub := map[kernel.ClubID][]domain.Event{}
	for _, event := range events {
		if !event.Cancelled {
			byClub[event.Club] = append(byClub[event.Club], event)
		}
	}
	all := make([]domain.Overview, 0, len(events))
	for club, events := range byClub {
		known, err := s.clubs.Club(ctx, club)
		if err != nil {
			return nil, err
		}
		overviews, err := s.overviews(ctx, memberships[club], events)
		if err != nil {
			return nil, err
		}
		for _, overview := range overviews {
			overview.ClubName = known.Name
			all = append(all, overview)
		}
	}
	slices.SortStableFunc(all, func(a, b domain.Overview) int { return a.Start.Compare(b.Start) })
	return all, nil
}

const feedMonths = 3 // how far back the calendar goes

// Feed returns the events for the calendar of a user, also the cancelled ones, which the
// calendar would otherwise go on showing.
func (s *Events) Feed(ctx context.Context, user kernel.UserID) ([]domain.Overview, error) {
	events, _, err := s.ofUser(ctx, user, time.Now().AddDate(0, -feedMonths, 0))
	if err != nil {
		return nil, err
	}
	names := map[kernel.ClubID]string{}
	feed := make([]domain.Overview, 0, len(events))
	for _, event := range events {
		if _, known := names[event.Club]; !known {
			club, err := s.clubs.Club(ctx, event.Club)
			if err != nil {
				return nil, err
			}
			names[event.Club] = club.Name
		}
		feed = append(feed, domain.Overview{Event: event, ClubName: names[event.Club]})
	}
	return feed, nil
}

// Answer stores what a member says and lets the managers know.
func (s *Events) Answer(ctx context.Context, club kernel.ClubID, user kernel.UserID, id kernel.EventID, status, reason string) error {
	event, member, err := s.Any(ctx, club, user, id)
	if err != nil {
		return err
	}
	answer, err := event.Answer(member, status, reason)
	if err != nil {
		return err
	}
	if err := s.answers.Give(ctx, id, answer); err != nil {
		return err
	}
	if roster, err := s.clubs.Roster(ctx, club); err == nil {
		managers := slices.DeleteFunc(roster, func(m domain.Member) bool { return !m.Manages || m.User == user })
		s.announcer.Announce(ctx, usersOf(managers), domain.Answered, event, user)
	}
	return nil
}

func (s *Events) Attendance(ctx context.Context, club kernel.ClubID, user kernel.UserID, id kernel.EventID) (domain.Attendance, error) {
	event, member, err := s.Any(ctx, club, user, id)
	if err != nil {
		return domain.Attendance{}, err
	}
	known, err := s.clubs.Club(ctx, club)
	if err != nil {
		return domain.Attendance{}, err
	}
	roster, err := s.clubs.Roster(ctx, club)
	if err != nil {
		return domain.Attendance{}, err
	}
	answers, err := s.answers.Of(ctx, id)
	return event.Attendance(known, member, roster, answers), err
}
