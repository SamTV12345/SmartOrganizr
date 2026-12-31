package services

import (
	"context"
	"errors"
	"strings"
	"testing"

	"api_go/assistant/domain"
	"api_go/kernel"
	"api_go/platform/fault"
)

// round is what the model does when it is asked once.
type round struct {
	text  string
	calls []domain.Call
	err   error
}

// fakeModel repeats its last round, as a model that is stuck does.
type fakeModel struct {
	Model
	rounds []round
	asked  [][]domain.Message
}

func (f *fakeModel) Configured() bool { return true }

func (f *fakeModel) Answer(_ context.Context, messages []domain.Message, _ []map[string]any, onText func(string)) (string, []domain.Call, error) {
	now := f.rounds[min(len(f.asked), len(f.rounds)-1)]
	f.asked = append(f.asked, messages)
	if now.text != "" {
		onText(now.text)
	}
	return now.text, now.calls, now.err
}

type fakeNotes []Hit

func (f fakeNotes) Search(context.Context, kernel.UserID, string) ([]Hit, int, error) {
	return f, len(f), nil
}

type fakeSessions struct {
	domain.Sessions
	session  domain.Session
	messages []domain.Message
}

func (f *fakeSessions) Get(_ context.Context, user kernel.UserID, _ string) (domain.Session, error) {
	if user != f.session.User {
		return domain.Session{}, domain.ErrSessionNotFound
	}
	return f.session, nil
}
func (f *fakeSessions) Messages(context.Context, string) ([]domain.Message, error) {
	return f.messages, nil
}
func (f *fakeSessions) Add(_ context.Context, _ string, message domain.Message, title string) error {
	f.messages = append(f.messages, message)
	if title != "" {
		f.session.Title = title
	}
	return nil
}

type quiet struct{}

func (quiet) Warnf(string, ...any) {}

func ask(t *testing.T, model *fakeModel) (*fakeSessions, []Event, error) {
	t.Helper()
	sessions := &fakeSessions{session: domain.Session{ID: "s", User: "u"}}
	chat := NewChat(sessions, model, fakeNotes{{ID: "abc-123", Title: "Kleine Nachtmusik"}}, quiet{})
	answering, err := chat.Ask(t.Context(), "u", "s", "Find me the Kleine Nachtmusik")
	if err != nil {
		t.Fatal(err)
	}
	var events []Event
	err = answering.Run(t.Context(), func(event Event) { events = append(events, event) })
	return sessions, events, err
}

func TestAssistantSearchesAndAnswers(t *testing.T) {
	search := domain.Call{ID: "1", Tool: searchTool, Arguments: `{"query":"Nachtmusik"}`}
	model := &fakeModel{rounds: []round{{calls: []domain.Call{search}}, {text: "Found: Kleine Nachtmusik"}}}
	sessions, events, err := ask(t, model)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 2 || events[0].Type != "tool" || events[1].Type != "token" {
		t.Errorf("%+v", events)
	}
	last := model.asked[1][len(model.asked[1])-1]
	if last.Role != domain.ToolRole || last.CallID != "1" || !strings.Contains(last.Content, "abc-123") {
		t.Errorf("the model must see what was found: %+v", last)
	}
	if len(sessions.messages) != 2 || sessions.messages[1].Content != "Found: Kleine Nachtmusik" || sessions.session.Title != "Find me the Kleine Nachtmusik" {
		t.Errorf("%+v", sessions)
	}
}

// Some models open the page and answer at once, and then open it again and again. The
// reader has the answer by then and must not get an error.
func TestAnswerCountsAlthoughModelIsStuck(t *testing.T) {
	open := []domain.Call{{ID: "1", Tool: navigateTool, Arguments: `{"path":"/noteManagement/notes/abc-123"}`}}
	model := &fakeModel{rounds: []round{{text: "Here it is.", calls: open}, {calls: open}}}
	sessions, _, err := ask(t, model)
	if err != nil || len(sessions.messages) != 2 || sessions.messages[1].Content != "Here it is." {
		t.Errorf("%+v %v", sessions.messages, err)
	}
	if len(model.asked) != 1 {
		t.Errorf("asked %d times", len(model.asked))
	}

	model = &fakeModel{rounds: []round{{calls: open}}}
	if _, _, err := ask(t, model); err == nil || len(model.asked) != maxRounds {
		t.Errorf("without an answer it gives up: %v after %d", err, len(model.asked))
	}
}

func TestFailureStoresNoAnswer(t *testing.T) {
	sessions, _, err := ask(t, &fakeModel{rounds: []round{{err: domain.ErrNoBudget}}})
	if fault.KindOf(err) != fault.Unpaid || len(sessions.messages) != 1 {
		t.Errorf("%v, %+v", err, sessions.messages)
	}
}

func TestAskChecksFirst(t *testing.T) {
	chat := NewChat(&fakeSessions{session: domain.Session{ID: "s", User: "u"}}, &fakeModel{}, fakeNotes{}, quiet{})
	if _, err := chat.Ask(t.Context(), "stranger", "s", "Hello"); !errors.Is(err, domain.ErrSessionNotFound) {
		t.Errorf("session of somebody else: %v", err)
	}
	if _, err := chat.Ask(t.Context(), "u", "s", "  "); !errors.Is(err, domain.ErrNoMessage) {
		t.Errorf("nothing said: %v", err)
	}
}

func TestAssistantOnlyOpensPieces(t *testing.T) {
	for path, may := range map[string]bool{
		"/noteManagement/notes/abc-123":                 true,
		"/clubs/1":                                      false,
		"https://evil.example.com":                      false,
		"/noteManagement/notes/abc-123/../../../secret": false,
	} {
		opened := false
		navigate(`{"path":"`+path+`"}`, func(Event) { opened = true })
		if opened != may {
			t.Errorf("%s: %v", path, opened)
		}
	}
}
