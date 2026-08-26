package run

import (
	"slices"

	"github.com/lihongjie0209/rerun/internal/inspect"
)

func subtractImageDefaults(c inspect.Container, img *inspect.Image) inspect.Container {
	if img == nil {
		return c
	}
	ic := img.Config
	c.Config.Env = subtractStrings(c.Config.Env, ic.Env)
	c.Config.Labels = subtractMatchingMap(c.Config.Labels, ic.Labels)
	if stringListEqual(c.Config.Entrypoint, ic.Entrypoint) {
		c.Config.Entrypoint = nil
	}
	if stringListEqual(c.Config.Cmd, ic.Cmd) {
		c.Config.Cmd = nil
	}
	if c.Config.User == ic.User {
		c.Config.User = ""
	}
	if c.Config.WorkingDir == ic.WorkingDir {
		c.Config.WorkingDir = ""
	}
	if healthEqual(c.Config.Healthcheck, ic.Healthcheck) {
		c.Config.Healthcheck = nil
	}
	c.Config.ExposedPorts = subtractPortSet(c.Config.ExposedPorts, ic.ExposedPorts)
	return c
}

func subtractStrings(have, drop []string) []string {
	if len(have) == 0 || len(drop) == 0 {
		return have
	}
	skip := make(map[string]struct{}, len(drop))
	for _, s := range drop {
		skip[s] = struct{}{}
	}
	out := make([]string, 0, len(have))
	for _, s := range have {
		if _, ok := skip[s]; ok {
			continue
		}
		out = append(out, s)
	}
	return out
}

func subtractMatchingMap(have, drop map[string]string) map[string]string {
	if len(have) == 0 {
		return have
	}
	out := make(map[string]string, len(have))
	for k, v := range have {
		if dv, ok := drop[k]; ok && dv == v {
			continue
		}
		out[k] = v
	}
	return out
}

func subtractPortSet(have, drop map[string]struct{}) map[string]struct{} {
	if len(have) == 0 {
		return have
	}
	out := make(map[string]struct{}, len(have))
	for k := range have {
		if _, ok := drop[k]; ok {
			continue
		}
		out[k] = struct{}{}
	}
	return out
}

func stringListEqual(a, b inspect.StringList) bool {
	if len(a) == 0 && len(b) == 0 {
		return true
	}
	return slices.Equal([]string(a), []string(b))
}

func healthEqual(a, b *inspect.HealthConfig) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	if !slices.Equal(a.Test, b.Test) {
		return false
	}
	return a.Interval == b.Interval &&
		a.Timeout == b.Timeout &&
		a.StartPeriod == b.StartPeriod &&
		a.StartInterval == b.StartInterval &&
		a.Retries == b.Retries
}
