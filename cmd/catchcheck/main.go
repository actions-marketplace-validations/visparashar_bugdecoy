// Command catchcheck runs mutation testing on the lines a change touched and
// reports the mutants that escaped the tests in a form a coding agent can act on.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/visparashar/catchcheck/internal/cli"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	code := cli.Main(ctx, os.Args[1:], os.Stdin, os.Stdout, os.Stderr)
	stop()
	os.Exit(code)
}
