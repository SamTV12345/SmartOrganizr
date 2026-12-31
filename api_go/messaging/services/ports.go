// Package services holds the use cases of messages and news.
package services

import (
	"context"

	"api_go/kernel"
	"api_go/messaging/domain"
)

// What messages need from others. The wiring fulfils it.

type Clubs interface {
	// MayMessage fails for strangers and in clubs whose members do not write to each other.
	MayMessage(ctx context.Context, club kernel.ClubID, user kernel.UserID) error
	Members(ctx context.Context, club kernel.ClubID) ([]kernel.UserID, error)
	Name(ctx context.Context, club kernel.ClubID) (string, error)
}

type People interface {
	// Find leaves out users that do not exist.
	Find(ctx context.Context, ids []kernel.UserID) (map[kernel.UserID]domain.Person, error)
}

type Logger interface {
	Warnf(format string, args ...any)
}

func nameIn(people map[kernel.UserID]domain.Person, id kernel.UserID) string {
	if person, ok := people[id]; ok {
		return person.Name
	}
	return string(id)
}
