//go:build unit

package unit

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/neowspack/docxer/core/graceful"
)

func TestGracefulNewWaitGroup(t *testing.T) {
	ctx := context.Background()
	wg := graceful.NewWaitGroup(ctx)
	if wg == nil {
		t.Fatal("NewWaitGroup returned nil")
	}
}

func TestGracefulWaitGroupAddDone(t *testing.T) {
	ctx := context.Background()
	wg := graceful.NewWaitGroup(ctx)
	ok := wg.Add(1)
	if !ok {
		t.Fatal("Add returned false on non-cancelled context")
	}
	wg.Done()
}

func TestGracefulWaitGroupWait(t *testing.T) {
	ctx := context.Background()
	wg := graceful.NewWaitGroup(ctx)

	var counter atomic.Int64
	wg.Add(1)
	go func() {
		time.Sleep(50 * time.Millisecond)
		counter.Add(1)
		wg.Done()
	}()

	wg.Wait()
	if counter.Load() != 1 {
		t.Errorf("expected counter=1, got %d", counter.Load())
	}
}

func TestGracefulNewWaitGroupCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	wg := graceful.NewWaitGroup(ctx)
	cancel()

	ok := wg.Add(1)
	if ok {
		t.Error("Add should return false on cancelled context")
	}
}

func TestGracefulWatchSignals(t *testing.T) {
	ctx := context.Background()
	logf := func(_ string, _ ...any) {}
	result := graceful.WatchSignals(ctx, logf)
	if result == nil {
		t.Fatal("WatchSignals returned nil")
	}
	select {
	case <-result.Done():
		t.Error("context should not be done immediately")
	default:
	}
}
