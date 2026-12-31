// Package persistence keeps users in MySQL.
package persistence

import (
	"context"
	"database/sql"
	"errors"

	"api_go/identity/domain"
	"api_go/identity/persistence/sqlc"
	"api_go/kernel"
	"api_go/platform/sqlnull"
)

type Users struct{ queries *sqlc.Queries }

var _ domain.Users = Users{}

func NewUsers(db *sql.DB) Users { return Users{sqlc.New(db)} }

func found(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ErrUserNotFound
	}
	return err
}

func toUser(row sqlc.FindUserRow) domain.User {
	return domain.User{
		ID: kernel.UserID(row.ID), Username: row.Username.String, Firstname: row.Firstname.String, Lastname: row.Lastname.String,
		Email: row.Email.String, Phone: row.Telephonenumber.String, SidebarCollapsed: row.SideBarCollapsed, Picture: []byte(row.ProfilePicture.String),
	}
}

func (r Users) Find(ctx context.Context, id kernel.UserID) (domain.User, error) {
	row, err := r.queries.FindUser(ctx, string(id))
	return toUser(row), found(err)
}

func (r Users) FindByEmail(ctx context.Context, email string) (domain.User, error) {
	row, err := r.queries.FindUserByEmail(ctx, sqlnull.Text(email))
	return toUser(sqlc.FindUserRow(row)), found(err)
}

func (r Users) FindAll(ctx context.Context, ids []kernel.UserID) ([]domain.User, error) {
	rows, err := r.queries.FindUsers(ctx, sqlnull.Strings(ids))
	if err != nil {
		return nil, err
	}
	users := make([]domain.User, 0, len(rows))
	for _, row := range rows {
		users = append(users, domain.User{
			ID: kernel.UserID(row.ID), Username: row.Username.String, Firstname: row.Firstname.String, Lastname: row.Lastname.String,
			Email: row.Email.String, Phone: row.Telephonenumber.String,
		})
	}
	return users, nil
}

func (r Users) Create(ctx context.Context, user domain.User) error {
	return r.queries.CreateUser(ctx, sqlc.CreateUserParams{
		ID: string(user.ID), Username: sqlnull.Text(user.Username), SideBarCollapsed: user.SidebarCollapsed, Email: sqlnull.Text(user.Email),
		Firstname: sqlnull.Text(user.Firstname), Lastname: sqlnull.Text(user.Lastname), Telephonenumber: sqlnull.Text(user.Phone),
	})
}

func (r Users) Update(ctx context.Context, user domain.User) error {
	return r.queries.UpdateUser(ctx, sqlc.UpdateUserParams{
		ID: string(user.ID), Username: sqlnull.Text(user.Username), SideBarCollapsed: user.SidebarCollapsed, Email: sqlnull.Text(user.Email),
		Firstname: sqlnull.Text(user.Firstname), Lastname: sqlnull.Text(user.Lastname), Telephonenumber: sqlnull.Text(user.Phone),
	})
}

func (r Users) SetPicture(ctx context.Context, id kernel.UserID, picture []byte) error {
	return r.queries.SetPicture(ctx, sqlc.SetPictureParams{ID: string(id), ProfilePicture: sqlnull.Text(string(picture))})
}

func (r Users) FeedToken(ctx context.Context, id kernel.UserID) (string, error) {
	token, err := r.queries.GetFeedToken(ctx, string(id))
	return token.String, found(err)
}

func (r Users) SetFeedToken(ctx context.Context, id kernel.UserID, token string) error {
	return r.queries.SetFeedToken(ctx, sqlc.SetFeedTokenParams{ID: string(id), IcalFeedToken: sqlnull.Text(token)})
}

func (r Users) FindByFeedToken(ctx context.Context, token string) (kernel.UserID, error) {
	id, err := r.queries.FindUserByFeedToken(ctx, sqlnull.Text(token))
	return kernel.UserID(id), found(err)
}
