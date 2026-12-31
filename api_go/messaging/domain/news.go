// Package domain holds what people tell each other and what they are told: chats, news and
// the devices that ring.
package domain

import (
	"time"

	"api_go/kernel"
)

// News is something that happened and that open pages or devices show.
type News struct {
	Type    Type
	Club    kernel.ClubID
	Chat    string
	Post    string
	Event   kernel.EventID
	Preview string
	// The rest is only for devices; an open page loads what it needs.
	Actor    kernel.UserID // who caused it and does not need to be told
	Start    time.Time
	Location string
	Change   Change
}

type Type string

const (
	Message        Type = "message"
	EventCreated   Type = "club_event_created"
	EventUpdated   Type = "club_event_updated"
	EventCancelled Type = "club_event_cancelled"
	EventAnswered  Type = "club_event_response"
	EventConducted Type = "club_event_conducted" // somebody leads through the program
	EventReminder  Type = "club_event_reminder"
	PostPublished  Type = "pinboard_post"
	FilePublished  Type = "club_file"
	Welcome        Type = "push_welcome" // the first one a device gets
)

// Change says what is new about an event.
type Change string

const (
	Moved      Change = "moved"      // another time
	Relocated  Change = "relocated"  // another place
	Reinstated Change = "reinstated" // takes place after all
)

// Rings leaves out what does not deserve a sound: what people did themselves, what is
// over, and news that only refresh an open page.
func (n News) Rings(user kernel.UserID, now time.Time) bool {
	switch n.Type {
	case Message, EventCreated, EventUpdated, EventCancelled, EventReminder:
		return n.Actor != user && (n.Start.IsZero() || n.Start.After(now))
	}
	return false
}
