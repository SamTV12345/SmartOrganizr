package domain

import (
	"time"

	"api_go/kernel"
)

// Conduct is somebody leading the others through the program: whatever they open, the
// others' play mode opens as well.
type Conduct struct {
	User  kernel.UserID
	Name  string
	Entry string
	Seen  time.Time
}

// ConductKeep is how long a conductor counts without a sign of life. The play mode sends
// one every few minutes, so a closed tablet does not lead anybody for hours.
const ConductKeep = 15 * time.Minute

func (c Conduct) IsOver(now time.Time) bool { return now.Sub(c.Seen) > ConductKeep }
