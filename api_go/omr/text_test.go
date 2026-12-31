package omr

import (
	"context"
	"math"
	"os"
	"slices"
	"strings"
	"testing"
)

// A dark, tilted photo of a title page. The staves below must not turn into text.
func TestReadText(t *testing.T) {
	r := NewTextReader(os.Getenv("SMARTORGANIZR_OMR_MODELS"))
	if r == nil {
		t.Skip("SMARTORGANIZR_OMR_MODELS is not set, see docs/text-recognition.md")
	}
	photo, err := os.ReadFile("testdata/title.jpg")
	if err != nil {
		t.Fatal(err)
	}
	lines, err := r.ReadText(context.Background(), photo)
	if err != nil {
		t.Fatal(err)
	}
	var texts []string
	for _, line := range lines {
		texts = append(texts, line.Text)
	}
	want := "1. Posaune in C|Des Großen Kurfürsten Reitermarsch|AM II, 72|Cuno Graf von Moltke|Satz: Friedrich Deisenroth"
	if got := strings.Join(texts, "|"); got != want {
		t.Fatalf("got %s\nwant %s", got, want)
	}
	title := lines[1]
	for _, line := range lines {
		if line.Text != title.Text && line.Height > 0.85*title.Height {
			t.Errorf("%q is as large as the title: %v", line.Text, line.Height)
		}
	}
	if _, err := r.ReadText(context.Background(), []byte("no image")); err == nil {
		t.Error("no error for a broken file")
	}
}

func TestBoxAround(t *testing.T) {
	const angle = 0.2
	var points []spotPoint
	for x := -50.0; x <= 50; x++ {
		for y := -5.0; y <= 5; y++ {
			points = append(points, spotPoint{100 + x*math.Cos(angle) - y*math.Sin(angle), 60 + x*math.Sin(angle) + y*math.Cos(angle)})
		}
	}
	box, ok := boxAround(hull(points))
	near := func(got, want float64) bool { return math.Abs(got-want) < 0.01 }
	if !ok || !near(box.x, 100) || !near(box.y, 60) || !near(box.w, 101) || !near(box.h, 11) || !near(box.angle, angle) {
		t.Errorf("%+v", box)
	}
	if _, ok := boxAround(hull([]spotPoint{{1, 1}, {2, 1}})); ok {
		t.Error("two points are no text")
	}
}

func TestJoinBoxes(t *testing.T) {
	at := func(x, y, w, h float64) textBox { return textBox{x: x + w/2, y: y, w: w, h: h} }
	lines := joinBoxes([]textBox{
		at(170, 101, 200, 40), at(50, 100, 105, 40), // two words of a title
		at(10, 40, 60, 16), at(200, 41, 60, 16), // too far apart
		at(372, 104, 40, 16), // another size
	})
	var widths []float64
	for _, line := range lines {
		widths = append(widths, math.Round(line.w))
	}
	if want := []float64{60, 60, 321, 40}; !slices.Equal(widths, want) {
		t.Errorf("got %v, want %v", widths, want)
	}
}
