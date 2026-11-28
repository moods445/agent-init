package main

import (
	"fmt"
	"io"
	"os"
	"strings"

	initpkg "github.com/moods445/agent-init/internal/init"
)

const version = "0.2.3"

func main() {
	opts, used, err := parseArgs(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "agent-init: "+err.Error())
		usage(os.Stderr)
		os.Exit(1)
	}

	switch used {
	case "help":
		usage(os.Stdout)
		return
	case "version":
		fmt.Println("agent-init " + version)
		return
	}

	res, err := initpkg.Run(os.Stdout, opts)
	if err != nil {
		fmt.Fprintln(os.Stderr, "agent-init: "+err.Error())
		os.Exit(1)
	}

	parts := []string{fmt.Sprintf("%d created", res.Created)}
	if res.Overwritten > 0 {
		parts = append(parts, fmt.Sprintf("%d overwritten", res.Overwritten))
	}
	parts = append(parts, fmt.Sprintf("%d skipped", res.Skipped))

	prefix := "done"
	if opts.DryRun {
		prefix = "dry-run"
		parts = []string{
			fmt.Sprintf("%d to create", res.Created),
			fmt.Sprintf("%d to overwrite", res.Overwritten),
			fmt.Sprintf("%d skipped", res.Skipped),
		}
	}
	fmt.Printf("%s: %s\n", prefix, strings.Join(parts, ", "))
}

func parseArgs(args []string) (initpkg.Options, string, error) {
	var opts initpkg.Options
	var dir string
	haveDir := false

	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "-h" || a == "--help":
			return opts, "help", nil
		case a == "-v" || a == "--version":
			return opts, "version", nil
		case a == "--force":
			opts.Force = true
		case a == "--dry-run":
			opts.DryRun = true
		case strings.HasPrefix(a, "--name="):
			opts.Name = strings.TrimPrefix(a, "--name=")
		case a == "--name":
			i++
			if i >= len(args) {
				return opts, "", fmt.Errorf("--name requires a value")
			}
			opts.Name = args[i]
		case strings.HasPrefix(a, "--template="):
			opts.TemplatePath = strings.TrimPrefix(a, "--template=")
		case a == "--template":
			i++
			if i >= len(args) {
				return opts, "", fmt.Errorf("--template requires a value")
			}
			opts.TemplatePath = args[i]
		case strings.HasPrefix(a, "-") && a != "-":
			return opts, "", fmt.Errorf("unknown flag %q", a)
		default:
			if haveDir {
				return opts, "", fmt.Errorf("unexpected argument %q", a)
			}
			dir = a
			haveDir = true
		}
	}

	if dir == "" {
		dir = "."
	}
	opts.Dir = dir
	return opts, "", nil
}

func usage(w io.Writer) {
	fmt.Fprint(w, `agent-init — initialize agent project scaffolding

Usage:
  agent-init [dir] [flags]

Flags:
  --name <name>        project name (default: target directory name)
  --template <path>    custom AGENTS.md template
  --force              overwrite generated files (README.md is never overwritten)
  --dry-run            print actions without writing files
  -h, --help           show help
  -v, --version        show version
`)
}
