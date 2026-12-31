package keycloak

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"api_go/identity/domain"
)

// The token used to be fetched once, so that nothing worked any more after some minutes.
func TestTokenIsRenewedWhenItExpires(t *testing.T) {
	logins, used := 0, []string{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/realms/music/protocol/openid-connect/token" {
			logins++
			_ = json.NewEncoder(w).Encode(map[string]any{"access_token": fmt.Sprint("token-", logins), "expires_in": 300})
			return
		}
		used = append(used, r.Method+" "+r.Header.Get("Authorization"))
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()
	directory := New(Config{URL: server.URL, Realm: "music", ClientID: "backend", ClientSecret: "secret"})

	for _, expired := range []bool{false, false, true} {
		if expired {
			directory.expires = time.Now()
		}
		if err := directory.Delete(t.Context(), "u"); err != nil {
			t.Fatal(err)
		}
	}
	want := []string{"DELETE Bearer token-1", "DELETE Bearer token-1", "DELETE Bearer token-2"}
	if fmt.Sprint(used) != fmt.Sprint(want) {
		t.Errorf("%v", used)
	}
}

func TestUpdateKeepsOtherAttributes(t *testing.T) {
	var stored struct {
		FirstName  string
		Attributes map[string][]string
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.Method {
		case http.MethodPost:
			fmt.Fprint(w, `{"access_token":"t","expires_in":300}`)
		case http.MethodGet:
			fmt.Fprint(w, `{"id":"u","firstName":"Old","attributes":{"locale":["de"],"telephoneNumber":["1"]}}`)
		case http.MethodPut:
			if err := json.NewDecoder(r.Body).Decode(&stored); err != nil {
				t.Error(err)
			}
			w.WriteHeader(http.StatusNoContent)
		}
	}))
	defer server.Close()
	directory := New(Config{URL: server.URL, Realm: "music"})
	if err := directory.Update(t.Context(), domain.User{ID: "u", Firstname: "Eva"}); err != nil {
		t.Fatal(err)
	}
	if stored.FirstName != "Eva" || len(stored.Attributes["locale"]) != 1 || len(stored.Attributes["telephoneNumber"]) != 0 {
		t.Errorf("%+v", stored)
	}
}
