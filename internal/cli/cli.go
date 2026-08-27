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
  -pretty          print one option per line
  -omit-name       omit --name
  -keep-defaults   keep image ENV/LABEL/ENTRYPOINT/CMD/USER/WORKDIR/HEALTHCHECK
  -version         print version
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
	if len(args) == 0 {
		args = []string{"rerun"}
	}
	fs := flag.NewFlagSet(args[0], flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() { fmt.Fprint(stderr, usage) }

	pretty := fs.Bool("pretty", false, "print one option per line")
	omitName := fs.Bool("omit-name", false, "omit --name")
	keepDefaults := fs.Bool("keep-defaults", false, "keep image default env, labels, and command")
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

	opt := run.Options{Pretty: *pretty, OmitName: *omitName, KeepDefaults: *keepDefaults}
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
		return emitJSON(ctx, data, opt, stdout, stderr)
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
		default:
			isFile, data, err := readInspectFile(arg)
			if err != nil {
				fmt.Fprintf(stderr, "rerun: read %s: %v\n", arg, err)
				return ExitError
			}
			if isFile {
				cs, err := inspect.Parse(data)
				if err != nil {
					fmt.Fprintf(stderr, "rerun: %s: %v\n", arg, err)
					return ExitError
				}
				containers = append(containers, cs...)
				continue
			}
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
	return emit(ctx, containers, opt, stdout, stderr)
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

func emitJSON(ctx context.Context, data []byte, opt run.Options, stdout, stderr io.Writer) int {
	cs, err := inspect.Parse(data)
	if err != nil {
		fmt.Fprintf(stderr, "rerun: %v\n", err)
		return ExitError
	}
	return emit(ctx, cs, opt, stdout, stderr)
}

func emit(ctx context.Context, cs []inspect.Container, opt run.Options, stdout, stderr io.Writer) int {
	if len(cs) == 0 {
		fmt.Fprintln(stderr, "rerun: nothing to translate")
		return ExitError
	}
	images := map[string]*inspect.Image{}
	if !opt.KeepDefaults {
		images = loadImages(ctx, cs)
	}
	first := true
	for _, c := range cs {
		o := opt
		o.Image = lookupImage(images, c)
		lines := run.Lines(c, o)
		if !first {
			fmt.Fprintln(stdout)
		}
		first = false
		for _, line := range lines {
			fmt.Fprintln(stdout, line)
		}
	}
	return ExitOK
}

func loadImages(ctx context.Context, cs []inspect.Container) map[string]*inspect.Image {
	refs := uniqueImageRefs(cs)
	if len(refs) == 0 {
		return nil
	}
	fn := dockerInspect
	if fn == nil {
		fn = inspect.DockerInspect
	}
	data, err := fn(ctx, refs)
	if err != nil {
		return nil
	}
	imgs, err := inspect.ParseImages(data)
	if err != nil {
		return nil
	}
	return indexImages(imgs)
}

func uniqueImageRefs(cs []inspect.Container) []string {
	seen := make(map[string]struct{})
	refs := make([]string, 0, len(cs))
	for _, c := range cs {
		ref := c.Image
		if ref == "" {
			ref = c.Config.Image
		}
		if ref == "" {
			continue
		}
		if _, ok := seen[ref]; ok {
			continue
		}
		seen[ref] = struct{}{}
		refs = append(refs, ref)
	}
	return refs
}

func indexImages(imgs []inspect.Image) map[string]*inspect.Image {
	out := make(map[string]*inspect.Image, len(imgs)*3)
	for i := range imgs {
		img := &imgs[i]
		if img.ID != "" {
			out[img.ID] = img
			id := strings.TrimPrefix(img.ID, "sha256:")
			out[id] = img
			if len(id) > 12 {
				out[id[:12]] = img
			}
		}
		for _, tag := range img.RepoTags {
			if tag != "" && tag != "<none>:<none>" {
				out[tag] = img
			}
		}
	}
	return out
}

func lookupImage(images map[string]*inspect.Image, c inspect.Container) *inspect.Image {
	if len(images) == 0 {
		return nil
	}
	for _, ref := range []string{c.Config.Image, c.Image} {
		if ref == "" {
			continue
		}
		if img, ok := images[ref]; ok {
			return img
		}
		if strings.HasPrefix(ref, "sha256:") {
			if img, ok := images[strings.TrimPrefix(ref, "sha256:")]; ok {
				return img
			}
		}
	}
	return nil
}

func looksLikeJSON(data []byte) bool {
	data = bytes.TrimSpace(data)
	return len(data) > 0 && (data[0] == '{' || data[0] == '[')
}

func readInspectFile(path string) (bool, []byte, error) {
	if path == "" {
		return false, nil, nil
	}
	st, err := os.Stat(path)
	if err != nil || st.IsDir() {
		return false, nil, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return true, nil, err
	}
	if looksLikeJSON(data) || strings.HasSuffix(strings.ToLower(path), ".json") {
		return true, data, nil
	}
	return false, nil, nil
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
