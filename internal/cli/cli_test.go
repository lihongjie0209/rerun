package cli

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRun_fileArg(t *testing.T) {
	t.Parallel()
	var stdout, stderr bytes.Buffer
	code := Run(
		context.Background(),
		[]string{"rerun", filepath.Join("..", "..", "testdata", "inspect-one-two.json")},
		bytes.NewReader(nil),
		&stdout,
		&stderr,
		"test",
	)
	if code != ExitOK {
		t.Fatalf("code=%d stderr=%s", code, stderr.String())
	}
	out := stdout.String()
	if !strings.Contains(out, "docker run") {
		t.Fatalf("output: %s", out)
	}
	if strings.Count(out, "docker run") != 2 {
		t.Fatalf("want 2 commands, got: %s", out)
	}
}

func TestRun_emptyArray(t *testing.T) {
	t.Parallel()
	var stdout, stderr bytes.Buffer
	code := Run(
		context.Background(),
		[]string{"rerun", filepath.Join("..", "..", "testdata", "inspect-empty.json")},
		nil,
		&stdout,
		&stderr,
		"test",
	)
	if code != ExitError {
		t.Fatalf("code=%d", code)
	}
	if !strings.Contains(stderr.String(), "nothing to translate") {
		t.Fatalf("stderr=%s", stderr.String())
	}
}

func TestRun_invalidJSON(t *testing.T) {
	t.Parallel()
	var stdout, stderr bytes.Buffer
	code := Run(
		context.Background(),
		[]string{"rerun", filepath.Join("..", "..", "testdata", "inspect-invalid.json")},
		nil,
		&stdout,
		&stderr,
		"test",
	)
	if code != ExitError {
		t.Fatalf("code=%d stderr=%s", code, stderr.String())
	}
}

func TestRun_stdinJSON(t *testing.T) {
	t.Parallel()
	var stdout, stderr bytes.Buffer
	in := bytes.NewBufferString(`[{"Name":"/n","Config":{"Image":"busybox"}}]`)
	code := Run(context.Background(), []string{"rerun"}, in, &stdout, &stderr, "test")
	if code != ExitOK {
		t.Fatalf("code=%d stderr=%s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "--name n") {
		t.Fatalf("out=%s", stdout.String())
	}
}

func TestRun_stdinIDs(t *testing.T) {
	orig := dockerInspect
	t.Cleanup(func() { dockerInspect = orig })
	dockerInspect = func(ctx context.Context, ids []string) ([]byte, error) {
		if strings.Join(ids, " ") == "one two" {
			return []byte(`[{"Name":"/one","Config":{"Image":"a"}},{"Name":"/two","Config":{"Image":"b"}}]`), nil
		}
		return nil, errors.New("no such image")
	}
	var stdout, stderr bytes.Buffer
	code := Run(context.Background(), []string{"rerun"}, bytes.NewBufferString("one two\n"), &stdout, &stderr, "test")
	if code != ExitOK {
		t.Fatalf("code=%d stderr=%s", code, stderr.String())
	}
	if strings.Count(stdout.String(), "docker run") != 2 {
		t.Fatalf("out=%s", stdout.String())
	}
}

func TestRun_dockerError(t *testing.T) {
	orig := dockerInspect
	t.Cleanup(func() { dockerInspect = orig })
	dockerInspect = func(ctx context.Context, ids []string) ([]byte, error) {
		return nil, errors.New("Error: No such object: missing")
	}
	var stdout, stderr bytes.Buffer
	code := Run(context.Background(), []string{"rerun", "missing"}, nil, &stdout, &stderr, "test")
	if code != ExitNotFound {
		t.Fatalf("code=%d", code)
	}
}

func TestRun_versionAndHelp(t *testing.T) {
	t.Parallel()
	var stdout, stderr bytes.Buffer
	code := Run(context.Background(), []string{"rerun", "-version"}, nil, &stdout, &stderr, "1.2.3")
	if code != ExitOK || strings.TrimSpace(stdout.String()) != "1.2.3" {
		t.Fatalf("code=%d out=%q", code, stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = Run(context.Background(), []string{"rerun", "-h"}, nil, &stdout, &stderr, "dev")
	if code != ExitOK {
		t.Fatalf("help code=%d", code)
	}
	if !strings.Contains(stderr.String(), "Usage:") {
		t.Fatalf("help=%s", stderr.String())
	}
}

func TestRun_noArgsEmptyStdin(t *testing.T) {
	t.Parallel()
	var stdout, stderr bytes.Buffer
	code := Run(context.Background(), []string{"rerun"}, bytes.NewReader(nil), &stdout, &stderr, "dev")
	if code != ExitUsage {
		t.Fatalf("code=%d", code)
	}
}

func TestRun_nonJSONFileIsContainer(t *testing.T) {
	dir := t.TempDir()
	name := filepath.Join(dir, "nginx")
	if err := os.WriteFile(name, []byte("not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	orig := dockerInspect
	t.Cleanup(func() { dockerInspect = orig })
	dockerInspect = func(ctx context.Context, ids []string) ([]byte, error) {
		if len(ids) == 1 && ids[0] == name {
			return []byte(`[{"Name":"/from-docker","Config":{"Image":"nginx"}}]`), nil
		}
		return nil, errors.New("no such image")
	}
	var stdout, stderr bytes.Buffer
	code := Run(context.Background(), []string{"rerun", name}, nil, &stdout, &stderr, "test")
	if code != ExitOK {
		t.Fatalf("code=%d stderr=%s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "--name from-docker") {
		t.Fatalf("out=%s", stdout.String())
	}
}

func TestRun_keepDefaults(t *testing.T) {
	orig := dockerInspect
	t.Cleanup(func() { dockerInspect = orig })
	called := 0
	dockerInspect = func(ctx context.Context, ids []string) ([]byte, error) {
		called++
		return nil, errors.New("should not inspect")
	}
	in := bytes.NewBufferString(`{"Name":"/n","Config":{"Image":"busybox","Env":["PATH=/bin"]}}`)
	var stdout, stderr bytes.Buffer
	code := Run(context.Background(), []string{"rerun", "-keep-defaults"}, in, &stdout, &stderr, "test")
	if code != ExitOK {
		t.Fatalf("code=%d stderr=%s", code, stderr.String())
	}
	if called != 0 {
		t.Fatalf("image inspect called %d times", called)
	}
	if !strings.Contains(stdout.String(), "PATH=/bin") {
		t.Fatalf("out=%s", stdout.String())
	}
}

func TestRun_pretty(t *testing.T) {
	t.Parallel()
	var stdout, stderr bytes.Buffer
	in := bytes.NewBufferString(`{"Name":"/n","Config":{"Image":"busybox","Env":["A=1"]}}`)
	code := Run(context.Background(), []string{"rerun", "-pretty"}, in, &stdout, &stderr, "test")
	if code != ExitOK {
		t.Fatalf("code=%d stderr=%s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "\\\n") {
		t.Fatalf("out=%s", stdout.String())
	}
}
