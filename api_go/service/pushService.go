package service

import (
	"api_go/controllers/dto"
	"api_go/db"
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"syscall"
	"time"

	webpush "github.com/SherClockHolmes/webpush-go"
	"go.uber.org/zap"
)

var ErrPushSubscription = errors.New("invalid push subscription")

const (
	pushWorkers    = 4
	pushQueue      = 1000
	pushTimeout    = 10 * time.Second
	pushTextLength = 300 // letters of a message; the push services limit the size
	maxPushURL     = 1024

	notifPushWelcome = "push_welcome"
)

// PushService sends notifications to phones and computers, also when the app is closed.
// They go through the push service of the browser's maker (Google, Apple, Mozilla …),
// encrypted, so that only the device can read them.
type PushService struct {
	queries *db.Queries
	ctx     context.Context
	appURL  string
	contact string
	client  webpush.HTTPClient
	queue   chan pushJob
	logger  *zap.SugaredLogger
	// retryAfter are the pauses before further attempts.
	retryAfter []time.Duration
}

type pushJob struct {
	userID string
	event  NotificationEvent
}

// PushClient delivers the messages. Tests replace it.
var PushClient webpush.HTTPClient = newPushClient()

// NewPushService starts the workers. mailFrom is told to the push services as contact if
// the app has no https address.
func NewPushService(queries *db.Queries, appURL, mailFrom string, logger *zap.SugaredLogger) *PushService {
	s := &PushService{
		queries: queries, ctx: context.Background(), appURL: strings.TrimRight(appURL, "/"), contact: mailFrom,
		client: PushClient, queue: make(chan pushJob, pushQueue), logger: logger,
		retryAfter: []time.Duration{5 * time.Second, 30 * time.Second},
	}
	if strings.HasPrefix(s.appURL, "https:") {
		s.contact = s.appURL
	}
	for range pushWorkers {
		go func() {
			for job := range s.queue {
				s.deliver(job)
			}
		}()
	}
	return s
}

// PublicKey returns the key browsers subscribe with.
func (s *PushService) PublicKey() (string, error) {
	key, err := s.key()
	return key.PublicKey, err
}

// key returns the key pair of this server and makes it at the first call.
func (s *PushService) key() (db.GetPushKeyRow, error) {
	key, err := s.queries.GetPushKey(s.ctx)
	if !errors.Is(err, sql.ErrNoRows) {
		return key, err
	}
	private, public, err := webpush.GenerateVAPIDKeys()
	if err != nil {
		return key, err
	}
	// Another instance may have been faster; then its key counts.
	if err := s.queries.InsertPushKey(s.ctx, db.InsertPushKeyParams{PublicKey: public, PrivateKey: private}); err != nil {
		return key, err
	}
	return s.queries.GetPushKey(s.ctx)
}

// Subscribe stores a device or updates its choices. A new one gets a first notification,
// so that people see it works.
func (s *PushService) Subscribe(userID string, in dto.PushSubscriptionPutDto) (dto.PushSubscriptionDto, error) {
	if !isPushEndpoint(in.Endpoint) || keyLength(in.P256dh) != 65 || keyLength(in.Auth) != 16 {
		return dto.PushSubscriptionDto{}, ErrPushSubscription
	}
	if in.Language != "de" {
		in.Language = "en"
	}
	hash := sha256.Sum256([]byte(in.Endpoint))
	id := hex.EncodeToString(hash[:])
	rows, err := s.queries.UpsertPushSubscription(s.ctx, db.UpsertPushSubscriptionParams{
		ID: id, UserID: userID, Endpoint: in.Endpoint, P256dh: in.P256dh, Auth: in.Auth,
		Language: in.Language, Events: in.Events, Messages: in.Messages,
	})
	if err != nil {
		return dto.PushSubscriptionDto{}, err
	}
	if rows == 1 { // MySQL counts 2 for an update
		go func() {
			if device, err := s.queries.GetPushSubscription(s.ctx, id); err == nil {
				s.send(device, pushPayload{Type: notifPushWelcome, URL: "/ui/profile/edit"})
			}
		}()
	}
	return dto.PushSubscriptionDto{ID: id}, nil
}

func (s *PushService) Unsubscribe(userID, id string) error {
	return s.queries.DeletePushSubscription(s.ctx, db.DeletePushSubscriptionParams{ID: id, UserID: userID})
}

func isPushEndpoint(endpoint string) bool {
	u, err := url.Parse(endpoint)
	return err == nil && u.Scheme == "https" && u.Host != "" && u.User == nil && len(endpoint) <= maxPushURL
}

func keyLength(key string) int {
	decoded, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(key, "="))
	if err != nil {
		return -1
	}
	return len(decoded)
}

// Notify queues an event for the devices of a user. It never blocks.
func (s *PushService) Notify(userID string, event NotificationEvent) {
	if !event.isForPush(userID, time.Now()) {
		return
	}
	select {
	case s.queue <- pushJob{userID, event}:
	default:
		s.logger.Warnf("push queue is full, %s for %s is lost", event.Type, userID)
	}
}

func (e NotificationEvent) isMessage() bool { return e.Type == NotifMessage }

// isForPush leaves out what does not deserve a sound: what people did themselves, what
// is over, and events that only refresh an open page.
func (e NotificationEvent) isForPush(userID string, now time.Time) bool {
	switch e.Type {
	case NotifMessage, NotifClubEventCreated, NotifClubEventUpdated, NotifClubEventCancelled, NotifEventReminder:
		return e.Actor != userID && (e.Start.IsZero() || e.Start.After(now))
	}
	return false
}

// pushPayload is what the service worker (ui/public/push.js) makes a notification of.
type pushPayload struct {
	Type     string `json:"type"`
	Language string `json:"language"`
	Club     string `json:"club,omitempty"`
	Sender   string `json:"sender,omitempty"`
	Text     string `json:"text,omitempty"`
	Change   string `json:"change,omitempty"`
	Start    string `json:"start,omitempty"`
	Location string `json:"location,omitempty"`
	URL      string `json:"url"`
	// Tag lets a newer notification about the same thing replace the older one.
	Tag string `json:"tag,omitempty"`
}

func (s *PushService) deliver(job pushJob) {
	devices, err := s.queries.ListPushSubscriptions(s.ctx, job.userID)
	if err != nil {
		s.logger.Warnf("push devices of %s: %v", job.userID, err)
		return
	}
	var payload *pushPayload
	for _, device := range devices {
		if job.event.isMessage() && !device.Messages || !job.event.isMessage() && !device.Events {
			continue
		}
		if payload == nil {
			made := s.payloadFor(job.event)
			payload = &made
		}
		s.send(device, *payload)
	}
}

func (s *PushService) payloadFor(event NotificationEvent) pushPayload {
	payload := pushPayload{Type: event.Type, Text: shortened(event.Preview), Change: event.Change, Location: event.Location}
	if club, err := s.queries.FindClubByID(s.ctx, event.ClubID); err == nil {
		payload.Club = club.Club.Name
	}
	if event.isMessage() {
		if sender, err := s.queries.FindUserById(s.ctx, event.Actor); err == nil {
			payload.Sender = buildDisplayName(sender.Firstname.String, sender.Lastname.String, sender.Username.String, "")
		}
		payload.URL, payload.Tag = "/ui/myMessages?clubId="+url.QueryEscape(event.ClubID), "chat-"+event.ChatID
		return payload
	}
	if !event.Start.IsZero() {
		payload.Start = event.Start.UTC().Format(time.RFC3339)
	}
	payload.URL = "/ui/clubs/" + url.PathEscape(event.ClubID) + "?section=termine&event=" + url.QueryEscape(event.EventID)
	payload.Tag = "event-" + event.EventID
	return payload
}

func shortened(text string) string {
	if letters := []rune(text); len(letters) > pushTextLength {
		return string(letters[:pushTextLength-1]) + "…"
	}
	return text
}

// send delivers to one device and forgets it when it does not want messages anymore.
func (s *PushService) send(device db.PushSubscription, payload pushPayload) {
	payload.Language = device.Language
	body, err := json.Marshal(payload)
	if err != nil {
		return
	}
	for attempt := 0; ; attempt++ {
		status, err := s.post(device, body)
		switch {
		case err == nil && status < 300:
			return
		case status == http.StatusNotFound || status == http.StatusGone:
			_ = s.Unsubscribe(device.UserID, device.ID)
			return
		case err == nil && status < 500 && status != http.StatusTooManyRequests || attempt >= len(s.retryAfter):
			s.logger.Warnf("push to a device of %s failed: status %d, %v", device.UserID, status, err)
			return
		}
		time.Sleep(s.retryAfter[attempt])
	}
}

func (s *PushService) post(device db.PushSubscription, body []byte) (int, error) {
	key, err := s.key()
	if err != nil {
		return 0, err
	}
	// The library encrypts in place, so every attempt needs its own copy.
	response, err := webpush.SendNotification(bytes.Clone(body), &webpush.Subscription{
		Endpoint: device.Endpoint, Keys: webpush.Keys{P256dh: device.P256dh, Auth: device.Auth},
	}, &webpush.Options{
		HTTPClient: s.client, Subscriber: s.contact, VAPIDPublicKey: key.PublicKey, VAPIDPrivateKey: key.PrivateKey,
		TTL: int((24 * time.Hour).Seconds()), Urgency: webpush.UrgencyHigh,
	})
	if err != nil {
		return 0, err
	}
	defer response.Body.Close()
	return response.StatusCode, nil
}

// newPushClient only talks to public addresses: the endpoints come from users, who must
// not reach the inner network through this server.
func newPushClient() *http.Client {
	dialer := &net.Dialer{Timeout: pushTimeout, Control: func(_, address string, _ syscall.RawConn) error {
		target, err := netip.ParseAddrPort(address)
		if err != nil || !isPublic(target.Addr().Unmap()) {
			return fmt.Errorf("%s is no public address", address)
		}
		return nil
	}}
	return &http.Client{
		Timeout:       pushTimeout,
		Transport:     &http.Transport{DialContext: dialer.DialContext, ForceAttemptHTTP2: true, IdleConnTimeout: time.Minute},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

var sharedAddresses = netip.MustParsePrefix("100.64.0.0/10")

func isPublic(address netip.Addr) bool {
	return address.IsGlobalUnicast() && !address.IsPrivate() && !sharedAddresses.Contains(address)
}
