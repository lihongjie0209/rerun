package run

import "github.com/lihongjie0209/rerun/internal/inspect"

func appendLogging(b *builder, c inspect.Container) {
	lc := c.HostConfig.LogConfig
	if lc.Type != "" && lc.Type != "json-file" {
		b.flag("--log-driver", lc.Type)
	}
	for _, k := range sortedKeys(lc.Config) {
		b.kv("--log-opt", k, lc.Config[k])
	}
}
