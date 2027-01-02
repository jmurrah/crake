package initapp

import (
	"bufio"
	"io"
	"os"
	"sync"

	"charm.land/huh/v2"
	"github.com/charmbracelet/x/term"
	"github.com/jmurrah/crake/internal/cli/internal/terminal"
)

// formCursor keeps the terminal cursor hidden between consecutive Huh forms.
// The form renderer restores it when each form exits.
type formCursor struct {
	term.File
	hidden bool
}

type planStep struct {
	show func() bool
	run  func() error
}

type progressLine struct {
	label, doneLabel string
	status           string
}

type progressDisplay struct {
	out                io.Writer
	animated, color    bool
	lines              []progressLine
	frame, rows, width int
	mu                 sync.Mutex
	stop, stopped      chan struct{}
}

// settingLayout places navigation help below the current setting.
type settingLayout struct {
	group  *huh.Group
	height *int
}

type wizard struct {
	input  *os.File
	plain  *bufio.Reader
	output io.Writer
	cursor *formCursor
	ui     terminal.Printer
}
