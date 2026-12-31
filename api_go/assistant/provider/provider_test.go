package provider

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"api_go/assistant/domain"
)

func TestAI_Configured(t *testing.T) {
	if New("https://x", "", "m").Configured() {
		t.Error("expected Configured=false when token is empty")
	}
	if !New("https://x", "tok", "m").Configured() {
		t.Error("expected Configured=true when token is set")
	}
}

func TestAI_IdentifyMusic_ParsesPlainJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/chat/completions" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Write([]byte(chatCompletionsBody(`{"title":"Armenian Dances","composer":"Alfred Reed","arranger":"","confidence":0.95}`)))
	}))
	defer srv.Close()

	ai := New(srv.URL, "tok", "pixtral-12b-2409")
	id, err := ai.Identify(t.Context(), "dGVzdA==", "image/jpeg")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if id.Title != "Armenian Dances" || id.Composer != "Alfred Reed" || id.Confidence < 0.9 {
		t.Errorf("unexpected identification: %+v", id)
	}
}

func TestAI_IdentifyMusic_FlattensArrayComposerToFirstName(t *testing.T) {
	// Real-world Pixtral response when a medley has multiple composers.
	// We collapse to the first name so author dedup is reliable.
	content := `{"title":"A Tribute to Amy Winehouse","composer":["Amy Winehouse","Mark Ronson","Sean Payne"],"arranger":"Peter Kleine Schaars","confidence":0.98}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(chatCompletionsBody(content)))
	}))
	defer srv.Close()

	ai := New(srv.URL, "tok", "pixtral-12b-2409")
	id, err := ai.Identify(t.Context(), "dGVzdA==", "image/jpeg")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if id.Composer != "Amy Winehouse" {
		t.Errorf("expected single composer 'Amy Winehouse', got %q", id.Composer)
	}
	if id.Arranger != "Peter Kleine Schaars" {
		t.Errorf("expected arranger string preserved, got %q", id.Arranger)
	}
}

func TestNormalizePersonName(t *testing.T) {
	cases := map[string]string{
		"":                        "",
		"Wolfgang Amadeus Mozart": "Wolfgang Amadeus Mozart",
		"Amy Winehouse (You Know I'm No Good, Rehab)": "Amy Winehouse",
		"Amy Winehouse / Mark Ronson":                 "Amy Winehouse",
		"Andersson, Ulvaeus":                          "Andersson",
		"Lennon & McCartney":                          "Lennon",
		"Bach und Söhne":                              "Bach",
		"Sondheim; Bernstein":                         "Sondheim",
		"Reed and Jenkins":                            "Reed",
		"  Peter Kleine Schaars  ":                    "Peter Kleine Schaars",
		// Capitalization normalisation
		"JOHANNES BRAHMS":     "Johannes Brahms",
		"johannes brahms":     "Johannes Brahms",
		"DIE TOTEN HOSEN":     "Die Toten Hosen",
		"ABBA":                "Abba",
		"j.s. bach":           "J.S. Bach",
		"jean-baptiste lully": "Jean-Baptiste Lully",
		"o'brien":             "O'Brien",
		"MÜLLER":              "Müller",
	}
	for in, want := range cases {
		if got := normalizePersonName(in); got != want {
			t.Errorf("normalizePersonName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestAI_IdentifyMusic_RepairsExcelStyleQuotes(t *testing.T) {
	// Real-world Pixtral output that broke standard JSON parsing — it
	// used "" as escape inside the title string instead of \".
	content := "{\n  \"title\": \"GRAN FINALE - ATTO II dall'opera \"\"Aida\"\"\",\n  \"composer\": \"Giuseppe Verdi\",\n  \"arranger\": \"Franco Cesarini\",\n  \"confidence\": 0.95,\n  \"notes\": \"Aus der Oper Aida.\"\n}"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(chatCompletionsBody(content)))
	}))
	defer srv.Close()

	ai := New(srv.URL, "tok", "pixtral-12b-2409")
	id, err := ai.Identify(t.Context(), "dGVzdA==", "image/jpeg")
	if err != nil {
		t.Fatalf("expected repair to succeed, got: %v", err)
	}
	if !strings.Contains(id.Title, "Aida") || strings.Contains(id.Title, `""`) {
		t.Errorf("expected repaired title with single Aida, got %q", id.Title)
	}
	if id.Composer != "Giuseppe Verdi" {
		t.Errorf("composer mismatch: %q", id.Composer)
	}
	if id.Arranger != "Franco Cesarini" {
		t.Errorf("arranger mismatch: %q", id.Arranger)
	}
}

func TestAI_IdentifyMusic_PreservesEmptyArrangerThroughRepair(t *testing.T) {
	// If repair runs, it must not destroy legitimate empty-string values.
	content := "{\n  \"title\": \"Foo \"\"X\"\"\",\n  \"composer\": \"Bach\",\n  \"arranger\": \"\",\n  \"confidence\": 0.9\n}"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(chatCompletionsBody(content)))
	}))
	defer srv.Close()

	ai := New(srv.URL, "tok", "pixtral-12b-2409")
	id, err := ai.Identify(t.Context(), "dGVzdA==", "image/jpeg")
	if err != nil {
		t.Fatalf("expected repair to succeed, got: %v", err)
	}
	if id.Arranger != "" {
		t.Errorf("expected empty arranger preserved, got %q", id.Arranger)
	}
}

func TestAI_IdentifyMusic_ParsesJSONInMarkdownFence(t *testing.T) {
	wrapped := "Hier die Antwort:\n\n```json\n" + `{"title":"X","composer":"Y","confidence":0.5}` + "\n```\n"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(chatCompletionsBody(wrapped)))
	}))
	defer srv.Close()

	ai := New(srv.URL, "tok", "pixtral-12b-2409")
	id, err := ai.Identify(t.Context(), "dGVzdA==", "image/jpeg")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if id.Title != "X" || id.Composer != "Y" {
		t.Errorf("expected X/Y after fence stripping, got %+v", id)
	}
}

func TestAI_IdentifyMusic_BadStatusBubblesUp(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(429)
		w.Write([]byte(`{"error":"rate limit"}`))
	}))
	defer srv.Close()

	ai := New(srv.URL, "tok", "pixtral-12b-2409")
	_, err := ai.Identify(t.Context(), "dGVzdA==", "image/jpeg")
	if err == nil {
		t.Fatal("expected error on 429")
	}
}

func TestAI_NotConfigured(t *testing.T) {
	ai := New("https://x", "", "pixtral-12b-2409")
	_, err := ai.Identify(t.Context(), "dGVzdA==", "image/jpeg")
	if err == nil {
		t.Fatal("expected error when token missing")
	}
	if !strings.Contains(err.Error(), "not configured") {
		t.Errorf("unexpected error message: %v", err)
	}
}

func TestAI_SendsBearerAndBodyShape(t *testing.T) {
	var capturedBody []byte
	var capturedAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedAuth = r.Header.Get("Authorization")
		capturedBody, _ = io.ReadAll(r.Body)
		w.Write([]byte(chatCompletionsBody(`{"title":"t","composer":"c","confidence":0.5}`)))
	}))
	defer srv.Close()

	ai := New(srv.URL, "my-token", "pixtral-12b-2409")
	_, _ = ai.Identify(t.Context(), "aGVsbG8=", "image/png")

	if capturedAuth != "Bearer my-token" {
		t.Errorf("expected Bearer my-token, got %q", capturedAuth)
	}
	var req map[string]any
	if err := json.Unmarshal(capturedBody, &req); err != nil {
		t.Fatalf("decode request body: %v", err)
	}
	if req["model"] != "pixtral-12b-2409" {
		t.Errorf("model mismatch: %v", req["model"])
	}
	if !strings.Contains(string(capturedBody), "data:image/png;base64,aGVsbG8=") {
		t.Errorf("expected data: URL in body, got %s", string(capturedBody))
	}
}

func chatCompletionsBody(content string) string {
	envelope := map[string]any{
		"choices": []map[string]any{
			{"message": map[string]any{"role": "assistant", "content": content}},
		},
	}
	b, _ := json.Marshal(envelope)
	return string(b)
}

// The arguments of a tool arrive in pieces.
func TestAnswerJoinsPiecesOfCall(t *testing.T) {
	frames := []string{
		`{"choices":[{"delta":{"content":"Let me "}}]}`,
		`{"choices":[{"delta":{"content":"look.","tool_calls":[{"index":0,"id":"call_1","function":{"name":"search_notes","arguments":"{\"query\":\"Kleine "}}]}}]}`,
		`{"choices":[{"delta":{"tool_calls":[{"index":0,"function":{"arguments":"Nachtmusik\"}"}}]},"finish_reason":"tool_calls"}]}`,
		`[DONE]`,
	}
	var sent string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		sent = string(body)
		w.Header().Set("Content-Type", "text/event-stream")
		for _, frame := range frames {
			_, _ = io.WriteString(w, "data: "+frame+"\n\n")
		}
	}))
	defer server.Close()

	var pieces []string
	history := []domain.Message{
		{Role: domain.Assistant, Calls: []domain.Call{{ID: "call_0", Tool: "search_notes", Arguments: "{}"}}},
		{Role: domain.ToolRole, CallID: "call_0", Tool: "search_notes", Content: "nothing"},
	}
	text, calls, err := New(server.URL, "token", "model").Answer(t.Context(), history, nil, func(piece string) { pieces = append(pieces, piece) })
	if err != nil {
		t.Fatal(err)
	}
	if text != "Let me look." || len(pieces) != 2 {
		t.Errorf("%q %q", text, pieces)
	}
	want := domain.Call{ID: "call_1", Tool: "search_notes", Arguments: `{"query":"Kleine Nachtmusik"}`}
	if len(calls) != 1 || calls[0] != want {
		t.Errorf("%+v", calls)
	}
	if !strings.Contains(sent, `"tool_call_id":"call_0"`) || !strings.Contains(sent, `"tool_calls"`) {
		t.Errorf("the model must see what it did before: %s", sent)
	}
}
