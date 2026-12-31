package domain

import (
	"context"
	"strings"
	"time"

	"api_go/kernel"
	"api_go/platform/fault"
)

// Absence covers whole days, the first and the last included.
type Absence struct {
	ID        string
	Club      kernel.ClubID
	User      kernel.UserID
	From, To  time.Time
	Reason    string
	CreatedAt time.Time
}

const DayFormat = "2006-01-02"

var (
	ErrAbsenceNotFound = fault.New(fault.Invalid, "absence not found")
	ErrAbsenceFrom     = fault.New(fault.Invalid, "startDate must be YYYY-MM-DD")
	ErrAbsenceTo       = fault.New(fault.Invalid, "endDate must be YYYY-MM-DD")
	ErrAbsenceOrder    = fault.New(fault.Invalid, "endDate must not be before startDate")
)

// NewAbsence reads the days, which may also be given as a time.
func NewAbsence(absence Absence, from, to string) (Absence, error) {
	var ok bool
	if absence.From, ok = parseDay(from); !ok {
		return Absence{}, ErrAbsenceFrom
	}
	if absence.To, ok = parseDay(to); !ok {
		return Absence{}, ErrAbsenceTo
	}
	if absence.To.Before(absence.From) {
		return Absence{}, ErrAbsenceOrder
	}
	if strings.TrimSpace(absence.Reason) == "" {
		absence.Reason = ""
	}
	return absence, nil
}

func parseDay(text string) (time.Time, bool) {
	text = strings.TrimSpace(text)
	for _, format := range []string{DayFormat, time.RFC3339} {
		if t, err := time.Parse(format, text); err == nil {
			return Day(t), true
		}
	}
	return time.Time{}, false
}

// Day is the day of a time, comparable with the days of an absence.
func Day(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

func (a Absence) Covers(t time.Time) bool {
	day := Day(t)
	return !day.Before(Day(a.From)) && !day.After(Day(a.To))
}

// Absences of one or more members.
type AbsentMembers map[kernel.UserID][]Absence

func AbsencesByUser(absences []Absence) AbsentMembers {
	index := AbsentMembers{}
	for _, absence := range absences {
		index[absence.User] = append(index[absence.User], absence)
	}
	return index
}

func (a AbsentMembers) Away(user kernel.UserID, at time.Time) bool {
	for _, absence := range a[user] {
		if absence.Covers(at) {
			return true
		}
	}
	return false
}

// Availability guesses who comes: an answer counts most, then an absence, and who says
// nothing is expected.
type Availability struct {
	Member    Member
	Available bool
	Source    string // "rsvp", "absence" or "assumed"
	Status    Status // the answer, if there is one
}

func (e Event) Availability(roster []Member, answers []Answer, absences AbsentMembers) []Availability {
	given := byUser(answers)
	rows := make([]Availability, 0, len(roster))
	for _, member := range roster {
		row := Availability{Member: member, Available: true, Source: "assumed"}
		if answer, answered := given[member.User]; answered {
			row.Source, row.Status, row.Available = "rsvp", answer.Status, answer.Status != No
		} else if absences.Away(member.User, e.Start) {
			row.Source, row.Available = "absence", false
		}
		rows = append(rows, row)
	}
	return rows
}

type Absences interface {
	Create(ctx context.Context, absence Absence) error
	Get(ctx context.Context, club kernel.ClubID, id string) (Absence, error)
	// Delete only removes an absence of the user.
	Delete(ctx context.Context, club kernel.ClubID, user kernel.UserID, id string) error
	Of(ctx context.Context, club kernel.ClubID, user kernel.UserID) ([]Absence, error)
	// List returns the absences of all members that end on a day or later.
	List(ctx context.Context, club kernel.ClubID, since time.Time) ([]Absence, error)
}
