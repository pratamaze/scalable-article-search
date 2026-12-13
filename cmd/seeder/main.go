package main

import (
	"flag"
	"fmt"
	"log/slog"
	"os"
)

func main() {
	if len(os.Args) < 2 || os.Args[1] != "seed" {
		printUsage()
		os.Exit(2)
	}

	seed(os.Args[2:])
}

func seed(args []string) {
	flags := flag.NewFlagSet("seed", flag.ContinueOnError)
	flags.SetOutput(os.Stderr)

	rows := flags.Int("rows", 100000, "number of articles to generate")
	authors := flags.Int("authors", 5000, "number of authors to generate")
	seedValue := flags.Int64("seed", 42, "random seed")
	flags.Usage = func() {
		fmt.Fprintln(flags.Output(), "Usage: seeder seed [--rows N] [--authors N] [--seed N]")
		flags.PrintDefaults()
	}

	if err := flags.Parse(args); err != nil {
		os.Exit(2)
	}
	if *rows <= 0 || *authors <= 0 {
		fmt.Fprintln(os.Stderr, "--rows and --authors must be greater than zero")
		os.Exit(2)
	}

	slog.Info("seeder configuration", "rows", *rows, "authors", *authors, "seed", *seedValue)
}

func printUsage() {
	fmt.Fprintln(os.Stderr, "Usage: seeder seed [--rows N] [--authors N] [--seed N]")
}
