// Package services holds the use cases of the assistant.
package services

import (
	"context"
	"errors"
	"strings"

	"api_go/assistant/domain"
	"api_go/kernel"

	"github.com/google/uuid"
)

// Model is the AI.
type Model interface {
	Configured() bool
	// Answer returns text, which it also hands to onText piece by piece, and the tools the
	// model wants to use.
	Answer(ctx context.Context, messages []domain.Message, tools []map[string]any, onText func(string)) (string, []domain.Call, error)
	Identify(ctx context.Context, imageBase64, mimeType string) (*domain.Identification, error)
}

// Hit is a piece the assistant found. It is sent to the model as it is.
type Hit struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Composer string `json:"composer,omitempty"`
	Folder   string `json:"folder,omitempty"`
}

// Notes is the user's sheet music. The wiring fulfils it.
type Notes interface {
	Search(ctx context.Context, user kernel.UserID, name string) (hits []Hit, total int, err error)
}

type Logger interface {
	Warnf(format string, args ...any)
}

type Chat struct {
	sessions domain.Sessions
	model    Model
	notes    Notes
	log      Logger
}

func NewChat(sessions domain.Sessions, model Model, notes Notes, log Logger) *Chat {
	return &Chat{sessions, model, notes, log}
}

func (s *Chat) Configured() bool { return s.model.Configured() }

func (s *Chat) ready() error {
	if !s.model.Configured() {
		return domain.ErrNotConfigured
	}
	return nil
}

func (s *Chat) List(ctx context.Context, user kernel.UserID) ([]domain.Session, error) {
	if err := s.ready(); err != nil {
		return nil, err
	}
	return s.sessions.List(ctx, user)
}

func (s *Chat) Start(ctx context.Context, user kernel.UserID) (domain.Session, error) {
	if err := s.ready(); err != nil {
		return domain.Session{}, err
	}
	id := uuid.NewString()
	if err := s.sessions.Create(ctx, domain.Session{ID: id, User: user}); err != nil {
		return domain.Session{}, err
	}
	return s.sessions.Get(ctx, user, id)
}

func (s *Chat) own(ctx context.Context, user kernel.UserID, id string) (domain.Session, error) {
	if err := s.ready(); err != nil {
		return domain.Session{}, err
	}
	return s.sessions.Get(ctx, user, id)
}

func (s *Chat) Messages(ctx context.Context, user kernel.UserID, id string) ([]domain.Message, error) {
	if _, err := s.own(ctx, user, id); err != nil {
		return nil, err
	}
	return s.sessions.Messages(ctx, id)
}

func (s *Chat) Delete(ctx context.Context, user kernel.UserID, id string) error {
	if _, err := s.own(ctx, user, id); err != nil {
		return err
	}
	return s.sessions.Delete(ctx, id)
}

// Answering is a question that is stored and waits for its answer.
type Answering struct {
	chat    *Chat
	user    kernel.UserID
	session string
	history []domain.Message
}

// Ask stores what the user wants. Everything that can be wrong with that shows here,
// before the answer starts.
func (s *Chat) Ask(ctx context.Context, user kernel.UserID, id, message string) (*Answering, error) {
	session, err := s.own(ctx, user, id)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(message) == "" {
		return nil, domain.ErrNoMessage
	}
	title := ""
	if session.Title == "" {
		title = domain.TitleOf(message)
	}
	if err := s.sessions.Add(ctx, id, domain.Message{Role: domain.User, Content: message}, title); err != nil {
		return nil, err
	}
	messages, err := s.sessions.Messages(ctx, id)
	return &Answering{s, user, id, domain.Recent(messages)}, err
}

// Run works on the answer and stores it.
func (a *Answering) Run(ctx context.Context, emit func(Event)) error {
	answer, err := a.chat.run(ctx, a.user, a.history, emit)
	if err != nil {
		a.chat.log.Warnf("assistant: %v", err)
		return err
	}
	return a.chat.sessions.Add(ctx, a.session, domain.Message{Role: domain.Assistant, Content: answer}, "")
}

// Identify reads title and composer from a photo.
func (s *Chat) Identify(ctx context.Context, imageBase64, mimeType string) (domain.Identification, error) {
	// Some browsers send the whole data URL.
	if _, data, found := strings.Cut(imageBase64, "base64,"); found {
		imageBase64 = data
	}
	if imageBase64 == "" {
		return domain.Identification{}, domain.ErrNoImage
	}
	if !s.model.Configured() {
		return domain.Identification{}, domain.ErrNoEyes
	}
	found, err := s.model.Identify(ctx, imageBase64, mimeType)
	if errors.Is(err, domain.ErrNoBudget) {
		return domain.Identification{}, err
	}
	if err != nil {
		s.log.Warnf("identify a photo: %v", err)
		return domain.Identification{}, domain.ErrProvider
	}
	return *found, nil
}
