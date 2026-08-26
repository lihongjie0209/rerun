package cli

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/lihongjie0209/rerun/internal/inspect"
	"github.com/lihongjie0209/rerun/internal/run"
)

const usage = `rerun reconstructs a docker run command from docker inspect output.

Usage:
  rerun [flags] [container ...]
  rerun [flags] [inspect.json ...]
  docker inspect <container> | rerun
  docker ps -aq | rerun

Flags:
  -pretty       print one option per line
  -omit-name    omit --name
  -version      print version
`

// Exit codes.
const (
	ExitOK       = 0
	ExitError    = 1
	ExitUsage    = 2
	ExitNotFound = 127
)

// Run is the CLI entrypoint. args[0] is the program name.
func Run(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer, version string) int {
	fs := flag.NewFlagSet(args[0], flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() { fmt.Fprint(stderr, usage) }

	pretty := fs.Bool("pretty", false, "print one option per line")
	omitName := fs.Bool("omit-name", false, "omit --name")
	showVersion := fs.Bool("version", false, "print version")
	if err := fs.Parse(args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return ExitOK
		}
		return ExitUsage
	}

	if *showVersion {
		fmt.Fprintln(stdout, version)
		return ExitOK
	}

	opt := run.Options{Pretty: *pretty, OmitName: *omitName}
	if stdin == nil {
		stdin = bytes.NewReader(nil)
	}
	inputs := fs.Args()
	if len(inputs) == 0 {
		data, err := io.ReadAll(stdin)
		if err != nil {
			fmt.Fprintf(stderr, "rerun: read stdin: %v\n", err)
			return ExitError
		}
		data = bytes.TrimSpace(data)
		if len(data) == 0 {
			fs.Usage()
			return ExitUsage
		}
		return processStdin(ctx, data, opt, stdout, stderr)
	}
	return processArgs(ctx, inputs, opt, stdout, stderr)
}

func processStdin(ctx context.Context, data []byte, opt run.Options, stdout, stderr io.Writer) int {
	if looksLikeJSON(data) {
		return emitJSON(data, opt, stdout, stderr)
	}
	fields := strings.Fields(string(data))
	if len(fields) == 0 {
		return ExitUsage
	}
	return processArgs(ctx, fields, opt, stdout, stderr)
}

func processArgs(ctx context.Context, args []string, opt run.Options, stdout, stderr io.Writer) int {
	var (
		containers []inspect.Container
		ids        []string
	)
	for _, arg := range args {
		switch {
		case looksLikeJSON([]byte(arg)):
			cs, err := inspect.Parse([]byte(arg))
			if err != nil {
				fmt.Fprintf(stderr, "rerun: %v\n", err)
				return ExitError
			}
			containers = append(containers, cs...)
		case fileExists(arg):
			data, err := os.ReadFile(arg)
			if err != nil {
				fmt.Fprintf(stderr, "rerun: read %s: %v\n", arg, err)
				return ExitError
			}
			cs, err := inspect.Parse(data)
			if err != nil {
				fmt.Fprintf(stderr, "rerun: %s: %v\n", arg, err)
				return ExitError
			}
			containers = append(containers, cs...)
		default:
			ids = append(ids, arg)
		}
	}
	if len(ids) > 0 {
		cs, err := inspectFromDocker(ctx, ids)
		if err != nil {
			return writeInspectErr(stdout, stderr, err)
		}
		containers = append(containers, cs...)
	}
	return emit(containers, opt, stdout, stderr)
}

func inspectFromDocker(ctx context.Context, ids []string) ([]inspect.Container, error) {
	fn := dockerInspect
	if fn == nil {
		fn = inspect.DockerInspect
	}
	data, err := fn(ctx, ids)
	if err != nil {
		return nil, err
	}
	return inspect.Parse(data)
}

// dockerInspect is replaced in tests.
var dockerInspect inspect.Inspector = inspect.DockerInspect

func emitJSON(data []byte, opt run.Options, stdout, stderr io.Writer) int {
	cs, err := inspect.Parse(data)
	if err != nil {
		fmt.Fprintf(stderr, "rerun: %v\n", err)
		return ExitError
	}
	return emit(cs, opt, stdout, stderr)
}

func emit(cs []inspect.Container, opt run.Options, stdout, stderr io.Writer) int {
	if len(cs) == 0 {
		fmt.Fprintln(stderr, "rerun: nothing to translate")
		return ExitError
	}
	cmds := run.Commands(cs, opt)
	for i, cmd := range cmds {
		if i > 0 {
			fmt.Fprintln(stdout)
		}
		fmt.Fprintln(stdout, cmd)
	}
	return ExitOK
}

func looksLikeJSON(data []byte) bool {
	data = bytes.TrimSpace(data)
	return len(data) > 0 && (data[0] == '{' || data[0] == '[')
}

func fileExists(path string) bool {
	if path == "" {
		return false
	}
	st, err := os.Stat(path)
	return err == nil && !st.IsDir()
}

func writeInspectErr(stdout, stderr io.Writer, err error) int {
	var ie *inspect.Error
	if errors.As(err, &ie) {
		if ie.Stdout != "" {
			fmt.Fprint(stdout, ie.Stdout)
		}
		if ie.Stderr != "" {
			fmt.Fprint(stderr, ie.Stderr)
		} else {
			fmt.Fprintf(stderr, "rerun: %v\n", err)
		}
		if ie.Code != 0 {
			return ie.Code
		}
		return ExitError
	}
	fmt.Fprintf(stderr, "rerun: %v\n", err)
	return dockerExit(err)
}

func dockerExit(err error) int {
	msg := strings.ToLower(err.Error())
	if strings.Contains(msg, "no such object") || strings.Contains(msg, "no such container") {
		return ExitNotFound
	}
	return ExitError
}
