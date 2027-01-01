package initapp

import (
	"context"
	"errors"
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"

	"github.com/jmurrah/crake/internal/cli/internal/terminal"
)

func (w wizard) runForm(ctx context.Context, back bool, group *huh.Group) error {
	output := w.output
	if w.cursor != nil {
		if err := w.cursor.hide(); err != nil {
			return err
		}
		output = w.cursor
	}
	theme := huh.ThemeFunc(func(dark bool) *huh.Styles {
		styles := huh.ThemeBase(dark)
		accent := lipgloss.NewStyle()
		subsection := lipgloss.NewStyle().Bold(true)
		if os.Getenv("NO_COLOR") == "" && os.Getenv("TERM") != "dumb" {
			accent = accent.Foreground(terminal.Accent(dark))
		}
		for _, field := range []*huh.FieldStyles{&styles.Focused, &styles.Blurred} {
			field.Base = lipgloss.NewStyle().PaddingLeft(2)
			field.Title = subsection.MarginBottom(1)
			// Put the circle in the option so its width stays fixed when focus moves.
			field.SelectSelector = lipgloss.NewStyle()
			field.SelectedOption = lipgloss.NewStyle().Transform(func(text string) string {
				return accent.Render("●") + " " + text
			})
			field.UnselectedOption = lipgloss.NewStyle().Transform(func(text string) string {
				return "○ " + text
			})
			field.FocusedButton = lipgloss.NewStyle().Bold(true).Padding(0, 2).MarginRight(1)
			field.BlurredButton = lipgloss.NewStyle().Padding(0, 2).MarginRight(1)
			if os.Getenv("NO_COLOR") == "" && os.Getenv("TERM") != "dumb" {
				field.FocusedButton = field.FocusedButton.Background(terminal.Accent(dark)).Foreground(lipgloss.Color("0"))
			} else {
				field.FocusedButton = field.FocusedButton.Transform(func(label string) string { return "[" + label + "]" })
			}
		}
		styles.Group.Title = subsection
		return styles
	})
	form := huh.NewForm(group)
	viewHeight := 0
	if back {
		group.WithShowHelp(false)
		form.WithLayout(settingLayout{group: group, height: &viewHeight})
	}
	wentBack := false
	if back {
		form.WithProgramOptions(tea.WithFilter(func(_ tea.Model, msg tea.Msg) tea.Msg {
			if key, ok := msg.(tea.KeyPressMsg); ok && key.String() == "shift+tab" {
				wentBack = true
				return tea.QuitMsg{}
			}
			return msg
		}))
	}
	err := form.WithInput(w.input).WithOutput(output).WithTheme(theme).RunWithContext(ctx)
	if wentBack {
		// Huh leaves an interrupted inline form visible. Remove it before going back.
		if viewHeight > 0 {
			w.cursor.clearAbove(viewHeight - 1)
		}
		return errBack
	}
	if errors.Is(err, huh.ErrUserAborted) {
		return errCancelled
	}
	return err
}

func (w wizard) confirm(ctx context.Context, title, yes, no string) error {
	choice := false
	if w.plain != nil {
		if err := settingSelect(ctx, w, title, &choice, false, huh.NewOption(no, false), huh.NewOption(yes, true)); err != nil {
			return err
		}
	} else if err := w.runForm(ctx, false, huh.NewGroup(huh.NewConfirm().Title(title).Affirmative(yes).Negative(no).Value(&choice))); err != nil {
		return err
	}
	if !choice {
		return errCancelled
	}
	return nil
}

func (w wizard) selectOne(ctx context.Context, title string, options []huh.Option[string]) (string, error) {
	if len(options) == 0 {
		return "", fmt.Errorf("no available options for %s", title)
	}
	choice := options[0].Value
	err := settingSelect(ctx, w, title, &choice, false, options...)
	return choice, err
}
