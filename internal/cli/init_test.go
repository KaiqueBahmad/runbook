package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"runbook/internal/runbookfile"
)

// TestInit is that what init writes is a runbook.yml that works as it is.
func TestInit(t *testing.T) {
	t.Chdir(t.TempDir())

	if said, code := says(t, "init"); code != 0 || !strings.Contains(said, runbookfile.Name) {
		t.Fatalf("runbook init printed %q and exited with %d, want the path and 0", said, code)
	}
	entries, err := runbookfile.Read(runbookfile.Name)
	if err != nil {
		t.Fatalf("reading what init wrote: %v", err)
	}
	if len(entries) != 1 || entries[0].Name != "hello" {
		t.Errorf("init wrote the commands %+v, want only hello", entries)
	}
}

func TestInitLeavesAnExistingFile(t *testing.T) {
	t.Chdir(t.TempDir())
	const mine = "api:\n  run: npm start\n"
	if err := os.WriteFile(runbookfile.Name, []byte(mine), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, code := says(t, "init"); code != 1 {
		t.Errorf("runbook init exited with %d, want 1", code)
	}
	got, err := os.ReadFile(runbookfile.Name)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != mine {
		t.Errorf("init left %q, want the file as it was", got)
	}
}

// TestInitBelowAnother is that a runbook.yml further up does not keep a
// directory from getting its own, and is mentioned.
func TestInitBelowAnother(t *testing.T) {
	project := t.TempDir()
	t.Chdir(project)
	if _, code := says(t, "init"); code != 0 {
		t.Fatalf("runbook init exited with %d, want 0", code)
	}
	deep := filepath.Join(project, "services", "api")
	if err := os.MkdirAll(deep, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(deep)

	said, code := says(t, "init")
	if code != 0 {
		t.Fatalf("runbook init exited with %d, want 0", code)
	}
	if !strings.Contains(said, "instead of") {
		t.Errorf("runbook init printed %q, want it to mention the file above", said)
	}
	if err := runbookfile.Check(filepath.Join(deep, runbookfile.Name)); err != nil {
		t.Error(err)
	}
}

func TestInitAtAPath(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(t.TempDir())

	path := filepath.Join(dir, "other.yml")
	if _, code := says(t, "init", "-f", path); code != 0 {
		t.Errorf("runbook init -f exited with %d, want 0", code)
	}
	if err := runbookfile.Check(path); err != nil {
		t.Error(err)
	}
	if _, err := os.Stat(runbookfile.Name); err == nil {
		t.Error("runbook init -f wrote in the current directory too")
	}
	if _, code := says(t, "init", "-f", filepath.Join(dir, "nope", "runbook.yml")); code != 1 {
		t.Errorf("runbook init -f into a missing directory exited with %d, want 1", code)
	}
}
