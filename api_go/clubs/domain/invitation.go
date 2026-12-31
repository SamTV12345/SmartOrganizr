package domain

import (
	"context"
	"strings"
	"time"

	"api_go/kernel"
	"api_go/platform/fault"
)

// Invitation asks somebody by mail to join. Its token is the only credential of the link.
type Invitation struct {
	Token      string
	Club       kernel.ClubID
	Email      string
	By         kernel.UserID
	CreatedAt  time.Time
	ExpiresAt  time.Time
	AcceptedAt *time.Time
}

const invitationLasts = 14 * 24 * time.Hour

func NewInvitation(token string, club kernel.ClubID, email string, by kernel.UserID, now time.Time) Invitation {
	return Invitation{Token: token, Club: club, Email: email, By: by, ExpiresAt: now.Add(invitationLasts)}
}

var (
	ErrInvitationNotFound = fault.New(fault.NotFound, "invitation not found")
	ErrInvitationAccepted = fault.New(fault.Invalid, "invitation already accepted")
	ErrInvitationExpired  = fault.New(fault.Invalid, "invitation expired")
	ErrInvitationEmail    = fault.New(fault.Invalid, "invitation email does not match authenticated user")
	ErrNoEmail            = fault.New(fault.Invalid, "authenticated user has no email")

	ErrNoPassword       = fault.New(fault.Invalid, "password is required")
	ErrShortPassword    = fault.New(fault.Invalid, "password must be at least 8 characters")
	ErrPasswordMismatch = fault.New(fault.Invalid, "password confirmation does not match")
)

func (i Invitation) IsExpired(now time.Time) bool { return i.ExpiresAt.Before(now) }

// Open says why the invitation cannot be used any more.
func (i Invitation) Open(now time.Time) error {
	if i.AcceptedAt != nil {
		return ErrInvitationAccepted
	}
	if i.IsExpired(now) {
		return ErrInvitationExpired
	}
	return nil
}

func (i Invitation) IsFor(email string) bool {
	return strings.EqualFold(strings.TrimSpace(i.Email), strings.TrimSpace(email))
}

func NewPassword(password, again string) (string, error) {
	password = strings.TrimSpace(password)
	switch {
	case password == "":
		return "", ErrNoPassword
	case len(password) < 8:
		return "", ErrShortPassword
	case password != strings.TrimSpace(again):
		return "", ErrPasswordMismatch
	}
	return password, nil
}

// NormalizeEmails leaves out empty addresses and repetitions.
func NormalizeEmails(emails []string) []string {
	seen := map[string]bool{"": true}
	normalized := make([]string, 0, len(emails))
	for _, email := range emails {
		email = strings.ToLower(strings.TrimSpace(email))
		if !seen[email] {
			seen[email] = true
			normalized = append(normalized, email)
		}
	}
	return normalized
}

type Invitations interface {
	Create(ctx context.Context, invitation Invitation) error
	Get(ctx context.Context, token string) (Invitation, error)
	Pending(ctx context.Context, club kernel.ClubID, now time.Time) ([]Invitation, error)
	Delete(ctx context.Context, club kernel.ClubID, token string) error
	// Accept makes the user a member and uses the invitation up.
	Accept(ctx context.Context, invitation Invitation, user kernel.UserID, now time.Time) error
}
