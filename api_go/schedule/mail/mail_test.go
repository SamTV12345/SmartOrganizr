package mail

import (
	"strings"
	"testing"
	"time"

	"api_go/schedule/domain"
)

func contains(t *testing.T, text string, wanted, unwanted []string) {
	t.Helper()
	for _, part := range wanted {
		if !strings.Contains(text, part) {
			t.Errorf("%q is missing in %s", part, text)
		}
	}
	for _, part := range unwanted {
		if strings.Contains(text, part) {
			t.Errorf("%q must be escaped", part)
		}
	}
}

func TestReminder(t *testing.T) {
	event := domain.Event{Title: "Probe & <b>Konzert</b>", Location: "Halle", Start: time.Date(2026, 11, 7, 18, 30, 0, 0, time.UTC)}
	contains(t, Reminder("Erika", "MV <Test>", event, "https://example.org/ui/dashboard"),
		[]string{"Hallo Erika", "MV &lt;Test&gt;", "Probe &amp; &lt;b&gt;Konzert&lt;/b&gt;", "Samstag, 07.11.2026 um 19:30 Uhr", "Ort: Halle", "https://example.org/ui/dashboard"},
		[]string{"<b>Konzert</b>"})
}

func TestRequest(t *testing.T) {
	event := domain.Event{Title: "<script>", Location: "Halle", Start: time.Date(2027, 5, 1, 18, 0, 0, 0, time.UTC)}
	request := domain.Request{Name: "<b>Eva</b>", Instrument: "Horn", Message: "Hallo\n<i>du</i>"}
	contains(t, Request(request, "Verein & Co", event, "https://example.org/ui/substitute/x"),
		[]string{"Hallo<br/>", "20:00 Uhr"}, []string{"<b>Eva", "<script>", "<i>du"})
}
