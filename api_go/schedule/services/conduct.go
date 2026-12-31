package services

import (
	"context"
	"slices"
	"sync"
	"time"

	"api_go/kernel"
	"api_go/schedule/domain"
)

// conducts only matter while everybody plays, so they are not stored.
type conducts struct {
	mu      *sync.Mutex
	byEvent map[kernel.EventID]domain.Conduct
	now     func() time.Time
}

func newConducts() conducts {
	return conducts{&sync.Mutex{}, map[kernel.EventID]domain.Conduct{}, time.Now}
}

// SetClock replaces the clock in tests.
func (s *Programs) SetClock(now func() time.Time) { s.conducts.now = now }

// swap calls change with whoever leads now and stores what it returns.
func (c conducts) swap(event kernel.EventID, change func(current *domain.Conduct) *domain.Conduct) {
	c.mu.Lock()
	defer c.mu.Unlock()
	var current *domain.Conduct
	if known, ok := c.byEvent[event]; ok && !known.IsOver(c.now()) {
		current = &known
	}
	if next := change(current); next != nil {
		c.byEvent[event] = *next
	} else {
		delete(c.byEvent, event)
	}
}

type ConductState struct {
	domain.Conduct
	Active, Mine, MayConduct bool
}

// Conduct tells who leads and where they are.
func (s *Programs) Conduct(ctx context.Context, club kernel.ClubID, user kernel.UserID, id kernel.EventID) (state ConductState, err error) {
	event, member, err := s.events.Visible(ctx, club, user, id)
	if err != nil {
		return state, err
	}
	state.MayConduct = member.MayManage(event.Section)
	s.conducts.swap(id, func(current *domain.Conduct) *domain.Conduct {
		if current != nil {
			state.Conduct, state.Active, state.Mine = *current, true, current.User == user
		}
		return current
	})
	return state, nil
}

// Lead opens a piece for everybody. The last one to start leads.
func (s *Programs) Lead(ctx context.Context, club kernel.ClubID, user kernel.UserID, id kernel.EventID, entry string) error {
	event, member, err := s.events.Visible(ctx, club, user, id)
	if err != nil {
		return err
	}
	if !member.MayManage(event.Section) {
		return domain.ErrMayNotManage
	}
	program, err := s.programs.Get(ctx, id)
	if err != nil {
		return err
	}
	if !slices.ContainsFunc(program, func(e domain.Entry) bool { return e.ID == entry }) {
		return domain.ErrEntryNotFound
	}
	what := domain.Nothing
	s.conducts.swap(id, func(current *domain.Conduct) *domain.Conduct {
		switch {
		case current == nil || current.User != user:
			what = domain.ConductStarted
		case current.Entry != entry:
			what = domain.ConductChanged
		}
		return &domain.Conduct{User: user, Name: member.Name, Entry: entry, Seen: s.conducts.now()}
	})
	if what != domain.Nothing {
		s.events.announce(ctx, what, event, user)
	}
	return nil
}

// Rest ends the user's own leading; somebody else's goes on.
func (s *Programs) Rest(ctx context.Context, club kernel.ClubID, user kernel.UserID, id kernel.EventID) error {
	event, _, err := s.events.Visible(ctx, club, user, id)
	if err != nil {
		return err
	}
	ended := false
	s.conducts.swap(id, func(current *domain.Conduct) *domain.Conduct {
		if current != nil && current.User == user {
			ended = true
			return nil
		}
		return current
	})
	if ended {
		s.events.announce(ctx, domain.ConductChanged, event, user)
	}
	return nil
}
