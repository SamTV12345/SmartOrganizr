package services

import (
	"context"
	"errors"
	"time"

	"api_go/kernel"
	"api_go/messaging/domain"
)

const (
	pushWorkers = 4
	pushQueue   = 1000
)

// Push notifies phones and computers, also when the app is closed.
type Push struct {
	devices domain.Devices
	pusher  domain.Pusher
	clubs   Clubs
	people  People
	log     Logger
	queue   chan pushJob
	// retryAfter are the pauses before further attempts.
	retryAfter []time.Duration
}

type pushJob struct {
	user kernel.UserID
	news domain.News
}

// NewPush starts the workers.
func NewPush(devices domain.Devices, pusher domain.Pusher, clubs Clubs, people People, log Logger) *Push {
	s := &Push{
		devices: devices, pusher: pusher, clubs: clubs, people: people, log: log,
		queue: make(chan pushJob, pushQueue), retryAfter: []time.Duration{5 * time.Second, 30 * time.Second},
	}
	for range pushWorkers {
		go func() {
			for job := range s.queue {
				s.deliver(context.Background(), job)
			}
		}()
	}
	return s
}

func (s *Push) PublicKey(ctx context.Context) (string, error) { return s.pusher.PublicKey(ctx) }

// Subscribe stores a device or its new choices. A new one gets a first notification, so
// that people see it works.
func (s *Push) Subscribe(ctx context.Context, device domain.Device) (id string, err error) {
	device, err = domain.NewDevice(device)
	if err != nil {
		return "", err
	}
	isNew, err := s.devices.Save(ctx, device)
	if err != nil {
		return "", err
	}
	if isNew {
		go s.send(context.Background(), device, domain.WelcomeNotification())
	}
	return device.ID, nil
}

func (s *Push) Unsubscribe(ctx context.Context, user kernel.UserID, id string) error {
	return s.devices.Remove(ctx, user, id)
}

// Notify queues news for the devices of a user. It never blocks.
func (s *Push) Notify(user kernel.UserID, news domain.News) {
	if !news.Rings(user, time.Now()) {
		return
	}
	select {
	case s.queue <- pushJob{user, news}:
	default:
		s.log.Warnf("push queue is full, %s for %s is lost", news.Type, user)
	}
}

func (s *Push) deliver(ctx context.Context, job pushJob) {
	devices, err := s.devices.Of(ctx, job.user)
	if err != nil {
		s.log.Warnf("push devices of %s: %v", job.user, err)
		return
	}
	var notification *domain.Notification
	for _, device := range devices {
		if !device.Wants(job.news) {
			continue
		}
		if notification == nil {
			made := s.notification(ctx, job.news)
			notification = &made
		}
		s.send(ctx, device, *notification)
	}
}

// notification does without the names it cannot find out.
func (s *Push) notification(ctx context.Context, news domain.News) domain.Notification {
	club, err := s.clubs.Name(ctx, news.Club)
	if err != nil {
		s.log.Warnf("name of club %s: %v", news.Club, err)
	}
	people, err := s.people.Find(ctx, []kernel.UserID{news.Actor})
	if err != nil {
		s.log.Warnf("name of %s: %v", news.Actor, err)
	}
	return domain.NewNotification(news, club, people[news.Actor].Name)
}

// send tries again for a while and forgets a device that does not want notifications.
func (s *Push) send(ctx context.Context, device domain.Device, notification domain.Notification) {
	notification.Language = device.Language
	for attempt := 0; ; attempt++ {
		err := s.pusher.Push(ctx, device, notification)
		switch {
		case err == nil:
			return
		case errors.Is(err, domain.ErrGone):
			if err := s.devices.Remove(ctx, device.User, device.ID); err != nil {
				s.log.Warnf("remove a device of %s: %v", device.User, err)
			}
			return
		case !errors.Is(err, domain.ErrTryAgain) || attempt >= len(s.retryAfter):
			s.log.Warnf("push to a device of %s failed: %v", device.User, err)
			return
		}
		time.Sleep(s.retryAfter[attempt])
	}
}
