package logging

import (
	"io"
	"strings"

	"github.com/spf13/pflag"
)

// filterEarlyLoggingArgs filters args to only include logging-related flags.
// This avoids pflag stopping early when it encounters unknown flags (which is
// expected before we register all cobra subcommands).
func filterEarlyLoggingArgs(args []string) []string {
	allowedKV := map[string]struct{}{
		"--log-level":  {},
		"--log-file":   {},
		"--log-format": {},
		"--log-config": {},
		"--log-area":   {},
	}
	allowedBool := map[string]struct{}{
		"--with-caller":      {},
		"--log-to-stdout":    {},
		"--strict-log-areas": {},
	}

	out := make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		a := args[i]

		// Handle --flag=value form
		if strings.HasPrefix(a, "--") && strings.Contains(a, "=") {
			name := a[:strings.Index(a, "=")]
			if _, ok := allowedKV[name]; ok {
				out = append(out, a)
				continue
			}
			if _, ok := allowedBool[name]; ok {
				out = append(out, a)
				continue
			}
			continue
		}

		// Handle bare bool flags
		if _, ok := allowedBool[a]; ok {
			out = append(out, a)
			continue
		}

		// Handle --flag value form
		if _, ok := allowedKV[a]; ok {
			out = append(out, a)
			if i+1 < len(args) {
				out = append(out, args[i+1])
				i++
			}
			continue
		}
	}

	return out
}

// InitEarlyLoggingFromArgs initializes logging from command-line arguments before
// cobra commands are registered. This allows logging configuration (like --log-level)
// to be respected during command discovery/loading.
//
// This function:
// - Filters args to only logging flags (ignores unknown flags)
// - Parses flags using a standalone pflag.FlagSet
// - Initializes the global logger with parsed settings
//
// Defaults match AddLoggingSectionToRootCommand in section.go.
func InitEarlyLoggingFromArgs(args []string, appName string) error {
	// We want to initialize logging before we load/register commands, so that any
	// logging during command discovery respects --log-level etc.
	//
	// We cannot use rootCmd.ParseFlags() here because:
	// - it errors on --help ("pflag: help requested") and
	// - it would fail on unknown flags (all command-specific flags) before we
	//   have registered those commands.
	//
	// So: pre-parse ONLY logging flags from args, ignoring everything else.
	fs := pflag.NewFlagSet("early-logging", pflag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.SetInterspersed(true)

	// Defaults must match glazed/pkg/cmds/logging/section.go:AddLoggingSectionToRootCommand
	logLevel := fs.String("log-level", "info", "Log level (trace, debug, info, warn, error, fatal)")
	logFile := fs.String("log-file", "", "Log file (default: stderr)")
	logFormat := fs.String("log-format", "text", "Log format (json, text)")
	withCaller := fs.Bool("with-caller", false, "Log caller information")
	logToStdout := fs.Bool("log-to-stdout", false, "Log to stdout even when log-file is set")
	logConfig := fs.StringSlice("log-config", []string{}, "Additional logcopter profile/config file; repeatable")
	logArea := fs.StringArray("log-area", []string{}, "Per-area log level override, one area=level (or area:level) per occurrence; repeatable")
	strictAreas := fs.Bool("strict-log-areas", false, "Fail when configured log areas do not match known generated logcopter areas")

	fs.ParseErrorsAllowlist.UnknownFlags = true
	// Always attempt parsing, but never fail early logging init on parsing errors.
	// The critical behavior is: default to info-level logging (quiet), and if we
	// successfully parse --log-level etc, honor them.
	filteredArgs := filterEarlyLoggingArgs(args)
	_ = fs.Parse(filteredArgs)

	settings := DefaultLoggingSettings()
	settings.LogConfigFiles = *logConfig
	merged, err := MergeLoggingSettings(DefaultLoggingSettings(), settings)
	if err != nil {
		return err
	}
	if fs.Changed("log-level") {
		merged.LogLevel = *logLevel
	}
	if fs.Changed("log-file") {
		merged.LogFile = *logFile
	}
	if fs.Changed("log-format") {
		merged.LogFormat = *logFormat
	}
	if fs.Changed("with-caller") {
		merged.WithCaller = *withCaller
	}
	if fs.Changed("log-to-stdout") {
		merged.LogToStdout = *logToStdout
	}
	if fs.Changed("strict-log-areas") {
		merged.StrictAreas = *strictAreas
	}
	if fs.Changed("log-area") {
		areas, err := ParseAreaOverrides(*logArea)
		if err != nil {
			return err
		}
		merged.LogAreas = mergeStringMaps(merged.LogAreas, areas)
	}
	return initLoggerFromMergedSettings(merged)
}
