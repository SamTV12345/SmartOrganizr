package domain

import (
	"context"
	"strings"

	"api_go/kernel"
	"api_go/platform/fault"
)

type Section struct {
	ID      kernel.SectionID
	Name    string
	Members int
	// MinLineup is nil if nobody checks whether enough of the section come.
	MinLineup *int
}

var (
	ErrSectionNotFound  = fault.New(fault.NotFound, "section not found")
	ErrSectionName      = fault.New(fault.Invalid, "name is required")
	ErrSectionNameTaken = fault.New(fault.Conflict, "a section with this name already exists")
	ErrMinLineup        = fault.New(fault.Invalid, "minLineup must be between 1 and 999")
)

func NewSectionName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", ErrSectionName
	}
	return name, nil
}

func CheckMinLineup(players *int) error {
	if players != nil && (*players < 1 || *players > 999) {
		return ErrMinLineup
	}
	return nil
}

type Sections interface {
	Get(ctx context.Context, club kernel.ClubID, id kernel.SectionID) (Section, error)
	List(ctx context.Context, club kernel.ClubID) ([]Section, error)
	Create(ctx context.Context, club kernel.ClubID, id kernel.SectionID, name string) error
	Rename(ctx context.Context, club kernel.ClubID, id kernel.SectionID, name string) error
	SetMinLineup(ctx context.Context, club kernel.ClubID, id kernel.SectionID, players *int) error
	// Delete leaves members and events of the section without one.
	Delete(ctx context.Context, club kernel.ClubID, id kernel.SectionID) error
}
