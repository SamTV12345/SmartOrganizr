package mail

import (
	"strings"
	"testing"
)

func TestInvitationEscapesNames(t *testing.T) {
	text := invitation("<script>", "", "https://example.org/ui/invite/x")
	if strings.Contains(text, "<script>") || !strings.Contains(text, "Ein Vereinsmitglied") || !strings.Contains(text, "https://example.org/ui/invite/x") {
		t.Error(text)
	}
}
