package inspect

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParse_arrayAndObject(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		input   string
		want    int
		wantErr bool
	}{
		{name: "empty array", input: "[]", want: 0},
		{name: "single object", input: `{"Name":"/web","Config":{"Image":"nginx"}}`, want: 1},
		{name: "array of one", input: `[{"Name":"/web"}]`, want: 1},
		{name: "empty", input: "  ", wantErr: true},
		{name: "invalid", input: "not json", wantErr: true},
		{name: "number", input: "1", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := Parse([]byte(tt.input))
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != tt.want {
				t.Fatalf("len=%d, want %d", len(got), tt.want)
			}
		})
	}
}

func TestParse_modernHostConfig(t *testing.T) {
	t.Parallel()
	const input = `{
		"Name": "/web",
		"HostConfig": {
			"CapAdd": ["CAP_CHOWN"],
			"CapDrop": ["CAP_MKNOD"],
			"IpcMode": "private",
			"CgroupnsMode": "private",
			"NanoCpus": 500000000,
			"Memory": 33554432,
			"Init": true,
			"PortBindings": {
				"80/tcp": [{"HostIp": "127.0.0.1", "HostPort": ""}]
			}
		},
		"Config": {"Image": "nginx:alpine"}
	}`
	cs, err := Parse([]byte(input))
	if err != nil {
		t.Fatal(err)
	}
	hc := cs[0].HostConfig
	if hc.CapAdd[0] != "CAP_CHOWN" {
		t.Fatalf("CapAdd=%v", hc.CapAdd)
	}
	if hc.IpcMode != "private" {
		t.Fatalf("IpcMode=%q", hc.IpcMode)
	}
	if hc.NanoCPUs != 500_000_000 {
		t.Fatalf("NanoCPUs=%d", hc.NanoCPUs)
	}
	if hc.Init == nil || !*hc.Init {
		t.Fatal("Init")
	}
	pb := hc.PortBindings["80/tcp"]
	if len(pb) != 1 || pb[0].HostIP != "127.0.0.1" || pb[0].HostPort != "" {
		t.Fatalf("PortBindings=%v", pb)
	}
}

func TestParse_invalidFixture(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile(filepath.Join("..", "..", "testdata", "inspect-invalid.json"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Parse(data); err == nil {
		t.Fatal("expected error")
	}
}

func TestParse_emptyFixture(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile(filepath.Join("..", "..", "testdata", "inspect-empty.json"))
	if err != nil {
		t.Fatal(err)
	}
	cs, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(cs) != 0 {
		t.Fatalf("len=%d", len(cs))
	}
}

func TestParse_rekcodFixture(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile(filepath.Join("..", "..", "testdata", "inspect-one-two.json"))
	if err != nil {
		t.Fatal(err)
	}
	cs, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(cs) != 2 {
		t.Fatalf("len=%d, want 2", len(cs))
	}
	if cs[0].Name != "/project_service_1" {
		t.Fatalf("name=%q", cs[0].Name)
	}
	if cs[1].Name != "/hello" {
		t.Fatalf("name=%q", cs[1].Name)
	}
	if cs[0].HostConfig.RestartPolicy.MaximumRetryCount != 5 {
		t.Fatalf("retry=%d", cs[0].HostConfig.RestartPolicy.MaximumRetryCount)
	}
}
