package persistence

import (
	"context"
	"database/sql"
	"errors"

	"api_go/kernel"
	"api_go/library/domain"
	"api_go/library/persistence/sqlc"
	"api_go/platform/mysqltx"
	"api_go/platform/sqlnull"
)

type Inventory struct{ db *sql.DB }

var _ domain.Inventory = Inventory{}

func NewInventory(db *sql.DB) Inventory { return Inventory{db} }

func (r Inventory) withSightings(ctx context.Context, rows ...sqlc.GetSweepRow) ([]domain.Sweep, error) {
	sweeps, ids, index := make([]domain.Sweep, len(rows)), make([]string, len(rows)), map[string]int{}
	for i, row := range rows {
		ids[i], index[row.ID] = row.ID, i
		sweeps[i] = domain.Sweep{
			ID: row.ID, Owner: kernel.UserID(row.UserFk), Folder: kernel.FolderID(row.FolderFk), FolderName: row.FolderName.String,
			CompletedAt: sqlnull.TimePtr(row.CompletedAt),
		}
	}
	if len(rows) == 0 {
		return sweeps, nil
	}
	sightings, err := sqlc.New(r.db).ListSightings(ctx, ids)
	for _, row := range sightings {
		sighting := domain.Sighting{Note: kernel.NoteID(row.NoteFk), Via: domain.Via(row.MatchedVia), Incomplete: row.Incomplete}
		if row.Confidence.Valid {
			confidence := int(row.Confidence.Int16)
			sighting.Confidence = &confidence
		}
		sweep := &sweeps[index[row.SweepFk]]
		sweep.Sightings = append(sweep.Sightings, sighting)
	}
	return sweeps, err
}

func (r Inventory) Sweep(ctx context.Context, owner kernel.UserID, id string) (domain.Sweep, error) {
	row, err := sqlc.New(r.db).GetSweep(ctx, sqlc.GetSweepParams{ID: id, UserFk: string(owner)})
	if err != nil {
		return domain.Sweep{}, or(err, domain.ErrNotFound)
	}
	sweeps, err := r.withSightings(ctx, row)
	return sweeps[0], err
}

func (r Inventory) Completed(ctx context.Context, owner kernel.UserID) ([]domain.Sweep, error) {
	found, err := sqlc.New(r.db).ListCompletedSweeps(ctx, string(owner))
	if err != nil {
		return nil, err
	}
	rows := make([]sqlc.GetSweepRow, len(found))
	for i, row := range found {
		rows[i] = sqlc.GetSweepRow(row)
	}
	return r.withSightings(ctx, rows...)
}

func (r Inventory) Start(ctx context.Context, sweep domain.Sweep) error {
	return sqlc.New(r.db).CreateSweep(ctx, sqlc.CreateSweepParams{ID: sweep.ID, FolderFk: string(sweep.Folder), UserFk: string(sweep.Owner)})
}

func (r Inventory) Sight(ctx context.Context, sweep domain.Sweep, sighting domain.Sighting) (bool, int, error) {
	number, err := r.Number(ctx, sweep.Owner, sighting.Note)
	if err != nil {
		return false, 0, err
	}
	confidence := sql.NullInt16{}
	if sighting.Confidence != nil {
		confidence = sql.NullInt16{Int16: int16(*sighting.Confidence), Valid: true}
	}
	rows, err := sqlc.New(r.db).CreateSighting(ctx, sqlc.CreateSightingParams{
		SweepFk: sweep.ID, NoteFk: string(sighting.Note), MatchedVia: sqlc.InventorySightingMatchedVia(sighting.Via),
		Confidence: confidence, Incomplete: sighting.Incomplete,
	})
	return rows > 0, number, err
}

func (r Inventory) Complete(ctx context.Context, sweep domain.Sweep) error {
	return sqlc.New(r.db).CompleteSweep(ctx, sweep.ID)
}

func (r Inventory) Cancel(ctx context.Context, sweep domain.Sweep) error {
	rows, err := sqlc.New(r.db).CancelSweep(ctx, sqlc.CancelSweepParams{ID: sweep.ID, UserFk: string(sweep.Owner)})
	if err == nil && rows == 0 {
		return domain.ErrSweepCompleted // meanwhile
	}
	return err
}

func (r Inventory) LastSeen(ctx context.Context, notes []kernel.NoteID) (map[kernel.NoteID]domain.LastSeen, error) {
	rows, err := sqlc.New(r.db).ListLastSeen(ctx, sqlnull.Strings(notes))
	seen := make(map[kernel.NoteID]domain.LastSeen, len(notes))
	for _, row := range rows { // newest first
		id := kernel.NoteID(row.NoteFk)
		if _, known := seen[id]; !known {
			seen[id] = domain.LastSeen{At: row.CompletedAt.Time, Folder: kernel.FolderID(row.FolderFk), FolderName: row.FolderName.String}
		}
	}
	return seen, err
}

const attempts = 5

// Number tries again if somebody else takes the same number at this moment, which the
// unique key does not allow.
func (r Inventory) Number(ctx context.Context, owner kernel.UserID, note kernel.NoteID) (number int, err error) {
	queries := sqlc.New(r.db)
	for range attempts {
		stored, err := queries.GetNumber(ctx, sqlc.GetNumberParams{ID: string(note), UserIDFk: sqlnull.Text(owner)})
		if err != nil {
			return 0, or(err, domain.ErrNotFound)
		}
		if stored.Valid {
			return int(stored.Int32), nil
		}
		err = queries.GiveNumber(ctx, sqlc.GiveNumberParams{Owner: sqlnull.Text(owner), ID: string(note)})
		if err != nil && !mysqltx.IsDuplicate(err) && !mysqltx.IsDeadlock(err) {
			return 0, err
		}
	}
	return 0, errors.New("could not assign an inventory number")
}

func (r Inventory) ByNumber(ctx context.Context, owner kernel.UserID, number int) (kernel.NoteID, error) {
	id, err := sqlc.New(r.db).GetNoteByNumber(ctx, sqlc.GetNoteByNumberParams{UserIDFk: sqlnull.Text(owner), InventoryNo: sqlnull.Int(&number)})
	return kernel.NoteID(id), or(err, domain.ErrNotFound)
}

func (r Inventory) Tag(ctx context.Context, owner kernel.UserID, folder kernel.FolderID, tag string) error {
	return mysqltx.Run(ctx, r.db, func(tx *sql.Tx) error {
		queries := sqlc.New(tx)
		if err := queries.DeleteTag(ctx, string(folder)); err != nil {
			return err
		}
		return queries.CreateTag(ctx, sqlc.CreateTagParams{TagID: tag, FolderFk: string(folder), UserFk: string(owner)})
	})
}

func (r Inventory) ByTag(ctx context.Context, owner kernel.UserID, tag string) (kernel.FolderID, error) {
	folder, err := sqlc.New(r.db).GetTag(ctx, sqlc.GetTagParams{TagID: tag, UserFk: string(owner)})
	return kernel.FolderID(folder), or(err, domain.ErrNotFound)
}
