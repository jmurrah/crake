package initapp

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
)

func TestAnimatedProgressReportsInstallerOutcome(t *testing.T) {
	var out bytes.Buffer
	show := installProgress(&out, true, false)
	if err := show(context.Background(), "Installing", func(context.Context) (string, error) {
		return "Installed Next.js 16.5.3", nil
	}); err != nil || !strings.Contains(out.String(), "✓ Installed Next.js 16.5.3") {
		t.Fatalf("success returned %v, output %q", err, &out)
	}

	out.Reset()
	failed := errors.New("installer failed")
	err := show(context.Background(), "Installing", func(context.Context) (string, error) {
		return "", failed
	})
	if !errors.Is(err, failed) || strings.Contains(out.String(), "✓") {
		t.Fatalf("failure returned %v, output %q", err, &out)
	}
}
