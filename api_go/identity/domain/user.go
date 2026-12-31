// Package domain says who the users are.
package domain

import (
	"context"
	"strings"

	"api_go/kernel"
	"api_go/platform/fault"
)

type User struct {
	ID               kernel.UserID
	Username         string
	Firstname        string
	Lastname         string
	Email            string
	Phone            string
	SidebarCollapsed bool
	Picture          []byte
}

// Name is how others see the user.
func (u User) Name() string {
	name := strings.TrimSpace(strings.TrimSpace(u.Firstname) + " " + strings.TrimSpace(u.Lastname))
	if name == "" {
		name = strings.TrimSpace(u.Username)
	}
	if name == "" {
		name = string(u.ID)
	}
	return name
}

// SignedIn takes over what the login knows and keeps what only is set here.
func (u User) SignedIn(login User) User {
	u.ID, u.Username, u.Email, u.Firstname, u.Lastname = login.ID, login.Username, login.Email, login.Firstname, login.Lastname
	return u
}

// NormalizeEmail makes addresses comparable.
func NormalizeEmail(email string) string { return strings.ToLower(strings.TrimSpace(email)) }

var (
	ErrUserNotFound = fault.New(fault.NotFound, "User not found")
	ErrNoPicture    = fault.New(fault.NotFound, "User profile image not found")
	ErrNoFeedToken  = fault.New(fault.NotFound, "no calendar token configured")
	ErrFeedToken    = fault.New(fault.NotFound, "unknown calendar token")
	ErrEmailTaken   = fault.New(fault.Invalid, "user for invitation email already exists, please login")
	// ErrNoDirectory says that this server runs without a login of its own.
	ErrNoDirectory = fault.New(fault.Unavailable, "this server does not manage accounts")
)

type Users interface {
	Find(ctx context.Context, id kernel.UserID) (User, error)
	// FindAll leaves out the pictures and users that do not exist.
	FindAll(ctx context.Context, ids []kernel.UserID) ([]User, error)
	FindByEmail(ctx context.Context, email string) (User, error)
	Create(ctx context.Context, user User) error
	// Update stores everything but the picture.
	Update(ctx context.Context, user User) error
	SetPicture(ctx context.Context, id kernel.UserID, picture []byte) error

	// The feed token opens the calendar of its user without a login. It is "" if there is none.
	FeedToken(ctx context.Context, id kernel.UserID) (string, error)
	SetFeedToken(ctx context.Context, id kernel.UserID, token string) error
	FindByFeedToken(ctx context.Context, token string) (kernel.UserID, error)
}

// Directory holds the accounts people log in with.
type Directory interface {
	Create(ctx context.Context, user User, password string) (kernel.UserID, error)
	Update(ctx context.Context, user User) error
	Delete(ctx context.Context, id kernel.UserID) error
}
