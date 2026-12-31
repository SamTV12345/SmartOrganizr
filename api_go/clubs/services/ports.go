// Package services holds the use cases of a club.
package services

import (
	"context"

	"api_go/clubs/domain"
	"api_go/kernel"
)

// What clubs need from others. The wiring fulfils it.

// People knows the users.
type People interface {
	// Find leaves out users that do not exist.
	Find(ctx context.Context, ids []kernel.UserID) (map[kernel.UserID]domain.Person, error)
	ByEmail(ctx context.Context, email string) (id kernel.UserID, found bool, err error)
	// Register opens an account.
	Register(ctx context.Context, person domain.Person, password string) (kernel.UserID, error)
}

// Announcer tells members about news. It cannot fail: news are not worth an error.
type Announcer interface {
	PostPublished(ctx context.Context, to []kernel.UserID, post domain.Post)
	FilePublished(ctx context.Context, to []kernel.UserID, file domain.File)
}

type Mailer interface {
	// SendInvitation does nothing on servers without mail.
	SendInvitation(ctx context.Context, to, club, inviter, token string) error
}

// names fills in how the users are called.
func names(ctx context.Context, people People, ids []kernel.UserID) (func(kernel.UserID) string, error) {
	known, err := people.Find(ctx, ids)
	return func(id kernel.UserID) string {
		if person, ok := known[id]; ok {
			return person.Name
		}
		return string(id)
	}, err
}
