// Package terminal renders consistent human-facing CLI output.
package terminal

import (
	"fmt"
	"image/color"
	"io"

	"charm.land/lipgloss/v2"
)

func New(out io.Writer) Printer { return Printer{out: out} }

// Accent uses the terminal's cyan palette, as in the Zsh prompt.
func Accent(_ bool) color.Color { return lipgloss.Color(AccentColor) }

func (p Printer) marker(text, color string) string {
	if !ColorEnabled() {
		return text
	}
	return lipgloss.NewStyle().Foreground(lipgloss.Color(color)).Render(text)
}

func (p Printer) Section(text string) {
	if !ColorEnabled() {
		p.Line(text)
		return
	}
	p.Line(lipgloss.NewStyle().Foreground(Accent(true)).Bold(true).Render(text))
}
func (p Printer) Line(text string) { lipgloss.Fprintln(p.out, text) }
func (p Printer) Blank()           { p.Line("") }

func (p Printer) Row(label, value string) {
	p.Line("  " + fmt.Sprintf("%-18s", label) + value)
}

func (p Printer) Success(text string) {
	p.Line("  " + p.marker(SuccessMark, SuccessColor) + " " + text)
}
func (p Printer) Step(text string)   { p.Line("  " + StepMark + " " + text) }
func (p Printer) Error(text string)  { p.Line(p.marker(FailureMark, FailureColor) + " " + text) }
func (p Printer) Prompt(text string) { lipgloss.Fprint(p.out, "  ? "+text) }

func (p Printer) Failure(text string) {
	p.Line("  " + p.marker(FailureMark, FailureColor) + " " + text)
}
