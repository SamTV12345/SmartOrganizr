// Package live brings news to the pages people have open.
package live

import (
	"sync"

	"api_go/kernel"
	"api_go/messaging/domain"
)

// Hub knows the open pages. A user may have several.
type Hub struct {
	mu    sync.RWMutex
	pages map[kernel.UserID]map[chan domain.News]struct{}
}

func NewHub() *Hub { return &Hub{pages: map[kernel.UserID]map[chan domain.News]struct{}{}} }

const buffered = 16

// Subscribe returns a channel with the news of a user and what ends that. It may be called twice.
func (h *Hub) Subscribe(user kernel.UserID) (<-chan domain.News, func()) {
	page := make(chan domain.News, buffered)
	h.mu.Lock()
	if h.pages[user] == nil {
		h.pages[user] = map[chan domain.News]struct{}{}
	}
	h.pages[user][page] = struct{}{}
	h.mu.Unlock()
	return page, sync.OnceFunc(func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		delete(h.pages[user], page)
		if len(h.pages[user]) == 0 {
			delete(h.pages, user)
		}
		close(page)
	})
}

// Publish never blocks: a page that is too slow misses news and loads them when it connects again.
func (h *Hub) Publish(user kernel.UserID, news domain.News) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for page := range h.pages[user] {
		select {
		case page <- news:
		default:
		}
	}
}
