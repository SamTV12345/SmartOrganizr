package tests

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"testing"

	"github.com/gofiber/fiber/v3"
)

type noteTempo struct {
	Key   string `json:"key"`
	Tempo *struct {
		Bpm         int `json:"bpm"`
		BeatsPerBar int `json:"beatsPerBar"`
	} `json:"tempo"`
}

func putNoteTempo(t *testing.T, app *fiber.App, key string, bpm, beats int) int {
	t.Helper()
	body, _ := json.Marshal(map[string]any{"key": key, "bpm": bpm, "beatsPerBar": beats})
	req, _ := http.NewRequest("PUT", "http://localhost/api/v1/note-tempo", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	res, err := app.Test(req)
	if err != nil {
		t.Fatalf("put tempo: %v", err)
	}
	return res.StatusCode
}

func getNoteTempo(t *testing.T, app *fiber.App, key string) noteTempo {
	t.Helper()
	res := doRequest(t, app, "GET", "http://localhost/api/v1/note-tempo?key="+url.QueryEscape(key))
	raw, _ := io.ReadAll(res.Body)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("get tempo: %d %s", res.StatusCode, string(raw))
	}
	var out noteTempo
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	return out
}

func TestNoteTempoRoundTrip(t *testing.T) {
	app := SetupTest(t)
	key := "part:club-t:score-t:part-t"

	if got := getNoteTempo(t, app, key); got.Tempo != nil {
		t.Fatalf("expected no tempo yet, got %+v", got.Tempo)
	}
	for _, want := range [][2]int{{96, 3}, {144, 6}} { // insert, then overwrite
		if status := putNoteTempo(t, app, key, want[0], want[1]); status != http.StatusNoContent {
			t.Fatalf("put: expected 204, got %d", status)
		}
		got := getNoteTempo(t, app, key)
		if got.Tempo == nil || got.Tempo.Bpm != want[0] || got.Tempo.BeatsPerBar != want[1] {
			t.Fatalf("want %v, got %+v", want, got.Tempo)
		}
	}
	if other := getNoteTempo(t, app, "note-other"); other.Tempo != nil {
		t.Fatalf("other piece must have no tempo, got %+v", other.Tempo)
	}
}

// Tempos are private: another player's row is neither visible nor changed.
func TestNoteTempoIsPrivate(t *testing.T) {
	app := SetupTest(t)
	key := "note-tempo-shared"
	if _, err := testDB.Exec("INSERT INTO user (id, side_bar_collapsed, username) VALUES ('tempo-foreign', 0, 'foreign')"); err != nil {
		t.Fatalf("insert user: %v", err)
	}
	if _, err := testDB.Exec("INSERT INTO note_tempo (user_id, pdf_key, bpm, beats_per_bar) VALUES ('tempo-foreign', ?, 60, 2)", key); err != nil {
		t.Fatalf("insert tempo: %v", err)
	}
	if got := getNoteTempo(t, app, key); got.Tempo != nil {
		t.Fatalf("foreign tempo leaked: %+v", got.Tempo)
	}
	if status := putNoteTempo(t, app, key, 200, 4); status != http.StatusNoContent {
		t.Fatalf("put: expected 204, got %d", status)
	}
	var bpm int
	if err := testDB.QueryRow("SELECT bpm FROM note_tempo WHERE user_id = 'tempo-foreign' AND pdf_key = ?", key).Scan(&bpm); err != nil {
		t.Fatalf("read foreign tempo: %v", err)
	}
	if bpm != 60 {
		t.Fatalf("foreign tempo changed to %d", bpm)
	}
}

func TestNoteTempoValidation(t *testing.T) {
	app := SetupTest(t)
	cases := []struct {
		key        string
		bpm, beats int
	}{
		{"", 120, 4}, {"with space", 120, 4}, {"note-1", 29, 4}, {"note-1", 251, 4}, {"note-1", 120, 0}, {"note-1", 120, 13},
	}
	for _, c := range cases {
		if status := putNoteTempo(t, app, c.key, c.bpm, c.beats); status != http.StatusBadRequest {
			t.Errorf("%+v: expected 400, got %d", c, status)
		}
	}
	if res := doRequest(t, app, "GET", "http://localhost/api/v1/note-tempo"); res.StatusCode != http.StatusBadRequest {
		t.Errorf("get without key: expected 400, got %d", res.StatusCode)
	}
}
