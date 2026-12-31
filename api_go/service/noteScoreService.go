package service

import (
	"api_go/controllers/dto"
	"api_go/db"
	"api_go/omr"
	"context"
	"database/sql"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3/log"
)

const (
	maxScorePages      = 20
	maxScoreBytes      = 10 << 20
	recognitionTimeout = 20 * time.Minute

	scoreErrNoStaves = "NO_STAVES"
	scoreErrTimeout  = "TIMEOUT"
	scoreErrFailed   = "FAILED"
)

var (
	ErrScoreUnavailable = errors.New("sheet music recognition is not configured on this server")
	ErrScoreNotFound    = errors.New("note not found")
	ErrScoreBusy        = errors.New("a recognition is already running for this note")
	ErrScoreNoInput     = errors.New("no photo given")
	ErrScoreTooMany     = fmt.Errorf("at most %d files", maxScorePages)
	ErrScoreFileType    = errors.New("only JPEG and PNG files can be read")
	ErrScoreInvalid     = errors.New("not a MusicXML score")
)

// SheetReader turns photos of sheet music into MusicXML.
type SheetReader interface {
	Recognize(ctx context.Context, pages [][]byte) ([]byte, error)
}

// NewSheetReader returns the reader for the networks in a directory, or nil if they
// are not there. Tests replace it.
var NewSheetReader = func(models string) SheetReader {
	if reader := omr.New(models); reader != nil {
		return reader
	}
	return nil
}

// NoteScoreService turns photos of a piece into MusicXML. Reading takes about half a
// minute per page, so it runs in the background and clients ask for the status.
type NoteScoreService struct {
	queries *db.Queries
	reader  SheetReader // nil: not available on this server
	// slot allows one recognition at a time: they need a lot of memory and CPU.
	slot chan struct{}
}

func NewNoteScoreService(queries *db.Queries, reader SheetReader) *NoteScoreService {
	// Whatever was running when the server stopped will not finish anymore.
	if err := queries.FailInterruptedNoteScores(context.Background()); err != nil {
		log.Errorf("reset interrupted recognitions: %v", err)
	}
	return &NoteScoreService{queries: queries, reader: reader, slot: make(chan struct{}, 1)}
}

func (s *NoteScoreService) checkOwner(userID, noteID string) error {
	owns, err := s.queries.OwnsNote(context.Background(), db.OwnsNoteParams{ID: noteID, UserIDFk: db.NewSQLNullString(userID)})
	if err == nil && !owns {
		return ErrScoreNotFound
	}
	return err
}

func (s *NoteScoreService) Get(userID, noteID string) (dto.NoteScoreDto, error) {
	out := dto.NoteScoreDto{Available: s.reader != nil}
	if err := s.checkOwner(userID, noteID); err != nil {
		return out, err
	}
	row, err := s.queries.GetNoteScore(context.Background(), noteID)
	if errors.Is(err, sql.ErrNoRows) {
		return out, nil
	}
	if err != nil {
		return out, err
	}
	out.Status, out.Error, out.MusicXML, out.UpdatedAt = row.Status, row.ErrorCode, row.MusicXml.String, &row.UpdatedAt
	return out, nil
}

// Start reads the given photos, in their order.
func (s *NoteScoreService) Start(userID, noteID string, pages [][]byte) error {
	if s.reader == nil {
		return ErrScoreUnavailable
	}
	if err := s.checkOwner(userID, noteID); err != nil {
		return err
	}
	if err := checkPages(pages); err != nil {
		return err
	}
	if err := s.markRunning(noteID); err != nil {
		return err
	}
	go s.run(noteID, pages)
	return nil
}

func checkPages(pages [][]byte) error {
	if len(pages) == 0 {
		return ErrScoreNoInput
	}
	if len(pages) > maxScorePages {
		return ErrScoreTooMany
	}
	for _, page := range pages {
		if kind := http.DetectContentType(page); kind != "image/jpeg" && kind != "image/png" {
			return ErrScoreFileType
		}
	}
	return nil
}

func (s *NoteScoreService) markRunning(noteID string) error {
	ctx := context.Background()
	rows, err := s.queries.InsertRunningNoteScore(ctx, noteID)
	if err == nil && rows == 0 {
		rows, err = s.queries.RestartNoteScore(ctx, noteID)
	}
	if err == nil && rows == 0 {
		return ErrScoreBusy
	}
	return err
}

func (s *NoteScoreService) run(noteID string, pages [][]byte) {
	s.slot <- struct{}{}
	defer func() { <-s.slot }()

	ctx := context.Background()
	musicXML, code := s.recognize(pages)
	var err error
	if code == "" {
		err = s.queries.FinishNoteScore(ctx, db.FinishNoteScoreParams{MusicXml: db.NewSQLNullString(musicXML), NoteID: noteID})
	}
	if code != "" || err != nil {
		if err != nil {
			log.Errorf("store recognized notes of %q: %v", noteID, err)
			code = scoreErrFailed
		}
		if err := s.queries.FailNoteScore(ctx, db.FailNoteScoreParams{ErrorCode: code, NoteID: noteID}); err != nil {
			log.Errorf("store failed recognition of %q: %v", noteID, err)
		}
	}
}

// recognize returns the MusicXML or an error code for the user.
func (s *NoteScoreService) recognize(pages [][]byte) (musicXML, errorCode string) {
	ctx, cancel := context.WithTimeout(context.Background(), recognitionTimeout)
	defer cancel()
	out, err := s.reader.Recognize(ctx, pages)
	switch {
	case err == nil:
		return string(out), ""
	case errors.Is(err, omr.ErrNoStaves):
		return "", scoreErrNoStaves
	case errors.Is(err, context.DeadlineExceeded):
		return "", scoreErrTimeout
	}
	log.Errorf("sheet music recognition: %v", err)
	return "", scoreErrFailed
}

// Correct replaces the recognized notes with a version the user corrected.
func (s *NoteScoreService) Correct(userID, noteID, musicXML string) error {
	if err := s.checkOwner(userID, noteID); err != nil {
		return err
	}
	if !isScore(musicXML) {
		return ErrScoreInvalid
	}
	ctx := context.Background()
	row, err := s.queries.GetNoteScore(ctx, noteID)
	switch {
	case errors.Is(err, sql.ErrNoRows), err == nil && !row.MusicXml.Valid:
		return ErrScoreNotFound
	case err != nil:
		return err
	case row.Status == "RUNNING":
		return ErrScoreBusy
	}
	return s.queries.CorrectNoteScore(ctx, db.CorrectNoteScoreParams{MusicXml: db.NewSQLNullString(musicXML), NoteID: noteID})
}

// isScore tells whether a text is complete XML with a score in it.
func isScore(musicXML string) bool {
	if len(musicXML) > maxScoreBytes {
		return false
	}
	decoder := xml.NewDecoder(strings.NewReader(musicXML))
	root := ""
	for {
		token, err := decoder.Token()
		if err != nil {
			return errors.Is(err, io.EOF) && root == "score-partwise"
		}
		if start, ok := token.(xml.StartElement); ok && root == "" {
			root = start.Name.Local
		}
	}
}

func (s *NoteScoreService) Delete(userID, noteID string) error {
	if err := s.checkOwner(userID, noteID); err != nil {
		return err
	}
	rows, err := s.queries.DeleteNoteScore(context.Background(), noteID)
	if err != nil || rows > 0 {
		return err
	}
	if _, err := s.queries.GetNoteScore(context.Background(), noteID); err == nil {
		return ErrScoreBusy
	}
	return nil
}
