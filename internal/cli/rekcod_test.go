package cli

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lihongjie0209/rerun/internal/inspect"
)

// Tests migrated from https://github.com/nexdrew/rekcod/blob/master/test/test-cli.js

func TestRekcod_dockerInspectHappyPath(t *testing.T) {
	useInspectFixture(t, "inspect-one-two.json")
	stdout, stderr, code := runCLI(t, []string{"rerun", "one", "two"}, nil)
	if code != ExitOK {
		t.Fatalf("code=%d stderr=%s", code, stderr)
	}
	assertRekcodFixtureCommands(t, stdout)
}

func TestRekcod_fileNameArg(t *testing.T) {
	t.Parallel()
	stdout, stderr, code := runCLI(t, []string{"rerun", fixturePath(t, "inspect-one-two.json")}, nil)
	if code != ExitOK {
		t.Fatalf("code=%d stderr=%s", code, stderr)
	}
	assertRekcodFixtureCommands(t, stdout)
}

func TestRekcod_pipeJSON(t *testing.T) {
	t.Parallel()
	stdout, stderr, code := runCLI(t, []string{"rerun"}, fixtureBytes(t, "inspect-one-two.json"))
	if code != ExitOK {
		t.Fatalf("code=%d stderr=%s", code, stderr)
	}
	assertRekcodFixtureCommands(t, stdout)
}

func TestRekcod_pipeFileName(t *testing.T) {
	t.Parallel()
	path := fixturePath(t, "inspect-one-two.json")
	stdout, stderr, code := runCLI(t, []string{"rerun"}, []byte(path+"\n"))
	if code != ExitOK {
		t.Fatalf("code=%d stderr=%s", code, stderr)
	}
	assertRekcodFixtureCommands(t, stdout)
}

func TestRekcod_pipeContainerIDs(t *testing.T) {
	useInspectFixture(t, "inspect-one-two.json")
	stdout, stderr, code := runCLI(t, []string{"rerun"}, []byte("one two\n"))
	if code != ExitOK {
		t.Fatalf("code=%d stderr=%s", code, stderr)
	}
	assertRekcodFixtureCommands(t, stdout)
}

func TestRekcod_invalidJSONFromInspect(t *testing.T) {
	useInspectFixture(t, "inspect-invalid.json")
	_, stderr, code := runCLI(t, []string{"rerun", "invalid"}, nil)
	if code != ExitError {
		t.Fatalf("code=%d stderr=%s", code, stderr)
	}
	if !strings.Contains(stderr, "json") && !strings.Contains(stderr, "inspect") {
		t.Fatalf("stderr=%s", stderr)
	}
}

func TestRekcod_invalidJSONFile(t *testing.T) {
	t.Parallel()
	_, stderr, code := runCLI(t, []string{"rerun", fixturePath(t, "inspect-invalid.json")}, nil)
	if code != ExitError {
		t.Fatalf("code=%d stderr=%s", code, stderr)
	}
}

func TestRekcod_emptyArrayFromInspect(t *testing.T) {
	useInspectFixture(t, "inspect-empty.json")
	_, stderr, code := runCLI(t, []string{"rerun", "empty"}, nil)
	if code != ExitError {
		t.Fatalf("code=%d", code)
	}
	if !strings.Contains(stderr, "nothing to translate") {
		t.Fatalf("stderr=%s", stderr)
	}
}

func TestRekcod_dockerInspectError(t *testing.T) {
	orig := dockerInspect
	t.Cleanup(func() { dockerInspect = orig })
	dockerInspect = func(ctx context.Context, ids []string) ([]byte, error) {
		return nil, &inspect.Error{
			Stdout: "Preparing to error out\n\n",
			Stderr: "An error has occurred\n\n",
			Code:   127,
			Err:    fmt.Errorf("docker inspect failed with code 127"),
		}
	}
	stdout, stderr, code := runCLI(t, []string{"rerun", "error"}, nil)
	if code != 127 {
		t.Fatalf("code=%d", code)
	}
	if stdout != "Preparing to error out\n\n" {
		t.Fatalf("stdout=%q", stdout)
	}
	if stderr != "An error has occurred\n\n" {
		t.Fatalf("stderr=%q", stderr)
	}
}

func TestRekcod_noDocker(t *testing.T) {
	orig := dockerInspect
	t.Cleanup(func() { dockerInspect = orig })
	dockerInspect = func(ctx context.Context, ids []string) ([]byte, error) {
		return nil, &inspect.Error{
			Err:  fmt.Errorf(`exec: "docker": executable file not found in $PATH`),
			Code: 1,
		}
	}
	_, stderr, code := runCLI(t, []string{"rerun", "dne"}, nil)
	if code != ExitError {
		t.Fatalf("code=%d", code)
	}
	if !strings.Contains(stderr, "not found") {
		t.Fatalf("stderr=%s", stderr)
	}
}

func runCLI(t *testing.T, args []string, stdin []byte) (string, string, int) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	var in *bytes.Reader
	if stdin != nil {
		in = bytes.NewReader(stdin)
	}
	code := Run(context.Background(), args, in, &stdout, &stderr, "test")
	return stdout.String(), stderr.String(), code
}

func useInspectFixture(t *testing.T, name string) {
	t.Helper()
	data := fixtureBytes(t, name)
	orig := dockerInspect
	t.Cleanup(func() { dockerInspect = orig })
	dockerInspect = func(ctx context.Context, ids []string) ([]byte, error) {
		return data, nil
	}
}

func fixturePath(t *testing.T, name string) string {
	t.Helper()
	p, err := filepath.Abs(filepath.Join("..", "..", "testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func fixtureBytes(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(fixturePath(t, name))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func assertRekcodFixtureCommands(t *testing.T, out string) {
	t.Helper()
	if strings.Count(out, "docker run") != 2 {
		t.Fatalf("want 2 commands, got:\n%s", out)
	}
	want := []string{
		"--name project_service_1",
		"-v /var/lib/replicated:/var/lib/replicated",
		"-v /proc:/host/proc:ro",
		"-p 4700:4700/tcp",
		"-p 4702:4702/tcp",
		"--link project_postgres_1:postgres",
		"--link project_rrservice_1:project_rrservice_1",
		"-P",
		"--network host",
		"--uts host",
		"--restart on-failure:5",
		"--add-host xyz:1.2.3.4",
		"--add-host abc:5.6.7.8",
		"--pid container:9ca8ac5c5b829c5c0a65a290b7c4eb74e9ba36f69344ee11392841fd41d5e3de",
		"--security-opt 'label=level:s0:c100,c200'",
		"--expose 4700/tcp",
		"--expose 4702/tcp",
		"-e DB_USER=postgres",
		"-e 'no_proxy=*.local, 169.254/16'",
		"-e 'special_char_env_var1=abc(!)123'",
		`-e 'special_char_env_var2=abc('"'"')123'`,
		"-e 'special_char_env_var3=abc()123'",
		"-d",
		"--entrypoint tini",
		"project_service",
		"--name hello",
		"--privileged",
		"--runtime nvidia",
		"--volumes-from admiring_brown",
		"--volumes-from silly_jang",
		"--group-add audio",
		"--group-add nogroup",
		"--group-add 777",
		"--domainname rekcod.xyz",
		"-a stdout",
		"-a stderr",
		"-t",
		"-i",
		"hello-world",
		`'(a -a) && (b -b)'`,
	}
	for _, w := range want {
		if !strings.Contains(out, w) {
			t.Fatalf("missing %q in:\n%s", w, out)
		}
	}
}
