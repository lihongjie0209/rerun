package run

import "github.com/lihongjie0209/rerun/internal/inspect"

func appendEnvLabels(b *builder, c inspect.Container) {
	b.repeat("-e", c.Config.Env)
	for _, k := range sortedKeys(c.Config.Labels) {
		b.kv("-l", k, c.Config.Labels[k])
	}
	for _, k := range sortedKeys(c.HostConfig.Annotations) {
		b.kv("--annotation", k, c.HostConfig.Annotations[k])
	}
}
