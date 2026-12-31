package domain

import (
	"context"
	"time"

	"api_go/kernel"
	"api_go/platform/fault"
)

var (
	ErrReminderHours  = fault.New(fault.Invalid, "hoursBefore must be between 1 and 336")
	ErrEventCancelled = fault.New(fault.Invalid, "event is cancelled")
)

const maxReminderHours = 14 * 24

func CheckReminderHours(hours *int) error {
	if hours != nil && (*hours < 1 || *hours > maxReminderHours) {
		return ErrReminderHours
	}
	return nil
}

// ReminderCooldown keeps managers from pestering the same member.
const ReminderCooldown = 12 * time.Hour

// ToRemind returns those who still have to answer. By itself the server reminds everybody
// once; a manager may do so again after a while.
func (e Event) ToRemind(roster []Member, answers []Answer, absences AbsentMembers, reminded map[kernel.UserID]time.Time, byHand bool, now time.Time) []Member {
	var open []Member
	given := byUser(answers)
	for _, member := range e.Audience(roster) {
		if _, answered := given[member.User]; answered || absences.Away(member.User, e.Start) {
			continue
		}
		last, before := reminded[member.User]
		if !before || byHand && now.Sub(last) >= ReminderCooldown {
			open = append(open, member)
		}
	}
	return open
}

type Reminders interface {
	// Hours returns nil if the club does not remind by itself.
	Hours(ctx context.Context, club kernel.ClubID) (*int, error)
	SetHours(ctx context.Context, club kernel.ClubID, hours *int) error
	// Due returns the events whose club wants to remind by now.
	Due(ctx context.Context, now time.Time) ([]Event, error)
	Sent(ctx context.Context, event kernel.EventID) (map[kernel.UserID]time.Time, error)
	MarkSent(ctx context.Context, event kernel.EventID, user kernel.UserID, at time.Time) error
}
