package run

import (
	"strconv"
	"strings"

	"github.com/lihongjie0209/rerun/internal/inspect"
)

func appendResources(b *builder, c inspect.Container) {
	hc := c.HostConfig
	if hc.Memory > 0 {
		b.flag("-m", formatBytes(hc.Memory))
	}
	if hc.MemoryReservation > 0 {
		b.flag("--memory-reservation", formatBytes(hc.MemoryReservation))
	}
	if hc.MemorySwap != 0 && !(hc.Memory > 0 && hc.MemorySwap == 2*hc.Memory) {
		b.flag("--memory-swap", formatBytes(hc.MemorySwap))
	}
	if hc.MemorySwappiness != nil && *hc.MemorySwappiness >= 0 {
		b.flag("--memory-swappiness", strconv.FormatInt(*hc.MemorySwappiness, 10))
	}
	if hc.NanoCPUs > 0 {
		b.flag("--cpus", formatNanoCPUs(hc.NanoCPUs))
	}
	if hc.CPUShares > 0 {
		b.flag("--cpu-shares", strconv.FormatInt(hc.CPUShares, 10))
	}
	if hc.CPUPeriod > 0 {
		b.flag("--cpu-period", strconv.FormatInt(hc.CPUPeriod, 10))
	}
	if hc.CPUQuota > 0 {
		b.flag("--cpu-quota", strconv.FormatInt(hc.CPUQuota, 10))
	}
	if hc.CPURealtimePeriod > 0 {
		b.flag("--cpu-rt-period", strconv.FormatInt(hc.CPURealtimePeriod, 10))
	}
	if hc.CPURealtimeRuntime > 0 {
		b.flag("--cpu-rt-runtime", strconv.FormatInt(hc.CPURealtimeRuntime, 10))
	}
	b.flag("--cpuset-cpus", hc.CpusetCpus)
	b.flag("--cpuset-mems", hc.CpusetMems)
	if hc.PidsLimit != nil && *hc.PidsLimit != 0 {
		b.flag("--pids-limit", strconv.FormatInt(*hc.PidsLimit, 10))
	}
	if hc.BlkioWeight > 0 {
		b.flag("--blkio-weight", strconv.FormatUint(uint64(hc.BlkioWeight), 10))
	}
	for _, d := range hc.BlkioWeightDevice {
		b.flag("--blkio-weight-device", d.Path+":"+strconv.FormatUint(uint64(d.Weight), 10))
	}
	appendThrottle(b, "--device-read-bps", hc.BlkioDeviceReadBps)
	appendThrottle(b, "--device-write-bps", hc.BlkioDeviceWriteBps)
	appendThrottle(b, "--device-read-iops", hc.BlkioDeviceReadIOps)
	appendThrottle(b, "--device-write-iops", hc.BlkioDeviceWriteIOps)
	if hc.OomKillDisable != nil && *hc.OomKillDisable {
		b.word("--oom-kill-disable")
	}
	if hc.OomScoreAdj != 0 {
		b.flag("--oom-score-adj", strconv.Itoa(hc.OomScoreAdj))
	}
	for _, u := range hc.Ulimits {
		b.flag("--ulimit", formatUlimit(u.Name, u.Soft, u.Hard))
	}
	for _, k := range sortedKeys(hc.Sysctls) {
		b.kv("--sysctl", k, hc.Sysctls[k])
	}
	if hc.CPUCount > 0 {
		b.flag("--cpu-count", strconv.FormatInt(hc.CPUCount, 10))
	}
	if hc.CPUPercent > 0 {
		b.flag("--cpu-percent", strconv.FormatInt(hc.CPUPercent, 10))
	}
	if hc.IOMaximumBandwidth > 0 {
		b.flag("--io-maxbandwidth", strconv.FormatUint(hc.IOMaximumBandwidth, 10))
	}
	if hc.IOMaximumIOps > 0 {
		b.flag("--io-maxiops", strconv.FormatUint(hc.IOMaximumIOps, 10))
	}
}

func appendThrottle(b *builder, flag string, devices []inspect.ThrottleDevice) {
	for _, d := range devices {
		rate := strconv.FormatUint(d.Rate, 10)
		if strings.HasSuffix(flag, "bps") {
			rate = strconv.FormatUint(d.Rate, 10)
		}
		b.flag(flag, d.Path+":"+rate)
	}
}
