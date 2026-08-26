package run

import "github.com/lihongjie0209/rerun/internal/inspect"

func appendEntrypointImageCmd(b *builder, c inspect.Container) {
	ep := c.Config.Entrypoint
	cmd := append([]string(nil), c.Config.Cmd...)

	switch {
	case ep == nil:
		// image default
	case len(ep) == 0:
		b.flagKeepEmpty("--entrypoint", "")
	default:
		b.flag("--entrypoint", ep[0])
		if len(ep) > 1 {
			cmd = append(ep[1:], cmd...)
		}
	}

	image := c.Config.Image
	if image == "" {
		image = c.Image
	}
	b.word(quote(image))

	for _, arg := range cmd {
		b.word(quote(arg))
	}
}
