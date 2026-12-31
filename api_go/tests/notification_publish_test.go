package tests

import (
	"context"
	"net/http"
	"testing"
	"time"

	"api_go/kernel"
	"api_go/messaging/domain"

	"github.com/gofiber/fiber/v3"
)

// listen returns the news that the open pages of a user get.
func listen(t *testing.T, user kernel.UserID) <-chan domain.News {
	t.Helper()
	news, unsubscribe := testApp.Messaging.Live.Subscribe(user)
	t.Cleanup(unsubscribe)
	return news
}

func expectEvent(t *testing.T, ch <-chan domain.News, wantType domain.Type) domain.News {
	t.Helper()
	select {
	case ev := <-ch:
		if ev.Type != wantType {
			t.Fatalf("expected notification type %q, got %+v", wantType, ev)
		}
		return ev
	case <-time.After(2 * time.Second):
		t.Fatalf("expected %q notification, got none", wantType)
		return domain.News{}
	}
}

func expectNoEvent(t *testing.T, ch <-chan domain.News) {
	t.Helper()
	select {
	case ev := <-ch:
		t.Fatalf("expected no notification, got %+v", ev)
	case <-time.After(150 * time.Millisecond):
	}
}

func TestClubEventCreatePublishesToMembers(t *testing.T) {
	app := SetupTest(t)
	clubID := createClubForTest(t, app)
	clubURL := "http://localhost/api/v1/clubs/" + clubID
	seedClubMember(t, clubID, "listener", "MITGLIED")

	memberCh := listen(t, "listener")
	creatorCh := listen(t, "12345")

	start := time.Now().Add(24 * time.Hour).Format(time.RFC3339)
	created := decodeJSON[struct{ ID string }](t, postJSON(t, app, clubURL+"/events",
		map[string]any{"summary": "Probe", "eventType": "REHEARSAL", "startDate": start}), http.StatusOK)

	ev := expectEvent(t, memberCh, "club_event_created")
	if string(ev.Club) != clubID || string(ev.Event) != created.ID || ev.Preview != "Probe" {
		t.Fatalf("unexpected payload: %+v", ev)
	}
	// The creating manager is a member too and gets the event as well.
	expectEvent(t, creatorCh, "club_event_created")

	// RSVP by the member notifies managers, not the responder.
	schedule := testApp.Schedule.Events
	if err := schedule.Answer(context.Background(), kernel.ClubID(clubID), "listener", kernel.EventID(created.ID), "YES", ""); err != nil {
		t.Fatalf("answer: %v", err)
	}
	expectEvent(t, creatorCh, "club_event_response")
	expectNoEvent(t, memberCh)
}

func TestSectionEventCreatePublishesToSectionAndManagersOnly(t *testing.T) {
	app := SetupTest(t)
	clubID := createClubForTest(t, app)
	clubURL := "http://localhost/api/v1/clubs/" + clubID
	flutes := createSection(t, app, clubID, "Flöten")
	seedClubMember(t, clubID, "flutist", "MITGLIED")
	seedClubMember(t, clubID, "clarinetist", "MITGLIED")
	assignSection(t, app, clubID, "flutist", &flutes, false, fiber.StatusNoContent)

	flutistCh := listen(t, "flutist")
	clarinetistCh := listen(t, "clarinetist")
	managerCh := listen(t, "12345")

	start := time.Now().Add(24 * time.Hour).Format(time.RFC3339)
	if res := postJSON(t, app, clubURL+"/events",
		map[string]any{"summary": "Registerprobe", "eventType": "REHEARSAL", "startDate": start, "sectionId": flutes}); res.StatusCode != http.StatusOK {
		t.Fatalf("create section event: %d", res.StatusCode)
	}

	expectEvent(t, flutistCh, "club_event_created")
	expectEvent(t, managerCh, "club_event_created") // managers always notified
	expectNoEvent(t, clarinetistCh)                 // other sections stay quiet
}

func TestPinboardCreatePublishesToOtherMembers(t *testing.T) {
	app := SetupTest(t)
	clubID := createClubForTest(t, app)
	clubURL := "http://localhost/api/v1/clubs/" + clubID
	seedClubMember(t, clubID, "reader", "MITGLIED")

	readerCh := listen(t, "reader")
	authorCh := listen(t, "12345")

	post := decodeJSON[struct{ ID string }](t, postJSON(t, app, clubURL+"/pinboard",
		map[string]any{"title": "Hallo", "content": "Inhalt"}), http.StatusOK)

	ev := expectEvent(t, readerCh, "pinboard_post")
	if string(ev.Club) != clubID || ev.Post != post.ID || ev.Preview != "Hallo" {
		t.Fatalf("unexpected payload: %+v", ev)
	}
	// The author does not get notified about their own post.
	expectNoEvent(t, authorCh)
}

func TestClubFileUploadPublishesToMembers(t *testing.T) {
	app := SetupTest(t)
	clubID := createClubForTest(t, app)
	seedClubMember(t, clubID, "file-listener", "MITGLIED")

	memberCh := listen(t, "file-listener")
	uploaderCh := listen(t, "12345")

	if res := uploadFile(t, app, clubID, "Probenplan.pdf", []byte("%PDF-1.4")); res.StatusCode != http.StatusOK {
		t.Fatalf("upload file: %d", res.StatusCode)
	}

	ev := expectEvent(t, memberCh, "club_file")
	if string(ev.Club) != clubID || ev.Preview != "Probenplan.pdf" {
		t.Fatalf("unexpected payload: %+v", ev)
	}
	// The uploader knows already.
	expectNoEvent(t, uploaderCh)
}
