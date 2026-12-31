package wiring

import (
	"context"
	"database/sql"

	archive "api_go/archive/services"
	"api_go/controllers"
	"api_go/kernel"
	library "api_go/library/services"
	"api_go/sheets/pdf"
	"api_go/sheets/persistence"
	"api_go/sheets/services"
)

// newSheets builds the sheets context. The library uses its pages and tells it in turn
// who owns a piece, so the library is filled in as soon as it is there.
func newSheets(db *sql.DB, outside Outside, owner *sheetLibrary, scores *archive.Scores, log services.Logger) controllers.Sheets {
	notes := services.NewNotes(persistence.NewNotes(db), owner, sheetArchive{scores}, outside.Notes, log)
	if err := notes.Recover(context.Background()); err != nil {
		log.Errorf("reset interrupted recognitions: %v", err)
	}
	return controllers.Sheets{
		Notes:    notes,
		Pages:    services.NewPages(persistence.NewPages(db), pdf.Tool{}),
		Drawings: services.NewDrawings(persistence.NewDrawings(db)),
		Tempos:   services.NewTempos(persistence.NewTempos(db)),
		Views:    services.NewViews(persistence.NewViews(db)),
		Text:     services.NewText(outside.Text, log),
	}
}

type sheetLibrary struct{ library *library.Library }

func (l *sheetLibrary) OwnsNote(ctx context.Context, user kernel.UserID, note kernel.NoteID) (bool, error) {
	return l.library.Owns(ctx, user, note)
}

type sheetArchive struct{ scores *archive.Scores }

func (a sheetArchive) MayReadPart(ctx context.Context, user kernel.UserID, part services.ClubPart) error {
	return a.scores.MayRead(ctx, part.Club, user, part.Score, part.Part)
}

func (a sheetArchive) MayChangePart(ctx context.Context, user kernel.UserID, part services.ClubPart) error {
	return a.scores.MayChange(ctx, part.Club, user, part.Score, part.Part)
}
