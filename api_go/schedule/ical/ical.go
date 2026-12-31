// Package ical reads and writes calendars in the format iCalendar.
package ical

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"api_go/schedule/domain"

	ics "github.com/arran4/golang-ical"
)

// Client loads calendars from other servers.
type Client struct{ http *http.Client }

func NewClient() Client { return Client{&http.Client{Timeout: 30 * time.Second}} }

func (c Client) request(ctx context.Context, method, url string) (*http.Response, error) {
	request, err := http.NewRequestWithContext(ctx, method, url, nil)
	if err != nil {
		return nil, err
	}
	response, err := c.http.Do(request)
	if err == nil && response.StatusCode >= 400 {
		response.Body.Close()
		return nil, fmt.Errorf("status %d", response.StatusCode)
	}
	return response, err
}

func (c Client) Check(ctx context.Context, url string) error {
	response, err := c.request(ctx, http.MethodHead, url)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if kind := response.Header.Get("Content-Type"); !strings.Contains(kind, "text/calendar") {
		return fmt.Errorf("%q is no calendar", kind)
	}
	return nil
}

func (c Client) Load(ctx context.Context, url string) ([]domain.Appointment, error) {
	response, err := c.request(ctx, http.MethodGet, url)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	calendar, err := ics.ParseCalendar(response.Body)
	if err != nil {
		return nil, err
	}
	return appointments(calendar), nil
}

// appointments leaves out what has no id or no time.
func appointments(calendar *ics.Calendar) []domain.Appointment {
	var found []domain.Appointment
	for _, event := range calendar.Events() {
		start, startErr := event.GetStartAt()
		end, endErr := event.GetEndAt()
		uid := valueOf(event, "UID")
		if startErr != nil || endErr != nil || uid == "" {
			continue
		}
		zone, description := valueOf(event, "TZID"), valueOf(event, "DESCRIPTION")
		appointment := domain.Appointment{
			UID: uid, Title: valueOf(event, "SUMMARY"), URL: valueOf(event, "URL"), Zone: &zone, Description: &description, Start: &start, End: &end,
		}
		appointment.GeoX, appointment.GeoY = position(valueOf(event, "GEO"))
		if location := valueOf(event, "LOCATION"); location != "" {
			appointment.Location = &location
		}
		found = append(found, appointment)
	}
	return found
}

func valueOf(event *ics.VEvent, name string) string {
	property := event.GetProperty(ics.ComponentProperty(name))
	if property == nil {
		return ""
	}
	return strings.TrimSpace(property.Value)
}

// position reads "49.27;6.79".
func position(text string) (x, y *float64) {
	first, second, found := strings.Cut(text, ";")
	if !found {
		return nil, nil
	}
	a, errA := strconv.ParseFloat(first, 64)
	b, errB := strconv.ParseFloat(second, 64)
	if errA != nil || errB != nil {
		return nil, nil
	}
	return &a, &b
}

// Write makes a calendar of events.
func Write(events []domain.Overview) string {
	calendar := ics.NewCalendar()
	calendar.SetMethod(ics.MethodPublish)
	calendar.SetProductId("-//SmartOrganizr//club-events//EN")
	for _, event := range events {
		entry := calendar.AddEvent(string(event.ID))
		entry.SetDtStampTime(event.UpdatedAt.UTC())
		entry.SetStartAt(event.Start.UTC())
		if event.End != nil {
			entry.SetEndAt(event.End.UTC())
		}
		entry.SetSummary(event.ClubName + ": " + event.Title)
		if event.Location != "" {
			entry.SetLocation(event.Location)
		}
		if event.Description != "" {
			entry.SetDescription(event.Description)
		}
		if event.Cancelled {
			entry.SetStatus(ics.ObjectStatusCancelled)
		}
	}
	return calendar.Serialize()
}
