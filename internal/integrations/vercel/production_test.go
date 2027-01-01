package vercel

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestSubmitProductionDistinguishesLocalStartFailure(t *testing.T) {
	dir := t.TempDir()
	target := Target{Team: "team_Fixture", Project: "prj_Fixture"}
	const attempt = "0123456789abcdef0123456789abcdef"
	session := &Session{path: filepath.Join(dir, "not-installed")}
	if err := session.SubmitProduction(t.Context(), dir, target, attempt); !errors.Is(err, ErrSubmissionNotStarted) {
		t.Fatalf("missing executable should be safe to retry, got %v", err)
	}
	if runtime.GOOS == "windows" {
		return
	}
	session.path = filepath.Join(dir, "vercel")
	if err := os.WriteFile(session.path, []byte("#!/bin/sh\nexit 1\n"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := session.SubmitProduction(t.Context(), dir, target, attempt); err == nil || errors.Is(err, ErrSubmissionNotStarted) {
		t.Fatalf("started process with nonzero exit should require reconciliation, got %v", err)
	}
}
