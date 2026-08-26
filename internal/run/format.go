package run

import (
	"strconv"
	"time"
)

const (
	defaultShmSize     = int64(64 * 1024 * 1024) // 64MiB, docker default
	defaultStopTimeout = 10                      // docker default, seconds
)

func formatBytes(n int64) string {
	if n < 0 {
		return strconv.FormatInt(n, 10)
	}
	units := []struct {
		size   int64
		suffix string
	}{
		{1 << 30, "g"},
		{1 << 20, "m"},
		{1 << 10, "k"},
	}
	for _, u := range units {
		if n >= u.size && n%u.size == 0 {
			return strconv.FormatInt(n/u.size, 10) + u.suffix
		}
	}
	return strconv.FormatInt(n, 10)
}

func formatNanoCPUs(n int64) string {
	if n%1_000_000_000 == 0 {
		return strconv.FormatInt(n/1_000_000_000, 10)
	}
	v := float64(n) / 1e9
	return strconv.FormatFloat(v, 'f', -1, 64)
}

func formatDuration(ns int64) string {
	if ns <= 0 {
		return ""
	}
	d := time.Duration(ns)
	switch {
	case d%time.Hour == 0:
		return strconv.FormatInt(int64(d/time.Hour), 10) + "h"
	case d%time.Minute == 0:
		return strconv.FormatInt(int64(d/time.Minute), 10) + "m"
	case d%time.Second == 0:
		return strconv.FormatInt(int64(d/time.Second), 10) + "s"
	case d%time.Millisecond == 0:
		return strconv.FormatInt(int64(d/time.Millisecond), 10) + "ms"
	default:
		return strconv.FormatInt(ns, 10) + "ns"
	}
}

func formatUlimit(name string, soft, hard int64) string {
	return name + "=" + strconv.FormatInt(soft, 10) + ":" + strconv.FormatInt(hard, 10)
}
