package nextjs

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestInitRequiresNodeBeforeWriting(t *testing.T) {
	root := t.TempDir()
	t.Setenv("PATH", t.TempDir())
	_, err := Create(context.Background(), root, "example", DefaultConfig(), InstallOutput{})
	if err == nil || !strings.Contains(err.Error(), "check Node.js") {
		t.Fatalf("createApp returned %v, want missing Node.js error", err)
	}
	if _, err := os.Stat(filepath.Join(root, "example")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("destination exists or could not be checked: %v", err)
	}
}

func TestCancelledInitLeavesNoDestination(t *testing.T) {
	root := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := Create(ctx, root, "example", DefaultConfig(), InstallOutput{})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("createApp returned %v, want context.Canceled", err)
	}
	if _, err := os.Stat(filepath.Join(root, "example")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("destination exists or could not be checked: %v", err)
	}
}

func TestInitFromCrakeCheckoutUsesTestApps(t *testing.T) {
	root := t.TempDir()
	module := []byte("module github.com/jmurrah/crake\n\ngo 1.23.0\n")
	if err := os.WriteFile(filepath.Join(root, "go.mod"), module, 0o644); err != nil {
		t.Fatal(err)
	}
	destination := filepath.Join(root, ".test-apps", "sample-app")
	if err := os.MkdirAll(destination, 0o755); err != nil {
		t.Fatal(err)
	}

	_, err := Create(context.Background(), root, "sample-app", DefaultConfig(), InstallOutput{})
	if err == nil || !strings.Contains(err.Error(), "destination already exists: "+destination) {
		t.Fatalf("createApp returned %v, want collision at %s", err, destination)
	}
}

func TestCreateShowsVersionAndKeepsInstallerOutputOptIn(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses POSIX npm stand-ins")
	}
	bin := t.TempDir()
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	for file, script := range map[string]string{
		"node": "#!/bin/sh\n",
		"npm":  "#!/bin/sh\nprintf '\"16.5.3\"\n'\n",
		"npx": `#!/bin/sh
test "$2" = create-next-app@16.5.3 || exit 1
echo "initializer output"
mkdir -p "$3/node_modules/next"
printf '{"version":"16.5.4"}' > "$3/node_modules/next/package.json"
`,
	} {
		if err := os.WriteFile(filepath.Join(bin, file), []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, debug := range []bool{false, true} {
		var progress, logs bytes.Buffer
		install := InstallOutput{Run: func(ctx context.Context, label string, work func(context.Context) (string, error)) error {
			message, err := work(ctx)
			progress.WriteString(label + "\n" + message + "\n")
			return err
		}}
		if debug {
			install.Log = &logs
		}
		if _, err := Create(context.Background(), t.TempDir(), "example", DefaultConfig(), install); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(progress.String(), "Installing with create-next-app 16.5.3") ||
			!strings.Contains(progress.String(), "Installed Next.js 16.5.4") {
			t.Fatalf("unexpected version status: %q", &progress)
		}
		if strings.Contains(logs.String(), "initializer output") != debug {
			t.Fatalf("debug=%t, installer output=%q", debug, &logs)
		}
	}
}
