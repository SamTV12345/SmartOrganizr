// Package keycloak manages the accounts in Keycloak.
package keycloak

import (
	"context"
	"sync"
	"time"

	"api_go/identity/domain"
	"api_go/kernel"

	"github.com/Nerzal/gocloak/v13"
)

type Config struct{ URL, Realm, ClientID, ClientSecret string }

type Directory struct {
	config Config
	client *gocloak.GoCloak

	mu      sync.Mutex
	token   string
	expires time.Time
}

var _ domain.Directory = (*Directory)(nil)

func New(config Config) *Directory {
	return &Directory{config: config, client: gocloak.NewClient(config.URL)}
}

// margin keeps a token from expiring on its way to Keycloak.
const margin = 10 * time.Second

// login returns a valid token and gets a new one when the old one runs out.
func (d *Directory) login(ctx context.Context) (string, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.token != "" && time.Now().Before(d.expires) {
		return d.token, nil
	}
	answer, err := d.client.LoginClient(ctx, d.config.ClientID, d.config.ClientSecret, d.config.Realm)
	if err != nil {
		return "", err
	}
	d.token, d.expires = answer.AccessToken, time.Now().Add(time.Duration(answer.ExpiresIn)*time.Second-margin)
	return d.token, nil
}

func (d *Directory) Create(ctx context.Context, user domain.User, password string) (kernel.UserID, error) {
	token, err := d.login(ctx)
	if err != nil {
		return "", err
	}
	id, err := d.client.CreateUser(ctx, token, d.config.Realm, gocloak.User{
		Username: &user.Username, Email: &user.Email, FirstName: &user.Firstname, LastName: &user.Lastname,
		Enabled: gocloak.BoolP(true), EmailVerified: gocloak.BoolP(true),
		Credentials: &[]gocloak.CredentialRepresentation{{Type: gocloak.StringP("password"), Value: &password, Temporary: gocloak.BoolP(false)}},
	})
	return kernel.UserID(id), err
}

func (d *Directory) Update(ctx context.Context, user domain.User) error {
	token, err := d.login(ctx)
	if err != nil {
		return err
	}
	account, err := d.client.GetUserByID(ctx, token, d.config.Realm, string(user.ID))
	if err != nil {
		return err
	}
	account.Username, account.Email, account.FirstName, account.LastName = &user.Username, &user.Email, &user.Firstname, &user.Lastname
	if account.Attributes == nil {
		account.Attributes = &map[string][]string{}
	}
	delete(*account.Attributes, "telephoneNumber")
	if user.Phone != "" {
		(*account.Attributes)["telephoneNumber"] = []string{user.Phone}
	}
	return d.client.UpdateUser(ctx, token, d.config.Realm, *account)
}

func (d *Directory) Delete(ctx context.Context, id kernel.UserID) error {
	token, err := d.login(ctx)
	if err != nil {
		return err
	}
	return d.client.DeleteUser(ctx, token, d.config.Realm, string(id))
}

// None stands in on servers without a login, which are for trying out and for tests:
// there the user exists only here.
type None struct{}

var _ domain.Directory = None{}

func (None) Create(context.Context, domain.User, string) (kernel.UserID, error) {
	return "", domain.ErrNoDirectory
}
func (None) Update(context.Context, domain.User) error   { return nil }
func (None) Delete(context.Context, kernel.UserID) error { return nil }
