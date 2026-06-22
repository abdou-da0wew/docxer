package graceful

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

func WatchSignals(ctx context.Context, logf func(string, ...any)) context.Context {
	ctx, cancel := context.WithCancel(ctx)
	sigCh := make(chan os.Signal, 2)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		select {
		case <-ctx.Done():
			return
		case sig := <-sigCh:
			logf("Signal %v received — shutting down...", sig)
			cancel()
		}

		select {
		case <-ctx.Done():
		case <-sigCh:
			logf("Second signal received — exiting immediately")
			os.Exit(1)
		}
	}()

	return ctx
}

func ShutdownServer(srv *http.Server, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return srv.Shutdown(ctx)
}

type WaitGroup struct {
	wg  sync.WaitGroup
	ctx context.Context
}

func NewWaitGroup(ctx context.Context) *WaitGroup {
	return &WaitGroup{ctx: ctx}
}

func (wg *WaitGroup) Add(delta int) bool {
	if wg.ctx.Err() != nil {
		return false
	}
	wg.wg.Add(delta)
	return true
}

func (wg *WaitGroup) Done() {
	wg.wg.Done()
}

func (wg *WaitGroup) Wait() {
	wg.wg.Wait()
}
