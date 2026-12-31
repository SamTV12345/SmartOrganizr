package wiring

import (
	"context"
	"database/sql"

	"api_go/archive/persistence"
	"api_go/archive/services"
	"api_go/controllers"
	"api_go/kernel"
)

// newArchive builds the archive context.
func newArchive(db *sql.DB, clubs controllers.Clubs) *services.Scores {
	return services.NewScores(persistence.NewScores(db), archiveClubs{clubs})
}

type archiveClubs struct{ clubs controllers.Clubs }

func (a archiveClubs) Section(ctx context.Context, club kernel.ClubID, user kernel.UserID) (kernel.SectionID, error) {
	membership, err := a.clubs.Members.Membership(ctx, club, user)
	return membership.Section, err
}

func (a archiveClubs) Manager(ctx context.Context, club kernel.ClubID, user kernel.UserID) error {
	_, err := a.clubs.Members.Manager(ctx, club, user)
	return err
}

func (a archiveClubs) Sections(ctx context.Context, club kernel.ClubID) (map[kernel.SectionID]string, error) {
	sections, err := a.clubs.Sections.All(ctx, club)
	names := make(map[kernel.SectionID]string, len(sections))
	for _, section := range sections {
		names[section.ID] = section.Name
	}
	return names, err
}
