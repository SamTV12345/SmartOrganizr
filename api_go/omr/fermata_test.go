package omr

import (
	"math"
	"testing"
)

// drawSign draws what is given in spaces around the middle of a sign.
func drawSign(s *stripe, x, y float64, isInk func(x, y float64) bool) {
	for row := range s.image.h {
		for column := range s.image.w {
			if isInk((float64(column)-x)/s.unit, (float64(row)-y)/s.unit) {
				s.image.pix[row*s.image.w+column] = 20
			}
		}
	}
}

func TestFermataIsNoTrill(t *testing.T) {
	bow := func(x, y float64) bool {
		r := math.Hypot(x, y)
		return y < 0 && r > 1 && r < 1.3
	}
	dot := func(x, y float64) bool { return math.Hypot(x, y+0.25) < 0.22 }
	fermata := func(x, y float64) bool { return bow(x, y) || dot(x, y) }
	tests := map[string]struct {
		y      float64 // above the staff if it is less than 0
		ink    func(x, y float64) bool
		before string
		want   string
	}{
		"fermata":             {-0.6, fermata, "trill", "fermata"},
		"both":                {-0.6, fermata, "trill_fermata", "fermata"},
		"with another sign":   {-0.6, fermata, "accent_trill", "accent_fermata"},
		"below the staff":     {4.6, func(x, y float64) bool { return fermata(x, -y) }, "trill", "fermata"},
		"a bow without a dot": {-0.6, bow, "trill", "trill"},
		"a dot without a bow": {-0.6, dot, "trill", "trill"},
		"letters": {-0.6, func(x, y float64) bool {
			return math.Abs(x+0.5) < 0.15 && math.Abs(y+0.7) < 0.7 || math.Abs(x-0.4) < 0.5 && math.Abs(y+0.9) < 0.15
		}, "trill", "trill"},
		"nothing was read":     {-0.6, fermata, "nonote", "nonote"},
		"opens the wrong side": {-0.6, func(x, y float64) bool { return fermata(x, -y-1.3) }, "trill", "trill"},
	}
	for name, test := range tests {
		s := &stripe{image: newGray(300, 256), top: 108, unit: 10}
		for i := range s.image.pix {
			s.image.pix[i] = 200
		}
		for line := range 5 {
			for x := range s.image.w {
				s.image.pix[(108+10*line)*s.image.w+x] = 60
			}
		}
		drawSign(s, 150, s.top+test.y*s.unit, test.ink)
		symbols := []symbol{{rhythm: "note_1", articulation: test.before, x: 154}}
		s.correctFermatas(symbols)
		if got := symbols[0].articulation; got != test.want {
			t.Errorf("%s: got %q, want %q", name, got, test.want)
		}
	}
}

// The network names a place before the barline for the whole note.
func TestTrillStaysInItsMeasure(t *testing.T) {
	s := &stripe{image: newGray(300, 256), top: 108, unit: 10, scale: 1}
	symbols := []symbol{
		{rhythm: "note_2", articulation: "_", x: 170}, {rhythm: "barline", x: 225},
		{rhythm: "note_1", articulation: "fermata", x: 187}, {rhythm: "barline", x: 290},
	}
	if got := s.noteAt(symbols, 183, 1.8); got != 0 {
		t.Errorf("trill of the half note: got note %d", got)
	}
	if got := s.noteAt(symbols, 263, 3.5); got != 2 {
		t.Errorf("fermata of the whole note: got note %d", got)
	}
}
