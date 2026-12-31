package persistence

import (
	"context"
	"database/sql"

	"api_go/clubs/domain"
	"api_go/clubs/persistence/sqlc"
	"api_go/kernel"
	"api_go/platform/mysqltx"
	"api_go/platform/sqlnull"
)

type Sections struct{ queries *sqlc.Queries }

var _ domain.Sections = Sections{}

func NewSections(db *sql.DB) Sections { return Sections{sqlc.New(db)} }

func (r Sections) Get(ctx context.Context, club kernel.ClubID, id kernel.SectionID) (domain.Section, error) {
	row, err := r.queries.GetSection(ctx, sqlc.GetSectionParams{ID: string(id), ClubID: string(club)})
	return domain.Section{ID: kernel.SectionID(row.ID), Name: row.Name, MinLineup: sqlnull.IntPtr(row.MinLineup)}, or(err, domain.ErrSectionNotFound)
}

func (r Sections) List(ctx context.Context, club kernel.ClubID) ([]domain.Section, error) {
	rows, err := r.queries.ListSections(ctx, string(club))
	sections := make([]domain.Section, 0, len(rows))
	for _, row := range rows {
		sections = append(sections, domain.Section{
			ID: kernel.SectionID(row.ID), Name: row.Name, Members: int(row.MemberCount), MinLineup: sqlnull.IntPtr(row.MinLineup),
		})
	}
	return sections, err
}

func unique(err error) error {
	if mysqltx.IsDuplicate(err) {
		return domain.ErrSectionNameTaken
	}
	return err
}

func (r Sections) Create(ctx context.Context, club kernel.ClubID, id kernel.SectionID, name string) error {
	return unique(r.queries.CreateSection(ctx, sqlc.CreateSectionParams{ID: string(id), ClubID: string(club), Name: name}))
}

func (r Sections) Rename(ctx context.Context, club kernel.ClubID, id kernel.SectionID, name string) error {
	return unique(r.queries.RenameSection(ctx, sqlc.RenameSectionParams{ID: string(id), ClubID: string(club), Name: name}))
}

func (r Sections) SetMinLineup(ctx context.Context, club kernel.ClubID, id kernel.SectionID, players *int) error {
	return r.queries.SetMinLineup(ctx, sqlc.SetMinLineupParams{ID: string(id), ClubID: string(club), MinLineup: sqlnull.Int(players)})
}

func (r Sections) Delete(ctx context.Context, club kernel.ClubID, id kernel.SectionID) error {
	return r.queries.DeleteSection(ctx, sqlc.DeleteSectionParams{ID: string(id), ClubID: string(club)})
}
