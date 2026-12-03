package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"

	"concurrency.camp/internal/camp"
	"concurrency.camp/internal/cli"
)

func main() {
	exercises, err := camp.NewRegistry(camp.GoExercises())
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	code := cli.Main(ctx, exercises, os.Args[1:], os.Stdin, os.Stdout, os.Stderr)
	stop()
	if code != 0 {
		os.Exit(code)
	}
}
