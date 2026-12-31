package service

import (
	"api_go/controllers/dto"
	"api_go/db"
	"api_go/omr"
	"api_go/omr/nn"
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
		if nn.Slow() {
			log.Warn("reading sheet music takes ten times as long as it could: this CPU or virtual machine has no AVX2 and FMA (Proxmox: CPU type \"host\")")
		}
		return reader
	}
	return nil
}

// NoteScoreService turns photos of a piece or of a club's part into MusicXML. Reading takes about half a
// minute per page, so it runs in the background and clients ask for the status.
type NoteScoreService struct {
	queries *db.Queries
	members ClubMemberService
	reader  SheetReader // nil: not available on this server
	// slot allows one recognition at a time: they need a lot of memory and CPU.
	slot chan struct{}
}

func NewNoteScoreService(queries *db.Queries, members ClubMemberService, reader SheetReader) *NoteScoreService {
	// Whatever was running when the server stopped will not finish anymore.
	if err := queries.FailInterruptedNoteScores(context.Background()); err != nil {
		log.Errorf("reset interrupted recognitions: %v", err)
	}
	return &NoteScoreService{queries: queries, members: members, reader: reader, slot: make(chan struct{}, 1)}
}

// Sheet is what the notes belong to. Only the functions that check access make one.
type Sheet struct{ id, noteID, partID string }

// Note returns a piece of the user's own library.
func (s *NoteScoreService) Note(userID, noteID string) (Sheet, error) {
	owns, err := s.queries.OwnsNote(context.Background(), db.OwnsNoteParams{ID: noteID, UserIDFk: db.NewSQLNullString(userID)})
	if err == nil && !owns {
		err = ErrScoreNotFound
	}
	return Sheet{id: noteID, noteID: noteID}, err
}

// Part returns a part of a club's archive. Every member may see its notes, only managers
// may change them.
func (s *NoteScoreService) Part(userID, clubID, scoreID, partID string, change bool) (Sheet, error) {
	role, err := s.members.GetRoleInClub(clubID, userID)
	if err != nil {
		return Sheet{}, ErrNoClubAccess
	}
	if change && !canManage(role) {
		return Sheet{}, ErrManageForbidden
	}
	exists, err := s.queries.ClubHasScorePart(context.Background(), db.ClubHasScorePartParams{ID: partID, ScoreID: scoreID, ClubID: clubID})
	if err == nil && !exists {
		err = ErrScoreNotFound
	}
	return Sheet{id: partID, partID: partID}, err
}

// Available tells whether this server can read notes at all.
func (s *NoteScoreService) Available() bool { return s.reader != nil }

func (s *NoteScoreService) Get(sheet Sheet) (dto.NoteScoreDto, error) {
	out := dto.NoteScoreDto{Available: s.reader != nil}
	row, err := s.queries.GetNoteScore(context.Background(), sheet.id)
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
func (s *NoteScoreService) Start(sheet Sheet, pages [][]byte) error {
	if s.reader == nil {
		return ErrScoreUnavailable
	}
	if err := checkPages(pages); err != nil {
		return err
	}
	if err := s.markRunning(sheet); err != nil {
		return err
	}
	go s.run(sheet, pages)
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

func (s *NoteScoreService) markRunning(sheet Sheet) error {
	ctx := context.Background()
	rows, err := s.queries.InsertRunningNoteScore(ctx, db.InsertRunningNoteScoreParams{
		ID: sheet.id, NoteID: optional(sheet.noteID), PartID: optional(sheet.partID),
	})
	if err == nil && rows == 0 {
		rows, err = s.queries.RestartNoteScore(ctx, sheet.id)
	}
	if err == nil && rows == 0 {
		return ErrScoreBusy
	}
	return err
}

func optional(id string) sql.NullString { return sql.NullString{String: id, Valid: id != ""} }

func (s *NoteScoreService) run(sheet Sheet, pages [][]byte) {
	s.slot <- struct{}{}
	defer func() { <-s.slot }()

	ctx := context.Background()
	musicXML, code := s.recognize(pages)
	var err error
	if code == "" {
		err = s.queries.FinishNoteScore(ctx, db.FinishNoteScoreParams{MusicXml: db.NewSQLNullString(musicXML), ID: sheet.id})
	}
	if code != "" || err != nil {
		if err != nil {
			log.Errorf("store recognized notes of %q: %v", sheet.id, err)
			code = scoreErrFailed
		}
		if err := s.queries.FailNoteScore(ctx, db.FailNoteScoreParams{ErrorCode: code, ID: sheet.id}); err != nil {
			log.Errorf("store failed recognition of %q: %v", sheet.id, err)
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
func (s *NoteScoreService) Correct(sheet Sheet, musicXML string) error {
	if !isScore(musicXML) {
		return ErrScoreInvalid
	}
	ctx := context.Background()
	row, err := s.queries.GetNoteScore(ctx, sheet.id)
	switch {
	case errors.Is(err, sql.ErrNoRows), err == nil && !row.MusicXml.Valid:
		return ErrScoreNotFound
	case err != nil:
		return err
	case row.Status == "RUNNING":
		return ErrScoreBusy
	}
	return s.queries.CorrectNoteScore(ctx, db.CorrectNoteScoreParams{MusicXml: db.NewSQLNullString(musicXML), ID: sheet.id})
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

func (s *NoteScoreService) Delete(sheet Sheet) error {
	rows, err := s.queries.DeleteNoteScore(context.Background(), sheet.id)
	if err != nil || rows > 0 {
		return err
	}
	if _, err := s.queries.GetNoteScore(context.Background(), sheet.id); err == nil {
		return ErrScoreBusy
	}
	return nil
}
