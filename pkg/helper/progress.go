package helper

import (
	"io"
	"os"
	"time"

	"github.com/fatih/color"
	"github.com/schollz/progressbar/v3"
	"golang.org/x/term"
)

func NewProgressBar(total int, description string) *progressbar.ProgressBar {
	return newProgressBar(total, description, color.Output, term.IsTerminal(int(os.Stdout.Fd())))
}

func newProgressBar(total int, description string, output io.Writer, interactive bool) *progressbar.ProgressBar {
	return progressbar.NewOptions(total,
		progressbar.OptionSetWriter(output),
		progressbar.OptionSetVisibility(interactive && total != 0),
		progressbar.OptionSetDescription("  "+description),
		progressbar.OptionSetWidth(20),
		progressbar.OptionShowCount(),
		progressbar.OptionSetPredictTime(false),
		progressbar.OptionThrottle(40*time.Millisecond),
		progressbar.OptionSetSpinnerChangeInterval(80*time.Millisecond),
		progressbar.OptionSpinnerCustom([]string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}),
		progressbar.OptionSetRenderBlankState(true),
		progressbar.OptionUseANSICodes(true),
		progressbar.OptionClearOnFinish(),
	)
}
