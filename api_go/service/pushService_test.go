package service

import (
	"net/http"
	"net/netip"
	"strings"
	"testing"
)

// Endpoints come from users; they must not lead into the inner network.
func TestPushClientOnlyReachesPublicAddresses(t *testing.T) {
	for _, address := range []string{"https://127.0.0.1/x", "https://localhost/x", "https://10.0.0.1/x", "https://169.254.169.254/x"} {
		request, _ := http.NewRequest("POST", address, nil)
		if _, err := newPushClient().Do(request); err == nil || !strings.Contains(err.Error(), "no public address") {
			t.Errorf("%s: %v", address, err)
		}
	}
	for address, want := range map[string]bool{"142.250.74.10": true, "2a00:1450:4001::1": true, "100.64.1.1": false, "192.168.1.4": false, "fd00::1": false, "0.0.0.0": false} {
		if isPublic(netip.MustParseAddr(address)) != want {
			t.Errorf("%s", address)
		}
	}
}
