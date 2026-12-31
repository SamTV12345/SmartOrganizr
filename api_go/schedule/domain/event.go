// Package domain holds the rules of a club's events: who is asked, who comes and what is played.
package domain

import (
	"context"
	"strings"
	"time"

	"api_go/kernel"
	"api_go/platform/fault"
)

type Event struct {
	ID          kernel.EventID
	Club        kernel.ClubID
	Title       string
	Description string
	Location    string
	GeoX, GeoY  *float64
	Type        string
	Start       time.Time
	End         *time.Time
	Cancelled   bool
	CreatedBy   kernel.UserID
	// Section is "" for events of the whole club.
	Section kernel.SectionID
	// Series is what repeated events have in common, "" for single ones.
	Series    string
	UpdatedAt time.Time
}

const (
	Rehearsal  = "REHEARSAL"
	Concert    = "CONCERT"
	OtherEvent = "OTHER"
)

var (
	ErrEventNotFound  = fault.New(fault.NotFound, "event not found")
	ErrMayNotManage   = fault.New(fault.Forbidden, "insufficient role permissions")
	ErrEventTitle     = fault.New(fault.Invalid, "summary is required")
	ErrEventStart     = fault.New(fault.Invalid, "startDate must be a valid RFC3339 timestamp")
	ErrEventEnd       = fault.New(fault.Invalid, "endDate must be a valid RFC3339 timestamp")
	ErrEventSection   = fault.New(fault.Invalid, "section not found in this club")
	ErrNoSeries       = fault.New(fault.Invalid, "event is not part of a series")
	ErrRepeat         = fault.New(fault.Invalid, "repeat.frequency must be WEEKLY, BIWEEKLY or MONTHLY")
	ErrRepeatUntil    = fault.New(fault.Invalid, "repeat.until must be a valid RFC3339 timestamp")
	ErrRepeatTooEarly = fault.New(fault.Invalid, "repeat.until must be after startDate")
	ErrRepeatTooOften = fault.New(fault.Invalid, "a series may contain at most 52 occurrences")
)

// NewEvent checks and tidies up what somebody typed.
func NewEvent(event Event) (Event, error) {
	if strings.TrimSpace(event.Title) == "" {
		return Event{}, ErrEventTitle
	}
	switch event.Type = strings.ToUpper(strings.TrimSpace(event.Type)); event.Type {
	case Concert, OtherEvent:
	default:
		event.Type = Rehearsal
	}
	if strings.TrimSpace(event.Description) == "" {
		event.Description = ""
	}
	if strings.TrimSpace(event.Location) == "" {
		event.Location = ""
	}
	return event, nil
}

// Repeat says how often an event takes place.
type Repeat struct {
	Frequency string
	Until     time.Time // the last one may be on this day
}

const maxOccurrences = 52

// Occurrences returns the event and its repetitions, which last as long as the first one.
func (r Repeat) Occurrences(event Event) ([]Event, error) {
	var months, days int
	switch strings.ToUpper(strings.TrimSpace(r.Frequency)) {
	case "WEEKLY":
		days = 7
	case "BIWEEKLY":
		days = 14
	case "MONTHLY":
		months = 1
	default:
		return nil, ErrRepeat
	}
	if !r.Until.After(event.Start) {
		return nil, ErrRepeatTooEarly
	}
	var events []Event
	for start := event.Start; !start.After(r.Until); start = start.AddDate(0, months, days) {
		if len(events) == maxOccurrences {
			return nil, ErrRepeatTooOften
		}
		next := event
		next.Start = start
		if event.End != nil {
			end := start.Add(event.End.Sub(event.Start))
			next.End = &end
		}
		events = append(events, next)
	}
	return events, nil
}

// Happening is something about an event that others get to know.
type Happening int

const (
	Nothing Happening = iota
	Created
	Moved     // another time
	Relocated // another place
	Cancelled
	Reinstated // takes place after all
	Answered
	ConductStarted
	ConductChanged
	Reminded
)

// Since tells what changed that people have to know. The database has no fractions of a second.
func (e Event) Since(before Event) Happening {
	same := func(a, b time.Time) bool { return a.Truncate(time.Second).Equal(b.Truncate(time.Second)) }
	switch {
	case !same(before.Start, e.Start), (before.End == nil) != (e.End == nil), e.End != nil && !same(*before.End, *e.End):
		return Moved
	case strings.TrimSpace(before.Location) != strings.TrimSpace(e.Location):
		return Relocated
	}
	return Nothing
}

// Overview is an event as a list shows it to one member.
type Overview struct {
	Event
	ClubName    string
	SectionName string
	SeriesSize  int
	Mine        Answer
	Tally       Tally
	Audience    int
}

func (o Overview) Undecided() int { return max(0, o.Audience-o.Tally.Yes-o.Tally.No-o.Tally.Maybe) }

type Events interface {
	Get(ctx context.Context, club kernel.ClubID, id kernel.EventID) (Event, error)
	// List returns the events of some clubs that start later, also the cancelled ones, by time.
	List(ctx context.Context, clubs []kernel.ClubID, since time.Time) ([]Event, error)
	SeriesSizes(ctx context.Context, club kernel.ClubID) (map[string]int, error)
	Create(ctx context.Context, events []Event) error
	Change(ctx context.Context, event Event) error
	SetCancelled(ctx context.Context, event Event, cancelled bool) error
	Delete(ctx context.Context, event Event) error
	DeleteSeries(ctx context.Context, club kernel.ClubID, series string) error
}
