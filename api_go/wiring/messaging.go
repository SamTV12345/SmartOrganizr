package wiring

import (
	"context"
	"database/sql"

	clubs "api_go/clubs/domain"
	"api_go/controllers"
	users "api_go/identity/services"
	"api_go/kernel"
	"api_go/messaging/domain"
	"api_go/messaging/live"
	"api_go/messaging/persistence"
	"api_go/messaging/services"
	"api_go/messaging/webpush"
)

// newMessaging builds the messaging context. It needs to know about clubs, which in turn
// tell their news here, so the clubs are filled in as soon as they are there.
func newMessaging(db *sql.DB, known *users.Users, members *messagingClubs, client webpush.Client, baseURL, mailFrom string, log services.Logger) (controllers.Messaging, *services.News) {
	people, devices, hub := messagingPeople{known}, persistence.NewDevices(db), live.NewHub()
	push := services.NewPush(devices, webpush.New(devices, client, baseURL, mailFrom), members, people, log)
	news := services.NewNews(hub, push)
	return controllers.Messaging{Chats: services.NewChats(persistence.NewChats(db), members, people, news), Push: push, Live: hub}, news
}

type messagingPeople struct{ users *users.Users }

func (p messagingPeople) Find(ctx context.Context, ids []kernel.UserID) (map[kernel.UserID]domain.Person, error) {
	found, err := p.users.FindAll(ctx, ids)
	people := make(map[kernel.UserID]domain.Person, len(found))
	for _, user := range found {
		people[user.ID] = domain.Person{Name: user.Name(), Email: user.Email}
	}
	return people, err
}

type messagingClubs struct{ clubs controllers.Clubs }

func (m *messagingClubs) MayMessage(ctx context.Context, club kernel.ClubID, user kernel.UserID) error {
	if _, err := m.clubs.Members.Membership(ctx, club, user); err != nil {
		return err
	}
	known, err := m.clubs.Clubs.Get(ctx, club)
	if err == nil && !known.MembersCanSendMessages {
		err = domain.ErrNoMessages
	}
	return err
}

func (m *messagingClubs) Members(ctx context.Context, club kernel.ClubID) ([]kernel.UserID, error) {
	roster, err := m.clubs.Members.Roster(ctx, club)
	ids := make([]kernel.UserID, len(roster))
	for i, member := range roster {
		ids[i] = member.User
	}
	return ids, err
}

func (m *messagingClubs) Name(ctx context.Context, club kernel.ClubID) (string, error) {
	known, err := m.clubs.Clubs.Get(ctx, club)
	return known.Name, err
}

// clubNews tells about news of a club.
type clubNews struct{ news *services.News }

func (n clubNews) PostPublished(ctx context.Context, to []kernel.UserID, post clubs.Post) {
	n.news.Publish(ctx, to, domain.News{Type: domain.PostPublished, Club: post.Club, Post: post.ID, Preview: post.Title})
}

func (n clubNews) FilePublished(ctx context.Context, to []kernel.UserID, file clubs.File) {
	n.news.Publish(ctx, to, domain.News{Type: domain.FilePublished, Club: file.Club, Preview: file.Name})
}
