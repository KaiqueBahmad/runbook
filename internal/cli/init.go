package cli

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"runbook/internal/runbookfile"
	"runbook/internal/update"
)

// starter is the runbook.yml init writes. Its header stays behind once the
// example is gone, and is for whoever comes across the file in a project
// without knowing what Runbook is, so the link comes before anything that
// needs Runbook installed.
const starter = `# Runbook: organize your project's commands here
#
# About      ` + update.Repo + `
# Help       runbook --help
# For LLMs   runbook iamllm

version: 1

hello:
  description: An example, replace it with a command of your own
  run: echo hello from runbook
`

// runInit writes a runbook.yml to start from at path, or in the current
// directory when path is empty. The directories above are not looked at to
// decide where, or a project inside another could never get one of its own; one
// found there is only mentioned, since the new file takes over from it.
func runInit(path string, stdout io.Writer) error {
	above := ""
	if path == "" {
		dir, err := os.Getwd()
		if err != nil {
			return fmt.Errorf("finding the current directory to make a %s in: %w", runbookfile.Name, err)
		}
		path = filepath.Join(dir, runbookfile.Name)
		// Finding none is the usual case, not a failure.
		above, _ = runbookfile.Locate(filepath.Dir(dir))
	}

	if err := writeStarter(path); err != nil {
		return err
	}
	fmt.Fprintf(stdout, "Created %s\n", path)
	if above != "" {
		fmt.Fprintf(stdout, "From this directory down, it is used instead of %s\n", above)
	}
	return nil
}

// writeStarter makes the file at path, and fails rather than touch anything
// that is already there.
func writeStarter(path string) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if errors.Is(err, fs.ErrExist) {
		return fmt.Errorf("%s already exists, and init does not overwrite it", path)
	}
	if err != nil {
		return err
	}
	_, err = f.WriteString(starter)
	return errors.Join(err, f.Close())
}
