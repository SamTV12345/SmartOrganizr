package domain

import (
	"context"
	"strings"
	"time"

	"api_go/kernel"
	"api_go/platform/fault"
)

// Chat is what two members of a club write to each other.
type Chat struct {
	ID      string
	Club    kernel.ClubID
	Members [2]kernel.UserID // sorted, so that two people have only one chat
}

type ChatMessage struct {
	ID        string
	Chat      string
	Sender    kernel.UserID
	Content   string
	CreatedAt time.Time
}

var (
	ErrNoMessages   = fault.New(fault.Forbidden, "members are not allowed to send messages in this club")
	ErrNoRecipient  = fault.New(fault.Invalid, "recipient user is required")
	ErrToOneself    = fault.New(fault.Invalid, "you cannot message yourself")
	ErrStranger     = fault.New(fault.Invalid, "recipient is not part of this club")
	ErrChatNotFound = fault.New(fault.Invalid, "chat not found")
	ErrOtherClub    = fault.New(fault.Invalid, "chat does not belong to this club")
	ErrNotInChat    = fault.New(fault.Invalid, "you are not part of this chat")
	ErrNoContent    = fault.New(fault.Invalid, "message content is required")
)

func NewChat(id string, club kernel.ClubID, from, to kernel.UserID) (Chat, error) {
	switch {
	case to == "":
		return Chat{}, ErrNoRecipient
	case from == to:
		return Chat{}, ErrToOneself
	case from > to:
		from, to = to, from
	}
	return Chat{ID: id, Club: club, Members: [2]kernel.UserID{from, to}}, nil
}

func (c Chat) Other(user kernel.UserID) kernel.UserID {
	if c.Members[0] == user {
		return c.Members[1]
	}
	return c.Members[0]
}

// OpenFor checks that the user may read and write here.
func (c Chat) OpenFor(club kernel.ClubID, user kernel.UserID) error {
	if c.Club != club {
		return ErrOtherClub
	}
	if user != c.Members[0] && user != c.Members[1] {
		return ErrNotInChat
	}
	return nil
}

func NewContent(text string) (string, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return "", ErrNoContent
	}
	return text, nil
}

const (
	defaultMessages = 50
	maxMessages     = 500
)

func MessageLimit(limit int) int {
	if limit <= 0 {
		return defaultMessages
	}
	return min(limit, maxMessages)
}

// Overview is a chat as its list shows it.
type Overview struct {
	Chat   Chat
	Last   *ChatMessage // nil if nobody has written yet
	Unread int
}

type Chats interface {
	Get(ctx context.Context, id string) (Chat, error)
	// Open returns the chat the two already have, or stores the new one.
	Open(ctx context.Context, chat Chat) (Chat, error)
	// List has the chat with the newest message first.
	List(ctx context.Context, club kernel.ClubID, user kernel.UserID) ([]Overview, error)
	Unread(ctx context.Context, user kernel.UserID) (map[kernel.ClubID]int, error)
	MarkRead(ctx context.Context, chat string, user kernel.UserID) error

	Write(ctx context.Context, message ChatMessage) error
	// Messages returns the newest ones, oldest first; before limits them to older ones.
	Messages(ctx context.Context, chat string, before *time.Time, limit int) ([]ChatMessage, error)
}

// Person is what others see of a user.
type Person struct{ Name, Email string }
