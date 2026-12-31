package wiring

import (
	"database/sql"

	"api_go/config"
	"api_go/identity/domain"
	"api_go/identity/keycloak"
	"api_go/identity/persistence"
	"api_go/identity/services"
)

// newUsers builds the identity context.
func newUsers(db *sql.DB, sso config.AppConfigSSO) *services.Users {
	var directory domain.Directory = keycloak.None{}
	if sso.Issuer != "" {
		directory = keycloak.New(keycloak.Config{URL: sso.Url, Realm: sso.Realm, ClientID: sso.ClientID, ClientSecret: sso.ClientSecret})
	}
	return services.NewUsers(persistence.NewUsers(db), directory)
}
