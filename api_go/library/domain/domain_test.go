package domain

import (
	"errors"
	"slices"
	"testing"

	"api_go/kernel"
)

// Opening a piece next to a folder used to crash the server.
func TestNeighboursSkipFolders(t *testing.T) {
	note := func(id kernel.NoteID) Element { return Element{Note: &Note{ID: id}} }
	folder := Element{Folder: &Folder{}}
	elements := []Element{folder, note("a"), folder, note("b"), note("c"), folder}
	name := func(n *Note) kernel.NoteID {
		if n == nil {
			return "-"
		}
		return n.ID
	}
	for _, c := range []struct {
		id, previous, next kernel.NoteID
		index              int
	}{{"a", "-", "b", 1}, {"b", "a", "c", 3}, {"c", "b", "-", 4}} {
		previous, next, index, err := Neighbours(elements, c.id)
		if err != nil || name(previous) != c.previous || name(next) != c.next || index != c.index {
			t.Errorf("%s: %s %s %d %v", c.id, name(previous), name(next), index, err)
		}
	}
	if _, _, _, err := Neighbours(elements, "missing"); !errors.Is(err, ErrNoteNotFound) {
		t.Errorf("missing: %v", err)
	}
}

func TestWorkNamesCoComposers(t *testing.T) {
	work := Work{CoComposers: []Author{{Name: "Björn Ulvaeus"}, {}, {Name: "Stig Anderson"}}}
	if got := work.About(); got != "Co-composed with Björn Ulvaeus, Stig Anderson" {
		t.Errorf("%q", got)
	}
	work.Description = "Song"
	if got := work.About(); got != "Song — Co-composed with Björn Ulvaeus, Stig Anderson" {
		t.Errorf("%q", got)
	}
	if got := (Work{}).About(); got != "" {
		t.Errorf("%q", got)
	}
}

func TestAuthorAmongKnown(t *testing.T) {
	incoming := Author{Wikidata: "Q7349", Name: "Johann Strauss"}
	known := Author{ID: "known", Name: "Johann Strauss", Wikidata: "Q7349"}
	unclear := Author{ID: "unclear", Name: "Johann Strauss"}
	father := Author{ID: "father", Name: "Johann Strauss", Wikidata: "Q123456"}

	if got, err := incoming.Among(&known, []Author{unclear}); err != nil || got == nil || got.ID != "known" {
		t.Errorf("same id: %+v %v", got, err)
	}
	var same SameName
	if _, err := incoming.Among(nil, []Author{unclear, father}); !errors.As(err, &same) || len(same.Candidates) != 1 || same.Candidates[0].ID != "unclear" {
		t.Errorf("same name: %v", err)
	}
	if got, err := incoming.Among(nil, []Author{father}); got != nil || err != nil {
		t.Errorf("somebody else with this name: %+v %v", got, err)
	}
}

func TestSheetTokens(t *testing.T) {
	for text, want := range map[string][]string{
		"Armenian Dances - Flöte 1":  {"armenian", "dances"},
		"BÖHMISCHER TRAUM (Polka)":   {"böhmischer", "traum", "polka"},
		"Trompete 2 in B":            nil,
		"  Kleine   Nachtmusik,  \t": {"kleine", "nachtmusik"},
	} {
		if got := sheetTokens(text); !slices.Equal(got, want) {
			t.Errorf("%q: %v", text, got)
		}
	}
}

func TestMatchScore(t *testing.T) {
	const page = "ARMENIAN DANCES (Part I)\nAlfred Reed\nFlöte 1\n© 1972 Sam Fox Publishing"
	for _, c := range []struct {
		text, name string
		want       int
	}{
		{page, "Armenian Dances", 100},
		{page, "Böhmischer Traum", 0},
		{page, "Armenian Rhapsody", 50},
		{"ARMEN1AN DANCES", "Armenian Dances", 100}, // misread
		{"bern", "born", 0},                         // too short to guess
	} {
		if got := matchScore(c.text, c.name); got != c.want {
			t.Errorf("%q in %q: %d, want %d", c.name, c.text, got, c.want)
		}
	}
}

func TestAlmostEqual(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{{"armenian", "armen1an", true}, {"dances", "dance", true}, {"traum", "trauum", true}, {"polka", "waltz", false}, {"abc", "abcde", false}} {
		if got := almostEqual(c.a, c.b); got != c.want {
			t.Errorf("%s %s: %v", c.a, c.b, got)
		}
	}
}

func TestReportOfSweep(t *testing.T) {
	sweep := Sweep{Folder: "f", Sightings: []Sighting{{Note: "here", Incomplete: true}, {Note: "stray"}}}
	sighted := map[kernel.NoteID]Note{"here": {ID: "here", Folder: "f"}, "stray": {ID: "stray", Folder: "other"}}
	report := sweep.Report(sighted, []Note{{ID: "here", Folder: "f"}, {ID: "lost", Folder: "f"}})
	if len(report.Present) != 1 || len(report.NewHere) != 1 || len(report.Missing) != 1 ||
		report.NewHere[0].ID != "stray" || report.Missing[0].ID != "lost" || !report.Incomplete["here"] {
		t.Errorf("%+v", report)
	}
	if err := sweep.CheckMoves([]kernel.NoteID{"stray"}); err != nil {
		t.Error(err)
	}
	if err := sweep.CheckMoves([]kernel.NoteID{"lost"}); !errors.Is(err, ErrNotSighted) {
		t.Errorf("not found in the folder: %v", err)
	}
}
