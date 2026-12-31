// Package services holds the use cases around users.
package services

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"

	"api_go/identity/domain"
	"api_go/kernel"
)

type Users struct {
	users     domain.Users
	directory domain.Directory
}

func NewUsers(users domain.Users, directory domain.Directory) *Users {
	return &Users{users, directory}
}

// SignIn makes a user known, or brings the names up to date.
func (s *Users) SignIn(ctx context.Context, login domain.User) error {
	known, err := s.users.Find(ctx, login.ID)
	switch {
	case errors.Is(err, domain.ErrUserNotFound):
		return s.users.Create(ctx, login)
	case err != nil:
		return err
	}
	return s.users.Update(ctx, known.SignedIn(login))
}

func (s *Users) Get(ctx context.Context, id kernel.UserID) (domain.User, error) {
	return s.users.Find(ctx, id)
}

func (s *Users) FindAll(ctx context.Context, ids []kernel.UserID) ([]domain.User, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	return s.users.FindAll(ctx, ids)
}

func (s *Users) FindByEmail(ctx context.Context, email string) (domain.User, error) {
	return s.users.FindByEmail(ctx, domain.NormalizeEmail(email))
}

// ChangeProfile changes the account as well, so that the next login does not undo it.
func (s *Users) ChangeProfile(ctx context.Context, changed domain.User) (domain.User, error) {
	known, err := s.users.Find(ctx, changed.ID)
	if err != nil {
		return domain.User{}, err
	}
	changed.Picture = known.Picture
	if err := s.directory.Update(ctx, changed); err != nil {
		return domain.User{}, err
	}
	return changed, s.users.Update(ctx, changed)
}

func (s *Users) SetPicture(ctx context.Context, id kernel.UserID, picture []byte) (domain.User, error) {
	user, err := s.users.Find(ctx, id)
	if err != nil {
		return domain.User{}, err
	}
	user.Picture = picture
	return user, s.users.SetPicture(ctx, id, picture)
}

func (s *Users) Picture(ctx context.Context, id kernel.UserID) ([]byte, error) {
	user, err := s.users.Find(ctx, id)
	if err == nil && len(user.Picture) == 0 {
		err = domain.ErrNoPicture
	}
	return user.Picture, err
}

// Register opens an account for somebody new. Nothing is left behind if that fails.
func (s *Users) Register(ctx context.Context, user domain.User, password string) (kernel.UserID, error) {
	user.Email = domain.NormalizeEmail(user.Email)
	user.Username = user.Email
	if _, err := s.users.FindByEmail(ctx, user.Email); err == nil {
		return "", domain.ErrEmailTaken
	} else if !errors.Is(err, domain.ErrUserNotFound) {
		return "", err
	}
	id, err := s.directory.Create(ctx, user, password)
	if err != nil {
		return "", err
	}
	user.ID = id
	if err := s.users.Create(ctx, user); err != nil {
		return "", errors.Join(err, s.directory.Delete(ctx, id))
	}
	return id, nil
}

// NewFeedToken replaces the token: the old address of the calendar stops working.
func (s *Users) NewFeedToken(ctx context.Context, id kernel.UserID) (string, error) {
	secret := make([]byte, 32)
	if _, err := rand.Read(secret); err != nil {
		return "", err
	}
	token := hex.EncodeToString(secret)
	return token, s.users.SetFeedToken(ctx, id, token)
}

func (s *Users) FeedToken(ctx context.Context, id kernel.UserID) (string, error) {
	token, err := s.users.FeedToken(ctx, id)
	if errors.Is(err, domain.ErrUserNotFound) || err == nil && token == "" {
		return "", domain.ErrNoFeedToken
	}
	return token, err
}

func (s *Users) ByFeedToken(ctx context.Context, token string) (kernel.UserID, error) {
	if token == "" {
		return "", domain.ErrFeedToken
	}
	id, err := s.users.FindByFeedToken(ctx, token)
	if errors.Is(err, domain.ErrUserNotFound) {
		return "", domain.ErrFeedToken
	}
	return id, err
}
