package services

import (
	"context"
	"errors"
	"time"

	"api_go/clubs/domain"
	"api_go/kernel"

	"github.com/google/uuid"
)

// Equipment is what the club owns and lends to its members.
type Equipment struct {
	items   domain.Equipment
	members *Members
	people  People
}

func NewEquipment(items domain.Equipment, members *Members, people People) *Equipment {
	return &Equipment{items, members, people}
}

func (s *Equipment) List(ctx context.Context, club kernel.ClubID, user kernel.UserID) ([]domain.Item, error) {
	if _, err := s.members.Manager(ctx, club, user); err != nil {
		return nil, err
	}
	return s.items.List(ctx, club)
}

// Borrowed shows members only what they have themselves.
func (s *Equipment) Borrowed(ctx context.Context, club kernel.ClubID, user kernel.UserID) ([]domain.Item, error) {
	if _, err := s.members.Membership(ctx, club, user); err != nil {
		return nil, err
	}
	return s.items.Borrowed(ctx, club, user)
}

func (s *Equipment) Add(ctx context.Context, user kernel.UserID, item domain.Item) (domain.Item, error) {
	if _, err := s.members.Manager(ctx, item.Club, user); err != nil {
		return domain.Item{}, err
	}
	item, err := domain.NewItem(item)
	if err != nil {
		return domain.Item{}, err
	}
	item.ID = uuid.NewString()
	if err := s.items.Create(ctx, item); err != nil {
		return domain.Item{}, err
	}
	return s.items.Get(ctx, item.Club, item.ID)
}

func (s *Equipment) Change(ctx context.Context, user kernel.UserID, item domain.Item) (domain.Item, error) {
	if _, err := s.members.Manager(ctx, item.Club, user); err != nil {
		return domain.Item{}, err
	}
	item, err := domain.NewItem(item)
	if err != nil {
		return domain.Item{}, err
	}
	if _, err := s.items.Get(ctx, item.Club, item.ID); err != nil {
		return domain.Item{}, err
	}
	if err := s.items.Change(ctx, item); err != nil {
		return domain.Item{}, err
	}
	return s.items.Get(ctx, item.Club, item.ID)
}

func (s *Equipment) Loans(ctx context.Context, club kernel.ClubID, user kernel.UserID, item string) ([]domain.Loan, error) {
	if _, err := s.members.Manager(ctx, club, user); err != nil {
		return nil, err
	}
	if _, err := s.items.Get(ctx, club, item); err != nil {
		return nil, err
	}
	return s.items.Loans(ctx, club, item)
}

func (s *Equipment) Lend(ctx context.Context, club kernel.ClubID, user kernel.UserID, loan domain.Loan) (domain.Item, error) {
	if _, err := s.members.Manager(ctx, club, user); err != nil {
		return domain.Item{}, err
	}
	loan, err := domain.NewLoan(loan)
	if err != nil {
		return domain.Item{}, err
	}
	if _, err := s.items.Get(ctx, club, loan.Item); err != nil {
		return domain.Item{}, err
	}
	if loan.User != "" {
		if loan.Borrower, err = s.nameOfMember(ctx, club, loan.User); err != nil {
			return domain.Item{}, err
		}
	}
	loan.ID = uuid.NewString()
	if err := s.items.Lend(ctx, club, loan); err != nil {
		return domain.Item{}, err
	}
	return s.items.Get(ctx, club, loan.Item)
}

func (s *Equipment) nameOfMember(ctx context.Context, club kernel.ClubID, user kernel.UserID) (string, error) {
	_, err := s.members.Membership(ctx, club, user)
	if errors.Is(err, domain.ErrNoAccess) {
		return "", domain.ErrBorrowerGone
	}
	if err != nil {
		return "", err
	}
	name, err := names(ctx, s.people, []kernel.UserID{user})
	return name(user), err
}

func (s *Equipment) Return(ctx context.Context, club kernel.ClubID, user kernel.UserID, item, id, day string) (domain.Item, error) {
	if _, err := s.members.Manager(ctx, club, user); err != nil {
		return domain.Item{}, err
	}
	returned, err := domain.ParsePastDay("returnedOn", day, time.Now())
	if err != nil {
		return domain.Item{}, err
	}
	loan, err := s.items.Loan(ctx, club, item, id)
	if err != nil {
		return domain.Item{}, err
	}
	if returned.Before(loan.LentOn) {
		return domain.Item{}, domain.ErrReturnedOn
	}
	if err := s.items.Return(ctx, id, returned); err != nil {
		return domain.Item{}, err
	}
	return s.items.Get(ctx, club, item)
}
