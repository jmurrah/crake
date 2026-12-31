// Command releasebuild creates a Crake executable with its pinned provider CLIs.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/jmurrah/crake/internal/toolchain"
)

const assetsDirectory = "internal/toolchain/release_assets"

func main() {
	targetOS := flag.String("os", runtime.GOOS, "target GOOS")
	targetArch := flag.String("arch", runtime.GOARCH, "target GOARCH")
	output := flag.String("output", "", "output executable path")
	flag.Parse()
	if *output == "" || flag.NArg() != 0 {
		flag.Usage()
		os.Exit(2)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := build(ctx, *targetOS, *targetArch, *output); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func build(ctx context.Context, targetOS, targetArch, output string) error {
	if err := os.Mkdir(assetsDirectory, 0700); err != nil {
		return fmt.Errorf("reserve release assets (run from the Crake checkout root): %w", err)
	}
	defer os.RemoveAll(assetsDirectory)
	if err := toolchain.DownloadReleaseAssets(ctx, targetOS+"/"+targetArch, assetsDirectory); err != nil {
		return err
	}
	command := exec.CommandContext(ctx, "go", "build", "-trimpath", "-tags=crake_release", "-o", filepath.Clean(output), "./cmd/crake")
	command.Stdout, command.Stderr = os.Stdout, os.Stderr
	command.Env = slices.DeleteFunc(command.Environ(), func(entry string) bool {
		name, _, _ := strings.Cut(entry, "=")
		name = strings.ToUpper(name)
		return name == "GOOS" || name == "GOARCH" || name == "CGO_ENABLED"
	})
	command.Env = append(command.Env, "GOOS="+targetOS, "GOARCH="+targetArch, "CGO_ENABLED=0")
	return command.Run()
}
