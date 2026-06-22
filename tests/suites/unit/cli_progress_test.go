//go:build unit

package unit

import (
	"testing"

	"github.com/neowspack/docxer/cli"
)

func TestCLINewProgressTracker(t *testing.T) {
	pt := cli.NewProgressTracker(cli.ProgressOptions{
		Description: "Processing",
		Total:       100,
	})
	if pt == nil {
		t.Fatal("NewProgressTracker returned nil")
	}
}

func TestCLIProgressTrackerAdd(t *testing.T) {
	pt := cli.NewProgressTracker(cli.ProgressOptions{
		Description: "Adding",
		Total:       10,
	})
	pt.Add(1)
	pt.Add(2)
}

func TestCLIProgressTrackerFinish(t *testing.T) {
	pt := cli.NewProgressTracker(cli.ProgressOptions{
		Description: "Finishing",
		Total:       5,
	})
	pt.Add(5)
	pt.Finish()
}

func TestCLINewSpinner(t *testing.T) {
	s := cli.NewSpinner("loading")
	if s == nil {
		t.Fatal("NewSpinner returned nil")
	}
	s.Stop()
}

func TestCLISpinnerStop(t *testing.T) {
	s := cli.NewSpinner("work")
	s.Stop()
}

func TestCLISpinnerUpdate(t *testing.T) {
	s := cli.NewSpinner("start")
	s.Update("updated")
	s.Stop()
}
