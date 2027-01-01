package omr

import (
	"context"
	"os"
	"regexp"
	"strings"
	"testing"
)

// marksOf lists what stands at the notes, measure by measure.
func marksOf(score string) string {
	sign := regexp.MustCompile(`<rehearsal>(.*?)</rehearsal>|<words>(.*?)</words>|<beat-unit>(\w+)</beat-unit>(<beat-unit-dot/>)?<per-minute>(\d+)|<(trill-mark|fermata)/>`)
	var lines []string
	for _, measure := range regexp.MustCompile(`(?s)<measure number="(\d+)".*?</measure>`).FindAllStringSubmatch(score, -1) {
		line := []string{measure[1]}
		for _, m := range sign.FindAllStringSubmatch(measure[0], -1) {
			switch {
			case m[1] != "":
				line = append(line, "["+m[1]+"]")
			case m[2] != "":
				line = append(line, m[2])
			case m[3] != "":
				line = append(line, m[3]+map[bool]string{true: "."}[m[4] != ""]+"="+m[5])
			default:
				line = append(line, m[6])
			}
		}
		if len(line) > 1 {
			lines = append(lines, strings.Join(line, " | "))
		}
	}
	return strings.Join(lines, "\n")
}

func TestRecognizeMarks(t *testing.T) {
	r := recognizer(t)
	photo, err := os.ReadFile("testdata/marks.jpg")
	if err != nil {
		t.Fatal(err)
	}
	score, err := r.Recognize(context.Background(), [][]byte{photo})
	if err != nil {
		t.Fatal(err)
	}
	const want = `1 | Con moto | quarter=132
2 | trill-mark | trill-mark
4 | trill-mark
6 | Solo | trill-mark
7 | trill-mark
8 | [12] | Tutti | trill-mark | trill-mark
9 | trill-mark | trill-mark
10 | poco rit. | fermata
11 | Trio | Slowly, with expression | quarter=72
15 | Cup Mute
16 | trill-mark
17 | open
18 | cresc. poco a poco
19 | accel.
20 | [27] | Vivace | eighth=144
21 | trill-mark
22 | trill-mark
23 | trill-mark | trill-mark | trill-mark
24 | D.C. al Fine`
	if got := marksOf(string(score)); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func levelStaff(top float64) *staff {
	return &staff{points: []crossing{{100, top, top + 40}, {1000, top, top + 40}}, unit: 10, left: 100, right: 1000}
}

func TestStaffOfText(t *testing.T) {
	staves := []*staff{levelStaff(200), levelStaff(400)}
	for name, c := range map[string]struct {
		y     float64
		staff int
		below bool
	}{
		"above the first":            {160, 0, false},
		"far above":                  {60, -1, false},
		"in the staff":               {220, -1, false},
		"right below the first":      {265, 0, true},
		"in the middle of both":      {320, 1, false},
		"above the second":           {370, 1, false},
		"below the last":             {460, 1, true},
		"at the bottom of the paper": {600, -1, false},
	} {
		if i, below := staffOf(staves, textBox{x: 300, y: c.y, w: 100, h: 20}); i != c.staff || below != c.below {
			t.Errorf("%s: %d %v", name, i, below)
		}
	}
}

func TestMarksInText(t *testing.T) {
	page, s := newGray(1100, 500), levelStaff(200)
	for i := range page.pix {
		page.pix[i] = 255
	}
	for text, want := range map[string]string{
		"Grandioso":                 "Grandioso",
		"Grandeur of the Continent": "Grandeur of the Continent",
		"Allegro J= 96":             "quarter=96 Allegro",
		"Con moto (= ca. 120)":      "quarter=120 Con moto",
		"= 68":                      "quarter=68",
		"Tutti tr":                  "trill Tutti",
		"Tutti trm":                 "trill Tutti",
		"tr~":                       "trill",
		"tram":                      "trill",
		"trpoco rit.":               "trill poco rit.",
		"frfrpoco rit.":             "trill trill poco rit.",
		"tra tempo":                 "trill a tempo",
		"tranquillo":                "tranquillo",
		"frei":                      "frei",
		"from the beginning":        "from the beginning",
		"a 2":                       "a 2",
		"mf":                        "",
		"ff":                        "",
		"13":                        "",
		"J":                         "",
		"© 1998 Somebody":           "",
	} {
		places := make([]float64, len([]rune(text)))
		for i := range places {
			places[i] = float64(i+1) / float64(len(places)+1)
		}
		found, _ := page.marksIn(printed{textBox{x: 300, y: 170, w: 150, h: 25}, text, places, 0.95}, s, false, false)
		var got []string
		for _, m := range found {
			switch m.kind {
			case trillMark:
				got = append(got, "trill")
			case tempoMark:
				if m.tempo.unit != "quarter" || m.tempo.dotted {
					t.Errorf("%s: %+v", text, m.tempo)
				}
				got = append(got, "quarter="+regexp.MustCompile(`\d+`).FindString(m.xml()))
			default:
				got = append(got, m.text)
			}
		}
		if strings.Join(got, " ") != want {
			t.Errorf("%q: %q", text, got)
		}
	}
}

func TestHeadingsAreNoMarks(t *testing.T) {
	s := levelStaff(200)
	for text, c := range map[string]struct {
		x, y, h float64
		heading bool
	}{
		"Hymn of the Valley": {550, 60, 60, true},
		"Otto Schwarz":       {950, 130, 25, true},
		"Prelude":            {200, 175, 25, false},
		"Andante cantabile":  {900, 120, 25, false},
	} {
		if got := isHeading(printed{textBox: textBox{x: c.x, y: c.y, w: 100, h: c.h}, text: text}, text, s); got != c.heading {
			t.Errorf("%s: %v", text, got)
		}
	}
}

func TestMarksStandAtNotes(t *testing.T) {
	s := &stripe{unit: 10, left: 20, begin: 100, scale: 1}
	at := func(rhythm string, x float64) symbol { return symbol{rhythm: rhythm, x: x, articulation: empty} }
	symbols := []symbol{at("clef_G2", 30), at("note_4", 100), at("note_4", 200), at("barline", 250), at("note_4", 300), at("note_4", 400)}
	got := s.withMarks(symbols, []mark{
		{kind: trillMark, x: 280 + 5}, {kind: wordsMark, text: "rit. & <dim.>", x: 480 - 5}, {kind: rehearsalMark, text: "B", x: 450}, {kind: wordsMark, text: "Fine", x: 900},
	})
	var order []string
	for _, sym := range got {
		order = append(order, sym.rhythm+regexp.MustCompile(`<(?:words|rehearsal)>.*?<`).FindString(sym.direction))
	}
	want := `clef_G2 note_4 note_4 barline mark<rehearsal>B< note_4 mark<words>rit. &amp; &lt;dim.&gt;< mark<words>Fine< note_4`
	if strings.Join(order, " ") != want {
		t.Errorf("%v", order)
	}
	if symbols[2].articulation != "__trill" {
		t.Errorf("%q", symbols[2].articulation)
	}
}

// A rest over the whole measure used to lose what stands above it.
func TestDirectionsAtRests(t *testing.T) {
	above := func(text string) symbol {
		return symbol{rhythm: markRhythm, direction: mark{kind: wordsMark, text: text}.xml()}
	}
	note := symbol{rhythm: "note_1", pitch: "C5", lift: empty, articulation: empty, slur: empty, position: "upper"}
	bar := symbol{rhythm: "barline"}
	score := string(writeScore([][]symbol{{above("One"), note, bar, above("Two"), {rhythm: "rest_1"}, bar, above("Three"), {rhythm: "rest_8m"}, bar}}))
	if got := marksOf(score); got != "1 | One\n2 | Two\n3 | Three" {
		t.Errorf("%s\n%s", got, score)
	}
}

// A fermata can be right below the note, in the same box as the text.
func TestFermataBelowMetronomeMarkIsNotErased(t *testing.T) {
	text := printed{textBox: textBox{x: 100, y: 50, w: 100, h: 40}, text: "J.=58", places: []float64{0.1, 0.3, 0.5, 0.7, 0.9}}
	for _, box := range text.lettersAround(textBox{x: 62, y: 45, w: 25, h: 35}, 0.5, 10) {
		if box.left() < 90 {
			t.Errorf("erases from %v on", box.left())
		}
	}
	text.text = "Lento J.=58"
	text.textBox = textBox{x: 100, y: 50, w: 200, h: 40}
	if boxes := text.lettersAround(textBox{x: 80, y: 45, w: 25, h: 35}, 0.5, 10); len(boxes) != 2 || boxes[1].right() > 70 {
		t.Errorf("got %v", boxes)
	}
}
