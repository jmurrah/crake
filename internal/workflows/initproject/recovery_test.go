package initproject

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/jmurrah/crake/internal/scaffold/frameworks/nextjs"
)

func TestFinishPreservesOwnershipUntilReceiptIsRemoved(t *testing.T) {
	s, err := New(t.TempDir(), Plan{Name: "new-app", Next: nextjs.DefaultConfig(), Team: "team_Fixture"})
	if err != nil {
		t.Fatal(err)
	}
	s.ID = newAttemptID()
	if err := os.MkdirAll(s.destination, 0700); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(s.destination, ownerFile)
	if err := os.WriteFile(marker, []byte(s.ID+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	// A nonempty directory simulates an unremovable recovery path on every OS.
	if err := os.Mkdir(s.receipt, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(s.receipt, "blocked"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := s.finish(); err == nil || !s.ownsApp() || !s.Started() {
		t.Fatalf("failed finalization must preserve ownership and recovery: %v", err)
	}
	if err := os.RemoveAll(s.receipt); err != nil {
		t.Fatal(err)
	}
	if err := s.save(); err != nil {
		t.Fatal(err)
	}
	if err := s.finish(); err != nil || s.Started() {
		t.Fatalf("retry should close the recovery record: %v", err)
	}
	for _, path := range []string{s.receipt, marker} {
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatalf("expected finalized path %s to be absent: %v", path, err)
		}
	}
}
