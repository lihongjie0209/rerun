package run

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/lihongjie0209/rerun/internal/inspect"
)

func TestCommand_basicNameImage(t *testing.T) {
	t.Parallel()
	got := Command(inspect.Container{
		Name: "/web",
		Config: inspect.Config{
			Image:        "nginx:alpine",
			AttachStdin:  true,
			AttachStdout: true,
			AttachStderr: true,
		},
	}, Options{})
	assertContains(t, got, "docker run")
	assertContains(t, got, "--name web")
	assertContains(t, got, "nginx:alpine")
	assertNotContains(t, got, "-d")
}

func TestCommand_detachedWhenNoAttach(t *testing.T) {
	t.Parallel()
	got := Command(inspect.Container{
		Name:   "/web",
		Config: inspect.Config{Image: "nginx"},
	}, Options{})
	assertContains(t, got, "-d")
}

func TestCommand_omitNameAndPretty(t *testing.T) {
	t.Parallel()
	c := inspect.Container{Name: "/web", Config: inspect.Config{Image: "nginx"}}
	got := Command(c, Options{OmitName: true, Pretty: true})
	if strings.Contains(got, "--name") {
		t.Fatalf("omit-name still has --name: %s", got)
	}
	if !strings.Contains(got, "\\\n") {
		t.Fatalf("pretty missing line breaks: %s", got)
	}
}

func TestCommand_flagsFromHostConfig(t *testing.T) {
	t.Parallel()
	sw := int64(60)
	init := true
	oom := true
	pids := int64(100)
	timeout := 12
	c := inspect.Container{
		ID:   "abcdef1234567890",
		Name: "/svc",
		HostConfig: inspect.HostConfig{
			Privileged:  true,
			Runtime:     "nvidia",
			AutoRemove:  true,
			Init:        &init,
			Binds:       []string{"/data:/data:ro"},
			VolumesFrom: []string{"other"},
			PortBindings: map[string][]inspect.PortBinding{
				"80/tcp": {
					{HostIP: "127.0.0.1", HostPort: "8080"},
					{HostPort: "8081"},
				},
			},
			Links:             []string{"/project_db_1:/svc/db"},
			NetworkMode:       "mynet",
			UTSMode:           "host",
			RestartPolicy:     inspect.RestartPolicy{Name: "on-failure", MaximumRetryCount: 5},
			ExtraHosts:        []string{"foo:1.2.3.4"},
			GroupAdd:          []string{"audio", "777"},
			PidMode:           "host",
			IpcMode:           "host",
			SecurityOpt:       []string{"seccomp=unconfined", "no-new-privileges:true"},
			CapAdd:            []string{"NET_ADMIN"},
			CapDrop:           []string{"MKNOD"},
			DNS:               []string{"8.8.8.8"},
			DNSSearch:         []string{"example.com"},
			DNSOptions:        []string{"ndots:2"},
			PublishAllPorts:   true,
			ReadonlyRootfs:    true,
			ShmSize:           128 << 20,
			Memory:            512 << 20,
			MemoryReservation: 256 << 20,
			MemorySwap:        2 << 30,
			MemorySwappiness:  &sw,
			NanoCPUs:          1_500_000_000,
			CPUShares:         512,
			CpusetCpus:        "0-1",
			PidsLimit:         &pids,
			OomKillDisable:    &oom,
			OomScoreAdj:       200,
			Ulimits:           []inspect.Ulimit{{Name: "nofile", Soft: 1024, Hard: 2048}},
			Sysctls:           map[string]string{"net.ipv4.ip_forward": "1"},
			Tmpfs:             map[string]string{"/tmp": "rw,noexec"},
			Devices: []inspect.DeviceMapping{
				{PathOnHost: "/dev/null", PathInContainer: "/dev/null", CgroupPermissions: "rwm"},
			},
			LogConfig: inspect.LogConfig{
				Type:   "json-file",
				Config: map[string]string{"max-size": "10m", "max-file": "3"},
			},
			Annotations: map[string]string{"com.example": "yes"},
		},
		Config: inspect.Config{
			Hostname:     "abcdef123456",
			Domainname:   "example.test",
			User:         "1000:1000",
			WorkingDir:   "/app",
			Image:        "svc:latest",
			Env:          []string{"FOO=bar", "BAZ=a b"},
			Labels:       map[string]string{"app": "svc", "tier": "be"},
			ExposedPorts: map[string]struct{}{"80/tcp": {}, "443/tcp": {}},
			Cmd:          inspect.StringList{"server", "-c", "conf.yml"},
			Entrypoint:   inspect.StringList{"tini", "--", "/docker-entrypoint.sh"},
			StopSignal:   "SIGINT",
			StopTimeout:  &timeout,
			Healthcheck: &inspect.HealthConfig{
				Test:     []string{"CMD-SHELL", "curl -f http://localhost || exit 1"},
				Interval: 30_000_000_000,
				Timeout:  5_000_000_000,
				Retries:  3,
			},
			Tty:       true,
			OpenStdin: true,
		},
		NetworkSettings: inspect.NetworkSettings{
			Networks: map[string]*inspect.EndpointSettings{
				"mynet": {
					IPAMConfig: &inspect.EndpointIPAMConfig{IPv4Address: "172.18.0.10"},
					Aliases:    []string{"svc", "api"},
				},
			},
		},
	}
	got := Command(c, Options{})

	want := []string{
		"--name svc",
		"--privileged",
		"--runtime nvidia",
		"--init",
		"-v /data:/data:ro",
		"--volumes-from other",
		"-p 127.0.0.1:8080:80/tcp",
		"-p 8081:80/tcp",
		"--link project_db_1:db",
		"-P",
		"--network mynet",
		"--uts host",
		"--restart on-failure:5",
		"--add-host foo:1.2.3.4",
		"--group-add audio",
		"--pid host",
		"--ipc host",
		"--security-opt seccomp=unconfined",
		"--expose 443/tcp",
		"-l app=svc",
		"-e FOO=bar",
		"-e 'BAZ=a b'",
		"-t",
		"-i",
		"--entrypoint tini",
		"svc:latest",
		"--",
		"/docker-entrypoint.sh",
		"server",
		"-u 1000:1000",
		"-w /app",
		"--stop-signal SIGINT",
		"--stop-timeout 12",
		"--cap-add NET_ADMIN",
		"--cap-drop MKNOD",
		"--read-only",
		"--dns 8.8.8.8",
		"--cpus 1.5",
		"-m 512m",
		"--memory-swap 2g",
		"--shm-size 128m",
		"--tmpfs '/tmp:rw,noexec'",
		"--ulimit nofile=1024:2048",
		"--sysctl net.ipv4.ip_forward=1",
		"--health-cmd 'curl -f http://localhost || exit 1'",
		"--health-interval 30s",
		"--health-retries 3",
		"--log-opt max-size=10m",
		"--annotation com.example=yes",
		"--ip 172.18.0.10",
		"--network-alias api",
		"--device /dev/null",
		"--oom-kill-disable",
		"--pids-limit 100",
		"--cpu-shares 512",
	}
	for _, w := range want {
		assertContains(t, got, w)
	}
	assertNotContains(t, got, "-h ")
	assertNotContains(t, got, "--domainname") // UTS host
	assertNotContains(t, got, "--network-alias svc")
	assertNotContains(t, got, "--rm")
	assertNotContains(t, got, "--log-driver")
	assertNotContains(t, got, "--expose 80/tcp")
}

func TestCommand_containerNetworkSkipsIncompatible(t *testing.T) {
	t.Parallel()
	got := Command(inspect.Container{
		Name: "/web",
		HostConfig: inspect.HostConfig{
			NetworkMode:  "container:abc",
			PortBindings: map[string][]inspect.PortBinding{"80/tcp": {{HostPort: "80"}}},
			ExtraHosts:   []string{"a:1.1.1.1"},
			DNS:          []string{"8.8.8.8"},
		},
		Config: inspect.Config{
			Hostname:     "custom",
			Image:        "nginx",
			ExposedPorts: map[string]struct{}{"80/tcp": {}},
			MacAddress:   "02:42:ac:11:00:02",
		},
	}, Options{})
	assertContains(t, got, "--network container:abc")
	assertNotContains(t, got, "-p ")
	assertNotContains(t, got, "--expose")
	assertNotContains(t, got, "--add-host")
	assertNotContains(t, got, "--dns")
	assertNotContains(t, got, "-h ")
	assertNotContains(t, got, "--mac-address")
}

func TestCommand_emptyEntrypointClearsImageEntrypoint(t *testing.T) {
	t.Parallel()
	got := Command(inspect.Container{
		Config: inspect.Config{
			Image:      "nginx",
			Entrypoint: inspect.StringList{},
			Cmd:        inspect.StringList{"echo", "hi"},
		},
	}, Options{})
	assertContains(t, got, "--entrypoint ''")
	assertContains(t, got, "echo")
}

func TestCommand_noHealthcheck(t *testing.T) {
	t.Parallel()
	got := Command(inspect.Container{
		Config: inspect.Config{
			Image:       "nginx",
			Healthcheck: &inspect.HealthConfig{Test: []string{"NONE"}},
		},
	}, Options{})
	assertContains(t, got, "--no-healthcheck")
}

func TestCommand_logOptWithoutDefaultDriver(t *testing.T) {
	t.Parallel()
	got := Command(inspect.Container{
		Config: inspect.Config{Image: "nginx"},
		HostConfig: inspect.HostConfig{
			LogConfig: inspect.LogConfig{
				Type:   "json-file",
				Config: map[string]string{"max-size": "1m"},
			},
		},
	}, Options{})
	assertContains(t, got, "--log-opt max-size=1m")
	assertNotContains(t, got, "--log-driver")

	got = Command(inspect.Container{
		Config: inspect.Config{Image: "nginx"},
		HostConfig: inspect.HostConfig{
			LogConfig: inspect.LogConfig{Type: "syslog", Config: map[string]string{"syslog-address": "udp://1.2.3.4:514"}},
		},
	}, Options{})
	assertContains(t, got, "--log-driver syslog")
}

func TestCommand_skipDefaults(t *testing.T) {
	t.Parallel()
	got := Command(inspect.Container{
		ID:   "1234567890abffff",
		Name: "/c",
		HostConfig: inspect.HostConfig{
			NetworkMode:   "bridge",
			RestartPolicy: inspect.RestartPolicy{Name: "no"},
			Runtime:       "runc",
			ShmSize:       defaultShmSize,
			LogConfig:     inspect.LogConfig{Type: "json-file"},
		},
		Config: inspect.Config{
			Hostname:   "1234567890ab",
			Image:      "busybox",
			StopSignal: "SIGTERM",
		},
	}, Options{})
	assertNotContains(t, got, "--network")
	assertNotContains(t, got, "--restart")
	assertNotContains(t, got, "--runtime")
	assertNotContains(t, got, "--shm-size")
	assertNotContains(t, got, "--log-driver")
	assertNotContains(t, got, "-h ")
	assertNotContains(t, got, "--stop-signal")
}

func TestCommand_stripsCapabilityPrefix(t *testing.T) {
	t.Parallel()
	got := Command(inspect.Container{
		Config: inspect.Config{Image: "nginx"},
		HostConfig: inspect.HostConfig{
			CapAdd:  []string{"CAP_CHOWN", "NET_ADMIN"},
			CapDrop: []string{"CAP_MKNOD", "SYS_ADMIN"},
		},
	}, Options{})
	assertContains(t, got, "--cap-add CHOWN")
	assertContains(t, got, "--cap-add NET_ADMIN")
	assertContains(t, got, "--cap-drop MKNOD")
	assertContains(t, got, "--cap-drop SYS_ADMIN")
	assertNotContains(t, got, "CAP_CHOWN")
	assertNotContains(t, got, "CAP_MKNOD")
}

func TestCommand_skipsDefaultIpcPrivate(t *testing.T) {
	t.Parallel()
	got := Command(inspect.Container{
		Config:     inspect.Config{Image: "nginx"},
		HostConfig: inspect.HostConfig{IpcMode: "private"},
	}, Options{})
	assertNotContains(t, got, "--ipc")

	got = Command(inspect.Container{
		Config:     inspect.Config{Image: "nginx"},
		HostConfig: inspect.HostConfig{IpcMode: "host"},
	}, Options{})
	assertContains(t, got, "--ipc host")
}

func TestCommand_publishIPv6Host(t *testing.T) {
	t.Parallel()
	got := Command(inspect.Container{
		Config: inspect.Config{Image: "nginx"},
		HostConfig: inspect.HostConfig{
			PortBindings: map[string][]inspect.PortBinding{
				"80/tcp": {
					{HostIP: "::", HostPort: "8080"},
					{HostIP: "2001:db8::1", HostPort: "8081"},
					{HostIP: "0.0.0.0", HostPort: "8082"},
				},
			},
		},
	}, Options{})
	assertContains(t, got, "-p '[::]:8080:80/tcp'")
	assertContains(t, got, "-p '[2001:db8::1]:8081:80/tcp'")
	assertContains(t, got, "-p 8082:80/tcp")
	assertNotContains(t, got, "0.0.0.0")
}

func TestCommand_skipsDefaultStopTimeout(t *testing.T) {
	t.Parallel()
	ten := 10
	got := Command(inspect.Container{
		Config: inspect.Config{Image: "nginx", StopTimeout: &ten},
	}, Options{})
	assertNotContains(t, got, "--stop-timeout")

	seven := 7
	got = Command(inspect.Container{
		Config: inspect.Config{Image: "nginx", StopTimeout: &seven},
	}, Options{})
	assertContains(t, got, "--stop-timeout 7")
}

func TestCommand_skipsRmWhenRestartSet(t *testing.T) {
	t.Parallel()
	got := Command(inspect.Container{
		Config: inspect.Config{Image: "nginx"},
		HostConfig: inspect.HostConfig{
			AutoRemove:    true,
			RestartPolicy: inspect.RestartPolicy{Name: "unless-stopped"},
		},
	}, Options{})
	assertContains(t, got, "--restart unless-stopped")
	assertNotContains(t, got, "--rm")

	got = Command(inspect.Container{
		Config:     inspect.Config{Image: "nginx"},
		HostConfig: inspect.HostConfig{AutoRemove: true},
	}, Options{})
	assertContains(t, got, "--rm")
}

func TestCommand_publishRandomHostPort(t *testing.T) {
	t.Parallel()
	got := Command(inspect.Container{
		Config: inspect.Config{Image: "nginx"},
		HostConfig: inspect.HostConfig{
			PortBindings: map[string][]inspect.PortBinding{
				"80/tcp": {{HostIP: "127.0.0.1", HostPort: ""}},
			},
		},
	}, Options{})
	assertContains(t, got, "-p 127.0.0.1::80/tcp")
}

func TestCommand_usesAllocatedHostPort(t *testing.T) {
	t.Parallel()
	got := Command(inspect.Container{
		Config: inspect.Config{Image: "nginx"},
		HostConfig: inspect.HostConfig{
			PortBindings: map[string][]inspect.PortBinding{
				"54321/tcp": {{HostIP: "", HostPort: ""}},
			},
		},
		NetworkSettings: inspect.NetworkSettings{
			Ports: map[string][]inspect.PortBinding{
				"54321/tcp": {
					{HostIP: "0.0.0.0", HostPort: "32783"},
					{HostIP: "::", HostPort: "32783"},
				},
			},
		},
	}, Options{})
	assertContains(t, got, "-p 32783:54321/tcp")
	assertNotContains(t, got, "-p 54321/tcp")
	assertNotContains(t, got, "[::]")
}

func TestCommand_anonymousVolumeSkipsDockerPath(t *testing.T) {
	t.Parallel()
	got := Command(inspect.Container{
		Config: inspect.Config{Image: "postgres"},
		Mounts: []inspect.Mount{
			{
				Type: "volume",
				Name: "f1a2b6676e7d67d5f7619fdb301a9d1812d874102188ecb0343bd7425b84f5e1",
				Source: "/var/lib/docker/volumes/" +
					"f1a2b6676e7d67d5f7619fdb301a9d1812d874102188ecb0343bd7425b84f5e1/_data",
				Destination: "/var/lib/postgresql/data",
				RW:          true,
			},
			{
				Type:        "volume",
				Name:        "pgdata",
				Source:      "/var/lib/docker/volumes/pgdata/_data",
				Destination: "/data",
				RW:          true,
			},
		},
	}, Options{})
	assertNotContains(t, got, "/var/lib/docker/volumes/")
	assertContains(t, got, "-v /var/lib/postgresql/data")
	assertContains(t, got, "-v pgdata:/data")
}

func TestCommand_bindPropagation(t *testing.T) {
	t.Parallel()
	got := Command(inspect.Container{
		Config: inspect.Config{Image: "nginx"},
		Mounts: []inspect.Mount{
			{Type: "bind", Source: "/srv", Destination: "/srv", RW: true, Propagation: "shared"},
		},
	}, Options{})
	assertContains(t, got, "-v /srv:/srv:shared")
}

func TestCommand_platformAndAppArmorAndCDI(t *testing.T) {
	t.Parallel()
	got := Command(inspect.Container{
		AppArmorProfile: "custom-profile",
		Config:          inspect.Config{Image: "nginx"},
		ImageManifestDescriptor: inspect.ImageManifestDescriptor{
			Platform: inspect.ImagePlatform{OS: "linux", Architecture: "arm64", Variant: "v8"},
		},
		HostConfig: inspect.HostConfig{
			PidMode: "private",
			DeviceRequests: []inspect.DeviceRequest{
				{Driver: "cdi", DeviceIDs: []string{"vendor.com/class=gpu0"}},
			},
		},
	}, Options{})
	assertContains(t, got, "--platform linux/arm64/v8")
	assertContains(t, got, "--security-opt apparmor=custom-profile")
	assertContains(t, got, "--device vendor.com/class=gpu0")
	assertNotContains(t, got, "--pid")
}

func TestCommand_skipsDefaultMemorySwap(t *testing.T) {
	t.Parallel()
	got := Command(inspect.Container{
		Config: inspect.Config{Image: "nginx"},
		HostConfig: inspect.HostConfig{
			Memory:     32 << 20,
			MemorySwap: 64 << 20,
		},
	}, Options{})
	assertContains(t, got, "-m 32m")
	assertNotContains(t, got, "--memory-swap")
}

func TestCommand_skipsRuntimeMacAddress(t *testing.T) {
	t.Parallel()
	got := Command(inspect.Container{
		Name: "/web",
		HostConfig: inspect.HostConfig{
			NetworkMode: "bridge",
		},
		Config: inspect.Config{Image: "nginx"},
		NetworkSettings: inspect.NetworkSettings{
			MacAddress: "02:42:ac:11:00:0c",
			Networks: map[string]*inspect.EndpointSettings{
				"bridge": {MacAddress: "02:42:ac:11:00:0c"},
			},
		},
	}, Options{})
	assertNotContains(t, got, "--mac-address")

	got = Command(inspect.Container{
		Config: inspect.Config{
			Image:      "nginx",
			MacAddress: "92:d0:c6:0a:29:33",
		},
	}, Options{})
	assertContains(t, got, "--mac-address 92:d0:c6:0a:29:33")
}

func TestCommand_quotesCommaInSecurityOpt(t *testing.T) {
	t.Parallel()
	got := Command(inspect.Container{
		Config: inspect.Config{Image: "nginx"},
		HostConfig: inspect.HostConfig{
			SecurityOpt: []string{"label=level:s0:c100,c200"},
		},
	}, Options{})
	assertContains(t, got, "--security-opt 'label=level:s0:c100,c200'")
}

func TestCommand_gpus(t *testing.T) {
	t.Parallel()
	got := Command(inspect.Container{
		Config: inspect.Config{Image: "cuda"},
		HostConfig: inspect.HostConfig{
			DeviceRequests: []inspect.DeviceRequest{
				{Driver: "nvidia", Count: -1, Capabilities: [][]string{{"gpu"}}},
			},
		},
	}, Options{})
	assertContains(t, got, "--gpus all")

	got = Command(inspect.Container{
		Config: inspect.Config{Image: "cuda"},
		HostConfig: inspect.HostConfig{
			DeviceRequests: []inspect.DeviceRequest{
				{DeviceIDs: []string{"0", "1"}, Capabilities: [][]string{{"gpu"}}},
			},
		},
	}, Options{})
	assertContains(t, got, "--gpus 'device=0,1'")
}

func TestCommand_skipsShortIdHostname(t *testing.T) {
	t.Parallel()
	got := Command(inspect.Container{
		ID:   "46d567b",
		Name: "/hello",
		Config: inspect.Config{
			Hostname: "46d567b2ef86",
			Image:    "hello-world",
		},
	}, Options{})
	assertNotContains(t, got, "-h ")
}

func TestCommand_skipsMountsInheritedFromVolumesFrom(t *testing.T) {
	t.Parallel()
	got := Command(inspect.Container{
		Config: inspect.Config{Image: "hello-world"},
		HostConfig: inspect.HostConfig{
			VolumesFrom: []string{"admiring_brown"},
		},
		Mounts: []inspect.Mount{
			{Source: "/mnt/couchdb", Destination: "/usr/local/var/lib/couchdb", RW: true},
			{Type: "volume", Name: "ownvol", Destination: "/own", RW: true},
		},
	}, Options{})
	assertContains(t, got, "--volumes-from admiring_brown")
	assertNotContains(t, got, "/mnt/couchdb")
	assertContains(t, got, "-v ownvol:/own")
}

func TestCommand_namedVolumeFromMounts(t *testing.T) {
	t.Parallel()
	got := Command(inspect.Container{
		Config: inspect.Config{Image: "db"},
		HostConfig: inspect.HostConfig{
			Binds: []string{"/etc/hosts:/etc/hosts:ro"},
		},
		Mounts: []inspect.Mount{
			{Type: "bind", Source: "/etc/hosts", Destination: "/etc/hosts", Mode: "ro", RW: false},
			{Type: "volume", Name: "pgdata", Destination: "/var/lib/postgresql/data", RW: true},
			{Type: "tmpfs", Destination: "/tmp"},
		},
	}, Options{})
	assertContains(t, got, "-v /etc/hosts:/etc/hosts:ro")
	assertContains(t, got, "-v pgdata:/var/lib/postgresql/data")
	if strings.Count(got, "/etc/hosts:/etc/hosts") != 1 {
		t.Fatalf("bind duplicated: %s", got)
	}
}

func TestCommand_rekcodFixture(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile(filepath.Join("..", "..", "testdata", "inspect-one-two.json"))
	if err != nil {
		t.Fatal(err)
	}
	cs, err := inspect.Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(cs) != 2 {
		t.Fatalf("len=%d", len(cs))
	}

	first := Command(cs[0], Options{})
	assertContains(t, first, "--name project_service_1")
	assertContains(t, first, "-v /var/lib/replicated:/var/lib/replicated")
	assertContains(t, first, "-v /proc:/host/proc:ro")
	assertContains(t, first, "-p 4700:4700/tcp")
	assertContains(t, first, "-p 4702:4702/tcp")
	assertContains(t, first, "--link project_postgres_1:postgres")
	assertContains(t, first, "-P")
	assertContains(t, first, "--network host")
	assertContains(t, first, "--uts host")
	assertContains(t, first, "--restart on-failure:5")
	assertContains(t, first, "--add-host xyz:1.2.3.4")
	assertContains(t, first, "--pid container:9ca8ac5c5b829c5c0a65a290b7c4eb74e9ba36f69344ee11392841fd41d5e3de")
	assertContains(t, first, "--security-opt 'label=level:s0:c100,c200'")
	assertNotContains(t, first, "--mac-address")
	assertNotContains(t, first, "--expose 4700/tcp")
	assertContains(t, first, "-e DB_USER=postgres")
	assertContains(t, first, "-e 'no_proxy=*.local, 169.254/16'")
	assertContains(t, first, `-e 'special_char_env_var2=abc('"'"')123'`)
	assertContains(t, first, "-d")
	assertContains(t, first, "--entrypoint tini")
	assertContains(t, first, "project_service")
	assertContains(t, first, "-w /etc/npme")

	second := Command(cs[1], Options{})
	assertContains(t, second, "--name hello")
	assertContains(t, second, "--privileged")
	assertContains(t, second, "--runtime nvidia")
	assertContains(t, second, "--volumes-from admiring_brown")
	assertNotContains(t, second, "/mnt/couchdb")
	assertNotContains(t, second, "-h ")
	assertContains(t, second, "--group-add audio")
	assertContains(t, second, "--domainname rekcod.xyz")
	assertContains(t, second, "-t")
	assertContains(t, second, "-i")
	assertContains(t, second, "hello-world")
	assertContains(t, second, `'(a -a) && (b -b)'`)
}

func TestCommand_stripsImageDefaults(t *testing.T) {
	t.Parallel()
	c := inspect.Container{
		Name: "/web",
		Config: inspect.Config{
			Image:      "nginx",
			User:       "root",
			WorkingDir: "/app",
			Env:        []string{"PATH=/usr/bin", "FOO=bar"},
			Labels:     map[string]string{"maintainer": "nginx", "app": "web"},
			Cmd:        inspect.StringList{"nginx", "-g", "daemon off;"},
			Entrypoint: inspect.StringList{"/docker-entrypoint.sh"},
			ExposedPorts: map[string]struct{}{
				"80/tcp": {},
				"99/tcp": {},
			},
			Healthcheck: &inspect.HealthConfig{Test: []string{"CMD-SHELL", "true"}, Interval: 30_000_000_000},
		},
	}
	img := &inspect.Image{Config: inspect.Config{
		User:       "root",
		WorkingDir: "/app",
		Env:        []string{"PATH=/usr/bin"},
		Labels:     map[string]string{"maintainer": "nginx"},
		Cmd:        inspect.StringList{"nginx", "-g", "daemon off;"},
		Entrypoint: inspect.StringList{"/docker-entrypoint.sh"},
		ExposedPorts: map[string]struct{}{
			"80/tcp": {},
		},
		Healthcheck: &inspect.HealthConfig{Test: []string{"CMD-SHELL", "true"}, Interval: 30_000_000_000},
	}}
	got := Command(c, Options{Image: img})
	assertContains(t, got, "-e FOO=bar")
	assertContains(t, got, "-l app=web")
	assertContains(t, got, "--expose 99/tcp")
	assertNotContains(t, got, "PATH=")
	assertNotContains(t, got, "maintainer")
	assertNotContains(t, got, "-u ")
	assertNotContains(t, got, "-w ")
	assertNotContains(t, got, "--entrypoint")
	assertNotContains(t, got, "--health-cmd")
	assertNotContains(t, got, "--expose 80/tcp")
	assertNotContains(t, got, "daemon off")

	kept := Command(c, Options{Image: img, KeepDefaults: true})
	assertContains(t, kept, "PATH=")
	assertContains(t, kept, "--entrypoint")
}

func TestCommand_hostGateway(t *testing.T) {
	t.Parallel()
	got := Command(inspect.Container{
		Config: inspect.Config{Image: "nginx"},
		HostConfig: inspect.HostConfig{
			ExtraHosts: []string{
				"host.docker.internal:172.17.0.1",
				"mydb:172.17.0.1",
				"foo:1.2.3.4",
			},
		},
		NetworkSettings: inspect.NetworkSettings{
			Networks: map[string]*inspect.EndpointSettings{
				"bridge": {Gateway: "172.17.0.1"},
			},
		},
	}, Options{})
	assertContains(t, got, "--add-host host.docker.internal:host-gateway")
	assertContains(t, got, "--add-host mydb:172.17.0.1")
	assertContains(t, got, "--add-host foo:1.2.3.4")
	assertNotContains(t, got, "mydb:host-gateway")
}

func TestLines_extraNetworks(t *testing.T) {
	t.Parallel()
	lines := Lines(inspect.Container{
		Name:       "/web",
		Config:     inspect.Config{Image: "nginx"},
		HostConfig: inspect.HostConfig{NetworkMode: "mynet"},
		NetworkSettings: inspect.NetworkSettings{
			Networks: map[string]*inspect.EndpointSettings{
				"mynet": {Aliases: []string{"web"}},
				"other": {
					IPAMConfig: &inspect.EndpointIPAMConfig{IPv4Address: "172.19.0.8"},
					Aliases:    []string{"web", "api"},
				},
			},
		},
	}, Options{})
	if len(lines) != 2 {
		t.Fatalf("lines=%v", lines)
	}
	assertContains(t, lines[0], "--network mynet")
	assertContains(t, lines[1], "docker network connect")
	assertContains(t, lines[1], "--ip 172.19.0.8")
	assertContains(t, lines[1], "--alias api")
	assertContains(t, lines[1], "other")
	assertContains(t, lines[1], "web")
	assertNotContains(t, lines[1], "--alias web")
}

func TestCommand_healthCmdExecFormQuotesOnce(t *testing.T) {
	t.Parallel()
	got := Command(inspect.Container{
		Config: inspect.Config{
			Image: "nginx",
			Healthcheck: &inspect.HealthConfig{
				Test: []string{"CMD", "echo", "it's"},
			},
		},
	}, Options{})
	assertContains(t, got, `--health-cmd 'echo it'"'"'s'`)
	assertNotContains(t, got, `'echo '"'"'it'`)
}

func TestLines_connectsExtraBridge(t *testing.T) {
	t.Parallel()
	lines := Lines(inspect.Container{
		Name:       "/web",
		Config:     inspect.Config{Image: "nginx"},
		HostConfig: inspect.HostConfig{NetworkMode: "mynet"},
		NetworkSettings: inspect.NetworkSettings{
			Networks: map[string]*inspect.EndpointSettings{
				"mynet":  {},
				"bridge": {},
			},
		},
	}, Options{})
	if len(lines) != 2 {
		t.Fatalf("lines=%v", lines)
	}
	assertContains(t, lines[0], "--network mynet")
	assertContains(t, lines[1], "docker network connect")
	assertContains(t, lines[1], "bridge")
	assertContains(t, lines[1], "web")
}

func TestLines_omitNameConnectsExtraNetworksByID(t *testing.T) {
	t.Parallel()
	lines := Lines(inspect.Container{
		ID:         "abcdef1234567890deadbeef",
		Name:       "/web",
		Config:     inspect.Config{Image: "nginx"},
		HostConfig: inspect.HostConfig{NetworkMode: "mynet"},
		NetworkSettings: inspect.NetworkSettings{
			Networks: map[string]*inspect.EndpointSettings{
				"mynet": {},
				"other": {},
			},
		},
	}, Options{OmitName: true})
	if len(lines) != 2 {
		t.Fatalf("lines=%v", lines)
	}
	assertNotContains(t, lines[0], "--name")
	assertContains(t, lines[1], "docker network connect")
	assertContains(t, lines[1], "other")
	assertContains(t, lines[1], "abcdef1234567890deadbeef")
}

func TestCommand_skipsNativePlatform(t *testing.T) {
	t.Parallel()
	got := Command(inspect.Container{
		Config: inspect.Config{Image: "nginx"},
		ImageManifestDescriptor: inspect.ImageManifestDescriptor{
			Platform: inspect.ImagePlatform{OS: runtime.GOOS, Architecture: runtime.GOARCH},
		},
	}, Options{})
	assertNotContains(t, got, "--platform")
}

func TestCommand_emitsForeignPlatform(t *testing.T) {
	t.Parallel()
	got := Command(inspect.Container{
		Config: inspect.Config{Image: "nginx"},
		ImageManifestDescriptor: inspect.ImageManifestDescriptor{
			Platform: inspect.ImagePlatform{OS: "linux", Architecture: "sparc64"},
		},
	}, Options{})
	assertContains(t, got, "--platform linux/sparc64")
}

func TestCommand_tmpfsFromHostConfigMounts(t *testing.T) {
	t.Parallel()
	got := Command(inspect.Container{
		Config: inspect.Config{Image: "nginx"},
		HostConfig: inspect.HostConfig{
			Mounts: []inspect.HostMount{{
				Type:         "tmpfs",
				Target:       "/mnt/tmp",
				TmpfsOptions: &inspect.TmpfsOptions{SizeBytes: 65536},
			}},
		},
	}, Options{})
	assertContains(t, got, "--tmpfs /mnt/tmp:size=65536")
}

func TestCommand_windowsCPUFlags(t *testing.T) {
	t.Parallel()
	got := Command(inspect.Container{
		Config: inspect.Config{Image: "win"},
		HostConfig: inspect.HostConfig{
			CPUCount:           2,
			CPUPercent:         50,
			IOMaximumBandwidth: 1048576,
			IOMaximumIOps:      100,
		},
	}, Options{})
	assertContains(t, got, "--cpu-count 2")
	assertContains(t, got, "--cpu-percent 50")
	assertContains(t, got, "--io-maxbandwidth 1048576")
	assertContains(t, got, "--io-maxiops 100")
}

func TestSplitVolumeSpec_windows(t *testing.T) {
	t.Parallel()
	src, dest, mode := splitVolumeSpec(`C:\data:D:\app:ro`)
	if src != `C:\data` || dest != `D:\app` || mode != "ro" {
		t.Fatalf("got src=%q dest=%q mode=%q", src, dest, mode)
	}
	src, dest, mode = splitVolumeSpec(`/host:/container:ro`)
	if src != "/host" || dest != "/container" || mode != "ro" {
		t.Fatalf("unix got src=%q dest=%q mode=%q", src, dest, mode)
	}
	if bindDestination(`C:\data:D:\app:ro`) != `D:\app` {
		t.Fatalf("dest=%q", bindDestination(`C:\data:D:\app:ro`))
	}
}

func TestCommands(t *testing.T) {
	t.Parallel()
	got := Commands([]inspect.Container{
		{Name: "/a", Config: inspect.Config{Image: "a"}},
		{Name: "/b", Config: inspect.Config{Image: "b"}},
	}, Options{})
	if len(got) != 2 {
		t.Fatalf("len=%d", len(got))
	}
}

func assertContains(t *testing.T, got, want string) {
	t.Helper()
	if !strings.Contains(got, want) {
		t.Fatalf("missing %q in:\n%s", want, got)
	}
}

func assertNotContains(t *testing.T, got, want string) {
	t.Helper()
	if strings.Contains(got, want) {
		t.Fatalf("unexpected %q in:\n%s", want, got)
	}
}
