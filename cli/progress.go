package cli

import (
	"fmt"
	"os"
	"time"

	"github.com/schollz/progressbar/v3"
)

type ProgressTracker struct {
	bar *progressbar.ProgressBar
}

type ProgressOptions struct {
	Description string
	Total       int
}

func NewProgressTracker(opts ProgressOptions) *ProgressTracker {
	bar := progressbar.NewOptions(opts.Total,
		progressbar.OptionSetDescription(opts.Description),
		progressbar.OptionSetWriter(os.Stderr),
		progressbar.OptionSetWidth(48),
		progressbar.OptionThrottle(65*time.Millisecond),
		progressbar.OptionShowCount(),
		progressbar.OptionShowIts(),
		progressbar.OptionOnCompletion(func() { fmt.Fprint(os.Stderr, "\n") }),
		progressbar.OptionFullWidth(),
		progressbar.OptionSetRenderBlankState(true),
	)
	return &ProgressTracker{bar: bar}
}

func (p *ProgressTracker) Add(n int) {
	p.bar.Add(n)
}

func (p *ProgressTracker) Set(n int) {
	p.bar.Set(n)
}

func (p *ProgressTracker) Finish() {
	p.bar.Finish()
}

type Spinner struct {
	stop chan struct{}
	done chan struct{}
	msg  string
}

func NewSpinner(msg string) *Spinner {
	s := &Spinner{
		stop: make(chan struct{}),
		done: make(chan struct{}),
		msg:  msg,
	}
	go s.run()
	return s
}

func (s *Spinner) run() {
	defer close(s.done)
	frames := []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	i := 0
	for {
		select {
		case <-s.stop:
			fmt.Fprintf(os.Stderr, "\r✓ %s\n", s.msg)
			return
		case <-ticker.C:
			fmt.Fprintf(os.Stderr, "\r%s %s", frames[i%len(frames)], s.msg)
			i++
		}
	}
}

func (s *Spinner) Stop() {
	close(s.stop)
	<-s.done
}

func (s *Spinner) Update(msg string) {
	s.msg = msg
}
