package persistence

import (
	"context"
	"database/sql"

	"api_go/kernel"
	"api_go/platform/mysqltx"
	"api_go/platform/sqlnull"
	"api_go/schedule/domain"
	"api_go/schedule/persistence/sqlc"
)

type Programs struct{ db *sql.DB }

var _ domain.Programs = Programs{}

func NewPrograms(db *sql.DB) Programs { return Programs{db} }

func (r Programs) Get(ctx context.Context, event kernel.EventID) ([]domain.Entry, error) {
	rows, err := sqlc.New(r.db).ListProgram(ctx, string(event))
	program := make([]domain.Entry, 0, len(rows))
	for _, row := range rows {
		program = append(program, domain.Entry{
			ID: row.ID, Title: row.Title, Note: kernel.NoteID(row.NoteID.String), Score: kernel.ScoreID(row.ScoreID.String),
			Position: int(row.Position), Minutes: sqlnull.IntPtr(row.DurationMinutes), Text: sqlnull.TextPtr(row.NoteText),
		})
	}
	return program, err
}

func (r Programs) Replace(ctx context.Context, event kernel.EventID, program []domain.Entry) error {
	return mysqltx.Run(ctx, r.db, func(tx *sql.Tx) error {
		queries := sqlc.New(tx)
		if _, err := queries.LockEvent(ctx, string(event)); err != nil {
			return or(err, domain.ErrEventNotFound)
		}
		if err := queries.DeleteProgram(ctx, string(event)); err != nil {
			return err
		}
		for _, entry := range program {
			if err := queries.CreateEntry(ctx, sqlc.CreateEntryParams{
				ID: entry.ID, EventID: string(event), NoteID: sqlnull.Text(entry.Note), Title: entry.Title, Position: int32(entry.Position),
				DurationMinutes: sqlnull.Int(entry.Minutes), NoteText: sqlnull.TextOf(entry.Text), ScoreID: sqlnull.Text(entry.Score),
			}); err != nil {
				return err
			}
		}
		return nil
	})
}

type Hints struct{ db *sql.DB }

var _ domain.Hints = Hints{}

func NewHints(db *sql.DB) Hints { return Hints{db} }

func hints(ctx context.Context, queries *sqlc.Queries, event kernel.EventID, reader kernel.UserID) ([]domain.Hint, error) {
	rows, err := queries.ListHints(ctx, sqlc.ListHintsParams{EventID: string(event), Reader: string(reader)})
	hints := make([]domain.Hint, 0, len(rows))
	for _, row := range rows {
		hint := row.ClubRehearsalHint
		hints = append(hints, domain.Hint{
			ID: hint.ID, Event: event, Score: kernel.ScoreID(hint.ScoreID.String), Title: hint.Title, Section: kernel.SectionID(hint.SectionFk.String),
			BarFrom: sqlnull.IntPtr(hint.BarFrom), BarTo: sqlnull.IntPtr(hint.BarTo), Text: hint.HintText, Position: int(hint.Position), Practiced: row.Practiced,
		})
	}
	return hints, err
}

func (r Hints) List(ctx context.Context, event kernel.EventID, reader kernel.UserID) ([]domain.Hint, error) {
	return hints(ctx, sqlc.New(r.db), event, reader)
}

func (r Hints) Append(ctx context.Context, hint domain.Hint) error {
	return mysqltx.Run(ctx, r.db, func(tx *sql.Tx) error {
		queries := sqlc.New(tx)
		if _, err := queries.LockEvent(ctx, string(hint.Event)); err != nil { // one hint after the other
			return or(err, domain.ErrEventNotFound)
		}
		position, err := queries.NextHintPosition(ctx, string(hint.Event))
		if err != nil {
			return err
		}
		return queries.CreateHint(ctx, sqlc.CreateHintParams{
			ID: hint.ID, EventID: string(hint.Event), ScoreID: sqlnull.Text(hint.Score), Title: hint.Title, SectionFk: sqlnull.Text(hint.Section),
			BarFrom: sqlnull.Int(hint.BarFrom), BarTo: sqlnull.Int(hint.BarTo), HintText: hint.Text, Position: int32(position),
		})
	})
}

func (r Hints) Change(ctx context.Context, hint domain.Hint) error {
	return sqlc.New(r.db).UpdateHint(ctx, sqlc.UpdateHintParams{
		ID: hint.ID, EventID: string(hint.Event), ScoreID: sqlnull.Text(hint.Score), Title: hint.Title, SectionFk: sqlnull.Text(hint.Section),
		BarFrom: sqlnull.Int(hint.BarFrom), BarTo: sqlnull.Int(hint.BarTo), HintText: hint.Text,
	})
}

func (r Hints) Sort(ctx context.Context, event kernel.EventID, ids []string, check func([]domain.Hint, []string) error) error {
	return mysqltx.Run(ctx, r.db, func(tx *sql.Tx) error {
		queries := sqlc.New(tx)
		if _, err := queries.LockEvent(ctx, string(event)); err != nil {
			return or(err, domain.ErrEventNotFound)
		}
		present, err := hints(ctx, queries, event, "")
		if err != nil {
			return err
		}
		if err := check(present, ids); err != nil {
			return err
		}
		for i, id := range ids {
			if err := queries.MoveHint(ctx, sqlc.MoveHintParams{ID: id, EventID: string(event), Position: int32(i)}); err != nil {
				return err
			}
		}
		return nil
	})
}

func (r Hints) Delete(ctx context.Context, event kernel.EventID, id string) error {
	rows, err := sqlc.New(r.db).DeleteHint(ctx, sqlc.DeleteHintParams{ID: id, EventID: string(event)})
	return changed(rows, err, domain.ErrHintNotFound)
}

func (r Hints) Exists(ctx context.Context, event kernel.EventID, id string) error {
	_, err := sqlc.New(r.db).GetHint(ctx, sqlc.GetHintParams{ID: id, EventID: string(event)})
	return or(err, domain.ErrHintNotFound)
}

func (r Hints) SetPracticed(ctx context.Context, id string, user kernel.UserID, practiced bool) error {
	if practiced {
		return sqlc.New(r.db).MarkPracticed(ctx, sqlc.MarkPracticedParams{HintID: id, UserID: string(user)})
	}
	return sqlc.New(r.db).UnmarkPracticed(ctx, sqlc.UnmarkPracticedParams{HintID: id, UserID: string(user)})
}
