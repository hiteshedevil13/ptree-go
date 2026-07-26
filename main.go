package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

type options struct {
	name  string
	depth int
	json  bool
}

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	opts, err := parseOptions(args, out)
	if err != nil {
		return err
	}
	procs, err := readProcesses("/proc")
	if err != nil {
		return fmt.Errorf("read processes: %w", err)
	}
	tree := buildForest(procs)
	filtered := filterForest(tree, strings.ToLower(opts.name), opts.depth)
	if opts.json {
		enc := json.NewEncoder(out)
		enc.SetIndent("", "  ")
		return enc.Encode(filtered)
	}
	renderForest(out, filtered)
	return nil
}

func parseOptions(args []string, out io.Writer) (options, error) {
	fs := flag.NewFlagSet("ptree", flag.ContinueOnError)
	fs.SetOutput(out)
	var opts options
	fs.StringVar(&opts.name, "name", "", "process name substring")
	fs.IntVar(&opts.depth, "depth", 3, "maximum tree depth")
	fs.BoolVar(&opts.json, "json", false, "emit JSON")
	if err := fs.Parse(args); err != nil {
		return options{}, err
	}
	if opts.depth < 0 {
		return options{}, fmt.Errorf("depth must be zero or greater")
	}
	return opts, nil
}
