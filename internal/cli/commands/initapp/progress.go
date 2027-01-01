package initapp

import (
	"context"
	"fmt"
	"io"
	"strings"
	"sync"
	"time"

	"charm.land/bubbles/v2/spinner"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/term"

	"github.com/jmurrah/crake/internal/cli/internal/terminal"
	"github.com/jmurrah/crake/internal/workflows/initproject"
)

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
		ticker := time.NewTicker(100 * time.Millisecond)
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
		mark, label := "·", line.label
		switch line.status {
		case "running":
			mark = spinner.MiniDot.Frames[p.frame]
		case "done":
			mark = "✓"
			if line.doneLabel != "" {
				label = line.doneLabel
			}
		case "failed":
			mark = "✗"
		}
		if p.color {
			color := terminal.Accent(true)
			if line.status == "" {
				color = lipgloss.Color("8")
			} else if line.status == "done" {
				color = lipgloss.Color("2")
			} else if line.status == "failed" {
				color = lipgloss.Color("1")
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
	p.lines[index].status = "running"
	if p.animated {
		p.render()
	}
	p.mu.Unlock()
	err := work()
	p.mu.Lock()
	if err == nil {
		p.lines[index].status = "done"
	} else {
		p.lines[index].status = "failed"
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
	labels := map[initproject.Stage]progressLine{
		initproject.AppStage:            {label: "Create Next.js app", doneLabel: "Created Next.js app"},
		initproject.DatabaseStage:       {label: "Create Supabase project", doneLabel: "Created Supabase project"},
		initproject.DatabaseConfigStage: {label: "Connect Supabase", doneLabel: "Connected Supabase"},
		initproject.HostingStage:        {label: "Connect Vercel project", doneLabel: "Connected Vercel project"},
		initproject.DeploymentStage:     {label: "Deploy to Vercel Production", doneLabel: "Deployed to Vercel Production"},
	}
	lines := make([]progressLine, len(stages))
	index := make(map[initproject.Stage]int, len(stages))
	for i, stage := range stages {
		lines[i], index[stage] = labels[stage], i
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
