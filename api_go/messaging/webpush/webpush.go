// Package webpush delivers notifications through the makers of the browsers (Google,
// Apple, Mozilla …), encrypted, so that only the device can read them.
package webpush

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"syscall"
	"time"

	"api_go/messaging/domain"

	"github.com/SherClockHolmes/webpush-go"
)

// Keys belong to this server. They sign what it sends.
type Keys struct{ Public, Private string }

type KeyStore interface {
	// Keys stores the ones that make returns if there are none yet.
	Keys(ctx context.Context, make func() (Keys, error)) (Keys, error)
}

type Client = webpush.HTTPClient

type Pusher struct {
	keys    KeyStore
	client  Client
	contact string // whom the makers of the browsers can ask
}

var _ domain.Pusher = Pusher{}

// New takes the address of the app as contact, or a mail address if that is not https.
// Without a client it uses one that only reaches public addresses.
func New(keys KeyStore, client Client, appURL, mail string) Pusher {
	contact := mail
	if strings.HasPrefix(appURL, "https:") {
		contact = strings.TrimRight(appURL, "/")
	}
	if client == nil {
		client = newClient()
	}
	return Pusher{keys, client, contact}
}

func newKeys() (Keys, error) {
	private, public, err := webpush.GenerateVAPIDKeys()
	return Keys{Public: public, Private: private}, err
}

func (p Pusher) PublicKey(ctx context.Context) (string, error) {
	keys, err := p.keys.Keys(ctx, newKeys)
	return keys.Public, err
}

func (p Pusher) Push(ctx context.Context, device domain.Device, notification domain.Notification) error {
	keys, err := p.keys.Keys(ctx, newKeys)
	if err != nil {
		return err
	}
	body, err := json.Marshal(notification)
	if err != nil {
		return err
	}
	response, err := webpush.SendNotificationWithContext(ctx, body, &webpush.Subscription{
		Endpoint: device.Endpoint, Keys: webpush.Keys{P256dh: device.P256dh, Auth: device.Auth},
	}, &webpush.Options{
		HTTPClient: p.client, Subscriber: p.contact, VAPIDPublicKey: keys.Public, VAPIDPrivateKey: keys.Private,
		TTL: int((24 * time.Hour).Seconds()), Urgency: webpush.UrgencyHigh,
	})
	if err != nil {
		return fmt.Errorf("%w: %w", domain.ErrTryAgain, err)
	}
	defer response.Body.Close()
	return result(response.StatusCode)
}

func result(status int) error {
	switch {
	case status < 300:
		return nil
	case status == http.StatusNotFound || status == http.StatusGone:
		return domain.ErrGone
	case status >= 500 || status == http.StatusTooManyRequests:
		return fmt.Errorf("%w: status %d", domain.ErrTryAgain, status)
	}
	return fmt.Errorf("status %d", status)
}

const timeout = 10 * time.Second

// newClient only talks to public addresses: the endpoints come from users, who must not
// reach the inner network through this server.
func newClient() *http.Client {
	dialer := &net.Dialer{Timeout: timeout, Control: func(_, address string, _ syscall.RawConn) error {
		target, err := netip.ParseAddrPort(address)
		if err != nil || !isPublic(target.Addr().Unmap()) {
			return fmt.Errorf("%s is no public address", address)
		}
		return nil
	}}
	return &http.Client{
		Timeout:       timeout,
		Transport:     &http.Transport{DialContext: dialer.DialContext, ForceAttemptHTTP2: true, IdleConnTimeout: time.Minute},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

var sharedAddresses = netip.MustParsePrefix("100.64.0.0/10")

func isPublic(address netip.Addr) bool {
	return address.IsGlobalUnicast() && !address.IsPrivate() && !sharedAddresses.Contains(address)
}
