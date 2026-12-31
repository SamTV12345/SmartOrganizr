package domain

import (
	"context"
	"strings"

	"api_go/kernel"
	"api_go/platform/fault"
)

type Status string

const (
	Yes       Status = "YES"
	No        Status = "NO"
	Maybe     Status = "MAYBE"
	Undecided Status = "UNDECIDED"
)

type Answer struct {
	User   kernel.UserID
	Status Status // "" if there is none
	Reason string
}

var (
	ErrStatus          = fault.New(fault.Invalid, "status must be YES, NO or MAYBE")
	ErrAnswerCancelled = fault.New(fault.Invalid, "cannot respond to a cancelled event")
	ErrOtherSection    = fault.New(fault.Invalid, "this event is limited to a section you are not part of")
)

// Answer checks what a member says to an event. Even managers only answer what concerns them.
func (e Event) Answer(member Member, status, reason string) (Answer, error) {
	if e.Cancelled {
		return Answer{}, ErrAnswerCancelled
	}
	if !e.Concerns(member) {
		return Answer{}, ErrOtherSection
	}
	answer := Answer{User: member.User, Status: Status(strings.ToUpper(strings.TrimSpace(status)))}
	if strings.TrimSpace(reason) != "" {
		answer.Reason = reason
	}
	switch answer.Status {
	case Yes, No, Maybe:
		return answer, nil
	}
	return Answer{}, ErrStatus
}

type Tally struct{ Yes, No, Maybe int }

func (t *Tally) Add(status Status, count int) {
	switch status {
	case Yes:
		t.Yes += count
	case No:
		t.No += count
	case Maybe:
		t.Maybe += count
	}
}

func byUser(answers []Answer) map[kernel.UserID]Answer {
	index := make(map[kernel.UserID]Answer, len(answers))
	for _, answer := range answers {
		index[answer.User] = answer
	}
	return index
}

// Attendance says who of the audience comes, as far as the viewer may know.
type Attendance struct {
	Tally     Tally
	Undecided int
	Rows      []AttendanceRow
}

type AttendanceRow struct {
	Member Member
	Status Status
	Reason string
}

func (e Event) Attendance(club Club, viewer Member, roster []Member, answers []Answer) Attendance {
	given, result := byUser(answers), Attendance{Rows: []AttendanceRow{}}
	for _, member := range e.Audience(roster) {
		answer, answered := given[member.User]
		if answered {
			result.Tally.Add(answer.Status, 1)
		} else {
			answer.Status = Undecided
			result.Undecided++
		}
		if !club.Feedback.Shows(viewer, member) {
			continue
		}
		if !club.Reason.Shows(viewer, member) {
			answer.Reason = ""
		}
		result.Rows = append(result.Rows, AttendanceRow{member, answer.Status, answer.Reason})
	}
	return result
}

type Answers interface {
	Give(ctx context.Context, event kernel.EventID, answer Answer) error
	Of(ctx context.Context, event kernel.EventID) ([]Answer, error)
	OfAll(ctx context.Context, events []kernel.EventID) (map[kernel.EventID][]Answer, error)
	Tallies(ctx context.Context, events []kernel.EventID) (map[kernel.EventID]Tally, error)
	By(ctx context.Context, user kernel.UserID, events []kernel.EventID) (map[kernel.EventID]Answer, error)
}
