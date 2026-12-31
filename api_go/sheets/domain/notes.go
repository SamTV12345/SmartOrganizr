package domain

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"api_go/kernel"
	"api_go/platform/fault"
)

const (
	maxPhotos        = 20
	maxMusicXMLBytes = 10 << 20
)

var (
	ErrSheetNotFound = fault.New(fault.NotFound, "note not found")
	ErrReading       = fault.New(fault.Conflict, "a recognition is already running for this note")
	ErrNoPhotos      = fault.New(fault.Invalid, "no photo given")
	ErrTooManyPhotos = fault.New(fault.Invalid, fmt.Sprintf("at most %d files", maxPhotos))
	ErrNoPhoto       = fault.New(fault.Invalid, "only JPEG and PNG files can be read")
	ErrNoMusicXML    = fault.New(fault.Invalid, "not a MusicXML score")
	// ErrNoStaves is what a NoteReader answers when there is no sheet music in the photos.
	ErrNoStaves = errors.New("no staves found")
)

// Status says how far reading the notes of a sheet is.
type Status string

const (
	NeverRead Status = ""
	Reading   Status = "RUNNING"
	Read      Status = "DONE"
	Failed    Status = "FAILED"
)

// Failure says why reading failed, in a way users can do something about.
type Failure string

const (
	NoFailure   Failure = ""
	NoStaves    Failure = "NO_STAVES"
	TookTooLong Failure = "TIMEOUT"
	Broken      Failure = "FAILED"
)

// FailureOf translates what a NoteReader answers.
func FailureOf(err error) Failure {
	switch {
	case err == nil:
		return NoFailure
	case errors.Is(err, ErrNoStaves):
		return NoStaves
	case errors.Is(err, context.DeadlineExceeded):
		return TookTooLong
	}
	return Broken
}

// Notes are the notes read from a sheet. A failed attempt keeps the last good result.
type Notes struct {
	Status    Status
	Failure   Failure
	MusicXML  MusicXML // empty if there never was a result
	ChangedAt time.Time
}

// Correctable tells whether the notes can be replaced by a corrected version now.
func (n Notes) Correctable() error {
	if n.MusicXML == "" {
		return ErrSheetNotFound
	}
	if n.Status == Reading {
		return ErrReading
	}
	return nil
}

// MusicXML is a complete score. Only NewMusicXML makes one of what users send.
type MusicXML string

func NewMusicXML(text string) (MusicXML, error) {
	if len(text) > maxMusicXMLBytes {
		return "", ErrNoMusicXML
	}
	decoder := xml.NewDecoder(strings.NewReader(text))
	root := ""
	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) && root == "score-partwise" {
			return MusicXML(text), nil
		}
		if err != nil {
			return "", ErrNoMusicXML
		}
		if start, ok := token.(xml.StartElement); ok && root == "" {
			root = start.Name.Local
		}
	}
}

// Photos are the pages of one sheet, in order.
type Photos [][]byte

func NewPhotos(files [][]byte) (Photos, error) {
	if len(files) == 0 {
		return nil, ErrNoPhotos
	}
	if len(files) > maxPhotos {
		return nil, ErrTooManyPhotos
	}
	for _, file := range files {
		if !IsPhoto(file) {
			return nil, ErrNoPhoto
		}
	}
	return files, nil
}

// IsPhoto tells whether a file is a JPEG or PNG, whatever it is called.
func IsPhoto(file []byte) bool {
	return bytes.HasPrefix(file, []byte("\xff\xd8\xff")) || bytes.HasPrefix(file, []byte("\x89PNG\r\n\x1a\n"))
}

// NotesRepository keeps the notes read from sheets.
type NotesRepository interface {
	// Get returns empty Notes for a sheet that was never read.
	Get(ctx context.Context, sheet Sheet) (Notes, error)
	// StatusOf returns the notes of parts, without the music; parts never read are missing.
	StatusOf(ctx context.Context, parts []kernel.PartID) (map[kernel.PartID]PartNotes, error)
	// Begin marks a sheet as being read. It is false if it is read already.
	Begin(ctx context.Context, sheet Sheet) (bool, error)
	Finish(ctx context.Context, sheet Sheet, notes MusicXML) error
	Fail(ctx context.Context, sheet Sheet, why Failure) error
	Correct(ctx context.Context, sheet Sheet, notes MusicXML) error
	// Remove forgets the notes. It is false while they are read.
	Remove(ctx context.Context, sheet Sheet) (bool, error)
	// FailInterrupted ends what was running when the server stopped.
	FailInterrupted(ctx context.Context) error
}

// PartNotes is what a list of parts shows about their notes.
type PartNotes struct {
	Status   Status
	HasNotes bool
}

// NoteReader turns photos of sheet music into notes. It answers ErrNoStaves if there are none.
type NoteReader interface {
	Read(ctx context.Context, photos Photos) (MusicXML, error)
}
