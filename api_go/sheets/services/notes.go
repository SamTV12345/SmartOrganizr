package services

import (
	"context"
	"time"

	"api_go/kernel"
	"api_go/platform/fault"
	"api_go/sheets/domain"
)

const readingTimeout = 20 * time.Minute

var ErrCannotRead = fault.New(fault.Unavailable, "sheet music recognition is not configured on this server")

// Notes reads the notes of pieces and parts from photos. That takes about half a minute
// per page, so it happens in the background and clients ask how far it is.
type Notes struct {
	notes   domain.NotesRepository
	library Library
	archive Archive
	reader  domain.NoteReader // nil: this server cannot read notes
	log     Logger
	// slot allows one sheet at a time: reading needs a lot of memory and all CPUs.
	slot chan struct{}
}

func NewNotes(notes domain.NotesRepository, library Library, archive Archive, reader domain.NoteReader, log Logger) *Notes {
	return &Notes{notes: notes, library: library, archive: archive, reader: reader, log: log, slot: make(chan struct{}, 1)}
}

// Recover ends what was running when the server stopped; it will not finish anymore.
func (s *Notes) Recover(ctx context.Context) error { return s.notes.FailInterrupted(ctx) }

// Available tells whether this server can read notes at all.
func (s *Notes) Available() bool { return s.reader != nil }

// OfNote is a piece of the user's own library.
func (s *Notes) OfNote(ctx context.Context, user kernel.UserID, note kernel.NoteID) (domain.Sheet, error) {
	owns, err := s.library.OwnsNote(ctx, user, note)
	if err != nil {
		return domain.Sheet{}, err
	}
	if !owns {
		return domain.Sheet{}, domain.ErrSheetNotFound
	}
	return domain.SheetOfNote(note), nil
}

// OfPart is a part of a club for looking at; every member may do that.
func (s *Notes) OfPart(ctx context.Context, user kernel.UserID, part ClubPart) (domain.Sheet, error) {
	return domain.SheetOfPart(part.Part), s.archive.MayReadPart(ctx, user, part)
}

// OfPartToChange is a part of a club for changing its notes.
func (s *Notes) OfPartToChange(ctx context.Context, user kernel.UserID, part ClubPart) (domain.Sheet, error) {
	return domain.SheetOfPart(part.Part), s.archive.MayChangePart(ctx, user, part)
}

func (s *Notes) Get(ctx context.Context, sheet domain.Sheet) (domain.Notes, error) {
	return s.notes.Get(ctx, sheet)
}

// OfParts tells for a list of parts which have notes.
func (s *Notes) OfParts(ctx context.Context, parts []kernel.PartID) (map[kernel.PartID]domain.PartNotes, error) {
	if len(parts) == 0 {
		return nil, nil
	}
	return s.notes.StatusOf(ctx, parts)
}

// Read starts reading and returns at once.
func (s *Notes) Read(ctx context.Context, sheet domain.Sheet, files [][]byte) error {
	if !s.Available() {
		return ErrCannotRead
	}
	photos, err := domain.NewPhotos(files)
	if err != nil {
		return err
	}
	begun, err := s.notes.Begin(ctx, sheet)
	if err != nil {
		return err
	}
	if !begun {
		return domain.ErrReading
	}
	go s.read(sheet, photos)
	return nil
}

// read goes on when the request that started it is over.
func (s *Notes) read(sheet domain.Sheet, photos domain.Photos) {
	s.slot <- struct{}{}
	defer func() { <-s.slot }()

	ctx := context.Background()
	limited, cancel := context.WithTimeout(ctx, readingTimeout)
	defer cancel()
	music, err := s.reader.Read(limited, photos)
	why := domain.FailureOf(err)
	if why == domain.Broken {
		s.log.Errorf("read notes of %q: %v", sheet.ID(), err)
	}
	if why == domain.NoFailure {
		if err := s.notes.Finish(ctx, sheet, music); err != nil {
			s.log.Errorf("store notes of %q: %v", sheet.ID(), err)
			why = domain.Broken
		}
	}
	if why != domain.NoFailure {
		if err := s.notes.Fail(ctx, sheet, why); err != nil {
			s.log.Errorf("store failed reading of %q: %v", sheet.ID(), err)
		}
	}
}

// Correct replaces the notes by a version the user corrected.
func (s *Notes) Correct(ctx context.Context, sheet domain.Sheet, text string) error {
	music, err := domain.NewMusicXML(text)
	if err != nil {
		return err
	}
	notes, err := s.notes.Get(ctx, sheet)
	if err != nil {
		return err
	}
	if err := notes.Correctable(); err != nil {
		return err
	}
	return s.notes.Correct(ctx, sheet, music)
}

func (s *Notes) Remove(ctx context.Context, sheet domain.Sheet) error {
	removed, err := s.notes.Remove(ctx, sheet)
	if err == nil && !removed {
		return domain.ErrReading
	}
	return err
}
