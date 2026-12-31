// Package persistence keeps sheet music in MySQL.
package persistence

import (
	"context"
	"database/sql"
	"errors"

	"api_go/kernel"
	"api_go/sheets/domain"
	"api_go/sheets/persistence/sqlc"
)

type Notes struct{ queries *sqlc.Queries }

var _ domain.NotesRepository = Notes{}

func NewNotes(db *sql.DB) Notes { return Notes{sqlc.New(db)} }

func text(value string) sql.NullString { return sql.NullString{String: value, Valid: value != ""} }

func (r Notes) Get(ctx context.Context, sheet domain.Sheet) (domain.Notes, error) {
	row, err := r.queries.GetNotes(ctx, sheet.ID())
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Notes{}, nil
	}
	return domain.Notes{
		Status: domain.Status(row.Status), Failure: domain.Failure(row.ErrorCode),
		MusicXML: domain.MusicXML(row.MusicXml.String), ChangedAt: row.UpdatedAt,
	}, err
}

func (r Notes) StatusOf(ctx context.Context, parts []kernel.PartID) (map[kernel.PartID]domain.PartNotes, error) {
	ids := make([]sql.NullString, 0, len(parts))
	for _, part := range parts {
		ids = append(ids, text(string(part)))
	}
	rows, err := r.queries.ListPartNotes(ctx, ids)
	if err != nil {
		return nil, err
	}
	result := make(map[kernel.PartID]domain.PartNotes, len(rows))
	for _, row := range rows {
		result[kernel.PartID(row.PartID.String)] = domain.PartNotes{Status: domain.Status(row.Status), HasNotes: row.HasNotes}
	}
	return result, nil
}

func (r Notes) Begin(ctx context.Context, sheet domain.Sheet) (bool, error) {
	rows, err := r.queries.InsertReading(ctx, sqlc.InsertReadingParams{ID: sheet.ID(), NoteID: text(string(sheet.Note())), PartID: text(string(sheet.Part()))})
	if err == nil && rows == 0 { // it was read before
		rows, err = r.queries.RestartReading(ctx, sheet.ID())
	}
	return rows > 0, err
}

func (r Notes) Finish(ctx context.Context, sheet domain.Sheet, notes domain.MusicXML) error {
	return r.queries.FinishReading(ctx, sqlc.FinishReadingParams{ID: sheet.ID(), MusicXml: text(string(notes))})
}

func (r Notes) Fail(ctx context.Context, sheet domain.Sheet, why domain.Failure) error {
	return r.queries.FailReading(ctx, sqlc.FailReadingParams{ID: sheet.ID(), ErrorCode: string(why)})
}

func (r Notes) Correct(ctx context.Context, sheet domain.Sheet, notes domain.MusicXML) error {
	return r.queries.CorrectNotes(ctx, sqlc.CorrectNotesParams{ID: sheet.ID(), MusicXml: text(string(notes))})
}

func (r Notes) Remove(ctx context.Context, sheet domain.Sheet) (bool, error) {
	rows, err := r.queries.DeleteNotes(ctx, sheet.ID())
	if err != nil || rows > 0 {
		return err == nil, err
	}
	// Nothing was removed: either there was nothing, or it is being read.
	remains, err := r.queries.HasNotes(ctx, sheet.ID())
	return !remains, err
}

func (r Notes) FailInterrupted(ctx context.Context) error {
	return r.queries.FailInterruptedReadings(ctx)
}
