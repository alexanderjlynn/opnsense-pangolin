package clients

import (
	"encoding/binary"
	"fmt"
	"net/netip"
	"os"
	"os/exec"
	"sync/atomic"

	"github.com/fosrl/newt/logger"
	"github.com/fosrl/newt/netstack2"
	"github.com/fosrl/newt/util"
	"github.com/fosrl/newt/wgtester"
	"golang.zx2c4.com/wireguard/device"
	"golang.zx2c4.com/wireguard/tun"
	"gvisor.dev/gvisor/pkg/tcpip"
	"gvisor.dev/gvisor/pkg/tcpip/header"
)

// routedClientTUN checks Pangolin's private-resource policy on each decrypted
// packet before injecting it into the FreeBSD stack. PF can restrict it further.
type routedClientTUN struct {
	tun.Device
	rules   *netstack2.SubnetLookup
	clients netip.Prefix
	blocked func() bool
	epoch   atomic.Uint64
}

func (t *routedClientTUN) Write(bufs [][]byte, offset int) (int, error) {
	for i, b := range bufs {
		if offset > len(b) || !t.permits(b[offset:]) {
			continue
		}
		if _, err := t.Device.Write(bufs[i:i+1], offset); err != nil {
			return i, err
		}
	}
	return len(bufs), nil
}

func (t *routedClientTUN) permits(packet []byte) bool {
	// Fixed IPv4 header only. Discard fragmentation before inspecting L4.
	if t.blocked() || len(packet) < 20 || packet[0] != 0x45 ||
		int(binary.BigEndian.Uint16(packet[2:4])) != len(packet) ||
		binary.BigEndian.Uint16(packet[6:8])&0xbfff != 0 {
		return false
	}
	source := netip.AddrFrom4([4]byte(packet[12:16]))
	destination := netip.AddrFrom4([4]byte(packet[16:20]))
	if !t.clients.Contains(source) || !destination.IsGlobalUnicast() ||
		destination.IsLoopback() || destination.IsLinkLocalUnicast() {
		return false
	}

	proto := tcpip.TransportProtocolNumber(packet[9])
	var port uint16
	switch proto {
	case header.TCPProtocolNumber:
		if len(packet) < 40 {
			return false
		}
		port = binary.BigEndian.Uint16(packet[22:24])
	case header.UDPProtocolNumber:
		if len(packet) < 28 {
			return false
		}
		port = binary.BigEndian.Uint16(packet[22:24])
	case header.ICMPv4ProtocolNumber:
		// Restrict this path to echo requests. PF handles return traffic.
		if len(packet) < 28 || packet[20] != 8 || packet[21] != 0 {
			return false
		}
	default:
		return false
	}

	rule := t.rules.Match(source, destination, port, proto)
	if rule == nil || rule.DestPrefix.Bits() == 0 || rule.Protocol != "" ||
		len(rule.HTTPTargets) != 0 || rule.TLSCert != "" || rule.TLSKey != "" {
		return false
	}
	return rule.RewriteTo == "" || rule.RewriteTo == rule.DestPrefix.String() ||
		(rule.DestPrefix.IsSingleIP() && rule.RewriteTo == rule.DestPrefix.Addr().String())
}

func routedRules(targets []Target) []netstack2.SubnetRule {
	var rules []netstack2.SubnetRule
	for _, target := range targets {
		dst, err := netip.ParsePrefix(target.DestPrefix)
		if err != nil || !dst.Addr().Is4() || dst.Bits() == 0 {
			continue
		}
		ports := make([]netstack2.PortRange, 0, len(target.PortRange))
		for _, p := range target.PortRange {
			ports = append(ports, netstack2.PortRange{Min: p.Min, Max: p.Max, Protocol: p.Protocol})
		}
		for _, rawSource := range resolveSourcePrefixes(target) {
			src, err := netip.ParsePrefix(rawSource)
			if err != nil || !src.Addr().Is4() {
				continue
			}
			rules = append(rules, netstack2.SubnetRule{
				SourcePrefix: src, DestPrefix: dst, ResourceId: target.ResourceId,
				PortRanges: ports, DisableIcmp: target.DisableIcmp, RewriteTo: target.RewriteTo,
				Protocol: target.Protocol, HTTPTargets: target.HTTPTargets,
				TLSCert: target.TLSCert, TLSKey: target.TLSKey,
			})
		}
	}
	return rules
}

func (s *WireGuardService) replaceRoutedPolicy(targets []Target) bool {
	t, ok := s.tun.(*routedClientTUN)
	if !ok {
		return false
	}
	epoch, connected := s.client.ConnectionEpoch()
	if connected {
		t.rules.ReplaceAll(routedRules(targets))
		t.epoch.Store(epoch)
	}
	return true
}

func (s *WireGuardService) routedPolicy() *netstack2.SubnetLookup {
	if t, ok := s.tun.(*routedClientTUN); ok {
		return t.rules
	}
	return nil
}

// ensureRoutedInterface runs under the service mutex. The client TUN survives
// control-plane reconnects so interface assignments and firewall rules persist.
func (s *WireGuardService) ensureRoutedInterface(address netip.Addr) error {
	if !address.Is4() || !address.IsGlobalUnicast() {
		return fmt.Errorf("invalid IPv4 tunnel address %s", address)
	}
	if s.tun != nil {
		if _, ok := s.tun.(*routedClientTUN); ok && address.String() == s.TunnelIP {
			return nil
		}
		return fmt.Errorf("the site tunnel address changed, restart the Pangolin service")
	}

	clients, err := netip.ParsePrefix(os.Getenv("OPNSENSE_PANGOLIN_CLIENTS"))
	if err != nil || !clients.Addr().Is4() || clients.Bits() == 0 || clients != clients.Masked() {
		return fmt.Errorf("the Pangolin client network must be a canonical IPv4 CIDR")
	}
	native, err := tun.CreateTUN(s.interfaceName, s.mtu)
	if err != nil {
		return err
	}
	routed := &routedClientTUN{
		Device: native, rules: netstack2.NewSubnetLookup(), clients: clients,
	}
	routed.blocked = func() bool {
		epoch, connected := s.client.ConnectionEpoch()
		return !connected || epoch != routed.epoch.Load() || s.blocked.Load()
	}
	name, err := routed.Name()
	if err != nil || name != s.interfaceName {
		routed.Close()
		return fmt.Errorf("could not verify the Pangolin TUN name")
	}

	if out, err := configureRoutedNetwork(name, address, clients); err != nil {
		routed.Close()
		return fmt.Errorf("configuring %s: %w (%s)", name, err, out)
	}

	wg := device.NewDevice(routed, s.sharedBind, device.NewLogger(device.LogLevelSilent, "client-wireguard: "))
	if err := wg.IpcSet("private_key=" + util.FixKey(s.key.String())); err != nil {
		wg.Close()
		return err
	}
	if err := wg.Up(); err != nil {
		wg.Close()
		return err
	}

	s.tun = routed
	s.device = wg
	s.TunnelIP = address.String()
	s.wgTesterServer = wgtester.NewServer("0.0.0.0", s.Port, s.newtId)
	if err := s.wgTesterServer.Start(); err != nil {
		logger.Warn("Starting client path tester: %v", err)
	}
	logger.Info("Pangolin client tunnel ready on %s (%s)", name, address)
	return nil
}

func configureRoutedNetwork(name string, address netip.Addr, clients netip.Prefix) ([]byte, error) {
	// Keep the address and the peer route independent. Pangolin can assign
	// the site a host address outside the organization-wide client pool.
	for _, args := range [][]string{
		{"/sbin/ifconfig", name, "group", "pangolinsite"},
		{"/sbin/ifconfig", name, "inet", address.String() + "/32", "up"},
		{"/sbin/route", "-n", "add", "-inet", clients.String(), "-interface", name},
	} {
		if out, err := exec.Command(args[0], args[1:]...).CombinedOutput(); err != nil {
			return out, fmt.Errorf("%s: %w", args[0], err)
		}
	}

	return nil, nil
}
