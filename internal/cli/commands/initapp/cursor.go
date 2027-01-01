package initapp

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/term"
)

const (
	showTerminalCursor = "\x1b[?25h"
	hideTerminalCursor = "\x1b[?25l"
	querySyncOutput    = "\x1b[?2026$p"
	queryUnicodeMode   = "\x1b[?2027$p"
)

// formCursor keeps the terminal cursor hidden between consecutive Huh forms.
// The form renderer restores it when each form exits.
type formCursor struct {
	term.File
	hidden bool
}

func newFormCursor(input *os.File, output io.Writer) *formCursor {
	file, ok := output.(term.File)
	if !ok || input == nil || !term.IsTerminal(input.Fd()) || !term.IsTerminal(file.Fd()) {
		return nil
	}
	return &formCursor{File: file}
}

func (c *formCursor) hide() error {
	if c.hidden {
		return nil
	}
	if _, err := io.WriteString(c.File, hideTerminalCursor); err != nil {
		return err
	}
	c.hidden = true
	return nil
}

// Bubble Tea writes each rendered frame and its cursor controls in one write.
func (c *formCursor) Write(p []byte) (int, error) {
	// Short-lived forms can exit before terminal capability replies arrive.
	// Avoid queries whose replies would otherwise reach the shell.
	data := bytes.ReplaceAll(p, []byte(showTerminalCursor), []byte(hideTerminalCursor))
	data = bytes.ReplaceAll(data, []byte(querySyncOutput), nil)
	data = bytes.ReplaceAll(data, []byte(queryUnicodeMode), nil)
	n, err := c.File.Write(data)
	if err != nil {
		return 0, err
	}
	if n != len(data) {
		return 0, io.ErrShortWrite
	}
	return len(p), nil
}

func (c *formCursor) restore() {
	if c != nil && c.hidden {
		_, _ = io.WriteString(c.File, showTerminalCursor)
		c.hidden = false
	}
}

// clearAbove removes an inline view from the current cursor row upward.
func (c *formCursor) clearAbove(rows int) {
	if c == nil || rows <= 0 {
		return
	}
	if _, height, err := term.GetSize(c.Fd()); err == nil && height > 0 {
		rows = min(rows, height-1)
	}
	_, _ = io.WriteString(c.File, "\r")
	if rows > 0 {
		_, _ = fmt.Fprintf(c.File, "\x1b[%dA", rows)
	}
	_, _ = io.WriteString(c.File, "\x1b[J")
}

// clearPrinted removes newline-terminated output, including wrapped lines.
func (c *formCursor) clearPrinted(text string) {
	if c == nil {
		return
	}
	width, _, _ := term.GetSize(c.Fd())
	rows := 0
	for _, line := range strings.Split(strings.TrimSuffix(text, "\n"), "\n") {
		rows++
		if width > 0 && lipgloss.Width(line) > width {
			rows += (lipgloss.Width(line) - 1) / width
		}
	}
	c.clearAbove(rows)
}
