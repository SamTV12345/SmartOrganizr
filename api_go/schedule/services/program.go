package services

import (
	"context"
	"slices"

	"api_go/kernel"
	"api_go/schedule/domain"

	"github.com/google/uuid"
)

// Programs is about what is played at an event.
type Programs struct {
	events   *Events
	programs domain.Programs
	hints    domain.Hints
	library  Library
	archive  Archive
	conducts conducts
}

func NewPrograms(events *Events, programs domain.Programs, hints domain.Hints, library Library, archive Archive) *Programs {
	return &Programs{events: events, programs: programs, hints: hints, library: library, archive: archive, conducts: newConducts()}
}

func (s *Programs) Get(ctx context.Context, club kernel.ClubID, user kernel.UserID, id kernel.EventID) ([]domain.Entry, error) {
	if _, _, err := s.events.Any(ctx, club, user, id); err != nil {
		return nil, err
	}
	return s.programs.Get(ctx, id)
}

// Replace writes the whole program anew.
func (s *Programs) Replace(ctx context.Context, club kernel.ClubID, user kernel.UserID, id kernel.EventID, entries []domain.Entry) ([]domain.Entry, error) {
	if _, _, err := s.events.Managed(ctx, club, user, id); err != nil {
		return nil, err
	}
	program, err := domain.NewProgram(entries, uuid.NewString)
	if err != nil {
		return nil, err
	}
	scores, err := s.archive.Scores(ctx, club)
	if err != nil {
		return nil, err
	}
	for _, entry := range program {
		if _, known := scores[entry.Score]; entry.Score != "" && !known {
			return nil, domain.ErrEntryScore
		}
	}
	return program, s.programs.Replace(ctx, id, program)
}

func notesOf(program []domain.Entry) []kernel.NoteID {
	var notes []kernel.NoteID
	for _, entry := range program {
		if entry.Note != "" {
			notes = append(notes, entry.Note)
		}
	}
	return notes
}

// Playlist finds the member's own sheet music for the program.
func (s *Programs) Playlist(ctx context.Context, club kernel.ClubID, user kernel.UserID, id kernel.EventID) ([]domain.PlaylistItem, error) {
	program, err := s.Get(ctx, club, user, id)
	if err != nil {
		return nil, err
	}
	items, _, err := s.playlist(ctx, club, user, program)
	return items, err
}

func (s *Programs) playlist(ctx context.Context, club kernel.ClubID, user kernel.UserID, program []domain.Entry) ([]domain.PlaylistItem, map[kernel.ScoreID]domain.Selection, error) {
	sources, err := s.library.Find(ctx, notesOf(program))
	if err != nil {
		return nil, nil, err
	}
	own, err := s.library.Of(ctx, user)
	if err != nil {
		return nil, nil, err
	}
	selections, err := s.archive.Selections(ctx, club, user)
	return domain.Playlist(program, sources, own, selections), selections, err
}

type WorkList struct {
	Club  string
	Event domain.Event
	Works []domain.Work
}

// Works lists what was played for the report to GEMA.
func (s *Programs) Works(ctx context.Context, club kernel.ClubID, user kernel.UserID, id kernel.EventID) (WorkList, error) {
	event, _, err := s.events.Managed(ctx, club, user, id)
	if err != nil {
		return WorkList{}, err
	}
	known, err := s.events.clubs.Club(ctx, club)
	if err != nil {
		return WorkList{}, err
	}
	program, err := s.programs.Get(ctx, id)
	if err != nil {
		return WorkList{}, err
	}
	scores, err := s.archive.Scores(ctx, club)
	if err != nil {
		return WorkList{}, err
	}
	pieces, err := s.library.Find(ctx, notesOf(program))
	if err != nil {
		return WorkList{}, err
	}
	roster, err := s.events.clubs.Roster(ctx, club)
	if err != nil {
		return WorkList{}, err
	}
	members, list := usersOf(roster), WorkList{Club: known.Name, Event: event, Works: make([]domain.Work, 0, len(program))}
	for _, entry := range program {
		var credits domain.Credits
		// The library of somebody who has left the club is none of its business.
		if piece := pieces[entry.Note]; slices.Contains(members, piece.Owner) {
			credits = domain.Credits{Composer: piece.Composer, Arranger: piece.Arranger}
		}
		list.Works = append(list.Works, domain.NewWork(entry, scores[entry.Score].Credits, credits))
	}
	return list, nil
}
