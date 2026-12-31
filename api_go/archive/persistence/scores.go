// Package persistence keeps the archive of a club in MySQL.
package persistence

import (
	"context"
	"database/sql"
	"errors"

	"api_go/archive/domain"
	"api_go/archive/persistence/sqlc"
	"api_go/kernel"
	"api_go/platform/mysqltx"
	"api_go/platform/sqlnull"
)

type Scores struct{ db *sql.DB }

var _ domain.Scores = Scores{}

func NewScores(db *sql.DB) Scores { return Scores{db} }

func or(err, missing error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return missing
	}
	return err
}

func changed(rows int64, err, missing error) error {
	if err == nil && rows == 0 {
		return missing
	}
	return err
}

func toScore(row sqlc.ClubScore) domain.Score {
	return domain.Score{
		ID: kernel.ScoreID(row.ID), Club: kernel.ClubID(row.ClubID), Title: row.Title,
		Composer: row.Composer.String, Arranger: row.Arranger.String, CreatedAt: row.CreatedAt,
	}
}

func toPart(row sqlc.ListPartsRow) domain.Part {
	return domain.Part{
		ID: kernel.PartID(row.ID), Score: kernel.ScoreID(row.ScoreID), Name: row.Name,
		Section: kernel.SectionID(row.SectionFk.String), Position: int(row.Position), Size: row.SizeBytes,
	}
}

func (r Scores) Get(ctx context.Context, club kernel.ClubID, id kernel.ScoreID) (domain.Score, error) {
	row, err := sqlc.New(r.db).GetScore(ctx, sqlc.GetScoreParams{ID: string(id), ClubID: string(club)})
	return toScore(row), or(err, domain.ErrScoreNotFound)
}

func (r Scores) List(ctx context.Context, club kernel.ClubID) ([]domain.Score, error) {
	rows, err := sqlc.New(r.db).ListScores(ctx, string(club))
	scores := make([]domain.Score, 0, len(rows))
	for _, row := range rows {
		score := toScore(row.ClubScore)
		score.PartCount = int(row.PartCount)
		scores = append(scores, score)
	}
	return scores, err
}

func (r Scores) Create(ctx context.Context, score domain.Score) error {
	return sqlc.New(r.db).CreateScore(ctx, sqlc.CreateScoreParams{
		ID: string(score.ID), ClubID: string(score.Club), Title: score.Title, Composer: sqlnull.Text(score.Composer), Arranger: sqlnull.Text(score.Arranger),
	})
}

func (r Scores) Change(ctx context.Context, score domain.Score) error {
	return sqlc.New(r.db).UpdateScore(ctx, sqlc.UpdateScoreParams{
		ID: string(score.ID), ClubID: string(score.Club), Title: score.Title, Composer: sqlnull.Text(score.Composer), Arranger: sqlnull.Text(score.Arranger),
	})
}

func (r Scores) Delete(ctx context.Context, club kernel.ClubID, id kernel.ScoreID) error {
	rows, err := sqlc.New(r.db).DeleteScore(ctx, sqlc.DeleteScoreParams{ID: string(id), ClubID: string(club)})
	return changed(rows, err, domain.ErrScoreNotFound)
}

func (r Scores) Parts(ctx context.Context, score kernel.ScoreID) ([]domain.Part, error) {
	rows, err := sqlc.New(r.db).ListParts(ctx, string(score))
	parts := make([]domain.Part, 0, len(rows))
	for _, row := range rows {
		parts = append(parts, toPart(row))
	}
	return parts, err
}

func (r Scores) PartsOf(ctx context.Context, club kernel.ClubID) ([]domain.Part, error) {
	rows, err := sqlc.New(r.db).ListPartsOfClub(ctx, string(club))
	parts := make([]domain.Part, 0, len(rows))
	for _, row := range rows {
		parts = append(parts, toPart(sqlc.ListPartsRow(row)))
	}
	return parts, err
}

func (r Scores) HasPart(ctx context.Context, club kernel.ClubID, score kernel.ScoreID, part kernel.PartID) (bool, error) {
	return sqlc.New(r.db).HasPart(ctx, sqlc.HasPartParams{ID: string(part), ScoreID: string(score), ClubID: string(club)})
}

func (r Scores) Content(ctx context.Context, club kernel.ClubID, part kernel.PartID) ([]byte, error) {
	content, err := sqlc.New(r.db).GetContent(ctx, sqlc.GetContentParams{ID: string(part), ClubID: string(club)})
	return content, or(err, domain.ErrPartNotFound)
}

func (r Scores) AddPart(ctx context.Context, part domain.Part, content []byte) error {
	return mysqltx.Run(ctx, r.db, func(tx *sql.Tx) error {
		queries := sqlc.New(tx)
		if _, err := queries.LockScore(ctx, string(part.Score)); err != nil { // one part after the other
			return or(err, domain.ErrScoreNotFound)
		}
		position, err := queries.NextPosition(ctx, string(part.Score))
		if err != nil {
			return err
		}
		return queries.CreatePart(ctx, sqlc.CreatePartParams{
			ID: string(part.ID), ScoreID: string(part.Score), Name: part.Name, SectionFk: sqlnull.Text(part.Section),
			Position: int32(position), SizeBytes: part.Size, Content: content,
		})
	})
}

func (r Scores) ChangePart(ctx context.Context, part domain.Part) error {
	return sqlc.New(r.db).UpdatePart(ctx, sqlc.UpdatePartParams{
		ID: string(part.ID), ScoreID: string(part.Score), Name: part.Name, SectionFk: sqlnull.Text(part.Section),
	})
}

func (r Scores) DeletePart(ctx context.Context, score kernel.ScoreID, part kernel.PartID) error {
	rows, err := sqlc.New(r.db).DeletePart(ctx, sqlc.DeletePartParams{ID: string(part), ScoreID: string(score)})
	return changed(rows, err, domain.ErrPartNotFound)
}

func (r Scores) Choices(ctx context.Context, club kernel.ClubID, user kernel.UserID) (map[kernel.ScoreID]kernel.PartID, error) {
	rows, err := sqlc.New(r.db).ListChoices(ctx, sqlc.ListChoicesParams{UserID: string(user), ClubID: string(club)})
	choices := make(map[kernel.ScoreID]kernel.PartID, len(rows))
	for _, row := range rows {
		choices[kernel.ScoreID(row.ScoreID)] = kernel.PartID(row.PartID)
	}
	return choices, err
}

func (r Scores) Choose(ctx context.Context, user kernel.UserID, score kernel.ScoreID, part kernel.PartID) error {
	return sqlc.New(r.db).Choose(ctx, sqlc.ChooseParams{ScoreID: string(score), UserID: string(user), PartID: string(part)})
}
