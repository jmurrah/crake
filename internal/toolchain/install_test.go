package toolchain

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestInstallRejectsCorruptArchiveAndCanRetry(t *testing.T) {
	t.Setenv(CacheEnv, t.TempDir())
	const executable = "fixture"
	goodArchive := fixtureArchive(t, executable, "#!/bin/sh\necho 1.2.3\n")
	requests := 0
	previous := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = previous })
	http.DefaultTransport = archiveTransport(func(_ *http.Request) (*http.Response, error) {
		requests++
		payload := goodArchive
		if requests == 1 {
			payload = []byte("corrupt download")
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(bytes.NewReader(payload))}, nil
	})
	tool := Tool{
		Name: executable, Version: "1.2.3",
		Artifacts: map[string]artifact{
			runtime.GOOS + "/" + runtime.GOARCH: {
				URL: "https://example.test/fixture.tar.gz", Member: executable,
				Checksum: fmt.Sprintf("sha256:%x", sha256.Sum256(goodArchive)),
			},
		},
	}
	path, err := tool.ExecutablePath()
	if err != nil {
		t.Fatal(err)
	}
	if err := tool.Install(t.Context(), nil); err == nil || !strings.Contains(err.Error(), "checksum mismatch") {
		t.Fatalf("expected checksum mismatch, got %v", err)
	}
	if _, err := os.Stat(filepath.Dir(path)); !os.IsNotExist(err) {
		t.Fatalf("unverified install became visible: %v", err)
	}
	if runtime.GOOS == "windows" {
		return // The retry uses a shell fixture. Release CI runs native Windows executables.
	}
	for range 2 {
		if err := tool.Install(t.Context(), nil); err != nil {
			t.Fatal(err)
		}
	}
	if err := checkExecutable(path); err != nil || requests != 2 {
		t.Fatalf("expected a reusable installation after one retry, got %d downloads and %v", requests, err)
	}
}

func TestLookupUnpacksPinnedBundleWithoutDownloading(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("release lookup fixture uses a POSIX shell")
	}
	t.Setenv(CacheEnv, t.TempDir())
	const name = "fixture"
	data := fixtureArchive(t, name, "#!/bin/sh\necho 1.2.3\n")
	originalPins, originalBundles, originalTransport := pins, bundledArchives, http.DefaultTransport
	t.Cleanup(func() {
		pins, bundledArchives, http.DefaultTransport = originalPins, originalBundles, originalTransport
	})
	var err error
	pins, err = json.Marshal(map[string]Tool{
		name: {Version: "1.2.3", Artifacts: map[string]artifact{
			runtime.GOOS + "/" + runtime.GOARCH: {
				URL: "https://example.test/fixture.tar.gz", Member: name,
				Checksum: fmt.Sprintf("sha256:%x", sha256.Sum256(data)),
			},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	http.DefaultTransport = archiveTransport(func(_ *http.Request) (*http.Response, error) {
		t.Fatal("bundled lookup attempted a download")
		return nil, nil
	})

	bundledArchives = map[string]string{name: "corrupt bundle"}
	if _, err := Lookup(t.Context(), name); err == nil || !strings.Contains(err.Error(), "checksum mismatch") {
		t.Fatalf("expected bundle integrity failure, got %v", err)
	}

	bundledArchives[name] = string(data)
	path, err := Lookup(t.Context(), name)
	if err != nil {
		t.Fatal(err)
	}
	if err := checkExecutable(path); err != nil {
		t.Fatal(err)
	}
}
func fixtureArchive(t *testing.T, name, script string) []byte {
	t.Helper()
	var output bytes.Buffer
	compressed := gzip.NewWriter(&output)
	archive := tar.NewWriter(compressed)
	if err := archive.WriteHeader(&tar.Header{Name: name, Mode: 0700, Size: int64(len(script))}); err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(archive, script); err != nil {
		t.Fatal(err)
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	if err := compressed.Close(); err != nil {
		t.Fatal(err)
	}
	return output.Bytes()
}

type archiveTransport func(*http.Request) (*http.Response, error)

func (transport archiveTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return transport(req)
}
