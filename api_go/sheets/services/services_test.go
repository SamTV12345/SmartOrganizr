package services

import (
	"context"
	"errors"
	"testing"

	"api_go/kernel"
	"api_go/platform/fault"
	"api_go/sheets/domain"
)

// The use cases with stand-ins for everything outside: no database, no HTTP, no networks.

type fakeNotes struct {
	domain.NotesRepository // panics if something unexpected is called
	notes                  domain.Notes
	finish                 error
	done                   chan domain.Failure
}

func (f *fakeNotes) Get(context.Context, domain.Sheet) (domain.Notes, error) { return f.notes, nil }
func (f *fakeNotes) Begin(context.Context, domain.Sheet) (bool, error) {
	return f.notes.Status != domain.Reading, nil
}
func (f *fakeNotes) Finish(_ context.Context, _ domain.Sheet, music domain.MusicXML) error {
	if f.finish == nil {
		f.notes = domain.Notes{Status: domain.Read, MusicXML: music}
		f.done <- domain.NoFailure
	}
	return f.finish
}
func (f *fakeNotes) Fail(_ context.Context, _ domain.Sheet, why domain.Failure) error {
	f.done <- why
	return nil
}
func (f *fakeNotes) Correct(_ context.Context, _ domain.Sheet, music domain.MusicXML) error {
	f.notes.MusicXML = music
	return nil
}
func (f *fakeNotes) Remove(context.Context, domain.Sheet) (bool, error) {
	return f.notes.Status != domain.Reading, nil
}

type fakeReader func() (domain.MusicXML, error)

func (f fakeReader) Read(context.Context, domain.Photos) (domain.MusicXML, error) { return f() }

type quiet struct{}

func (quiet) Errorf(string, ...any) {}

var (
	photo = [][]byte{[]byte("\xff\xd8\xff")}
	sheet = domain.SheetOfNote("n")
)

const music = `<score-partwise version="4.0"/>`

func TestReadingEndsWithNotesOrAReason(t *testing.T) {
	for name, c := range map[string]struct {
		answer error
		finish error
		want   domain.Failure
	}{
		"read":             {nil, nil, domain.NoFailure},
		"no music":         {domain.ErrNoStaves, nil, domain.NoStaves},
		"too slow":         {context.DeadlineExceeded, nil, domain.TookTooLong},
		"bug":              {errors.New("index out of range"), nil, domain.Broken},
		"database is gone": {nil, errors.New("connection refused"), domain.Broken},
	} {
		notes := &fakeNotes{finish: c.finish, done: make(chan domain.Failure, 1)}
		s := NewNotes(notes, nil, nil, fakeReader(func() (domain.MusicXML, error) { return music, c.answer }), quiet{})
		if err := s.Read(t.Context(), sheet, photo); err != nil {
			t.Fatal(name, err)
		}
		if got := <-notes.done; got != c.want {
			t.Errorf("%s: %q, want %q", name, got, c.want)
		}
	}
}

func TestReadingIsRefused(t *testing.T) {
	reader := fakeReader(func() (domain.MusicXML, error) { panic("must not be asked") })
	for name, c := range map[string]struct {
		reader domain.NoteReader
		status domain.Status
		files  [][]byte
		want   error
	}{
		"no networks": {nil, domain.NeverRead, photo, ErrCannotRead},
		"no photos":   {reader, domain.NeverRead, nil, domain.ErrNoPhotos},
		"busy":        {reader, domain.Reading, photo, domain.ErrReading},
	} {
		s := NewNotes(&fakeNotes{notes: domain.Notes{Status: c.status}}, nil, nil, c.reader, quiet{})
		if err := s.Read(t.Context(), sheet, c.files); !errors.Is(err, c.want) {
			t.Errorf("%s: %v, want %v", name, err, c.want)
		}
	}
}

func TestCorrectingAndRemovingWaitForReading(t *testing.T) {
	notes := &fakeNotes{notes: domain.Notes{Status: domain.Reading, MusicXML: "old"}}
	s := NewNotes(notes, nil, nil, nil, quiet{})
	if err := s.Correct(t.Context(), sheet, music); !errors.Is(err, domain.ErrReading) {
		t.Errorf("correct: %v", err)
	}
	if err := s.Remove(t.Context(), sheet); !errors.Is(err, domain.ErrReading) {
		t.Errorf("remove: %v", err)
	}
	notes.notes.Status = domain.Read
	if err := s.Correct(t.Context(), sheet, "<html/>"); !errors.Is(err, domain.ErrNoMusicXML) {
		t.Errorf("no score: %v", err)
	}
	if err := s.Correct(t.Context(), sheet, music); err != nil || notes.notes.MusicXML != music {
		t.Errorf("correct: %v, %q", err, notes.notes.MusicXML)
	}
}

type fakeLibrary struct {
	owns bool
	err  error
}

func (f fakeLibrary) OwnsNote(context.Context, kernel.UserID, kernel.NoteID) (bool, error) {
	return f.owns, f.err
}

func TestOnlyOwnPieces(t *testing.T) {
	of := func(l fakeLibrary) error {
		_, err := NewNotes(nil, l, nil, nil, quiet{}).OfNote(t.Context(), "u", "n")
		return err
	}
	if err := of(fakeLibrary{owns: true}); err != nil {
		t.Error(err)
	}
	if err := of(fakeLibrary{}); fault.KindOf(err) != fault.NotFound {
		t.Errorf("somebody else's: %v", err)
	}
	// An outage must not look like a missing piece.
	if err := of(fakeLibrary{err: errors.New("connection refused")}); fault.KindOf(err) != fault.Internal {
		t.Errorf("outage: %v", err)
	}
}

type fakeDrawings struct {
	domain.DrawingRepository
	kept    int
	present []domain.Drawing
	saved   []int
	removed []int
}

func (f *fakeDrawings) Count(context.Context, kernel.UserID) (int, error) { return f.kept, nil }
func (f *fakeDrawings) List(context.Context, kernel.UserID, domain.Key) ([]domain.Drawing, error) {
	return f.present, nil
}
func (f *fakeDrawings) Save(_ context.Context, _ kernel.UserID, _ domain.Key, d domain.Drawing) error {
	f.saved = append(f.saved, d.Page)
	return nil
}
func (f *fakeDrawings) Remove(_ context.Context, _ kernel.UserID, _ domain.Key, page int) error {
	f.removed = append(f.removed, page)
	return nil
}

func TestDrawingsAreLimitedButCanAlwaysBeChanged(t *testing.T) {
	kept := &fakeDrawings{kept: 20000, present: []domain.Drawing{{Page: 1}}}
	save := func(page int, data string) error {
		drawing, err := domain.NewDrawing(page, data)
		if err != nil {
			t.Fatal(err)
		}
		return NewDrawings(kept).Save(t.Context(), "u", domain.KeyOfNote("n"), drawing)
	}
	if err := save(2, `{"a":1}`); !errors.Is(err, domain.ErrDrawingQuota) {
		t.Errorf("one more: %v", err)
	}
	if err := save(1, `{"a":1}`); err != nil {
		t.Errorf("change: %v", err)
	}
	if err := save(2, `{}`); err != nil {
		t.Errorf("remove: %v", err)
	}
	if len(kept.saved) != 1 || len(kept.removed) != 1 {
		t.Errorf("saved %v, removed %v", kept.saved, kept.removed)
	}
}
