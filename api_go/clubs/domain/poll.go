package domain

import (
	"context"
	"strings"
	"time"

	"api_go/kernel"
	"api_go/platform/fault"
)

type Poll struct {
	ID        string
	Club      kernel.ClubID
	Question  string
	Multiple  bool // several options may be chosen
	Closed    bool
	ClosesAt  *time.Time
	CreatedBy kernel.UserID
	CreatedAt time.Time
	Options   []Option
}

type Option struct {
	ID       string
	Label    string
	Position int
	Votes    int
	Chosen   bool // by the one who looks
}

var (
	ErrPollQuestion   = fault.New(fault.Invalid, "question is required")
	ErrPollOptions    = fault.New(fault.Invalid, "a poll needs at least two options")
	ErrPollNotFound   = fault.New(fault.Invalid, "poll not found")
	ErrPollClosed     = fault.New(fault.Invalid, "poll is closed")
	ErrNoChoice       = fault.New(fault.Invalid, "select at least one option")
	ErrOneChoice      = fault.New(fault.Invalid, "this poll allows only one choice")
	ErrUnknownOption  = fault.New(fault.Invalid, "option does not belong to this poll")
	ErrPollClosesTime = fault.New(fault.Invalid, "closesAt must be a valid RFC3339 timestamp")
)

func NewPoll(club kernel.ClubID, by kernel.UserID, question string, labels []string, multiple bool, closesAt *time.Time, newID func() string) (Poll, error) {
	poll := Poll{ID: newID(), Club: club, Question: strings.TrimSpace(question), Multiple: multiple, ClosesAt: closesAt, CreatedBy: by}
	if poll.Question == "" {
		return Poll{}, ErrPollQuestion
	}
	for _, label := range labels {
		if label = strings.TrimSpace(label); label != "" {
			poll.Options = append(poll.Options, Option{ID: newID(), Label: label, Position: len(poll.Options)})
		}
	}
	if len(poll.Options) < 2 {
		return Poll{}, ErrPollOptions
	}
	return poll, nil
}

// Ballot returns the options a member may choose, each once.
func (p Poll) Ballot(ids []string) ([]string, error) {
	if p.Closed {
		return nil, ErrPollClosed
	}
	open := make(map[string]bool, len(p.Options))
	for _, option := range p.Options {
		open[option.ID] = true
	}
	var chosen []string
	for _, id := range ids {
		left, known := open[id]
		switch {
		case id == "" || known && !left:
			continue
		case !known:
			return nil, ErrUnknownOption
		}
		open[id] = false
		chosen = append(chosen, id)
	}
	if len(chosen) == 0 {
		return nil, ErrNoChoice
	}
	if !p.Multiple && len(chosen) > 1 {
		return nil, ErrOneChoice
	}
	return chosen, nil
}

func (p Poll) Votes() (total int) {
	for _, option := range p.Options {
		total += option.Votes
	}
	return total
}

type Polls interface {
	// Get and List mark what the viewer has chosen.
	Get(ctx context.Context, club kernel.ClubID, id string, viewer kernel.UserID) (Poll, error)
	List(ctx context.Context, club kernel.ClubID, viewer kernel.UserID) ([]Poll, error)
	Create(ctx context.Context, poll Poll) error
	// Vote replaces what the member chose before.
	Vote(ctx context.Context, poll string, voter kernel.UserID, options []string) error
	Close(ctx context.Context, club kernel.ClubID, id string) error
	Delete(ctx context.Context, club kernel.ClubID, id string) error
}
