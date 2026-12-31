package domain

import (
	"context"
	"strings"
	"unicode/utf8"

	"api_go/kernel"
	"api_go/platform/fault"
)

// Hint tells what to practise for an event.
type Hint struct {
	ID       string
	Event    kernel.EventID
	Score    kernel.ScoreID // "" if the archive does not have the piece
	Title    string
	Section  kernel.SectionID // "" for everybody
	BarFrom  *int
	BarTo    *int
	Text     string
	Position int
	// Practiced is the reader's own mark, which nobody else sees.
	Practiced bool
}

const (
	maxHintTitle = 255
	maxHintText  = 1000
	maxBar       = 9999
)

var (
	ErrHintNotFound = fault.New(fault.NotFound, "not found")
	ErrHintTitle    = fault.New(fault.Invalid, "hint needs a title of at most 255 characters")
	ErrHintText     = fault.New(fault.Invalid, "hint text may have at most 1000 characters")
	ErrHintBars     = fault.New(fault.Invalid, "bars must be between 1 and 9999, with from <= to")
	ErrHintScore    = fault.New(fault.Invalid, "score does not belong to this club")
	ErrHintSection  = fault.New(fault.Invalid, "section does not belong to this club")
	ErrHintOrder    = fault.New(fault.Invalid, "order must contain every hint of the event exactly once")
)

// NewHint takes the title of the score if there is no other.
func NewHint(hint Hint, scoreTitle string) (Hint, error) {
	hint.Title, hint.Text = strings.TrimSpace(hint.Title), strings.TrimSpace(hint.Text)
	if hint.Title == "" {
		hint.Title = scoreTitle
	}
	switch {
	case !barsMakeSense(hint.BarFrom, hint.BarTo):
		return Hint{}, ErrHintBars
	case hint.Title == "" || utf8.RuneCountInString(hint.Title) > maxHintTitle:
		return Hint{}, ErrHintTitle
	case utf8.RuneCountInString(hint.Text) > maxHintText:
		return Hint{}, ErrHintText
	}
	return hint, nil
}

// barsMakeSense accepts no bars, a single one or a range.
func barsMakeSense(from, to *int) bool {
	valid := func(bar *int) bool { return bar == nil || *bar >= 1 && *bar <= maxBar }
	if !valid(from) || !valid(to) {
		return false
	}
	return to == nil || from != nil && *from <= *to
}

func (h Hint) IsFor(m Member) bool { return h.Section == "" || h.Section == m.Section }

// PlaceIn returns where the play mode starts for the hint, counted from 1, or 0 if it has
// nothing to show. The same score counts more than the same title, and the same title
// counts only if the entry is not another score.
func (h Hint) PlaceIn(playlist []PlaylistItem) int {
	title := NormalizeTitle(h.Title)
	byTitle := 0
	for i, item := range playlist {
		if !item.opens() {
			continue
		}
		if h.Score != "" && item.Score == h.Score {
			return i + 1
		}
		otherScore := h.Score != "" && item.Score != ""
		if byTitle == 0 && !otherScore && title != "" && NormalizeTitle(item.Title) == title {
			byTitle = i + 1
		}
	}
	return byTitle
}

// CheckOrder makes sure that nobody sorts an old list.
func CheckOrder(hints []Hint, ids []string) error {
	left := make(map[string]bool, len(hints))
	for _, hint := range hints {
		left[hint.ID] = true
	}
	for _, id := range ids {
		if !left[id] {
			return ErrHintOrder
		}
		delete(left, id)
	}
	if len(left) > 0 {
		return ErrHintOrder
	}
	return nil
}

type Hints interface {
	List(ctx context.Context, event kernel.EventID, reader kernel.UserID) ([]Hint, error)
	// Append puts the hint behind the others.
	Append(ctx context.Context, hint Hint) error
	Change(ctx context.Context, hint Hint) error
	// Sort hands the present hints to check before it stores the order.
	Sort(ctx context.Context, event kernel.EventID, ids []string, check func([]Hint, []string) error) error
	Delete(ctx context.Context, event kernel.EventID, id string) error
	Exists(ctx context.Context, event kernel.EventID, id string) error
	SetPracticed(ctx context.Context, id string, user kernel.UserID, practiced bool) error
}
