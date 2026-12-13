// Package cli is the command line: what the arguments ask for, the help and
// the completion scripts, and carrying the answer out.
package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"runbook/internal/runner"
)

const usage = "usage: runbook [-f runbook.yml | -u] <command>"

// helpHint points at the help text. It is printed instead of the usage line
// when the arguments are wrong.
const helpHint = "run 'runbook --help' for usage"

// help is the full text printed for --help and -h.
const help = usage + `

Runbook works with the commands listed in a runbook.yml.

It looks for a runbook.yml in the current directory, and failing that in the
directory above it, and so on up to the root; pass a path after -f to work on
a different file instead, or use -u to work on ~/runbook.yml. With no command
at all it prints this help and exits, so nothing opens until you ask for it.

Commands:
  gui          open the GUI control panel for the runbook.yml
  init         make a runbook.yml to start from, in the current directory
  list         print the name of every command in the runbook.yml
  inspect <name>
               print what one of them runs, behind a cd into its dir
  run <name>   run one of them in this terminal, and exit with its status
  start <name>...
               run them in the background, where their output is broadcast
  stop <name>...
               end commands that were started
  restart <name>...
               stop them if they are running, and start them again
  status       show which commands are running, and at which process id
  ps           show every command that is running, of every runbook.yml
  logs [name]  listen to what a started command writes, from now on; with
               no name, to every command that is running at once
  update       install the latest release, for the .deb; say where it is
               for any other build
  completion   print a completion script for bash, zsh or fish
  iamllm       print what a language model needs to know about Runbook

Options:
  -f, --file     path of the runbook.yml to open, or for init to make
  -u, --user     use ~/runbook.yml
  -h, --help     print this help and exit
  -v, --version  print the version of runbook and exit`

// errHelpRequested is returned by parseArgs when the arguments ask for the
// help text. It is not a failure: main prints help and exits successfully.
var errHelpRequested = errors.New("help requested")

// errVersionRequested is returned by parseArgs when the arguments ask for the
// version. Like the help, it is not a failure.
var errVersionRequested = errors.New("version requested")

// fileFlag and fileFlagShort introduce the path of the runbook.yml to open.
const (
	fileFlag      = "--file"
	fileFlagShort = "-f"
	userFlag      = "--user"
	userFlagShort = "-u"
)

// The commands runbook takes. An empty command prints the help.
const (
	cmdGUI        = "gui"
	cmdInit       = "init"
	cmdList       = "list"
	cmdInspect    = "inspect"
	cmdRun        = "run"
	cmdStart      = "start"
	cmdStop       = "stop"
	cmdRestart    = "restart"
	cmdStatus     = "status"
	cmdPS         = "ps"
	cmdLogs       = "logs"
	cmdUpdate     = "update"
	cmdCompletion = "completion"
	cmdIAmLLM     = "iamllm"
)

// cmdBroadcast is Runbook talking to itself, one broadcaster per started
// command. It is left out of the list below, of the help and of the completion
// scripts: it takes an address rather than the name of a command, and there is
// nothing there for a person to do.
const cmdBroadcast = runner.BroadcastCommand

// commands is every command runbook offers.
var commands = []string{cmdGUI, cmdInit, cmdList, cmdInspect, cmdRun, cmdStart, cmdStop, cmdRestart, cmdStatus, cmdPS, cmdLogs, cmdUpdate, cmdCompletion, cmdIAmLLM}

// named are the commands that take the name of a command in the runbook.yml.
var named = []string{cmdInspect, cmdRun, cmdStart, cmdStop, cmdRestart, cmdLogs}

// several are the commands among them that take any number of names, one or
// more, and carry out the same for each.
var several = []string{cmdStart, cmdStop, cmdRestart}

// optionallyNamed are the commands among them that do without a name as well.
// logs with none is every command that is running at once.
var optionallyNamed = []string{cmdLogs}

// invocation is what a command line asked for.
type invocation struct {
	cmd  string   // the command to carry out, empty when none was given
	rest []string // the arguments that command was given

	// path is the full path of the runbook.yml to work on. It comes back
	// empty when no path was given, which leaves the file to be looked for.
	path string
}

// parseArgs turns the command line arguments (without the program name) into
// the command to carry out and the full path of the runbook.yml to work on.
// The command is empty when none was given, which asks for the help. A path
// has to come after -f or --file, and relative ones are resolved against the
// current directory; -u and --user select ~/runbook.yml. With no path at all
// the path comes back empty, for runbookfile.Locate to go looking. A --help or
// -h anywhere in the arguments returns errHelpRequested instead, and a
// --version or -v errVersionRequested.
func parseArgs(args []string) (invocation, error) {
	var in invocation
	var path string

	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--help" || arg == "-h":
			return invocation{}, errHelpRequested

		case arg == "--version" || arg == "-v":
			return invocation{}, errVersionRequested

		case arg == fileFlagShort || arg == fileFlag:
			if path != "" {
				return invocation{}, fmt.Errorf("%s is given twice", arg)
			}
			i++
			if i == len(args) {
				return invocation{}, fmt.Errorf("missing runbook.yml path after %s", arg)
			}
			if args[i] == "" {
				return invocation{}, errors.New("runbook.yml path is empty")
			}
			path = args[i]

		case arg == userFlagShort || arg == userFlag:
			if path != "" {
				return invocation{}, fmt.Errorf("%s is given twice", arg)
			}
			home, err := os.UserHomeDir()
			if err != nil {
				return invocation{}, fmt.Errorf("finding the user home directory: %w", err)
			}
			path = filepath.Join(home, "runbook.yml")

		case strings.HasPrefix(arg, "-"):
			return invocation{}, fmt.Errorf("unknown flag %q", arg)

		case in.cmd != "":
			in.rest = append(in.rest, arg)

		case slices.Contains(commands, arg) || arg == cmdBroadcast:
			in.cmd = arg

		default:
			return invocation{}, fmt.Errorf("unknown command %q", arg)
		}
	}

	if err := checkRest(in); err != nil {
		return invocation{}, err
	}
	// ps looks at every runbook.yml there is, so there is none to pick.
	if in.cmd == cmdPS && path != "" {
		return invocation{}, fmt.Errorf("%s shows every runbook.yml, so it takes no -f or -u", cmdPS)
	}
	// update is about the binary, so there is no runbook.yml to pick.
	if in.cmd == cmdUpdate && path != "" {
		return invocation{}, fmt.Errorf("%s updates runbook itself, so it takes no -f or -u", cmdUpdate)
	}

	if path != "" {
		full, err := filepath.Abs(path)
		if err != nil {
			return invocation{}, fmt.Errorf("resolving %q: %w", path, err)
		}
		in.path = full
	}
	return in, nil
}

// checkRest reports whether a command was given the arguments it takes.
func checkRest(in invocation) error {
	switch in.cmd {
	case cmdCompletion:
		switch {
		case len(in.rest) == 0:
			return fmt.Errorf("%s needs a shell: %s", cmdCompletion, strings.Join(shells, ", "))
		case !slices.Contains(shells, in.rest[0]):
			return fmt.Errorf("unknown shell %q, want %s", in.rest[0], strings.Join(shells, ", "))
		}
		in.rest = in.rest[1:]
	case cmdBroadcast:
		if len(in.rest) == 0 {
			return fmt.Errorf("%s needs an address to listen on", cmdBroadcast)
		}
		in.rest = in.rest[1:]
	default:
		if slices.Contains(named, in.cmd) {
			switch {
			case len(in.rest) > 0 && slices.Contains(several, in.cmd):
				in.rest = nil
			case len(in.rest) > 0:
				in.rest = in.rest[1:]
			case !slices.Contains(optionallyNamed, in.cmd):
				return fmt.Errorf("%s needs the name of a command", in.cmd)
			}
		}
	}
	if len(in.rest) > 0 {
		return fmt.Errorf("unexpected argument %q", in.rest[0])
	}
	return nil
}
