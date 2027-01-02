package toolchain

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
)

// Bundled archives are populated only by the release build.
var bundledArchives map[string]string

// DownloadReleaseAssets stages the two upstream archives selected by the build's pins.
func DownloadReleaseAssets(ctx context.Context, platform, directory string) error {
	ctx, cancel := context.WithTimeout(ctx, installTimeout)
	defer cancel()
	for _, name := range []string{Supabase, Vercel} {
		tool, err := Select(name)
		if err != nil {
			return err
		}
		archive, err := tool.artifactFor(platform)
		if err != nil {
			return err
		}
		if err := archive.download(ctx, filepath.Join(directory, name+".tar.gz")); err != nil {
			return fmt.Errorf("bundle %s %s: %w", name, tool.Version, err)
		}
	}
	return nil
}

func (a artifact) prepareArchive(ctx context.Context, tool, file string) error {
	if bundle := bundledArchives[tool]; bundle != "" {
		if err := a.writeArchive(file, strings.NewReader(bundle)); err != nil {
			return fmt.Errorf("verify bundled %s CLI: %w", tool, err)
		}
		return nil
	}
	return a.download(ctx, file)
}
