package services

import (
	"context"

	"api_go/clubs/domain"
	"api_go/kernel"

	"github.com/google/uuid"
)

type Sections struct {
	sections domain.Sections
	members  *Members
}

func NewSections(sections domain.Sections, members *Members) *Sections {
	return &Sections{sections, members}
}

// Get and All are for other parts of the server and do not ask who wants to know.
func (s *Sections) Get(ctx context.Context, club kernel.ClubID, section kernel.SectionID) (domain.Section, error) {
	return s.sections.Get(ctx, club, section)
}

func (s *Sections) All(ctx context.Context, club kernel.ClubID) ([]domain.Section, error) {
	return s.sections.List(ctx, club)
}

func (s *Sections) List(ctx context.Context, club kernel.ClubID, user kernel.UserID) ([]domain.Section, error) {
	if _, err := s.members.Membership(ctx, club, user); err != nil {
		return nil, err
	}
	return s.sections.List(ctx, club)
}

func (s *Sections) Create(ctx context.Context, club kernel.ClubID, user kernel.UserID, name string) (domain.Section, error) {
	if _, err := s.members.Manager(ctx, club, user); err != nil {
		return domain.Section{}, err
	}
	name, err := domain.NewSectionName(name)
	if err != nil {
		return domain.Section{}, err
	}
	section := domain.Section{ID: kernel.SectionID(uuid.NewString()), Name: name}
	return section, s.sections.Create(ctx, club, section.ID, name)
}

// existing lets a manager pass if the section belongs to the club.
func (s *Sections) existing(ctx context.Context, club kernel.ClubID, user kernel.UserID, section kernel.SectionID) error {
	if _, err := s.members.Manager(ctx, club, user); err != nil {
		return err
	}
	_, err := s.sections.Get(ctx, club, section)
	return err
}

func (s *Sections) Rename(ctx context.Context, club kernel.ClubID, user kernel.UserID, section kernel.SectionID, name string) error {
	name, invalid := domain.NewSectionName(name)
	if err := s.existing(ctx, club, user, section); err != nil {
		return err
	}
	if invalid != nil {
		return invalid
	}
	return s.sections.Rename(ctx, club, section, name)
}

// SetMinLineup says how many of the section an event needs; nil stops checking.
func (s *Sections) SetMinLineup(ctx context.Context, club kernel.ClubID, user kernel.UserID, section kernel.SectionID, players *int) error {
	if err := s.existing(ctx, club, user, section); err != nil {
		return err
	}
	if err := domain.CheckMinLineup(players); err != nil {
		return err
	}
	return s.sections.SetMinLineup(ctx, club, section, players)
}

func (s *Sections) Delete(ctx context.Context, club kernel.ClubID, user kernel.UserID, section kernel.SectionID) error {
	if err := s.existing(ctx, club, user, section); err != nil {
		return err
	}
	return s.sections.Delete(ctx, club, section)
}

// Assign puts a member into a section; "" takes the member out.
func (s *Sections) Assign(ctx context.Context, club kernel.ClubID, by, member kernel.UserID, section kernel.SectionID, leads bool) error {
	if section != "" {
		if err := s.existing(ctx, club, by, section); err != nil {
			return err
		}
	}
	return s.members.change(ctx, club, by, member, func(m domain.Membership) domain.Membership { return m.Join(section, leads) })
}
