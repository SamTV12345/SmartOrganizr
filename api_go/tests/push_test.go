package tests

import (
	"api_go/service"
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
)

// device is a browser that subscribed: it can read what is sent to it.
type device struct {
	key  *ecdh.PrivateKey
	auth []byte
	path string
}

type pushMessage struct {
	Type, Language, Club, Sender, Text, Change, Start, Location, URL, Tag string
	path                                                                  string
}

// read decrypts a message as a browser does (RFC 8291).
func (d device) read(t *testing.T, body []byte) (message pushMessage) {
	t.Helper()
	salt, serverKey, content := body[:16], body[21:21+int(body[20])], body[21+int(body[20]):]
	server, err := ecdh.P256().NewPublicKey(serverKey)
	if err != nil {
		t.Fatal(err)
	}
	shared, _ := d.key.ECDH(server)
	derive := func(secret, salt []byte, info string, size int) []byte {
		key, err := hkdf.Key(sha256.New, secret, salt, info, size)
		if err != nil {
			t.Fatal(err)
		}
		return key
	}
	secret := derive(shared, d.auth, "WebPush: info\x00"+string(d.key.PublicKey().Bytes())+string(serverKey), 32)
	block, _ := aes.NewCipher(derive(secret, salt, "Content-Encoding: aes128gcm\x00", 16))
	gcm, _ := cipher.NewGCM(block)
	text, err := gcm.Open(nil, derive(secret, salt, "Content-Encoding: nonce\x00", 12), content, nil)
	if err != nil {
		t.Fatalf("decrypt: %v", err)
	}
	text = bytes.TrimRight(text, "\x00")
	if err := json.Unmarshal(text[:len(text)-1], &message); err != nil {
		t.Fatalf("%q: %v", text, err)
	}
	return message
}

// pushServer stands in for the push service of a browser maker.
type pushServer struct {
	*httptest.Server
	devices  map[string]device
	received chan pushMessage
	answer   func(path string) int
}

func newPushServer(t *testing.T) *pushServer {
	s := &pushServer{devices: map[string]device{}, received: make(chan pushMessage, 20), answer: func(string) int { return http.StatusCreated }}
	s.Server = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if !strings.HasPrefix(r.Header.Get("Authorization"), "vapid t=") {
			t.Error("not signed")
		}
		message := s.devices[r.URL.Path].read(t, body)
		message.path = r.URL.Path
		w.WriteHeader(s.answer(r.URL.Path))
		s.received <- message
	}))
	original := service.PushClient
	service.PushClient = s.Client()
	t.Cleanup(func() { service.PushClient = original; s.Close() })
	return s
}

func (s *pushServer) newDevice(path string) device {
	key, _ := ecdh.P256().GenerateKey(rand.Reader)
	d := device{key: key, auth: []byte("0123456789abcdef"), path: path}
	s.devices[path] = d
	return d
}

func (s *pushServer) body(d device, events, messages bool) map[string]any {
	return map[string]any{
		"endpoint": s.URL + d.path, "p256dh": base64.RawURLEncoding.EncodeToString(d.key.PublicKey().Bytes()),
		"auth": base64.RawURLEncoding.EncodeToString(d.auth), "language": "de", "events": events, "messages": messages,
	}
}

func (s *pushServer) expect(t *testing.T, wantType string) pushMessage {
	t.Helper()
	select {
	case message := <-s.received:
		if message.Type != wantType {
			t.Fatalf("got %+v, want %s", message, wantType)
		}
		return message
	case <-time.After(3 * time.Second):
		t.Fatalf("no %s", wantType)
		return pushMessage{}
	}
}

func (s *pushServer) expectNone(t *testing.T) {
	t.Helper()
	select {
	case message := <-s.received:
		t.Fatalf("unexpected %+v", message)
	case <-time.After(300 * time.Millisecond):
	}
}

func sendPush(t *testing.T, app *fiber.App, method, path string, body any) *http.Response {
	t.Helper()
	encoded, _ := json.Marshal(body)
	req, _ := http.NewRequest(method, "http://localhost/api/v1/"+path, bytes.NewReader(encoded))
	req.Header.Set("Content-Type", "application/json")
	res, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

type pushKeyResponse struct{ PublicKey string }
type pushIDResponse struct{ ID string }

// The test app acts as user 12345; other people's devices are stored directly.
func (s *pushServer) deviceOf(t *testing.T, app *fiber.App, userID, path string, events, messages bool) string {
	t.Helper()
	id := decodeJSON[pushIDResponse](t, sendPush(t, app, "PUT", "push/subscriptions", s.body(s.newDevice(path), events, messages)), http.StatusOK).ID
	s.expect(t, "push_welcome")
	if _, err := testDB.Exec("UPDATE push_subscription SET user_id = ? WHERE id = ?", userID, id); err != nil {
		t.Fatal(err)
	}
	return id
}

func TestPushSubscriptions(t *testing.T) {
	push := newPushServer(t)
	app := SetupTest(t)
	key := decodeJSON[pushKeyResponse](t, sendPush(t, app, "GET", "push/key", nil), http.StatusOK).PublicKey
	if again := decodeJSON[pushKeyResponse](t, sendPush(t, app, "GET", "push/key", nil), http.StatusOK).PublicKey; key == "" || again != key {
		t.Fatalf("the key must stay: %q, %q", key, again)
	}

	phone := push.newDevice("/phone")
	id := decodeJSON[pushIDResponse](t, sendPush(t, app, "PUT", "push/subscriptions", push.body(phone, true, true)), http.StatusOK).ID
	if welcome := push.expect(t, "push_welcome"); welcome.Language != "de" {
		t.Errorf("%+v", welcome)
	}
	// Opening the app again stores the same device: no second welcome.
	for _, messages := range []bool{true, false} {
		if again := decodeJSON[pushIDResponse](t, sendPush(t, app, "PUT", "push/subscriptions", push.body(phone, true, messages)), http.StatusOK).ID; again != id {
			t.Errorf("another id: %s", again)
		}
	}
	push.expectNone(t)

	for name, change := range map[string]map[string]any{
		"no https": {"endpoint": "http://127.0.0.1/x"}, "no address": {"endpoint": "x"}, "short key": {"p256dh": "AAAA"}, "no secret": {"auth": ""},
	} {
		body := push.body(phone, true, true)
		for field, value := range change {
			body[field] = value
		}
		if res := sendPush(t, app, "PUT", "push/subscriptions", body); res.StatusCode != http.StatusBadRequest {
			t.Errorf("%s: %d", name, res.StatusCode)
		}
	}

	count := func() (n int) {
		_ = testDB.QueryRow("SELECT COUNT(*) FROM push_subscription").Scan(&n)
		return n
	}
	if _, err := testDB.Exec("INSERT INTO user (id, side_bar_collapsed) VALUES ('someone-else', false)"); err != nil {
		t.Fatal(err)
	}
	_, _ = testDB.Exec("UPDATE push_subscription SET user_id = 'someone-else'")
	if sendPush(t, app, "DELETE", "push/subscriptions/"+id, nil); count() != 1 {
		t.Error("someone else's device was removed")
	}
	_, _ = testDB.Exec("UPDATE push_subscription SET user_id = '12345'")
	if res := sendPush(t, app, "DELETE", "push/subscriptions/"+id, nil); res.StatusCode != http.StatusNoContent || count() != 0 {
		t.Errorf("delete: %d, %d left", res.StatusCode, count())
	}
}

func TestPushAboutEvents(t *testing.T) {
	push := newPushServer(t)
	app := SetupTest(t)
	clubID := createClubForTest(t, app)
	seedClubMember(t, clubID, "listener", "MITGLIED")
	push.deviceOf(t, app, "listener", "/listener", true, false)
	push.deviceOf(t, app, "12345", "/me", true, true)

	start := time.Now().Add(48 * time.Hour).UTC().Truncate(time.Second)
	event := map[string]any{"summary": "Probe", "eventType": "REHEARSAL", "startDate": start.Format(time.RFC3339), "location": "Probelokal"}
	path := "clubs/" + clubID + "/events"
	var created struct{ ID string }
	if err := json.NewDecoder(sendPush(t, app, "POST", path, event).Body).Decode(&created); err != nil {
		t.Fatal(err)
	}
	got := push.expect(t, "club_event_created")
	if got.path != "/listener" || got.Text != "Probe" || got.Club == "" || got.Location != "Probelokal" || got.Start != start.Format(time.RFC3339) ||
		got.URL != "/ui/clubs/"+clubID+"?section=termine&event="+created.ID || got.Tag != "event-"+created.ID {
		t.Errorf("%+v", got)
	}
	push.expectNone(t) // who created it knows already

	path += "/" + created.ID
	update := func(field string, value any) {
		event[field] = value
		if res := sendPush(t, app, "PUT", path, event); res.StatusCode != http.StatusOK {
			t.Fatalf("update: %d", res.StatusCode)
		}
	}
	update("description", "Bitte Pultnoten mitbringen")
	push.expectNone(t)
	update("startDate", start.Add(time.Hour).Format(time.RFC3339))
	if got := push.expect(t, "club_event_updated"); got.Change != "moved" || got.Start != start.Add(time.Hour).Format(time.RFC3339) {
		t.Errorf("%+v", got)
	}
	update("location", "Festhalle")
	if got := push.expect(t, "club_event_updated"); got.Change != "relocated" || got.Location != "Festhalle" {
		t.Errorf("%+v", got)
	}
	sendPush(t, app, "POST", path+"/cancel", nil)
	push.expect(t, "club_event_cancelled")
	update("location", "Probelokal") // nobody goes there anyway
	push.expectNone(t)
	sendPush(t, app, "POST", path+"/reinstate", nil)
	if got := push.expect(t, "club_event_created"); got.Change != "reinstated" {
		t.Errorf("%+v", got)
	}
	update("startDate", time.Now().Add(-time.Hour).Format(time.RFC3339))
	push.expectNone(t) // over
}

func TestPushAboutMessages(t *testing.T) {
	push := newPushServer(t)
	app := SetupTest(t)
	clubID := createClubForTest(t, app)
	seedClubMember(t, clubID, "listener", "MITGLIED")
	push.deviceOf(t, app, "listener", "/phone", false, true)
	push.deviceOf(t, app, "listener", "/tablet", true, false)
	push.deviceOf(t, app, "listener", "/old", true, true)
	push.answer = func(path string) int {
		if path == "/old" {
			return http.StatusGone
		}
		return http.StatusCreated
	}

	res := sendPush(t, app, "POST", "clubs/"+clubID+"/messages/chats", map[string]any{"recipient_user_id": "listener", "content": strings.Repeat("ä", 400)})
	if res.StatusCode >= 300 {
		t.Fatalf("message: %d", res.StatusCode)
	}
	paths := map[string]bool{}
	for range 2 {
		got := push.expect(t, "message")
		paths[got.path] = true
		if len([]rune(got.Text)) != 300 || got.URL != "/ui/myMessages?clubId="+clubID || !strings.HasPrefix(got.Tag, "chat-") {
			t.Errorf("%+v", got)
		}
	}
	if !paths["/phone"] || !paths["/old"] {
		t.Errorf("sent to %v", paths)
	}
	push.expectNone(t)
	for range 20 { // a device that is gone is forgotten
		var left int
		_ = testDB.QueryRow("SELECT COUNT(*) FROM push_subscription").Scan(&left)
		if left == 2 {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Error("the old device is still there")
}
