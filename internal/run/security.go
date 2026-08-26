package run

import (
	"strconv"
	"strings"

	"github.com/lihongjie0209/rerun/internal/inspect"
)

func appendSecurity(b *builder, c inspect.Container) {
	hc := c.HostConfig
	b.boolFlag("--read-only", hc.ReadonlyRootfs)
	b.repeat("--cap-add", normalizeCaps(hc.CapAdd))
	b.repeat("--cap-drop", normalizeCaps(hc.CapDrop))
	b.repeat("--security-opt", hc.SecurityOpt)
	b.repeat("--group-add", hc.GroupAdd)

	for _, d := range hc.Devices {
		b.flag("--device", deviceSpec(d))
	}
	b.repeat("--device-cgroup-rule", hc.DeviceCgroupRules)
	appendDeviceRequests(b, hc.DeviceRequests)

	for _, k := range sortedKeys(hc.StorageOpt) {
		b.kv("--storage-opt", k, hc.StorageOpt[k])
	}
}

func normalizeCaps(caps []string) []string {
	if len(caps) == 0 {
		return nil
	}
	out := make([]string, 0, len(caps))
	for _, c := range caps {
		out = append(out, strings.TrimPrefix(c, "CAP_"))
	}
	return out
}

func deviceSpec(d inspect.DeviceMapping) string {
	s := d.PathOnHost
	if d.PathInContainer != "" && d.PathInContainer != d.PathOnHost {
		s += ":" + d.PathInContainer
	}
	if d.CgroupPermissions != "" && d.CgroupPermissions != "rwm" {
		if !strings.Contains(s, ":") {
			s += ":" + d.PathOnHost
		}
		s += ":" + d.CgroupPermissions
	}
	return s
}

func appendDeviceRequests(b *builder, reqs []inspect.DeviceRequest) {
	for _, r := range reqs {
		switch {
		case isGPURequest(r):
			b.flag("--gpus", gpuSpec(r))
		case strings.EqualFold(r.Driver, "cdi"):
			b.repeat("--device", r.DeviceIDs)
		}
	}
}

func isGPURequest(r inspect.DeviceRequest) bool {
	if strings.EqualFold(r.Driver, "nvidia") {
		return true
	}
	for _, caps := range r.Capabilities {
		for _, c := range caps {
			if strings.EqualFold(c, "gpu") {
				return true
			}
		}
	}
	return false
}

func gpuSpec(r inspect.DeviceRequest) string {
	if len(r.DeviceIDs) > 0 {
		return "device=" + strings.Join(r.DeviceIDs, ",")
	}
	if r.Count < 0 {
		return "all"
	}
	if r.Count > 0 {
		return strconv.Itoa(r.Count)
	}
	return "all"
}
