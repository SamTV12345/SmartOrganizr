package services

import (
	"context"

	"api_go/clubs/domain"
	"api_go/kernel"

	"github.com/google/uuid"
)

type Clubs struct {
	clubs   domain.Clubs
	members *Members
}

func NewClubs(clubs domain.Clubs, members *Members) *Clubs { return &Clubs{clubs, members} }

func (s *Clubs) Get(ctx context.Context, club kernel.ClubID) (domain.Club, error) {
	return s.clubs.Get(ctx, club)
}

func (s *Clubs) Mine(ctx context.Context, user kernel.UserID) ([]domain.Club, error) {
	return s.clubs.OfMember(ctx, user)
}

// Found creates a club; who does so leads it.
func (s *Clubs) Found(ctx context.Context, user kernel.UserID, club domain.Club) (domain.Club, error) {
	club.ID = kernel.ClubID(uuid.NewString())
	return club, s.clubs.Create(ctx, club, user)
}

func (s *Clubs) Change(ctx context.Context, user kernel.UserID, club domain.Club) (domain.Club, error) {
	if _, err := s.members.Manager(ctx, club.ID, user); err != nil {
		return domain.Club{}, err
	}
	known, err := s.clubs.Get(ctx, club.ID)
	if err != nil {
		return domain.Club{}, err
	}
	club.ConfirmedRepresentative = known.ConfirmedRepresentative // said once, when the club was founded
	return club, s.clubs.Change(ctx, club)
}

func (s *Clubs) Delete(ctx context.Context, user kernel.UserID, club kernel.ClubID) error {
	isLeader := func(role domain.Role) bool { return role == domain.Leader }
	if _, err := s.members.with(ctx, club, user, isLeader, domain.ErrOnlyLeader); err != nil {
		return err
	}
	return s.clubs.Delete(ctx, club)
}
