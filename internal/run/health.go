package run

import (
	"strconv"
	"strings"

	"github.com/lihongjie0209/rerun/internal/inspect"
)

func appendHealth(b *builder, c inspect.Container) {
	h := c.Config.Healthcheck
	if h == nil || len(h.Test) == 0 {
		return
	}
	if len(h.Test) == 1 && strings.EqualFold(h.Test[0], "NONE") {
		b.word("--no-healthcheck")
		return
	}

	cmd := healthCmd(h.Test)
	if cmd != "" {
		b.flag("--health-cmd", cmd)
	}
	if d := formatDuration(h.Interval); d != "" {
		b.flag("--health-interval", d)
	}
	if d := formatDuration(h.Timeout); d != "" {
		b.flag("--health-timeout", d)
	}
	if d := formatDuration(h.StartPeriod); d != "" {
		b.flag("--health-start-period", d)
	}
	if d := formatDuration(h.StartInterval); d != "" {
		b.flag("--health-start-interval", d)
	}
	if h.Retries > 0 {
		b.flag("--health-retries", strconv.Itoa(h.Retries))
	}
}

func healthCmd(test []string) string {
	if len(test) == 0 {
		return ""
	}
	kind := strings.ToUpper(test[0])
	switch kind {
	case "NONE":
		return ""
	case "CMD-SHELL":
		if len(test) > 1 {
			return strings.Join(test[1:], " ")
		}
		return ""
	case "CMD":
		return strings.Join(quoteEach(test[1:]), " ")
	default:
		return strings.Join(quoteEach(test), " ")
	}
}

func quoteEach(ss []string) []string {
	out := make([]string, len(ss))
	for i, s := range ss {
		out[i] = quote(s)
	}
	return out
}
