package run

import (
	"strings"

	"github.com/lihongjie0209/rerun/internal/inspect"
)

func extraNetworkConnects(c inspect.Container, opt Options) []string {
	target := strings.TrimPrefix(c.Name, "/")
	if opt.OmitName || target == "" {
		target = strings.TrimPrefix(c.ID, "sha256:")
	}
	if target == "" {
		return nil
	}
	nets := c.NetworkSettings.Networks
	if len(nets) == 0 {
		return nil
	}
	primary := primaryNetworkName(c)
	out := make([]string, 0)
	for _, netName := range sortedKeys(nets) {
		if netName == primary || netName == "host" || netName == "none" {
			continue
		}
		out = append(out, networkConnectLine(netName, target, c, nets[netName]))
	}
	return out
}

func primaryNetworkName(c inspect.Container) string {
	net := c.HostConfig.NetworkMode
	if net == "" || net == "default" {
		net = "bridge"
	}
	if _, ok := c.NetworkSettings.Networks[net]; ok {
		return net
	}
	for _, name := range sortedKeys(c.NetworkSettings.Networks) {
		if name == "bridge" || name == "host" || name == "none" {
			continue
		}
		return name
	}
	return net
}

func networkConnectLine(netName, container string, c inspect.Container, ep *inspect.EndpointSettings) string {
	b := &builder{}
	b.word("docker")
	b.word("network")
	b.word("connect")
	if ep != nil && ep.IPAMConfig != nil {
		b.flag("--ip", ep.IPAMConfig.IPv4Address)
		b.flag("--ip6", ep.IPAMConfig.IPv6Address)
	}
	if ep != nil {
		name := strings.TrimPrefix(c.Name, "/")
		shortID := shortHash(c.ID)
		for _, a := range ep.Aliases {
			if a == "" || a == name || a == shortID || a == c.Config.Hostname {
				continue
			}
			b.flag("--alias", a)
		}
	}
	b.word(quote(netName))
	b.word(quote(container))
	return b.String(false)
}
