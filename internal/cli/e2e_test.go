//go:build e2e

package cli_test

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lihongjie0209/rerun/internal/cli"
	"github.com/lihongjie0209/rerun/internal/inspect"
	"github.com/lihongjie0209/rerun/internal/run"
)

func TestE2E_dockerInspectToRun(t *testing.T) {
	if _, err := exec.LookPath("docker"); err != nil {
		t.Skip("docker not available")
	}
	if err := exec.Command("docker", "info").Run(); err != nil {
		t.Skip("docker daemon not available")
	}

	ctx := context.Background()
	name := "rerun-e2e-" + strings.ReplaceAll(t.Name(), "/", "-")
	hostDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(hostDir, "keep"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	_ = exec.CommandContext(ctx, "docker", "rm", "-f", name).Run()
	t.Cleanup(func() {
		_ = exec.Command("docker", "rm", "-f", name).Run()
	})

	image := e2eImage(t)
	create := exec.CommandContext(ctx, "docker", "run", "-d",
		"--name", name,
		"--restart", "on-failure:3",
		"-e", "FOO=bar",
		"-e", "SP=a b",
		"-l", "app=rerun",
		"-l", "tier=test",
		"-p", "127.0.0.1::80/tcp",
		"-v", hostDir+":/data:ro",
		"--tmpfs", "/tmp:rw,noexec,nosuid,size=65536k",
		"--memory", "32m",
		"--memory-swap", "64m",
		"--cpus", "0.5",
		"--cpu-shares", "256",
		"--add-host", "foo.example:1.2.3.4",
		"--security-opt", "no-new-privileges:true",
		"--cap-drop", "MKNOD",
		"--cap-add", "CHOWN",
		"--ulimit", "nofile=1024:2048",
		"--hostname", "rerun-e2e-host",
		"--workdir", "/data",
		"--user", "65534:65534",
		"--stop-signal", "SIGINT",
		"--stop-timeout", "7",
		"--health-cmd", "true",
		"--health-interval", "30s",
		"--health-retries", "2",
		"--health-timeout", "5s",
		"--log-driver", "json-file",
		"--log-opt", "max-size=1m",
		"--read-only",
		"--init",
		"--expose", "99/tcp",
		"--network", "bridge",
		"--entrypoint", "sleep",
		image,
		"3600",
	)
	out, err := create.CombinedOutput()
	if err != nil {
		t.Fatalf("docker run: %v\n%s", err, out)
	}

	raw, err := inspect.DockerInspect(ctx, []string{name})
	if err != nil {
		t.Fatal(err)
	}
	cs, err := inspect.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(cs) != 1 {
		t.Fatalf("len=%d json=%s", len(cs), raw)
	}

	got := run.Command(cs[0], run.Options{})
	t.Log(got)

	want := []string{
		"--name " + name,
		"-d",
		"-e FOO=bar",
		"-e 'SP=a b'",
		"-l app=rerun",
		"-l tier=test",
		"-p 127.0.0.1:",
		":80/tcp",
		"-v " + hostDir + ":/data:ro",
		"--tmpfs",
		"-m 32m",
		"--memory-swap 64m",
		"--cpus 0.5",
		"--cpu-shares 256",
		"--add-host foo.example:1.2.3.4",
		"--security-opt no-new-privileges:true",
		"--cap-drop MKNOD",
		"--cap-add CHOWN",
		"--ulimit nofile=1024:2048",
		"-h rerun-e2e-host",
		"-w /data",
		"-u 65534:65534",
		"--stop-signal SIGINT",
		"--stop-timeout 7",
		"--health-cmd true",
		"--health-interval 30s",
		"--health-retries 2",
		"--health-timeout 5s",
		"--log-opt max-size=1m",
		"--read-only",
		"--init",
		"--expose 99/tcp",
		"--restart on-failure:3",
		"--entrypoint sleep",
		"3600",
	}
	var missing []string
	for _, w := range want {
		if !strings.Contains(got, w) {
			missing = append(missing, w)
		}
	}
	if len(missing) > 0 {
		t.Fatalf("missing %v in:\n%s\ninspect hostconfig snapshot: %s", missing, got, mustJSON(t, cs[0].HostConfig))
	}

	var stdout, stderr bytes.Buffer
	code := cli.Run(ctx, []string{"rerun", name}, nil, &stdout, &stderr, "e2e")
	if code != cli.ExitOK {
		t.Fatalf("cli code=%d stderr=%s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "--name "+name) {
		t.Fatalf("cli out=%s", stdout.String())
	}
}

func e2eImage(t *testing.T) string {
	t.Helper()
	candidates := []string{"nginx:alpine", "busybox:latest", "alpine:latest", "hello-world"}
	out, err := exec.Command("docker", "images", "--format", "{{.Repository}}:{{.Tag}}").Output()
	if err != nil {
		t.Fatalf("docker images: %v", err)
	}
	have := string(out)
	for _, img := range candidates {
		if strings.Contains(have, img) {
			return img
		}
	}
	t.Skip("no local image for e2e (nginx:alpine/busybox/alpine)")
	return ""
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
