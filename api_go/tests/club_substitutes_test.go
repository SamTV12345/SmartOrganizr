package tests

import (
	"api_go/service"
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
)

type substituteLink struct {
	RequestID string `json:"requestId"`
	Token     string `json:"token"`
	URL       string `json:"url"`
}

type substituteRequest struct {
	ID      string  `json:"id"`
	Name    string  `json:"name"`
	Status  string  `json:"status"`
	Comment *string `json:"comment"`
	Parts   []struct {
		ID string `json:"id"`
	} `json:"parts"`
}

type substitutePublic struct {
	ClubName   string `json:"clubName"`
	Summary    string `json:"summary"`
	Instrument string `json:"instrument"`
	Status     string `json:"status"`
	Cancelled  bool   `json:"cancelled"`
	CanAnswer  bool   `json:"canAnswer"`
	PartCount  int    `json:"partCount"`
	Parts      []struct {
		ID string `json:"id"`
	} `json:"parts"`
}

const publicSubstitutes = "http://localhost/api/public/substitutes/"

func substitutesURL(clubID, eventID string) string {
	return "http://localhost/api/v1/clubs/" + clubID + "/events/" + eventID + "/substitutes"
}

func createSubstitute(t *testing.T, app *fiber.App, clubID, eventID string, partIDs ...string) substituteLink {
	t.Helper()
	return decodeJSON[substituteLink](t, postJSON(t, app, substitutesURL(clubID, eventID), map[string]any{
		"name": "Eva Extern", "instrument": "1. Horn", "email": "eva@example.org", "message": "Magst du aushelfen?", "partIds": partIDs,
	}), http.StatusOK)
}

func answerSubstitute(t *testing.T, app *fiber.App, token, status, comment string) *http.Response {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"status": status, "comment": comment})
	req, _ := http.NewRequest("PUT", publicSubstitutes+token+"/response", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	res, err := app.Test(req)
	if err != nil {
		t.Fatalf("answer: %v", err)
	}
	return res
}

func expectStatus(t *testing.T, what string, res *http.Response, want int) string {
	t.Helper()
	raw, _ := io.ReadAll(res.Body)
	if res.StatusCode != want {
		t.Fatalf("%s: expected %d, got %d: %s", what, want, res.StatusCode, string(raw))
	}
	return string(raw)
}

func moveEvent(t *testing.T, eventID string, start time.Time, end any) {
	t.Helper()
	if _, err := testDB.Exec("UPDATE club_events SET start_date = ?, end_date = ? WHERE id = ?", start, end, eventID); err != nil {
		t.Fatalf("move event: %v", err)
	}
}

func listSubstitutes(t *testing.T, app *fiber.App, clubID, eventID string) []substituteRequest {
	t.Helper()
	return decodeJSON[[]substituteRequest](t, doRequest(t, app, "GET", substitutesURL(clubID, eventID)), http.StatusOK)
}

func TestSubstituteAcceptsAndGetsOnlyReleasedParts(t *testing.T) {
	app := SetupTest(t)
	clubID := createClubForTest(t, app)
	eventID := createEvent(t, app, clubID, "Frühjahrskonzert")
	s := createScore(t, app, clubID, "Abel Tasman")
	uploadPart(t, app, clubID, s.ID, "1. Horn", "", []byte(testPartPDF))
	full := decodeJSON[score](t, uploadPart(t, app, clubID, s.ID, "Tuba", "", []byte(testPartPDF)), http.StatusOK)
	released, other := full.Parts[0].ID, full.Parts[1].ID

	link := createSubstitute(t, app, clubID, eventID, released, released)
	if len(link.Token) != 64 || link.URL != "http://localhost:999/ui/substitute/"+link.Token {
		t.Fatalf("unexpected link %+v", link)
	}
	var stored int
	if err := testDB.QueryRow("SELECT COUNT(*) FROM club_substitute_request WHERE token_hash = ?", link.Token).Scan(&stored); err != nil || stored != 0 {
		t.Fatalf("token must not be stored in clear text (%d, %v)", stored, err)
	}

	res := doRequest(t, app, "GET", publicSubstitutes+link.Token)
	if res.Header.Get("Referrer-Policy") != "no-referrer" || res.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("missing privacy headers: %v", res.Header)
	}
	raw := expectStatus(t, "public view", res, http.StatusOK)
	for _, secret := range []string{"eva@example.org", "Eva Extern", "test@test.com", released, link.RequestID} {
		if strings.Contains(raw, secret) {
			t.Fatalf("public view leaks %q: %s", secret, raw)
		}
	}
	var view substitutePublic
	_ = json.Unmarshal([]byte(raw), &view)
	if view.Summary != "Frühjahrskonzert" || view.Instrument != "1. Horn" || view.Status != "OPEN" || !view.CanAnswer || view.PartCount != 1 || len(view.Parts) != 0 {
		t.Fatalf("unexpected view %+v", view)
	}

	pdf := func(partID string) *http.Response {
		return doRequest(t, app, "GET", publicSubstitutes+link.Token+"/parts/"+partID+"/pdf")
	}
	expectStatus(t, "pdf before accepting", pdf(released), http.StatusForbidden)

	view = decodeJSON[substitutePublic](t, answerSubstitute(t, app, link.Token, "YES", "Komme gern"), http.StatusOK)
	if view.Status != "YES" || len(view.Parts) != 1 || view.Parts[0].ID != released {
		t.Fatalf("unexpected view after accepting %+v", view)
	}
	res = pdf(released)
	if res.Header.Get("Content-Type") != "application/pdf" || res.Header.Get("X-Content-Type-Options") != "nosniff" ||
		res.Header.Get("Referrer-Policy") != "no-referrer" || !strings.HasPrefix(res.Header.Get("Content-Disposition"), "attachment") {
		t.Fatalf("unsafe pdf headers: %v", res.Header)
	}
	if body := expectStatus(t, "released pdf", res, http.StatusOK); body != testPartPDF {
		t.Fatalf("unexpected pdf %q", body)
	}
	expectStatus(t, "part that was not released", pdf(other), http.StatusNotFound)

	// Changing the answer to "no" closes the parts again.
	expectStatus(t, "decline", answerSubstitute(t, app, link.Token, "NO", ""), http.StatusOK)
	expectStatus(t, "pdf after declining", pdf(released), http.StatusForbidden)

	// Invalid answers are rejected.
	expectStatus(t, "unknown status", answerSubstitute(t, app, link.Token, "REVOKED", ""), http.StatusBadRequest)
	expectStatus(t, "long comment", answerSubstitute(t, app, link.Token, "YES", strings.Repeat("a", 501)), http.StatusBadRequest)
	expectStatus(t, "huge body", answerSubstitute(t, app, link.Token, "YES", strings.Repeat("a", 9000)), http.StatusRequestEntityTooLarge)
}

func TestSubstituteUnusableLinksLookAlike(t *testing.T) {
	app := SetupTest(t)
	clubID := createClubForTest(t, app)
	eventID := createEvent(t, app, clubID, "Konzert")
	expiredEvent := createEvent(t, app, clubID, "Vorbei")

	revoked := createSubstitute(t, app, clubID, eventID)
	expectStatus(t, "revoke", doRequest(t, app, "POST", substitutesURL(clubID, eventID)+"/"+revoked.RequestID+"/revoke"), http.StatusNoContent)
	expired := createSubstitute(t, app, clubID, expiredEvent)
	moveEvent(t, expiredEvent, time.Now().UTC().Add(-4*time.Hour), time.Now().UTC().Add(-time.Hour))
	renewed := createSubstitute(t, app, clubID, eventID)
	fresh := decodeJSON[substituteLink](t, doRequest(t, app, "POST", substitutesURL(clubID, eventID)+"/"+renewed.RequestID+"/link"), http.StatusOK)
	if fresh.Token == renewed.Token {
		t.Fatal("new link must carry a new token")
	}

	var bodies []string
	for name, token := range map[string]string{"unknown": strings.Repeat("a", 64), "short": "abc", "revoked": revoked.Token, "expired": expired.Token, "replaced": renewed.Token} {
		bodies = append(bodies,
			expectStatus(t, name+" view", doRequest(t, app, "GET", publicSubstitutes+token), http.StatusNotFound),
			expectStatus(t, name+" answer", answerSubstitute(t, app, token, "YES", ""), http.StatusNotFound),
			expectStatus(t, name+" invalid answer", answerSubstitute(t, app, token, "?", ""), http.StatusNotFound),
			expectStatus(t, name+" pdf", doRequest(t, app, "GET", publicSubstitutes+token+"/parts/x/pdf"), http.StatusNotFound))
	}
	for _, b := range bodies {
		if b != bodies[0] {
			t.Fatalf("responses differ: %q vs %q", b, bodies[0])
		}
	}
	expectStatus(t, "new link", doRequest(t, app, "GET", publicSubstitutes+fresh.Token), http.StatusOK)
	expectStatus(t, "new link for a revoked request", doRequest(t, app, "POST", substitutesURL(clubID, eventID)+"/"+revoked.RequestID+"/link"), http.StatusConflict)
}

func TestSubstituteAnswerWindow(t *testing.T) {
	app := SetupTest(t)
	clubID := createClubForTest(t, app)
	eventID := createEvent(t, app, clubID, "Konzert")
	link := createSubstitute(t, app, clubID, eventID)

	expectStatus(t, "cancel event", doRequest(t, app, "POST", "http://localhost/api/v1/clubs/"+clubID+"/events/"+eventID+"/cancel"), http.StatusNoContent)
	expectStatus(t, "answer cancelled event", answerSubstitute(t, app, link.Token, "YES", ""), http.StatusConflict)
	view := decodeJSON[substitutePublic](t, doRequest(t, app, "GET", publicSubstitutes+link.Token), http.StatusOK)
	if !view.Cancelled || view.CanAnswer || view.Status != "OPEN" {
		t.Fatalf("unexpected view of a cancelled event %+v", view)
	}
	expectStatus(t, "request for a cancelled event", postJSON(t, app, substitutesURL(clubID, eventID), map[string]any{"name": "A", "instrument": "B"}), http.StatusConflict)
	expectStatus(t, "reinstate", doRequest(t, app, "POST", "http://localhost/api/v1/clubs/"+clubID+"/events/"+eventID+"/reinstate"), http.StatusNoContent)

	// Running event: the page still works, the answer is final.
	moveEvent(t, eventID, time.Now().UTC().Add(-time.Hour), time.Now().UTC().Add(time.Hour))
	expectStatus(t, "view while running", doRequest(t, app, "GET", publicSubstitutes+link.Token), http.StatusOK)
	expectStatus(t, "answer while running", answerSubstitute(t, app, link.Token, "YES", ""), http.StatusConflict)
}

func TestSubstituteValidation(t *testing.T) {
	app := SetupTest(t)
	clubID := createClubForTest(t, app)
	eventID := createEvent(t, app, clubID, "Konzert")
	otherClub := createClubForTest(t, app)
	foreign := createScore(t, app, otherClub, "Fremd")
	foreignPart := decodeJSON[score](t, uploadPart(t, app, otherClub, foreign.ID, "Horn", "", []byte(testPartPDF)), http.StatusOK).Parts[0].ID

	for name, body := range map[string]map[string]any{
		"no name":       {"name": " ", "instrument": "Horn"},
		"no instrument": {"name": "Eva"},
		"long message":  {"name": "Eva", "instrument": "Horn", "message": strings.Repeat("a", 1001)},
		"bad email":     {"name": "Eva", "instrument": "Horn", "email": "x@example.org\r\nBcc: y@example.org"},
		"foreign part":  {"name": "Eva", "instrument": "Horn", "partIds": []string{foreignPart}},
	} {
		expectStatus(t, name, postJSON(t, app, substitutesURL(clubID, eventID), body), http.StatusBadRequest)
	}
	if got := listSubstitutes(t, app, clubID, eventID); len(got) != 0 {
		t.Fatalf("nothing may be stored, got %+v", got)
	}
	// Mail is not configured in tests: that must be reported instead of claiming success.
	link := createSubstitute(t, app, clubID, eventID)
	expectStatus(t, "mail without smtp", postJSON(t, app, substitutesURL(clubID, eventID)+"/"+link.RequestID+"/mail", map[string]any{"token": link.Token}), http.StatusBadGateway)
}

func TestSubstituteRights(t *testing.T) {
	app := SetupTest(t)
	clubID := createClubForTest(t, app)
	eventID := createEvent(t, app, clubID, "Konzert")
	link := createSubstitute(t, app, clubID, eventID)
	otherClub := createClubForTest(t, app)
	otherEvent := createEvent(t, app, otherClub, "Anderes Konzert")

	calls := func(clubID, eventID string) map[string]*http.Response {
		base := substitutesURL(clubID, eventID)
		one := base + "/" + link.RequestID
		return map[string]*http.Response{
			"list":   doRequest(t, app, "GET", base),
			"create": postJSON(t, app, base, map[string]any{"name": "A", "instrument": "B"}),
			"link":   doRequest(t, app, "POST", one+"/link"),
			"mail":   postJSON(t, app, one+"/mail", map[string]any{"token": link.Token}),
			"revoke": doRequest(t, app, "POST", one+"/revoke"),
			"delete": doRequest(t, app, "DELETE", one),
		}
	}
	// The event belongs to another club the caller also leads.
	for name, res := range calls(otherClub, eventID) {
		expectStatus(t, "foreign event "+name, res, http.StatusNotFound)
	}
	// The request belongs to another event.
	for name, res := range calls(otherClub, otherEvent) {
		if name != "list" && name != "create" {
			expectStatus(t, "foreign request "+name, res, http.StatusNotFound)
		}
	}
	demoteTestUserToMember(t, app, clubID, "substitute-boss")
	for name, res := range calls(clubID, eventID) {
		expectStatus(t, "member "+name, res, http.StatusForbidden)
	}
	if _, err := testDB.Exec("DELETE FROM club_participant WHERE club_id = ? AND user_id = '12345'", clubID); err != nil {
		t.Fatal(err)
	}
	for name, res := range calls(clubID, eventID) {
		expectStatus(t, "outsider "+name, res, http.StatusForbidden)
	}
	expectStatus(t, "link survived all rejected calls", doRequest(t, app, "GET", publicSubstitutes+link.Token), http.StatusOK)
}

func TestSubstituteDoesNotCountAsMemberAndIsDeletable(t *testing.T) {
	app := SetupTest(t)
	clubID := createClubForTest(t, app)
	eventID := createEvent(t, app, clubID, "Konzert")
	availabilityURL := "http://localhost/api/v1/clubs/" + clubID + "/events/" + eventID + "/availability"
	attendanceBefore := getAttendance(t, app, clubID, eventID)
	availabilityBefore := expectStatus(t, "availability", doRequest(t, app, "GET", availabilityURL), http.StatusOK)

	link := createSubstitute(t, app, clubID, eventID)
	expectStatus(t, "accept", answerSubstitute(t, app, link.Token, "YES", "Bin dabei"), http.StatusOK)
	list := listSubstitutes(t, app, clubID, eventID)
	if len(list) != 1 || list[0].Name != "Eva Extern" || list[0].Status != "YES" || list[0].Comment == nil || *list[0].Comment != "Bin dabei" {
		t.Fatalf("unexpected list %+v", list)
	}
	after := getAttendance(t, app, clubID, eventID)
	if after.YesCount != attendanceBefore.YesCount || after.UndecidedCount != attendanceBefore.UndecidedCount || len(after.Rows) != len(attendanceBefore.Rows) {
		t.Fatalf("attendance changed: %+v vs %+v", attendanceBefore, after)
	}
	if got := expectStatus(t, "availability", doRequest(t, app, "GET", availabilityURL), http.StatusOK); got != availabilityBefore {
		t.Fatalf("availability changed: %s vs %s", availabilityBefore, got)
	}

	expectStatus(t, "delete", doRequest(t, app, "DELETE", substitutesURL(clubID, eventID)+"/"+link.RequestID), http.StatusNoContent)
	expectStatus(t, "deleted link", doRequest(t, app, "GET", publicSubstitutes+link.Token), http.StatusNotFound)

	createSubstitute(t, app, clubID, eventID)
	expectStatus(t, "delete event", doRequest(t, app, "DELETE", "http://localhost/api/v1/clubs/"+clubID+"/events/"+eventID), http.StatusNoContent)
	var left int
	if err := testDB.QueryRow("SELECT COUNT(*) FROM club_substitute_request WHERE event_id = ?", eventID).Scan(&left); err != nil || left != 0 {
		t.Fatalf("requests must go with the event (%d, %v)", left, err)
	}
}

type fakeSubstituteMailer struct{ sent []string }

func (f *fakeSubstituteMailer) SendSubstituteRequestEmail(to, _, _, _, _, _, _ string, _ time.Time, url string) error {
	f.sent = append(f.sent, to+" "+url)
	return nil
}

func TestSubstituteMailOnlyOnRequest(t *testing.T) {
	app := SetupTest(t)
	clubID := createClubForTest(t, app)
	eventID := createEvent(t, app, clubID, "Konzert")
	mailer := &fakeSubstituteMailer{}
	members := service.NewClubMemberService(testQueries, service.NewClubService(testQueries, service.NewAddressService(testQueries)))
	svc := service.NewClubSubstituteService(testQueries, members, mailer, "http://localhost")

	link := createSubstitute(t, app, clubID, eventID)
	fresh, err := svc.Renew(clubID, "12345", eventID, link.RequestID)
	if err != nil {
		t.Fatal(err)
	}
	if len(mailer.sent) != 0 {
		t.Fatalf("a new link must not send mail: %v", mailer.sent)
	}
	if err := svc.SendMail(clubID, "12345", eventID, link.RequestID, link.Token); err == nil {
		t.Fatal("the replaced token must not be mailed")
	}
	if err := svc.SendMail(clubID, "12345", eventID, link.RequestID, fresh.Token); err != nil {
		t.Fatal(err)
	}
	if len(mailer.sent) != 1 || mailer.sent[0] != "eva@example.org "+fresh.URL {
		t.Fatalf("unexpected mails %v", mailer.sent)
	}
	if err := svc.Revoke(clubID, "12345", eventID, link.RequestID); err != nil {
		t.Fatal(err)
	}
	if err := svc.SendMail(clubID, "12345", eventID, link.RequestID, fresh.Token); !errors.Is(err, service.ErrSubstituteRevoked) {
		t.Fatalf("revoked: %v", err)
	}
}

func TestSubstitutePageSendsNoReferrer(t *testing.T) {
	app := SetupTest(t)
	res := doRequest(t, app, "GET", "http://localhost/ui/substitute/abc")
	if res.Header.Get("Referrer-Policy") != "no-referrer" || res.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("missing privacy headers: %v", res.Header)
	}
	if other := doRequest(t, app, "GET", "http://localhost/ui/dashboard"); other.Header.Get("Cache-Control") == "no-store" {
		t.Fatal("other pages must stay unchanged")
	}
}
