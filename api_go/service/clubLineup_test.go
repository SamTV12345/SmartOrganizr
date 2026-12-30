package service

import (
	"testing"
	"time"
)

func lineupMin(n int) *int { return &n }

func lineupDay(day int) time.Time { return time.Date(2026, 8, day, 0, 0, 0, 0, time.UTC) }

// An evening event, so the time of day must not matter for absences.
func lineupEvening(day int) time.Time { return lineupDay(day).Add(19 * time.Hour) }

func TestLineupStatus(t *testing.T) {
	cases := []struct {
		name             string
		min              *int
		yes, maybe, open int
		want             string
	}{
		{"no minimum", nil, 0, 0, 0, ""},
		{"exactly reached", lineupMin(2), 2, 0, 0, LineupOK},
		{"exceeded", lineupMin(2), 3, 0, 5, LineupOK},
		{"reachable with maybe", lineupMin(2), 1, 1, 0, LineupUnsure},
		{"reachable with open", lineupMin(2), 0, 0, 2, LineupUnsure},
		{"one short", lineupMin(3), 1, 1, 0, LineupMissing},
		{"no members", lineupMin(1), 0, 0, 0, LineupMissing},
		{"minimum above section size", lineupMin(5), 3, 0, 1, LineupMissing},
	}
	for _, c := range cases {
		if got := LineupStatus(c.min, c.yes, c.maybe, c.open); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

func TestLineupAnswer(t *testing.T) {
	away := []LineupAbsence{{Start: lineupDay(1), End: lineupDay(5)}}
	cases := []struct {
		name     string
		response string
		absences []LineupAbsence
		start    time.Time
		want     string
	}{
		{"open", "", nil, lineupEvening(3), LineupOpen},
		{"absent", "", away, lineupEvening(3), LineupAbsent},
		{"yes beats absence", "YES", away, lineupEvening(3), LineupYes},
		{"maybe beats absence", "MAYBE", away, lineupEvening(3), LineupMaybe},
		{"no stays no", "NO", away, lineupEvening(3), LineupNo},
		{"first day", "", away, lineupEvening(1), LineupAbsent},
		{"last day in the evening", "", away, lineupEvening(5), LineupAbsent},
		{"day after", "", away, lineupDay(6), LineupOpen},
	}
	for _, c := range cases {
		if got := LineupAnswer(c.response, c.absences, c.start); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

func TestBuildLineupCountsEachMemberOnce(t *testing.T) {
	sections := []LineupSection{{ID: "horn", MinLineup: lineupMin(2)}, {ID: "tuba", MinLineup: lineupMin(1)}, {ID: "drums"}}
	members := []LineupMember{
		{UserID: "h1", SectionID: "horn"}, {UserID: "h2", SectionID: "horn"},
		{UserID: "t1", SectionID: "tuba"}, {UserID: "x"},
	}
	// Two overlapping absences and a declined response must still be one member;
	// "gone" left the club after answering.
	absences := map[string][]LineupAbsence{
		"t1": {{Start: lineupDay(1), End: lineupDay(9)}, {Start: lineupDay(2), End: lineupDay(4)}},
		"h2": {{Start: lineupDay(1), End: lineupDay(9)}},
	}
	responses := map[string]string{"h1": "YES", "h2": "NO", "gone": "YES"}

	got, unassigned := BuildLineup(LineupEvent{Start: lineupEvening(3)}, sections, members, responses, absences)
	if len(got) != 3 || unassigned != 1 {
		t.Fatalf("got %d sections, %d unassigned", len(got), unassigned)
	}
	horn, tuba, drums := got[0], got[1], got[2]
	if horn.Yes != 1 || horn.No != 1 || horn.Open != 0 || horn.Status != LineupMissing {
		t.Errorf("horn: %+v", horn)
	}
	if tuba.No != 1 || tuba.Open != 0 || tuba.Status != LineupMissing || tuba.Answers["t1"] != LineupAbsent {
		t.Errorf("tuba: %+v", tuba)
	}
	if drums.Status != "" || len(drums.Answers) != 0 {
		t.Errorf("drums: %+v", drums)
	}
}

func TestBuildLineupSectionEvent(t *testing.T) {
	sections := []LineupSection{{ID: "horn", MinLineup: lineupMin(1)}, {ID: "tuba", MinLineup: lineupMin(1)}}
	members := []LineupMember{{UserID: "h1", SectionID: "horn"}, {UserID: "t1", SectionID: "tuba"}, {UserID: "x"}}
	got, unassigned := BuildLineup(LineupEvent{SectionID: "horn", Start: lineupEvening(3)}, sections, members,
		map[string]string{"h1": "YES", "t1": "NO"}, nil)
	if len(got) != 1 || got[0].Section.ID != "horn" || got[0].Status != LineupOK || got[0].No != 0 {
		t.Fatalf("section event must only check its own section: %+v", got)
	}
	if unassigned != 0 {
		t.Fatalf("section event must not report unassigned members, got %d", unassigned)
	}
}

// Occurrences of a series are independent: an absence only hits its own dates.
func TestBuildLineupSeries(t *testing.T) {
	sections := []LineupSection{{ID: "tuba", MinLineup: lineupMin(1)}}
	members := []LineupMember{{UserID: "t1", SectionID: "tuba"}}
	absences := map[string][]LineupAbsence{"t1": {{Start: lineupDay(8), End: lineupDay(14)}}}
	starts, err := seriesOccurrenceStarts(lineupEvening(3), "WEEKLY", lineupEvening(17))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{LineupUnsure, LineupMissing, LineupUnsure}
	if len(starts) != len(want) {
		t.Fatalf("expected %d occurrences, got %d", len(want), len(starts))
	}
	for i, start := range starts {
		got, _ := BuildLineup(LineupEvent{Start: start}, sections, members, nil, absences)
		if got[0].Status != want[i] {
			t.Errorf("occurrence %d: got %q, want %q", i, got[0].Status, want[i])
		}
	}
}
