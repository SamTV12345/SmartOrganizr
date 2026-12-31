package services

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"slices"
	"time"

	"api_go/kernel"
	"api_go/schedule/domain"

	"github.com/google/uuid"
)

// Substitutes lets managers ask musicians from outside for one event. Those have no
// account; the token of their link is all they need.
type Substitutes struct {
	events   *Events
	requests domain.Requests
	archive  Archive
	mailer   Mailer
}

func NewSubstitutes(events *Events, requests domain.Requests, archive Archive, mailer Mailer) *Substitutes {
	return &Substitutes{events, requests, archive, mailer}
}

func newToken() (string, error) {
	secret := make([]byte, domain.TokenBytes)
	_, err := rand.Read(secret)
	return hex.EncodeToString(secret), err
}

// RequestView is a request with the parts it opens.
type RequestView struct {
	domain.Request
	Opens []domain.ArchivePart
}

func partsIn(all []domain.ArchivePart, ids []kernel.PartID) []domain.ArchivePart {
	parts := make([]domain.ArchivePart, 0, len(ids))
	for _, part := range all {
		if slices.Contains(ids, part.ID) {
			parts = append(parts, part)
		}
	}
	return parts
}

func (s *Substitutes) List(ctx context.Context, club kernel.ClubID, user kernel.UserID, event kernel.EventID) ([]RequestView, error) {
	if _, _, err := s.events.Managed(ctx, club, user, event); err != nil {
		return nil, err
	}
	requests, err := s.requests.List(ctx, event)
	if err != nil {
		return nil, err
	}
	all, err := s.archive.Parts(ctx, club)
	if err != nil {
		return nil, err
	}
	views := make([]RequestView, 0, len(requests))
	for _, request := range requests {
		views = append(views, RequestView{request, partsIn(all, request.Parts)})
	}
	return views, nil
}

// Link is only known when it is made: afterwards the server has just the hash.
type Link struct{ Request, Token string }

// Ask stores a request. It never sends a mail by itself.
func (s *Substitutes) Ask(ctx context.Context, club kernel.ClubID, user kernel.UserID, request domain.Request) (Link, error) {
	event, _, err := s.events.Managed(ctx, club, user, request.Event)
	if err != nil {
		return Link{}, err
	}
	if !event.TakesAnswers(time.Now()) {
		return Link{}, domain.ErrRequestClosed
	}
	parts, err := s.archive.Parts(ctx, club)
	if err != nil {
		return Link{}, err
	}
	ofClub := make(map[kernel.PartID]bool, len(parts))
	for _, part := range parts {
		ofClub[part.ID] = true
	}
	if request, err = domain.NewRequest(request, ofClub); err != nil {
		return Link{}, err
	}
	token, err := newToken()
	if err != nil {
		return Link{}, err
	}
	request.ID, request.TokenHash = uuid.NewString(), domain.HashToken(token)
	return Link{request.ID, token}, s.requests.Create(ctx, request)
}

// existing returns a request of an event the user manages.
func (s *Substitutes) existing(ctx context.Context, club kernel.ClubID, user kernel.UserID, event kernel.EventID, id string) (domain.Request, domain.Event, error) {
	known, _, err := s.events.Managed(ctx, club, user, event)
	if err != nil {
		return domain.Request{}, known, err
	}
	request, err := s.requests.Get(ctx, event, id)
	return request, known, err
}

// Renew replaces the link; the old one stops working at once.
func (s *Substitutes) Renew(ctx context.Context, club kernel.ClubID, user kernel.UserID, event kernel.EventID, id string) (Link, error) {
	if _, _, err := s.existing(ctx, club, user, event, id); err != nil {
		return Link{}, err
	}
	token, err := newToken()
	if err != nil {
		return Link{}, err
	}
	return Link{id, token}, s.requests.ReplaceToken(ctx, event, id, domain.HashToken(token))
}

func (s *Substitutes) Revoke(ctx context.Context, club kernel.ClubID, user kernel.UserID, event kernel.EventID, id string) error {
	if _, _, err := s.existing(ctx, club, user, event, id); err != nil {
		return err
	}
	return s.requests.Revoke(ctx, event, id)
}

// Delete removes everything known about the person.
func (s *Substitutes) Delete(ctx context.Context, club kernel.ClubID, user kernel.UserID, event kernel.EventID, id string) error {
	if _, _, err := s.existing(ctx, club, user, event, id); err != nil {
		return err
	}
	return s.requests.Delete(ctx, event, id)
}

// Mail sends the link. The manager hands the token back, since the server does not have it.
func (s *Substitutes) Mail(ctx context.Context, club kernel.ClubID, user kernel.UserID, event kernel.EventID, id, token string) error {
	request, known, err := s.existing(ctx, club, user, event, id)
	if err != nil {
		return err
	}
	if err := request.MayMail(known, token, time.Now()); err != nil {
		return err
	}
	of, err := s.events.clubs.Club(ctx, club)
	if err != nil {
		return err
	}
	if err := s.mailer.SendRequest(ctx, request, of.Name, known, token); err != nil {
		return domain.ErrRequestMail
	}
	return nil
}

// PublicView is all that whoever has the link gets to see.
type PublicView struct {
	RequestView
	Event     domain.Event
	Club      string
	CanAnswer bool
}

func (s *Substitutes) byToken(ctx context.Context, token string) (domain.Request, domain.Event, error) {
	if !domain.IsToken(token) {
		return domain.Request{}, domain.Event{}, domain.ErrRequestNotFound
	}
	request, event, err := s.requests.ByToken(ctx, domain.HashToken(token))
	if err == nil && event.IsOverForHelpers(time.Now()) {
		err = domain.ErrRequestNotFound
	}
	return request, event, err
}

// Show opens the parts only to those who have accepted.
func (s *Substitutes) Show(ctx context.Context, token string) (PublicView, error) {
	request, event, err := s.byToken(ctx, token)
	if err != nil {
		return PublicView{}, err
	}
	club, err := s.events.clubs.Club(ctx, event.Club)
	if err != nil {
		return PublicView{}, err
	}
	view := PublicView{RequestView{request, nil}, event, club.Name, event.TakesAnswers(time.Now())}
	if request.Status == domain.RequestAccepted {
		all, err := s.archive.Parts(ctx, event.Club)
		if err != nil {
			return PublicView{}, err
		}
		view.Opens = partsIn(all, request.Parts)
	}
	return view, nil
}

func (s *Substitutes) Answer(ctx context.Context, token, status, comment string) (PublicView, error) {
	request, event, err := s.byToken(ctx, token)
	if err != nil {
		return PublicView{}, err
	}
	if request, err = request.Answer(event, status, comment, time.Now()); err != nil {
		return PublicView{}, err
	}
	if err := s.requests.Answer(ctx, request); err != nil {
		return PublicView{}, err
	}
	return s.Show(ctx, token)
}

// PDF returns a part under a name people recognize.
func (s *Substitutes) PDF(ctx context.Context, token string, id kernel.PartID) (name string, content []byte, err error) {
	view, err := s.Show(ctx, token)
	if err != nil {
		return "", nil, err
	}
	if view.Status != domain.RequestAccepted {
		return "", nil, domain.ErrRequestAccepted
	}
	for _, part := range view.Opens {
		if part.ID == id {
			content, err := s.archive.Content(ctx, view.Event.Club, id)
			return part.ScoreTitle + " - " + part.Name + ".pdf", content, err
		}
	}
	return "", nil, domain.ErrRequestNotFound
}
