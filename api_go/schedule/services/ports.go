// Package services holds the use cases around a club's events.
package services

import (
	"context"

	"api_go/kernel"
	"api_go/schedule/domain"
)

// What events need from others. The wiring fulfils it.

type Clubs interface {
	// Member fails for strangers.
	Member(ctx context.Context, club kernel.ClubID, user kernel.UserID) (domain.Member, error)
	Roster(ctx context.Context, club kernel.ClubID) ([]domain.Member, error)
	Club(ctx context.Context, club kernel.ClubID) (domain.Club, error)
	// Of returns the user as member of every club.
	Of(ctx context.Context, user kernel.UserID) (map[kernel.ClubID]domain.Member, error)
	Sections(ctx context.Context, club kernel.ClubID) ([]domain.Section, error)
}

type Library interface {
	// Of returns everything the user has.
	Of(ctx context.Context, user kernel.UserID) ([]domain.Piece, error)
	// Find leaves out pieces that do not exist.
	Find(ctx context.Context, notes []kernel.NoteID) (map[kernel.NoteID]domain.Piece, error)
}

// Score is a piece in the archive.
type Score struct {
	Title string
	domain.Credits
}

type Archive interface {
	Scores(ctx context.Context, club kernel.ClubID) (map[kernel.ScoreID]Score, error)
	Selections(ctx context.Context, club kernel.ClubID, user kernel.UserID) (map[kernel.ScoreID]domain.Selection, error)
	// Parts returns all parts of the club, by the title of their score.
	Parts(ctx context.Context, club kernel.ClubID) ([]domain.ArchivePart, error)
	Content(ctx context.Context, club kernel.ClubID, part kernel.PartID) ([]byte, error)
}

// Announcer tells members about events. It cannot fail: news are not worth an error.
type Announcer interface {
	Announce(ctx context.Context, to []kernel.UserID, what domain.Happening, event domain.Event, by kernel.UserID)
}

type Mailer interface {
	// SendReminder does nothing on servers without mail.
	SendReminder(ctx context.Context, to domain.Member, club string, event domain.Event) error
	SendRequest(ctx context.Context, request domain.Request, club string, event domain.Event, token string) error
}

// Calendars reads calendars elsewhere.
type Calendars interface {
	// Check says whether there is a calendar at the address.
	Check(ctx context.Context, url string) error
	Load(ctx context.Context, url string) ([]domain.Appointment, error)
}

type Logger interface {
	Infof(format string, args ...any)
	Warnf(format string, args ...any)
}

func usersOf(members []domain.Member) []kernel.UserID {
	users := make([]kernel.UserID, len(members))
	for i, member := range members {
		users[i] = member.User
	}
	return users
}
