package services

import (
	"context"
	"errors"

	"api_go/clubs/domain"
	"api_go/kernel"
)

type Members struct {
	members domain.Memberships
	people  People
}

func NewMembers(members domain.Memberships, people People) *Members {
	return &Members{members, people}
}

// Membership returns what the user is in the club, or ErrNoAccess for others.
func (s *Members) Membership(ctx context.Context, club kernel.ClubID, user kernel.UserID) (domain.Membership, error) {
	membership, err := s.members.Get(ctx, club, user)
	if errors.Is(err, domain.ErrMemberNotFound) {
		return membership, domain.ErrNoAccess
	}
	return membership, err
}

// Manager lets only those pass who may change what belongs to the club.
func (s *Members) Manager(ctx context.Context, club kernel.ClubID, user kernel.UserID) (domain.Membership, error) {
	return s.with(ctx, club, user, domain.Role.Manages, domain.ErrMayNotManage)
}

func (s *Members) with(ctx context.Context, club kernel.ClubID, user kernel.UserID, may func(domain.Role) bool, otherwise error) (domain.Membership, error) {
	membership, err := s.Membership(ctx, club, user)
	if err == nil && !may(membership.Role) {
		err = otherwise
	}
	return membership, err
}

func (s *Members) mayWrite(ctx context.Context, club kernel.ClubID, user kernel.UserID, area domain.Area, otherwise error) error {
	_, err := s.with(ctx, club, user, func(role domain.Role) bool { return role.MayWrite(area) }, otherwise)
	return err
}

// Of returns what the user is in every club.
func (s *Members) Of(ctx context.Context, user kernel.UserID) (map[kernel.ClubID]domain.Membership, error) {
	return s.members.Of(ctx, user)
}

// Roster returns all members. It is for other parts of the server and does not ask who wants to know.
func (s *Members) Roster(ctx context.Context, club kernel.ClubID) ([]domain.Member, error) {
	memberships, err := s.members.List(ctx, club)
	if err != nil {
		return nil, err
	}
	people, err := s.people.Find(ctx, idsOf(memberships))
	if err != nil {
		return nil, err
	}
	members := make([]domain.Member, 0, len(memberships))
	for _, membership := range memberships {
		members = append(members, domain.Member{Membership: membership, Person: people[membership.User]})
	}
	return members, nil
}

func idsOf(memberships []domain.Membership) []kernel.UserID {
	ids := make([]kernel.UserID, len(memberships))
	for i, membership := range memberships {
		ids[i] = membership.User
	}
	return ids
}

// others returns everybody in the club but one.
func (s *Members) others(ctx context.Context, club kernel.ClubID, but kernel.UserID) ([]kernel.UserID, error) {
	memberships, err := s.members.List(ctx, club)
	var ids []kernel.UserID
	for _, id := range idsOf(memberships) {
		if id != but {
			ids = append(ids, id)
		}
	}
	return ids, err
}

func (s *Members) List(ctx context.Context, club kernel.ClubID, user kernel.UserID) ([]domain.Member, error) {
	if _, err := s.Membership(ctx, club, user); err != nil {
		return nil, err
	}
	return s.Roster(ctx, club)
}

func (s *Members) ChangeRole(ctx context.Context, club kernel.ClubID, by, member kernel.UserID, name string) error {
	asking, err := s.Membership(ctx, club, by)
	if err != nil {
		return err
	}
	role, err := domain.NewRole(name)
	if err != nil {
		return err
	}
	return s.members.Change(ctx, club, member, func(m domain.Membership, leaders int) (domain.Membership, error) {
		return m.ChangeRole(asking.Role, role, leaders)
	})
}

func (s *Members) Authorize(ctx context.Context, club kernel.ClubID, by, member kernel.UserID, authorized bool) error {
	return s.change(ctx, club, by, member, func(m domain.Membership) domain.Membership {
		m.Authorized = authorized
		return m
	})
}

func (s *Members) change(ctx context.Context, club kernel.ClubID, by, member kernel.UserID, change func(domain.Membership) domain.Membership) error {
	if _, err := s.Manager(ctx, club, by); err != nil {
		return err
	}
	err := s.members.Change(ctx, club, member, func(m domain.Membership, _ int) (domain.Membership, error) { return change(m), nil })
	if errors.Is(err, domain.ErrMemberNotFound) {
		return domain.ErrNoSuchMember
	}
	return err
}

func (s *Members) Remove(ctx context.Context, club kernel.ClubID, by, member kernel.UserID) error {
	if _, err := s.Manager(ctx, club, by); err != nil {
		return err
	}
	if by == member {
		return domain.ErrRemoveSelf
	}
	return s.members.Remove(ctx, club, member, domain.Membership.MayGo)
}

func (s *Members) Leave(ctx context.Context, club kernel.ClubID, user kernel.UserID) error {
	err := s.members.Remove(ctx, club, user, domain.Membership.MayGo)
	if errors.Is(err, domain.ErrMemberNotFound) {
		return domain.ErrNoAccess
	}
	return err
}
