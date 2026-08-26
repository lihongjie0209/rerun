package inspect

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDockerInspect_errorStatus(t *testing.T) {
	dir := t.TempDir()
	script := "#!/bin/sh\necho 'Preparing to error out'\necho\necho 'An error has occurred' >&2\necho >&2\nexit 127\n"
	if err := os.WriteFile(filepath.Join(dir, "docker"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)

	_, err := DockerInspect(context.Background(), []string{"error"})
	if err == nil {
		t.Fatal("expected error")
	}
	var ie *Error
	if !errors.As(err, &ie) {
		t.Fatalf("got %T %v", err, err)
	}
	if ie.Code != 127 {
		t.Fatalf("code=%d", ie.Code)
	}
	if !strings.Contains(ie.Stdout, "Preparing to error out") {
		t.Fatalf("stdout=%q", ie.Stdout)
	}
	if !strings.Contains(ie.Stderr, "An error has occurred") {
		t.Fatalf("stderr=%q", ie.Stderr)
	}
}

func TestDockerInspect_notFound(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	_, err := DockerInspect(context.Background(), []string{"x"})
	if err == nil {
		t.Fatal("expected error")
	}
	var ie *Error
	if !errors.As(err, &ie) {
		t.Fatalf("got %T %v", err, err)
	}
	if ie.Code != 1 {
		t.Fatalf("code=%d", ie.Code)
	}
	if !strings.Contains(strings.ToLower(err.Error()), "not found") {
		t.Fatalf("err=%v", err)
	}
}

func TestDockerInspect_noIDs(t *testing.T) {
	t.Parallel()
	_, err := DockerInspect(context.Background(), nil)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestError_errorAndUnwrap(t *testing.T) {
	t.Parallel()
	inner := errors.New("boom")
	err := &Error{Err: inner, Stderr: "from docker\n", Code: 2}
	if err.Error() != "from docker\n" {
		t.Fatalf("Error()=%q", err.Error())
	}
	if !errors.Is(err, inner) {
		t.Fatal("unwrap")
	}
	if (*Error)(nil).Error() == "" {
		t.Fatal("nil error string")
	}
}
