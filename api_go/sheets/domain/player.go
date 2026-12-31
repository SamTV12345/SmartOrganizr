package domain

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"api_go/kernel"
	"api_go/platform/fault"
)

// What players keep about a PDF: their drawings and their tempo.

const (
	maxDrawingBytes = 512 * 1024
	maxPageNumber   = 10000
	// maxKept protects the database from a client that runs wild.
	maxKept = 20000

	minBpm         = 30
	maxBpm         = 250
	maxBeatsPerBar = 12
)

var (
	ErrDrawingPage     = fault.New(fault.Invalid, "invalid page")
	ErrDrawingData     = fault.New(fault.Invalid, "annotation data must be a JSON object")
	ErrDrawingTooLarge = fault.New(fault.TooLarge, "annotation data too large")
	ErrDrawingQuota    = fault.New(fault.Conflict, "too many annotated pages")
	ErrTempo           = fault.New(fault.Invalid, "bpm must be 30-250 and beatsPerBar 1-12")
	ErrTempoQuota      = fault.New(fault.Conflict, "too many saved tempos")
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
