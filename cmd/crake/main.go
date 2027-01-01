package main

import (
	"context"
	"os"
	"os/signal"

	"github.com/charmbracelet/x/term"

	"github.com/jmurrah/crake/internal/cli"
)

func main() {
	os.Exit(execute())
}

func execute() int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	var terminal *os.File
	if (term.IsTerminal(os.Stdin.Fd()) && term.IsTerminal(os.Stderr.Fd())) {
		terminal = os.Stdin
	}
	return cli.Run(ctx, os.Args[1:], ".", terminal, os.Stdout, os.Stderr)
}
