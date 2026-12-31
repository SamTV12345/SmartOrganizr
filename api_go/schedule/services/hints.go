package services

import (
	"context"
	"slices"

	"api_go/kernel"
	"api_go/schedule/domain"

	"github.com/google/uuid"
)

// MemberHint is a hint as one member sees it.
type MemberHint struct {
	domain.Hint
	SectionName string
	ForMe       bool
	// Start is the place in the playlist, counted from 1, or 0. Part is set where only the
	// archive has the piece.
	Start int
	Part  kernel.PartID
}

func (s *Programs) Hints(ctx context.Context, club kernel.ClubID, user kernel.UserID, id kernel.EventID) ([]MemberHint, error) {
	_, member, err := s.events.Visible(ctx, club, user, id)
	if err != nil {
		return nil, err
	}
	hints, err := s.hints.List(ctx, id, user)
	if err != nil || len(hints) == 0 {
		return []MemberHint{}, err
	}
	program, err := s.programs.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	playlist, selections, err := s.playlist(ctx, club, user, program)
	if err != nil {
		return nil, err
	}
	sections, err := s.events.clubs.Sections(ctx, club)
	if err != nil {
		return nil, err
	}
	seen := make([]MemberHint, 0, len(hints))
	for _, hint := range hints {
		view := MemberHint{Hint: hint, ForMe: hint.IsFor(member), Start: hint.PlaceIn(playlist)}
		if part := selections[hint.Score].Part; view.Start == 0 && part != nil {
			view.Part = part.ID
		}
		if i := slices.IndexFunc(sections, func(s domain.Section) bool { return s.ID == hint.Section }); i >= 0 {
			view.SectionName = sections[i].Name
		}
		seen = append(seen, view)
	}
	return seen, nil
}

// check makes sure that score and section are of the club.
func (s *Programs) check(ctx context.Context, club kernel.ClubID, hint domain.Hint) (domain.Hint, error) {
	title := ""
	if hint.Score != "" {
		scores, err := s.archive.Scores(ctx, club)
		if err != nil {
			return hint, err
		}
		score, known := scores[hint.Score]
		if !known {
			return hint, domain.ErrHintScore
		}
		title = score.Title
	}
	if hint.Section != "" {
		sections, err := s.events.clubs.Sections(ctx, club)
		if err != nil {
			return hint, err
		}
		if !slices.ContainsFunc(sections, func(s domain.Section) bool { return s.ID == hint.Section }) {
			return hint, domain.ErrHintSection
		}
	}
	return domain.NewHint(hint, title)
}

func (s *Programs) AddHint(ctx context.Context, club kernel.ClubID, user kernel.UserID, hint domain.Hint) ([]MemberHint, error) {
	if _, _, err := s.events.Managed(ctx, club, user, hint.Event); err != nil {
		return nil, err
	}
	hint, err := s.check(ctx, club, hint)
	if err != nil {
		return nil, err
	}
	hint.ID = uuid.NewString()
	if err := s.hints.Append(ctx, hint); err != nil {
		return nil, err
	}
	return s.Hints(ctx, club, user, hint.Event)
}

// ChangeHint leaves the marks of the members alone.
func (s *Programs) ChangeHint(ctx context.Context, club kernel.ClubID, user kernel.UserID, hint domain.Hint) ([]MemberHint, error) {
	if _, _, err := s.events.Managed(ctx, club, user, hint.Event); err != nil {
		return nil, err
	}
	if err := s.hints.Exists(ctx, hint.Event, hint.ID); err != nil {
		return nil, err
	}
	hint, err := s.check(ctx, club, hint)
	if err != nil {
		return nil, err
	}
	if err := s.hints.Change(ctx, hint); err != nil {
		return nil, err
	}
	return s.Hints(ctx, club, user, hint.Event)
}

func (s *Programs) SortHints(ctx context.Context, club kernel.ClubID, user kernel.UserID, event kernel.EventID, ids []string) ([]MemberHint, error) {
	if _, _, err := s.events.Managed(ctx, club, user, event); err != nil {
		return nil, err
	}
	if err := s.hints.Sort(ctx, event, ids, domain.CheckOrder); err != nil {
		return nil, err
	}
	return s.Hints(ctx, club, user, event)
}

func (s *Programs) DeleteHint(ctx context.Context, club kernel.ClubID, user kernel.UserID, event kernel.EventID, id string) error {
	if _, _, err := s.events.Managed(ctx, club, user, event); err != nil {
		return err
	}
	return s.hints.Delete(ctx, event, id)
}

// Practise sets the member's own mark.
func (s *Programs) Practise(ctx context.Context, club kernel.ClubID, user kernel.UserID, event kernel.EventID, id string, practiced bool) error {
	if _, _, err := s.events.Visible(ctx, club, user, event); err != nil {
		return err
	}
	if err := s.hints.Exists(ctx, event, id); err != nil {
		return err
	}
	return s.hints.SetPracticed(ctx, id, user, practiced)
}
