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

type Members struct{ db *sql.DB }

var _ domain.Memberships = Members{}

func NewMembers(db *sql.DB) Members { return Members{db} }

func toMembership(row sqlc.ClubParticipant, section sql.NullString) domain.Membership {
	return domain.Membership{
		User: kernel.UserID(row.UserID), Role: domain.Role(row.Role), Authorized: row.Authorized,
		Section: kernel.SectionID(row.SectionFk.String), SectionName: section.String, LeadsSection: row.SectionLeader,
	}
}

func (r Members) Get(ctx context.Context, club kernel.ClubID, user kernel.UserID) (domain.Membership, error) {
	row, err := sqlc.New(r.db).GetMember(ctx, sqlc.GetMemberParams{ClubID: string(club), UserID: string(user)})
	return toMembership(row.ClubParticipant, row.SectionName), or(err, domain.ErrMemberNotFound)
}

func (r Members) Of(ctx context.Context, user kernel.UserID) (map[kernel.ClubID]domain.Membership, error) {
	rows, err := sqlc.New(r.db).ListMembershipsOf(ctx, string(user))
	memberships := make(map[kernel.ClubID]domain.Membership, len(rows))
	for _, row := range rows {
		memberships[kernel.ClubID(row.ClubParticipant.ClubID)] = toMembership(row.ClubParticipant, row.SectionName)
	}
	return memberships, err
}

func (r Members) List(ctx context.Context, club kernel.ClubID) ([]domain.Membership, error) {
	rows, err := sqlc.New(r.db).ListMembers(ctx, string(club))
	memberships := make([]domain.Membership, 0, len(rows))
	for _, row := range rows {
		memberships = append(memberships, toMembership(row.ClubParticipant, row.SectionName))
	}
	return memberships, err
}

func addMember(ctx context.Context, queries *sqlc.Queries, club kernel.ClubID, user kernel.UserID, role domain.Role) error {
	return queries.AddMember(ctx, sqlc.AddMemberParams{ClubID: string(club), UserID: string(user), Role: sqlc.ClubParticipantRole(role)})
}

func (r Members) Add(ctx context.Context, club kernel.ClubID, user kernel.UserID, role domain.Role) error {
	return addMember(ctx, sqlc.New(r.db), club, user, role)
}

// lock returns a member and how many leaders the club has, which stays so until the end of
// the transaction.
func lock(ctx context.Context, queries *sqlc.Queries, club kernel.ClubID, user kernel.UserID) (member domain.Membership, leaders int, err error) {
	rows, err := queries.LockMembers(ctx, string(club))
	if err != nil {
		return member, 0, err
	}
	for _, row := range rows {
		if domain.Role(row.Role) == domain.Leader {
			leaders++
		}
		if row.UserID == string(user) {
			member = toMembership(row, sql.NullString{})
		}
	}
	if member.User == "" {
		return member, leaders, domain.ErrMemberNotFound
	}
	return member, leaders, nil
}

func (r Members) Change(ctx context.Context, club kernel.ClubID, user kernel.UserID, change func(domain.Membership, int) (domain.Membership, error)) error {
	return mysqltx.Run(ctx, r.db, func(tx *sql.Tx) error {
		queries := sqlc.New(tx)
		member, leaders, err := lock(ctx, queries, club, user)
		if err != nil {
			return err
		}
		if member, err = change(member, leaders); err != nil {
			return err
		}
		return queries.UpdateMember(ctx, sqlc.UpdateMemberParams{
			ClubID: string(club), UserID: string(user), Role: sqlc.ClubParticipantRole(member.Role), Authorized: member.Authorized,
			SectionFk: sqlnull.Text(member.Section), SectionLeader: member.LeadsSection,
		})
	})
}

func (r Members) Remove(ctx context.Context, club kernel.ClubID, user kernel.UserID, may func(domain.Membership, int) error) error {
	return mysqltx.Run(ctx, r.db, func(tx *sql.Tx) error {
		queries := sqlc.New(tx)
		member, leaders, err := lock(ctx, queries, club, user)
		if err != nil {
			return err
		}
		if err := may(member, leaders); err != nil {
			return err
		}
		return queries.DeleteMember(ctx, sqlc.DeleteMemberParams{ClubID: string(club), UserID: string(user)})
	})
}
