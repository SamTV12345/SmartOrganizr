package persistence

import (
	"context"
	"database/sql"
	"errors"

	"api_go/kernel"
	"api_go/sheets/domain"
	"api_go/sheets/persistence/sqlc"
)

type Drawings struct{ queries *sqlc.Queries }

var _ domain.DrawingRepository = Drawings{}

func NewDrawings(db *sql.DB) Drawings { return Drawings{sqlc.New(db)} }

func (r Drawings) List(ctx context.Context, player kernel.UserID, key domain.Key) ([]domain.Drawing, error) {
	rows, err := r.queries.ListDrawings(ctx, sqlc.ListDrawingsParams{UserID: string(player), PdfKey: key.String()})
	if err != nil {
		return nil, err
	}
	drawings := make([]domain.Drawing, 0, len(rows))
	for _, row := range rows {
		drawings = append(drawings, domain.Drawing{Page: int(row.Page), Data: row.Data, ChangedAt: row.UpdatedAt})
	}
	return drawings, nil
}

func (r Drawings) Count(ctx context.Context, player kernel.UserID) (int, error) {
	count, err := r.queries.CountDrawings(ctx, string(player))
	return int(count), err
}

func (r Drawings) Save(ctx context.Context, player kernel.UserID, key domain.Key, drawing domain.Drawing) error {
	return r.queries.UpsertDrawing(ctx, sqlc.UpsertDrawingParams{UserID: string(player), PdfKey: key.String(), Page: int32(drawing.Page), Data: drawing.Data})
}

func (r Drawings) Remove(ctx context.Context, player kernel.UserID, key domain.Key, page int) error {
	return r.queries.DeleteDrawing(ctx, sqlc.DeleteDrawingParams{UserID: string(player), PdfKey: key.String(), Page: int32(page)})
}

type Tempos struct{ queries *sqlc.Queries }

var _ domain.TempoRepository = Tempos{}

func NewTempos(db *sql.DB) Tempos { return Tempos{sqlc.New(db)} }

func (r Tempos) Get(ctx context.Context, player kernel.UserID, key domain.Key) (domain.Tempo, bool, error) {
	row, err := r.queries.GetTempo(ctx, sqlc.GetTempoParams{UserID: string(player), PdfKey: key.String()})
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Tempo{}, false, nil
	}
	return domain.Tempo{Bpm: int(row.Bpm), BeatsPerBar: int(row.BeatsPerBar)}, err == nil, err
}

func (r Tempos) Count(ctx context.Context, player kernel.UserID) (int, error) {
	count, err := r.queries.CountTempos(ctx, string(player))
	return int(count), err
}

func (r Tempos) Save(ctx context.Context, player kernel.UserID, key domain.Key, tempo domain.Tempo) error {
	return r.queries.UpsertTempo(ctx, sqlc.UpsertTempoParams{UserID: string(player), PdfKey: key.String(), Bpm: int32(tempo.Bpm), BeatsPerBar: int32(tempo.BeatsPerBar)})
}

type Views struct{ queries *sqlc.Queries }

var _ domain.ViewRepository = Views{}

func NewViews(db *sql.DB) Views { return Views{sqlc.New(db)} }

func (r Views) Get(ctx context.Context, player kernel.UserID, key domain.Key) (domain.View, bool, error) {
	row, err := r.queries.GetView(ctx, sqlc.GetViewParams{UserID: string(player), PdfKey: key.String()})
	if errors.Is(err, sql.ErrNoRows) {
		return domain.View{}, false, nil
	}
	return domain.View{
		WrittenFor: domain.Instrument(row.WrittenFor), PlayedOn: domain.Instrument(row.PlayedOn), Octaves: int(row.Octaves), ReadNotes: row.ReadNotes,
	}, err == nil, err
}

func (r Views) Count(ctx context.Context, player kernel.UserID) (int, error) {
	count, err := r.queries.CountViews(ctx, string(player))
	return int(count), err
}

func (r Views) Save(ctx context.Context, player kernel.UserID, key domain.Key, view domain.View) error {
	return r.queries.UpsertView(ctx, sqlc.UpsertViewParams{
		UserID: string(player), PdfKey: key.String(), WrittenFor: string(view.WrittenFor), PlayedOn: string(view.PlayedOn), Octaves: int32(view.Octaves), ReadNotes: view.ReadNotes,
	})
}
