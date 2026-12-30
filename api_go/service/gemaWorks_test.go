package service

import (
	"api_go/db"
	"database/sql"
	"reflect"
	"testing"
)

func TestBuildGemaWork(t *testing.T) {
	str := func(v string) sql.NullString { return sql.NullString{String: v, Valid: true} }
	min := func(v int32) sql.NullInt32 { return sql.NullInt32{Int32: v, Valid: true} }

	cases := []struct {
		name                       string
		row                        db.ListEventProgramWorksRow
		composer, arranger, source string
		missing                    []string
	}{
		{"score wins over note",
			db.ListEventProgramWorksRow{ScoreComposer: str("Kees Vlak"), ScoreArranger: str("A"), NoteComposer: str("Other"), NoteArranger: str("B"), DurationMinutes: min(5)},
			"Kees Vlak", "A", "score", []string{}},
		{"score and note are never mixed",
			db.ListEventProgramWorksRow{ScoreComposer: str("Kees Vlak"), NoteComposer: str("Other"), NoteArranger: str("B"), DurationMinutes: min(5)},
			"Kees Vlak", "", "score", []string{"arranger"}},
		{"score without names falls back to note",
			db.ListEventProgramWorksRow{ScoreComposer: str("  "), NoteComposer: str("Other"), NoteArranger: str("B"), DurationMinutes: min(5)},
			"Other", "B", "note", []string{}},
		{"free text, zero duration counts as unknown",
			db.ListEventProgramWorksRow{DurationMinutes: min(0)},
			"", "", "none", []string{"composer", "arranger", "duration"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tc.row.Title = "Stück"
			got := buildGemaWork(3, tc.row)
			deref := func(p *string) string {
				if p == nil {
					return ""
				}
				return *p
			}
			if got.Position != 3 || got.Title != "Stück" || deref(got.Composer) != tc.composer || deref(got.Arranger) != tc.arranger || got.Source != tc.source {
				t.Fatalf("unexpected work: %+v", got)
			}
			if !reflect.DeepEqual(got.Missing, tc.missing) {
				t.Fatalf("missing = %v, want %v", got.Missing, tc.missing)
			}
		})
	}
}
