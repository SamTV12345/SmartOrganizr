// Package wiring puts the contexts together: it is the only place that knows all of them.
// What one context needs from another is adapted here, so that they do not know each other.
package wiring

import (
	"context"
	"database/sql"
	"errors"

	"api_go/controllers"
	"api_go/kernel"
	"api_go/platform/fault"
	"api_go/service"
	"api_go/sheets/domain"
	"api_go/sheets/pdf"
	"api_go/sheets/persistence"
	"api_go/sheets/recognition"
	"api_go/sheets/services"

	"go.uber.org/zap"
)

// Readers read photos. Either is nil if this server has no networks for it.
type Readers struct {
	Notes domain.NoteReader
	Text  domain.TextReader
}

// NewReaders loads the networks in a directory.
func NewReaders(models string, log *zap.SugaredLogger) Readers {
	readers := Readers{Notes: recognition.NewNoteReader(models), Text: recognition.NewTextReader(models)}
	if readers.Notes != nil && recognition.Slow() {
		log.Warn("reading sheet music takes ten times as long as it could: this CPU or virtual machine has no AVX2 and FMA (Proxmox: CPU type \"host\")")
	}
	return readers
}

// Sheets builds the sheets context.
func Sheets(db *sql.DB, readers Readers, library service.NoteService, archive service.ClubScoreService, log services.Logger) controllers.Sheets {
	notes := services.NewNotes(persistence.NewNotes(db), sheetLibrary{library}, sheetArchive{archive}, readers.Notes, log)
	if err := notes.Recover(context.Background()); err != nil {
		log.Errorf("reset interrupted recognitions: %v", err)
	}
	return controllers.Sheets{
		Notes:    notes,
		Pages:    services.NewPages(persistence.NewPages(db), pdf.Tool{}),
		Drawings: services.NewDrawings(persistence.NewDrawings(db)),
		Tempos:   services.NewTempos(persistence.NewTempos(db)),
		Text:     services.NewText(readers.Text, log),
		Library:  library,
	}
}

type sheetLibrary struct{ notes service.NoteService }

func (l sheetLibrary) OwnsNote(ctx context.Context, user kernel.UserID, note kernel.NoteID) (bool, error) {
	return l.notes.OwnsNote(ctx, string(user), string(note))
}

type sheetArchive struct{ scores service.ClubScoreService }

func (a sheetArchive) MayReadPart(ctx context.Context, user kernel.UserID, part services.ClubPart) error {
	_, err := a.part(ctx, user, part)
	return err
}

func (a sheetArchive) MayChangePart(ctx context.Context, user kernel.UserID, part services.ClubPart) error {
	manages, err := a.part(ctx, user, part)
	// Who may not manage the club is told so, whether the part exists or not.
	if !manages && (err == nil || errors.Is(err, domain.ErrSheetNotFound)) {
		return errNoManager
	}
	return err
}

var (
	errNoAccess  = fault.New(fault.Forbidden, service.ErrNoClubAccess.Error())
	errNoManager = fault.New(fault.Forbidden, service.ErrManageForbidden.Error())
)

func (a sheetArchive) part(ctx context.Context, user kernel.UserID, part services.ClubPart) (manages bool, err error) {
	exists, manages, err := a.scores.PartAccess(ctx, string(part.Club), string(user), string(part.Score), string(part.Part))
	switch {
	case errors.Is(err, service.ErrNoClubAccess):
		return false, errNoAccess
	case err != nil:
		return false, err
	case !exists:
		return manages, domain.ErrSheetNotFound
	}
	return manages, nil
}
