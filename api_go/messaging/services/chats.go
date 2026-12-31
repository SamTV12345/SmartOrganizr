package services

import (
	"cmp"
	"context"
	"slices"
	"strings"
	"time"

	"api_go/kernel"
	"api_go/messaging/domain"

	"github.com/google/uuid"
)

type Chats struct {
	chats  domain.Chats
	clubs  Clubs
	people People
	news   *News
}

func NewChats(chats domain.Chats, clubs Clubs, people People, news *News) *Chats {
	return &Chats{chats, clubs, people, news}
}

type Candidate struct {
	ID kernel.UserID
	domain.Person
}

// Candidates are those one can write to, by name.
func (s *Chats) Candidates(ctx context.Context, club kernel.ClubID, user kernel.UserID) ([]Candidate, error) {
	if err := s.clubs.MayMessage(ctx, club, user); err != nil {
		return nil, err
	}
	members, err := s.clubs.Members(ctx, club)
	if err != nil {
		return nil, err
	}
	people, err := s.people.Find(ctx, members)
	if err != nil {
		return nil, err
	}
	candidates := make([]Candidate, 0, len(members))
	for _, id := range members {
		if id != user {
			candidates = append(candidates, Candidate{id, domain.Person{Name: nameIn(people, id), Email: people[id].Email}})
		}
	}
	slices.SortFunc(candidates, func(a, b Candidate) int {
		return cmp.Or(strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)), cmp.Compare(a.ID, b.ID))
	})
	return candidates, nil
}

// Conversation is a chat as one of the two sees it.
type Conversation struct {
	domain.Overview
	Other Candidate
}

func (s *Chats) List(ctx context.Context, club kernel.ClubID, user kernel.UserID) ([]Conversation, error) {
	if err := s.clubs.MayMessage(ctx, club, user); err != nil {
		return nil, err
	}
	chats, err := s.chats.List(ctx, club, user)
	if err != nil {
		return nil, err
	}
	others := make([]kernel.UserID, len(chats))
	for i, chat := range chats {
		others[i] = chat.Chat.Other(user)
	}
	people, err := s.people.Find(ctx, others)
	if err != nil {
		return nil, err
	}
	conversations := make([]Conversation, 0, len(chats))
	for i, chat := range chats {
		other := others[i]
		conversations = append(conversations, Conversation{chat, Candidate{other, domain.Person{Name: nameIn(people, other), Email: people[other].Email}}})
	}
	return conversations, nil
}

// Start opens the chat of two members, with a first message if there is one.
func (s *Chats) Start(ctx context.Context, club kernel.ClubID, from, to kernel.UserID, content string) (string, error) {
	if err := s.clubs.MayMessage(ctx, club, from); err != nil {
		return "", err
	}
	chat, err := domain.NewChat(uuid.NewString(), club, from, kernel.UserID(strings.TrimSpace(string(to))))
	if err != nil {
		return "", err
	}
	members, err := s.clubs.Members(ctx, club)
	if err != nil {
		return "", err
	}
	if !slices.Contains(members, chat.Other(from)) {
		return "", domain.ErrStranger
	}
	if chat, err = s.chats.Open(ctx, chat); err != nil {
		return "", err
	}
	if strings.TrimSpace(content) == "" {
		return chat.ID, nil
	}
	return chat.ID, s.write(ctx, chat, from, content)
}

// open returns a chat the user may read and write.
func (s *Chats) open(ctx context.Context, club kernel.ClubID, user kernel.UserID, id string) (domain.Chat, error) {
	if err := s.clubs.MayMessage(ctx, club, user); err != nil {
		return domain.Chat{}, err
	}
	chat, err := s.chats.Get(ctx, id)
	if err != nil {
		return chat, err
	}
	return chat, chat.OpenFor(club, user)
}

type SignedMessage struct {
	domain.ChatMessage
	Sender domain.Person
}

func (s *Chats) Messages(ctx context.Context, club kernel.ClubID, user kernel.UserID, id string, before *time.Time, limit int) ([]SignedMessage, error) {
	chat, err := s.open(ctx, club, user, id)
	if err != nil {
		return nil, err
	}
	messages, err := s.chats.Messages(ctx, id, before, domain.MessageLimit(limit))
	if err != nil {
		return nil, err
	}
	people, err := s.people.Find(ctx, chat.Members[:])
	if err != nil {
		return nil, err
	}
	signed := make([]SignedMessage, 0, len(messages))
	for _, message := range messages {
		signed = append(signed, SignedMessage{message, domain.Person{Name: nameIn(people, message.Sender), Email: people[message.Sender].Email}})
	}
	return signed, nil
}

func (s *Chats) Write(ctx context.Context, club kernel.ClubID, user kernel.UserID, id, content string) error {
	chat, err := s.open(ctx, club, user, id)
	if err != nil {
		return err
	}
	return s.write(ctx, chat, user, content)
}

func (s *Chats) write(ctx context.Context, chat domain.Chat, from kernel.UserID, content string) error {
	content, err := domain.NewContent(content)
	if err != nil {
		return err
	}
	if err := s.chats.Write(ctx, domain.ChatMessage{ID: uuid.NewString(), Chat: chat.ID, Sender: from, Content: content}); err != nil {
		return err
	}
	s.news.Publish(ctx, []kernel.UserID{chat.Other(from)}, domain.News{Type: domain.Message, Club: chat.Club, Chat: chat.ID, Preview: content, Actor: from})
	return nil
}

func (s *Chats) MarkRead(ctx context.Context, club kernel.ClubID, user kernel.UserID, id string) error {
	if _, err := s.open(ctx, club, user, id); err != nil {
		return err
	}
	return s.chats.MarkRead(ctx, id, user)
}

type Unread struct {
	Club     kernel.ClubID
	ClubName string
	Messages int
}

// Unread counts what the user has not read yet, for every club with something new.
func (s *Chats) Unread(ctx context.Context, user kernel.UserID) ([]Unread, error) {
	counts, err := s.chats.Unread(ctx, user)
	if err != nil {
		return nil, err
	}
	unread := make([]Unread, 0, len(counts))
	for club, count := range counts {
		name, err := s.clubs.Name(ctx, club)
		if err != nil {
			return nil, err
		}
		unread = append(unread, Unread{club, name, count})
	}
	slices.SortFunc(unread, func(a, b Unread) int { return cmp.Compare(a.Club, b.Club) })
	return unread, nil
}
