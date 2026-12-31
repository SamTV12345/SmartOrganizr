package services

import (
	"context"
	"strings"
	"time"

	"api_go/kernel"
	"api_go/schedule/domain"
)

// Reminders asks members for the answers they still owe: by itself in clubs that want
// this, or when a manager says so.
type Reminders struct {
	planning  *Planning
	reminders domain.Reminders
	mailer    Mailer
	log       Logger
}

func NewReminders(planning *Planning, reminders domain.Reminders, mailer Mailer, log Logger) *Reminders {
	return &Reminders{planning, reminders, mailer, log}
}

// Hours returns how long before an event the club reminds, nil if it does not.
func (s *Reminders) Hours(ctx context.Context, club kernel.ClubID, user kernel.UserID) (*int, error) {
	if _, err := s.planning.events.clubs.Member(ctx, club, user); err != nil {
		return nil, err
	}
	return s.reminders.Hours(ctx, club)
}

func (s *Reminders) SetHours(ctx context.Context, club kernel.ClubID, user kernel.UserID, hours *int) error {
	if _, err := manager(ctx, s.planning.events.clubs, club, user); err != nil {
		return err
	}
	if err := domain.CheckReminderHours(hours); err != nil {
		return err
	}
	return s.reminders.SetHours(ctx, club, hours)
}

// Remind is what a manager does by hand. It returns how many were reminded.
func (s *Reminders) Remind(ctx context.Context, club kernel.ClubID, user kernel.UserID, id kernel.EventID) (int, error) {
	event, _, err := s.planning.events.Managed(ctx, club, user, id)
	if err != nil {
		return 0, err
	}
	if event.Cancelled {
		return 0, domain.ErrEventCancelled
	}
	return s.remind(ctx, event, true, time.Now().UTC())
}

// RunDue reminds of all events whose time has come.
func (s *Reminders) RunDue(ctx context.Context, now time.Time) (total int, err error) {
	events, err := s.reminders.Due(ctx, now)
	if err != nil {
		return 0, err
	}
	for _, event := range events {
		sent, err := s.remind(ctx, event, false, now)
		if err != nil {
			s.log.Warnf("remind of event %s: %v", event.ID, err)
		}
		total += sent
	}
	return total, nil
}

func (s *Reminders) remind(ctx context.Context, event domain.Event, byHand bool, now time.Time) (sent int, err error) {
	roster, answers, absences, err := s.planning.answered(ctx, event)
	if err != nil {
		return 0, err
	}
	reminded, err := s.reminders.Sent(ctx, event.ID)
	if err != nil {
		return 0, err
	}
	club, err := s.planning.events.clubs.Club(ctx, event.Club)
	if err != nil {
		return 0, err
	}
	for _, member := range event.ToRemind(roster, answers, absences, reminded, byHand, now) {
		if strings.TrimSpace(member.Email) != "" {
			if err := s.mailer.SendReminder(ctx, member, club.Name, event); err != nil {
				s.log.Warnf("reminder mail to %s: %v", member.User, err)
				continue // not marked as sent, so the next run tries again
			}
		}
		s.planning.events.announcer.Announce(ctx, []kernel.UserID{member.User}, domain.Reminded, event, "")
		if err := s.reminders.MarkSent(ctx, event.ID, member.User, now); err != nil {
			return sent, err
		}
		sent++
	}
	return sent, nil
}

// Every keeps reminding until the server stops.
func (s *Reminders) Every(interval time.Duration) {
	go func() {
		for range time.Tick(interval) {
			if sent, err := s.RunDue(context.Background(), time.Now().UTC()); err != nil {
				s.log.Warnf("reminders: %v", err)
			} else if sent > 0 {
				s.log.Infof("sent %d event reminders", sent)
			}
		}
	}()
}
