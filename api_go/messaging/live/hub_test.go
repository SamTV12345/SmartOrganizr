package live

import (
	"testing"

	"api_go/messaging/domain"
)

func TestHubDeliversToEveryPageOfUser(t *testing.T) {
	hub := NewHub()
	first, endFirst := hub.Subscribe("a")
	second, endSecond := hub.Subscribe("a")
	other, endOther := hub.Subscribe("b")
	defer endSecond()
	defer endOther()

	hub.Publish("a", domain.News{Preview: "1"})
	if len(first) != 1 || len(second) != 1 || len(other) != 0 {
		t.Fatalf("%d %d %d", len(first), len(second), len(other))
	}
	if news := <-first; news.Preview != "1" {
		t.Errorf("%+v", news)
	}

	endFirst()
	endFirst()
	hub.Publish("a", domain.News{Preview: "2"})
	if len(first) != 0 || len(second) != 2 {
		t.Errorf("after the first page closed: %d %d", len(first), len(second))
	}
}

func TestHubDoesNotWaitForSlowPages(t *testing.T) {
	hub := NewHub()
	page, end := hub.Subscribe("a")
	defer end()
	for range buffered + 5 {
		hub.Publish("a", domain.News{})
	}
	if len(page) != buffered {
		t.Errorf("%d", len(page))
	}
}
