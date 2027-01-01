package initapp

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"charm.land/bubbles/v2/spinner"

	"github.com/jmurrah/crake/internal/workflows/initproject"
)

func TestCreationProgressShowsAllStagesAndStopsOnFailure(t *testing.T) {
	var out bytes.Buffer
	stages := []initproject.Stage{
		initproject.AppStage, initproject.DatabaseStage, initproject.DatabaseConfigStage,
		initproject.HostingStage, initproject.DeploymentStage,
	}
	display, stage := creationProgress(&out, true, false, stages)
	display.mu.Lock()
	initial := out.String()
	display.mu.Unlock()
	if !strings.Contains(initial, "· Create Next.js app") ||
		!strings.Contains(initial, "· Deploy to Vercel Production") {
		t.Fatalf("initial stages missing: %q", initial)
	}
	if err := stage(initproject.AppStage, func() error {
		display.mu.Lock()
		running := out.String()
		active := spinner.MiniDot.Frames[display.frame]
		display.mu.Unlock()
		if !strings.Contains(running, active+" Create Next.js app") ||
			!strings.Contains(running, "· Create Supabase project") {
			t.Errorf("incorrect running markers: %q", running)
		}
		return display.install(t.Context(), "Installing with create-next-app 16.5.3", func(context.Context) (string, error) {
			display.mu.Lock()
			defer display.mu.Unlock()
			if !strings.Contains(out.String(), "Installing with create-next-app 16.5.3") {
				t.Error("installer version was not shown while running")
			}
			return "Installed Next.js 16.5.3", nil
		})
	}); err != nil {
		t.Fatal(err)
	}
	failed := errors.New("provider failed")
	if err := stage(initproject.DatabaseStage, func() error { return failed }); !errors.Is(err, failed) {
		t.Fatalf("got %v, want %v", err, failed)
	}
	display.close()
	if !strings.Contains(out.String(), "✓ Created Next.js app · Installed Next.js 16.5.3") ||
		!strings.Contains(out.String(), "✗ Create Supabase project") ||
		strings.Contains(out.String(), "✓ Connected Vercel project") {
		t.Fatalf("incorrect stage results: %q", out.String())
	}
}
