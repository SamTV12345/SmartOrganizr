package tests

import (
	"api_go/controllers/dto"
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
)

func equipmentURL(clubID, path string) string {
	return "http://localhost/api/v1/clubs/" + clubID + "/equipment" + path
}

func sendEquipment(app *fiber.App, method, url string, payload any) (int, []byte, error) {
	raw, _ := json.Marshal(payload)
	req, _ := http.NewRequest(method, url, bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	res, err := app.Test(req, fiber.TestConfig{Timeout: 10 * time.Second})
	if err != nil {
		return 0, nil, err
	}
	body, err := io.ReadAll(res.Body)
	return res.StatusCode, body, err
}

// callEquipment asserts the status and decodes a successful answer into out.
func callEquipment(t *testing.T, app *fiber.App, method, url string, payload any, wantStatus int, out any) {
	t.Helper()
	status, body, err := sendEquipment(app, method, url, payload)
	if err != nil {
		t.Fatalf("%s %s: %v", method, url, err)
	}
	if status != wantStatus {
		t.Fatalf("%s %s: expected %d, got %d: %s", method, url, wantStatus, status, body)
	}
	if out != nil {
		if err := json.Unmarshal(body, out); err != nil {
			t.Fatalf("decode %s: %v", body, err)
		}
	}
}

func createEquipment(t *testing.T, app *fiber.App, clubID string, payload map[string]any) dto.ClubEquipmentDto {
	t.Helper()
	var item dto.ClubEquipmentDto
	callEquipment(t, app, "POST", equipmentURL(clubID, ""), payload, http.StatusOK, &item)
	return item
}

func listEquipment(t *testing.T, app *fiber.App, clubID string) []dto.ClubEquipmentDto {
	t.Helper()
	var items []dto.ClubEquipmentDto
	callEquipment(t, app, "GET", equipmentURL(clubID, ""), nil, http.StatusOK, &items)
	return items
}

func equipmentLoans(t *testing.T, app *fiber.App, clubID, itemID string) []dto.ClubEquipmentLoanDto {
	t.Helper()
	var loans []dto.ClubEquipmentLoanDto
	callEquipment(t, app, "GET", equipmentURL(clubID, "/"+itemID+"/loans"), nil, http.StatusOK, &loans)
	return loans
}

func TestEquipmentLendAndReturn(t *testing.T) {
	app := SetupTest(t)
	clubID := createClubForTest(t, app)
	seedClubMember(t, clubID, "alice", "MITGLIED")

	item := createEquipment(t, app, clubID, map[string]any{
		"kind": "INSTRUMENT", "name": "Tuba", "manufacturer": "Miraphone 86", "serialNumber": "4711",
		"inventoryNumber": "I-1", "conditionNote": "Delle", "nextMaintenance": "2026-03-01",
	})
	if item.CurrentLoan != nil || item.Retired || item.NextMaintenance != "2026-03-01" || item.Manufacturer != "Miraphone 86" {
		t.Fatalf("unexpected new item: %+v", item)
	}
	loansURL := equipmentURL(clubID, "/"+item.ID+"/loans")

	var lent dto.ClubEquipmentDto
	callEquipment(t, app, "POST", loansURL, map[string]any{
		"userId": "alice", "lentOn": "2026-01-10", "dueOn": "2026-02-10", "note": "mit Koffer",
	}, http.StatusOK, &lent)
	if lent.CurrentLoan == nil || lent.CurrentLoan.BorrowerName != "Fremd Nutzer" ||
		lent.CurrentLoan.LentOn != "2026-01-10" || lent.CurrentLoan.DueOn != "2026-02-10" || lent.CurrentLoan.Note != "mit Koffer" {
		t.Fatalf("unexpected loan: %+v", lent.CurrentLoan)
	}

	// A second open loan is refused.
	callEquipment(t, app, "POST", loansURL, map[string]any{"borrowerName": "Oma", "lentOn": "2026-01-11"}, http.StatusConflict, nil)

	returnURL := loansURL + "/" + lent.CurrentLoan.ID + "/return"
	callEquipment(t, app, "POST", returnURL, map[string]any{"returnedOn": "2026-01-09"}, http.StatusBadRequest, nil)
	callEquipment(t, app, "POST", returnURL, map[string]any{"returnedOn": ""}, http.StatusBadRequest, nil)
	if got := listEquipment(t, app, clubID)[0]; got.CurrentLoan == nil {
		t.Fatal("a rejected return must leave the loan open")
	}
	var returned dto.ClubEquipmentDto
	callEquipment(t, app, "POST", returnURL, map[string]any{"returnedOn": "2026-01-10"}, http.StatusOK, &returned)
	if returned.CurrentLoan != nil {
		t.Fatalf("still on loan after return: %+v", returned.CurrentLoan)
	}
	callEquipment(t, app, "POST", returnURL, map[string]any{"returnedOn": "2026-01-12"}, http.StatusConflict, nil)

	// Available again, this time for someone outside the club; the history stays.
	callEquipment(t, app, "POST", loansURL, map[string]any{"borrowerName": " Oma ", "lentOn": "2026-01-20"}, http.StatusOK, nil)
	loans := equipmentLoans(t, app, clubID, item.ID)
	if len(loans) != 2 || loans[0].BorrowerName != "Oma" || loans[0].ReturnedOn != "" || loans[1].ReturnedOn != "2026-01-10" {
		t.Fatalf("unexpected history: %+v", loans)
	}
}

func TestEquipmentParallelLoansLeaveOneOpen(t *testing.T) {
	app := SetupTest(t)
	clubID := createClubForTest(t, app)
	item := createEquipment(t, app, clubID, map[string]any{"kind": "INSTRUMENT", "name": "Horn"})

	const attempts = 8
	statuses := make([]int, attempts)
	errs := make([]error, attempts)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := range attempts {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			statuses[i], _, errs[i] = sendEquipment(app, "POST", equipmentURL(clubID, "/"+item.ID+"/loans"),
				map[string]any{"borrowerName": "Person", "lentOn": "2026-01-10"})
		}()
	}
	close(start)
	wg.Wait()

	created := 0
	for i, status := range statuses {
		switch {
		case errs[i] != nil:
			t.Errorf("attempt %d: %v", i, errs[i])
		case status == http.StatusOK:
			created++
		case status != http.StatusConflict:
			t.Errorf("attempt %d: unexpected status %d", i, status)
		}
	}
	if created != 1 {
		t.Fatalf("expected exactly one successful loan, got %d (%v)", created, statuses)
	}
	if loans := equipmentLoans(t, app, clubID, item.ID); len(loans) != 1 {
		t.Fatalf("expected one stored loan, got %+v", loans)
	}

	// The database itself refuses a second open loan, independent of the service.
	if _, err := testDB.Exec("INSERT INTO club_equipment_loan (id, equipment_id, borrower_name, lent_on) VALUES ('x', ?, 'X', '2026-01-10')", item.ID); err == nil {
		t.Fatal("the unique key must reject a second open loan")
	}
}

func TestEquipmentRetired(t *testing.T) {
	app := SetupTest(t)
	clubID := createClubForTest(t, app)
	item := createEquipment(t, app, clubID, map[string]any{"kind": "OTHER", "name": "Pult"})
	itemURL := equipmentURL(clubID, "/"+item.ID)
	retire := map[string]any{"kind": "OTHER", "name": "Pult", "retired": true}

	// On loan: cannot be retired, but still be edited.
	var lent dto.ClubEquipmentDto
	callEquipment(t, app, "POST", itemURL+"/loans", map[string]any{"borrowerName": "Oma", "lentOn": "2026-01-10"}, http.StatusOK, &lent)
	callEquipment(t, app, "PUT", itemURL, retire, http.StatusConflict, nil)
	callEquipment(t, app, "PUT", itemURL, map[string]any{"kind": "OTHER", "name": "Notenpult"}, http.StatusOK, nil)
	if got := listEquipment(t, app, clubID)[0]; got.Retired || got.Name != "Notenpult" || got.CurrentLoan == nil {
		t.Fatalf("unexpected item: %+v", got)
	}

	callEquipment(t, app, "POST", itemURL+"/loans/"+lent.CurrentLoan.ID+"/return", map[string]any{"returnedOn": "2026-01-11"}, http.StatusOK, nil)
	callEquipment(t, app, "PUT", itemURL, retire, http.StatusOK, nil)
	callEquipment(t, app, "PUT", itemURL, retire, http.StatusOK, nil) // unchanged is fine, too
	callEquipment(t, app, "POST", itemURL+"/loans", map[string]any{"borrowerName": "Oma", "lentOn": "2026-01-12"}, http.StatusConflict, nil)
	if loans := equipmentLoans(t, app, clubID, item.ID); len(loans) != 1 {
		t.Fatalf("a retired item must not be lent: %+v", loans)
	}
}

func TestEquipmentInventoryNumberUniquePerClub(t *testing.T) {
	app := SetupTest(t)
	clubID := createClubForTest(t, app)
	otherClubID := createClubForTest(t, app)

	createEquipment(t, app, clubID, map[string]any{"kind": "UNIFORM", "name": "Jacke", "size": "52", "inventoryNumber": "U-1"})
	callEquipment(t, app, "POST", equipmentURL(clubID, ""), map[string]any{"kind": "UNIFORM", "name": "Hose", "inventoryNumber": " U-1 "}, http.StatusConflict, nil)

	// Several items without a number, and the same number elsewhere, are fine.
	second := createEquipment(t, app, clubID, map[string]any{"kind": "UNIFORM", "name": "Hose", "inventoryNumber": ""})
	createEquipment(t, app, clubID, map[string]any{"kind": "UNIFORM", "name": "Hut"})
	createEquipment(t, app, otherClubID, map[string]any{"kind": "UNIFORM", "name": "Jacke", "inventoryNumber": "U-1"})

	callEquipment(t, app, "PUT", equipmentURL(clubID, "/"+second.ID), map[string]any{"kind": "UNIFORM", "name": "Hose", "inventoryNumber": "U-1"}, http.StatusConflict, nil)
}

func TestEquipmentPlainMemberSeesOnlyOwnLoans(t *testing.T) {
	app := SetupTest(t)
	clubID := createClubForTest(t, app)
	seedClubMember(t, clubID, "alice", "MITGLIED")

	mine := createEquipment(t, app, clubID, map[string]any{"kind": "INSTRUMENT", "name": "Trompete", "conditionNote": "intern"})
	theirs := createEquipment(t, app, clubID, map[string]any{"kind": "INSTRUMENT", "name": "Tuba"})
	var lent dto.ClubEquipmentDto
	callEquipment(t, app, "POST", equipmentURL(clubID, "/"+mine.ID+"/loans"), map[string]any{"userId": "12345", "lentOn": "2026-01-10", "note": "Pfand offen"}, http.StatusOK, &lent)
	callEquipment(t, app, "POST", equipmentURL(clubID, "/"+theirs.ID+"/loans"), map[string]any{"userId": "alice", "lentOn": "2026-01-10"}, http.StatusOK, nil)

	demoteTestUserToMember(t, app, clubID, "boss")
	for _, role := range []string{"MITGLIED", "SCHATZMEISTER", "SCHRIFTFUEHRER"} {
		if _, err := testDB.Exec("UPDATE club_participant SET role = ? WHERE club_id = ? AND user_id = '12345'", role, clubID); err != nil {
			t.Fatalf("set role %s: %v", role, err)
		}
		callEquipment(t, app, "GET", equipmentURL(clubID, ""), nil, http.StatusForbidden, nil)
		callEquipment(t, app, "POST", equipmentURL(clubID, ""), map[string]any{"kind": "OTHER", "name": "x"}, http.StatusForbidden, nil)
		callEquipment(t, app, "PUT", equipmentURL(clubID, "/"+mine.ID), map[string]any{"kind": "OTHER", "name": "x"}, http.StatusForbidden, nil)
		// Not even the history of the item they hold: it names other borrowers.
		callEquipment(t, app, "GET", equipmentURL(clubID, "/"+mine.ID+"/loans"), nil, http.StatusForbidden, nil)
		callEquipment(t, app, "POST", equipmentURL(clubID, "/"+theirs.ID+"/loans"), map[string]any{"userId": "12345", "lentOn": "2026-01-10"}, http.StatusForbidden, nil)
		callEquipment(t, app, "POST", equipmentURL(clubID, "/"+mine.ID+"/loans/"+lent.CurrentLoan.ID+"/return"), map[string]any{"returnedOn": "2026-01-11"}, http.StatusForbidden, nil)
	}

	status, body, err := sendEquipment(app, "GET", equipmentURL(clubID, "/mine"), nil)
	if err != nil || status != http.StatusOK {
		t.Fatalf("mine: %d %v", status, err)
	}
	var loans []dto.MyClubEquipmentLoanDto
	if err := json.Unmarshal(body, &loans); err != nil {
		t.Fatalf("decode %s: %v", body, err)
	}
	if len(loans) != 1 || loans[0].Name != "Trompete" || loans[0].LentOn != "2026-01-10" {
		t.Fatalf("expected only the own loan, got %s", body)
	}
	if bytes.Contains(body, []byte("intern")) || bytes.Contains(body, []byte("Pfand")) {
		t.Fatalf("managers' notes leaked: %s", body)
	}
}

func TestEquipmentForeignClub(t *testing.T) {
	app := SetupTest(t)
	clubID := createClubForTest(t, app)
	otherClubID := createClubForTest(t, app)
	seedClubMember(t, otherClubID, "outsider", "LEITER")

	item := createEquipment(t, app, otherClubID, map[string]any{"kind": "OTHER", "name": "Pavillon"})
	var lent dto.ClubEquipmentDto
	callEquipment(t, app, "POST", equipmentURL(otherClubID, "/"+item.ID+"/loans"), map[string]any{"userId": "12345", "lentOn": "2026-01-10"}, http.StatusOK, &lent)

	// Managing one club gives no access to another club's item through it.
	own := equipmentURL(clubID, "/"+item.ID)
	callEquipment(t, app, "PUT", own, map[string]any{"kind": "OTHER", "name": "x"}, http.StatusNotFound, nil)
	callEquipment(t, app, "GET", own+"/loans", nil, http.StatusNotFound, nil)
	callEquipment(t, app, "POST", own+"/loans", map[string]any{"borrowerName": "x", "lentOn": "2026-01-10"}, http.StatusNotFound, nil)
	callEquipment(t, app, "POST", own+"/loans/"+lent.CurrentLoan.ID+"/return", map[string]any{"returnedOn": "2026-01-11"}, http.StatusNotFound, nil)
	var mine []dto.MyClubEquipmentLoanDto
	callEquipment(t, app, "GET", equipmentURL(clubID, "/mine"), nil, http.StatusOK, &mine)
	if len(mine) != 0 {
		t.Fatalf("loans of another club must not show up: %+v", mine)
	}

	// The borrower has to belong to the lending club.
	ownItem := createEquipment(t, app, clubID, map[string]any{"kind": "OTHER", "name": "Zelt"})
	callEquipment(t, app, "POST", equipmentURL(clubID, "/"+ownItem.ID+"/loans"), map[string]any{"userId": "outsider", "lentOn": "2026-01-10"}, http.StatusBadRequest, nil)

	// Without membership every route is closed.
	if _, err := testDB.Exec("DELETE FROM club_participant WHERE club_id = ? AND user_id = '12345'", otherClubID); err != nil {
		t.Fatal(err)
	}
	foreign := equipmentURL(otherClubID, "")
	callEquipment(t, app, "GET", foreign, nil, http.StatusForbidden, nil)
	callEquipment(t, app, "GET", foreign+"/mine", nil, http.StatusForbidden, nil)
	callEquipment(t, app, "POST", foreign, map[string]any{"kind": "OTHER", "name": "x"}, http.StatusForbidden, nil)
	callEquipment(t, app, "PUT", foreign+"/"+item.ID, map[string]any{"kind": "OTHER", "name": "x"}, http.StatusForbidden, nil)
	callEquipment(t, app, "GET", foreign+"/"+item.ID+"/loans", nil, http.StatusForbidden, nil)
	callEquipment(t, app, "POST", foreign+"/"+item.ID+"/loans", map[string]any{"borrowerName": "x", "lentOn": "2026-01-10"}, http.StatusForbidden, nil)
	callEquipment(t, app, "POST", foreign+"/"+item.ID+"/loans/"+lent.CurrentLoan.ID+"/return", map[string]any{"returnedOn": "2026-01-11"}, http.StatusForbidden, nil)
}

func TestEquipmentLoanSurvivesMemberAndClubDeletionCascades(t *testing.T) {
	app := SetupTest(t)
	clubID := createClubForTest(t, app)
	seedClubMember(t, clubID, "alice", "MITGLIED")
	item := createEquipment(t, app, clubID, map[string]any{"kind": "UNIFORM", "name": "Jacke", "size": "38"})
	callEquipment(t, app, "POST", equipmentURL(clubID, "/"+item.ID+"/loans"), map[string]any{"userId": "alice", "lentOn": "2026-01-10"}, http.StatusOK, nil)

	stillLent := func(when string) {
		t.Helper()
		got := listEquipment(t, app, clubID)[0]
		if got.CurrentLoan == nil || got.CurrentLoan.BorrowerName != "Fremd Nutzer" {
			t.Fatalf("%s: loan lost its borrower: %+v", when, got.CurrentLoan)
		}
	}
	if res := doRequest(t, app, "DELETE", "http://localhost/api/v1/clubs/"+clubID+"/members/alice"); res.StatusCode != http.StatusNoContent {
		t.Fatalf("remove member: %d", res.StatusCode)
	}
	stillLent("after leaving")
	if _, err := testDB.Exec("DELETE FROM user WHERE id = 'alice'"); err != nil {
		t.Fatalf("delete user: %v", err)
	}
	stillLent("after account deletion")

	if res := doRequest(t, app, "DELETE", "http://localhost/api/v1/clubs/"+clubID); res.StatusCode != http.StatusNoContent {
		t.Fatalf("delete club: %d", res.StatusCode)
	}
	var left int
	if err := testDB.QueryRow("SELECT (SELECT COUNT(*) FROM club_equipment) + (SELECT COUNT(*) FROM club_equipment_loan)").Scan(&left); err != nil || left != 0 {
		t.Fatalf("expected no equipment after deleting the club, got %d (%v)", left, err)
	}
}
