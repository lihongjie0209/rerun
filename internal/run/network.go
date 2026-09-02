package run

import (
	"strings"

	"github.com/lihongjie0209/rerun/internal/inspect"
)

func appendNetwork(b *builder, c inspect.Container, m modes) {
	hc := c.HostConfig
	net := hc.NetworkMode
	if net != "" && net != "default" && net != "bridge" {
		b.flag("--network", net)
	}

	if !m.containerNet() {
		b.repeat("--add-host", rewriteExtraHosts(hc.ExtraHosts, gatewayIPs(c)))
		b.repeat("--dns", hc.DNS)
		b.repeat("--dns-search", hc.DNSSearch)
		b.repeat("--dns-option", hc.DNSOptions)
	}

	// Only Config.MacAddress is user-specified. NetworkSettings.MacAddress is
	// assigned at runtime and must not be replayed into docker run.
	if c.Config.MacAddress != "" && !m.containerNet() {
		b.flag("--mac-address", c.Config.MacAddress)
	}

	appendNetworkEndpoints(b, c, net)
}

func appendNetworkEndpoints(b *builder, c inspect.Container, netMode string) {
	nets := c.NetworkSettings.Networks
	if len(nets) == 0 {
		return
	}

	primary := netMode
	if primary == "" || primary == "default" {
		primary = "bridge"
	}

	// docker run accepts one --network; extra attachments are not expressible.
	ep := nets[primary]
	if ep == nil {
		for _, name := range sortedKeys(nets) {
			if name == "bridge" || name == "host" || name == "none" {
				continue
			}
			ep = nets[name]
			if netMode == "" || netMode == "default" || netMode == "bridge" {
				b.flag("--network", name)
			}
			break
		}
	}
	if ep == nil {
		return
	}

	if ep.IPAMConfig != nil {
		b.flag("--ip", ep.IPAMConfig.IPv4Address)
		b.flag("--ip6", ep.IPAMConfig.IPv6Address)
		b.repeat("--link-local-ip", ep.IPAMConfig.LinkLocalIPs)
	}

	name := strings.TrimPrefix(c.Name, "/")
	shortID := shortHash(c.ID)
	for _, a := range ep.Aliases {
		if a == "" || a == name || a == shortID || a == c.Config.Hostname {
			continue
		}
		b.flag("--network-alias", a)
	}
}

func shortHash(id string) string {
	id = strings.TrimPrefix(id, "sha256:")
	if len(id) > 12 {
		return id[:12]
	}
	return id
}

func appendPorts(b *builder, c inspect.Container, m modes) {
	hc := c.HostConfig
	if m.containerNet() {
		return
	}

	if hc.PublishAllPorts {
		b.word("-P")
	}

	bindings := resolvePortBindings(hc.PortBindings, c.NetworkSettings.Ports)
	for _, containerPort := range sortedKeys(bindings) {
		for _, pb := range bindings[containerPort] {
			b.flag("-p", publishSpec(pb, containerPort))
		}
	}

	published := make(map[string]struct{}, len(bindings))
	for p := range bindings {
		published[p] = struct{}{}
	}
	for _, p := range sortedKeys(c.Config.ExposedPorts) {
		if _, ok := published[p]; ok {
			continue
		}
		b.flag("--expose", p)
	}

	b.repeat("--link", normalizeLinks(hc.Links))
}

func resolvePortBindings(configured, allocated map[string][]inspect.PortBinding) map[string][]inspect.PortBinding {
	if len(configured) == 0 {
		return configured
	}
	out := make(map[string][]inspect.PortBinding, len(configured))
	for port, pbs := range configured {
		used := 0
		filled := make([]inspect.PortBinding, 0, len(pbs))
		for _, pb := range pbs {
			if pb.HostPort != "" && pb.HostPort != "0" {
				filled = append(filled, pb)
				continue
			}
			hostPort, next := allocatedHostPort(allocated[port], used)
			used = next
			np := pb
			if hostPort != "" {
				np.HostPort = hostPort
			}
			filled = append(filled, np)
		}
		out[port] = filled
	}
	return out
}

func allocatedHostPort(alloc []inspect.PortBinding, start int) (string, int) {
	for i := start; i < len(alloc); i++ {
		if alloc[i].HostPort == "" || alloc[i].HostIP == "::" {
			continue
		}
		return alloc[i].HostPort, i + 1
	}
	for i := start; i < len(alloc); i++ {
		if alloc[i].HostPort != "" {
			return alloc[i].HostPort, i + 1
		}
	}
	return "", start
}

func publishSpec(pb inspect.PortBinding, containerPort string) string {
	hostPort := pb.HostPort
	hostIP := pb.HostIP
	if hostIP == "0.0.0.0" {
		hostIP = ""
	}
	if hostIP != "" {
		if looksLikeIPv6(hostIP) && !strings.HasPrefix(hostIP, "[") {
			hostIP = "[" + hostIP + "]"
		}
		return hostIP + ":" + hostPort + ":" + containerPort
	}
	if hostPort != "" {
		return hostPort + ":" + containerPort
	}
	return containerPort
}

func looksLikeIPv6(ip string) bool {
	return strings.Contains(ip, ":")
}

func normalizeLinks(links []string) []string {
	if len(links) == 0 {
		return nil
	}
	out := make([]string, 0, len(links))
	for _, link := range links {
		parts := strings.SplitN(link, ":", 2)
		left := baseName(parts[0])
		if len(parts) == 1 {
			out = append(out, left)
			continue
		}
		out = append(out, left+":"+baseName(parts[1]))
	}
	return out
}

func baseName(s string) string {
	s = strings.TrimPrefix(s, "/")
	if i := strings.LastIndexByte(s, '/'); i >= 0 {
		return s[i+1:]
	}
	return s
}

func gatewayIPs(c inspect.Container) map[string]struct{} {
	out := make(map[string]struct{})
	for _, ep := range c.NetworkSettings.Networks {
		if ep == nil {
			continue
		}
		if ep.Gateway != "" {
			out[ep.Gateway] = struct{}{}
		}
		if ep.IPv6Gateway != "" {
			out[ep.IPv6Gateway] = struct{}{}
		}
	}
	return out
}

func hostGatewayName(name string) bool {
	switch name {
	case "host.docker.internal", "gateway.docker.internal", "host.containers.internal":
		return true
	default:
		return false
	}
}

func rewriteExtraHosts(hosts []string, gateways map[string]struct{}) []string {
	if len(hosts) == 0 {
		return hosts
	}
	out := make([]string, 0, len(hosts))
	for _, h := range hosts {
		name, ip, ok := strings.Cut(h, ":")
		if !ok || ip == "" {
			out = append(out, h)
			continue
		}
		if hostGatewayName(name) {
			if _, match := gateways[ip]; match {
				out = append(out, name+":host-gateway")
				continue
			}
		}
		out = append(out, h)
	}
	return out
}
