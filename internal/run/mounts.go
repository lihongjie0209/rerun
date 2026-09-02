package run

import (
	"strconv"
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

	tmpfsSeen := make(map[string]struct{}, len(hc.Tmpfs)+len(hc.Mounts))
	for _, path := range sortedKeys(hc.Tmpfs) {
		opt := hc.Tmpfs[path]
		if opt != "" {
			b.flag("--tmpfs", path+":"+opt)
		} else {
			b.flag("--tmpfs", path)
		}
		tmpfsSeen[path] = struct{}{}
	}
	for _, m := range hc.Mounts {
		if !strings.EqualFold(m.Type, "tmpfs") || m.Target == "" {
			continue
		}
		if _, ok := tmpfsSeen[m.Target]; ok {
			continue
		}
		spec := m.Target
		if m.TmpfsOptions != nil && m.TmpfsOptions.SizeBytes > 0 {
			spec += ":size=" + strconv.FormatInt(m.TmpfsOptions.SizeBytes, 10)
		}
		b.flag("--tmpfs", spec)
		tmpfsSeen[m.Target] = struct{}{}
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
	_, dest, _ := splitVolumeSpec(bind)
	return dest
}

func splitVolumeSpec(spec string) (src, dest, mode string) {
	fields := splitVolumeFields(spec)
	switch len(fields) {
	case 0:
		return "", "", ""
	case 1:
		return "", fields[0], ""
	case 2:
		return fields[0], fields[1], ""
	default:
		return fields[0], fields[1], strings.Join(fields[2:], ":")
	}
}

func splitVolumeFields(spec string) []string {
	var fields []string
	start := 0
	i := 0
	for i < len(spec) {
		if i == start && windowsDriveAt(spec, i) {
			i += 2
			continue
		}
		if spec[i] == ':' {
			fields = append(fields, spec[start:i])
			i++
			start = i
			continue
		}
		i++
	}
	fields = append(fields, spec[start:])
	return fields
}

func windowsDriveAt(s string, i int) bool {
	if i+1 >= len(s) {
		return false
	}
	c := s[i]
	if (c < 'a' || c > 'z') && (c < 'A' || c > 'Z') {
		return false
	}
	if s[i+1] != ':' {
		return false
	}
	if i+2 >= len(s) {
		return true
	}
	return s[i+2] == '\\' || s[i+2] == '/'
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
		if src == "" || dockerVolumePath(src) || anonymousVolume(m) {
			return joinVolume("", m.Destination, volumeMode(m))
		}
		return joinVolume(src, m.Destination, volumeMode(m))
	}

	// Older inspect output omits Type.
	if m.Name != "" && !dockerVolumePath(m.Name) {
		return joinVolume(m.Name, m.Destination, volumeMode(m))
	}
	if m.Source == "" || dockerVolumePath(m.Source) {
		return m.Destination
	}
	if strings.HasPrefix(m.Source, "/") {
		return joinVolume(m.Source, m.Destination, volumeMode(m))
	}
	return ""
}

func dockerVolumePath(src string) bool {
	return strings.Contains(src, "/docker/volumes/")
}

func anonymousVolume(m inspect.Mount) bool {
	name := m.Name
	if len(name) != 64 {
		return false
	}
	for i := 0; i < len(name); i++ {
		c := name[i]
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return dockerVolumePath(m.Source) || m.Source == ""
}

func volumeMode(m inspect.Mount) string {
	parts := make([]string, 0, 3)
	if m.Mode != "" {
		parts = append(parts, m.Mode)
	} else if !m.RW {
		parts = append(parts, "ro")
	}
	prop := strings.ToLower(m.Propagation)
	if prop != "" && prop != "rprivate" && prop != "private" && !strings.Contains(strings.ToLower(m.Mode), prop) {
		parts = append(parts, m.Propagation)
	}
	return strings.Join(parts, ",")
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
