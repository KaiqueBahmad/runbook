package cli

import (
	"errors"
	"fmt"
	"os"

	"runbook/internal/gui"
	"runbook/internal/ipc"
	"runbook/internal/runbookfile"
	"runbook/internal/runner"
)

// Main carries out what the command line asked for, and gives back the status
// runbook exits with. args is the arguments without the program name.
func Main(args []string) int {
	in, err := parseArgs(args)
	if errors.Is(err, errHelpRequested) {
		fmt.Println(help)
		return 0
	}
	if errors.Is(err, errVersionRequested) {
		fmt.Println(versionLine())
		return 0
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "runbook: %v\n%s\n", err, helpHint)
		return 2
	}

	switch in.cmd {
	// No command at all is someone asking what Runbook takes, so say it and
	// stop there. Nothing opens until it is asked for by name.
	case "":
		fmt.Println(help)
		return 0

	// completion runs from wherever a shell starts up, so it never looks at
	// the runbook.yml.
	case cmdCompletion:
		fmt.Print(completionScript(in.rest[0]))
		return 0

	// iamllm is a language model asking what Runbook is, which the runbook.yml
	// of whatever project it happens to be in has no part in answering.
	case cmdIAmLLM:
		fmt.Print(primer)
		return 0

	// ps is every runbook.yml at once, so it looks for none of them.
	case cmdPS:
		found, err := runner.StatusAll()
		if err != nil {
			return report(err)
		}
		// Without a home there is nothing to shorten, and the paths are
		// shown whole.
		home, _ := os.UserHomeDir()
		runner.PrintStatusAll(os.Stdout, found, isTerminal(os.Stdout), home)
		return 0

	// update is about this binary, not any runbook.yml.
	case cmdUpdate:
		return runUpdate(os.Stdin, os.Stdout, os.Stderr)

	// init makes the runbook.yml, so there is none to look for yet.
	case cmdInit:
		return report(runInit(in.path, os.Stdout))

	// broadcast is Runbook talking to itself: start left it holding one end of
	// a pipe, and all it needs is the address to hand what comes down it to.
	case cmdBroadcast:
		return report(ipc.Broadcast(in.rest[0], os.Stdin))
	}

	// With no path given, the runbook.yml is the project's own: the one here,
	// or the one in the closest directory above, so that the commands of a
	// project answer from anywhere inside it.
	if in.path == "" {
		dir, err := os.Getwd()
		if err != nil {
			return report(fmt.Errorf("finding the current directory to look for a %s in: %w", runbookfile.Name, err))
		}
		path, err := runbookfile.Locate(dir)
		if err != nil {
			return report(fmt.Errorf("%w; 'runbook init' makes one here", err))
		}
		in.path = path
	}

	if err := runbookfile.Check(in.path); err != nil {
		return report(err)
	}
	entries, err := runbookfile.Read(in.path)
	if err != nil {
		return report(err)
	}

	// The commands that work with what is running forget what has ended since.
	// list is left out: shell completion calls it on every tab, and it is the
	// one command that writes nothing.
	if in.cmd == cmdStatus || in.cmd == cmdStart || in.cmd == cmdStop || in.cmd == cmdRestart {
		if err := runner.Sweep(in.path); err != nil {
			// Housekeeping must not stand between someone and their process.
			fmt.Fprintf(os.Stderr, "runbook: could not tidy up: %v\n", err)
		}
	}

	switch in.cmd {
	case cmdList:
		runbookfile.PrintNames(os.Stdout, runbookfile.Here(entries), isTerminal(os.Stdout))
		return 0

	case cmdInspect:
		return report(runner.Inspect(in.path, entries, in.rest[0], os.Stdout))

	case cmdLogs:
		// With no name it is every command that is running, each line behind
		// the name of the command that wrote it.
		if len(in.rest) == 0 {
			return report(runner.LogsAll(in.path, entries, os.Stdout, isTerminal(os.Stdout)))
		}
		return report(runner.Logs(in.path, entries, in.rest[0], os.Stdout))

	case cmdStatus:
		found, err := runner.Status(in.path, entries)
		if err != nil {
			return report(err)
		}
		runner.PrintStatus(os.Stdout, found, isTerminal(os.Stdout))
		return 0

	case cmdStart:
		return each(entries, in.rest, func(name string) error {
			return runner.Start(in.path, entries, name, os.Stdout)
		})

	case cmdStop:
		return each(entries, in.rest, func(name string) error {
			return runner.Stop(in.path, entries, name, os.Stdout)
		})

	case cmdRestart:
		return each(entries, in.rest, func(name string) error {
			return runner.Restart(in.path, entries, name, os.Stdout)
		})

	case cmdRun:
		code, err := runner.Run(in.path, entries, in.rest[0], os.Stdout, os.Stderr)
		if err != nil {
			return report(err)
		}
		// runbook exits with the status its command exited with.
		return code
	}

	// gui is what is left: it opens the panel, which looks after itself from
	// there.
	return report(gui.Open(in.path, runbookfile.Here(entries)))
}

// each does the same to every named command, in the order they were named. A
// name the runbook.yml does not have stops it before anything is done, so a
// typo does not leave half of what was asked for going. One that fails is
// reported and the rest are still seen to; the status is a failure if any of
// them was.
func each(entries []runbookfile.Entry, names []string, do func(name string) error) int {
	for _, name := range names {
		if _, err := runbookfile.Find(entries, name); err != nil {
			return report(err)
		}
	}
	code := 0
	for _, name := range names {
		if c := report(do(name)); c != 0 {
			code = c
		}
	}
	return code
}

// report says what went wrong, if anything did, and gives back the status to
// exit with.
func report(err error) int {
	if err == nil {
		return 0
	}
	fmt.Fprintf(os.Stderr, "runbook: %v\n", err)
	return 1
}

// isTerminal reports whether f is a terminal, rather than a pipe or a file
// something else will read.
func isTerminal(f *os.File) bool {
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}
