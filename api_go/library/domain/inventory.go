package domain

import (
	"cmp"
	"context"
	"slices"
	"strings"
	"time"

	"api_go/kernel"
	"api_go/platform/fault"
)

// Taking inventory: somebody goes through a folder and photographs what is in it, which
// tells what is missing and what lies in the wrong folder.

type Sweep struct {
	ID          string
	Owner       kernel.UserID
	Folder      kernel.FolderID
	FolderName  string
	CompletedAt *time.Time
	Sightings   []Sighting
}

// Sighting says that a piece really is in the folder.
type Sighting struct {
	Note       kernel.NoteID
	Via        Via
	Confidence *int
	Incomplete bool // pages are missing
}

// Via is how a piece was recognized.
type Via string

const (
	ViaText   Via = "OCR"
	ViaAI     Via = "AI"
	ViaPerson Via = "MANUAL"
)

func NewVia(name string) Via {
	switch via := Via(strings.ToUpper(name)); via {
	case ViaText, ViaAI:
		return via
	}
	return ViaPerson
}

var (
	ErrNotFound       = fault.New(fault.NotFound, "not found")
	ErrSweepCompleted = fault.New(fault.Conflict, "sweep already completed")
	ErrNotSighted     = fault.New(fault.Invalid, "note was not sighted in this sweep")
)

func (s Sweep) Open() error {
	if s.CompletedAt != nil {
		return ErrSweepCompleted
	}
	return nil
}

func (s Sweep) saw(note kernel.NoteID) bool {
	return slices.ContainsFunc(s.Sightings, func(sighting Sighting) bool { return sighting.Note == note })
}

// CheckMoves makes sure that only pieces are moved that were found in the folder.
func (s Sweep) CheckMoves(notes []kernel.NoteID) error {
	for _, note := range notes {
		if !s.saw(note) {
			return ErrNotSighted
		}
	}
	return nil
}

// Report compares what was found with what should be there.
type Report struct {
	Present    []Note
	NewHere    []Note
	Missing    []Note
	Incomplete map[kernel.NoteID]bool
}

// Report needs the pieces that were sighted and those that should be in the folder.
func (s Sweep) Report(sighted map[kernel.NoteID]Note, expected []Note) Report {
	report := Report{Incomplete: map[kernel.NoteID]bool{}}
	for _, sighting := range s.Sightings {
		note := sighted[sighting.Note]
		if note.Folder == s.Folder {
			report.Present = append(report.Present, note)
		} else {
			report.NewHere = append(report.NewHere, note)
		}
		if sighting.Incomplete {
			report.Incomplete[note.ID] = true
		}
	}
	for _, note := range expected {
		if !s.saw(note.ID) {
			report.Missing = append(report.Missing, note)
		}
	}
	return report
}

// LatestByFolder keeps the newest sweep of every folder. They have to be sorted that way.
func LatestByFolder(sweeps []Sweep) []Sweep {
	var latest []Sweep
	for _, sweep := range sweeps {
		if !slices.ContainsFunc(latest, func(s Sweep) bool { return s.Folder == sweep.Folder }) {
			latest = append(latest, sweep)
		}
	}
	return latest
}

const defaultHistory = 20

func HistoryLimit(limit int) int {
	if limit <= 0 {
		return defaultHistory
	}
	return limit
}

// LastSeen is where a piece was found the last time.
type LastSeen struct {
	At         time.Time
	Folder     kernel.FolderID
	FolderName string
}

// Candidate is a piece that may be the one on a photo.
type Candidate struct {
	Note       Note
	Confidence int // up to 100
	Via        Via
}

const (
	confident     = 70
	minConfidence = 25
	maxCandidates = 5
)

// Rank finds the pieces whose name is in a text, best first.
func Rank(notes []Note, text string, via Via) []Candidate {
	var candidates []Candidate
	for _, note := range notes {
		if score := matchScore(text, note.Name); score >= minConfidence {
			candidates = append(candidates, Candidate{note, score, via})
		}
	}
	return sorted(candidates)
}

func sorted(candidates []Candidate) []Candidate {
	slices.SortStableFunc(candidates, func(a, b Candidate) int { return cmp.Compare(b.Confidence, a.Confidence) })
	return candidates
}

// Convincing says that nobody else needs to look at the photo.
func Convincing(candidates []Candidate) bool {
	return len(candidates) > 0 && candidates[0].Confidence >= confident
}

// Best joins the candidates and names every piece once.
func Best(candidates ...Candidate) []Candidate {
	best := make([]Candidate, 0, maxCandidates)
	for _, candidate := range sorted(candidates) {
		known := slices.ContainsFunc(best, func(c Candidate) bool { return c.Note.ID == candidate.Note.ID })
		if !known && len(best) < maxCandidates {
			best = append(best, candidate)
		}
	}
	return best
}

type Inventory interface {
	Sweep(ctx context.Context, owner kernel.UserID, id string) (Sweep, error)
	// Completed returns the finished sweeps, newest first.
	Completed(ctx context.Context, owner kernel.UserID) ([]Sweep, error)
	Start(ctx context.Context, sweep Sweep) error
	// Sight says whether the piece had not been sighted yet. It also gives the piece a number.
	Sight(ctx context.Context, sweep Sweep, sighting Sighting) (isNew bool, number int, err error)
	Complete(ctx context.Context, sweep Sweep) error
	// Cancel only removes a sweep that is not completed.
	Cancel(ctx context.Context, sweep Sweep) error
	LastSeen(ctx context.Context, notes []kernel.NoteID) (map[kernel.NoteID]LastSeen, error)

	// Number returns the number of a piece, which gets the next free one if it has none.
	Number(ctx context.Context, owner kernel.UserID, note kernel.NoteID) (int, error)
	ByNumber(ctx context.Context, owner kernel.UserID, number int) (kernel.NoteID, error)

	// Tag binds a tag, such as a QR code, to a folder in place of an older one.
	Tag(ctx context.Context, owner kernel.UserID, folder kernel.FolderID, tag string) error
	ByTag(ctx context.Context, owner kernel.UserID, tag string) (kernel.FolderID, error)
}
