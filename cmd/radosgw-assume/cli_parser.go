package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/fitbeard/radosgw-assume/internal/sts"
	"github.com/fitbeard/radosgw-assume/internal/ui"
	"github.com/fitbeard/radosgw-assume/pkg/duration"
)

type cliAction int

const (
	actionRun cliAction = iota
	actionHelp
	actionVersion
	actionExec
	actionShell
	actionCredentialProcess
	actionCacheStatus
	actionCacheClear
	actionDoctor
	actionStatus
	actionCompletion
	actionCompleteProfiles
)

type cliOptions struct {
	action             cliAction
	profileName        string
	configFile         string
	verbose            bool
	useEnv             bool
	showCredentials    bool
	exportFormat       ui.ExportFormat
	completionShell    completionShell
	sessionDuration    time.Duration
	sessionDurationSet bool
	sessionName        string
	deviceQR           bool
	noPrompt           bool
	noCache            bool
	command            []string
}

type positionalArgumentHandler func(*cliOptions, []string, int) (bool, error)

func parseCLIArguments(program string, args []string) (cliOptions, error) {
	if len(args) > 0 {
		switch args[0] {
		case "cache":
			return parseCacheArguments(program, args[1:])
		case "doctor":
			return parseDoctorArguments(program, args[1:])
		case "status":
			return parseStatusArguments(program, args[1:])
		case "completion":
			return parseCompletionArguments(program, args[1:])
		case "__complete-profiles":
			return parseCompleteProfilesArguments(program, args[1:])
		case "exec":
			return parseExecArguments(program, args[1:])
		case "shell":
			return parseShellArguments(program, args[1:])
		case "credential-process":
			return parseCredentialProcessArguments(program, args[1:])
		case "version":
			if len(args) == 1 {
				return newCLIOptions(actionVersion), nil
			}
			if len(args) == 2 && (args[1] == "-h" || args[1] == "--help") {
				return newCLIOptions(actionHelp), nil
			}
		case "-V", "--version":
			if len(args) == 1 {
				return newCLIOptions(actionVersion), nil
			}
			if len(args) == 2 && (args[1] == "-h" || args[1] == "--help") {
				return newCLIOptions(actionHelp), nil
			}
			return cliOptions{}, fmt.Errorf("unexpected argument '%s'\nUsage: %s --version", args[1], program)
		}
	}

	return parseRunArguments(program, args)
}

func parseRunArguments(program string, args []string) (cliOptions, error) {
	options, err := parseCommandOptions(program, args, actionRun, func(_ *cliOptions, args []string, index int) (bool, error) {
		argument := args[index]
		if argument == "--" {
			return false, fmt.Errorf("unexpected argument '--'\nUse -h or --help for usage information")
		}
		return false, fmt.Errorf("unexpected argument '%s': select a profile with -p or --profile\nUse -h or --help for usage information", argument)
	})
	if err != nil || options.action == actionHelp {
		return options, err
	}
	if err := validateCommandOptions(options); err != nil {
		return cliOptions{}, err
	}
	return options, nil
}

func parseExecArguments(program string, args []string) (cliOptions, error) {
	options, err := parseCommandOptions(program, args, actionExec, func(options *cliOptions, args []string, index int) (bool, error) {
		argument := args[index]
		if argument != "--" {
			return false, fmt.Errorf("unexpected exec argument '%s': command must follow '--'\nUsage: %s exec [OPTIONS] -- COMMAND [ARG...]", argument, program)
		}
		if index+1 >= len(args) {
			return false, execCommandRequiredError(program)
		}
		options.command = append([]string(nil), args[index+1:]...)
		return true, nil
	})
	if err != nil || options.action == actionHelp {
		return options, err
	}
	if len(options.command) == 0 {
		return cliOptions{}, execCommandRequiredError(program)
	}
	if err := validateCommandOptions(options); err != nil {
		return cliOptions{}, err
	}
	return options, nil
}

func parseShellArguments(program string, args []string) (cliOptions, error) {
	options, err := parseCommandOptions(program, args, actionShell, func(_ *cliOptions, args []string, index int) (bool, error) {
		argument := args[index]
		if argument == "--" {
			return false, fmt.Errorf("unexpected argument '--'\nUse -h or --help for usage information")
		}
		return false, fmt.Errorf("unexpected shell argument '%s'\nUsage: %s shell [OPTIONS]", argument, program)
	})
	if err != nil || options.action == actionHelp {
		return options, err
	}
	if err := validateCommandOptions(options); err != nil {
		return cliOptions{}, err
	}
	return options, nil
}

func parseCredentialProcessArguments(program string, args []string) (cliOptions, error) {
	options, err := parseCommandOptions(program, args, actionCredentialProcess, func(_ *cliOptions, args []string, index int) (bool, error) {
		argument := args[index]
		if argument == "--" {
			return false, fmt.Errorf("unexpected argument '--'\nUse -h or --help for usage information")
		}
		return false, fmt.Errorf("unexpected credential-process argument '%s'\nUsage: %s credential-process (-p PROFILE | --env)", argument, program)
	})
	if err != nil || options.action == actionHelp {
		return options, err
	}
	if err := validateConfigurationSource(options); err != nil {
		return cliOptions{}, err
	}
	if options.profileName == "" && !options.useEnv {
		return cliOptions{}, fmt.Errorf("credential-process requires -p/--profile or --env\nUsage: %s credential-process (-p PROFILE | --env)", program)
	}
	if err := validateScopedOptions(options); err != nil {
		return cliOptions{}, err
	}
	return options, nil
}

func parseCommandOptions(program string, args []string, action cliAction, handleArgument positionalArgumentHandler) (cliOptions, error) {
	options := newCLIOptions(action)
	for index := 0; index < len(args); index++ {
		done, handled, err := parseSharedOption(program, args, &index, &options)
		if err != nil {
			return cliOptions{}, err
		}
		if done {
			return options, nil
		}
		if handled {
			continue
		}

		argument := args[index]
		if strings.HasPrefix(argument, "-") && argument != "--" {
			return cliOptions{}, fmt.Errorf("unknown flag '%s'\nUse -h or --help for usage information", argument)
		}
		done, err = handleArgument(&options, args, index)
		if err != nil {
			return cliOptions{}, err
		}
		if done {
			return options, nil
		}
	}
	return options, nil
}

func parseSharedOption(program string, args []string, index *int, options *cliOptions) (done, handled bool, err error) {
	flagName, inlineValue, hasInlineValue := splitOptionArgument(args[*index])
	switch flagName {
	case "-h", "--help":
		if hasInlineValue {
			return false, true, unexpectedOptionValueError(flagName)
		}
		options.action = actionHelp
		return true, true, nil
	case "-v", "--verbose":
		if hasInlineValue {
			return false, true, unexpectedOptionValueError(flagName)
		}
		options.verbose = true
	case "--no-prompt":
		if hasInlineValue {
			return false, true, unexpectedOptionValueError(flagName)
		}
		options.noPrompt = true
	case "--no-cache":
		if hasInlineValue {
			return false, true, unexpectedOptionValueError(flagName)
		}
		options.noCache = true
	case "-e", "--env":
		if hasInlineValue {
			return false, true, unexpectedOptionValueError(flagName)
		}
		options.useEnv = true
	case "--show-credentials":
		if hasInlineValue {
			return false, true, unexpectedOptionValueError(flagName)
		}
		options.showCredentials = true
	case "--qr":
		if hasInlineValue {
			return false, true, unexpectedOptionValueError(flagName)
		}
		options.deviceQR = true
	case "-f", "--format":
		formatValue, ok := optionValue(args, index, inlineValue, hasInlineValue, true)
		if !ok || formatValue == "" {
			return false, true, fmt.Errorf("format flag requires a value\nUsage: %s -f posix|fish|dotenv|json [-p PROFILE]", program)
		}
		exportFormat, parseErr := ui.ParseExportFormat(formatValue)
		if parseErr != nil {
			return false, true, parseErr
		}
		options.exportFormat = exportFormat
	case "-c", "--config":
		if options.configFile != "" {
			return false, true, fmt.Errorf("config flag specified more than once\nUse -h or --help for usage information")
		}
		configFile, ok := optionValue(args, index, inlineValue, hasInlineValue, true)
		if !ok {
			return false, true, fmt.Errorf("config flag requires a value\nUsage: %s -c FILE [-p PROFILE]", program)
		}
		if configFile == "" {
			return false, true, fmt.Errorf("config file path cannot be empty")
		}
		options.configFile = configFile
	case "-p", "--profile":
		if options.profileName != "" {
			return false, true, fmt.Errorf("profile flag specified more than once\nUse -h or --help for usage information")
		}
		profileName, ok := optionValue(args, index, inlineValue, hasInlineValue, true)
		if !ok {
			return false, true, fmt.Errorf("profile flag requires a value\nUsage: %s -p PROFILE", program)
		}
		if profileName == "" {
			return false, true, fmt.Errorf("profile name cannot be empty")
		}
		options.profileName = profileName
	case "-d", "--duration":
		durationValue, ok := optionValue(args, index, inlineValue, hasInlineValue, false)
		if !ok || durationValue == "" {
			return false, true, fmt.Errorf("duration flag requires a value\nUsage: %s -d 1h [-p PROFILE]", program)
		}
		sessionDuration, parseErr := duration.Parse(durationValue)
		if parseErr != nil {
			return false, true, fmt.Errorf("invalid duration '%s': %v\nValid formats: '3600' (seconds), '60m' (minutes), '1h' (hours)", durationValue, parseErr)
		}
		if validationErr := duration.Validate(sessionDuration); validationErr != nil {
			return false, true, validationErr
		}
		options.sessionDuration = sessionDuration
		options.sessionDurationSet = true
	case "-s", "--session":
		sessionName, ok := optionValue(args, index, inlineValue, hasInlineValue, false)
		if !ok {
			return false, true, fmt.Errorf("session name flag requires a value\nUsage: %s -s my-session [-p PROFILE]", program)
		}
		if validationErr := sts.ValidateSessionName(sessionName); validationErr != nil {
			return false, true, fmt.Errorf("invalid session name '%s': %v", sessionName, validationErr)
		}
		options.sessionName = sessionName
	default:
		return false, false, nil
	}
	return false, true, nil
}

func splitOptionArgument(argument string) (flagName, inlineValue string, hasInlineValue bool) {
	if !strings.HasPrefix(argument, "-") || argument == "--" {
		return argument, "", false
	}
	return strings.Cut(argument, "=")
}

func optionValue(args []string, index *int, inlineValue string, hasInlineValue, rejectFlagPrefix bool) (string, bool) {
	if hasInlineValue {
		return inlineValue, true
	}
	if *index+1 >= len(args) {
		return "", false
	}
	if rejectFlagPrefix && strings.HasPrefix(args[*index+1], "-") {
		return "", false
	}
	(*index)++
	return args[*index], true
}

func unexpectedOptionValueError(flagName string) error {
	return fmt.Errorf("flag '%s' does not accept a value\nUse -h or --help for usage information", flagName)
}

func validateCommandOptions(options cliOptions) error {
	if err := validateConfigurationSource(options); err != nil {
		return err
	}
	return validateScopedOptions(options)
}

func validateConfigurationSource(options cliOptions) error {
	if options.useEnv && options.profileName != "" {
		return fmt.Errorf("--env and --profile cannot be used together")
	}
	if options.useEnv && options.configFile != "" {
		return fmt.Errorf("--env and --config cannot be used together")
	}
	return nil
}

func validateScopedOptions(options cliOptions) error {
	if options.showCredentials && options.action != actionRun {
		return fmt.Errorf("--show-credentials can only be used with the default export action")
	}
	if options.exportFormat != "" && options.action != actionRun {
		return fmt.Errorf("--format can only be used with the default export action")
	}
	if options.noPrompt && options.action != actionShell {
		return fmt.Errorf("--no-prompt can only be used with the shell command")
	}
	return nil
}

func parseCacheArguments(program string, args []string) (cliOptions, error) {
	options := newCLIOptions(actionRun)
	if len(args) == 0 {
		return cliOptions{}, fmt.Errorf("cache requires 'status' or 'clear'\nUsage: %s cache <status|clear>", program)
	}
	switch args[0] {
	case "-h", "--help":
		if len(args) == 1 {
			options.action = actionHelp
			return options, nil
		}
		return cliOptions{}, fmt.Errorf("unexpected cache argument '%s'\nUsage: %s cache <status|clear>", args[1], program)
	case "status":
		if len(args) == 1 {
			options.action = actionCacheStatus
			return options, nil
		}
		if len(args) == 2 && (args[1] == "-h" || args[1] == "--help") {
			options.action = actionHelp
			return options, nil
		}
		return cliOptions{}, fmt.Errorf("unexpected cache argument '%s'\nUsage: %s cache status", args[1], program)
	case "clear":
		return parseCacheClearArguments(program, args[1:])
	default:
		return cliOptions{}, fmt.Errorf("unknown cache command '%s'\nUsage: %s cache <status|clear>", args[0], program)
	}
}

func parseCacheClearArguments(program string, args []string) (cliOptions, error) {
	options := newCLIOptions(actionCacheClear)
	for index := 0; index < len(args); index++ {
		flagName, inlineValue, hasInlineValue := splitOptionArgument(args[index])
		switch flagName {
		case "-h", "--help":
			if hasInlineValue {
				return cliOptions{}, unexpectedOptionValueError(flagName)
			}
			options.action = actionHelp
			return options, nil
		case "-p", "--profile":
			if options.profileName != "" {
				return cliOptions{}, fmt.Errorf("profile flag specified more than once\nUsage: %s cache clear [-p PROFILE]", program)
			}
			profileName, ok := optionValue(args, &index, inlineValue, hasInlineValue, true)
			if !ok {
				return cliOptions{}, fmt.Errorf("profile flag requires a value\nUsage: %s cache clear [-p PROFILE]", program)
			}
			if profileName == "" {
				return cliOptions{}, fmt.Errorf("profile name cannot be empty")
			}
			options.profileName = profileName
		default:
			return cliOptions{}, fmt.Errorf("unexpected cache argument '%s'\nUsage: %s cache clear", args[index], program)
		}
	}
	return options, nil
}

func parseDoctorArguments(program string, args []string) (cliOptions, error) {
	options := newCLIOptions(actionDoctor)
	for index := 0; index < len(args); index++ {
		flagName, inlineValue, hasInlineValue := splitOptionArgument(args[index])
		switch flagName {
		case "-h", "--help":
			if hasInlineValue {
				return cliOptions{}, unexpectedOptionValueError(flagName)
			}
			options.action = actionHelp
			return options, nil
		case "-v", "--verbose":
			if hasInlineValue {
				return cliOptions{}, unexpectedOptionValueError(flagName)
			}
			options.verbose = true
		case "-e", "--env":
			if hasInlineValue {
				return cliOptions{}, unexpectedOptionValueError(flagName)
			}
			options.useEnv = true
		case "-c", "--config":
			if options.configFile != "" {
				return cliOptions{}, fmt.Errorf("config flag specified more than once\nUsage: %s doctor [-p PROFILE | --env] [-c FILE]", program)
			}
			configFile, ok := optionValue(args, &index, inlineValue, hasInlineValue, true)
			if !ok {
				return cliOptions{}, fmt.Errorf("config flag requires a value\nUsage: %s doctor [-p PROFILE | --env] [-c FILE]", program)
			}
			if configFile == "" {
				return cliOptions{}, fmt.Errorf("config file path cannot be empty")
			}
			options.configFile = configFile
		case "-p", "--profile":
			if options.profileName != "" {
				return cliOptions{}, fmt.Errorf("profile flag specified more than once\nUsage: %s doctor [-p PROFILE | --env] [-c FILE]", program)
			}
			profileName, ok := optionValue(args, &index, inlineValue, hasInlineValue, true)
			if !ok {
				return cliOptions{}, fmt.Errorf("profile flag requires a value\nUsage: %s doctor [-p PROFILE | --env] [-c FILE]", program)
			}
			if profileName == "" {
				return cliOptions{}, fmt.Errorf("profile name cannot be empty")
			}
			options.profileName = profileName
		default:
			return cliOptions{}, fmt.Errorf("unexpected doctor argument '%s'\nUsage: %s doctor [-p PROFILE | --env] [-c FILE]", args[index], program)
		}
	}
	if err := validateConfigurationSource(options); err != nil {
		return cliOptions{}, err
	}
	return options, nil
}

func parseStatusArguments(program string, args []string) (cliOptions, error) {
	if len(args) == 0 {
		return newCLIOptions(actionStatus), nil
	}
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help") {
		return newCLIOptions(actionHelp), nil
	}
	return cliOptions{}, fmt.Errorf("unexpected status argument '%s'\nUsage: %s status", args[0], program)
}

func parseCompletionArguments(program string, args []string) (cliOptions, error) {
	if len(args) == 0 {
		return cliOptions{}, fmt.Errorf("completion requires a shell name\nUsage: %s completion <bash|zsh|fish>", program)
	}
	if args[0] == "-h" || args[0] == "--help" {
		if len(args) == 1 {
			return newCLIOptions(actionHelp), nil
		}
		return cliOptions{}, fmt.Errorf("unexpected completion argument '%s'\nUsage: %s completion <bash|zsh|fish>", args[1], program)
	}
	shell, err := parseCompletionShell(args[0])
	if err != nil {
		return cliOptions{}, fmt.Errorf("%w\nUsage: %s completion <bash|zsh|fish>", err, program)
	}
	if len(args) == 2 && (args[1] == "-h" || args[1] == "--help") {
		return newCLIOptions(actionHelp), nil
	}
	if len(args) > 1 {
		return cliOptions{}, fmt.Errorf("unexpected completion argument '%s'\nUsage: %s completion <bash|zsh|fish>", args[1], program)
	}
	options := newCLIOptions(actionCompletion)
	options.completionShell = shell
	return options, nil
}

func parseCompleteProfilesArguments(program string, args []string) (cliOptions, error) {
	options := newCLIOptions(actionCompleteProfiles)
	for index := 0; index < len(args); index++ {
		flagName, inlineValue, hasInlineValue := splitOptionArgument(args[index])
		switch flagName {
		case "-c", "--config":
			if options.configFile != "" {
				return cliOptions{}, fmt.Errorf("config flag specified more than once\nUsage: %s __complete-profiles [-c FILE]", program)
			}
			configFile, ok := optionValue(args, &index, inlineValue, hasInlineValue, true)
			if !ok {
				return cliOptions{}, fmt.Errorf("config flag requires a value\nUsage: %s __complete-profiles [-c FILE]", program)
			}
			if configFile == "" {
				return cliOptions{}, fmt.Errorf("config file path cannot be empty")
			}
			options.configFile = configFile
		default:
			return cliOptions{}, fmt.Errorf("unexpected __complete-profiles argument '%s'", args[index])
		}
	}
	return options, nil
}

func newCLIOptions(action cliAction) cliOptions {
	return cliOptions{action: action, sessionDuration: time.Hour}
}

func execCommandRequiredError(program string) error {
	return fmt.Errorf("exec requires a command after '--'\nUsage: %s exec [OPTIONS] -- COMMAND [ARG...]", program)
}
