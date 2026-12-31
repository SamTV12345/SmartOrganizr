package wiring

import (
	"cmp"
	"context"
	"database/sql"
	"slices"
	"strings"

	archive "api_go/archive/services"
	clubs "api_go/clubs/domain"
	"api_go/controllers"
	users "api_go/identity/services"
	"api_go/kernel"
	library "api_go/library/services"
	news "api_go/messaging/domain"
	messaging "api_go/messaging/services"
	"api_go/platform/mail"
	"api_go/schedule/domain"
	"api_go/schedule/ical"
	schedulemail "api_go/schedule/mail"
	"api_go/schedule/persistence"
	"api_go/schedule/services"
)

// scheduleNeeds are the other contexts that events use.
type scheduleNeeds struct {
	users   *users.Users
	clubs   controllers.Clubs
	library *library.Library
	archive *archive.Scores
	news    *messaging.News
	sender  mail.Sender
	baseURL string
	log     services.Logger
}

// newSchedule builds the schedule context.
func newSchedule(db *sql.DB, needs scheduleNeeds) controllers.Schedule {
	members, scores, mailer := scheduleClubs{needs.clubs}, scheduleArchive{needs.archive}, schedulemail.New(needs.sender, needs.baseURL)
	events := services.NewEvents(persistence.NewEvents(db), persistence.NewAnswers(db), members, eventNews{needs.news})
	planning := services.NewPlanning(events, persistence.NewAbsences(db), persistence.NewStatistics(db))
	return controllers.Schedule{
		Events:       events,
		Planning:     planning,
		Programs:     services.NewPrograms(events, persistence.NewPrograms(db), persistence.NewHints(db), scheduleLibrary{needs.library}, scores),
		Reminders:    services.NewReminders(planning, persistence.NewReminders(db), mailer, needs.log),
		Substitutes:  services.NewSubstitutes(events, persistence.NewRequests(db), scores, mailer),
		Appointments: services.NewAppointments(persistence.NewAppointments(db), ical.NewClient(), needs.log),
		FeedOwner:    needs.users.ByFeedToken,
		BaseURL:      needs.baseURL,
	}
}

type scheduleClubs struct{ clubs controllers.Clubs }

func toMember(m clubs.Membership, person clubs.Person) domain.Member {
	name := person.Name
	if name == "" {
		name = string(m.User)
	}
	return domain.Member{
		User: m.User, Name: name, Email: person.Email, Section: m.Section, SectionName: m.SectionName,
		LeadsSection: m.LeadsSection, Authorized: m.Authorized, Manages: m.Role.Manages(),
	}
}

func (s scheduleClubs) Member(ctx context.Context, club kernel.ClubID, user kernel.UserID) (domain.Member, error) {
	membership, err := s.clubs.Members.Membership(ctx, club, user)
	if err != nil {
		return domain.Member{}, err
	}
	roster, err := s.Roster(ctx, club)
	if i := slices.IndexFunc(roster, func(m domain.Member) bool { return m.User == user }); i >= 0 {
		return roster[i], nil
	}
	return toMember(membership, clubs.Person{}), err
}

func (s scheduleClubs) Roster(ctx context.Context, club kernel.ClubID) ([]domain.Member, error) {
	roster, err := s.clubs.Members.Roster(ctx, club)
	if err != nil {
		return nil, err
	}
	// By last name, as people look for each other in long lists.
	key := func(m clubs.Member) string {
		return strings.ToLower(cmp.Or(m.Person.Lastname, m.Person.Name) + "\x00" + m.Person.Firstname + "\x00" + string(m.User))
	}
	slices.SortStableFunc(roster, func(a, b clubs.Member) int { return strings.Compare(key(a), key(b)) })
	members := make([]domain.Member, len(roster))
	for i, member := range roster {
		members[i] = toMember(member.Membership, member.Person)
	}
	return members, nil
}

func (s scheduleClubs) Club(ctx context.Context, club kernel.ClubID) (domain.Club, error) {
	known, err := s.clubs.Clubs.Get(ctx, club)
	return domain.Club{Name: known.Name, Feedback: domain.Visibility(known.FeedbackVisibility), Reason: domain.Visibility(known.ReasonVisibility)}, err
}

func (s scheduleClubs) Of(ctx context.Context, user kernel.UserID) (map[kernel.ClubID]domain.Member, error) {
	memberships, err := s.clubs.Members.Of(ctx, user)
	members := make(map[kernel.ClubID]domain.Member, len(memberships))
	for club, membership := range memberships {
		members[club] = toMember(membership, clubs.Person{})
	}
	return members, err
}

func (s scheduleClubs) Sections(ctx context.Context, club kernel.ClubID) ([]domain.Section, error) {
	known, err := s.clubs.Sections.All(ctx, club)
	sections := make([]domain.Section, len(known))
	for i, section := range known {
		sections[i] = domain.Section{ID: section.ID, Name: section.Name, MinLineup: section.MinLineup}
	}
	return sections, err
}

type scheduleLibrary struct{ library *library.Library }

func toPiece(view library.View) domain.Piece {
	piece := domain.Piece{ID: view.ID, Owner: view.Owner, Name: view.Name, Wikidata: view.Wikidata, HasPDF: view.HasPDF, Composer: view.ComposedBy.Name}
	if view.ArrangedBy != nil {
		piece.Arranger = view.ArrangedBy.Name
	}
	return piece
}

func (s scheduleLibrary) Of(ctx context.Context, user kernel.UserID) ([]domain.Piece, error) {
	views, _, err := s.library.Notes(ctx, user, "", nil)
	pieces := make([]domain.Piece, len(views))
	for i, view := range views {
		pieces[i] = toPiece(view)
	}
	return pieces, err
}

func (s scheduleLibrary) Find(ctx context.Context, notes []kernel.NoteID) (map[kernel.NoteID]domain.Piece, error) {
	views, err := s.library.Find(ctx, notes)
	pieces := make(map[kernel.NoteID]domain.Piece, len(views))
	for _, view := range views {
		pieces[view.ID] = toPiece(view)
	}
	return pieces, err
}

type scheduleArchive struct{ scores *archive.Scores }

func (s scheduleArchive) Scores(ctx context.Context, club kernel.ClubID) (map[kernel.ScoreID]services.Score, error) {
	all, err := s.scores.All(ctx, club)
	scores := make(map[kernel.ScoreID]services.Score, len(all))
	for _, score := range all {
		scores[score.ID] = services.Score{Title: score.Title, Credits: domain.Credits{Composer: score.Composer, Arranger: score.Arranger}}
	}
	return scores, err
}

func (s scheduleArchive) Selections(ctx context.Context, club kernel.ClubID, user kernel.UserID) (map[kernel.ScoreID]domain.Selection, error) {
	known, err := s.scores.Selections(ctx, club, user)
	selections := make(map[kernel.ScoreID]domain.Selection, len(known))
	for score, selection := range known {
		var converted domain.Selection
		for _, option := range selection.Options {
			part := domain.ScorePart{ID: option.ID, Name: option.Name, OwnSection: option.OwnSection}
			converted.Options = append(converted.Options, part)
			if selection.Part != nil && selection.Part.ID == option.ID {
				converted.Part = &part
			}
		}
		selections[score] = converted
	}
	return selections, err
}

func (s scheduleArchive) Parts(ctx context.Context, club kernel.ClubID) ([]domain.ArchivePart, error) {
	scores, err := s.scores.All(ctx, club)
	if err != nil {
		return nil, err
	}
	known, err := s.scores.AllParts(ctx, club)
	if err != nil {
		return nil, err
	}
	var parts []domain.ArchivePart
	for _, score := range scores { // which are sorted by title
		for _, part := range known {
			if part.Score == score.ID {
				parts = append(parts, domain.ArchivePart{ID: part.ID, Name: part.Name, ScoreTitle: score.Title})
			}
		}
	}
	return parts, nil
}

func (s scheduleArchive) Content(ctx context.Context, club kernel.ClubID, part kernel.PartID) ([]byte, error) {
	return s.scores.Content(ctx, club, part)
}

// eventNews tells about events.
type eventNews struct{ news *messaging.News }

// newsOf says how open pages and devices call what happened. A reinstated event is told
// like a new one, since for those who had crossed it out it is one.
var newsOf = map[domain.Happening]struct {
	kind   news.Type
	change news.Change
}{
	domain.Created:        {news.EventCreated, ""},
	domain.Moved:          {news.EventUpdated, news.Moved},
	domain.Relocated:      {news.EventUpdated, news.Relocated},
	domain.Cancelled:      {news.EventCancelled, ""},
	domain.Reinstated:     {news.EventCreated, news.Reinstated},
	domain.Answered:       {news.EventAnswered, ""},
	domain.ConductStarted: {news.EventConducted, ""},
	domain.ConductChanged: {news.EventConducted, ""},
	domain.Reminded:       {news.EventReminder, ""},
}

func (n eventNews) Announce(ctx context.Context, to []kernel.UserID, what domain.Happening, event domain.Event, by kernel.UserID) {
	known := newsOf[what]
	message := news.News{Type: known.kind, Change: known.change, Club: event.Club, Event: event.ID, Actor: by}
	switch what {
	case domain.Answered, domain.ConductChanged: // only make open pages load again
	case domain.ConductStarted:
		message.Preview = event.Title
	default:
		message.Preview, message.Start, message.Location = event.Title, event.Start, event.Location
	}
	n.news.Publish(ctx, to, message)
}
