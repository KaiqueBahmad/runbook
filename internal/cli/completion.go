package cli

// shells are the shells completion can print a script for.
var shells = []string{"bash", "zsh", "fish"}

// completionScript returns the completion script for shell, which parseArgs
// has already checked is one of shells.
func completionScript(shell string) string {
	switch shell {
	case "bash":
		return bashCompletion
	case "zsh":
		return zshCompletion
	case "fish":
		return fishCompletion
	}
	return ""
}

// The scripts complete the commands runbook takes, the shells completion
// prints a script for, and a path after -f. They call no other program, so
// they cost nothing on a shell that never runs runbook.

const bashCompletion = `# runbook completion for bash
_runbook() {
    local cur prev i
    local -a seen opt
    cur="${COMP_WORDS[COMP_CWORD]}"
    prev="${COMP_WORDS[COMP_CWORD-1]}"

    case "$prev" in
        -f|--file)
            COMPREPLY=($(compgen -f -- "$cur"))
            return
            ;;
    esac

    if [[ "$cur" == -* ]]; then
        COMPREPLY=($(compgen -W '-f --file -u --user -h --help -v --version' -- "$cur"))
        return
    fi

    # What has been typed already, flags and their values left out. The flags
    # that pick the runbook.yml are kept in opt, to be passed on to list. bash
    # leaves a ~ in a typed word as it is, so it is expanded here.
    for ((i = 1; i < COMP_CWORD; i++)); do
        case "${COMP_WORDS[i]}" in
            -f|--file) i=$((i + 1)); opt=(-f "${COMP_WORDS[i]/#\~\//$HOME/}") ;;
            -u|--user) opt=(-u) ;;
            -*) ;;
            *) seen+=("${COMP_WORDS[i]}") ;;
        esac
    done

    # start, stop and restart take any number of names, so they are offered
    # again after the first, less the ones typed already.
    local -a typed
    if [[ "${seen[0]}" == start || "${seen[0]}" == stop || "${seen[0]}" == restart ]]; then
        typed=("${seen[@]:1}")
        seen=("${seen[0]}")
    fi

    case "${#seen[@]}" in
        0)
            COMPREPLY=($(compgen -W 'gui init list inspect run start stop restart status ps logs update completion iamllm' -- "$cur"))
            ;;
        1)
            case "${seen[0]}" in
                completion)
                    COMPREPLY=($(compgen -W 'bash zsh fish' -- "$cur"))
                    ;;
                inspect|run|start|stop|restart|logs)
                    # The names come from the runbook.yml being completed for,
                    # asked of the very runbook being typed: every one of them,
                    # or for stop and logs only those that are running. bash has nowhere
                    # to show what is behind the tab, so it is cut off. A
                    # newline IFS keeps names with spaces in one piece.
                    local ask=list
                    [[ "${seen[0]}" == stop || "${seen[0]}" == logs ]] && ask=status
                    local IFS=$'\n' name t
                    for name in $(compgen -W "$("${COMP_WORDS[0]}" "$ask" "${opt[@]}" 2>/dev/null | cut -f1)" -- "$cur"); do
                        for t in "${typed[@]}"; do
                            [[ "$t" == "$name" ]] && continue 2
                        done
                        COMPREPLY+=("$name")
                    done
                    ;;
            esac
            ;;
    esac
}
complete -F _runbook runbook
`

const zshCompletion = `# runbook completion for zsh
_runbook() {
    local state prog=$words[1]
    local -a commands
    commands=(
        'gui:open the GUI control panel for the runbook.yml'
        'init:make a runbook.yml to start from'
        'list:print the name of every command in the runbook.yml'
        'inspect:print what one command runs'
        'run:run one command in this terminal'
        'start:run commands in the background'
        'stop:end commands that were started'
        'restart:stop commands and start them again'
        'status:show which commands are running'
        'ps:show every command that is running, of every runbook.yml'
        'logs:listen to what a started command writes, or to all of them'
        'update:install the latest release of runbook'
        'completion:print a completion script for bash, zsh or fish'
        'iamllm:print what a language model needs to know about Runbook'
    )

    _arguments -C \
        '(-h --help)'{-h,--help}'[print this help and exit]' \
        '(-v --version)'{-v,--version}'[print the version of runbook and exit]' \
        '(-f --file)'{-f,--file}'[runbook.yml to work on]:file:_files' \
        '(-u --user)'{-u,--user}'[use ~/runbook.yml]' \
        '1: :->command' \
        '*:: :->argument'

    case $state in
        command)
            _describe 'command' commands
            ;;
        argument)
            # The flags that pick the runbook.yml, passed on to list. opt_args
            # keeps a value the way it was typed, quotes and ~ included.
            local -a opt
            if (( ${+opt_args[-u]} || ${+opt_args[--user]} )); then
                opt=(-u)
            elif (( ${+opt_args[-f]} || ${+opt_args[--file]} )); then
                local file=${(Q)${opt_args[-f]:-$opt_args[--file]}}
                opt=(-f ${file/#\~\//$HOME/})
            fi

            # words and CURRENT are the command's own arguments here, so
            # CURRENT is 2 only while the first one is being typed.
            case $words[1] in
                completion)
                    (( CURRENT == 2 )) && _values 'shell' bash zsh fish
                    ;;
                start|stop|restart)
                    # Any number of names, each offered once.
                    local -a names
                    if [[ $words[1] == stop ]]; then
                        _runbook_running
                    else
                        names=(${${(f)"$($prog list $opt 2>/dev/null)"}/$'\t'/:})
                    fi
                    names=(${names:#(${(j:|:)~${(b)words[2,CURRENT-1]}}):*})
                    _describe 'command' names
                    ;;
                logs)
                    local -a names
                    _runbook_running
                    (( CURRENT == 2 )) && _describe 'command' names
                    ;;
                inspect|run)
                    # _describe wants name:description, list gives name<tab>
                    # description, so the first tab of each line becomes a colon.
                    local -a names
                    names=(${${(f)"$($prog list $opt 2>/dev/null)"}/$'\t'/:})
                    (( CURRENT == 2 )) && _describe 'command' names
                    ;;
            esac
            ;;
    esac
}

# Fills names with the commands that are running, for stop and logs. status
# gives each as name<tab>pid<tab>uptime, so they are described by how long
# they are up.
_runbook_running() {
    local line
    local -a fields
    for line in ${(f)"$($prog status $opt 2>/dev/null)"}; do
        fields=(${(ps:\t:)line})
        names+=("$fields[1]:up $fields[3], pid $fields[2]")
    done
}
compdef _runbook runbook
`

const fishCompletion = `# runbook completion for fish

# The words typed so far, flags and their values left out, so a completion can
# tell "runbook run <TAB>" from "runbook run api <TAB>".
function __runbook_seen
    set -l skip 0
    for word in (commandline -opc)[2..-1]
        if test $skip -eq 1
            set skip 0
        else if contains -- $word -f --file
            set skip 1
        else if not string match -q -- '-*' $word
            echo $word
        end
    end
end

# True while the argument of one of the given commands is being typed.
function __runbook_argument_of
    set -l seen (__runbook_seen)
    test (count $seen) -eq 1
    and contains -- "$seen[1]" $argv
end

# True while any of the names one of the given commands takes is being typed,
# which is every word after the command.
function __runbook_names_of_several
    set -l seen (__runbook_seen)
    test (count $seen) -ge 1
    and contains -- "$seen[1]" $argv
end

# The command names, asked of the very runbook being typed and of the
# runbook.yml its -f or -u picks: every one with list, or the running ones with
# status. Each line is a name and, behind a tab, the description fish shows
# beside it; status gives a pid and an uptime there, which become one.
function __runbook_names
    set -l words (commandline -opc)
    set -l opt
    for i in (seq 2 (count $words))
        if contains -- $words[$i] -u --user
            set opt -u
        else if contains -- $words[$i] -f --file; and test $i -lt (count $words)
            set opt -f (string replace -r '^~/' "$HOME/" -- $words[(math $i + 1)])
        end
    end
    $words[1] $argv[1] $opt 2>/dev/null | string replace -r '\t([^\t]*)\t(.*)' '\tup $2, pid $1'
end

complete -c runbook -f
complete -c runbook -s h -l help -d 'print this help and exit'
complete -c runbook -s v -l version -d 'print the version of runbook and exit'
complete -c runbook -s f -l file -r -F -d 'runbook.yml to work on'
complete -c runbook -s u -l user -d 'use ~/runbook.yml'
complete -c runbook -n 'test (count (__runbook_seen)) -eq 0' -a gui \
    -d 'open the GUI control panel for the runbook.yml'
complete -c runbook -n 'test (count (__runbook_seen)) -eq 0' -a init \
    -d 'make a runbook.yml to start from'
complete -c runbook -n 'test (count (__runbook_seen)) -eq 0' -a list \
    -d 'print the name of every command in the runbook.yml'
complete -c runbook -n 'test (count (__runbook_seen)) -eq 0' -a inspect \
    -d 'print what one command runs'
complete -c runbook -n 'test (count (__runbook_seen)) -eq 0' -a run \
    -d 'run one command in this terminal'
complete -c runbook -n 'test (count (__runbook_seen)) -eq 0' -a start \
    -d 'run commands in the background'
complete -c runbook -n 'test (count (__runbook_seen)) -eq 0' -a stop \
    -d 'end commands that were started'
complete -c runbook -n 'test (count (__runbook_seen)) -eq 0' -a restart \
    -d 'stop commands and start them again'
complete -c runbook -n 'test (count (__runbook_seen)) -eq 0' -a status \
    -d 'show which commands are running'
complete -c runbook -n 'test (count (__runbook_seen)) -eq 0' -a ps \
    -d 'show every command that is running, of every runbook.yml'
complete -c runbook -n 'test (count (__runbook_seen)) -eq 0' -a logs \
    -d 'listen to what a started command writes, or to all of them'
complete -c runbook -n 'test (count (__runbook_seen)) -eq 0' -a update \
    -d 'install the latest release of runbook'
complete -c runbook -n 'test (count (__runbook_seen)) -eq 0' -a completion \
    -d 'print a completion script for bash, zsh or fish'
complete -c runbook -n 'test (count (__runbook_seen)) -eq 0' -a iamllm \
    -d 'print what a language model needs to know about Runbook'
complete -c runbook -n '__runbook_argument_of completion' \
    -a 'bash zsh fish' -d shell
complete -c runbook -n '__runbook_argument_of inspect run' \
    -a '(__runbook_names list)' -d command
complete -c runbook -n '__runbook_argument_of logs' \
    -a '(__runbook_names status)' -d running
complete -c runbook -n '__runbook_names_of_several start restart' \
    -a '(__runbook_names list)' -d command
complete -c runbook -n '__runbook_names_of_several stop' \
    -a '(__runbook_names status)' -d running
`
