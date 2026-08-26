package inspect

import (
	"encoding/json"
	"testing"
)

func TestStringList_unmarshal(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		in      string
		want    StringList
		wantErr bool
	}{
		{name: "array", in: `["sh","-c"]`, want: StringList{"sh", "-c"}},
		{name: "string", in: `"nginx"`, want: StringList{"nginx"}},
		{name: "null", in: `null`, want: nil},
		{name: "empty array", in: `[]`, want: StringList{}},
		{name: "number", in: `1`, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var got StringList
			err := json.Unmarshal([]byte(tt.in), &got)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != len(tt.want) {
				t.Fatalf("got %#v want %#v", got, tt.want)
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Fatalf("got %#v want %#v", got, tt.want)
				}
			}
		})
	}
}

func TestParse_stringEntrypointAndPlatform(t *testing.T) {
	t.Parallel()
	in := `{
		"Name": "/web",
		"AppArmorProfile": "custom",
		"ImageManifestDescriptor": {"platform": {"architecture": "amd64", "os": "linux"}},
		"Config": {"Image": "nginx", "Entrypoint": "/docker-entrypoint.sh", "Cmd": "nginx"},
		"NetworkSettings": {
			"Ports": {"80/tcp": [{"HostIp": "0.0.0.0", "HostPort": "8080"}]}
		}
	}`
	cs, err := Parse([]byte(in))
	if err != nil {
		t.Fatal(err)
	}
	if got := []string(cs[0].Config.Entrypoint); len(got) != 1 || got[0] != "/docker-entrypoint.sh" {
		t.Fatalf("entrypoint=%v", cs[0].Config.Entrypoint)
	}
	if got := []string(cs[0].Config.Cmd); len(got) != 1 || got[0] != "nginx" {
		t.Fatalf("cmd=%v", cs[0].Config.Cmd)
	}
	if cs[0].ImageManifestDescriptor.Platform.Architecture != "amd64" {
		t.Fatalf("platform=%+v", cs[0].ImageManifestDescriptor.Platform)
	}
	if cs[0].NetworkSettings.Ports["80/tcp"][0].HostPort != "8080" {
		t.Fatalf("ports=%v", cs[0].NetworkSettings.Ports)
	}
	if cs[0].AppArmorProfile != "custom" {
		t.Fatalf("apparmor=%q", cs[0].AppArmorProfile)
	}
}
