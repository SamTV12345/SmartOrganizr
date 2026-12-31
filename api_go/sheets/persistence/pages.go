package persistence

import (
	"context"
	"database/sql"
	"errors"

	"api_go/kernel"
	"api_go/platform/mysqltx"
	"api_go/sheets/domain"
	"api_go/sheets/persistence/sqlc"
)

type Pages struct{ db *sql.DB }

var _ domain.PageStore = Pages{}

func NewPages(db *sql.DB) Pages { return Pages{db} }

func (r Pages) Load(ctx context.Context, owner kernel.UserID, note kernel.NoteID) ([]byte, error) {
	stored, err := sqlc.New(r.db).GetPages(ctx, sqlc.GetPagesParams{ID: string(note), UserIDFk: text(string(owner))})
	return []byte(stored.String), found(err)
}

func (r Pages) Change(ctx context.Context, owner kernel.UserID, note kernel.NoteID, change func([]byte) (domain.Pages, *domain.Order, error)) error {
	return mysqltx.Run(ctx, r.db, func(tx *sql.Tx) error {
		queries := sqlc.New(tx)
		stored, err := queries.LockPages(ctx, sqlc.LockPagesParams{ID: string(note), UserIDFk: text(string(owner))})
		if err != nil {
			return found(err)
		}
		pages, order, err := change([]byte(stored.String))
		if err != nil {
			return err
		}
		if err := store(ctx, queries, note, pages); err != nil || order == nil {
			return err
		}
		return moveDrawings(ctx, queries, owner, domain.KeyOfNote(note), *order)
	})
}

func found(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ErrSheetNotFound
	}
	return err
}

func store(ctx context.Context, queries *sqlc.Queries, note kernel.NoteID, pages domain.Pages) error {
	if len(pages.PDF) == 0 {
		return queries.RemovePages(ctx, string(note)) // the paper still has as many pages
	}
	return queries.StorePages(ctx, sqlc.StorePagesParams{
		ID: string(note), PdfContent: text(string(pages.PDF)), NumberOfPages: sql.NullInt32{Int32: int32(pages.Count), Valid: true},
	})
}

func moveDrawings(ctx context.Context, queries *sqlc.Queries, owner kernel.UserID, key domain.Key, order domain.Order) error {
	drawn, err := queries.ListDrawings(ctx, sqlc.ListDrawingsParams{UserID: string(owner), PdfKey: key.String()})
	if err != nil || len(drawn) == 0 {
		return err
	}
	if err := queries.DeleteDrawings(ctx, sqlc.DeleteDrawingsParams{UserID: string(owner), PdfKey: key.String()}); err != nil {
		return err
	}
	byPage := make(map[int]string, len(drawn))
	for _, drawing := range drawn {
		byPage[int(drawing.Page)] = drawing.Data
	}
	for i, page := range order {
		data, ok := byPage[page]
		if !ok {
			continue
		}
		if err := queries.UpsertDrawing(ctx, sqlc.UpsertDrawingParams{UserID: string(owner), PdfKey: key.String(), Page: int32(i + 1), Data: data}); err != nil {
			return err
		}
	}
	return nil
}
