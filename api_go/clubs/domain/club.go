// Package domain holds the rules of a club: who belongs to it and what they may do there.
package domain

import (
	"context"

	"api_go/kernel"
	"api_go/platform/fault"
)

type Address struct{ Street, HouseNumber, Location, PostalCode, Country string }

type Club struct {
	ID      kernel.ClubID
	Name    string
	Type    string
	Address Address
	// DatesVisibleForAll lets every member see all dates.
	DatesVisibleForAll      bool
	MembersCanSendMessages  bool
	FeedbackVisibility      string // who sees who comes, see the context schedule
	ReasonVisibility        string // who sees why somebody does not
	ConfirmedRepresentative bool
}

var (
	ErrNoAccess       = fault.New(fault.Forbidden, "no club access")
	ErrMayNotManage   = fault.New(fault.Forbidden, "insufficient role permissions")
	ErrOnlyLeader     = fault.New(fault.Forbidden, "only a LEITER can delete the club")
	ErrClubNotFound   = fault.New(fault.NotFound, "not found")
	ErrMemberNotFound = fault.New(fault.NotFound, "not found")
	ErrNoSuchMember   = fault.New(fault.Invalid, "member not found")
)

type Clubs interface {
	Get(ctx context.Context, id kernel.ClubID) (Club, error)
	OfMember(ctx context.Context, user kernel.UserID) ([]Club, error)
	// Create stores the club together with its first leader.
	Create(ctx context.Context, club Club, leader kernel.UserID) error
	Change(ctx context.Context, club Club) error
	// Delete removes the club and everything that belongs to it.
	Delete(ctx context.Context, id kernel.ClubID) error
}
