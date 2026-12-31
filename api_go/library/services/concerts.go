package services

import (
	"context"
	"slices"

	"api_go/kernel"
	"api_go/library/domain"

	"github.com/google/uuid"
)

type Concerts struct {
	concerts domain.Concerts
	library  *Library
}

func NewConcerts(concerts domain.Concerts, library *Library) *Concerts {
	return &Concerts{concerts, library}
}

// Program is a concert with its pieces.
type Program struct {
	domain.Concert
	Pieces []View
}

func (s *Concerts) List(ctx context.Context, owner kernel.UserID) ([]domain.Concert, error) {
	return s.concerts.List(ctx, owner)
}

func (s *Concerts) Get(ctx context.Context, owner kernel.UserID, id string) (Program, error) {
	concert, err := s.concerts.Get(ctx, owner, id)
	if err != nil || len(concert.Program) == 0 {
		return Program{Concert: concert}, err
	}
	notes, err := s.library.elements.FindNotes(ctx, concert.Program)
	if err != nil {
		return Program{}, err
	}
	place := func(note domain.Note) int { return slices.Index(concert.Program, note.ID) }
	slices.SortFunc(notes, func(a, b domain.Note) int { return place(a) - place(b) })
	pieces, err := s.library.placed(ctx, owner, notes)
	return Program{concert, pieces}, err
}

// check leaves out repetitions and makes sure that all pieces are the owner's.
func (s *Concerts) check(ctx context.Context, concert domain.Concert) (domain.Concert, error) {
	var program []kernel.NoteID
	for _, id := range concert.Program {
		if slices.Contains(program, id) {
			continue
		}
		owned, err := s.library.Owns(ctx, concert.Owner, id)
		if err != nil {
			return concert, err
		}
		if !owned {
			return concert, domain.ErrNotOwned
		}
		program = append(program, id)
	}
	concert.Program = program
	return concert, nil
}

func (s *Concerts) Create(ctx context.Context, concert domain.Concert) (Program, error) {
	concert, err := s.check(ctx, concert)
	if err != nil {
		return Program{}, err
	}
	concert.ID = uuid.NewString()
	if err := s.concerts.Create(ctx, concert); err != nil {
		return Program{}, err
	}
	return s.Get(ctx, concert.Owner, concert.ID)
}

// Change replaces everything, also the pieces.
func (s *Concerts) Change(ctx context.Context, concert domain.Concert) (Program, error) {
	if _, err := s.concerts.Get(ctx, concert.Owner, concert.ID); err != nil {
		return Program{}, err
	}
	concert, err := s.check(ctx, concert)
	if err != nil {
		return Program{}, err
	}
	if err := s.concerts.Change(ctx, concert); err != nil {
		return Program{}, err
	}
	return s.Get(ctx, concert.Owner, concert.ID)
}

func (s *Concerts) Delete(ctx context.Context, owner kernel.UserID, id string) error {
	if _, err := s.concerts.Get(ctx, owner, id); err != nil {
		return err
	}
	return s.concerts.Delete(ctx, owner, id)
}
