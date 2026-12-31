package domain

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/mail"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"api_go/kernel"
	"api_go/platform/fault"
)

// Request asks a musician who is not in the club to help out. Whoever has the link may
// answer; the server only knows the hash of its token.
type Request struct {
	ID          string
	Event       kernel.EventID
	Name        string
	Instrument  string
	Email       string
	Message     string
	Status      RequestStatus
	Comment     string
	RespondedAt *time.Time
	CreatedAt   time.Time
	TokenHash   string
	Parts       []kernel.PartID
}

type RequestStatus string

const (
	RequestOpen     RequestStatus = "OPEN"
	RequestAccepted RequestStatus = "YES"
	RequestDeclined RequestStatus = "NO"
	RequestRevoked  RequestStatus = "REVOKED"
)

const (
	maxName        = 120
	maxEmail       = 254
	maxMessage     = 1000
	maxComment     = 500
	maxParts       = 50
	TokenBytes     = 32
	defaultHelping = 24 * time.Hour // how long a link lives after the start of an event without an end
)

var (
	ErrRequestInput    = fault.New(fault.Invalid, "name and instrument are required and all fields have a length limit")
	ErrRequestEmail    = fault.New(fault.Invalid, "invalid email address")
	ErrRequestPart     = fault.New(fault.Invalid, "part does not belong to this club")
	ErrRequestClosed   = fault.New(fault.Conflict, "event no longer accepts answers")
	ErrRequestRevoked  = fault.New(fault.Conflict, "request was revoked")
	ErrRequestAnswer   = fault.New(fault.Invalid, "status must be YES or NO and the comment at most 500 characters")
	ErrRequestAccepted = fault.New(fault.Forbidden, "parts are available after accepting")
	ErrRequestNoEmail  = fault.New(fault.Invalid, "request has no email address")
	ErrRequestMail     = fault.New(fault.Outside, "mail could not be sent")
	// ErrRequestNotFound covers unknown, replaced, expired and revoked links alike.
	ErrRequestNotFound = fault.New(fault.NotFound, "not found")
)

func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func IsToken(token string) bool { return len(token) == hex.EncodedLen(TokenBytes) }

// TakesAnswers says whether helpers may still say yes or no.
func (e Event) TakesAnswers(now time.Time) bool { return !e.Cancelled && now.Before(e.Start) }

// IsOverForHelpers is the moment their link stops working.
func (e Event) IsOverForHelpers(now time.Time) bool {
	end := e.Start.Add(defaultHelping)
	if e.End != nil && e.End.After(e.Start) {
		end = *e.End
	}
	return !now.Before(end)
}

// NewRequest checks the text and that the parts belong to the club.
func NewRequest(request Request, partsOfClub map[kernel.PartID]bool) (Request, error) {
	for text, limit := range map[*string]int{&request.Name: maxName, &request.Instrument: maxName, &request.Email: maxEmail, &request.Message: maxMessage} {
		*text = strings.TrimSpace(*text)
		if utf8.RuneCountInString(*text) > limit {
			return Request{}, ErrRequestInput
		}
	}
	if request.Name == "" || request.Instrument == "" || len(request.Parts) > maxParts {
		return Request{}, ErrRequestInput
	}
	if request.Email != "" && !isEmail(request.Email) {
		return Request{}, ErrRequestEmail
	}
	var parts []kernel.PartID
	for _, part := range request.Parts {
		if !partsOfClub[part] {
			return Request{}, ErrRequestPart
		}
		if !slices.Contains(parts, part) {
			parts = append(parts, part)
		}
	}
	request.Parts, request.Status = parts, RequestOpen
	return request, nil
}

func isEmail(text string) bool {
	address, err := mail.ParseAddress(text)
	return err == nil && address.Address == text && !strings.ContainsAny(text, "\r\n")
}

// Answer lets the helper say yes or no, and change that until the event starts.
func (r Request) Answer(event Event, status, comment string, now time.Time) (Request, error) {
	r.Status, r.Comment, r.RespondedAt = RequestStatus(status), strings.TrimSpace(comment), &now
	if r.Status != RequestAccepted && r.Status != RequestDeclined || utf8.RuneCountInString(r.Comment) > maxComment {
		return Request{}, ErrRequestAnswer
	}
	if !event.TakesAnswers(now) {
		return Request{}, ErrRequestClosed
	}
	return r, nil
}

// MayMail checks that the link still is the one of the request.
func (r Request) MayMail(event Event, token string, now time.Time) error {
	switch {
	case r.Status == RequestRevoked:
		return ErrRequestRevoked
	case r.TokenHash != HashToken(token):
		return ErrRequestNotFound
	case !event.TakesAnswers(now):
		return ErrRequestClosed
	case r.Email == "":
		return ErrRequestNoEmail
	}
	return nil
}

type Requests interface {
	Get(ctx context.Context, event kernel.EventID, id string) (Request, error)
	// ByToken does not find revoked requests. It also returns the event.
	ByToken(ctx context.Context, hash string) (Request, Event, error)
	List(ctx context.Context, event kernel.EventID) ([]Request, error)
	Create(ctx context.Context, request Request) error
	// ReplaceToken fails if the request was revoked.
	ReplaceToken(ctx context.Context, event kernel.EventID, id, hash string) error
	Revoke(ctx context.Context, event kernel.EventID, id string) error
	// Answer changes nothing if the link was replaced or revoked meanwhile.
	Answer(ctx context.Context, request Request) error
	Delete(ctx context.Context, event kernel.EventID, id string) error
}

// ArchivePart is a part a helper gets to see.
type ArchivePart struct {
	ID         kernel.PartID
	Name       string
	ScoreTitle string
}
