package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"promptbox/cli"
	"promptbox/ui"
)

func main() {
	fs := flag.NewFlagSet("promptbox", flag.ContinueOnError)
	databasePath := fs.String("db", "", "database file to open, for testing")
	fs.SetOutput(io.Discard)
	fs.Usage = func() {}

	if err := fs.Parse(os.Args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			cli.Usage(os.Stdout)
			os.Exit(0)
		}
		fmt.Fprintln(os.Stderr, "promptbox:", err)
		cli.Usage(os.Stderr)
		os.Exit(2)
	}

	if fs.NArg() == 0 {
		ui.Run(*databasePath)
		return
	}

	os.Exit(cli.Run(fs.Args(), *databasePath, os.Stdout, os.Stderr))
}
