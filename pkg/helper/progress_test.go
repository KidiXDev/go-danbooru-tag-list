package helper

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
	"time"
)

type frameWriter chan string

func (w frameWriter) Write(data []byte) (int, error) {
	w <- string(data)
	return len(data), nil
}

func TestSpinnerAnimatesWhileWaitingAndStopsOnFinish(t *testing.T) {
	frames := make(frameWriter, 32)
	bar := newProgressBar(-1, "Pages fetched", frames, true)
	defer bar.Finish()
	timeout := time.NewTimer(2 * time.Second)
	defer timeout.Stop()
	seen := make(map[string]bool)
	for len(seen) < 3 {
		select {
		case frame := <-frames:
			for _, spinner := range []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"} {
				if strings.Contains(frame, spinner) {
					seen[spinner] = true
				}
			}
		case <-timeout.C:
			t.Fatal("spinner must animate without page-count updates")
		}
	}
	if err := bar.Finish(); err != nil {
		t.Fatal(err)
	}
	for len(frames) > 0 {
		<-frames
	}
	select {
	case frame := <-frames:
		t.Fatalf("spinner rendered after completion: %q", frame)
	case <-time.After(200 * time.Millisecond):
	}
}

func TestProgressClearsBeforeSummary(t *testing.T) {
	for _, total := range []int{-1, 2} {
		t.Run(fmt.Sprint(total), func(t *testing.T) {
			var output bytes.Buffer
			bar := newProgressBar(total, "Pages fetched", &output, true)
			if err := bar.Add(1); err != nil {
				t.Fatal(err)
			}
			if err := bar.Finish(); err != nil {
				t.Fatal(err)
			}
			if !bar.IsFinished() {
				t.Fatal("progress must stop rendering after completion")
			}
			fmt.Fprintln(&output, "Fetched tags.")
			if !strings.HasSuffix(output.String(), "\x1b[2K\rFetched tags.\n") {
				t.Fatalf("summary must follow a fully cleared line: %q", output.String())
			}
		})
	}
}

func TestProgressSilentForRedirectsAndEmptyExports(t *testing.T) {
	for _, tc := range []struct {
		total       int
		interactive bool
	}{{-1, false}, {2, false}, {0, true}} {
		var output bytes.Buffer
		bar := newProgressBar(tc.total, "Writing tags", &output, tc.interactive)
		if err := bar.Finish(); err != nil {
			t.Fatal(err)
		}
		if output.Len() != 0 {
			t.Fatalf("unexpected progress output: %q", output.String())
		}
	}
}
