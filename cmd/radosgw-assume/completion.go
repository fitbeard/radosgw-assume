package main

import (
	"fmt"
	"io"
	"strings"
)

type completionShell string

const (
	completionShellBash completionShell = "bash"
	completionShellZsh  completionShell = "zsh"
	completionShellFish completionShell = "fish"
)

func parseCompletionShell(value string) (completionShell, error) {
	switch completionShell(strings.ToLower(strings.TrimSpace(value))) {
	case completionShellBash:
		return completionShellBash, nil
	case completionShellZsh:
		return completionShellZsh, nil
	case completionShellFish:
		return completionShellFish, nil
	default:
		return "", fmt.Errorf("unsupported shell %q (supported: bash, zsh, fish)", value)
	}
}

func fprintCompletionScript(w io.Writer, shell completionShell) error {
	switch shell {
	case completionShellBash:
		_, err := io.WriteString(w, bashCompletionScript)
		return err
	case completionShellZsh:
		_, err := io.WriteString(w, zshCompletionScript)
		return err
	case completionShellFish:
		_, err := io.WriteString(w, fishCompletionScript)
		return err
	default:
		return fmt.Errorf("unsupported shell %q (supported: bash, zsh, fish)", shell)
	}
}

const bashCompletionScript = `# bash completion for radosgw-assume
# Load into current shell (or add to ~/.bashrc):
#   source <(radosgw-assume completion bash)
# Or install persistently (Linux):
#   mkdir -p ~/.local/share/bash-completion/completions
#   radosgw-assume completion bash > ~/.local/share/bash-completion/completions/radosgw-assume

_radosgw_assume_complete_profiles() {
    local config_file=""
    local i
    for ((i = 1; i < COMP_CWORD; i++)); do
        case "${COMP_WORDS[i]}" in
            -c|--config)
                if (( i + 1 < COMP_CWORD )); then
                    config_file="${COMP_WORDS[i+1]}"
                    ((i++))
                fi
                ;;
            --config=*)
                config_file="${COMP_WORDS[i]#--config=}"
                ;;
        esac
    done

    if [[ -n "$config_file" ]]; then
        radosgw-assume __complete-profiles -c "$config_file" 2>/dev/null
    else
        radosgw-assume __complete-profiles 2>/dev/null
    fi
}

_radosgw_assume_completions() {
    local cur prev
    cur="${COMP_WORDS[COMP_CWORD]}"
    prev=""
    if (( COMP_CWORD > 0 )); then
        prev="${COMP_WORDS[COMP_CWORD-1]}"
    fi

    # Subcommands are only valid as the first argument (COMP_WORDS[1]).
    local subcmd=""
    local subsubcmd=""
    if (( COMP_CWORD > 1 )); then
        case "${COMP_WORDS[1]}" in
            exec|shell|credential-process|cache|doctor|status|completion|version)
                subcmd="${COMP_WORDS[1]}"
                ;;
        esac
    fi
    if [[ "$subcmd" == "cache" ]] && (( COMP_CWORD > 2 )); then
        case "${COMP_WORDS[2]}" in
            status|clear)
                subsubcmd="${COMP_WORDS[2]}"
                ;;
        esac
    fi

    local seen_double_dash=0
    local i
    if [[ "$subcmd" == "exec" ]]; then
        for ((i = 2; i < COMP_CWORD; i++)); do
            if [[ "${COMP_WORDS[i]}" == "--" ]]; then
                seen_double_dash=1
                break
            fi
        done
    fi

    if (( seen_double_dash )); then
        if [[ "$prev" == "--" ]]; then
            COMPREPLY=( $(compgen -c -- "$cur") )
        else
            COMPREPLY=( $(compgen -f -- "$cur") )
        fi
        return 0
    fi

    case "$cur" in
        --profile=*)
            local val="${cur#--profile=}"
            local profiles
            profiles="$(_radosgw_assume_complete_profiles)"
            COMPREPLY=( $(compgen -P "--profile=" -W "$profiles" -- "$val") )
            return 0
            ;;
        --format=*)
            if [[ -z "$subcmd" ]]; then
                local val="${cur#--format=}"
                COMPREPLY=( $(compgen -P "--format=" -W "posix fish dotenv json" -- "$val") )
            fi
            return 0
            ;;
        --duration=*)
            local val="${cur#--duration=}"
            COMPREPLY=( $(compgen -P "--duration=" -W "15m 30m 1h 2h 4h 8h 12h" -- "$val") )
            return 0
            ;;
        --config=*)
            local val="${cur#--config=}"
            COMPREPLY=( $(compgen -P "--config=" -f -- "$val") )
            return 0
            ;;
    esac

    case "$prev" in
        -p|--profile)
            local profiles
            profiles="$(_radosgw_assume_complete_profiles)"
            COMPREPLY=( $(compgen -W "$profiles" -- "$cur") )
            return 0
            ;;
        -f|--format)
            if [[ -z "$subcmd" ]]; then
                COMPREPLY=( $(compgen -W "posix fish dotenv json" -- "$cur") )
            fi
            return 0
            ;;
        -d|--duration)
            COMPREPLY=( $(compgen -W "15m 30m 1h 2h 4h 8h 12h" -- "$cur") )
            return 0
            ;;
        -c|--config)
            COMPREPLY=( $(compgen -f -- "$cur") )
            return 0
            ;;
    esac

    local words=""
    case "$subcmd" in
        "")
            if (( COMP_CWORD == 1 )); then
                words="exec shell credential-process cache doctor status completion version -h --help -V --version -e --env -p --profile -c --config -v --verbose -d --duration -s --session -f --format --show-credentials --qr --no-cache"
            else
                words="-h --help -e --env -p --profile -c --config -v --verbose -d --duration -s --session -f --format --show-credentials --qr --no-cache"
            fi
            ;;
        exec)
            words="-h --help -e --env -p --profile -c --config -v --verbose -d --duration -s --session --qr --no-cache --"
            ;;
        shell)
            words="-h --help -e --env -p --profile -c --config -v --verbose -d --duration -s --session --qr --no-prompt --no-cache"
            ;;
        credential-process)
            words="-h --help -e --env -p --profile -c --config -v --verbose -d --duration -s --session --qr --no-cache"
            ;;
        cache)
            if (( COMP_CWORD == 2 )); then
                words="status clear -h --help"
            elif [[ "$subsubcmd" == "clear" ]]; then
                words="-h --help -p --profile"
            else
                words="-h --help"
            fi
            ;;
        doctor)
            words="-h --help -e --env -p --profile -c --config -v --verbose"
            ;;
        status|version)
            words="-h --help"
            ;;
        completion)
            if (( COMP_CWORD == 2 )); then
                words="bash zsh fish -h --help"
            else
                words="-h --help"
            fi
            ;;
    esac

    COMPREPLY=( $(compgen -W "$words" -- "$cur") )
}

complete -F _radosgw_assume_completions radosgw-assume
`

const zshCompletionScript = `#compdef radosgw-assume
# zsh completion for radosgw-assume
# Load into current shell (or add to ~/.zshrc after compinit):
#   source <(radosgw-assume completion zsh)
# Or install into a dedicated completions directory on $fpath:
#   mkdir -p ~/.zsh/completions
#   radosgw-assume completion zsh > ~/.zsh/completions/_radosgw-assume
#   # Add to ~/.zshrc before compinit: fpath=(~/.zsh/completions $fpath)

_radosgw_assume_profiles() {
    local -a profiles
    local config_file=""
    local i
    for ((i = 2; i < CURRENT; i++)); do
        case "${words[i]}" in
            -c|--config)
                if (( i + 1 < CURRENT )); then
                    config_file="${words[i+1]}"
                    ((i++))
                fi
                ;;
            --config=*)
                config_file="${words[i]#--config=}"
                ;;
        esac
    done

    if [[ -n "$config_file" ]]; then
        profiles=(${(f)"$(radosgw-assume __complete-profiles -c "$config_file" 2>/dev/null)"})
    else
        profiles=(${(f)"$(radosgw-assume __complete-profiles 2>/dev/null)"})
    fi
    _describe -t profiles 'profile' profiles
}

_radosgw_assume() {
    local -a commands
    commands=(
        'exec:Run a command with temporary credentials'
        'shell:Start an interactive shell with temporary credentials'
        'credential-process:Emit AWS process credential provider JSON'
        'cache:Inspect or clear the credential cache'
        'doctor:Run preflight diagnostics for a profile or --env'
        'status:Inspect active shell session credentials and expiration'
        'completion:Generate shell completion scripts'
        'version:Show version information'
    )

    # Subcommands are only valid as the first argument (words[2]).
    if (( CURRENT == 2 )); then
        local context state state_descr line
        _arguments -C -s \
            '(-h --help)'{-h,--help}'[Show help message]' \
            '(-V --version)'{-V,--version}'[Show version information]' \
            '(-e --env)'{-e,--env}'[Use environment variables for configuration]' \
            '(-p --profile)'{-p,--profile=}'[Use a specific profile from AWS config]:profile:_radosgw_assume_profiles' \
            '(-c --config)'{-c,--config=}'[Path to AWS config file]:config file:_files' \
            '(-v --verbose)'{-v,--verbose}'[Show verbose output]' \
            '(-d --duration)'{-d,--duration=}'[Session duration (15m-12h)]:duration:(15m 30m 1h 2h 4h 8h 12h)' \
            '(-s --session)'{-s,--session=}'[Session name]:session name:' \
            '(-f --format)'{-f,--format=}'[Export format]:format:(posix fish dotenv json)' \
            '--show-credentials[Allow credential exports to be printed to a terminal]' \
            '--qr[Display a QR code during device authentication]' \
            '--no-cache[Bypass the credential cache]' \
            '1:command:->commands'
        if [[ "$state" == "commands" ]]; then
            _describe -t commands 'radosgw-assume command' commands
        fi
        return
    fi

    case "${words[2]}" in
        exec)
            shift words
            (( CURRENT-- ))
            local i
            for ((i = 2; i < CURRENT; i++)); do
                if [[ "${words[i]}" == "--" ]]; then
                    shift $((i)) words
                    (( CURRENT -= i ))
                    _normal
                    return
                fi
            done
            _arguments -s \
                '(-h --help)'{-h,--help}'[Show help message]' \
                '(-e --env)'{-e,--env}'[Use environment variables for configuration]' \
                '(-p --profile)'{-p,--profile=}'[Use a specific profile from AWS config]:profile:_radosgw_assume_profiles' \
                '(-c --config)'{-c,--config=}'[Path to AWS config file]:config file:_files' \
                '(-v --verbose)'{-v,--verbose}'[Show verbose output]' \
                '(-d --duration)'{-d,--duration=}'[Session duration (15m-12h)]:duration:(15m 30m 1h 2h 4h 8h 12h)' \
                '(-s --session)'{-s,--session=}'[Session name]:session name:' \
                '--qr[Display a QR code during device authentication]' \
                '--no-cache[Bypass the credential cache]'
            ;;
        shell)
            shift words
            (( CURRENT-- ))
            _arguments -s \
                '(-h --help)'{-h,--help}'[Show help message]' \
                '(-e --env)'{-e,--env}'[Use environment variables for configuration]' \
                '(-p --profile)'{-p,--profile=}'[Use a specific profile from AWS config]:profile:_radosgw_assume_profiles' \
                '(-c --config)'{-c,--config=}'[Path to AWS config file]:config file:_files' \
                '(-v --verbose)'{-v,--verbose}'[Show verbose output]' \
                '(-d --duration)'{-d,--duration=}'[Session duration (15m-12h)]:duration:(15m 30m 1h 2h 4h 8h 12h)' \
                '(-s --session)'{-s,--session=}'[Session name]:session name:' \
                '--qr[Display a QR code during device authentication]' \
                '--no-prompt[Keep the original prompt in an authenticated shell]' \
                '--no-cache[Bypass the credential cache]'
            ;;
        credential-process)
            shift words
            (( CURRENT-- ))
            _arguments -s \
                '(-h --help)'{-h,--help}'[Show help message]' \
                '(-e --env)'{-e,--env}'[Use environment variables for configuration]' \
                '(-p --profile)'{-p,--profile=}'[Use a specific profile from AWS config]:profile:_radosgw_assume_profiles' \
                '(-c --config)'{-c,--config=}'[Path to AWS config file]:config file:_files' \
                '(-v --verbose)'{-v,--verbose}'[Show verbose output]' \
                '(-d --duration)'{-d,--duration=}'[Session duration (15m-12h)]:duration:(15m 30m 1h 2h 4h 8h 12h)' \
                '(-s --session)'{-s,--session=}'[Session name]:session name:' \
                '--qr[Display a QR code during device authentication]' \
                '--no-cache[Bypass the credential cache]'
            ;;
        cache)
            shift words
            (( CURRENT-- ))
            local -a cache_cmds
            cache_cmds=(
                'status:Show a non-secret credential cache summary'
                'clear:Remove cached temporary credentials'
            )
            if (( CURRENT == 2 )); then
                local context state state_descr line
                _arguments -C -s \
                    '(-h --help)'{-h,--help}'[Show help message]' \
                    '1:cache command:->cache_cmds'
                if [[ "$state" == "cache_cmds" ]]; then
                    _describe -t cache-commands 'cache command' cache_cmds
                fi
            elif [[ "${words[2]}" == "clear" ]]; then
                shift words
                (( CURRENT-- ))
                _arguments -s \
                    '(-h --help)'{-h,--help}'[Show help message]' \
                    '(-p --profile)'{-p,--profile=}'[Clear cached credentials for one profile]:profile:_radosgw_assume_profiles'
            elif [[ "${words[2]}" == "status" ]]; then
                shift words
                (( CURRENT-- ))
                _arguments -s '(-h --help)'{-h,--help}'[Show help message]'
            fi
            ;;
        doctor)
            shift words
            (( CURRENT-- ))
            _arguments -s \
                '(-h --help)'{-h,--help}'[Show help message]' \
                '(-e --env)'{-e,--env}'[Use environment variables for configuration]' \
                '(-p --profile)'{-p,--profile=}'[Use a specific profile from AWS config]:profile:_radosgw_assume_profiles' \
                '(-c --config)'{-c,--config=}'[Path to AWS config file]:config file:_files' \
                '(-v --verbose)'{-v,--verbose}'[Show verbose diagnostic details]'
            ;;
        status|version)
            shift words
            (( CURRENT-- ))
            _arguments -s '(-h --help)'{-h,--help}'[Show help message]'
            ;;
        completion)
            shift words
            (( CURRENT-- ))
            _arguments -s \
                '(-h --help)'{-h,--help}'[Show help message]' \
                '1:shell:(bash zsh fish)'
            ;;
        *)
            # Default export mode (options already started; do not suggest subcommands).
            _arguments -s \
                '(-h --help)'{-h,--help}'[Show help message]' \
                '(-e --env)'{-e,--env}'[Use environment variables for configuration]' \
                '(-p --profile)'{-p,--profile=}'[Use a specific profile from AWS config]:profile:_radosgw_assume_profiles' \
                '(-c --config)'{-c,--config=}'[Path to AWS config file]:config file:_files' \
                '(-v --verbose)'{-v,--verbose}'[Show verbose output]' \
                '(-d --duration)'{-d,--duration=}'[Session duration (15m-12h)]:duration:(15m 30m 1h 2h 4h 8h 12h)' \
                '(-s --session)'{-s,--session=}'[Session name]:session name:' \
                '(-f --format)'{-f,--format=}'[Export format]:format:(posix fish dotenv json)' \
                '--show-credentials[Allow credential exports to be printed to a terminal]' \
                '--qr[Display a QR code during device authentication]' \
                '--no-cache[Bypass the credential cache]'
            ;;
    esac
}

if [[ "$funcstack[1]" == "_radosgw-assume" || "$funcstack[1]" == "_radosgw_assume" ]]; then
    compdef _radosgw_assume radosgw-assume
    _radosgw_assume "$@"
else
    compdef _radosgw_assume radosgw-assume
fi
`

const fishCompletionScript = `# fish completion for radosgw-assume
# Load into current shell:
#   radosgw-assume completion fish | source
# Or install permanently:
#   mkdir -p ~/.config/fish/completions
#   radosgw-assume completion fish > ~/.config/fish/completions/radosgw-assume.fish

function __radosgw_assume_needs_command
    set -l cmd (commandline -opc)
    test (count $cmd) -eq 1
end

function __radosgw_assume_using_command
    set -l expected $argv[1]
    set -l cmd (commandline -opc)
    test (count $cmd) -ge 2; and test "$cmd[2]" = "$expected"
end

function __radosgw_assume_in_root_export
    set -l cmd (commandline -opc)
    if test (count $cmd) -eq 1
        return 0
    end
    switch $cmd[2]
        case exec shell credential-process cache doctor status completion version
            return 1
        case '*'
            return 0
    end
end

function __radosgw_assume_using_cache_clear
    set -l cmd (commandline -opc)
    test (count $cmd) -ge 3; and test "$cmd[2]" = cache; and test "$cmd[3]" = clear
end

function __radosgw_assume_profiles
    set -l cmd (commandline -opc)
    set -l config_file ""
    set -l next_is_config 0
    for arg in $cmd[2..-1]
        if test $next_is_config -eq 1
            set config_file $arg
            set next_is_config 0
            continue
        end
        switch $arg
            case -c --config
                set next_is_config 1
            case '--config=*'
                set config_file (string replace -- '--config=' '' $arg)
        end
    end
    if test -n "$config_file"
        radosgw-assume __complete-profiles -c "$config_file" 2>/dev/null
    else
        radosgw-assume __complete-profiles 2>/dev/null
    end
end

complete -c radosgw-assume -f

# Subcommands (only valid as the first argument)
complete -c radosgw-assume -n '__radosgw_assume_needs_command' -a exec -d 'Run a command with temporary credentials'
complete -c radosgw-assume -n '__radosgw_assume_needs_command' -a shell -d 'Start an interactive shell with temporary credentials'
complete -c radosgw-assume -n '__radosgw_assume_needs_command' -a credential-process -d 'Emit AWS process credential provider JSON'
complete -c radosgw-assume -n '__radosgw_assume_needs_command' -a cache -d 'Inspect or clear the credential cache'
complete -c radosgw-assume -n '__radosgw_assume_needs_command' -a doctor -d 'Run preflight diagnostics for a profile or --env'
complete -c radosgw-assume -n '__radosgw_assume_needs_command' -a status -d 'Inspect active shell session credentials and expiration'
complete -c radosgw-assume -n '__radosgw_assume_needs_command' -a completion -d 'Generate shell completion scripts'
complete -c radosgw-assume -n '__radosgw_assume_needs_command' -a version -d 'Show version information'

# Shared flags
complete -c radosgw-assume -s h -l help -d 'Show help message'
complete -c radosgw-assume -n '__radosgw_assume_needs_command' -s V -l version -d 'Show version information'
complete -c radosgw-assume -n '__radosgw_assume_in_root_export; or __radosgw_assume_using_command exec; or __radosgw_assume_using_command shell; or __radosgw_assume_using_command credential-process; or __radosgw_assume_using_command doctor' -s e -l env -d 'Use environment variables for configuration'
complete -c radosgw-assume -n '__radosgw_assume_in_root_export; or __radosgw_assume_using_command exec; or __radosgw_assume_using_command shell; or __radosgw_assume_using_command credential-process; or __radosgw_assume_using_command doctor; or __radosgw_assume_using_cache_clear' -s p -l profile -x -a '(__radosgw_assume_profiles)' -d 'Use a specific profile from AWS config'
complete -c radosgw-assume -n '__radosgw_assume_in_root_export; or __radosgw_assume_using_command exec; or __radosgw_assume_using_command shell; or __radosgw_assume_using_command credential-process; or __radosgw_assume_using_command doctor' -s c -l config -r -F -d 'Path to AWS config file'
complete -c radosgw-assume -n '__radosgw_assume_in_root_export; or __radosgw_assume_using_command exec; or __radosgw_assume_using_command shell; or __radosgw_assume_using_command credential-process; or __radosgw_assume_using_command doctor' -s v -l verbose -d 'Show verbose output'
complete -c radosgw-assume -n '__radosgw_assume_in_root_export; or __radosgw_assume_using_command exec; or __radosgw_assume_using_command shell; or __radosgw_assume_using_command credential-process' -s d -l duration -x -a '15m 30m 1h 2h 4h 8h 12h' -d 'Session duration (15m-12h)'
complete -c radosgw-assume -n '__radosgw_assume_in_root_export; or __radosgw_assume_using_command exec; or __radosgw_assume_using_command shell; or __radosgw_assume_using_command credential-process' -s s -l session -x -d 'Session name'
complete -c radosgw-assume -n '__radosgw_assume_in_root_export; or __radosgw_assume_using_command exec; or __radosgw_assume_using_command shell; or __radosgw_assume_using_command credential-process' -l qr -d 'Display a QR code during device authentication'
complete -c radosgw-assume -n '__radosgw_assume_in_root_export; or __radosgw_assume_using_command exec; or __radosgw_assume_using_command shell; or __radosgw_assume_using_command credential-process' -l no-cache -d 'Bypass the credential cache'

# Export-only and shell-only flags
complete -c radosgw-assume -n '__radosgw_assume_in_root_export' -s f -l format -x -a 'posix fish dotenv json' -d 'Export format'
complete -c radosgw-assume -n '__radosgw_assume_in_root_export' -l show-credentials -d 'Allow credential exports to be printed to a terminal'
complete -c radosgw-assume -n '__radosgw_assume_using_command shell' -l no-prompt -d 'Keep the original prompt in an authenticated shell'

# cache subcommands
complete -c radosgw-assume -n '__radosgw_assume_using_command cache; and test (count (commandline -opc)) -eq 2' -a status -d 'Show a non-secret credential cache summary'
complete -c radosgw-assume -n '__radosgw_assume_using_command cache; and test (count (commandline -opc)) -eq 2' -a clear -d 'Remove cached temporary credentials'

# completion subcommands
complete -c radosgw-assume -n '__radosgw_assume_using_command completion; and test (count (commandline -opc)) -eq 2' -a 'bash zsh fish' -d 'Target shell'
`
