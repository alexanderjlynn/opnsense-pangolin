package clients

import (
	"encoding/binary"
	"net/netip"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"

	"github.com/fosrl/newt/netstack2"
	"golang.zx2c4.com/wireguard/tun"
)

func TestOPNsenseResourcePolicy(t *testing.T) {
	blocked := false
	routed := &routedClientTUN{
		rules: netstack2.NewSubnetLookup(), clients: netip.MustParsePrefix("100.120.0.0/16"),
		blocked: func() bool { return blocked },
	}
	target := Target{
		SourcePrefix: "100.120.0.2/32", DestPrefix: "192.0.2.4/32", DisableIcmp: true,
		PortRange: []PortRange{{Min: 443, Max: 443, Protocol: "tcp"}}, ResourceId: 42,
	}
	packet := make([]byte, 40)
	packet[0] = 0x45
	binary.BigEndian.PutUint16(packet[2:4], uint16(len(packet)))
	packet[9] = 6
	copy(packet[12:16], []byte{100, 120, 0, 2})
	copy(packet[16:20], []byte{192, 0, 2, 4})
	binary.BigEndian.PutUint16(packet[22:24], 443)

	if routed.permits(packet) {
		t.Fatal("accepted before receiving any resource policy")
	}
	routed.rules.ReplaceAll(routedRules([]Target{target}))
	if !routed.permits(packet) {
		t.Fatal("rejected permitted direct resource")
	}
	for _, change := range []struct {
		name  string
		index int
		value byte
	}{
		{"different peer", 15, 3},
		{"different destination", 19, 5},
		{"different port", 23, 188},
		{"different protocol", 9, 17},
		{"fragment", 6, 0x20},
		{"IPv4 options", 0, 0x46},
	} {
		t.Run(change.name, func(t *testing.T) {
			changed := append([]byte(nil), packet...)
			changed[change.index] = change.value
			if routed.permits(changed) {
				t.Fatal("accepted disallowed packet")
			}
		})
	}
	blocked = true
	if routed.permits(packet) {
		t.Fatal("accepted while the site was blocked")
	}
	blocked = false
	target.RewriteTo = "192.0.2.5"
	routed.rules.ReplaceAll(routedRules([]Target{target}))
	if routed.permits(packet) {
		t.Fatal("accepted a resource requiring address rewriting")
	}
	routed.rules.RemoveSubnet(netip.MustParsePrefix(target.SourcePrefix), netip.MustParsePrefix(target.DestPrefix), target.ResourceId)
	if routed.permits(packet) {
		t.Fatal("accepted after policy removal")
	}
}

func TestOPNsenseFreeBSDTunRoute(t *testing.T) {
	if runtime.GOOS != "freebsd" || os.Getenv("PANGOLIN_TEST_TUN") != "yes" || os.Geteuid() != 0 {
		t.Skip("run in a disposable FreeBSD guest with PANGOLIN_TEST_TUN=yes as root")
	}

	dev, err := tun.CreateTUN("pgtest0", 1280)
	if err != nil {
		t.Fatal(err)
	}
	defer dev.Close()
	if out, err := configureRoutedNetwork("pgtest0", netip.MustParseAddr("192.0.2.40"), netip.MustParsePrefix("198.51.100.0/24")); err != nil {
		t.Fatalf("configure tunnel: %v (%s)", err, out)
	}
	out, err := exec.Command("/sbin/route", "-n", "get", "-inet", "198.51.100.1").CombinedOutput()
	if err != nil || !strings.Contains(string(out), "interface: pgtest0") {
		t.Fatalf("route lookup did not select pgtest0: %v (%s)", err, out)
	}
	if err := dev.Close(); err != nil {
		t.Fatal(err)
	}
	out, _ = exec.Command("/sbin/route", "-n", "get", "-inet", "198.51.100.1").CombinedOutput()
	if strings.Contains(string(out), "interface: pgtest0") {
		t.Fatalf("route still uses removed interface: %s", out)
	}
}
