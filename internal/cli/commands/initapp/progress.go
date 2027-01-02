package initapp

import (
	"context"
	"fmt"
	"io"
	"strings"
	"time"

	"charm.land/bubbles/v2/spinner"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/term"
	"github.com/jmurrah/crake/internal/cli/internal/terminal"
	"github.com/jmurrah/crake/internal/workflows/initproject"
)

func startProgress(out io.Writer, animated, color bool, lines []progressLine) *progressDisplay {
	p := &progressDisplay{out: out, animated: animated, color: color, lines: lines}
	if file, ok := out.(interface{ Fd() uintptr }); ok && animated {
		width, height, err := term.GetSize(file.Fd())
		if err == nil && width > 0 && height > 0 {
			p.width = width
			rows := 0
			for _, line := range lines {
				rows += max(1, (max(lipgloss.Width(line.label), lipgloss.Width(line.doneLabel))+3+width-1)/width)
			}
			p.animated = rows < height
		}
	}
	if !p.animated {
		for _, line := range lines {
			terminal.New(out).Step(line.label)
		}
		return p
	}
	_, _ = io.WriteString(out, hideTerminalCursor)
	p.render()
	p.stop, p.stopped = make(chan struct{}), make(chan struct{})
	go func() {
		defer close(p.stopped)
		ticker := time.NewTicker(progressInterval)
		defer ticker.Stop()
		for {
			select {
			case <-p.stop:
				return
			case <-ticker.C:
				p.mu.Lock()
				p.frame = (p.frame + 1) % len(spinner.MiniDot.Frames)
				p.render()
				p.mu.Unlock()
			}
		}
	}()
	return p
}

func (p *progressDisplay) render() {
	var b strings.Builder
	if p.rows > 0 {
		fmt.Fprintf(&b, "\r\x1b[%dA\x1b[J", p.rows)
	}
	p.rows = 0
	for _, line := range p.lines {
		mark, label := terminal.StepMark, line.label
		switch line.status {
		case statusRunning:
			mark = spinner.MiniDot.Frames[p.frame]
		case statusDone:
			mark = terminal.SuccessMark
			if line.doneLabel != "" {
				label = line.doneLabel
			}
		case statusFailed:
			mark = terminal.FailureMark
		}
		if p.color {
			color := terminal.Accent(true)
			if line.status == "" {
				color = lipgloss.Color(terminal.MutedColor)
			} else if line.status == statusDone {
				color = lipgloss.Color(terminal.SuccessColor)
			} else if line.status == statusFailed {
				color = lipgloss.Color(terminal.FailureColor)
			}
			mark = lipgloss.NewStyle().Foreground(color).Render(mark)
		}
		fmt.Fprintf(&b, "  %s %s\n", mark, label)
		rows := 1
		if p.width > 0 {
			rows += max(0, (lipgloss.Width("  "+mark+" "+label)-1)/p.width)
		}
		p.rows += rows
	}
	_, _ = io.WriteString(p.out, b.String())
}

func (p *progressDisplay) run(index int, work func() error) error {
	p.mu.Lock()
	p.lines[index].status = statusRunning
	if p.animated {
		p.render()
	}
	p.mu.Unlock()
	err := work()
	p.mu.Lock()
	if err == nil {
		p.lines[index].status = statusDone
	} else {
		p.lines[index].status = statusFailed
	}
	if p.animated {
		p.render()
	} else {
		line := p.lines[index]
		if err != nil {
			terminal.New(p.out).Error(line.label)
		} else if line.doneLabel != "" {
			terminal.New(p.out).Success(line.doneLabel)
		} else {
			terminal.New(p.out).Success(line.label)
		}
	}
	p.mu.Unlock()
	return err
}

// install presents the active installer in the existing app stage.
func (p *progressDisplay) install(ctx context.Context, label string, work func(context.Context) (string, error)) error {
	if !p.animated {
		ui := terminal.New(p.out)
		ui.Step(label)
		message, err := work(ctx)
		if err == nil && message != "" {
			ui.Success(message)
		}
		return err
	}
	p.mu.Lock()
	app := &p.lines[0]
	original := app.label
	app.label = label
	p.render()
	p.mu.Unlock()
	message, err := work(ctx)
	p.mu.Lock()
	if err == nil {
		app.label = original
		if message != "" {
			app.doneLabel += " · " + message
		}
		p.render()
	}
	p.mu.Unlock()
	return err
}

func (p *progressDisplay) close() {
	if !p.animated {
		return
	}
	close(p.stop)
	<-p.stopped
	_, _ = io.WriteString(p.out, showTerminalCursor)
}

func creationProgress(out io.Writer, animated, color bool, stages []initproject.Stage) (*progressDisplay, func(initproject.Stage, func() error) error) {

	lines := make([]progressLine, len(stages))
	index := make(map[initproject.Stage]int, len(stages))
	for i, stage := range stages {
		lines[i], index[stage] = stageLabels[stage], i
	}
	p := startProgress(out, animated, color, lines)
	return p, func(stage initproject.Stage, work func() error) error {
		i, ok := index[stage]
		if !ok {
			return fmt.Errorf("unexpected creation stage %s", stage)
		}
		return p.run(i, work)
	}
}
