// Package domain holds the rules of a club's archive: pieces with a part for every section.
package domain

import (
	"bytes"
	"context"
	"strings"
	"time"

	"api_go/kernel"
	"api_go/platform/fault"
)

type Score struct {
	ID        kernel.ScoreID
	Club      kernel.ClubID
	Title     string
	Composer  string
	Arranger  string
	CreatedAt time.Time
	PartCount int
}

// Part is what one section plays of a score. The PDF is kept apart, since it is large.
type Part struct {
	ID    kernel.PartID
	Score kernel.ScoreID
	Name  string
	// Section is "" for parts of nobody in particular, such as the conductor's.
	Section  kernel.SectionID
	Position int
	Size     int64
}

var (
	ErrScoreNotFound = fault.New(fault.NotFound, "not found")
	ErrPartNotFound  = fault.New(fault.NotFound, "not found")
	ErrScoreTitle    = fault.New(fault.Invalid, "score needs a title")
	ErrPartName      = fault.New(fault.Invalid, "part needs a name")
	ErrPartNoPDF     = fault.New(fault.Invalid, "part must be a PDF file")
	ErrSection       = fault.New(fault.Invalid, "section does not belong to this club")
)

func NewScore(score Score) (Score, error) {
	score.Title, score.Composer, score.Arranger = strings.TrimSpace(score.Title), strings.TrimSpace(score.Composer), strings.TrimSpace(score.Arranger)
	if score.Title == "" {
		return Score{}, ErrScoreTitle
	}
	return score, nil
}

func NewPart(part Part) (Part, error) {
	part.Name = strings.TrimSpace(part.Name)
	if part.Name == "" {
		return Part{}, ErrPartName
	}
	return part, nil
}

func CheckPDF(content []byte) error {
	if !bytes.HasPrefix(content, []byte("%PDF")) {
		return ErrPartNoPDF
	}
	return nil
}

// Selection is what a member plays of a score.
type Selection struct {
	// Part is nil if nothing fits by itself.
	Part *Part
	// Options are all parts, those of the member's section first.
	Options []Option
}

type Option struct {
	Part
	OwnSection bool
}

// Select picks the part the member chose before, otherwise the first one of the section.
// Parts without a section are never handed out by themselves, but can be chosen.
func Select(parts []Part, section kernel.SectionID, chosen kernel.PartID) Selection {
	var own, other []Option
	var selection Selection
	for _, part := range parts {
		if part.ID == chosen {
			selection.Part = &part
		}
		if section != "" && part.Section == section {
			own = append(own, Option{part, true})
		} else {
			other = append(other, Option{part, false})
		}
	}
	if selection.Part == nil && len(own) > 0 {
		selection.Part = &own[0].Part
	}
	selection.Options = append(own, other...)
	return selection
}

type Scores interface {
	Get(ctx context.Context, club kernel.ClubID, id kernel.ScoreID) (Score, error)
	List(ctx context.Context, club kernel.ClubID) ([]Score, error)
	Create(ctx context.Context, score Score) error
	Change(ctx context.Context, score Score) error
	Delete(ctx context.Context, club kernel.ClubID, id kernel.ScoreID) error

	Parts(ctx context.Context, score kernel.ScoreID) ([]Part, error)
	// PartsOf returns the parts of all scores of a club, sorted within their score.
	PartsOf(ctx context.Context, club kernel.ClubID) ([]Part, error)
	HasPart(ctx context.Context, club kernel.ClubID, score kernel.ScoreID, part kernel.PartID) (bool, error)
	Content(ctx context.Context, club kernel.ClubID, part kernel.PartID) ([]byte, error)
	// AddPart puts the part behind the others.
	AddPart(ctx context.Context, part Part, content []byte) error
	ChangePart(ctx context.Context, part Part) error
	DeletePart(ctx context.Context, score kernel.ScoreID, part kernel.PartID) error

	Choices(ctx context.Context, club kernel.ClubID, user kernel.UserID) (map[kernel.ScoreID]kernel.PartID, error)
	Choose(ctx context.Context, user kernel.UserID, score kernel.ScoreID, part kernel.PartID) error
}
