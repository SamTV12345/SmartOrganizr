package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"api_go/kernel"
	"api_go/schedule/domain"
)

type quiet struct{}

func (quiet) Infof(string, ...any) {}
func (quiet) Warnf(string, ...any) {}

type fakeAppointments struct {
	domain.Appointments
	due    []domain.Subscription
	stored map[string]int
}

func (f *fakeAppointments) Due(context.Context, time.Time) ([]domain.Subscription, error) {
	return f.due, nil
}
func (f *fakeAppointments) Store(_ context.Context, s domain.Subscription, appointments []domain.Appointment, _ time.Time) error {
	f.stored[s.ID] = len(appointments)
	return nil
}

type fakeCalendars map[string][]domain.Appointment

func (f fakeCalendars) Check(context.Context, string) error { return nil }
func (f fakeCalendars) Load(_ context.Context, url string) ([]domain.Appointment, error) {
	if dates, ok := f[url]; ok {
		return dates, nil
	}
	return nil, errors.New("no such host")
}

// One calendar that could not be reached used to end the server.
func TestCalendarThatFailsDoesNotStopTheOthers(t *testing.T) {
	appointments := &fakeAppointments{stored: map[string]int{}, due: []domain.Subscription{{ID: "gone", URL: "gone"}, {ID: "b", URL: "b"}}}
	service := NewAppointments(appointments, fakeCalendars{"b": {{}, {}}}, quiet{})
	if err := service.SyncDue(t.Context(), time.Hour); !errors.Is(err, domain.ErrCalendarLoad) {
		t.Errorf("%v", err)
	}
	if len(appointments.stored) != 1 || appointments.stored["b"] != 2 {
		t.Errorf("%v", appointments.stored)
	}
}

type club struct {
	Clubs
	domain.Reminders
	event     domain.Event
	roster    []domain.Member
	announced []kernel.UserID
	sent      map[kernel.UserID]time.Time
}

func (c *club) Roster(context.Context, kernel.ClubID) ([]domain.Member, error) { return c.roster, nil }
func (c *club) Club(context.Context, kernel.ClubID) (domain.Club, error)       { return domain.Club{}, nil }
func (c *club) Due(context.Context, time.Time) ([]domain.Event, error) {
	return []domain.Event{c.event}, nil
}
func (c *club) Sent(context.Context, kernel.EventID) (map[kernel.UserID]time.Time, error) {
	return c.sent, nil
}
func (c *club) MarkSent(_ context.Context, _ kernel.EventID, user kernel.UserID, at time.Time) error {
	c.sent[user] = at
	return nil
}
func (c *club) Announce(_ context.Context, to []kernel.UserID, _ domain.Happening, _ domain.Event, _ kernel.UserID) {
	c.announced = append(c.announced, to...)
}

type answers struct{ domain.Answers }

func (answers) Of(context.Context, kernel.EventID) ([]domain.Answer, error) { return nil, nil }

type absences struct{ domain.Absences }

func (absences) List(context.Context, kernel.ClubID, time.Time) ([]domain.Absence, error) {
	return nil, nil
}

type mailer struct {
	Mailer
	broken bool
}

func (m *mailer) SendReminder(context.Context, domain.Member, string, domain.Event) error {
	if m.broken {
		return errors.New("mail server is gone")
	}
	return nil
}

func TestReminderIsTriedAgainIfMailFails(t *testing.T) {
	now := time.Now()
	c := &club{
		event:  domain.Event{ID: "e", Start: now.Add(time.Hour)},
		roster: []domain.Member{{User: "mail", Email: "a@x.de"}, {User: "no mail"}},
		sent:   map[kernel.UserID]time.Time{},
	}
	mails := &mailer{broken: true}
	service := NewReminders(NewPlanning(NewEvents(nil, answers{}, c, c), absences{}, nil), c, mails, quiet{})

	run := func(want int) {
		t.Helper()
		if sent, err := service.RunDue(t.Context(), now); err != nil || sent != want {
			t.Errorf("sent %d, %v, want %d", sent, err, want)
		}
	}
	run(1) // only who has no address and is told by push
	mails.broken = false
	run(1)
	run(0)
	if len(c.announced) != 2 {
		t.Errorf("%v", c.announced)
	}
}
