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

type Reminders struct{ queries *sqlc.Queries }

var _ domain.Reminders = Reminders{}

func NewReminders(db *sql.DB) Reminders { return Reminders{sqlc.New(db)} }

func (r Reminders) Hours(ctx context.Context, club kernel.ClubID) (*int, error) {
	stored, err := r.queries.GetReminderHours(ctx, string(club))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	hours := int(stored)
	return &hours, err
}

func (r Reminders) SetHours(ctx context.Context, club kernel.ClubID, hours *int) error {
	if hours == nil {
		return r.queries.DeleteReminderHours(ctx, string(club))
	}
	return r.queries.SetReminderHours(ctx, sqlc.SetReminderHoursParams{ClubID: string(club), HoursBefore: int32(*hours)})
}

func (r Reminders) Due(ctx context.Context, now time.Time) ([]domain.Event, error) {
	rows, err := r.queries.ListDueEvents(ctx, sqlc.ListDueEventsParams{Now: now})
	return toEvents(rows), err
}

func (r Reminders) Sent(ctx context.Context, event kernel.EventID) (map[kernel.UserID]time.Time, error) {
	rows, err := r.queries.ListReminded(ctx, string(event))
	sent := make(map[kernel.UserID]time.Time, len(rows))
	for _, row := range rows {
		sent[kernel.UserID(row.UserID)] = row.SentAt
	}
	return sent, err
}

func (r Reminders) MarkSent(ctx context.Context, event kernel.EventID, user kernel.UserID, at time.Time) error {
	return r.queries.MarkReminded(ctx, sqlc.MarkRemindedParams{EventID: string(event), UserID: string(user), SentAt: at})
}

type Requests struct{ db *sql.DB }

var _ domain.Requests = Requests{}

func NewRequests(db *sql.DB) Requests { return Requests{db} }

func toRequest(row sqlc.ClubSubstituteRequest) domain.Request {
	return domain.Request{
		ID: row.ID, Event: kernel.EventID(row.EventID), Name: row.Name, Instrument: row.Instrument, Email: row.Email.String,
		Message: row.Message.String, Status: domain.RequestStatus(row.Status), Comment: row.Comment.String,
		RespondedAt: sqlnull.TimePtr(row.RespondedAt), CreatedAt: row.CreatedAt, TokenHash: row.TokenHash,
	}
}

// withParts adds the parts to some requests.
func (r Requests) withParts(ctx context.Context, rows ...sqlc.ClubSubstituteRequest) ([]domain.Request, error) {
	requests, ids, index := make([]domain.Request, len(rows)), make([]string, len(rows)), map[string]int{}
	for i, row := range rows {
		requests[i], ids[i], index[row.ID] = toRequest(row), row.ID, i
	}
	if len(rows) == 0 {
		return requests, nil
	}
	parts, err := sqlc.New(r.db).ListRequestParts(ctx, ids)
	for _, part := range parts {
		request := &requests[index[part.RequestID]]
		request.Parts = append(request.Parts, kernel.PartID(part.PartID))
	}
	return requests, err
}

func (r Requests) Get(ctx context.Context, event kernel.EventID, id string) (domain.Request, error) {
	row, err := sqlc.New(r.db).GetRequest(ctx, sqlc.GetRequestParams{ID: id, EventID: string(event)})
	if err != nil {
		return domain.Request{}, or(err, domain.ErrRequestNotFound)
	}
	requests, err := r.withParts(ctx, row)
	return requests[0], err
}

func (r Requests) ByToken(ctx context.Context, hash string) (domain.Request, domain.Event, error) {
	row, err := sqlc.New(r.db).GetRequestByToken(ctx, hash)
	if err != nil {
		return domain.Request{}, domain.Event{}, or(err, domain.ErrRequestNotFound)
	}
	requests, err := r.withParts(ctx, row.ClubSubstituteRequest)
	return requests[0], toEvent(row.ClubEvent), err
}

func (r Requests) List(ctx context.Context, event kernel.EventID) ([]domain.Request, error) {
	rows, err := sqlc.New(r.db).ListRequests(ctx, string(event))
	if err != nil {
		return nil, err
	}
	return r.withParts(ctx, rows...)
}

func (r Requests) Create(ctx context.Context, request domain.Request) error {
	return mysqltx.Run(ctx, r.db, func(tx *sql.Tx) error {
		queries := sqlc.New(tx)
		if err := queries.CreateRequest(ctx, sqlc.CreateRequestParams{
			ID: request.ID, EventID: string(request.Event), Name: request.Name, Instrument: request.Instrument,
			Email: sqlnull.Text(request.Email), Message: sqlnull.Text(request.Message), TokenHash: request.TokenHash,
		}); err != nil {
			return err
		}
		for _, part := range request.Parts {
			if err := queries.AddRequestPart(ctx, sqlc.AddRequestPartParams{RequestID: request.ID, PartID: string(part)}); err != nil {
				return err
			}
		}
		return nil
	})
}

func (r Requests) ReplaceToken(ctx context.Context, event kernel.EventID, id, hash string) error {
	rows, err := sqlc.New(r.db).ReplaceRequestToken(ctx, sqlc.ReplaceRequestTokenParams{TokenHash: hash, ID: id, EventID: string(event)})
	return changed(rows, err, domain.ErrRequestRevoked)
}

func (r Requests) Revoke(ctx context.Context, event kernel.EventID, id string) error {
	return sqlc.New(r.db).RevokeRequest(ctx, sqlc.RevokeRequestParams{ID: id, EventID: string(event)})
}

func (r Requests) Answer(ctx context.Context, request domain.Request) error {
	return sqlc.New(r.db).AnswerRequest(ctx, sqlc.AnswerRequestParams{
		Status: string(request.Status), Comment: sqlnull.Text(request.Comment), RespondedAt: sqlnull.Time(request.RespondedAt), TokenHash: request.TokenHash,
	})
}

func (r Requests) Delete(ctx context.Context, event kernel.EventID, id string) error {
	rows, err := sqlc.New(r.db).DeleteRequest(ctx, sqlc.DeleteRequestParams{ID: id, EventID: string(event)})
	return changed(rows, err, domain.ErrRequestNotFound)
}

type Appointments struct{ db *sql.DB }

var _ domain.Appointments = Appointments{}

func NewAppointments(db *sql.DB) Appointments { return Appointments{db} }

func toSubscription(row sqlc.IcalSync) domain.Subscription {
	return domain.Subscription{ID: row.ID, User: kernel.UserID(row.UserIDFk), Type: row.Type, URL: row.IcalUrl}
}

func (r Appointments) Subscription(ctx context.Context, user kernel.UserID, kind string) (domain.Subscription, error) {
	row, err := sqlc.New(r.db).GetSubscription(ctx, sqlc.GetSubscriptionParams{UserIDFk: string(user), Type: kind})
	return toSubscription(row), or(err, domain.ErrNoSubscription)
}

func (r Appointments) Subscribe(ctx context.Context, subscription domain.Subscription) (domain.Subscription, error) {
	queries := sqlc.New(r.db)
	known, err := r.Subscription(ctx, subscription.User, subscription.Type)
	if errors.Is(err, domain.ErrNoSubscription) {
		return subscription, queries.CreateSubscription(ctx, sqlc.CreateSubscriptionParams{
			ID: subscription.ID, UserIDFk: string(subscription.User), IcalUrl: subscription.URL, Type: subscription.Type,
		})
	}
	if err != nil {
		return subscription, err
	}
	known.URL = subscription.URL
	return known, queries.UpdateSubscription(ctx, sqlc.UpdateSubscriptionParams{ID: known.ID, IcalUrl: known.URL})
}

func (r Appointments) Due(ctx context.Context, since time.Time) ([]domain.Subscription, error) {
	rows, err := sqlc.New(r.db).ListDueSubscriptions(ctx, sqlnull.Time(&since))
	subscriptions := make([]domain.Subscription, 0, len(rows))
	for _, row := range rows {
		subscriptions = append(subscriptions, toSubscription(row))
	}
	return subscriptions, err
}

func (r Appointments) Store(ctx context.Context, subscription domain.Subscription, appointments []domain.Appointment, at time.Time) error {
	return mysqltx.Run(ctx, r.db, func(tx *sql.Tx) error {
		queries := sqlc.New(tx)
		for _, a := range appointments {
			if err := queries.StoreAppointment(ctx, sqlc.StoreAppointmentParams{
				Uid: a.UID, UserIDFk: string(subscription.User), Summary: sqlnull.TextOf(&a.Title), Url: sqlnull.TextOf(&a.URL),
				GeoDateX: sqlnull.Float(a.GeoX), GeoDateY: sqlnull.Float(a.GeoY), Location: sqlnull.TextOf(a.Location), TzID: sqlnull.TextOf(a.Zone),
				Description: sqlnull.TextOf(a.Description), StartDate: sqlnull.Time(a.Start), EndDate: sqlnull.Time(a.End),
			}); err != nil {
				return err
			}
		}
		return queries.MarkSynced(ctx, sqlc.MarkSyncedParams{ID: subscription.ID, LastSynced: sqlnull.Time(&at)})
	})
}

func (r Appointments) Of(ctx context.Context, user kernel.UserID, since time.Time) ([]domain.Appointment, error) {
	rows, err := sqlc.New(r.db).ListAppointments(ctx, sqlc.ListAppointmentsParams{UserIDFk: string(user), Since: sqlnull.Time(&since)})
	appointments := make([]domain.Appointment, 0, len(rows))
	for _, row := range rows {
		appointments = append(appointments, domain.Appointment{
			UID: row.Uid, Title: row.Summary.String, URL: row.Url.String, GeoX: sqlnull.FloatPtr(row.GeoDateX), GeoY: sqlnull.FloatPtr(row.GeoDateY),
			Location: sqlnull.TextPtr(row.Location), Zone: sqlnull.TextPtr(row.TzID), Description: sqlnull.TextPtr(row.Description),
			Start: sqlnull.TimePtr(row.StartDate), End: sqlnull.TimePtr(row.EndDate),
		})
	}
	return appointments, err
}
