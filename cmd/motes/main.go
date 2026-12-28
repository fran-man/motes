// Command motes is a headless pixel art tool for AI agents.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	module "motes"
	"motes/internal/project"
	"motes/internal/script"
)

// Exit codes.
const (
	exitOK    = 0
	exitError = 1 // the project or a file is wrong
	exitUsage = 2 // the command line is wrong
)

// command is one subcommand. To add one, write its run function and list it in
// commands below.
type command struct {
	name  string
	usage string
	help  string // the longer text, below the usage line
	run   func(args []string, stdout io.Writer) error
}

var commands = []command{
	{"new", "motes new sprite|tileset NAME WxH -o FILE", newHelp, runNew},
	{"build", "motes build SCRIPT -o DIR", buildHelp, runBuild},
	{"render", "motes render PROJECT -o DIR [--columns 8]", renderHelp, runRender},
	{"preview", "motes preview PROJECT -o FILE [--scale 8] [--grid] [--frame NAME | --animation NAME]", previewHelp, runPreview},
	{"tile", "motes tile PROJECT --frame NAME -o FILE [--repeat 3x3] [--scale 8] [--grid]", tileHelp, runTile},
	{"show", "motes show PROJECT [--frame NAME]", showHelp, runShow},
}

// usageError marks a mistake in the command line itself (exit code 2).
type usageError struct{ msg string }

func (e usageError) Error() string { return e.msg }

func usagef(format string, args ...any) error {
	return usageError{fmt.Sprintf(format, args...)}
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run is main without the globals, so tests can call it directly.
func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		printUsage(stderr)
		return exitUsage
	}
	switch args[0] {
	case "help", "-h", "-help", "--help":
		return runHelp(args[1:], stdout, stderr)
	case "--version", "-version":
		fmt.Fprintln(stdout, "motes", module.Version)
		return exitOK
	}
	for _, cmd := range commands {
		if cmd.name != args[0] {
			continue
		}
		err := cmd.run(args[1:], stdout)
		var usageErr usageError
		switch {
		case err == nil:
			return exitOK
		case errors.Is(err, flag.ErrHelp):
			printCommandHelp(stdout, cmd)
			return exitOK
		case errors.As(err, &usageErr):
			fmt.Fprintf(stderr, "motes %s: %v\nusage: %s\n", cmd.name, err, cmd.usage)
			return exitUsage
		default:
			fmt.Fprintf(stderr, "motes %s: %v\n", cmd.name, err)
			return exitError
		}
	}
	fmt.Fprintf(stderr, "motes: unknown command %q\n", args[0])
	printUsage(stderr)
	return exitUsage
}

// runHelp prints the command list, or a longer page when given a topic: a
// format or a command name.
func runHelp(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || (len(args) == 1 && (args[0] == "-h" || args[0] == "--help")) {
		printUsage(stdout)
		return exitOK
	}
	if len(args) == 1 {
		switch args[0] {
		case "format":
			fmt.Fprint(stdout, project.FormatHelp())
			return exitOK
		case "script":
			fmt.Fprint(stdout, script.Help())
			return exitOK
		}
		for _, cmd := range commands {
			if cmd.name == args[0] {
				printCommandHelp(stdout, cmd)
				return exitOK
			}
		}
	}
	fmt.Fprintf(stderr, "motes help: unknown topic %q (topics: %s)\n", strings.Join(args, " "), strings.Join(topics(), ", "))
	return exitUsage
}

// topics lists what "motes help" accepts.
func topics() []string {
	names := []string{"format", "script"}
	for _, cmd := range commands {
		names = append(names, cmd.name)
	}
	return names
}

func printCommandHelp(w io.Writer, cmd command) {
	fmt.Fprintf(w, "usage: %s\n\n%s", cmd.usage, cmd.help)
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w, "usage:")
	for _, cmd := range commands {
		fmt.Fprintln(w, "  "+cmd.usage)
	}
	fmt.Fprintln(w, "  motes help [TOPIC]")
	fmt.Fprintln(w, "  motes --version")
	fmt.Fprintln(w, "\nHelp topics: "+strings.Join(topics(), ", ")+".")
	fmt.Fprintln(w, `New to motes? "motes help script" explains how to draw with a script.`)
}

// parseArgs parses flags and returns the positional arguments, of which there
// must be exactly len(names).
//
// The flag package stops at the first positional argument, so on its own it
// would miss the -o in "render hero.json -o out". We work around that by taking
// one positional at a time and parsing again from the argument after it.
func parseArgs(fs *flag.FlagSet, args []string, names ...string) ([]string, error) {
	fs.SetOutput(io.Discard) // run prints errors and usage itself
	var positional []string
	for {
		if err := fs.Parse(args); errors.Is(err, flag.ErrHelp) {
			return nil, err
		} else if err != nil {
			return nil, usagef("%v", err)
		}
		if fs.NArg() == 0 {
			break
		}
		positional = append(positional, fs.Arg(0))
		args = fs.Args()[1:]
	}
	if len(positional) != len(names) {
		return nil, usagef("expected %d argument(s) (%s), got %d", len(names), strings.Join(names, " "), len(positional))
	}
	return positional, nil
}
