package services

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"

	"api_go/assistant/domain"
	"api_go/kernel"
)

const (
	maxRounds  = 5
	maxHits    = 10
	maxWorking = 5 * time.Minute

	searchTool   = "search_notes"
	navigateTool = "navigate_to"
)

// Event is something that happens while the assistant works: a piece of the answer, a
// search, or a page it opens.
type Event struct {
	Type string // "token", "tool" or "navigate"
	Data map[string]any
}

const systemPrompt = `Du bist der eingebaute Assistent von SmartOrganizr, einer Notenverwaltung für Musikvereine.
Dir stehen zwei Werkzeuge zur Verfügung:
- search_notes(query): durchsucht die Notensammlung des angemeldeten Users nach Titel.
- navigate_to(path): navigiert den Browser des Users zu einer Seite.
Regeln:
- Nutze für jede Suchanfrage search_notes. Erfinde niemals Treffer.
- Genau ein passender Treffer: rufe navigate_to mit "/noteManagement/notes/<id>" auf und bestätige in einem kurzen Satz.
- Mehrere Treffer: liste sie kurz auf (Titel, Komponist) und frage, welcher gemeint ist.
- Kein Treffer: sage das ehrlich.
- Antworte in der Sprache der letzten User-Nachricht. Antworte knapp.`

// Tools says what the assistant may do, in the form the API of OpenAI wants.
var Tools = []map[string]any{
	{
		"type": "function",
		"function": map[string]any{
			"name":        searchTool,
			"description": "Durchsucht die Musiknoten des angemeldeten Users nach einem Suchbegriff im Titel. Gibt maximal 10 Treffer zurück.",
			"parameters": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"query": map[string]any{"type": "string", "description": "Suchbegriff, z.B. ein Werktitel"},
				},
				"required": []string{"query"},
			},
		},
	},
	{
		"type": "function",
		"function": map[string]any{
			"name":        navigateTool,
			"description": "Navigiert den Browser des Users zu einer Seite in SmartOrganizr. Erlaubt sind ausschliesslich Noten-Detailseiten der Form /noteManagement/notes/<id>.",
			"parameters": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"path": map[string]any{"type": "string", "description": "Pfad, z.B. /noteManagement/notes/abc-123"},
				},
				"required": []string{"path"},
			},
		},
	},
}

// run lets the model work until it has an answer. history ends with what the user wants.
func (s *Chat) run(ctx context.Context, user kernel.UserID, history []domain.Message, emit func(Event)) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, maxWorking)
	defer cancel()
	messages := append([]domain.Message{{Role: domain.System, Content: systemPrompt}}, history...)
	var answer strings.Builder
	onText := func(text string) { emit(Event{"token", map[string]any{"text": text}}) }
	for range maxRounds {
		text, calls, err := s.model.Answer(ctx, messages, Tools, onText)
		if err != nil {
			return "", err
		}
		answer.WriteString(text)
		if len(calls) == 0 {
			return answer.String(), nil
		}
		messages = append(messages, domain.Message{Role: domain.Assistant, Content: text, Calls: calls})
		onlyOpensPages := true
		for _, call := range calls {
			messages = append(messages, domain.Message{Role: domain.ToolRole, Content: s.use(ctx, user, call, emit), CallID: call.ID, Tool: call.Tool})
			onlyOpensPages = onlyOpensPages && call.Tool == navigateTool
		}
		// Opening a page tells the model nothing. Asked again, it would only do so again.
		if onlyOpensPages && answer.Len() > 0 {
			break
		}
	}
	// The user has already read what there is, so it counts as the answer.
	if answer.Len() > 0 {
		return answer.String(), nil
	}
	return "", fmt.Errorf("no answer after %d rounds", maxRounds)
}

// use returns JSON for the model, also if something is wrong, so that it can react.
func (s *Chat) use(ctx context.Context, user kernel.UserID, call domain.Call, emit func(Event)) string {
	switch call.Tool {
	case searchTool:
		return s.search(ctx, user, call.Arguments, emit)
	case navigateTool:
		return navigate(call.Arguments, emit)
	}
	return `{"error":"unknown tool"}`
}

func (s *Chat) search(ctx context.Context, user kernel.UserID, arguments string, emit func(Event)) string {
	var wanted struct {
		Query string `json:"query"`
	}
	if err := json.Unmarshal([]byte(arguments), &wanted); err != nil || strings.TrimSpace(wanted.Query) == "" {
		return `{"error":"invalid arguments, expected {\"query\": string}"}`
	}
	emit(Event{"tool", map[string]any{"status": wanted.Query}})
	hits, total, err := s.notes.Search(ctx, user, wanted.Query)
	if err != nil {
		s.log.Warnf("assistant searches: %v", err)
		return `{"error":"search failed"}`
	}
	result, err := json.Marshal(map[string]any{"results": hits[:min(len(hits), maxHits)], "total": total})
	if err != nil {
		return `{"error":"search failed"}`
	}
	return string(result)
}

// notePage is the only kind of page the assistant may open.
var notePage = regexp.MustCompile(`^/noteManagement/notes/[A-Za-z0-9-]+$`)

func navigate(arguments string, emit func(Event)) string {
	var wanted struct {
		Path string `json:"path"`
	}
	if err := json.Unmarshal([]byte(arguments), &wanted); err != nil || !notePage.MatchString(wanted.Path) {
		return `{"error":"path not allowed; only /noteManagement/notes/<id> is permitted"}`
	}
	emit(Event{"navigate", map[string]any{"path": wanted.Path}})
	return `{"ok":"navigation triggered"}`
}
