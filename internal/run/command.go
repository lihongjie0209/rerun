package run

import (
	"runtime"
	"sort"
	"strconv"
	"strings"

	"github.com/lihongjie0209/rerun/internal/inspect"
)

// Options controls docker run rendering.
type Options struct {
	Pretty       bool
	OmitName     bool
	KeepDefaults bool
	Image        *inspect.Image
}

type modes struct {
	network string
	uts     string
}

func (m modes) containerNet() bool {
	return strings.HasPrefix(m.network, "container:")
}

func (m modes) hostUTS() bool {
	return m.uts == "host"
}

// Command renders a docker run command from a container inspect object.
func Command(c inspect.Container, opt Options) string {
	return Lines(c, opt)[0]
}

// Lines renders the docker run command plus any extra docker network connect lines.
func Lines(c inspect.Container, opt Options) []string {
	if opt.Image != nil && !opt.KeepDefaults {
		c = subtractImageDefaults(c, opt.Image)
	}

	b := &builder{}
	b.word("docker")
	b.word("run")

	name := strings.TrimPrefix(c.Name, "/")
	if !opt.OmitName {
		b.flag("--name", name)
	}

	m := modes{
		network: c.HostConfig.NetworkMode,
		uts:     c.HostConfig.UTSMode,
	}

	appendIO(b, c)
	appendIdentity(b, c, m)
	appendPlatform(b, c)
	appendRuntime(b, c)
	appendRestart(b, c)
	appendNetwork(b, c, m)
	appendPorts(b, c, m)
	appendMounts(b, c)
	appendEnvLabels(b, c)
	appendResources(b, c)
	appendSecurity(b, c)
	appendLogging(b, c)
	appendHealth(b, c)
	appendEntrypointImageCmd(b, c)

	out := []string{b.String(opt.Pretty)}
	out = append(out, extraNetworkConnects(c, opt)...)
	return out
}

// Commands renders docker run (and extra connect) lines for each inspect object.
func Commands(cs []inspect.Container, opt Options) []string {
	out := make([]string, 0, len(cs))
	for _, c := range cs {
		out = append(out, Lines(c, opt)...)
	}
	return out
}

func appendIO(b *builder, c inspect.Container) {
	cfg := c.Config
	detached := !cfg.AttachStdin && !cfg.AttachStdout && !cfg.AttachStderr
	b.boolFlag("-d", detached)
	if cfg.AttachStdin {
		b.word("-a")
		b.word("stdin")
	}
	if cfg.AttachStdout {
		b.word("-a")
		b.word("stdout")
	}
	if cfg.AttachStderr {
		b.word("-a")
		b.word("stderr")
	}
	b.boolFlag("-t", cfg.Tty)
	b.boolFlag("-i", cfg.OpenStdin)
}

func appendIdentity(b *builder, c inspect.Container, m modes) {
	cfg := c.Config
	if cfg.Hostname != "" && !m.containerNet() && !m.hostUTS() && !autoHostname(c) {
		b.flag("-h", cfg.Hostname)
	}
	if cfg.Domainname != "" && !m.hostUTS() {
		b.flag("--domainname", cfg.Domainname)
	}
	b.flag("-u", cfg.User)
	b.flag("-w", cfg.WorkingDir)
	if cfg.StopSignal != "" && !isDefaultStopSignal(cfg.StopSignal) {
		b.flag("--stop-signal", cfg.StopSignal)
	}
	if cfg.StopTimeout != nil && *cfg.StopTimeout != defaultStopTimeout {
		b.flag("--stop-timeout", strconv.Itoa(*cfg.StopTimeout))
	}
}

func autoHostname(c inspect.Container) bool {
	h := c.Config.Hostname
	id := strings.TrimPrefix(c.ID, "sha256:")
	if h == "" || id == "" {
		return false
	}
	if h == id || strings.HasPrefix(id, h) || strings.HasPrefix(h, id) {
		return true
	}
	if len(id) >= 12 && h == id[:12] {
		return true
	}
	return false
}

func isDefaultStopSignal(s string) bool {
	switch strings.ToUpper(s) {
	case "SIGTERM", "15", "TERM":
		return true
	default:
		return false
	}
}

func appendRuntime(b *builder, c inspect.Container) {
	hc := c.HostConfig
	b.boolFlag("--privileged", hc.Privileged)
	if hc.Runtime != "" && hc.Runtime != "runc" {
		b.flag("--runtime", hc.Runtime)
	}
	b.boolFlag("--rm", hc.AutoRemove && !restartActive(hc.RestartPolicy))
	if hc.Init != nil && *hc.Init {
		b.word("--init")
	}
	b.flag("--isolation", hc.Isolation)
	b.flag("--cgroup-parent", hc.CgroupParent)
	if hc.CgroupnsMode != "" && hc.CgroupnsMode != "private" {
		b.flag("--cgroupns", hc.CgroupnsMode)
	}
	if hc.IpcMode != "" && hc.IpcMode != "private" {
		b.flag("--ipc", hc.IpcMode)
	}
	if hc.PidMode != "" && hc.PidMode != "private" {
		b.flag("--pid", hc.PidMode)
	}
	b.flag("--uts", hc.UTSMode)
	b.flag("--userns", hc.UsernsMode)
	b.flag("--detach-keys", hc.DetachKeys)
	b.flag("--cidfile", hc.ContainerIDFile)
	if len(hc.ConsoleSize) == 2 && (hc.ConsoleSize[0] > 0 || hc.ConsoleSize[1] > 0) {
		b.flag("--console-size", strconv.Itoa(hc.ConsoleSize[0])+","+strconv.Itoa(hc.ConsoleSize[1]))
	}
	appendAppArmor(b, c)
}

func appendPlatform(b *builder, c inspect.Container) {
	p := c.ImageManifestDescriptor.Platform
	if p.Architecture == "" {
		return
	}
	osName := p.OS
	if osName == "" {
		osName = "linux"
	}
	if p.Variant == "" && osName == runtime.GOOS && p.Architecture == runtime.GOARCH {
		return
	}
	plat := osName + "/" + p.Architecture
	if p.Variant != "" {
		plat += "/" + p.Variant
	}
	b.flag("--platform", plat)
}

func appendAppArmor(b *builder, c inspect.Container) {
	profile := c.AppArmorProfile
	if profile == "" || profile == "unconfined" || profile == "docker-default" {
		return
	}
	for _, opt := range c.HostConfig.SecurityOpt {
		if strings.HasPrefix(opt, "apparmor=") {
			return
		}
	}
	b.flag("--security-opt", "apparmor="+profile)
}

func restartActive(p inspect.RestartPolicy) bool {
	return p.Name != "" && p.Name != "no"
}

func appendRestart(b *builder, c inspect.Container) {
	p := c.HostConfig.RestartPolicy
	if !restartActive(p) {
		return
	}
	v := p.Name
	if p.Name == "on-failure" {
		v = p.Name + ":" + strconv.Itoa(p.MaximumRetryCount)
	}
	b.flag("--restart", v)
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
