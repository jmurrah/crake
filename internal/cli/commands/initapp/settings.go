package initapp

import (
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"

	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/term"
)

var errBack = errors.New("previous setting")

func settingSelect[T comparable](ctx context.Context, w wizard, title string, value *T, back bool, options ...huh.Option[T]) error {
	if len(options) == 0 {
		return fmt.Errorf("no choices available for %s", title)
	}
	index := slices.IndexFunc(options, func(option huh.Option[T]) bool { return option.Value == *value })
	if index < 0 {
		index = 0
	}
	if w.plain == nil {
		selected := options[index].Value
		err := w.runForm(ctx, back, huh.NewGroup(huh.NewSelect[T]().Title(title).
			Options(options...).Value(&selected).Height(min(len(options)+3, 12))))
		if err == nil {
			*value = selected
		}
		return err
	}
	for {
		fmt.Fprintln(w.output, title)
		for i, option := range options {
			fmt.Fprintf(w.output, "  %d. %s\n", i+1, option.Key)
		}
		answer, err := w.readSetting(fmt.Sprintf("Enter a number [%d]", index+1), back)
		if err != nil {
			return err
		}
		if answer == "" {
			*value = options[index].Value
			return nil
		}
		if n, err := strconv.Atoi(answer); err == nil && n > 0 && n <= len(options) {
			*value = options[n-1].Value
			return nil
		}
		w.ui.Failure("Enter one of the listed numbers.")
	}
}

func settingInput(ctx context.Context, w wizard, title string, value *string, secret, back bool, validate func(string) error) error {
	if w.plain == nil {
		selected := *value
		input := huh.NewInput().Title(title).Value(&selected).Validate(validate)
		if secret {
			input.EchoMode(huh.EchoModePassword)
		}
		err := w.runForm(ctx, back, huh.NewGroup(input))
		if err == nil {
			*value = selected
		}
		return err
	}
	for {
		prompt := title
		if *value != "" && !secret {
			prompt += " [" + *value + "]"
		}
		var answer string
		var err error
		if secret && term.IsTerminal(w.input.Fd()) {
			if back {
				prompt += " (type :back to go back)"
			}
			fmt.Fprint(w.output, prompt+" > ")
			var password []byte
			password, err = term.ReadPassword(w.input.Fd())
			fmt.Fprintln(w.output)
			answer = strings.TrimSpace(string(password))
			if back && answer == ":back" {
				return errBack
			}
		} else {
			answer, err = w.readSetting(prompt, back)
		}
		if err != nil {
			return err
		}
		if answer == "" && !secret {
			answer = *value
		}
		if err := validate(answer); err != nil {
			w.ui.Failure(err.Error())
			continue
		}
		*value = answer
		return nil
	}
}

func (w wizard) readSetting(prompt string, back bool) (string, error) {
	if back {
		prompt += " (type :back to go back)"
	}
	fmt.Fprint(w.output, prompt+" > ")
	line, err := w.plain.ReadString('\n')
	if errors.Is(err, io.EOF) && line == "" {
		return "", errCancelled
	}
	if err != nil && !errors.Is(err, io.EOF) {
		return "", err
	}
	answer := strings.TrimSpace(line)
	if back && answer == ":back" {
		return "", errBack
	}
	return answer, nil
}

func settingToggle(ctx context.Context, w wizard, title string, value *bool) error {
	return settingSelect(ctx, w, title, value, true, huh.NewOption("Yes", true), huh.NewOption("No", false))
}

// settingLayout places navigation help below the current setting.
type settingLayout struct {
	group  *huh.Group
	height *int
}

func (l settingLayout) GroupWidth(_ *huh.Form, _ *huh.Group, width int) int {
	return width
}

func (l settingLayout) View(form *huh.Form) string {
	bindings := append(form.KeyBinds(), huh.NewDefaultKeyMap().Select.Prev)
	help := form.Help()
	footer := help.ShortHelpView(bindings)
	view := l.group.View() + "\n\n" + footer
	*l.height = lipgloss.Height(view)
	return view
}
