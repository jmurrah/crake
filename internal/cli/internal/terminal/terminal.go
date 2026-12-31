// Package terminal renders consistent human-facing CLI output.
package terminal

import (
	"fmt"
	"image/color"
	"io"
	"os"

	"charm.land/lipgloss/v2"
)

type Printer struct{ out io.Writer }

func New(out io.Writer) Printer { return Printer{out: out} }

const (
	accentDark  = "#C856FF"
	accentLight = "#952CC4"
)

func Accent(dark bool) color.Color {
	if dark {
		return lipgloss.Color(accentDark)
	}
	return lipgloss.Color(accentLight)
}

func (p Printer) marker(text, color string) string {
	if os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb" {
		return text
	}
	return lipgloss.NewStyle().Foreground(lipgloss.Color(color)).Render(text)
}

func (p Printer) Section(text string) {
	if os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb" {
		p.Line(text)
		return
	}
	p.Line(lipgloss.NewStyle().Bold(true).Render(text))
}
func (p Printer) Line(text string) { lipgloss.Fprintln(p.out, text) }
func (p Printer) Blank()           { p.Line("") }

func (p Printer) Row(label, value string) {
	p.Line("  " + fmt.Sprintf("%-18s", label) + value)
}

func (p Printer) Success(text string) { p.Line("  " + p.marker("✓", "2") + " " + text) }
func (p Printer) Step(text string)    { p.Line("  · " + text) }
func (p Printer) Error(text string)   { p.Line(p.marker("✗", "1") + " " + text) }
func (p Printer) Prompt(text string)  { lipgloss.Fprint(p.out, "  ? "+text) }

func (p Printer) Failure(text string) { p.Line("  " + p.marker("✗", "1") + " " + text) }
