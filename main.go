package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("ctxpack", flag.ContinueOnError)
	fs.SetOutput(stderr)
	budget := fs.Int("budget", 2048, "token budget for the context block")
	format := fs.String("format", "text", "output format: text or json")
	minScore := fs.Float64("min-score", 0, "drop snippets scoring below this value")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "usage: ctxpack [flags] <snippets-dir>")
		fs.PrintDefaults()
	}

	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 1 {
		fs.Usage()
		return 2
	}
	if *budget <= 0 {
		fmt.Fprintln(stderr, "budget must be positive")
		return 2
	}
	if *format != "text" && *format != "json" {
		fmt.Fprintf(stderr, "unknown format %q\n", *format)
		return 2
	}

	snippets, err := LoadDir(fs.Arg(0))
	if err != nil {
		fmt.Fprintf(stderr, "load snippets: %v\n", err)
		return 1
	}

	result, err := Pack(FilterByScore(snippets, *minScore), *budget)
	if err != nil {
		fmt.Fprintf(stderr, "pack snippets: %v\n", err)
		return 1
	}

	if *format == "json" {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(result); err != nil {
			fmt.Fprintf(stderr, "write json: %v\n", err)
			return 1
		}
		return 0
	}

	if _, err := io.WriteString(stdout, RenderText(result)); err != nil {
		fmt.Fprintf(stderr, "write text: %v\n", err)
		return 1
	}
	return 0
}
