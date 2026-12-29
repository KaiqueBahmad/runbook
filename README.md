# Runbook

Runbook turns a plain text file describing your project's commands into a single place to run everything your project needs, instead of juggling a pile of terminal tabs and a README full of instructions.

It doesn't isolate or containerize anything. It's just an organizer: point it at commands you'd otherwise run by hand, and run, background, stop, and tail them from one CLI instead. That covers both long-running processes (servers, watchers) and one-off scripts (migrations, seeders, build tasks, lint/test runs) — anything you'd normally type into a terminal. Starting a command that's already running just says so and exits 0 instead of failing, so a command built out of several `runbook start`s is safe to rerun. A GUI control panel is also there for the same runbook.yml, if you'd rather click buttons than type commands.

![runbook start/ps/logs/stop demo](docs/img/demo.gif)

## Syntax

A `runbook.yml` is a flat list of names, each with the fields it is made of underneath:

```yaml
services/api:
  run: go run main.go
  dir: ./api
  description: The backend, on port 8080
  env:
    PORT: 8080
    DATABASE_URL: postgres://user:password@localhost:5432/db
```

`run` is the only field a command needs, for [every platform or for some](#different-commands-per-platform) — the rest are optional:

- `run` — the shell command to run.
- `description` — a one line summary, shown next to the name.
- `dir` — the working directory, relative to the runbook.yml's own; the current directory if left out.
- `env` — extra environment variables, as `KEY: value` pairs underneath.

Slashes in the name group commands into folders, in the GUI's sidebar and in completion — `services/api` and `services/web` sit together as `services/`. They don't touch `dir`; a command's directory is only ever what its own `dir` says.

A `run` that doesn't fit on one line is written as a `|`, with the command's lines indented underneath, handed to the shell as they are written — comments, blank lines and all:

```yaml
db/reset:
  run: |
    dropdb app
    createdb app
    psql app < schema.sql
```

### Format version

A file can say which version of the format it is written in, above its first command:

```yaml
version: 1
```

The only version so far is `1`, and the line is optional. It is there for when the format grows: a Runbook too old for the file then says it needs updating, instead of complaining about a field it has never heard of. It is the version of the format, not the one `runbook --version` prints. What each one accepts is in [FORMAT.md](FORMAT.md).

### Different commands per platform

When a command is not the same everywhere, `run` is the default and a platform that needs something else gets a `run` of its own:

```yaml
app/build:
  run: go build -o bin/app
  run.windows: go build -o bin/app.exe

db/backup:
  run.unix: ./scripts/backup.sh
```

The platforms are `run.linux`, `run.macos`, `run.windows`, and `run.unix` for everything but Windows. The most specific one wins: the platform's own, then `run.unix`, then `run`. A command with none that fits, like `db/backup` on Windows, is left out of `runbook list` and the GUI there, and running it by name says it has no `run` for that platform. The shell is `sh` on Unix and `cmd.exe` on Windows. Only `run` can be written per platform; the other fields are shared.

## Why

Most projects end up with a handful of commands scattered across terminals and docs — some you leave running, some you run once and forget:

```
cd services/api && mvn spring-boot:run
cd apps/dashboard && npm start
cd services/api && mvn flyway:migrate
./scripts/seed-db.sh
```

Runbook replaces that ritual with a single file and a single window.

## Install

On Debian or Ubuntu, install the `.deb` of the latest release, which also sets up
the bash and fish completion:

```
curl -fsSL https://raw.githubusercontent.com/kaiquebahmad/runbook/main/install.sh | sh
```

The script checks the `.deb` against the checksums the release published and
installs it with `sudo apt`, which asks for your password. `RUNBOOK_VERSION=v0.8.0`
installs that version instead. Or download the `.deb` from the
[latest release](https://github.com/kaiquebahmad/runbook/releases/latest) and install it yourself:

```
sudo apt install ./runbook_*_amd64.deb
```

To update it later, `runbook update` downloads the latest `.deb`, checks it
against the checksums the release published, and installs it with `sudo apt`,
which asks for your password:

```
runbook update
```

It only updates a Runbook installed from the `.deb`. Any other build — the
`.tar.gz`, the Windows `.zip`, or one built from source — tells you where the
latest one is instead.

Anywhere else, build it from source. Runbook is a single Go binary. You build it once and put it on your `PATH`.

You need Go 1.26 or newer (`go version` says which you have).

**1. Clone the repository**

```
git clone https://github.com/kaiquebahmad/runbook
cd runbook
```

**2. Build it**

```
go build -o bin/runbook ./cmd/runbook
```

That leaves the binary at `bin/runbook`, and nothing else is created.

**3. Put it on your PATH**

```
sudo mv bin/runbook /usr/local/bin/runbook
```

Or, if you'd rather keep it under your own home directory, `mv bin/runbook ~/.local/bin/runbook` — as long as that directory is on your `PATH`.

**4. Check it**

```
runbook --help
```

### Autocomplete

Runbook prints its own completion script for bash, zsh or fish. Have your shell run
it at startup and tab completion knows the commands, the shells, and the names of the
commands in the runbook.yml you're standing in:

```
# bash — in ~/.bashrc
eval "$(runbook completion bash)"

# zsh — in ~/.zshrc
eval "$(runbook completion zsh)"

# fish — in ~/.config/fish/config.fish
runbook completion fish | source
```

Open a new shell afterwards, or source the file you edited, and `runbook <Tab>` starts answering.

## Usage

```
runbook init
```

`init` makes a `runbook.yml` in the current directory, with one example command to
replace with your own and a header that tells whoever finds the file what it is for.
It makes one even when a directory above already has its own, and `-f` or `-u`
(below) put it somewhere else. A file that is already there is never overwritten.

```
runbook gui
```

`gui` is what opens the control panel, and it is the only thing that does — `runbook`
on its own prints its usage and exits, so no window turns up unasked.

With no path given, Runbook looks for a `runbook.yml` in the current directory, then
in the directory above it, and so on up to the root, and works with the first one it
finds — so the commands of a project answer from anywhere inside it, and not only
from the directory its `runbook.yml` sits in. A file closer to you wins over one
further up. To point it at a different file, pass its path after `-f` (or `--file`):

```
runbook gui -f path/to/other.yml
```

To use the runbook in your home directory, use `-u` (or `--user`), which is
equivalent to `--file ~/runbook.yml`:

```
runbook gui -u
```

The path only counts when it comes after the flag — a bare `runbook path/to/other.yml` exits with a usage error, and so does `-f` with nothing after it. `-u` and `--user` do not take a path. The file selected by `-u` must exist, just like one selected with `--file`.

Relative paths are resolved against the current directory, so Runbook always works
with the full path to the file.

The same usage text is what `--help` (or `-h`) prints, after any command:

```
runbook --help
```

`--version` (or `-v`) prints which Runbook this is, as a [semantic version](https://semver.org):

```
runbook --version
```

The version comes from the git tag the binary was built from, so a build of the
commit tagged `v1.2.0` says `runbook v1.2.0`. A commit after the last tag says a
pre-release of the next patch, such as `v1.2.1-0.20260921120000-9f1efea1a2b3`,
with `+dirty` behind it when the tree had uncommitted changes. How a version is
cut is in [RELEASING.md](RELEASING.md), and what each one changed in
[CHANGELOG.md](CHANGELOG.md).

If the one reading this is a language model rather than a person, there is a page
written for it:

```
runbook iamllm
```

It says what Runbook is, how a runbook.yml is written, and what each command does
to whatever is reading its output. It needs no runbook.yml of its own, so it is
also what to read before writing one.

Runbook keeps what it knows in `~/.runbook`, in a directory of its own per
runbook.yml — named after the project, with a fingerprint of the file's full path
behind it, so that two projects called the same thing never share one. Apart from
the `runbook.yml` that `runbook init` makes, Runbook writes nothing into your project.

The file has to exist before the window opens. If there's none to be found anywhere
above you, or the path given points at a directory, Runbook says so and exits rather
than starting up empty.

Either way, `runbook gui` opens the control panel: the commands on the left, grouped into folders by
the slashes in their names, and the output of one of them on the right.

Pick a command and the sidebar offers what can actually be done to it:

- **Run** — run it here. It belongs to the window and ends with it.
- **Start** — start it in the background, where it outlives the window and a `runbook stop`
  from any terminal can reach it.
- **Stop** — end it, whichever way it was set going.
- **Logs** — put what it has said on the right.

Run, Start and Logs each open that command's output on the right. A button you can't use is
greyed out: a command that isn't running can't be stopped, and one that is can't be started
over. Logs is always there — a command that has said nothing shows nothing, which is itself
worth being able to see.

What's on the right can be taken away: drag across it to select, double-click for a
word, triple-click for a line, then Ctrl+C or right-click and Copy.

It follows what the command says as it says it, until you take hold of it — scroll up
off the end, or select something. Then it stands still: a line you're reading isn't
pushed away by the next one, and a selection isn't thrown away by it. What comes in
meanwhile waits, and a button under the output says the logs are frozen and takes you
back down to the newest lines, where it starts following again.

Nothing starts automatically — you decide what runs and when, whether that's leaving a server up all day or firing off a migration script once.

The window keeps itself up to date. It connects to every command that's broadcasting and
keeps the last 1000 lines of each, so the output on the right follows what comes in; and
once a second it looks again at what is running, so a command someone started in another
terminal, or one that has ended since, turns up on its own. The count at the top says how
much of the file is going.

The terminal can listen in too. `runbook logs <name>` writes out what one started
command says from now on, and `runbook logs` on its own does the same for every
command that is running at once, with the name of the command in front of each
line:

```
api  listening on :8080
web  compiled in 431ms
api  GET /health 200
```

It takes the commands that are running the moment you ask, and ends when the last
of them does. Nothing is written down, so what a command said before you listened
is gone — `runbook run` is what hands you the whole of a command's output. Piped
somewhere rather than shown in a terminal, the name and the line are separated by
a tab, for something other than a person to take apart.

`runbook ps` shows what is running everywhere, not just in this project: every
command any runbook.yml has started, behind the directory of the runbook.yml it
came from, with your home directory as `~`:

```
~/projetos/api   web/server  526142  2h14m0s
~/projetos/dash  dev          88213  12m3s
~                notes/sync    4410  3h1m0s
```

It looks at every runbook.yml at once, so it takes no `-f` or `-u`. Piped
somewhere rather than shown in a terminal, it gives the full path of each
runbook.yml instead, separated from the rest by tabs. A command started by a
Runbook older than `ps` goes by the name of the directory Runbook keeps for it
in `~/.runbook`, and has no path when piped, until it is started again.

## What Runbook is not

- Not a container runtime or sandbox — everything runs directly on your machine with your normal environment and permissions.
- Not opinionated about language or framework — if it's a shell command, Runbook can run it, server or script alike.
- Not a process supervisor for production — no restart policies, no daemonizing, no scheduling. It's a development-time convenience tool.

## Layout

The source is one small binary over a handful of packages, each with a single job:

```
cmd/runbook/           the entry point, which only hands the arguments over
internal/cli/          the command line: arguments, help, completion, and carrying the answer out
internal/gui/          the panel: the commands on the left, what one of them is saying on the right
internal/runner/       running a command here, starting one in the background, stopping it, status, logs
internal/runbookfile/  the file format, read into the entries the rest of the program works with
internal/state/        what Runbook remembers of a started command, so a later stop finds the process
internal/ipc/          the address a started command's output is broadcast at, and the broadcaster
internal/workdir/      the .runbook directory beside the runbook.yml, and tidying what is left in it
internal/winapi/       the little of the Windows API Runbook needs, and empty on every other machine
```

Everything but the entry point sits under `internal/`, so none of it can be imported from
outside the module. That's deliberate: the packages are how the program is put together,
not an API anyone is meant to build on.

To build it:

```
go build -o bin/runbook ./cmd/runbook
```

`go test ./...` runs the tests.

## Useful patterns

A `run` is just a shell command, and `runbook start`/`runbook stop` are shell commands too — so a command can orchestrate others. One pair that's worth having in most projects brings the whole stack up and down in the right order:

```yaml
stack/up:
  description: Start the whole stack as runbook processes
  run: runbook start infra/up-foreground api/run web/run

stack/down:
  description: Stop the whole stack
  run: |
    runbook stop web/run api/run infra/up-foreground
    runbook run infra/down
```

When infra is a `docker compose` project, give it a foreground and a background variant: the foreground one is what `stack/up` starts under Runbook, so its output ends up in `runbook logs`; the background one is for when you just want the containers up and don't care to watch them:

```yaml
infra/up:
  description: Start the containers in the background
  run: docker compose up -d

infra/up-foreground:
  description: Start the containers in the foreground, so stack/up can run it as a command
  run: docker compose up

infra/down:
  description: Stop the containers, keeping their volumes
  run: docker compose down

infra/logs:
  description: Follow what the containers write
  run: docker compose logs -f
```

A tunnel (ngrok or similar, for webhooks that need a public HTTPS URL during development) follows the same up/down shape, plus a command that asks the tunnel's own API for the URL it's using right now and prints it ready to paste wherever it's needed:

```yaml
tunnel/up:
  description: Start the HTTPS tunnel
  run: runbook start tunnel/nginx tunnel/ngrok

tunnel/down:
  description: Stop the tunnel
  run: runbook stop tunnel/ngrok tunnel/nginx

tunnel/config:
  description: Print the public URL to paste into the provider's webhook settings
  run: |
    url=$(curl -s http://127.0.0.1:4040/api/tunnels | python3 -c 'import json,sys; t=json.load(sys.stdin)["tunnels"]; print(t[0]["public_url"] if t else "")')
    [ -z "$url" ] && { echo "tunnel is not up: runbook run tunnel/up"; exit 1; }
    echo "webhook url: $url/webhooks"
```

And for anything you'd otherwise leave a `watch` running for in its own terminal tab:

```yaml
git/watch:
  description: Watch git status
  run: watch -n 0.5 git status
```
