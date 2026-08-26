package run

import (
	"strings"

	"github.com/lihongjie0209/rerun/internal/inspect"
)

func appendMounts(b *builder, c inspect.Container) {
	hc := c.HostConfig
	b.repeat("-v", hc.Binds)
	b.repeat("--volumes-from", hc.VolumesFrom)
	b.flag("--volume-driver", hc.VolumeDriver)

	bound := boundDestinations(hc.Binds)
	fromOthers := len(hc.VolumesFrom) > 0
	for _, m := range c.Mounts {
		if m.Destination == "" || bound[m.Destination] {
			continue
		}
		if fromOthers && inheritedMount(m) {
			continue
		}
		if spec := volumeSpec(m); spec != "" {
			b.flag("-v", spec)
		}
	}

	for _, path := range sortedKeys(hc.Tmpfs) {
		opt := hc.Tmpfs[path]
		if opt != "" {
			b.flag("--tmpfs", path+":"+opt)
			continue
		}
		b.flag("--tmpfs", path)
	}

	if hc.ShmSize > 0 && hc.ShmSize != defaultShmSize {
		b.flag("--shm-size", formatBytes(hc.ShmSize))
	}
}

func boundDestinations(binds []string) map[string]bool {
	out := make(map[string]bool, len(binds))
	for _, bind := range binds {
		dest := bindDestination(bind)
		if dest != "" {
			out[dest] = true
		}
	}
	return out
}

func bindDestination(bind string) string {
	// [host:]container[:opts] — container path is the field that starts with /
	// after the first colon when host is present.
	parts := strings.Split(bind, ":")
	switch len(parts) {
	case 1:
		return parts[0]
	case 2:
		if strings.HasPrefix(parts[1], "/") {
			return parts[1]
		}
		return parts[0]
	default:
		// host:container:opts or Windows host paths. Prefer the last path-like field
		// that is not an option list.
		for i := len(parts) - 1; i >= 0; i-- {
			p := parts[i]
			if strings.HasPrefix(p, "/") {
				return p
			}
		}
		return ""
	}
}

func inheritedMount(m inspect.Mount) bool {
	// volumes-from copies bind mounts into Mounts without listing them in Binds.
	if m.Name != "" || strings.EqualFold(m.Type, "volume") {
		return false
	}
	return m.Type == "" || strings.EqualFold(m.Type, "bind")
}

func volumeSpec(m inspect.Mount) string {
	switch strings.ToLower(m.Type) {
	case "tmpfs":
		return ""
	case "bind":
		return joinVolume(m.Source, m.Destination, volumeMode(m))
	case "volume":
		src := m.Name
		if src == "" {
			src = m.Source
		}
		if src == "" {
			return m.Destination
		}
		return joinVolume(src, m.Destination, volumeMode(m))
	}

	// Older inspect output omits Type.
	if m.Name != "" {
		return joinVolume(m.Name, m.Destination, volumeMode(m))
	}
	if m.Source == "" {
		return m.Destination
	}
	if strings.Contains(m.Source, "/docker/volumes/") {
		return ""
	}
	if strings.HasPrefix(m.Source, "/") {
		return joinVolume(m.Source, m.Destination, volumeMode(m))
	}
	return ""
}

func volumeMode(m inspect.Mount) string {
	if m.Mode != "" {
		return m.Mode
	}
	if !m.RW {
		return "ro"
	}
	return ""
}

func joinVolume(src, dest, mode string) string {
	if src == "" {
		return dest
	}
	s := src + ":" + dest
	if mode != "" {
		s += ":" + mode
	}
	return s
}
