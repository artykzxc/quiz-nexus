package app

import (
	"net"
	"testing"
)

func TestNetworkRanking(t *testing.T) {
	for _, name := range []string{"wlp2s0", "Wi-Fi", "WLAN"} {
		priority, kind := classify(net.Interface{Name: name})
		if priority != 0 || kind != "wifi" {
			t.Fatal(name)
		}
	}
	for _, name := range []string{"docker0", "vEthernet", "WireGuard VPN", "veth1", "br-abc", "tun0"} {
		_, kind := classify(net.Interface{Name: name})
		if kind != "virtual" {
			t.Fatal(name)
		}
	}
}
