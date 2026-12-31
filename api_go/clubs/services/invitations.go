package services

import (
	"context"
	"time"

	"api_go/clubs/domain"
	"api_go/kernel"

	"github.com/google/uuid"
)

type Invitations struct {
	invitations domain.Invitations
	memberships domain.Memberships
	clubs       domain.Clubs
	members     *Members
	people      People
	mailer      Mailer
	log         Logger
}

type Logger interface {
	Errorf(format string, args ...any)
}

func NewInvitations(invitations domain.Invitations, memberships domain.Memberships, clubs domain.Clubs, members *Members, people People, mailer Mailer, log Logger) *Invitations {
	return &Invitations{invitations, memberships, clubs, members, people, mailer, log}
}

func (s *Invitations) mayInvite(ctx context.Context, club kernel.ClubID, user kernel.UserID) error {
	_, err := s.members.with(ctx, club, user, domain.Role.MayInvite, domain.ErrMayNotManage)
	return err
}

// Invited says what became of the addresses.
type Invited struct{ Added, Invited, Failed []string }

// Invite adds those who have an account and writes a mail to the others.
func (s *Invitations) Invite(ctx context.Context, club kernel.ClubID, by kernel.UserID, emails []string) (Invited, error) {
	result := Invited{Added: []string{}, Invited: []string{}, Failed: []string{}}
	if err := s.mayInvite(ctx, club, by); err != nil {
		return result, err
	}
	known, err := s.clubs.Get(ctx, club)
	if err != nil {
		return result, err
	}
	inviter, err := s.people.Find(ctx, []kernel.UserID{by})
	if err != nil {
		return result, err
	}
	for _, email := range domain.NormalizeEmails(emails) {
		user, found, err := s.people.ByEmail(ctx, email)
		if err != nil {
			return result, err
		}
		if found {
			if err := s.memberships.Add(ctx, club, user, domain.JustMember); err != nil {
				return result, err
			}
			result.Added = append(result.Added, email)
			continue
		}
		if err := s.send(ctx, known, inviter[by], email); err != nil {
			s.log.Errorf("invite to club %s: %v", club, err)
			result.Failed = append(result.Failed, email)
			continue
		}
		result.Invited = append(result.Invited, email)
	}
	return result, nil
}

func (s *Invitations) send(ctx context.Context, club domain.Club, by domain.Person, email string) error {
	invitation := domain.NewInvitation(uuid.NewString(), club.ID, email, by.ID, time.Now())
	if err := s.invitations.Create(ctx, invitation); err != nil {
		return err
	}
	return s.mailer.SendInvitation(ctx, email, club.Name, by.Name, invitation.Token)
}

func (s *Invitations) Pending(ctx context.Context, club kernel.ClubID, user kernel.UserID) ([]domain.Invitation, error) {
	if err := s.mayInvite(ctx, club, user); err != nil {
		return nil, err
	}
	return s.invitations.Pending(ctx, club, time.Now())
}

func (s *Invitations) Revoke(ctx context.Context, club kernel.ClubID, user kernel.UserID, token string) error {
	if err := s.mayInvite(ctx, club, user); err != nil {
		return err
	}
	return s.invitations.Delete(ctx, club, token)
}

// Show is for whoever has the link.
func (s *Invitations) Show(ctx context.Context, token string) (domain.Invitation, domain.Club, error) {
	invitation, err := s.invitations.Get(ctx, token)
	if err != nil {
		return domain.Invitation{}, domain.Club{}, err
	}
	club, err := s.clubs.Get(ctx, invitation.Club)
	return invitation, club, err
}

func (s *Invitations) open(ctx context.Context, token string) (domain.Invitation, error) {
	invitation, err := s.invitations.Get(ctx, token)
	if err != nil {
		return invitation, err
	}
	return invitation, invitation.Open(time.Now())
}

// Accept is for somebody with an account. loginEmail is used if the user has not told an address.
func (s *Invitations) Accept(ctx context.Context, token string, user kernel.UserID, loginEmail string) error {
	known, err := s.people.Find(ctx, []kernel.UserID{user})
	if err != nil {
		return err
	}
	email := known[user].Email
	if email == "" {
		email = loginEmail
	}
	if email == "" {
		return domain.ErrNoEmail
	}
	invitation, err := s.open(ctx, token)
	if err != nil {
		return err
	}
	if !invitation.IsFor(email) {
		return domain.ErrInvitationEmail
	}
	return s.invitations.Accept(ctx, invitation, user, time.Now())
}

// SignUp is for somebody without an account.
func (s *Invitations) SignUp(ctx context.Context, token, password, again, firstname, lastname string) error {
	password, err := domain.NewPassword(password, again)
	if err != nil {
		return err
	}
	invitation, err := s.open(ctx, token)
	if err != nil {
		return err
	}
	user, err := s.people.Register(ctx, domain.Person{Email: invitation.Email, Firstname: firstname, Lastname: lastname}, password)
	if err != nil {
		return err
	}
	return s.invitations.Accept(ctx, invitation, user, time.Now())
}
