package toolchain

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"embed"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const (
	referenceDir         = "reference"
	docsDir              = "docs"
	compressedDocsSuffix = ".gz"
)

//go:embed reference
var reference embed.FS

// ExportDocs materializes a content-addressed reference bundle without network access.
func ExportDocs() (string, error) {
	files := map[string][]byte{"tools.json": pins}
	err := fs.WalkDir(reference, referenceDir, func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		data, err := reference.ReadFile(name)
		if err != nil {
			return err
		}
		if strings.HasSuffix(name, compressedDocsSuffix) {
			reader, err := gzip.NewReader(bytes.NewReader(data))
			if err != nil {
				return fmt.Errorf("open provider reference %s: %w", name, err)
			}
			defer reader.Close()
			data, err = io.ReadAll(reader)
			if err != nil {
				return fmt.Errorf("expand provider reference %s: %w", name, err)
			}
			name = strings.TrimSuffix(name, compressedDocsSuffix)
		}
		files[strings.TrimPrefix(name, referenceDir+"/")] = data
		return nil
	})
	if err != nil {
		return "", err
	}
	root, err := cacheDir()
	if err != nil {
		return "", err
	}

	// Include filenames and file digests so builds with any changed reference get a new path.
	var snapshot strings.Builder
	for _, name := range slices.Sorted(maps.Keys(files)) {
		fmt.Fprintf(&snapshot, "%x  %s\n", sha256.Sum256(files[name]), name)
	}
	bundleID := sha256.Sum256([]byte(snapshot.String()))
	parent := filepath.Join(root, docsDir)
	destination := filepath.Join(parent, fmt.Sprintf("%x", bundleID))
	files["SHA256SUMS"] = []byte(snapshot.String())
	if _, err := os.Stat(destination); err == nil {
		return destination, verifyDocs(destination, files)
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}

	if err := os.MkdirAll(parent, 0700); err != nil {
		return "", err
	}
	staging, err := os.MkdirTemp(parent, ".export-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(staging)
	for name, content := range files {
		file := filepath.Join(staging, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
			return "", err
		}
		if err := os.WriteFile(file, content, 0600); err != nil {
			return "", err
		}
	}
	if err := os.Rename(staging, destination); err != nil {
		if _, statErr := os.Stat(destination); statErr != nil {
			return "", err
		}
		return destination, verifyDocs(destination, files)
	}
	return destination, nil
}

func verifyDocs(directory string, expected map[string][]byte) error {
	for name, content := range expected {
		current, err := os.ReadFile(filepath.Join(directory, filepath.FromSlash(name)))
		if err != nil || !bytes.Equal(current, content) {
			return fmt.Errorf("managed docs differ at %s. Remove that docs bundle and run crake docs again (%s)", filepath.Join(directory, name), SetupDocs)
		}
	}
	return nil
}
