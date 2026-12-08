// Package cli provides boilerplate combining [Kong] CLI argument parsing with
// [zerolog] logging.
//
// [Kong]: https://github.com/alecthomas/kong
// [zerolog]: https://gitlab.com/tozd/go/zerolog
package cli

import (
	"fmt"
	"os"

	"github.com/alecthomas/kong"
	"github.com/rs/zerolog/log"
	"gitlab.com/tozd/go/errors"
	"gitlab.com/tozd/go/zerolog"
)

// These variables should be set during build time using "-X" ldflags.
// They are then combined into a version string and provided as [Kong] variable
// with name "version". The variable is then used by kong.VersionFlag
// to show program's version. For example, to have "-v" CLI flag show program's
// version, your Kong config struct could be:
//
//	type App struct {
//		Version kong.VersionFlag `short:"V" help:"Show program's version and exit." yaml:"-"`
//	}
//
// [Kong]: https://github.com/alecthomas/kong
//
//nolint:gochecknoglobals
var (
	Version        = ""
	BuildTimestamp = ""
	Revision       = ""
)

// Exit code 2 is not used here because Go exits with it when the program panics.
const (
	errorExitCode = 1
	// Kong uses 80 for usage errors, from semantic exit codes at https://github.com/square/exit.
	initializationErrorExitCode = 80
)

type fmtError struct {
	Err error
}

func (e *fmtError) Error() string {
	return fmt.Sprintf("% -+#.1v", errors.Formatter{Error: e.Err})
}

func (e *fmtError) Unwrap() error {
	return e.Err
}

// ExitCode implements [kong.ExitCoder] and returns the exit code for initialization errors for every parsing error.
// Without it, Kong would exit with the exit code of the wrapped [kong.ParseError], which is 1 for some of them.
func (e *fmtError) ExitCode() int {
	return initializationErrorExitCode
}

type hasLoggingConfig interface {
	GetLoggingConfig() *zerolog.LoggingConfig
}

// exitCoderError is an error which provides the exit code for the program.
type exitCoderError interface {
	error
	kong.ExitCoder
}

// Run runs the "run" function after [Kong] parses CLI arguments into "config" struct
// and [zerolog] logging is configured and Logger and Logger WithContext fields are set
// in "config" struct.
//
// Kong vars can override zerolog defaults and add additional variables which can then
// be interpolated in Kong struct tags in config struct. Var named "description"
// is used for program's description in usage help, if provided.
//
// Run function should always return and never call os.Exit. If it does not return an error,
// the program exits with code 0. If it returns an error, the program exits with code 1, or
// with the code which the error's ExitCode method returns, when the error or any error it
// wraps implements [kong.ExitCoder]. The error is logged at error level, or at warning level
// when the exit code is 0. The program exits with code 80 for initialization errors (CLI
// argument parsing, Kong, or zerolog configuration failures). The program exits with code
// 2 on panic.
//
// Run function should not do any output to stdout by itself, but should exclusively
// use the logger. Logger then uses stdout for pretty-printed or JSON logging
// (as configured).
// Any unexpected errors go to stderr and are not in any particular format
// nor JSON (e.g., stack traces on panic).
// This combines well with [dinit].
//
// [Kong]: https://github.com/alecthomas/kong
// [zerolog]: https://gitlab.com/tozd/go/zerolog
// [dinit]: https://gitlab.com/tozd/dinit
func Run(config hasLoggingConfig, vars kong.Vars, run func(*Context) errors.E, options ...kong.Option) {
	// Inside this function, panicking should be set to false before all regular returns from it.
	panicking := true

	fullOptions := []kong.Option{ //nolint:prealloc
		kong.Description(vars["description"]),
		kong.UsageOnError(),
		kong.Writers(
			os.Stderr,
			os.Stderr,
		),
		kong.Vars{
			"version":                               fmt.Sprintf("version %s (built on %s, git revision %s)", Version, BuildTimestamp, Revision),
			"defaultLoggingConsoleType":             zerolog.DefaultConsoleType,
			"defaultLoggingConsoleLevel":            zerolog.DefaultConsoleLevel,
			"defaultLoggingFileLevel":               zerolog.DefaultFileLevel,
			"defaultLoggingMainLevel":               zerolog.DefaultMainLevel,
			"defaultLoggingContextLevel":            zerolog.DefaultContextLevel,
			"defaultLoggingContextConditionalLevel": zerolog.DefaultContextConditionalLevel,
			"defaultLoggingContextTriggerLevel":     zerolog.DefaultContextTriggerLevel,
		}.CloneWith(vars),
		zerolog.KongLevelTypeMapper,
		kong.ValueFormatter(DefaultValueFormatter),
	}
	fullOptions = append(fullOptions, options...)

	parser, err := kong.New(config, fullOptions...)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: % -+#.1v", errors.Formatter{Error: err})
		os.Exit(initializationErrorExitCode)
	}

	ctx, err := parser.Parse(os.Args[1:])
	if err != nil {
		// We use FatalIfErrorf here because it displays usage information. But we use
		// fmtError instead of err so that we format the error and add more details
		// through its Error method, which is called inside FatalIfErrorf. Its ExitCode
		// method sets the exit code with which FatalIfErrorf exits.
		parser.FatalIfErrorf(&fmtError{err})
	}

	// Default exit code.
	exitCode := 0
	defer func() {
		if !panicking {
			os.Exit(exitCode)
		}
	}()

	logFile, errE := zerolog.New(config)
	if logFile != nil {
		defer logFile.Close() //nolint:errcheck
	}
	if errE != nil {
		// We do not use Fatalf because it always exits with code 1.
		parser.Errorf("% -+#.1v", errE)
		parser.Exit(initializationErrorExitCode)
	}

	// We access main logger through global zerolog logger here, which was set in New.
	// This way we do not have to know anything about the config structure.
	logger := log.Logger

	errE = run(&Context{Context: ctx, LogFile: logFile})
	if errE != nil {
		exitCode = errorExitCode
		if exitCoder, ok := errors.AsType[exitCoderError](errE); ok {
			exitCode = exitCoder.ExitCode()
		}
		if exitCode == 0 {
			logger.Warn().Err(errE).Send()
		} else {
			logger.Error().Err(errE).Send()
		}
	}

	panicking = false
}

// Context is a wrapper around [kong.Context] that adds support for [errors.E] errors to it.
type Context struct {
	*kong.Context

	// LogFile is the file to which log entries are appended, if file logging is enabled
	// in configuration, and nil otherwise. It is closed after the "run" function returns.
	LogFile *os.File
}

// Run wraps [kong.Context.Run] and returns an [errors.E] error.
func (c *Context) Run(binds ...any) errors.E {
	// We know that err is either nil, a joined error, or a simple error returned from fmt.Errorf.
	err := c.Context.Run(binds...)
	if err == nil {
		return nil
	}
	errs := errors.Unjoin(err)
	if errs == nil {
		// err is a simple error.
		return errors.WithStack(err)
	}
	// We re-join using errors.Join which skips nil errors.
	// err return from kong.Context.Run might have nil errors and we want to get rid of them.
	// See: https://github.com/alecthomas/kong/pull/585
	return errors.Join(errs...)
}
