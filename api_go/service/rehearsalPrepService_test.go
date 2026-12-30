package service

import (
	"api_go/controllers/dto"
	"testing"
)

func TestValidateHintBars(t *testing.T) {
	n := func(v int) *int { return &v }
	cases := []struct {
		name     string
		from, to *int
		ok       bool
	}{
		{"none", nil, nil, true},
		{"single", n(40), nil, true},
		{"range", n(40), n(64), true},
		{"same", n(40), n(40), true},
		{"reversed", n(64), n(40), false},
		{"only to", nil, n(40), false},
		{"zero", n(0), n(4), false},
		{"negative", n(-3), nil, false},
		{"too large", n(1), n(10000), false},
	}
	for _, tc := range cases {
		if err := validateHintBars(tc.from, tc.to); (err == nil) != tc.ok {
			t.Errorf("%s: err = %v, want ok = %v", tc.name, err, tc.ok)
		}
	}
}

func TestPlaylistStart(t *testing.T) {
	s := func(v string) *string { return &v }
	playlist := []dto.ClubEventPlaylistItemDto{
		{Title: "Ansage", Match: "none"},
		{Title: "Böhmischer Traum", Match: "title", PdfAvailable: true},
		{Title: "Abel Tasman (gekürzt)", ScoreID: s("s1"), Match: "part", PdfAvailable: true},
		{Title: "Florentiner", ScoreID: s("s2"), Match: "choosePart"},
		{Title: "Ohne PDF", Match: "own"},
	}
	cases := []struct {
		name, score, title string
		want               int
	}{
		{"by score despite other title", "s1", "Abel Tasman", 3},
		{"by normalized title", "", "bohmischer traum", 2},
		{"choosePart is playable", "s2", "Florentiner", 4},
		{"entry without pdf", "", "Ohne PDF", 0},
		{"unmatched free text", "", "Ansage", 0},
		{"same title but another score", "s9", "Florentiner", 0},
		{"score in program only as free title", "s9", "Böhmischer Traum", 2},
		{"not in program", "", "Radetzky", 0},
	}
	for _, tc := range cases {
		if got := playlistStart(tc.score, tc.title, playlist); got != tc.want {
			t.Errorf("%s: got %d, want %d", tc.name, got, tc.want)
		}
	}
}
