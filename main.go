package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "wcgo:", err)
		os.Exit(1)
	}
}

// splitArgs separates flags from positional arguments so that the
// documented form `wcgo file.txt --top 10` parses the same way as
// `wcgo --top 10 file.txt`. The standard flag package stops at the
// first positional argument, which would otherwise reject the
// documented order.
func splitArgs(args []string) (flagArgs, files []string) {
	valueFlags := map[string]bool{"top": true}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "-" || !strings.HasPrefix(arg, "-") {
			files = append(files, arg)
			continue
		}
		flagArgs = append(flagArgs, arg)
		name := strings.TrimLeft(arg, "-")
		if eq := strings.IndexByte(name, '='); eq >= 0 {
			name = name[:eq]
		}
		if valueFlags[name] && !strings.Contains(arg, "=") && i+1 < len(args) {
			i++
			flagArgs = append(flagArgs, args[i])
		}
	}
	return flagArgs, files
}

// run executes one invocation and reports any error to the caller. It
// takes explicit writers so tests can capture output without touching
// the real standard streams.
func run(args []string, stdout, stderr io.Writer) error {
	flagArgs, files := splitArgs(args)
	fs := flag.NewFlagSet("wcgo", flag.ContinueOnError)
	fs.SetOutput(stderr)
	top := fs.Int("top", 10, "number of rows to print")
	asJSON := fs.Bool("json", false, "emit JSON instead of a table")
	if err := fs.Parse(flagArgs); err != nil {
		return err
	}
	if *top < 0 {
		return fmt.Errorf("--top must be >= 0, got %d", *top)
	}
	if len(files) != 1 {
		return errors.New("usage: wcgo <file> [--top N] [--json]")
	}
	path := files[0]
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	c := NewCounter()
	c.AddAll(string(data))
	rep := Report{File: path, Total: c.Total(), Unique: c.Unique(), Top: c.Top(*top)}
	if *asJSON {
		return WriteJSON(stdout, rep)
	}
	return WriteText(stdout, rep)
}
