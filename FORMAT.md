# The runbook.yml format, version by version

What a runbook.yml can contain in each `version`. For changes to Runbook itself,
see [CHANGELOG.md](CHANGELOG.md).

| Format | Runbook |
|---|---|
| `version: 1` | `>= 0.7.0` |

A file with no `version` line is read by the rules of version 1. A Runbook reads
every version up to the newest it knows, and refuses a file that asks for more.

## Version 1

At the top of the file:

| Line | Accepts |
|---|---|
| `version` | `1`. Optional, above the first command |
| `<name>:` | a command, with its fields indented below. `/` groups commands into folders |

In a command:

| Field | Accepts |
|---|---|
| `run` | one line, or a `\|` block. Needed unless there is a `run.<platform>` |
| `run.linux`, `run.macos`, `run.windows`, `run.unix` | the same as `run`, for that platform only |
| `description` | one line |
| `dir` | one line, a path relative to the runbook.yml's directory |
| `env` | `KEY: value` pairs indented below, each value one line and taken as written, quotes included |

Any other field is an error.

### Before version 1

Runbook 0.6.0 and older read files with no number, and fail on these two things
that version 1 accepts:

- the `version` line
- `run.linux`, `run.macos`, `run.windows` and `run.unix`

A file that uses neither works on both.
