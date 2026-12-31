// Package persistence keeps events and what belongs to them in MySQL.
package persistence

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"api_go/kernel"
	"api_go/platform/mysqltx"
	"api_go/platform/sqlnull"
	"api_go/schedule/domain"
	"api_go/schedule/persistence/sqlc"
)

// or replaces "no row" by what that means here.
func or(err, missing error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return missing
	}
	return err
}

// changed reports missing if a statement hit nothing.
func changed(rows int64, err, missing error) error {
	if err == nil && rows == 0 {
		return missing
	}
	return err
}

type Events struct{ db *sql.DB }

var _ domain.Events = Events{}

func NewEvents(db *sql.DB) Events { return Events{db} }

func toEvent(row sqlc.ClubEvent) domain.Event {
	return domain.Event{
		ID: kernel.EventID(row.ID), Club: kernel.ClubID(row.ClubID), Title: row.Summary, Description: row.Description.String,
		Location: row.Location.String, GeoX: sqlnull.FloatPtr(row.GeoDateX), GeoY: sqlnull.FloatPtr(row.GeoDateY), Type: row.EventType,
		Start: row.StartDate, End: sqlnull.TimePtr(row.EndDate), Cancelled: row.Cancelled, CreatedBy: kernel.UserID(row.CreatedByUserID),
		Section: kernel.SectionID(row.SectionFk.String), Series: row.SeriesID.String, UpdatedAt: row.UpdatedAt,
	}
}

func toEvents(rows []sqlc.ClubEvent) []domain.Event {
	events := make([]domain.Event, 0, len(rows))
	for _, row := range rows {
		events = append(events, toEvent(row))
	}
	return events
}

func (r Events) Get(ctx context.Context, club kernel.ClubID, id kernel.EventID) (domain.Event, error) {
	row, err := sqlc.New(r.db).GetEvent(ctx, sqlc.GetEventParams{ID: string(id), ClubID: string(club)})
	return toEvent(row), or(err, domain.ErrEventNotFound)
}

func (r Events) List(ctx context.Context, clubs []kernel.ClubID, since time.Time) ([]domain.Event, error) {
	rows, err := sqlc.New(r.db).ListEvents(ctx, sqlc.ListEventsParams{Clubs: sqlnull.Strings(clubs), Since: since})
	return toEvents(rows), err
}

func (r Events) SeriesSizes(ctx context.Context, club kernel.ClubID) (map[string]int, error) {
	rows, err := sqlc.New(r.db).CountSeries(ctx, string(club))
	sizes := make(map[string]int, len(rows))
	for _, row := range rows {
		sizes[row.SeriesID.String] = int(row.Size)
	}
	return sizes, err
}

func (r Events) Create(ctx context.Context, events []domain.Event) error {
	return mysqltx.Run(ctx, r.db, func(tx *sql.Tx) error {
		queries := sqlc.New(tx)
		for _, event := range events {
			if err := queries.CreateEvent(ctx, sqlc.CreateEventParams{
				ID: string(event.ID), ClubID: string(event.Club), Summary: event.Title, Description: sqlnull.Text(event.Description),
				Location: sqlnull.Text(event.Location), GeoDateX: sqlnull.Float(event.GeoX), GeoDateY: sqlnull.Float(event.GeoY),
				EventType: event.Type, StartDate: event.Start, EndDate: sqlnull.Time(event.End), CreatedByUserID: string(event.CreatedBy),
				SectionFk: sqlnull.Text(event.Section), SeriesID: sqlnull.Text(event.Series),
			}); err != nil {
				return err
			}
		}
		return nil
	})
}

func (r Events) Change(ctx context.Context, event domain.Event) error {
	return sqlc.New(r.db).UpdateEvent(ctx, sqlc.UpdateEventParams{
		ID: string(event.ID), ClubID: string(event.Club), Summary: event.Title, Description: sqlnull.Text(event.Description),
		Location: sqlnull.Text(event.Location), GeoDateX: sqlnull.Float(event.GeoX), GeoDateY: sqlnull.Float(event.GeoY),
		EventType: event.Type, StartDate: event.Start, EndDate: sqlnull.Time(event.End), SectionFk: sqlnull.Text(event.Section),
	})
}

func (r Events) SetCancelled(ctx context.Context, event domain.Event, cancelled bool) error {
	return sqlc.New(r.db).SetCancelled(ctx, sqlc.SetCancelledParams{ID: string(event.ID), ClubID: string(event.Club), Cancelled: cancelled})
}

func (r Events) Delete(ctx context.Context, event domain.Event) error {
	return sqlc.New(r.db).DeleteEvent(ctx, sqlc.DeleteEventParams{ID: string(event.ID), ClubID: string(event.Club)})
}

func (r Events) DeleteSeries(ctx context.Context, club kernel.ClubID, series string) error {
	return sqlc.New(r.db).DeleteSeries(ctx, sqlc.DeleteSeriesParams{SeriesID: sqlnull.Text(series), ClubID: string(club)})
}

type Answers struct{ queries *sqlc.Queries }

var _ domain.Answers = Answers{}

func NewAnswers(db *sql.DB) Answers { return Answers{sqlc.New(db)} }

func (r Answers) Give(ctx context.Context, event kernel.EventID, answer domain.Answer) error {
	return r.queries.GiveAnswer(ctx, sqlc.GiveAnswerParams{
		EventID: string(event), UserID: string(answer.User), Status: string(answer.Status), Reason: sqlnull.Text(answer.Reason),
	})
}

func (r Answers) Of(ctx context.Context, event kernel.EventID) ([]domain.Answer, error) {
	answers, err := r.OfAll(ctx, []kernel.EventID{event})
	return answers[event], err
}

func (r Answers) OfAll(ctx context.Context, events []kernel.EventID) (map[kernel.EventID][]domain.Answer, error) {
	rows, err := r.queries.ListAnswers(ctx, sqlnull.Strings(events))
	answers := make(map[kernel.EventID][]domain.Answer, len(events))
	for _, row := range rows {
		event := kernel.EventID(row.EventID)
		answers[event] = append(answers[event], domain.Answer{User: kernel.UserID(row.UserID), Status: domain.Status(row.Status), Reason: row.Reason.String})
	}
	return answers, err
}

func (r Answers) Tallies(ctx context.Context, events []kernel.EventID) (map[kernel.EventID]domain.Tally, error) {
	rows, err := r.queries.CountAnswers(ctx, sqlnull.Strings(events))
	tallies := make(map[kernel.EventID]domain.Tally, len(events))
	for _, row := range rows {
		tally := tallies[kernel.EventID(row.EventID)]
		tally.Add(domain.Status(row.Status), int(row.Answers))
		tallies[kernel.EventID(row.EventID)] = tally
	}
	return tallies, err
}

func (r Answers) By(ctx context.Context, user kernel.UserID, events []kernel.EventID) (map[kernel.EventID]domain.Answer, error) {
	rows, err := r.queries.ListAnswersBy(ctx, sqlc.ListAnswersByParams{UserID: string(user), Events: sqlnull.Strings(events)})
	answers := make(map[kernel.EventID]domain.Answer, len(rows))
	for _, row := range rows {
		answers[kernel.EventID(row.EventID)] = domain.Answer{User: user, Status: domain.Status(row.Status), Reason: row.Reason.String}
	}
	return answers, err
}

type Statistics struct{ queries *sqlc.Queries }

var _ domain.Statistics = Statistics{}

func NewStatistics(db *sql.DB) Statistics { return Statistics{sqlc.New(db)} }

func (r Statistics) Count(ctx context.Context, club kernel.ClubID, windowStart, now time.Time) (domain.EventCounts, error) {
	counts := domain.EventCounts{Held: map[kernel.SectionID]domain.Count{}, Attended: map[kernel.UserID]map[kernel.SectionID]domain.Count{}}
	held, err := r.queries.CountHeld(ctx, sqlc.CountHeldParams{ClubID: string(club), WindowStart: windowStart, Now: now})
	if err != nil {
		return counts, err
	}
	for _, row := range held {
		counts.Held[kernel.SectionID(row.SectionFk.String)] = domain.Count{Total: int(row.Total), Window: int(row.InWindow)}
	}
	attended, err := r.queries.CountAttended(ctx, sqlc.CountAttendedParams{ClubID: string(club), WindowStart: windowStart, Now: now})
	for _, row := range attended {
		user := kernel.UserID(row.UserID)
		if counts.Attended[user] == nil {
			counts.Attended[user] = map[kernel.SectionID]domain.Count{}
		}
		counts.Attended[user][kernel.SectionID(row.SectionFk.String)] = domain.Count{Total: int(row.Total), Window: int(row.InWindow)}
	}
	return counts, err
}

type Absences struct{ queries *sqlc.Queries }

var _ domain.Absences = Absences{}

func NewAbsences(db *sql.DB) Absences { return Absences{sqlc.New(db)} }

func toAbsence(row sqlc.ClubAbsence) domain.Absence {
	return domain.Absence{
		ID: row.ID, Club: kernel.ClubID(row.ClubID), User: kernel.UserID(row.UserID), From: row.StartDate, To: row.EndDate,
		Reason: row.Reason.String, CreatedAt: row.CreatedAt,
	}
}

func toAbsences(rows []sqlc.ClubAbsence) []domain.Absence {
	absences := make([]domain.Absence, 0, len(rows))
	for _, row := range rows {
		absences = append(absences, toAbsence(row))
	}
	return absences
}

func (r Absences) Create(ctx context.Context, absence domain.Absence) error {
	return r.queries.CreateAbsence(ctx, sqlc.CreateAbsenceParams{
		ID: absence.ID, ClubID: string(absence.Club), UserID: string(absence.User), StartDate: absence.From, EndDate: absence.To,
		Reason: sqlnull.Text(absence.Reason),
	})
}

func (r Absences) Get(ctx context.Context, club kernel.ClubID, id string) (domain.Absence, error) {
	row, err := r.queries.GetAbsence(ctx, sqlc.GetAbsenceParams{ID: id, ClubID: string(club)})
	return toAbsence(row), or(err, domain.ErrAbsenceNotFound)
}

func (r Absences) Delete(ctx context.Context, club kernel.ClubID, user kernel.UserID, id string) error {
	rows, err := r.queries.DeleteAbsence(ctx, sqlc.DeleteAbsenceParams{ID: id, ClubID: string(club), UserID: string(user)})
	return changed(rows, err, domain.ErrAbsenceNotFound)
}

func (r Absences) Of(ctx context.Context, club kernel.ClubID, user kernel.UserID) ([]domain.Absence, error) {
	rows, err := r.queries.ListAbsencesOf(ctx, sqlc.ListAbsencesOfParams{ClubID: string(club), UserID: string(user)})
	return toAbsences(rows), err
}

var firstDay = time.Date(1000, 1, 1, 0, 0, 0, 0, time.UTC) // MySQL knows none before

func (r Absences) List(ctx context.Context, club kernel.ClubID, since time.Time) ([]domain.Absence, error) {
	if since.Before(firstDay) {
		since = firstDay
	}
	rows, err := r.queries.ListAbsences(ctx, sqlc.ListAbsencesParams{ClubID: string(club), Since: since})
	return toAbsences(rows), err
}
