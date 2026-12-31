// Package persistence keeps clubs in MySQL.
package persistence

import (
	"context"
	"database/sql"
	"errors"

	"api_go/clubs/domain"
	"api_go/clubs/persistence/sqlc"
	"api_go/kernel"
	"api_go/platform/mysqltx"

	"github.com/google/uuid"
)

// or replaces "no row" by what that means here.
func or(err, missing error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return missing
	}
	return err
}

// changed reports missing if a statement hit nothing.
func changed(rows int64, err, missing error) error {
	if err == nil && rows == 0 {
		return missing
	}
	return err
}

type Clubs struct{ db *sql.DB }

var _ domain.Clubs = Clubs{}

func NewClubs(db *sql.DB) Clubs { return Clubs{db} }

func toClub(club sqlc.Club, address sqlc.Address) domain.Club {
	return domain.Club{
		ID: kernel.ClubID(club.ID), Name: club.Name, Type: club.ClubType,
		Address: domain.Address{
			Street: address.Street, HouseNumber: address.HouseNumber, Location: address.Location,
			PostalCode: address.PostalCode, Country: address.Country,
		},
		DatesVisibleForAll: club.DatesVisibleForAllMembers, MembersCanSendMessages: club.MembersCanSendMessages,
		FeedbackVisibility: club.FeedbackVisibility, ReasonVisibility: club.ReasonVisibility, ConfirmedRepresentative: club.ConfirmedRepresentative,
	}
}

func (r Clubs) Get(ctx context.Context, id kernel.ClubID) (domain.Club, error) {
	row, err := sqlc.New(r.db).GetClub(ctx, string(id))
	return toClub(row.Club, row.Address), or(err, domain.ErrClubNotFound)
}

func (r Clubs) OfMember(ctx context.Context, user kernel.UserID) ([]domain.Club, error) {
	rows, err := sqlc.New(r.db).ListClubsOfMember(ctx, string(user))
	clubs := make([]domain.Club, 0, len(rows))
	for _, row := range rows {
		clubs = append(clubs, toClub(row.Club, row.Address))
	}
	return clubs, err
}

func (r Clubs) Create(ctx context.Context, club domain.Club, leader kernel.UserID) error {
	address := uuid.NewString()
	return mysqltx.Run(ctx, r.db, func(tx *sql.Tx) error {
		queries := sqlc.New(tx)
		if err := queries.CreateAddress(ctx, sqlc.CreateAddressParams{
			ID: address, Street: club.Address.Street, HouseNumber: club.Address.HouseNumber, Location: club.Address.Location,
			PostalCode: club.Address.PostalCode, Country: club.Address.Country,
		}); err != nil {
			return err
		}
		if err := queries.CreateClub(ctx, sqlc.CreateClubParams{
			ID: string(club.ID), Name: club.Name, AddressID: address, ClubType: club.Type,
			DatesVisibleForAllMembers: club.DatesVisibleForAll, MembersCanSendMessages: club.MembersCanSendMessages,
			FeedbackVisibility: club.FeedbackVisibility, ReasonVisibility: club.ReasonVisibility, ConfirmedRepresentative: club.ConfirmedRepresentative,
		}); err != nil {
			return err
		}
		return addMember(ctx, queries, club.ID, leader, domain.Leader)
	})
}

func (r Clubs) Change(ctx context.Context, club domain.Club) error {
	return mysqltx.Run(ctx, r.db, func(tx *sql.Tx) error {
		queries := sqlc.New(tx)
		if err := queries.UpdateAddress(ctx, sqlc.UpdateAddressParams{
			ID: string(club.ID), Street: club.Address.Street, HouseNumber: club.Address.HouseNumber, Location: club.Address.Location,
			PostalCode: club.Address.PostalCode, Country: club.Address.Country,
		}); err != nil {
			return err
		}
		return queries.UpdateClub(ctx, sqlc.UpdateClubParams{
			ID: string(club.ID), Name: club.Name, ClubType: club.Type,
			DatesVisibleForAllMembers: club.DatesVisibleForAll, MembersCanSendMessages: club.MembersCanSendMessages,
			FeedbackVisibility: club.FeedbackVisibility, ReasonVisibility: club.ReasonVisibility,
		})
	})
}

func (r Clubs) Delete(ctx context.Context, id kernel.ClubID) error {
	return mysqltx.Run(ctx, r.db, func(tx *sql.Tx) error {
		queries := sqlc.New(tx)
		row, err := queries.GetClub(ctx, string(id))
		if err != nil {
			return or(err, domain.ErrClubNotFound)
		}
		if err := queries.DeleteInvitationsOfClub(ctx, string(id)); err != nil {
			return err
		}
		if err := queries.DeleteMembersOfClub(ctx, string(id)); err != nil {
			return err
		}
		if err := queries.DeleteClub(ctx, string(id)); err != nil {
			return err
		}
		return queries.DeleteAddress(ctx, row.Address.ID)
	})
}
