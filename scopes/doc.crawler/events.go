package doccrawler

import (
	"encoding/json"
	"fmt"
	"sync"
	"time"
)

type EventType int

const (
	EventCrawlStart EventType = iota
	EventCrawlProgress
	EventCrawlComplete
	EventCrawlError
	EventIndexStart
	EventIndexProgress
	EventIndexComplete
	EventIndexError
)

var eventTypeNames = map[EventType]string{
	EventCrawlStart:    "crawl_start",
	EventCrawlProgress: "crawl_progress",
	EventCrawlComplete: "crawl_complete",
	EventCrawlError:    "crawl_error",
	EventIndexStart:    "index_start",
	EventIndexProgress: "index_progress",
	EventIndexComplete: "index_complete",
	EventIndexError:    "index_error",
}

func (e EventType) String() string {
	if name, ok := eventTypeNames[e]; ok {
		return name
	}
	return "unknown"
}

func (e EventType) MarshalJSON() ([]byte, error) {
	return json.Marshal(e.String())
}

type CrawlEvent struct {
	Type       EventType `json:"type"`
	SiteID     string    `json:"site_id"`
	SiteName   string    `json:"site_name"`
	URL        string    `json:"url,omitempty"`
	Progress   float64   `json:"progress"`
	PagesDone  int       `json:"pages_done"`
	PagesTotal int       `json:"pages_total,omitempty"`
	Chunks     int       `json:"chunks,omitempty"`
	Error      string    `json:"error,omitempty"`
	Timestamp  time.Time `json:"timestamp"`
}

type EventBus struct {
	mu          sync.RWMutex
	subscribers map[string]chan CrawlEvent
	nextID      int
}

func NewEventBus() *EventBus {
	return &EventBus{
		subscribers: make(map[string]chan CrawlEvent),
	}
}

func (b *EventBus) Subscribe() (string, <-chan CrawlEvent) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.nextID++
	id := fmt.Sprintf("sub-%d", b.nextID)
	ch := make(chan CrawlEvent, 64)
	b.subscribers[id] = ch
	return id, ch
}

func (b *EventBus) Unsubscribe(id string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if ch, ok := b.subscribers[id]; ok {
		close(ch)
		delete(b.subscribers, id)
	}
}

func (b *EventBus) Publish(event CrawlEvent) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	for _, ch := range b.subscribers {
		select {
		case ch <- event:
		default:
		}
	}
}

func (b *EventBus) Close() {
	b.mu.Lock()
	defer b.mu.Unlock()
	for id, ch := range b.subscribers {
		close(ch)
		delete(b.subscribers, id)
	}
}
