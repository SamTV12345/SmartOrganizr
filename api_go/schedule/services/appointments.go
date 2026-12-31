package services

import (
	"context"
	"errors"
	"time"

	"api_go/kernel"
	"api_go/schedule/domain"

	"github.com/google/uuid"
)

// Appointments brings dates from other calendars here.
type Appointments struct {
	appointments domain.Appointments
	calendars    Calendars
	log          Logger
}

func NewAppointments(appointments domain.Appointments, calendars Calendars, log Logger) *Appointments {
	return &Appointments{appointments, calendars, log}
}

func (s *Appointments) Of(ctx context.Context, user kernel.UserID, since time.Time) ([]domain.Appointment, error) {
	return s.appointments.Of(ctx, user, since)
}

func (s *Appointments) Subscription(ctx context.Context, user kernel.UserID) (domain.Subscription, error) {
	return s.appointments.Subscription(ctx, user, domain.Konzertmeister)
}

func (s *Appointments) Subscribe(ctx context.Context, user kernel.UserID, url string) (domain.Subscription, error) {
	if err := s.calendars.Check(ctx, url); err != nil {
		s.log.Warnf("calendar of %s: %v", user, err)
		return domain.Subscription{}, domain.ErrNoCalendar
	}
	return s.appointments.Subscribe(ctx, domain.Subscription{ID: uuid.NewString(), User: user, Type: domain.Konzertmeister, URL: url})
}

// Sync loads the calendar now and returns how many dates it has.
func (s *Appointments) Sync(ctx context.Context, user kernel.UserID) (int, error) {
	subscription, err := s.Subscription(ctx, user)
	if err != nil {
		return 0, err
	}
	return s.load(ctx, subscription)
}

func (s *Appointments) load(ctx context.Context, subscription domain.Subscription) (int, error) {
	appointments, err := s.calendars.Load(ctx, subscription.URL)
	if err != nil {
		s.log.Warnf("calendar of %s: %v", subscription.User, err)
		return 0, domain.ErrCalendarLoad
	}
	return len(appointments), s.appointments.Store(ctx, subscription, appointments, time.Now())
}

// SyncDue loads every calendar that has not been loaded for a while. One that fails does
// not keep the others from being loaded.
func (s *Appointments) SyncDue(ctx context.Context, age time.Duration) error {
	due, err := s.appointments.Due(ctx, time.Now().Add(-age))
	if err != nil {
		return err
	}
	var problems []error
	for _, subscription := range due {
		if _, err := s.load(ctx, subscription); err != nil {
			problems = append(problems, err)
		}
	}
	return errors.Join(problems...)
}

// Every keeps the calendars up to date until the server stops.
func (s *Appointments) Every(interval time.Duration) {
	go func() {
		for range time.Tick(interval) {
			if err := s.SyncDue(context.Background(), interval/2); err != nil {
				s.log.Warnf("calendars: %v", err)
			}
		}
	}()
}
