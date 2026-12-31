// Package domain holds what the assistant remembers of its chats and what it may do.
package domain

import (
	"context"
	"time"

	"api_go/kernel"
	"api_go/platform/fault"
)

// Session is one chat with the assistant.
type Session struct {
	ID        string
	User      kernel.UserID
	Title     string
	UpdatedAt time.Time
}

type Role string

const (
	User      Role = "user"
	Assistant Role = "assistant"
	System    Role = "system"
	ToolRole  Role = "tool" // answers a call of the assistant
)

type Message struct {
	ID        int64
	Role      Role
	Content   string
	CreatedAt time.Time
	// Calls and CallID only exist while the assistant works on an answer.
	Calls  []Call
	CallID string
	Tool   string
}

// Call is the wish of the assistant to use a tool. The arguments are JSON.
type Call struct{ ID, Tool, Arguments string }

var (
	ErrNotConfigured   = fault.New(fault.Unavailable, "AI chat is not configured on this server")
	ErrNoEyes          = fault.New(fault.Unavailable, "AI identification is not configured on this server")
	ErrSessionNotFound = fault.New(fault.NotFound, "session not found")
	ErrNoMessage       = fault.New(fault.Invalid, "message is required")
	ErrNoImage         = fault.New(fault.Invalid, "imageBase64 is required")
	ErrNoBudget        = fault.New(fault.Unpaid, "the AI provider account has no budget")
	ErrProvider        = fault.New(fault.Outside, "the AI provider did not answer")
)

const (
	maxTitle   = 80 // letters
	maxHistory = 20 // messages the assistant looks back
)

// TitleOf names a chat after its first message.
func TitleOf(message string) string {
	if letters := []rune(message); len(letters) > maxTitle {
		return string(letters[:maxTitle])
	}
	return message
}

func Recent(messages []Message) []Message {
	return messages[max(0, len(messages)-maxHistory):]
}

type Sessions interface {
	// Get does not find the sessions of others.
	Get(ctx context.Context, user kernel.UserID, id string) (Session, error)
	List(ctx context.Context, user kernel.UserID) ([]Session, error)
	Create(ctx context.Context, session Session) error
	Delete(ctx context.Context, id string) error
	Messages(ctx context.Context, session string) ([]Message, error)
	// Add stores a message. A title that is not "" becomes the one of the session.
	Add(ctx context.Context, session string, message Message, title string) error
}

// Identification is what is printed on a photo of sheet music.
type Identification struct {
	Title      string  `json:"title"`
	Composer   string  `json:"composer"`
	Arranger   string  `json:"arranger,omitempty"`
	Confidence float64 `json:"confidence"`
	Notes      string  `json:"notes,omitempty"`
}
