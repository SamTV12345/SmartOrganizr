package services

import (
	"context"
	"time"

	"api_go/clubs/domain"
	"api_go/kernel"

	"github.com/google/uuid"
)

type Polls struct {
	polls   domain.Polls
	members *Members
}

func NewPolls(polls domain.Polls, members *Members) *Polls { return &Polls{polls, members} }

func (s *Polls) List(ctx context.Context, club kernel.ClubID, user kernel.UserID) ([]domain.Poll, error) {
	if _, err := s.members.Membership(ctx, club, user); err != nil {
		return nil, err
	}
	return s.polls.List(ctx, club, user)
}

func (s *Polls) Create(ctx context.Context, club kernel.ClubID, user kernel.UserID, question string, options []string, multiple bool, closesAt *time.Time) (domain.Poll, error) {
	if _, err := s.members.Manager(ctx, club, user); err != nil {
		return domain.Poll{}, err
	}
	poll, err := domain.NewPoll(club, user, question, options, multiple, closesAt, uuid.NewString)
	if err != nil {
		return domain.Poll{}, err
	}
	if err := s.polls.Create(ctx, poll); err != nil {
		return domain.Poll{}, err
	}
	return s.polls.Get(ctx, club, poll.ID, user)
}

func (s *Polls) Vote(ctx context.Context, club kernel.ClubID, user kernel.UserID, id string, options []string) error {
	if _, err := s.members.Membership(ctx, club, user); err != nil {
		return err
	}
	poll, err := s.polls.Get(ctx, club, id, user)
	if err != nil {
		return err
	}
	ballot, err := poll.Ballot(options)
	if err != nil {
		return err
	}
	return s.polls.Vote(ctx, id, user, ballot)
}

func (s *Polls) Close(ctx context.Context, club kernel.ClubID, user kernel.UserID, id string) error {
	if _, err := s.members.Manager(ctx, club, user); err != nil {
		return err
	}
	return s.polls.Close(ctx, club, id)
}

func (s *Polls) Delete(ctx context.Context, club kernel.ClubID, user kernel.UserID, id string) error {
	if _, err := s.members.Manager(ctx, club, user); err != nil {
		return err
	}
	return s.polls.Delete(ctx, club, id)
}
