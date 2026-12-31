package omr

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"image"
	"image/png"
	"math"
	"os"
	"strings"
	"testing"
)

type scoreXML struct {
	Parts []struct {
		Measures []measureXML `xml:"measure"`
	} `xml:"part"`
}

type measureXML struct {
	Beats     string `xml:"attributes>time>beats"`
	BeatType  string `xml:"attributes>time>beat-type"`
	MultiRest int    `xml:"attributes>measure-style>multiple-rest"`
	Barlines  []struct {
		Location string `xml:"location,attr"`
		Repeat   struct {
			Direction string `xml:"direction,attr"`
		} `xml:"repeat"`
		Ending struct {
			Number string `xml:"number,attr"`
			Type   string `xml:"type,attr"`
		} `xml:"ending"`
	} `xml:"barline"`
	Notes []struct {
		Rest       *struct{}  `xml:"rest"`
		Chord      *struct{}  `xml:"chord"`
		Step       string     `xml:"pitch>step"`
		Alter      int        `xml:"pitch>alter"`
		Octave     string     `xml:"pitch>octave"`
		Duration   int        `xml:"duration"`
		Voice      string     `xml:"voice"`
		Type       string     `xml:"type"`
		Dots       []struct{} `xml:"dot"`
		Accidental string     `xml:"accidental"`
		Beams      []string   `xml:"beam"`
		Actual     int        `xml:"time-modification>actual-notes"`
		Ties       []struct {
			Type string `xml:"type,attr"`
		} `xml:"tie"`
	} `xml:"note"`
}

func parseScore(t *testing.T, score []byte) scoreXML {
	t.Helper()
	var out scoreXML
	if err := xml.Unmarshal(score, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

// short writes measures like "Bb4/4 r/8": pitch / type, with dots; "&" joins chords.
func short(measures []measureXML) string {
	types := map[string]string{"whole": "1", "half": "2", "quarter": "4", "eighth": "8", "16th": "16"}
	var lines []string
	for _, m := range measures {
		var notes []string
		for _, n := range m.Notes {
			name := "r"
			if n.Rest == nil {
				name = n.Step + map[int]string{-1: "b", 1: "#"}[n.Alter] + n.Octave
			}
			if n.Chord != nil {
				notes[len(notes)-1] += "&" + name
				continue
			}
			if n.Type != "" {
				name += "/" + types[n.Type]
			}
			notes = append(notes, name+strings.Repeat(".", len(n.Dots)))
		}
		lines = append(lines, strings.Join(notes, " "))
	}
	return strings.Join(lines, "\n")
}

// music builds what the reading network says from words like "note_4:C5:#:beamStart".
func music(text string) []symbol {
	var result []symbol
	for _, word := range strings.Fields(text) {
		s := symbol{pitch: none, lift: none, articulation: none, slur: none, position: none}
		fields := strings.Split(word, ":")
		s.rhythm = fields[0]
		if s.isTimed() && !s.isMultiRest() {
			s.pitch, s.lift, s.articulation, s.slur, s.position = empty, empty, empty, empty, "upper"
		}
		for i, target := range []*string{&s.rhythm, &s.pitch, &s.lift, &s.slur, &s.position} {
			if i < len(fields) && fields[i] != "" {
				*target = fields[i]
			}
		}
		result = append(result, s)
	}
	return result
}

func write(t *testing.T, text string) []measureXML {
	t.Helper()
	return parseScore(t, writeScore([][]symbol{music(text)})).Parts[0].Measures
}

const start = "clef_G2 keySignature_-2 timeSignature4/4 "

func TestAccidentalsFollowTheKey(t *testing.T) {
	m := write(t, start+"note_4:B4:b note_4:B4 note_4:B4 note_4:F5:# barline note_4:F5 note_4:B4:b note_2:E5:N barline")
	if got := short(m); got != "Bb4/4 B4/4 B4/4 F#5/4\nF5/4 Bb4/4 E5/2" {
		t.Error(got)
	}
	var signs []string
	for _, n := range append(m[0].Notes, m[1].Notes...) {
		signs = append(signs, n.Accidental)
	}
	if got := strings.Join(signs, ","); got != ",natural,,sharp,,,natural" {
		t.Error(got)
	}
}

func TestTiesAndSlurs(t *testing.T) {
	m := write(t, start+"note_2.:F5::slurStart note_4:F5::slurStop barline note_2:F5::slurStart note_2:G5::slurStop barline")
	if ties := m[0].Notes[0].Ties; len(ties) != 1 || ties[0].Type != "start" {
		t.Error("same pitch must be a tie", ties)
	}
	if len(m[1].Notes[0].Ties) != 0 {
		t.Error("another pitch must stay a slur")
	}
}

// The measure before a barline is written before the one behind it.
func TestTiesOverBarlines(t *testing.T) {
	m := write(t, start+"note_1:E5::slurStart barline note_1:E5::slurStart_slurStop barline note_2:E5::slurStop note_2:F5::slurStart barline note_1:G5::slurStop barline")
	var got []string
	for _, measure := range m {
		for _, n := range measure.Notes {
			var ties []string
			for _, tie := range n.Ties {
				ties = append(ties, tie.Type)
			}
			got = append(got, strings.Join(ties, "+"))
		}
	}
	if strings.Join(got, ",") != "start,stop+start,stop,," {
		t.Error(got)
	}
}

func TestRestSign(t *testing.T) {
	const unit = 16
	draw := func(blocks ...[4]float64) *stripe {
		s := &stripe{image: newGray(stripeW, stripeH), top: 96, unit: unit, left: 0, right: 600}
		for i := range s.image.pix {
			s.image.pix[i] = 230
		}
		fill := func(x0, y0, x1, y1 float64) {
			for y := s.top + y0*unit; y < s.top+y1*unit; y++ {
				for x := x0 * unit; x < x1*unit; x++ {
					s.image.pix[int(y)*stripeW+int(x)] = 20
				}
			}
		}
		for line := range 5 {
			fill(0, float64(line)-0.06, 37, float64(line)+0.06)
		}
		for _, b := range blocks {
			fill(b[0], b[1], b[2], b[3])
		}
		return s
	}
	for name, c := range map[string]struct {
		s    *stripe
		want restSign
	}{
		"empty":        {draw(), noRest},
		"whole rest":   {draw([4]float64{9, 1, 10.2, 1.5}), singleRest},
		"bar":          {draw([4]float64{3, 1.6, 17, 2.4}), longRest},
		"two measures": {draw([4]float64{9, 1, 9.6, 2}), longRest},
		"seven":        {draw([4]float64{7, 1, 7.6, 3}, [4]float64{8.6, 1, 9.2, 2}, [4]float64{10.2, 1, 11.4, 1.5}), longRest},
	} {
		if got := c.s.restSign([2]float64{0, 20 * unit}); got != c.want {
			t.Errorf("%s: %d, want %d", name, got, c.want)
		}
	}
}

func TestBeams(t *testing.T) {
	m := write(t, start+"note_8.:F5::beamStart note_16:F5::beamStop note_16:F5::beamStart note_16:F5::beamContinue note_8:F5::beamStop note_2:F5 barline")
	var got []string
	for _, n := range m[0].Notes {
		got = append(got, strings.Join(n.Beams, "+"))
	}
	if s := strings.Join(got, " "); s != "begin end+backward hook begin+begin continue+end end " {
		t.Error(s)
	}
}

func TestRepeatsAndEndings(t *testing.T) {
	m := write(t, start+`note_1:C5 barline repeatStart note_1:D5 barline voltaStart note_1:E5 repeatEnd voltaStop voltaStart note_1:F5 barline
		note_1:G5 bolddoublebarline`)
	var got []string
	for _, measure := range m {
		signs := ""
		for _, b := range measure.Barlines {
			signs += "[" + b.Location + " " + b.Repeat.Direction + b.Ending.Number + b.Ending.Type + "]"
		}
		got = append(got, signs)
	}
	want := []string{"", "[left forward]", "[left 1start][right backward1stop]", "[left 2start][right 2stop]", "[right ]"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("%q", got)
	}
}

func TestRestOverSeveralMeasures(t *testing.T) {
	m := write(t, start+"note_1:C5 barline rest_12m barline note_1:C5 barline")
	if len(m) != 14 || m[1].MultiRest != 12 {
		t.Fatalf("%d measures, %+v", len(m), m[1])
	}
}

func TestVoicesAndChords(t *testing.T) {
	m := write(t, start+`note_2:G5 chord note_4:C5:::upper2 note_4:D5:::upper2 note_2:E5 chord note_2:C5 barline`)
	if got := short(m); got != "G5/2 C5/2&E5 C5/4 D5/4" {
		t.Error(got)
	}
}

func TestTimeSignatureFromTheMeasures(t *testing.T) {
	m := write(t, "clef_G2 keySignature_0 timeSignature/4 note_2.:C5 barline note_4:C5 note_2:C5 barline")
	if m[0].Beats != "3" || m[0].BeatType != "4" {
		t.Error(m[0].Beats, m[0].BeatType)
	}
}

func TestMistakenTriplet(t *testing.T) {
	m := write(t, start+"note_12:C5 note_12:C5 note_4:C5 note_2:C5 barline")
	if got := short(m); got != "C5/8 C5/8 C5/4 C5/2" || m[0].Notes[0].Actual != 0 {
		t.Error(got)
	}
	m = write(t, start+"note_12:C5 note_12:C5 note_12:C5 note_4:C5 note_2:C5 barline")
	if m[0].Notes[0].Actual != 3 {
		t.Error("a real triplet must stay one")
	}
}

func TestStrangeMusicDoesNotBreak(t *testing.T) {
	for _, text := range []string{"", "barline barline", "chord chord", "rest_0", "note_4", "voltaStop repeatEnd", "note_8G:C5", "clef_TAB5 note_1:C5", "octaveShift_8va note_1:C5 octaveShiftStop barline"} {
		if len(write(t, text)) == 0 {
			t.Errorf("%q: no measure", text)
		}
	}
}

func TestVocabularyFitsTheNetwork(t *testing.T) {
	for want, list := range map[int][]string{285: vocabulary.rhythm, 72: vocabulary.pitch, 7: vocabulary.lift, 96: vocabulary.articulation, 17: vocabulary.slur, 5: vocabulary.position} {
		if len(list) != want {
			t.Errorf("%d entries, want %d", len(list), want)
		}
	}
	if vocabulary.pitch[36] != "C5" || vocabulary.rhythm[22] != "clef_G2" {
		t.Error(vocabulary.pitch[36], vocabulary.rhythm[22])
	}
}

// drawStaves returns a page with staves that rise by slope and are bent.
func drawStaves(slope float64, gaps bool) *classes {
	c := &classes{w: 1920, h: 1400, of: make([]uint8, 1920*1400)}
	for staff := range 3 {
		for x := 100; x < 1800; x++ {
			if gaps && x > 700 && x < 900 {
				continue
			}
			for line := range 5 {
				y := 400 + float64(staff)*300 + slope*float64(x-960) + 15*math.Sin(float64(x)/300) + float64(line)*16
				c.of[int(y)*c.w+x], c.of[int(y+1)*c.w+x] = classStaff, classStaff
			}
		}
	}
	return c
}

func TestFindStaves(t *testing.T) {
	for _, slope := range []float64{0, 0.1, -0.2, 0.27} {
		for _, gaps := range []bool{false, true} {
			staves := findStaves(drawStaves(slope, gaps))
			if len(staves) != 3 {
				t.Errorf("slope %v, gaps %v: %d staves", slope, gaps, len(staves))
				continue
			}
			for i, s := range staves {
				top, bottom := s.at(1500)
				want := 400 + float64(i)*300 + slope*540 + 15*math.Sin(5)
				if math.Abs(top-want) > 3 || math.Abs(bottom-want-64) > 3 || s.left > 110 || s.right < 1790 {
					t.Errorf("slope %v, staff %d: %v to %v at %v, want %v", slope, i, s.left, s.right, top, want)
				}
			}
		}
	}
	if staves := findStaves(&classes{w: 1920, h: 400, of: make([]uint8, 1920*400)}); len(staves) != 0 {
		t.Error("staves on an empty page")
	}
}

func recognizer(t *testing.T) *Recognizer {
	t.Helper()
	r := New(os.Getenv("SMARTORGANIZR_OMR_MODELS"))
	if r == nil {
		t.Skip("SMARTORGANIZR_OMR_MODELS is not set, see docs/sheet-recognition.md")
	}
	return r
}

// The whole way: a dark, bent photo of low quality. Every note has to be right.
func TestRecognizePhoto(t *testing.T) {
	r := recognizer(t)
	photo, err := os.ReadFile("testdata/trumpet.jpg")
	if err != nil {
		t.Fatal(err)
	}
	score, err := r.Recognize(context.Background(), [][]byte{photo})
	if err != nil {
		t.Fatal(err)
	}
	measures := parseScore(t, score).Parts[0].Measures
	want, err := os.ReadFile("testdata/trumpet.txt")
	if err != nil {
		t.Fatal(err)
	}
	if got := short(measures); got != strings.TrimSpace(string(want)) {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
	if m := measures[0]; m.Beats != "4" || m.BeatType != "4" {
		t.Error("time signature", m.Beats, m.BeatType)
	}
	if measures[7].MultiRest != 8 || measures[22].MultiRest != 16 {
		t.Error("rests over 8 and 16 measures", measures[7].MultiRest, measures[22].MultiRest)
	}
}

func TestRecognizeNothing(t *testing.T) {
	r := recognizer(t)
	var page bytes.Buffer
	if err := png.Encode(&page, image.NewGray(image.Rect(0, 0, 400, 500))); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Recognize(context.Background(), [][]byte{page.Bytes()}); !errors.Is(err, ErrNoStaves) {
		t.Error(err)
	}
	if _, err := r.Recognize(context.Background(), [][]byte{[]byte("\xff\xd8\xff broken")}); err == nil || errors.Is(err, ErrNoStaves) {
		t.Error(err)
	}
}
