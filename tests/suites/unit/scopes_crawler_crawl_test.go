//go:build unit

package unit

import (
	"testing"
	"time"

	"github.com/neowspack/docxer/core/config"
	"github.com/neowspack/docxer/scopes/doc.crawler"
)

func TestCrawlerNewCrawler(t *testing.T) {
	cfg := config.Defaults()
	c := doccrawler.NewCrawler(cfg)
	if c == nil {
		t.Fatal("NewCrawler returned nil")
	}
}

func TestNewRateLimiter(t *testing.T) {
	rl := doccrawler.NewRateLimiter(time.Second)
	if rl == nil {
		t.Fatal("NewRateLimiter returned nil")
	}
}

func TestRateLimiterWait(t *testing.T) {
	rl := doccrawler.NewRateLimiter(time.Nanosecond)
	rl.Wait()
	rl.Wait()
}

func TestNewBackoff(t *testing.T) {
	b := doccrawler.NewBackoff()
	if b == nil {
		t.Fatal("NewBackoff returned nil")
	}
}

func TestBackoffDuration(t *testing.T) {
	b := doccrawler.NewBackoff()
	d := b.Duration()
	if d <= 0 {
		t.Errorf("expected positive duration, got %v", d)
	}
}

func TestBackoffReset(t *testing.T) {
	b := doccrawler.NewBackoff()
	b.Increment()
	b.Increment()
	b.Reset()
	d := b.Duration()
	if d <= 0 {
		t.Errorf("expected positive duration after reset, got %v", d)
	}
}

func TestNewEventBus(t *testing.T) {
	bus := doccrawler.NewEventBus()
	if bus == nil {
		t.Fatal("NewEventBus returned nil")
	}
}

func TestEventBusSubscribePublish(t *testing.T) {
	bus := doccrawler.NewEventBus()
	id, ch := bus.Subscribe()
	if id == "" {
		t.Error("expected non-empty subscriber id")
	}
	if ch == nil {
		t.Fatal("Subscribe returned nil channel")
	}

	bus.Publish(doccrawler.CrawlEvent{
		Type:   doccrawler.EventCrawlStart,
		SiteID: "test-site",
	})

	select {
	case event := <-ch:
		if event.Type != doccrawler.EventCrawlStart {
			t.Errorf("event type = %v, want %v", event.Type, doccrawler.EventCrawlStart)
		}
		if event.SiteID != "test-site" {
			t.Errorf("site id = %q, want %q", event.SiteID, "test-site")
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for event")
	}

	bus.Unsubscribe(id)
}

func TestEventBusClose(t *testing.T) {
	bus := doccrawler.NewEventBus()
	_, ch := bus.Subscribe()
	bus.Close()

	_, ok := <-ch
	if ok {
		t.Error("expected closed channel after Close()")
	}
}

func TestIsNonHTMLFile(t *testing.T) {
	tests := []struct {
		path string
		want bool
	}{
		{"/path/to/image.jpg", true},
		{"/path/to/image.png", true},
		{"/path/to/style.css", true},
		{"/path/to/script.js", true},
		{"/path/to/page.html", false},
		{"/path/to/page.php", false},
		{"/path/to/document.pdf", true},
		{"/path/to/archive.zip", true},
		{"/path/to/file", false},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			got := doccrawler.IsNonHTMLFile(tt.path)
			if got != tt.want {
				t.Errorf("IsNonHTMLFile(%q) = %v, want %v", tt.path, got, tt.want)
			}
		})
	}
}

func TestCrawlerSetSiteProvider(t *testing.T) {
	cfg := config.Defaults()
	c := doccrawler.NewCrawler(cfg)
	c.SetSiteProvider(nil)
}

func TestCrawlerSetPageSaver(t *testing.T) {
	cfg := config.Defaults()
	c := doccrawler.NewCrawler(cfg)
	c.SetPageSaver(nil)
}
