package services

import (
	"context"
	"errors"
	"testing"

	"api_go/identity/domain"
	"api_go/kernel"
)

type fakeUsers struct {
	domain.Users
	known map[kernel.UserID]domain.User
	fails error
}

func (f fakeUsers) Find(_ context.Context, id kernel.UserID) (domain.User, error) {
	if user, ok := f.known[id]; ok {
		return user, nil
	}
	return domain.User{}, domain.ErrUserNotFound
}
func (f fakeUsers) FindByEmail(_ context.Context, email string) (domain.User, error) {
	for _, user := range f.known {
		if user.Email == email {
			return user, nil
		}
	}
	return domain.User{}, domain.ErrUserNotFound
}
func (f fakeUsers) store(user domain.User) error {
	if f.fails == nil {
		f.known[user.ID] = user
	}
	return f.fails
}
func (f fakeUsers) Create(_ context.Context, user domain.User) error { return f.store(user) }
func (f fakeUsers) Update(_ context.Context, user domain.User) error { return f.store(user) }

type fakeDirectory map[kernel.UserID]domain.User

func (f fakeDirectory) Create(_ context.Context, user domain.User, _ string) (kernel.UserID, error) {
	f["new"] = user
	return "new", nil
}
func (f fakeDirectory) Update(_ context.Context, user domain.User) error {
	f[user.ID] = user
	return nil
}
func (f fakeDirectory) Delete(_ context.Context, id kernel.UserID) error {
	delete(f, id)
	return nil
}

// Every login used to delete the phone number.
func TestSignInKeepsWhatTheLoginDoesNotKnow(t *testing.T) {
	users := fakeUsers{known: map[kernel.UserID]domain.User{"u": {ID: "u", Lastname: "Old", Phone: "0681", SidebarCollapsed: true}}}
	service := NewUsers(users, fakeDirectory{})
	if err := service.SignIn(t.Context(), domain.User{ID: "u", Lastname: "New"}); err != nil {
		t.Fatal(err)
	}
	if got := users.known["u"]; got.Lastname != "New" || got.Phone != "0681" || !got.SidebarCollapsed {
		t.Errorf("%+v", got)
	}
	if err := service.SignIn(t.Context(), domain.User{ID: "first time"}); err != nil || len(users.known) != 2 {
		t.Errorf("%v %+v", err, users.known)
	}
}

func TestRegister(t *testing.T) {
	users, directory := fakeUsers{known: map[kernel.UserID]domain.User{}}, fakeDirectory{}
	service := NewUsers(users, directory)
	eva := domain.User{Firstname: "Eva", Email: " Eva@Example.org "}
	if id, err := service.Register(t.Context(), eva, "secret"); err != nil || id != "new" || users.known["new"].Email != "eva@example.org" {
		t.Errorf("%s %v %+v", id, err, users.known)
	}
	if _, err := service.Register(t.Context(), eva, "secret"); !errors.Is(err, domain.ErrEmailTaken) {
		t.Errorf("twice: %v", err)
	}
}

func TestRegisterLeavesNoAccountBehind(t *testing.T) {
	broken, directory := errors.New("database is gone"), fakeDirectory{}
	service := NewUsers(fakeUsers{known: map[kernel.UserID]domain.User{}, fails: broken}, directory)
	if _, err := service.Register(t.Context(), domain.User{Email: "a@x.de"}, "secret"); !errors.Is(err, broken) || len(directory) != 0 {
		t.Errorf("%v %+v", err, directory)
	}
}
