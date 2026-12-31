package persistence

import (
	"context"
	"database/sql"
	"time"

	"api_go/clubs/domain"
	"api_go/clubs/persistence/sqlc"
	"api_go/kernel"
	"api_go/platform/mysqltx"
	"api_go/platform/sqlnull"
)

type Invitations struct{ db *sql.DB }

var _ domain.Invitations = Invitations{}

func NewInvitations(db *sql.DB) Invitations { return Invitations{db} }

func toInvitation(row sqlc.ClubInvitation) domain.Invitation {
	return domain.Invitation{
		Token: row.Token, Club: kernel.ClubID(row.ClubID), Email: row.InvitedEmail, By: kernel.UserID(row.InvitedByUserID),
		CreatedAt: row.CreatedAt, ExpiresAt: row.ExpiresAt, AcceptedAt: sqlnull.TimePtr(row.AcceptedAt),
	}
}

func (r Invitations) Create(ctx context.Context, invitation domain.Invitation) error {
	return sqlc.New(r.db).CreateInvitation(ctx, sqlc.CreateInvitationParams{
		Token: invitation.Token, ClubID: string(invitation.Club), InvitedEmail: invitation.Email,
		InvitedByUserID: string(invitation.By), ExpiresAt: invitation.ExpiresAt,
	})
}

func (r Invitations) Get(ctx context.Context, token string) (domain.Invitation, error) {
	row, err := sqlc.New(r.db).GetInvitation(ctx, token)
	return toInvitation(row), or(err, domain.ErrInvitationNotFound)
}

func (r Invitations) Pending(ctx context.Context, club kernel.ClubID, now time.Time) ([]domain.Invitation, error) {
	rows, err := sqlc.New(r.db).ListPendingInvitations(ctx, sqlc.ListPendingInvitationsParams{ClubID: string(club), Now: now})
	invitations := make([]domain.Invitation, 0, len(rows))
	for _, row := range rows {
		invitations = append(invitations, toInvitation(row))
	}
	return invitations, err
}

func (r Invitations) Delete(ctx context.Context, club kernel.ClubID, token string) error {
	rows, err := sqlc.New(r.db).DeleteInvitation(ctx, sqlc.DeleteInvitationParams{Token: token, ClubID: string(club)})
	return changed(rows, err, domain.ErrInvitationNotFound)
}

func (r Invitations) Accept(ctx context.Context, invitation domain.Invitation, user kernel.UserID, now time.Time) error {
	return mysqltx.Run(ctx, r.db, func(tx *sql.Tx) error {
		queries := sqlc.New(tx)
		rows, err := queries.AcceptInvitation(ctx, sqlc.AcceptInvitationParams{Token: invitation.Token, AcceptedAt: sqlnull.Time(&now)})
		if err := changed(rows, err, domain.ErrInvitationAccepted); err != nil {
			return err
		}
		return addMember(ctx, queries, invitation.Club, user, domain.JustMember)
	})
}
