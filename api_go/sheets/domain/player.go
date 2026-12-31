package domain

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"api_go/kernel"
	"api_go/platform/fault"
)

// What players keep about a PDF: their drawings, their tempo and how
// they want to see it.

const (
	maxDrawingBytes = 512 * 1024
	maxPageNumber   = 10000
	// maxKept protects the database from a client that runs wild.
	maxKept = 20000

	minBpm         = 30
	maxBpm         = 250
	maxBeatsPerBar = 12

	maxOctaves = 2
)

var (
	ErrDrawingPage     = fault.New(fault.Invalid, "invalid page")
	ErrDrawingData     = fault.New(fault.Invalid, "annotation data must be a JSON object")
	ErrDrawingTooLarge = fault.New(fault.TooLarge, "annotation data too large")
	ErrDrawingQuota    = fault.New(fault.Conflict, "too many annotated pages")
	ErrTempo           = fault.New(fault.Invalid, "bpm must be 30-250 and beatsPerBar 1-12")
	ErrTempoQuota      = fault.New(fault.Conflict, "too many saved tempos")
	ErrView            = fault.New(fault.Invalid, "from and to must be concert, bb, eb or f and octave between -2 and 2")
	ErrViewQuota       = fault.New(fault.Conflict, "too many saved views")
)

// Drawing is what a player drew and wrote on one page. The app decides what is in Data.
type Drawing struct {
	Page      int
	Data      string
	ChangedAt time.Time
	empty     bool
}

func NewDrawing(page int, data string) (Drawing, error) {
	if page < 1 || page > maxPageNumber {
		return Drawing{}, ErrDrawingPage
	}
	if len(data) > maxDrawingBytes {
		return Drawing{}, ErrDrawingTooLarge
	}
	var content map[string]json.RawMessage
	if err := json.Unmarshal([]byte(data), &content); err != nil || content == nil {
		return Drawing{}, ErrDrawingData
	}
	return Drawing{Page: page, Data: data, empty: isEmpty(content)}, nil
}

// IsEmpty tells whether there is nothing on the page anymore.
func (d Drawing) IsEmpty() bool { return d.empty }

func isEmpty(content map[string]json.RawMessage) bool {
	for _, value := range content {
		switch strings.TrimSpace(string(value)) {
		case "null", "[]", "{}", "":
		default:
			return false
		}
	}
	return true
}

// Tempo is a setting of the metronome.
type Tempo struct{ Bpm, BeatsPerBar int }

func NewTempo(bpm, beatsPerBar int) (Tempo, error) {
	if bpm < minBpm || bpm > maxBpm || beatsPerBar < 1 || beatsPerBar > maxBeatsPerBar {
		return Tempo{}, ErrTempo
	}
	return Tempo{Bpm: bpm, BeatsPerBar: beatsPerBar}, nil
}

// Instrument is what notes are written for.
type Instrument string

const (
	Concert Instrument = "concert" // sounds as written
	InBFlat Instrument = "bb"
	InEFlat Instrument = "eb"
	InF     Instrument = "f"
)

func (i Instrument) isKnown() bool {
	return i == Concert || i == InBFlat || i == InEFlat || i == InF
}

// View is how a player wants to see the notes read from a sheet.
type View struct {
	WrittenFor Instrument
	PlayedOn   Instrument
	Octaves    int
	ReadNotes  bool // rather than the PDF, where there are both
}

func NewView(view View) (View, error) {
	if !view.WrittenFor.isKnown() || !view.PlayedOn.isKnown() || view.Octaves < -maxOctaves || view.Octaves > maxOctaves {
		return View{}, ErrView
	}
	return view, nil
}

// HasRoom tells whether a player may keep one more thing. Changing one is always possible.
func HasRoom(kept int, exists bool) bool { return exists || kept < maxKept }

type DrawingRepository interface {
	List(ctx context.Context, player kernel.UserID, key Key) ([]Drawing, error)
	Count(ctx context.Context, player kernel.UserID) (int, error)
	Save(ctx context.Context, player kernel.UserID, key Key, drawing Drawing) error
	Remove(ctx context.Context, player kernel.UserID, key Key, page int) error
}

type TempoRepository interface {
	// Get is false if the player has no tempo for this PDF.
	Get(ctx context.Context, player kernel.UserID, key Key) (Tempo, bool, error)
	Count(ctx context.Context, player kernel.UserID) (int, error)
	Save(ctx context.Context, player kernel.UserID, key Key, tempo Tempo) error
}

type ViewRepository interface {
	// Get is false if the player has chosen nothing for this sheet.
	Get(ctx context.Context, player kernel.UserID, key Key) (View, bool, error)
	Count(ctx context.Context, player kernel.UserID) (int, error)
	Save(ctx context.Context, player kernel.UserID, key Key, view View) error
}
