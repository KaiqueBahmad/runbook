package runbookfile

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want []Entry
	}{
		{
			name: "empty file",
			in:   "",
			want: nil,
		},
		{
			name: "run on its own leaves the optional fields unset",
			in: `api:
  run: npm start
`,
			want: []Entry{{Name: "api", Run: "npm start", Description: "", Dir: "", Env: nil}},
		},
		{
			name: "a version above the commands",
			in:   "# ours\nversion: 1\n\napi:\n  run: npm start\n",
			want: []Entry{{Name: "api", Run: "npm start"}},
		},
		{
			name: "a command called version",
			in:   "version: 1\nversion:\n  run: npm version\n",
			want: []Entry{{Name: "version", Run: "npm version"}},
		},
		{
			name: "several commands",
			in: `services/api:
  run: mvn spring-boot:run
lint:
  run: golangci-lint run
`,
			want: []Entry{
				{Name: "services/api", Run: "mvn spring-boot:run"},
				{Name: "lint", Run: "golangci-lint run"},
			},
		},
		{
			name: "description",
			in: `api:
  description: The backend, on port 8080
  run: npm start
`,
			want: []Entry{{
				Name:        "api",
				Run:         "npm start",
				Description: "The backend, on port 8080",
			}},
		},
		{
			name: "every field",
			in: `api:
  description: The Spring backend
  dir: services/api
  run: mvn spring-boot:run
  env:
    PORT: 8080
    LOG_LEVEL: debug
`,
			want: []Entry{{
				Name:        "api",
				Run:         "mvn spring-boot:run",
				Description: "The Spring backend",
				Dir:         "services/api",
				Env:         map[string]string{"PORT": "8080", "LOG_LEVEL": "debug"},
			}},
		},
		{
			name: "file order is kept",
			in: `db/migrate:
  run: mvn flyway:migrate
services/api:
  dir: services/api
  run: mvn spring-boot:run
db/seed:
  run: ./scripts/seed-db.sh
`,
			want: []Entry{
				{Name: "db/migrate", Run: "mvn flyway:migrate"},
				{Name: "services/api", Run: "mvn spring-boot:run", Dir: "services/api"},
				{Name: "db/seed", Run: "./scripts/seed-db.sh"},
			},
		},
		{
			name: "a field after the env block",
			in: `api:
  env:
    PORT: 8080
  run: npm start
`,
			want: []Entry{{
				Name: "api",
				Run:  "npm start",
				Env:  map[string]string{"PORT": "8080"},
			}},
		},
		{
			name: "blank lines and comments",
			in: `# the API

api:
   # indented comment
  run: npm start

  # another one
web:
  run: npm run dev
`,
			want: []Entry{
				{Name: "api", Run: "npm start"},
				{Name: "web", Run: "npm run dev"},
			},
		},
		{
			name: "a hash inside a command is kept",
			in:   "api:\n  run: echo '# not a comment'\n",
			want: []Entry{{Name: "api", Run: "echo '# not a comment'"}},
		},
		{
			name: "spaces inside a folder are kept",
			in:   "my services/the api:\n  run: npm start\n",
			want: []Entry{{Name: "my services/the api", Run: "npm start"}},
		},
		{
			name: "empty env block",
			in: `api:
  run: npm start
  env:
`,
			want: []Entry{{Name: "api", Run: "npm start", Env: map[string]string{}}},
		},
		{
			name: "empty environment value",
			in: `api:
  run: npm start
  env:
    LOG_LEVEL:
`,
			want: []Entry{{
				Name: "api",
				Run:  "npm start",
				Env:  map[string]string{"LOG_LEVEL": ""},
			}},
		},
		{
			name: "missing trailing newline",
			in:   "api:\n  run: npm start",
			want: []Entry{{Name: "api", Run: "npm start"}},
		},
		{
			name: "a block run",
			in: `db/reset:
  run: |
    dropdb app
    createdb app
`,
			want: []Entry{{Name: "db/reset", Run: "dropdb app\ncreatedb app"}},
		},
		{
			name: "a block keeps the indentation under its own",
			in: `deploy:
  run: |
    for host in a b; do
      ssh $host restart
    done
`,
			want: []Entry{{Name: "deploy", Run: "for host in a b; do\n  ssh $host restart\ndone"}},
		},
		{
			name: "a block keeps its comments and its blank lines",
			in: `build:
  run: |
    # build it

    go build ./...
`,
			want: []Entry{{Name: "build", Run: "# build it\n\ngo build ./..."}},
		},
		{
			name: "the blank lines trailing a block go",
			in:   "build:\n  run: |\n    go build ./...\n\n\n",
			want: []Entry{{Name: "build", Run: "go build ./..."}},
		},
		{
			name: "a block ended by the file",
			in:   "build:\n  run: |\n    go build ./...",
			want: []Entry{{Name: "build", Run: "go build ./..."}},
		},
		{
			name: "a block ended by the next command",
			in: `build:
  run: |
    go build ./...
    go vet ./...
lint:
  run: golangci-lint run
`,
			want: []Entry{
				{Name: "build", Run: "go build ./...\ngo vet ./..."},
				{Name: "lint", Run: "golangci-lint run"},
			},
		},
		{
			name: "a block ended by another field",
			in: `api:
  run: |
    npm ci
    npm start
  dir: services/api
  env:
    PORT: 8080
`,
			want: []Entry{{
				Name: "api",
				Run:  "npm ci\nnpm start",
				Dir:  "services/api",
				Env:  map[string]string{"PORT": "8080"},
			}},
		},
		{
			name: "a block after the env block",
			in: `api:
  env:
    PORT: 8080
  run: |
    npm ci
    npm start
`,
			want: []Entry{{
				Name: "api",
				Run:  "npm ci\nnpm start",
				Env:  map[string]string{"PORT": "8080"},
			}},
		},
		{
			name: "the chomping indicators are read as a plain block",
			in: `a:
  run: |-
    echo one
b:
  run: |+
    echo two
`,
			want: []Entry{
				{Name: "a", Run: "echo one"},
				{Name: "b", Run: "echo two"},
			},
		},
		{
			name: "a pipe inside a one line command is not a block",
			in: `count:
  run: ls | wc -l
`,
			want: []Entry{{Name: "count", Run: "ls | wc -l"}},
		},
		{
			name: "a block line may hold tabs of its own",
			in:   "heredoc:\n  run: |\n    cat <<-EOF\n    \tindented\n    EOF\n",
			want: []Entry{{Name: "heredoc", Run: "cat <<-EOF\n\tindented\nEOF"}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(strings.NewReader(tt.in))
			if err != nil {
				t.Fatalf("Parse(): %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Parse() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestParseErrors(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string // a fragment the error has to mention
	}{
		{"no colon", "api npm start\n", "line 1"},
		{"empty name", ":\n  run: npm start\n", "name is empty"},
		{"empty folder", "services//api:\n  run: npm start\n", "empty folder"},
		{"blank folder", "services/ /api:\n  run: npm start\n", "empty folder"},
		{"a dot folder", "./api:\n  run: npm start\n", `folder named "."`},
		{"a climbing folder", "../../etc/api:\n  run: npm start\n", `folder named ".."`},
		{"space before a folder", "services/ api:\n  run: npm start\n", "spaces around"},
		{"space after a folder", "services /api:\n  run: npm start\n", "spaces around"},
		{"space before the colon", "api :\n  run: npm start\n", "spaces around"},
		{"duplicate command", "api:\n  run: a\napi:\n  run: b\n", "line 1"},
		{"command that is also a folder", "db:\n  run: psql\ndb/seed:\n  run: ./seed.sh\n", "folder"},
		{"command on the name line", "api: npm start\n", "takes no command here"},
		{"block without a run", "api:\n  dir: services/api\n", "no run command"},
		{"unknown field", "api:\n  runn: npm start\n", `unknown field "runn"`},
		{"a newer version, before what it would not know", "version: 2\napi:\n  new: x\n", "reads up to 1"},
		{"version that is not a number", "version: 0.7.0\n", "whole number"},
		{"version zero", "version: 0\n", "whole number"},
		{"version set twice", "version: 1\nversion: 1\n", "already set on line 1"},
		{"version below a command", "api:\n  run: x\nversion: 1\n", "above the first command"},
		{"run set twice", "api:\n  run: npm start\n  run: npm run dev\n", "set twice"},
		{"run for a platform set twice", "api:\n  run.linux: a\n  run.linux: b\n", "run.linux is set twice"},
		{"empty run for a platform", "api:\n  run: a\n  run.windows:\n", "run.windows is empty"},
		{"empty block for a platform", "api:\n  run.windows: |\n  dir: a\n", "run.windows is empty"},
		{"unknown platform", "api:\n  run.darwin: a\n", `unknown platform "darwin"`},
		{"a field that takes no platform", "api:\n  run: a\n  dir.windows: b\n", `unknown field "dir.windows"`},
		{"dir set twice", "api:\n  run: npm start\n  dir: a\n  dir: b\n", "set twice"},
		{"description set twice", "api:\n  run: x\n  description: a\n  description: b\n", "set twice"},
		{"empty description", "api:\n  run: x\n  description:\n", "description is empty"},
		{"env set twice", "api:\n  run: npm start\n  env:\n  env:\n", "set twice"},
		{"empty run", "api:\n  run:\n", "run is empty"},
		{"empty dir", "api:\n  run: npm start\n  dir:\n", "dir is empty"},
		{"env with a value", "api:\n  run: npm start\n  env: PORT=8080\n", "takes no value"},
		{"duplicate variable", "api:\n  run: x\n  env:\n    PORT: 1\n    PORT: 2\n", "set twice"},
		{"indented line without a command", "  run: npm start\n", "does not belong"},
		{"inconsistent field indent", "api:\n  run: npm start\n    dir: services/api\n", "indented"},
		{"inconsistent variable indent", "api:\n  run: x\n  env:\n    PORT: 1\n      LOG: 2\n", "indented"},
		{"tab indent", "api:\n\trun: npm start\n", "tabs"},
		{"empty block", "api:\n  run: |\n", "run is empty"},
		{"block with nothing indented under it", "api:\n  run: |\n  dir: services/api\n", "run is empty"},
		{"block with only blank lines", "api:\n  run: |\n\n\n", "run is empty"},
		{"tab indented block line", "api:\n  run: |\n\techo one\n", "tabs"},
		{"block line out at the command names", "api:\n  run: |\n    echo one\n echo two\n", "line 4"},
		{"run set twice by a block", "api:\n  run: |\n    echo one\n  run: echo two\n", "set twice"},
		{"a folded block", "api:\n  run: >\n    npm start\n", "not a command"},
		{"an indentation indicator", "api:\n  run: |2\n    npm start\n", "not a command"},
		{"a block description", "api:\n  run: npm start\n  description: |\n    The backend\n", "single line"},
		{"a block dir", "api:\n  run: npm start\n  dir: |\n    services/api\n", "single line"},
		{"a block variable", "api:\n  run: x\n  env:\n    PORT: |\n      8080\n", "single line"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(strings.NewReader(tt.in))
			if err == nil {
				t.Fatalf("Parse() = %+v, want an error", got)
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Errorf("Parse() error = %v, want it to mention %q", err, tt.want)
			}
		})
	}
}

// TestParsePlatforms is which run each platform gets. elsewhere stands for a
// command that platform has none of.
func TestParsePlatforms(t *testing.T) {
	const elsewhere = ""
	tests := []struct {
		name                           string
		in                             string
		linux, darwin, windows, netbsd string
	}{
		{"run alone is for all of them",
			"a:\n  run: any\n",
			"any", "any", "any", "any"},
		{"a platform's own wins over run, whatever the order",
			"a:\n  run.windows: win\n  run: any\n",
			"any", "any", "win", "any"},
		{"unix is all but windows",
			"a:\n  run: any\n  run.unix: unix\n",
			"unix", "unix", "any", "unix"},
		{"a platform's own wins over unix",
			"a:\n  run.unix: unix\n  run.linux: linux\n  run.macos: mac\n",
			"linux", "mac", elsewhere, "unix"},
		{"one platform only",
			"a:\n  run.windows: win\n",
			elsewhere, elsewhere, "win", elsewhere},
		{"blocks",
			"a:\n  run.unix: |\n    one\n    two\n  run.windows: |\n    three\n",
			"one\ntwo", "one\ntwo", "three", "one\ntwo"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for goos, run := range map[string]string{
				"linux": tt.linux, "darwin": tt.darwin, "windows": tt.windows, "netbsd": tt.netbsd,
			} {
				got, err := parse(strings.NewReader(tt.in), goos)
				if err != nil {
					t.Fatalf("parse(%s): %v", goos, err)
				}
				want := []Entry{{Name: "a", Run: run, Elsewhere: run == elsewhere}}
				if !reflect.DeepEqual(got, want) {
					t.Errorf("parse(%s) = %+v, want %+v", goos, got, want)
				}
			}
		})
	}
}

func TestHere(t *testing.T) {
	got := Here([]Entry{{Name: "a", Run: "x"}, {Name: "b", Elsewhere: true}, {Name: "c", Run: "y"}})
	want := []Entry{{Name: "a", Run: "x"}, {Name: "c", Run: "y"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Here() = %+v, want %+v", got, want)
	}
}

func TestRead(t *testing.T) {
	dir := t.TempDir()
	write := func(t *testing.T, name, content string) string {
		t.Helper()
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatalf("writing %s: %v", path, err)
		}
		return path
	}

	t.Run("reads the commands", func(t *testing.T) {
		path := write(t, "runbook.yml", "api:\n  run: npm start\n")

		got, err := Read(path)
		if err != nil {
			t.Fatalf("Read(): %v", err)
		}
		want := []Entry{{Name: "api", Run: "npm start"}}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("Read() = %+v, want %+v", got, want)
		}
	})

	t.Run("parse errors name the file", func(t *testing.T) {
		path := write(t, "Broken", "api:\n  dir: services/api\n")

		_, err := Read(path)
		if err == nil {
			t.Fatal("Read() error = nil, want an error")
		}
		if !strings.Contains(err.Error(), path) || !strings.Contains(err.Error(), "line 1") {
			t.Errorf("Read() error = %v, want it to mention %s and the line", err, path)
		}
	})

	t.Run("missing file", func(t *testing.T) {
		if _, err := Read(filepath.Join(dir, "nope")); err == nil {
			t.Fatal("Read() error = nil, want an error")
		}
	})
}

func TestFind(t *testing.T) {
	entries := []Entry{
		{Name: "services/api", Run: "npm start"},
		{Name: "lint", Run: "golangci-lint run"},
	}

	t.Run("found", func(t *testing.T) {
		got, err := Find(entries, "services/api")
		if err != nil {
			t.Fatalf("Find(): %v", err)
		}
		if got.Run != "npm start" {
			t.Errorf("Find() = %+v, want the api entry", got)
		}
	})

	t.Run("only for other platforms", func(t *testing.T) {
		_, err := Find([]Entry{{Name: "lint", Elsewhere: true}}, "lint")
		if err == nil {
			t.Fatal("Find() error = nil, want an error")
		}
		if !strings.Contains(err.Error(), `"lint" has no run for `) {
			t.Errorf("Find() error = %v, want it to say the platform has no run", err)
		}
	})

	t.Run("missing", func(t *testing.T) {
		_, err := Find(entries, "api")
		if err == nil {
			t.Fatal("Find() error = nil, want an error")
		}
		if !strings.Contains(err.Error(), `"api"`) {
			t.Errorf("Find() error = %v, want it to name the command", err)
		}
	})
}

// The example file is the documentation for the syntax, so it has to stay
// something Runbook can actually read.
func TestExampleFile(t *testing.T) {
	entries, err := Read(filepath.Join("..", "..", "runbook.yml"))
	if err != nil {
		t.Fatalf("Read(): %v", err)
	}
	if len(entries) == 0 {
		t.Error("runbook.yml has no commands")
	}
}

// TestFormatIsDocumented is that raising Version does not leave FORMAT.md
// behind, which is where someone looks up what the new number accepts.
func TestFormatIsDocumented(t *testing.T) {
	doc, err := os.ReadFile(filepath.Join("..", "..", "FORMAT.md"))
	if err != nil {
		t.Fatalf("reading FORMAT.md: %v", err)
	}
	for v := 1; v <= Version; v++ {
		if heading := fmt.Sprintf("\n## Version %d\n", v); !strings.Contains(string(doc), heading) {
			t.Errorf("FORMAT.md has no section for version %d", v)
		}
	}
}

func TestPrintNames(t *testing.T) {
	entries := []Entry{
		{Name: "services/api", Run: "mvn spring-boot:run", Description: "The Spring backend"},
		{Name: "db/seed", Run: "./seed.sh", Description: "Fill the database"},
		{Name: "lint", Run: "golangci-lint run"},
	}

	tests := []struct {
		name  string
		align bool
		want  string
	}{
		{
			// The column is as wide as the longest name that has something to
			// line up against, and a command with no description is left alone.
			name:  "aligned",
			align: true,
			want: "services/api  The Spring backend\n" +
				"db/seed       Fill the database\n" +
				"lint\n",
		},
		{
			name:  "not aligned",
			align: false,
			want: "services/api\tThe Spring backend\n" +
				"db/seed\tFill the database\n" +
				"lint\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			PrintNames(&out, entries, tt.align)
			if out.String() != tt.want {
				t.Errorf("PrintNames(align=%v) =\n%q\nwant\n%q", tt.align, out.String(), tt.want)
			}
		})
	}
}

func TestPrintNamesWidth(t *testing.T) {
	// The column is measured in characters, not bytes, so an accent does not
	// push the description of the line below it out of place.
	entries := []Entry{
		{Name: "café", Description: "a"},
		{Name: "abcd", Description: "b"},
	}

	var out bytes.Buffer
	PrintNames(&out, entries, true)
	want := "café  a\nabcd  b\n"
	if out.String() != want {
		t.Errorf("PrintNames() = %q, want %q", out.String(), want)
	}
}

// TestLocate is the walk up: a runbook.yml is found from the directory it sits
// in and from every directory under it, so that a project answers for its
// commands from anywhere inside it.
func TestLocate(t *testing.T) {
	root := t.TempDir()

	project := filepath.Join(root, "project")
	deep := filepath.Join(project, "services", "api")
	if err := os.MkdirAll(deep, 0o755); err != nil {
		t.Fatalf("creating %s: %v", deep, err)
	}

	file := filepath.Join(project, Name)
	if err := os.WriteFile(file, []byte("api:\n  run: npm start\n"), 0o644); err != nil {
		t.Fatalf("writing %s: %v", file, err)
	}

	t.Run("in the directory it sits in", func(t *testing.T) {
		got, err := Locate(project)
		if err != nil {
			t.Fatalf("Locate(%q): %v", project, err)
		}
		if got != file {
			t.Errorf("Locate(%q) = %q, want %q", project, got, file)
		}
	})

	t.Run("from a directory below it", func(t *testing.T) {
		got, err := Locate(deep)
		if err != nil {
			t.Fatalf("Locate(%q): %v", deep, err)
		}
		if got != file {
			t.Errorf("Locate(%q) = %q, want %q", deep, got, file)
		}
	})

	t.Run("the closest one wins", func(t *testing.T) {
		nearer := filepath.Join(project, "services", Name)
		if err := os.WriteFile(nearer, []byte("web:\n  run: npm run dev\n"), 0o644); err != nil {
			t.Fatalf("writing %s: %v", nearer, err)
		}
		defer os.Remove(nearer)

		got, err := Locate(deep)
		if err != nil {
			t.Fatalf("Locate(%q): %v", deep, err)
		}
		if got != nearer {
			t.Errorf("Locate(%q) = %q, want %q", deep, got, nearer)
		}
	})

	t.Run("a directory wearing the name is not the file", func(t *testing.T) {
		masked := filepath.Join(deep, Name)
		if err := os.Mkdir(masked, 0o755); err != nil {
			t.Fatalf("creating %s: %v", masked, err)
		}
		defer os.Remove(masked)

		got, err := Locate(deep)
		if err != nil {
			t.Fatalf("Locate(%q): %v", deep, err)
		}
		if got != file {
			t.Errorf("Locate(%q) = %q, want %q", deep, got, file)
		}
	})

	// The walk stops at the root rather than looping there. Nothing above a
	// fresh temporary directory has a runbook.yml, short of one in the root of
	// the machine this runs on, which is not a thing that happens.
	t.Run("nothing anywhere above", func(t *testing.T) {
		bare := t.TempDir()
		if _, err := Locate(bare); err == nil {
			t.Fatalf("Locate(%q) found a %s, want an error", bare, Name)
		}
	})
}

func TestCheck(t *testing.T) {
	dir := t.TempDir()

	file := filepath.Join(dir, "runbook.yml")
	if err := os.WriteFile(file, []byte("api: echo hi\n"), 0o644); err != nil {
		t.Fatalf("writing %s: %v", file, err)
	}

	tests := []struct {
		name    string
		path    string
		wantErr bool
	}{
		{"existing file", file, false},
		{"missing file", filepath.Join(dir, "nope"), true},
		{"directory", dir, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Check(tt.path)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Check(%q) error = %v, wantErr %v", tt.path, err, tt.wantErr)
			}
		})
	}
}
