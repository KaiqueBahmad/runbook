# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

---

## [Unreleased]

### Added
- `install.sh` installs the latest `.deb` with `curl -fsSL https://raw.githubusercontent.com/kaiquebahmad/runbook/main/install.sh | sh`, after checking it against the checksums the release published. `RUNBOOK_VERSION` picks another version

## [0.8.0] - 2026-12-13

### Added
- `runbook init` makes a `runbook.yml` to start from in the current directory, or where `-f` or `-u` says, with one example command and a header saying what the file is and where to read more. It never overwrites a file that is already there

### Changed
- When there is no `runbook.yml` to be found, the error points at `runbook init`

## [0.7.0] - 2026-12-13

### Added
- `run.linux`, `run.macos`, `run.windows` and `run.unix` give a command a different `run` on one platform, with the plain `run` as the default for the rest. A command with no `run` for the current platform is left out of `runbook list`, completion and the GUI, and using its name says so
- `version: 1` at the top of a runbook.yml says which version of the format it is written in. It is optional, and a Runbook too old for the file says it needs updating instead of failing on a field it does not know. Runbook 0.6.0 and older do not know the line itself. `FORMAT.md` says what each version accepts

### Changed
- The project's own `runbook.windows.yml` is gone: `runbook.yml` now covers Windows too

## [0.6.0] - 2026-10-07

### Added
- `runbook ps` shows every command that is running, of every runbook.yml, behind the directory of the runbook.yml it belongs to. Piped, it gives the full path of the runbook.yml, separated by tabs. Runbook now writes down which runbook.yml each of its directories in `~/.runbook` is for, so a command started by an older Runbook shows the name of that directory instead until it is started again

## [0.5.0] - 2026-10-07

### Added
- `runbook update` installs the latest release when Runbook came from the `.deb`: it downloads the `.deb`, checks it against the release's `checksums.txt` and installs it with `sudo apt`. The `.tar.gz`, the Windows `.zip` and a build from source say where the latest one is instead
- `runbook --version` says which package a release build came in, such as `runbook v0.5.0 (deb)`

## [0.4.2] - 2026-10-07

### Changed
- Completing a name after `runbook stop` or `runbook logs` offers only the commands that are running, in bash, zsh and fish alike. zsh and fish show how long each has been up and its pid beside it
- `app/install-completion` in the project's `runbook.yml` builds `bin/runbook-dev` before saving its completion, so the completion it installs is never one from an older build. It names its function `_runbook_dev`, so an installed `runbook`'s completion loaded in the same shell no longer replaces it

## [0.4.1] - 2026-10-01

### Changed
- The project's own `runbook.yml` and `runbook.windows.yml` build the development binary as `bin/runbook-dev`, so it no longer gets mixed up with an installed `runbook`. `run.sh` is gone: `app/start` builds and opens the window itself

### Fixed
- Completing the name of a command after `-f` or `-u` offers the names in the runbook.yml the flag picks, not the one found from the current directory, in bash, zsh and fish alike. A path such as `-f ~/work/runbook.yml` works too
- `app/install-completion` in the project's `runbook.yml` makes `runbook-dev <Tab>` complete. The script it saved only registered completion for `runbook`

## [0.4.0] - 2026-09-27

### Added
- `runbook restart <name>...` stops each command if it is running and starts it again. A command that is not running is simply started, and it exits 0

## [0.3.0] - 2026-09-26

### Added
- `runbook inspect <name>` prints what a command runs, behind a `cd` into its `dir` when it has one: `cd '/path/to/api' && go run main.go`
- `runbook start` and `runbook stop` take several names, `runbook start api web db`, and see to each in turn. A name the file does not have stops it before anything starts; a command that fails is reported and the rest still go ahead, with exit status 1 at the end

### Changed
- `runbook start` on a command that is already running says so and exits 0 instead of failing, so `runbook start one && runbook start two` goes on to `two` whatever the state of `one`

## [0.2.0] - 2026-09-23

### Changed
- A command with no `dir` runs in the current directory, not the one the `runbook.yml` is in. A command that relied on the old default wants `dir: .`

### Fixed
- The Linux binary and the .deb start on systems with glibc older than 2.38, such as Ubuntu 22.04

## [0.1.1] - 2026-09-21

### Added
- A .deb package in every release, with the bash and fish completion

## [0.1.0] - 2026-09-21

The first release: everything Runbook does so far.

### Added
- `runbook.yml`, a list of named commands, each with a `run` (one line or a multiline script) and an optional `description`, `dir` and `env`
- `runbook gui`, the control panel: the commands on the left, grouped into folders by the slashes in their names, and the output of one of them on the right, with Run, Start, Stop and Logs
- Logs in the panel that can be selected and copied, and that hold still while being read
- `runbook list`, `run`, `start`, `stop`, `status` and `logs` in the terminal; `logs` with no name listens to every command that is running at once
- `runbook completion` for bash, zsh and fish, completing the commands of the runbook.yml being typed against
- `runbook iamllm`, a page written for a language model
- Looking for the runbook.yml in the current directory and every directory above it, `-f`/`--file` to pick another one and `-u`/`--user` for `~/runbook.yml`
- What Runbook remembers kept in `~/.runbook`, one directory per runbook.yml, so a project is left exactly as it was found
- `runbook --version`/`-v`, the version of the build, read from the git tag it was built from
- Windows support
- A GitHub release for every `vX.Y.Z` tag, with binaries for Linux and Windows
