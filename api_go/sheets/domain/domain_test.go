package domain

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestKey(t *testing.T) {
	for value, want := range map[string]error{
		"note-1": nil, "part:club:score:part": nil, "": ErrKey, "with space": ErrKey, strings.Repeat("x", 256): ErrKey,
	} {
		if key, err := NewKey(value); !errors.Is(err, want) || err == nil && key.String() != value {
			t.Errorf("%.20q: %v", value, err)
		}
	}
}

func TestDrawing(t *testing.T) {
	for data, empty := range map[string]bool{
		`{}`: true, `{"strokes":[],"texts":[]}`: true, `{"strokes":null}`: true,
		`{"strokes":[{"id":"a"}],"texts":[]}`: false, `{"texts":[{"text":"zählen"}]}`: false, `{"v":1}`: false,
	} {
		if drawing, err := NewDrawing(1, data); err != nil || drawing.IsEmpty() != empty {
			t.Errorf("%s: empty %v, %v", data, drawing.IsEmpty(), err)
		}
	}
	for _, c := range []struct {
		page int
		data string
		want error
	}{
		{0, `{}`, ErrDrawingPage}, {10001, `{}`, ErrDrawingPage}, {1, `[]`, ErrDrawingData}, {1, `null`, ErrDrawingData},
		{1, "{", ErrDrawingData}, {1, `{"a":"` + strings.Repeat("x", 512*1024) + `"}`, ErrDrawingTooLarge},
	} {
		if _, err := NewDrawing(c.page, c.data); !errors.Is(err, c.want) {
			t.Errorf("page %d, %.10s: %v, want %v", c.page, c.data, err, c.want)
		}
	}
}

func TestTempo(t *testing.T) {
	for _, tempo := range []Tempo{{30, 1}, {250, 12}, {120, 4}} {
		if got, err := NewTempo(tempo.Bpm, tempo.BeatsPerBar); err != nil || got != tempo {
			t.Errorf("%v: %v", tempo, err)
		}
	}
	for _, tempo := range []Tempo{{29, 4}, {251, 4}, {120, 0}, {120, 13}, {-120, 4}} {
		if _, err := NewTempo(tempo.Bpm, tempo.BeatsPerBar); !errors.Is(err, ErrTempo) {
			t.Errorf("%v: %v", tempo, err)
		}
	}
}

func TestOrder(t *testing.T) {
	for _, pages := range [][]int{{}, {3, 1}, {1, 2, 3}} {
		if _, err := NewOrder(pages, 3); err != nil {
			t.Errorf("%v: %v", pages, err)
		}
	}
	for _, pages := range [][]int{{0}, {4}, {1, 1}, {-1}} {
		if _, err := NewOrder(pages, 3); !errors.Is(err, ErrPageOrder) {
			t.Errorf("%v: %v", pages, err)
		}
	}
}

func TestMusicXML(t *testing.T) {
	for text, valid := range map[string]bool{
		`<?xml version="1.0"?><score-partwise version="4.0"/>`: true,
		`<html/>`: false, `<score-partwise>`: false, ``: false, `text`: false,
	} {
		if _, err := NewMusicXML(text); (err == nil) != valid {
			t.Errorf("%q: %v", text, err)
		}
	}
}

func TestPhotos(t *testing.T) {
	jpeg, png := []byte("\xff\xd8\xff\xe0"), []byte("\x89PNG\r\n\x1a\n")
	if photos, err := NewPhotos([][]byte{jpeg, png}); err != nil || len(photos) != 2 {
		t.Error(err)
	}
	for want, files := range map[error][][]byte{ErrNoPhotos: nil, ErrNoPhoto: {jpeg, []byte("%PDF")}, ErrTooManyPhotos: make([][]byte, 21)} {
		if _, err := NewPhotos(files); !errors.Is(err, want) {
			t.Errorf("%v, want %v", err, want)
		}
	}
}

func TestFailures(t *testing.T) {
	for err, want := range map[error]Failure{
		nil: NoFailure, fmt.Errorf("page 2: %w", ErrNoStaves): NoStaves, context.DeadlineExceeded: TookTooLong, errors.New("out of memory"): Broken,
	} {
		if got := FailureOf(err); got != want {
			t.Errorf("%v: %q, want %q", err, got, want)
		}
	}
}

func TestCorrectable(t *testing.T) {
	for _, c := range []struct {
		notes Notes
		want  error
	}{
		{Notes{}, ErrSheetNotFound}, {Notes{Status: Failed}, ErrSheetNotFound},
		{Notes{Status: Reading, MusicXML: "x"}, ErrReading}, {Notes{Status: Read, MusicXML: "x"}, nil},
		{Notes{Status: Failed, MusicXML: "x"}, nil}, // the last good result
	} {
		if err := c.notes.Correctable(); !errors.Is(err, c.want) || c.want == nil && err != nil {
			t.Errorf("%+v: %v, want %v", c.notes, err, c.want)
		}
	}
}
