package domain

import (
	"encoding/base64"
	"strings"
	"testing"
	"time"
)

func TestWhatRings(t *testing.T) {
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	for name, c := range map[string]struct {
		news News
		want bool
	}{
		"message of somebody":   {News{Type: Message, Actor: "b"}, true},
		"own message":           {News{Type: Message, Actor: "a"}, false},
		"event to come":         {News{Type: EventUpdated, Actor: "b", Start: now.Add(time.Hour)}, true},
		"event that is over":    {News{Type: EventUpdated, Actor: "b", Start: now.Add(-time.Hour)}, false},
		"only refreshes a page": {News{Type: EventConducted, Actor: "b"}, false},
	} {
		if got := c.news.Rings("a", now); got != c.want {
			t.Errorf("%s: %v", name, got)
		}
	}
}

func TestNewDevice(t *testing.T) {
	key := func(length int) string { return base64.RawURLEncoding.EncodeToString(make([]byte, length)) }
	valid := Device{Endpoint: "https://push.example.org/x", P256dh: key(65), Auth: key(16) + "==", Language: "fr"}
	if device, err := NewDevice(valid); err != nil || device.Language != "en" || device.ID == "" {
		t.Errorf("%+v %v", device, err)
	}
	for name, change := range map[string]func(*Device){
		"http":       func(d *Device) { d.Endpoint = "http://push.example.org/x" },
		"password":   func(d *Device) { d.Endpoint = "https://a:b@push.example.org/x" },
		"long":       func(d *Device) { d.Endpoint += strings.Repeat("x", maxEndpoint) },
		"short key":  func(d *Device) { d.P256dh = key(64) },
		"no key":     func(d *Device) { d.Auth = "" },
		"no base 64": func(d *Device) { d.Auth = "???" },
	} {
		device := valid
		change(&device)
		if _, err := NewDevice(device); err == nil {
			t.Errorf("%s must not pass", name)
		}
	}
}
