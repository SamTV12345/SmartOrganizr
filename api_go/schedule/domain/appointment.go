package domain

import (
	"context"
	"strings"
	"time"

	"api_go/kernel"
	"api_go/platform/fault"
)

// Appointment is a date from another calendar, such as Konzertmeister.
type Appointment struct {
	UID         string
	Title       string // with the answer in front, see Status
	URL         string
	GeoX, GeoY  *float64
	Location    *string
	Zone        *string
	Description *string
	Start, End  *time.Time
}

// AppointmentStatus is what Konzertmeister writes in front of the title.
type AppointmentStatus int

const (
	Accepted AppointmentStatus = iota
	Declined
	Unsure
	Unanswered
)

func (a Appointment) Status() (title string, status AppointmentStatus) {
	title = strings.TrimSpace(a.Title)
	for prefix, status := range map[string]AppointmentStatus{"(+)": Accepted, "(-)": Declined, "(?)": Unsure} {
		if rest, found := strings.CutPrefix(title, prefix); found {
			return strings.TrimSpace(rest), status
		}
	}
	return title, Unanswered
}

// Subscription is a calendar elsewhere that a user wants to see here.
type Subscription struct {
	ID   string
	User kernel.UserID
	Type string
	URL  string
}

const Konzertmeister = "konzertmeister"

var (
	ErrNoSubscription = fault.New(fault.NotFound, "Konzertmeister URL not found")
	ErrNoCalendar     = fault.New(fault.Invalid, "Failed to validate Konzertmeister URL")
	ErrCalendarLoad   = fault.New(fault.Outside, "Failed to sync Konzertmeister URL")
)

type Appointments interface {
	Subscription(ctx context.Context, user kernel.UserID, kind string) (Subscription, error)
	// Subscribe replaces the address the user had before.
	Subscribe(ctx context.Context, subscription Subscription) (Subscription, error)
	// Due returns the subscriptions that were not loaded since.
	Due(ctx context.Context, since time.Time) ([]Subscription, error)
	// Store keeps what was loaded, in place of older versions of the same appointments.
	Store(ctx context.Context, subscription Subscription, appointments []Appointment, at time.Time) error
	Of(ctx context.Context, user kernel.UserID, since time.Time) ([]Appointment, error)
}
