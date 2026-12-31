package wiring

import (
	"context"
	"database/sql"
	"errors"

	"api_go/clubs/domain"
	clubmail "api_go/clubs/mail"
	"api_go/clubs/persistence"
	"api_go/clubs/services"
	"api_go/controllers"
	identity "api_go/identity/domain"
	users "api_go/identity/services"
	"api_go/kernel"
	"api_go/platform/mail"
)

// newClubs builds the clubs context.
func newClubs(db *sql.DB, known *users.Users, announcer services.Announcer, sender mail.Sender, baseURL string, log services.Logger) controllers.Clubs {
	people := clubPeople{known}
	clubs, memberships := persistence.NewClubs(db), persistence.NewMembers(db)
	members := services.NewMembers(memberships, people)
	return controllers.Clubs{
		Clubs:       services.NewClubs(clubs, members),
		Members:     members,
		Sections:    services.NewSections(persistence.NewSections(db), members),
		Invitations: services.NewInvitations(persistence.NewInvitations(db), memberships, clubs, members, people, clubmail.New(sender, baseURL), log),
		Board:       services.NewBoard(persistence.NewPosts(db), members, people, announcer),
		Files:       services.NewFiles(persistence.NewFiles(db), members, people, announcer),
		Polls:       services.NewPolls(persistence.NewPolls(db), members),
		Equipment:   services.NewEquipment(persistence.NewEquipment(db), members, people),
	}
}

type clubPeople struct{ users *users.Users }

func (p clubPeople) Find(ctx context.Context, ids []kernel.UserID) (map[kernel.UserID]domain.Person, error) {
	found, err := p.users.FindAll(ctx, ids)
	people := make(map[kernel.UserID]domain.Person, len(found))
	for _, user := range found {
		people[user.ID] = domain.Person{
			ID: user.ID, Name: user.Name(), Username: user.Username, Firstname: user.Firstname, Lastname: user.Lastname,
			Email: user.Email, Phone: user.Phone,
		}
	}
	return people, err
}

func (p clubPeople) ByEmail(ctx context.Context, email string) (kernel.UserID, bool, error) {
	user, err := p.users.FindByEmail(ctx, email)
	if errors.Is(err, identity.ErrUserNotFound) {
		return "", false, nil
	}
	return user.ID, err == nil, err
}

func (p clubPeople) Register(ctx context.Context, person domain.Person, password string) (kernel.UserID, error) {
	return p.users.Register(ctx, identity.User{Email: person.Email, Firstname: person.Firstname, Lastname: person.Lastname}, password)
}
