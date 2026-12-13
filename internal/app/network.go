package app

import (
	"context"
	"net"
	"sort"
	"strings"
	"time"

	"github.com/artykzxc/quiz-nexus/internal/live"
)

func classify(n net.Interface) (int, string) {
	name := strings.ToLower(n.Name)
	if n.Flags&net.FlagPointToPoint != 0 || strings.Contains(name, "vpn") {
		return 4, "virtual"
	}
	for _, prefix := range []string{"docker", "br-", "veth", "virbr", "vmnet", "vbox", "vethernet", "tun", "tap", "wg", "tailscale", "zt", "hamachi", "podman"} {
		if strings.HasPrefix(name, prefix) {
			return 4, "virtual"
		}
	}
	if strings.HasPrefix(name, "wl") || strings.Contains(name, "wi-fi") || strings.Contains(name, "wifi") {
		return 0, "wifi"
	}
	if strings.HasPrefix(name, "en") || strings.HasPrefix(name, "eth") {
		return 1, "ethernet"
	}
	return 2, "lan"
}

func discover(addr net.Addr) []live.Network {
	host, port, _ := net.SplitHostPort(addr.String())
	url := func(ip string) string { return "http://" + net.JoinHostPort(ip, port) }
	if !net.ParseIP(host).IsUnspecified() {
		return []live.Network{{Address: url(host), Label: host, Kind: "lan"}}
	}
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil
	}
	sort.Slice(interfaces, func(i, j int) bool {
		a, _ := classify(interfaces[i])
		b, _ := classify(interfaces[j])
		if a == b {
			return interfaces[i].Name < interfaces[j].Name
		}
		return a < b
	})
	var networks, virtual []live.Network
	for _, n := range interfaces {
		if n.Flags&net.FlagUp == 0 || n.Flags&net.FlagLoopback != 0 {
			continue
		}
		_, kind := classify(n)
		addrs, err := n.Addrs()
		if err != nil {
			continue
		}
		sort.Slice(addrs, func(i, j int) bool { return addrs[i].String() < addrs[j].String() })
		for _, a := range addrs {
			ip, _, err := net.ParseCIDR(a.String())
			if err != nil || ip.To4() == nil || !ip.IsPrivate() {
				continue
			}
			label := n.Name
			if kind == "wifi" {
				label = "Wi-Fi"
			} else if kind == "ethernet" {
				label = "Ethernet"
			}
			choice := live.Network{Address: url(ip.String()), Label: label + " · " + ip.String(), Kind: kind}
			if kind == "virtual" {
				virtual = append(virtual, choice)
			} else {
				networks = append(networks, choice)
			}
		}
	}
	networks = append(networks, live.Network{Address: url("127.0.0.1"), Label: "Этот компьютер", Kind: "local"})
	return append(networks, virtual...)
}

func monitor(ctx context.Context, room *live.Room, addr net.Addr) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			room.UpdateNetworks(discover(addr))
		}
	}
}
