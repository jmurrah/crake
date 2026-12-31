package toolchain

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const (
	installTimeout   = 5 * time.Minute
	versionTimeout   = 15 * time.Second
	maxArchiveBytes  = 256 << 20
	maxExpandedBytes = 512 << 20
)

// Install verifies the pinned archive and publishes the executable as a unit.
func (t Tool) Install(ctx context.Context, debug io.Writer) error {
	executable, err := t.ExecutablePath()
	if err != nil {
		return err
	}
	if err := checkExecutable(executable); err == nil {
		return t.verifyVersion(ctx, executable, debug)
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}

	a, err := t.currentArtifact()
	if err != nil {
		return err
	}
	destination := filepath.Dir(executable)
	parent := filepath.Dir(destination)
	if err := os.MkdirAll(parent, 0700); err != nil {
		return err
	}
	staging, err := os.MkdirTemp(parent, ".install-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(staging)
	archive := filepath.Join(staging, "release.tar.gz")

	ctx, cancel := context.WithTimeout(ctx, installTimeout)
	defer cancel()
	if err := a.prepareArchive(ctx, t.Name, archive); err != nil {
		return err
	}
	stagedExe := filepath.Join(staging, filepath.Base(executable))
	if err := extractExecutable(archive, a.Member, stagedExe); err != nil {
		return err
	}
	if err := os.Remove(archive); err != nil {
		return err
	}
	if err := t.verifyVersion(ctx, stagedExe, debug); err != nil {
		return err
	}
	if err := os.Rename(staging, destination); err != nil {
		// Another installer may have published the same verified pin.
		if checkExecutable(executable) == nil {
			return t.verifyVersion(ctx, executable, debug)
		}
		return err
	}
	return nil
}

func (a artifact) download(ctx context.Context, archive string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, a.URL, nil)
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download %s: %s", a.URL, resp.Status)
	}
	return a.writeArchive(archive, resp.Body)
}

func (a artifact) writeArchive(archive string, input io.Reader) error {
	algorithm, expected, _ := strings.Cut(a.Checksum, ":")
	var digest hash.Hash
	switch algorithm {
	case "sha256":
		digest = sha256.New()
	case "sha512":
		digest = sha512.New()
	default:
		return fmt.Errorf("unsupported archive checksum %q", algorithm)
	}
	file, err := os.Create(archive)
	if err != nil {
		return err
	}
	size, writeErr := io.Copy(io.MultiWriter(file, digest), io.LimitReader(input, maxArchiveBytes+1))
	if err := errors.Join(writeErr, file.Close()); err != nil {
		return err
	}
	if size > maxArchiveBytes {
		return errors.New("tool archive exceeds download limit")
	}
	if hex.EncodeToString(digest.Sum(nil)) != expected {
		return fmt.Errorf("checksum mismatch for %s", a.URL)
	}
	return nil
}

func extractExecutable(archive, member, executable string) error {
	file, err := os.Open(archive)
	if err != nil {
		return err
	}
	defer file.Close()
	gzipReader, err := gzip.NewReader(file)
	if err != nil {
		return err
	}
	defer gzipReader.Close()
	reader := tar.NewReader(io.LimitReader(gzipReader, maxExpandedBytes))
	for {
		header, err := reader.Next()
		if errors.Is(err, io.EOF) {
			return fmt.Errorf("archive is missing %s", member)
		}
		if err != nil {
			return err
		}
		if strings.TrimPrefix(header.Name, "./") != member {
			continue
		}
		if header.Typeflag != tar.TypeReg || header.Size <= 0 {
			return fmt.Errorf("invalid executable member %s", member)
		}
		output, err := os.OpenFile(executable, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0700)
		if err != nil {
			return err
		}
		_, writeErr := io.CopyN(output, reader, header.Size)
		return errors.Join(writeErr, output.Close())
	}
}

func (t Tool) verifyVersion(ctx context.Context, executable string, debug io.Writer) error {
	ctx, cancel := context.WithTimeout(ctx, versionTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, executable, "--version")
	cmd.Env = slices.DeleteFunc(cmd.Environ(), func(value string) bool {
		return strings.HasPrefix(strings.ToUpper(value), strings.ToUpper(t.Name)+"_")
	})
	cmd.Env = append(cmd.Env, "SUPABASE_TELEMETRY_DISABLED=1", "VERCEL_TELEMETRY_DISABLED=1")
	output, err := cmd.CombinedOutput()
	if debug != nil {
		_, _ = debug.Write(output)
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if err != nil {
		return fmt.Errorf("could not run %s at %s: %w", t.Name, executable, err)
	}
	for line := range strings.SplitSeq(string(output), "\n") {
		if strings.TrimPrefix(strings.TrimSpace(line), "v") == t.Version {
			return nil
		}
	}
	return fmt.Errorf("%s at %s did not report pinned version %s", t.Name, executable, t.Version)
}
