package services

import (
	"context"
	"errors"
	"unicode/utf8"

	"api_go/kernel"
	"api_go/library/domain"

	"github.com/google/uuid"
)

// Catalogue knows works and authors of the whole world.
type Catalogue interface {
	SearchWorks(ctx context.Context, text string) ([]domain.Work, error)
	SearchAuthors(ctx context.Context, text string) ([]domain.Author, error)
	Work(ctx context.Context, id string) (domain.Work, error)
}

type Authors struct {
	authors   domain.Authors
	library   *Library
	catalogue Catalogue
}

func NewAuthors(authors domain.Authors, library *Library, catalogue Catalogue) *Authors {
	return &Authors{authors, library, catalogue}
}

func (s *Authors) All(ctx context.Context, owner kernel.UserID) ([]domain.Author, error) {
	return s.authors.All(ctx, owner)
}

func (s *Authors) Search(ctx context.Context, owner kernel.UserID, text string, page int) ([]domain.Author, int, error) {
	return s.authors.Search(ctx, owner, text, page)
}

// Notes returns what somebody composed or arranged.
func (s *Authors) Notes(ctx context.Context, owner kernel.UserID, id string) ([]View, error) {
	if _, err := s.authors.Get(ctx, owner, id); err != nil {
		return nil, err
	}
	notes, err := s.library.elements.NotesOfAuthor(ctx, owner, id)
	if err != nil {
		return nil, err
	}
	return s.library.views(ctx, owner, notes)
}

func (s *Authors) Add(ctx context.Context, owner kernel.UserID, author domain.Author) (domain.Author, error) {
	author.ID = uuid.NewString()
	return author, s.authors.Create(ctx, owner, author)
}

func (s *Authors) Change(ctx context.Context, owner kernel.UserID, author domain.Author) (domain.Author, error) {
	if _, err := s.authors.Get(ctx, owner, author.ID); err != nil {
		return author, err
	}
	return author, s.authors.Change(ctx, owner, author)
}

func (s *Authors) Delete(ctx context.Context, owner kernel.UserID, id string) error {
	if _, err := s.authors.Get(ctx, owner, id); err != nil {
		return err
	}
	return s.authors.Delete(ctx, owner, id)
}

const minSuggest = 2 // letters

// both asks the library and the catalogue at once. Without the catalogue there still are
// the suggestions from the library.
func both[T, U any](local func() ([]T, error), external func() ([]U, error)) ([]T, []U, error) {
	found := make(chan []U, 1)
	go func() {
		results, err := external()
		if err != nil {
			results = nil
		}
		found <- results
	}()
	own, err := local()
	return own, <-found, err
}

// SuggestAuthors returns authors of the library and of the catalogue.
func (s *Authors) SuggestAuthors(ctx context.Context, owner kernel.UserID, text string) (own, others []domain.Author, err error) {
	if utf8.RuneCountInString(text) < minSuggest {
		return nil, nil, nil
	}
	return both(func() ([]domain.Author, error) { return s.authors.Suggest(ctx, owner, text) },
		func() ([]domain.Author, error) { return s.catalogue.SearchAuthors(ctx, text) })
}

const maxSuggest = 10

func (s *Authors) SuggestWorks(ctx context.Context, owner kernel.UserID, text string) (own []domain.Note, others []domain.Work, err error) {
	if utf8.RuneCountInString(text) < minSuggest {
		return nil, nil, nil
	}
	first := 0
	return both(func() ([]domain.Note, error) {
		notes, _, err := s.library.elements.Notes(ctx, owner, text, &first)
		return notes[:min(len(notes), maxSuggest)], err
	}, func() ([]domain.Work, error) { return s.catalogue.SearchWorks(ctx, text) })
}

// Import makes a piece of a work from the catalogue. If its composer may be somebody the
// library has under the same name, it returns domain.SameName unless they are to be
// different people.
func (s *Authors) Import(ctx context.Context, owner kernel.UserID, id string, folder kernel.FolderID, different bool) (View, error) {
	if id == "" || folder == "" {
		return View{}, domain.ErrWorkInput
	}
	work, err := s.catalogue.Work(ctx, id)
	if err != nil {
		return View{}, errors.Join(domain.ErrCatalogue, err)
	}
	if err := s.library.checkFolder(ctx, owner, folder); err != nil {
		return View{}, err
	}
	note := domain.Note{Owner: owner, Folder: folder, Name: work.Name, Description: work.About(), Wikidata: work.ID, Year: work.Year, Genre: work.Genre}
	if work.Composer != nil {
		composer, err := s.resolve(ctx, owner, *work.Composer, different)
		if err != nil {
			return View{}, err
		}
		note.Composer = composer.ID
	}
	return s.library.AddNote(ctx, note)
}

func (s *Authors) resolve(ctx context.Context, owner kernel.UserID, incoming domain.Author, different bool) (domain.Author, error) {
	var sameID *domain.Author
	var err error
	if incoming.Wikidata != "" {
		if sameID, err = s.authors.ByWikidata(ctx, owner, incoming.Wikidata); err != nil {
			return incoming, err
		}
	}
	var sameName []domain.Author
	if incoming.Name != "" && !different {
		if sameName, err = s.authors.ByName(ctx, owner, incoming.Name); err != nil {
			return incoming, err
		}
	}
	known, err := incoming.Among(sameID, sameName)
	if err != nil {
		return incoming, err
	}
	if known != nil {
		return *known, nil
	}
	return s.Add(ctx, owner, domain.Author{Name: incoming.Name, Wikidata: incoming.Wikidata, Born: incoming.Born, Died: incoming.Died})
}
