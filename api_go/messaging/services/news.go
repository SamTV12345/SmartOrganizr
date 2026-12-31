package services

import (
	"context"

	"api_go/kernel"
	"api_go/messaging/domain"
)

// Live tells open pages at once.
type Live interface {
	Publish(user kernel.UserID, news domain.News)
}

// News brings news to open pages and to devices. It never blocks and cannot fail.
type News struct {
	live Live
	push *Push
}

func NewNews(live Live, push *Push) *News { return &News{live, push} }

func (s *News) Publish(_ context.Context, to []kernel.UserID, news domain.News) {
	for _, user := range to {
		s.push.Notify(user, news)
		s.live.Publish(user, news)
	}
}
