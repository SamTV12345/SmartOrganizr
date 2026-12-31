package domain

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net/url"
	"strings"
	"time"

	"api_go/kernel"
	"api_go/platform/fault"
)

// Device is a browser or phone that rings. Events and Messages are its choices.
type Device struct {
	ID       string
	User     kernel.UserID
	Endpoint string // where the maker of the browser takes messages for it
	P256dh   string
	Auth     string
	Language string
	Events   bool
	Messages bool
}

const maxEndpoint = 1024

var ErrDevice = fault.New(fault.Invalid, "invalid push subscription")

// NewDevice checks what a browser sent.
func NewDevice(device Device) (Device, error) {
	if !isEndpoint(device.Endpoint) || keyLength(device.P256dh) != 65 || keyLength(device.Auth) != 16 {
		return Device{}, ErrDevice
	}
	if device.Language != "de" {
		device.Language = "en"
	}
	hash := sha256.Sum256([]byte(device.Endpoint))
	device.ID = hex.EncodeToString(hash[:])
	return device, nil
}

func isEndpoint(endpoint string) bool {
	u, err := url.Parse(endpoint)
	return err == nil && u.Scheme == "https" && u.Host != "" && u.User == nil && len(endpoint) <= maxEndpoint
}

func keyLength(key string) int {
	decoded, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(key, "="))
	if err != nil {
		return -1
	}
	return len(decoded)
}

func (d Device) Wants(news News) bool {
	if news.Type == Message {
		return d.Messages
	}
	return d.Events
}

// Notification is what a device shows. The service worker (ui/public/push.js) reads it.
type Notification struct {
	Type     Type   `json:"type"`
	Language string `json:"language"`
	Club     string `json:"club,omitempty"`
	Sender   string `json:"sender,omitempty"`
	Text     string `json:"text,omitempty"`
	Change   Change `json:"change,omitempty"`
	Start    string `json:"start,omitempty"`
	Location string `json:"location,omitempty"`
	URL      string `json:"url"`
	// Tag lets a newer notification about the same thing replace the older one.
	Tag string `json:"tag,omitempty"`
}

const maxText = 300 // letters; the makers of the browsers limit the size

func NewNotification(news News, club, sender string) Notification {
	n := Notification{Type: news.Type, Text: shortened(news.Preview), Change: news.Change, Location: news.Location, Club: club}
	if news.Type == Message {
		n.Sender = sender
		n.URL, n.Tag = "/ui/myMessages?clubId="+url.QueryEscape(string(news.Club)), "chat-"+news.Chat
		return n
	}
	if !news.Start.IsZero() {
		n.Start = news.Start.UTC().Format(time.RFC3339)
	}
	n.URL = "/ui/clubs/" + url.PathEscape(string(news.Club)) + "?section=termine&event=" + url.QueryEscape(string(news.Event))
	n.Tag = "event-" + string(news.Event)
	return n
}

func WelcomeNotification() Notification { return Notification{Type: Welcome, URL: "/ui/profile/edit"} }

func shortened(text string) string {
	if letters := []rune(text); len(letters) > maxText {
		return string(letters[:maxText-1]) + "…"
	}
	return text
}

type Devices interface {
	// Save says whether the device is new.
	Save(ctx context.Context, device Device) (isNew bool, err error)
	Of(ctx context.Context, user kernel.UserID) ([]Device, error)
	Remove(ctx context.Context, user kernel.UserID, id string) error
}

var (
	// ErrGone says that a device does not want notifications any more.
	ErrGone = errors.New("the device has unsubscribed")
	// ErrTryAgain says that a later attempt may work.
	ErrTryAgain = errors.New("not delivered yet")
)

// Pusher delivers to devices.
type Pusher interface {
	// PublicKey is what browsers subscribe with.
	PublicKey(ctx context.Context) (string, error)
	Push(ctx context.Context, device Device, notification Notification) error
}
