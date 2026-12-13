package cli

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestParseArgs(t *testing.T) {
	abs := func(t *testing.T, p string) string {
		t.Helper()
		full, err := filepath.Abs(p)
		if err != nil {
			t.Fatalf("filepath.Abs(%q): %v", p, err)
		}
		return full
	}
	etc := abs(t, "/etc/runbook.yml")
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatalf("os.UserHomeDir(): %v", err)
	}
	user := filepath.Join(home, "runbook.yml")

	tests := []struct {
		name     string
		args     []string
		wantCmd  string
		wantRest []string
		want     string
		wantErr  bool
	}{
		{"no args asks for nothing but the help", nil, "", nil, "", false},
		{"gui", []string{"gui"}, cmdGUI, nil, "", false},
		{"gui with the flag", []string{"gui", "-f", etc}, cmdGUI, nil, etc, false},
		{"relative path is resolved", []string{"-f", "path/to/other"}, "", nil, abs(t, "path/to/other"), false},
		{"absolute path is kept", []string{"-f", etc}, "", nil, etc, false},
		{"long flag", []string{"--file", etc}, "", nil, etc, false},
		{"user flag", []string{"-u"}, "", nil, user, false},
		{"long user flag", []string{"--user"}, "", nil, user, false},
		{"list, with no path to look for the file by", []string{"list"}, cmdList, nil, "", false},
		{"list after the flag", []string{"-f", etc, "list"}, cmdList, nil, etc, false},
		{"list before the flag", []string{"list", "-f", etc}, cmdList, nil, etc, false},
		{"completion", []string{"completion", "zsh"}, cmdCompletion, []string{"zsh"}, "", false},
		{"inspect", []string{"inspect", "services/api"}, cmdInspect, []string{"services/api"}, "", false},
		{"inspect without a name", []string{"inspect"}, "", nil, "", true},
		{"inspect with two names", []string{"inspect", "api", "web"}, "", nil, "", true},
		{"run", []string{"run", "services/api"}, cmdRun, []string{"services/api"}, "", false},
		{"run with the flag", []string{"run", "api", "-f", etc}, cmdRun, []string{"api"}, etc, false},
		{"start", []string{"start", "services/api"}, cmdStart, []string{"services/api"}, "", false},
		{"stop", []string{"stop", "services/api"}, cmdStop, []string{"services/api"}, "", false},
		{"start with several names", []string{"start", "api", "web", "db"}, cmdStart, []string{"api", "web", "db"}, "", false},
		{"restart", []string{"restart", "api", "web"}, cmdRestart, []string{"api", "web"}, "", false},
		{"stop with several names", []string{"stop", "api", "web"}, cmdStop, []string{"api", "web"}, "", false},
		{"several names around the flag", []string{"start", "api", "-f", etc, "web"}, cmdStart, []string{"api", "web"}, etc, false},
		{"status", []string{"status"}, cmdStatus, nil, "", false},
		{"ps", []string{"ps"}, cmdPS, nil, "", false},
		{"logs", []string{"logs", "services/api"}, cmdLogs, []string{"services/api"}, "", false},
		{"logs without a name is every command at once", []string{"logs"}, cmdLogs, nil, "", false},
		{"logs without a name, after the flag", []string{"-f", etc, "logs"}, cmdLogs, nil, etc, false},
		{"broadcast takes an address", []string{"broadcast", "/tmp/api.sock"}, cmdBroadcast, []string{"/tmp/api.sock"}, "", false},
		{"empty path", []string{"-f", ""}, "", nil, "", true},
		{"path without the flag", []string{"path/to/other"}, "", nil, "", true},
		{"flag without a path", []string{"-f"}, "", nil, "", true},
		{"flag given twice", []string{"-f", "a", "-f", "b"}, "", nil, "", true},
		{"user flag given twice", []string{"-u", "-u"}, "", nil, "", true},
		{"user and file flags together", []string{"-u", "-f", "a"}, "", nil, "", true},
		{"unknown flag", []string{"--nope", "list"}, "", nil, "", true},
		{"unknown command", []string{"run"}, "", nil, "", true},
		{"command given twice", []string{"list", "list"}, "", nil, "", true},
		{"too many args", []string{"-f", "a", "list", "b"}, "", nil, "", true},
		{"completion without a shell", []string{"completion"}, "", nil, "", true},
		{"completion with an unknown shell", []string{"completion", "csh"}, "", nil, "", true},
		{"completion with two shells", []string{"completion", "zsh", "fish"}, "", nil, "", true},
		{"run without a name", []string{"run"}, "", nil, "", true},
		{"run with two names", []string{"run", "api", "web"}, "", nil, "", true},
		{"start without a name", []string{"start"}, "", nil, "", true},
		{"stop without a name", []string{"stop"}, "", nil, "", true},
		{"restart without a name", []string{"restart"}, "", nil, "", true},
		{"logs with two names", []string{"logs", "api", "web"}, "", nil, "", true},
		{"broadcast without an address", []string{"broadcast"}, "", nil, "", true},
		{"status with a name", []string{"status", "api"}, "", nil, "", true},
		{"ps with a name", []string{"ps", "api"}, "", nil, "", true},
		{"ps with the flag", []string{"ps", "-f", etc}, "", nil, "", true},
		{"ps with the user flag", []string{"-u", "ps"}, "", nil, "", true},
		{"update", []string{"update"}, cmdUpdate, nil, "", false},
		{"update with an argument", []string{"update", "now"}, "", nil, "", true},
		{"update with the flag", []string{"update", "-f", etc}, "", nil, "", true},
		{"update with the user flag", []string{"-u", "update"}, "", nil, "", true},
		{"init", []string{"init"}, cmdInit, nil, "", false},
		{"init with the flag", []string{"init", "-f", etc}, cmdInit, nil, etc, false},
		{"init with an argument", []string{"init", "api"}, "", nil, "", true},
		{"gui with a name", []string{"gui", "api"}, "", nil, "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseArgs(tt.args)
			if (err != nil) != tt.wantErr {
				t.Fatalf("parseArgs(%q) error = %v, wantErr %v", tt.args, err, tt.wantErr)
			}
			if got.cmd != tt.wantCmd {
				t.Errorf("parseArgs(%q) command = %q, want %q", tt.args, got.cmd, tt.wantCmd)
			}
			if !slices.Equal(got.rest, tt.wantRest) {
				t.Errorf("parseArgs(%q) rest = %q, want %q", tt.args, got.rest, tt.wantRest)
			}
			if got.path != tt.want {
				t.Errorf("parseArgs(%q) = %q, want %q", tt.args, got.path, tt.want)
			}
		})
	}
}

func TestParseArgsHelp(t *testing.T) {
	args := [][]string{
		{"--help"},
		{"-h"},
		{"-f", "path/to/other", "--help"},
		{"list", "--help"},
		{"-h", "a", "b"},
	}

	for _, tt := range args {
		t.Run(strings.Join(tt, " "), func(t *testing.T) {
			got, err := parseArgs(tt)
			if !errors.Is(err, errHelpRequested) {
				t.Fatalf("parseArgs(%q) error = %v, want errHelpRequested", tt, err)
			}
			if got.cmd != "" || got.path != "" {
				t.Errorf("parseArgs(%q) = %q, %q, want both empty", tt, got.cmd, got.path)
			}
		})
	}
}

func TestParseArgsVersion(t *testing.T) {
	args := [][]string{
		{"--version"},
		{"-v"},
		{"-f", "path/to/other", "--version"},
		{"list", "-v"},
	}

	for _, tt := range args {
		t.Run(strings.Join(tt, " "), func(t *testing.T) {
			if _, err := parseArgs(tt); !errors.Is(err, errVersionRequested) {
				t.Fatalf("parseArgs(%q) error = %v, want errVersionRequested", tt, err)
			}
		})
	}
}
