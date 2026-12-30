package service

import (
	"database/sql"
	"strings"
	"testing"
	"time"
)

func TestSubstituteTokenIsRandomAndHashed(t *testing.T) {
	a, hashA, err := newSubstituteToken()
	if err != nil {
		t.Fatal(err)
	}
	b, _, _ := newSubstituteToken()
	if len(a) != 64 || a == b {
		t.Fatalf("expected distinct 256-bit hex tokens, got %q and %q", a, b)
	}
	if hashA == a || hashA != hashSubstituteToken(a) || len(hashA) != 64 {
		t.Fatalf("unexpected hash %q", hashA)
	}
}

func TestSubstituteExpiryAndAnswerWindow(t *testing.T) {
	start := time.Date(2027, 5, 1, 18, 0, 0, 0, time.UTC)
	end := start.Add(3 * time.Hour)
	if got := substituteExpiry(start, sql.NullTime{Time: end, Valid: true}); !got.Equal(end) {
		t.Fatalf("with end: %v", got)
	}
	if got := substituteExpiry(start, sql.NullTime{}); !got.Equal(start.Add(24 * time.Hour)) {
		t.Fatalf("without end: %v", got)
	}
	if got := substituteExpiry(start, sql.NullTime{Time: start.Add(-time.Hour), Valid: true}); !got.Equal(start.Add(24 * time.Hour)) {
		t.Fatalf("end before start: %v", got)
	}
	if !substituteCanAnswer(start, false, start.Add(-time.Second)) || substituteCanAnswer(start, false, start) || substituteCanAnswer(start, true, start.Add(-time.Hour)) {
		t.Fatal("answers are open until the start and never for cancelled events")
	}
}

func TestSubstituteInputLimits(t *testing.T) {
	if v, ok := optionalText("  "+strings.Repeat("ü", 120)+" ", 120); !ok || !v.Valid {
		t.Fatal("limit counts characters, not bytes")
	}
	if _, ok := optionalText(strings.Repeat("a", 121), 120); ok {
		t.Fatal("too long must be rejected")
	}
	for addr, want := range map[string]bool{
		"a@example.org": true, "Name <a@example.org>": false, "a@example.org\r\nBcc: b@example.org": false, "nope": false,
	} {
		if validSubstituteEmail(addr) != want {
			t.Errorf("validSubstituteEmail(%q) != %v", addr, want)
		}
	}
}

func TestSubstituteMailEscapesContent(t *testing.T) {
	body := buildSubstituteRequestHTML("<b>Eva</b>", "Verein & Co", "<script>", "Halle", "Horn", "Hallo\n<i>du</i>",
		time.Date(2027, 5, 1, 18, 0, 0, 0, time.UTC), "https://example.org/ui/substitute/x")
	for _, bad := range []string{"<b>Eva", "<script>", "<i>du"} {
		if strings.Contains(body, bad) {
			t.Errorf("unescaped %q", bad)
		}
	}
	if !strings.Contains(body, "Hallo<br/>") || !strings.Contains(body, "20:00 Uhr") {
		t.Errorf("message or Berlin time missing: %s", body)
	}
}
