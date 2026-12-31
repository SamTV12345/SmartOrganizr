package domain

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"api_go/kernel"
)

func day(d int) time.Time     { return time.Date(2027, 3, d, 0, 0, 0, 0, time.UTC) }
func evening(d int) time.Time { return day(d).Add(19 * time.Hour) }

func TestVisibility(t *testing.T) {
	flutist := Member{User: "flutist", Section: "flutes"}
	plain := Member{User: "viewer"}
	manager := Member{User: "viewer", Manages: true}
	authorized := Member{User: "viewer", Authorized: true}
	leader := func(section kernel.SectionID) Member {
		return Member{User: "viewer", Section: section, LeadsSection: true}
	}
	for _, c := range []struct {
		visibility Visibility
		viewer     Member
		other      Member
		want       bool
	}{
		{"all-members", plain, flutist, true},
		{"all", plain, flutist, true}, // what old clubs have
		{"", plain, flutist, true},
		{"leaders-and-authorized", plain, flutist, false},
		{"leaders-and-authorized", manager, flutist, true},
		{"leaders-and-authorized", authorized, flutist, true},
		{"only-authorized", plain, flutist, false},
		{"only-authorized", manager, flutist, false},
		{"only-authorized", authorized, flutist, true},
		{"managers", authorized, flutist, false},
		{"managers", manager, flutist, true},
		{"section", manager, flutist, true},
		{"section", leader("flutes"), flutist, true},
		{"section", leader("clarinets"), flutist, false},
		{"section", Member{User: "viewer", Section: "flutes"}, flutist, false},
		{"section", leader("flutes"), Member{User: "row"}, false},
		{"section", leader(""), Member{User: "row"}, false},
		{"self", manager, flutist, false},
		{"self", flutist, flutist, true},
		{"unknown", authorized, flutist, false},
		{"unknown", manager, flutist, true},
	} {
		if got := c.visibility.Shows(c.viewer, c.other); got != c.want {
			t.Errorf("%q shows %+v to %+v: %v", c.visibility, c.other, c.viewer, got)
		}
	}
}

func TestStatusOfSection(t *testing.T) {
	for name, c := range map[string]struct {
		minimum          *int
		yes, maybe, open int
		want             LineupStatus
	}{
		"no minimum":               {nil, 0, 0, 0, LineupUnchecked},
		"just enough":              {new(2), 2, 0, 0, LineupOK},
		"more than enough":         {new(2), 3, 0, 5, LineupOK},
		"enough with maybe":        {new(2), 1, 1, 0, LineupUnsure},
		"enough with open answers": {new(2), 0, 0, 2, LineupUnsure},
		"one too few":              {new(3), 1, 1, 0, LineupMissing},
		"no members":               {new(1), 0, 0, 0, LineupMissing},
		"more than there are":      {new(5), 3, 0, 1, LineupMissing},
	} {
		if got := statusOf(c.minimum, c.yes, c.maybe, c.open); got != c.want {
			t.Errorf("%s: %q", name, got)
		}
	}
}

func TestAnswerCountsMoreThanAbsence(t *testing.T) {
	sections, roster := []Section{{ID: "horn"}}, []Member{{User: "h", Section: "horn"}}
	away := AbsencesByUser([]Absence{{User: "h", From: day(1), To: day(5)}})
	for name, c := range map[string]struct {
		answer   Status
		absences AbsentMembers
		start    time.Time
		want     Status
	}{
		"nothing said":            {"", nil, evening(3), Open},
		"away":                    {"", away, evening(3), Absent},
		"yes although away":       {Yes, away, evening(3), Yes},
		"maybe although away":     {Maybe, away, evening(3), Maybe},
		"no":                      {No, away, evening(3), No},
		"first day":               {"", away, evening(1), Absent},
		"evening of the last day": {"", away, evening(5), Absent},
		"the day after":           {"", away, day(6), Open},
	} {
		var answers []Answer
		if c.answer != "" {
			answers = []Answer{{User: "h", Status: c.answer}}
		}
		lineup := Event{Start: c.start}.Lineup(sections, roster, answers, c.absences)
		if got := lineup.Sections[0].Answers["h"]; got != c.want {
			t.Errorf("%s: %q", name, got)
		}
	}
}

func TestLineupCountsEverybodyOnce(t *testing.T) {
	sections := []Section{{ID: "horn", MinLineup: new(2)}, {ID: "tuba", MinLineup: new(1)}, {ID: "drums"}}
	roster := []Member{{User: "h1", Section: "horn"}, {User: "h2", Section: "horn"}, {User: "t1", Section: "tuba"}, {User: "x"}}
	absences := AbsencesByUser([]Absence{
		{User: "t1", From: day(1), To: day(9)}, {User: "t1", From: day(2), To: day(4)}, {User: "h2", From: day(1), To: day(9)},
	})
	answers := []Answer{{User: "h1", Status: Yes}, {User: "h2", Status: No}, {User: "gone", Status: Yes}}

	lineup := Event{Start: evening(3)}.Lineup(sections, roster, answers, absences)
	if len(lineup.Sections) != 3 || lineup.Unassigned != 1 {
		t.Fatalf("%+v", lineup)
	}
	horn, tuba, drums := lineup.Sections[0], lineup.Sections[1], lineup.Sections[2]
	if horn.Yes != 1 || horn.No != 1 || horn.Open != 0 || horn.Status != LineupMissing {
		t.Errorf("horn: %+v", horn)
	}
	if tuba.No != 1 || tuba.Open != 0 || tuba.Status != LineupMissing {
		t.Errorf("tuba: %+v", tuba)
	}
	if drums.Status != LineupUnchecked || len(drums.Answers) != 0 {
		t.Errorf("drums: %+v", drums)
	}

	own := Event{Start: evening(3), Section: "horn"}.Lineup(sections, roster, answers, nil)
	if len(own.Sections) != 1 || own.Sections[0].Section.ID != "horn" || own.Unassigned != 0 {
		t.Errorf("rehearsal of a section: %+v", own)
	}
}

func TestOccurrences(t *testing.T) {
	event := Event{Start: evening(3), End: new(evening(3).Add(2 * time.Hour))}
	sections, roster := []Section{{ID: "tuba", MinLineup: new(1)}}, []Member{{User: "t", Section: "tuba"}}
	away := AbsencesByUser([]Absence{{User: "t", From: day(8), To: day(14)}})

	events, err := Repeat{"weekly", evening(17)}.Occurrences(event)
	if err != nil || len(events) != 3 {
		t.Fatalf("%d events, %v", len(events), err)
	}
	for i, want := range []LineupStatus{LineupUnsure, LineupMissing, LineupUnsure} {
		if got := events[i].Lineup(sections, roster, nil, away).Sections[0].Status; got != want {
			t.Errorf("event %d: %q", i, got)
		}
		if events[i].End.Sub(events[i].Start) != 2*time.Hour {
			t.Errorf("event %d ends %v", i, events[i].End)
		}
	}
	for want, repeat := range map[error]Repeat{
		ErrRepeat:         {"DAILY", evening(17)},
		ErrRepeatTooEarly: {"WEEKLY", evening(3)},
		ErrRepeatTooOften: {"WEEKLY", evening(3).AddDate(2, 0, 0)},
	} {
		if _, err := repeat.Occurrences(event); !errors.Is(err, want) {
			t.Errorf("%+v: %v", repeat, err)
		}
	}
}

func TestWhatHappenedToEvent(t *testing.T) {
	before := Event{Start: evening(3), Location: "Hall"}
	for want, change := range map[Happening]func(*Event){
		Nothing:   func(e *Event) { e.Title, e.Location = "Another name", " Hall " },
		Relocated: func(e *Event) { e.Location = "Church" },
		Moved:     func(e *Event) { e.Start, e.Location = evening(4), "Church" },
	} {
		after := before
		change(&after)
		if got := after.Since(before); got != want {
			t.Errorf("%+v: %v, want %v", after, got, want)
		}
	}
	after := before
	after.End = new(evening(4))
	if after.Since(before) != Moved {
		t.Error("a new end is another time")
	}
}

func TestNewWork(t *testing.T) {
	for name, c := range map[string]struct {
		score, piece               Credits
		minutes                    int
		composer, arranger, source string
		missing                    []string
	}{
		"the archive counts first": {Credits{"Kees Vlak", "A"}, Credits{"Other", "B"}, 5, "Kees Vlak", "A", "score", []string{}},
		"sources are never mixed":  {Credits{"Kees Vlak", ""}, Credits{"Other", "B"}, 5, "Kees Vlak", "", "score", []string{"arranger"}},
		"archive without names":    {Credits{"  ", ""}, Credits{"Other", "B"}, 5, "Other", "B", "note", []string{}},
		"only a title":             {Credits{}, Credits{}, 0, "", "", "none", []string{"composer", "arranger", "duration"}},
	} {
		got := NewWork(Entry{Minutes: &c.minutes}, c.score, c.piece)
		if got.Composer != c.composer || got.Arranger != c.arranger || got.Source != c.source || !reflect.DeepEqual(got.Missing, c.missing) {
			t.Errorf("%s: %+v", name, got)
		}
	}
}

func TestNormalizeTitle(t *testing.T) {
	for title, want := range map[string]string{
		"Böhmischer Traum":     "bohmischer traum",
		"  Abel   Tasman ":     "abel tasman",
		"Florentiner Marsch!":  "florentiner marsch",
		"Straßen (op. 5)":      "strassen op 5",
		"!!!":                  "",
		"Café Olé – Señor Çem": "cafe ole senor cem",
	} {
		if got := NormalizeTitle(title); got != want {
			t.Errorf("%q: %q", title, got)
		}
	}
}

func TestPlaylistFindsOwnPieces(t *testing.T) {
	own := []Piece{
		{ID: "1", Name: "Abel Tasman", HasPDF: true},
		{ID: "2", Name: "Böhmischer Traum", Wikidata: "Q42"},
		{ID: "3", Name: "Böhmischer Traum (2. Stimme)", Wikidata: "Q42", HasPDF: true},
		{ID: "4", Name: "Florentiner Marsch"},
		{ID: "5", Name: "florentiner marsch", HasPDF: true},
	}
	sources := map[kernel.NoteID]Piece{"other-9": {Wikidata: "Q42"}, "other-1": {Wikidata: "Q999"}}
	program := []Entry{
		{Title: "Abel Tasman", Note: "1"},
		{Title: "Böhm. Traum", Note: "other-9"},
		{Title: "Florentiner Marsch!", Note: "other-7"},
		{Title: "Speech"},
		{Title: "abel tasman", Note: "other-1"},
	}
	want := []struct {
		own   kernel.NoteID
		match Match
	}{{"1", MatchOwn}, {"3", MatchWikidata}, {"5", MatchTitle}, {"", MatchNone}, {"1", MatchTitle}}
	for i, item := range Playlist(program, sources, own, nil) {
		if item.Own != want[i].own || item.Match != want[i].match || item.Playable != (want[i].own != "") {
			t.Errorf("%s: %+v", program[i].Title, item)
		}
	}
	if got := Playlist(program[:1], nil, nil, nil); len(got) != 1 || got[0].Match != MatchNone || got[0].Own != "" {
		t.Errorf("empty library: %+v", got)
	}
}

func TestPlaylistPrefersPartOfArchive(t *testing.T) {
	clarinet := ScorePart{ID: "kl1", Name: "1. Klarinette", OwnSection: true}
	options := []ScorePart{clarinet, {ID: "tuba"}}
	selections := map[kernel.ScoreID]Selection{"mine": {&clarinet, options}, "no-fit": {nil, options}}
	own := []Piece{{ID: "1", Name: "March", HasPDF: true}}
	for name, c := range map[string]struct {
		entry Entry
		match Match
		own   kernel.NoteID
		parts int
	}{
		"part instead of the own piece":  {Entry{Title: "March", Score: "mine"}, MatchPart, "", 2},
		"no part, but an own piece":      {Entry{Title: "March", Score: "no-fit"}, MatchTitle, "1", 2},
		"neither a part nor a piece":     {Entry{Title: "Waltz", Score: "no-fit"}, MatchChoosePart, "", 2},
		"the archive has no parts of it": {Entry{Title: "Waltz", Score: "empty"}, MatchNone, "", 0},
		"not in the archive":             {Entry{Title: "Waltz"}, MatchNone, "", 0},
	} {
		got := Playlist([]Entry{c.entry}, nil, own, selections)[0]
		if got.Match != c.match || got.Own != c.own || len(got.Parts) != c.parts || (got.Part != nil) != (c.match == MatchPart) {
			t.Errorf("%s: %+v", name, got)
		}
	}
}

func TestHintBars(t *testing.T) {
	for _, c := range []struct {
		from, to *int
		ok       bool
	}{
		{nil, nil, true}, {new(40), nil, true}, {new(40), new(64), true}, {new(40), new(40), true},
		{new(64), new(40), false}, {nil, new(40), false}, {new(0), new(4), false}, {new(-3), nil, false}, {new(1), new(10000), false},
	} {
		if _, err := NewHint(Hint{Title: "March", BarFrom: c.from, BarTo: c.to}, ""); (err == nil) != c.ok {
			t.Errorf("%v-%v: %v", c.from, c.to, err)
		}
	}
	if hint, err := NewHint(Hint{Title: " ", Text: " slower "}, "March"); err != nil || hint.Title != "March" || hint.Text != "slower" {
		t.Errorf("title of the score: %+v %v", hint, err)
	}
}

func TestPlaceOfHint(t *testing.T) {
	playlist := []PlaylistItem{
		{Entry: Entry{Title: "Ansage"}, Match: MatchNone},
		{Entry: Entry{Title: "Böhmischer Traum"}, Match: MatchTitle, Playable: true},
		{Entry: Entry{Title: "Abel Tasman (gekürzt)", Score: "s1"}, Match: MatchPart, Playable: true},
		{Entry: Entry{Title: "Florentiner", Score: "s2"}, Match: MatchChoosePart},
		{Entry: Entry{Title: "Ohne PDF"}, Match: MatchOwn},
	}
	for name, c := range map[string]struct {
		score kernel.ScoreID
		title string
		want  int
	}{
		"same score, other title":       {"s1", "Abel Tasman", 3},
		"same title":                    {"", "bohmischer traum", 2},
		"parts to choose from":          {"s2", "Florentiner", 4},
		"no PDF":                        {"", "Ohne PDF", 0},
		"nothing to play":               {"", "Ansage", 0},
		"same title of another score":   {"s9", "Florentiner", 0},
		"the program has only the name": {"s9", "Böhmischer Traum", 2},
		"not played":                    {"", "Radetzky", 0},
	} {
		if got := (Hint{Score: c.score, Title: c.title}).PlaceIn(playlist); got != c.want {
			t.Errorf("%s: %d", name, got)
		}
	}
}

func TestOrderOfHintsIsComplete(t *testing.T) {
	hints := []Hint{{ID: "a"}, {ID: "b"}}
	for order, ok := range map[string]bool{"b a": true, "a": false, "a a": false, "a b c": false} {
		if err := CheckOrder(hints, strings.Fields(order)); (err == nil) != ok {
			t.Errorf("%s: %v", order, err)
		}
	}
}

func TestWhoIsReminded(t *testing.T) {
	now := time.Date(2026, 11, 5, 18, 0, 0, 0, time.UTC)
	event := Event{Start: now.AddDate(0, 0, 2), Section: "brass"}
	roster := []Member{
		{User: "never", Section: "brass"}, {User: "recent", Section: "brass"}, {User: "old", Section: "brass"},
		{User: "answered", Section: "brass"}, {User: "away", Section: "brass"}, {User: "wood", Section: "wood"},
	}
	reminded := map[kernel.UserID]time.Time{"recent": now.Add(-2 * time.Hour), "old": now.Add(-13 * time.Hour)}
	away := AbsencesByUser([]Absence{{User: "away", From: event.Start, To: event.Start}})
	for byHand, want := range map[bool]string{false: "never", true: "never old"} {
		var got []string
		for _, member := range event.ToRemind(roster, []Answer{{User: "answered", Status: Maybe}}, away, reminded, byHand, now) {
			got = append(got, string(member.User))
		}
		if strings.Join(got, " ") != want {
			t.Errorf("by hand %v: %v", byHand, got)
		}
	}
	for hours, ok := range map[int]bool{0: false, 1: true, 336: true, 337: false, -5: false} {
		if err := CheckReminderHours(&hours); (err == nil) != ok {
			t.Errorf("%d hours: %v", hours, err)
		}
	}
}

func TestLinkOfHelperEnds(t *testing.T) {
	start := time.Date(2027, 5, 1, 18, 0, 0, 0, time.UTC)
	end := start.Add(3 * time.Hour)
	for name, c := range map[string]struct {
		end  *time.Time
		over time.Time
	}{
		"with the event":            {&end, end},
		"a day later without end":   {nil, start.Add(24 * time.Hour)},
		"an end before the start":   {new(start.Add(-time.Hour)), start.Add(24 * time.Hour)},
		"an end that is the start":  {&start, start.Add(24 * time.Hour)},
		"an end after several days": {new(start.AddDate(0, 0, 3)), start.AddDate(0, 0, 3)},
	} {
		event := Event{Start: start, End: c.end}
		if event.IsOverForHelpers(c.over.Add(-time.Second)) || !event.IsOverForHelpers(c.over) {
			t.Errorf("%s: not over at %v", name, c.over)
		}
	}
	event := Event{Start: start}
	if !event.TakesAnswers(start.Add(-time.Second)) || event.TakesAnswers(start) || (Event{Start: start, Cancelled: true}).TakesAnswers(start.Add(-time.Hour)) {
		t.Error("answers count until the start and never for cancelled events")
	}
}

func TestNewRequest(t *testing.T) {
	parts := map[kernel.PartID]bool{"horn": true}
	valid := Request{Name: " " + strings.Repeat("ü", maxName) + " ", Instrument: "Horn", Email: "a@example.org", Parts: []kernel.PartID{"horn", "horn"}}
	if got, err := NewRequest(valid, parts); err != nil || len(got.Parts) != 1 || got.Status != RequestOpen {
		t.Errorf("%+v %v", got, err)
	}
	for name, c := range map[string]struct {
		change func(*Request)
		want   error
	}{
		"no name":              {func(r *Request) { r.Name = " " }, ErrRequestInput},
		"long name":            {func(r *Request) { r.Name = strings.Repeat("a", maxName+1) }, ErrRequestInput},
		"name in address":      {func(r *Request) { r.Email = "Name <a@example.org>" }, ErrRequestEmail},
		"second header":        {func(r *Request) { r.Email = "a@example.org\r\nBcc: b@example.org" }, ErrRequestEmail},
		"no address":           {func(r *Request) { r.Email = "nope" }, ErrRequestEmail},
		"part of another club": {func(r *Request) { r.Parts = []kernel.PartID{"tuba"} }, ErrRequestPart},
	} {
		request := valid
		c.change(&request)
		if _, err := NewRequest(request, parts); !errors.Is(err, c.want) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestStatusOfAppointment(t *testing.T) {
	for title, want := range map[string]struct {
		title  string
		status AppointmentStatus
	}{
		"(+) Concert": {"Concert", Accepted}, "(-) Concert": {"Concert", Declined},
		"(?) Concert": {"Concert", Unsure}, "Concert": {"Concert", Unanswered},
	} {
		if got, status := (Appointment{Title: title}).Status(); got != want.title || status != want.status {
			t.Errorf("%q: %q %v", title, got, status)
		}
	}
}

func TestStatsAddUpOwnSection(t *testing.T) {
	counts := EventCounts{
		Held: map[kernel.SectionID]Count{"": {10, 4}, "flutes": {5, 1}, "brass": {99, 99}},
		Attended: map[kernel.UserID]map[kernel.SectionID]Count{
			"a": {"": {8, 4}, "flutes": {5, 1}, "brass": {3, 3}}, // was in the brass once
		},
	}
	members, sections := counts.Stats([]Member{{User: "a", Section: "flutes"}, {User: "b", Section: "flutes"}, {User: "c"}})
	if members[0].Eligible != (Count{15, 5}) || members[0].Attended != (Count{13, 5}) || members[2].Eligible != (Count{10, 4}) {
		t.Errorf("%+v", members)
	}
	if len(sections) != 2 || sections[0].Members != 2 || sections[0].Eligible != (Count{30, 10}) {
		t.Errorf("%+v", sections)
	}
}
