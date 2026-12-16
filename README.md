# Pangolin Site for OPNsense ARM64

`os-pangolin` brings the Pangolin Site connector to OPNsense 26.7 on FreeBSD 15 ARM64, including the NanoPi R5C. It runs the current `pangolin up site` command with the embedded Newt engine and exposes an assignable IPv4 WireGuard TUN called `pangolin0`.

## Install from the OPNsense GUI

Add the signed feed once from an OPNsense root shell. This expects OPNsense 26.7 and package ABI `FreeBSD:15:aarch64`.

```sh
sh <<'SH'
set -eu
test "$(pkg config ABI)" = "FreeBSD:15:aarch64"
test "$(opnsense-version -a | awk '{print $1}')" = "26.7"

base=https://alexanderjlynn.github.io/opnsense-pangolin
work=$(mktemp -d)
trap 'rm -rf -- "$work"' EXIT

fetch -o "$work/pangolin.pub" "$base/pangolin.pub"
test "$(sha256 -q "$work/pangolin.pub")" =     "8435a2afc9fe85f820c9d18eab9e7524929d5511d2f8c3cd08248461ff51f01a"
fetch -o "$work/pangolin.conf" "$base/pangolin.conf"

install -d /usr/local/etc/pkg/keys /usr/local/etc/pkg/repos
install -m 0644 "$work/pangolin.pub" /usr/local/etc/pkg/keys/pangolin.pub
install -m 0644 "$work/pangolin.conf" /usr/local/etc/pkg/repos/pangolin.conf
pkg update -r Pangolin
SH
```

1. Open **System → Firmware → Status** and click **Check for updates** to refresh the WebGUI catalogs.
2. Open **System → Firmware → Plugins**. Click **Click to view the community plugins** if needed, search for `os-pangolin`, and select **+** next to the package from **Pangolin**. OPNsense prompts for confirmation before installing community packages.
3. The installed package also appears under **System → Firmware → Packages**. Open **VPN → Pangolin → Settings** to configure your Site.

The v0.1.0 release package uses revision `0.1.0_1` so that pkg can upgrade the earlier local `0.1` preview. Future signed package versions published to the feed appear through **System → Firmware → Updates** after **Check for updates**. The feed contains `os-pangolin` and works alongside the existing OPNsense firmware mirror. To remove the feed, uninstall the plugin from **Plugins** and remove `/usr/local/etc/pkg/repos/pangolin.conf` and `/usr/local/etc/pkg/keys/pangolin.pub`.

## Endpoint and interface design

- Pangolin [1.28.3](https://github.com/fosrl/pangolin/releases/tag/1.28.3) uses `pangolin up site` for the current Site installation flow. [CLI 0.24.3](https://github.com/fosrl/cli/releases/tag/0.24.3) embeds [Newt 1.22.2](https://github.com/fosrl/newt/releases/tag/1.22.2). Upstream publishes FreeBSD binaries for standalone Newt and publishes CLI binaries for Linux, macOS, and Windows. This package builds the Site command for FreeBSD from the pinned CLI and Newt sources. [Pangolin 1.23 announcement](https://pangolin.net/news/1-23-release)
- The Gerbil tunnel continues to use upstream's userspace network stack so Pangolin can relay encrypted client traffic through it. The direct or relayed **client WireGuard tunnel** terminates in userspace WireGuard, and its decrypted IPv4 packets enter FreeBSD on `pangolin0`. This is an assignable layer-3 TUN. Pangolin manages the connection and peers, including the negotiated UDP path. The plugin installs one route for the configured client address pool via the TUN and removes it with the interface.
- Upstream's native-client path skips target enforcement in its proxy stack. The port checks each decrypted packet against the Pangolin client's allowed source, destination and port ranges with upstream's subnet matcher before injecting it into the TUN. Full policy syncs replace existing rules, and a WebSocket disconnect or a blocked Site denies traffic. OPNsense PF rules can restrict the traffic further.
- This version supports direct IPv4 host and CIDR private resources for TCP, UDP and ICMP echo requests. Resources that require address rewriting, TLS or HTTP proxy behavior are excluded from the routed path. Keep public and browser-gateway resources on a separate Site if all ingress on this Site must traverse the assignable interface. The routed path covers client-initiated access and replies. IPv6 resources, exit nodes, and LAN-initiated mesh routing require further work.
- The OPNsense configuration stores the Site credentials. The settings API masks the saved secret, and the service renders its JSON under a root-only runtime directory. Protect OPNsense configuration backups as credentials. The package manages endpoint updates.

## Build from source

Build the Site program with Go 1.26.10 or later. The build can run on an Apple silicon Mac or in FreeBSD.

```sh
sh ./build-endpoint.sh dist
```

On the FreeBSD aarch64 builder, copy the repository and endpoint build directory, then run the packaged build with FreeBSD `make` and `pkg`. The script uses the OPNsense 26.7.11 plugin framework.

```sh
sh ./build-package.sh dist dist
```

For an offline install, use the package and SHA-256 checksum from the [GitHub release](https://github.com/alexanderjlynn/opnsense-pangolin/releases/latest). On the firewall, verify the checksum and install the package with `pkg add /tmp/os-pangolin-0.1.0_1.pkg`. Add the signed feed for WebGUI updates.

## Connect your Pangolin Site

1. Create a **Pangolin Site** in your existing Pangolin dashboard and copy its HTTPS server, Site ID, and Site Secret.
2. In OPNsense, open **VPN → Pangolin → Settings**. Enter the credentials and the IPv4 pool that supplies Pangolin client addresses. Use a pool that avoids the appliance's connected networks and existing routes. Save and apply.
3. In **Interfaces → Assignments**, add **Pangolin Site** (`pangolin0`) and enable the assignment. Pangolin supplies the address, so leave IPv4 and IPv6 configuration types at **None**.
4. In **Firewall → Rules**, on the assigned interface, allow the Pangolin client source addresses and destination hosts or subnets you intend to expose. Define the matching direct private resources and their access permissions in Pangolin. Arrange a return path for the client pool through OPNsense if it is separate from the resource host's normal gateway.

The tunnel status reports whether the service is running and the interface has an IPv4 address while the Gerbil path is healthy. The system log has the connector's connection and route errors. To remove the package, first remove its interface assignment and any associated rules, then run `pkg delete os-pangolin`.

## Compatibility and validation

| Image | OPNsense | FreeBSD package ABI |
| --- | --- | --- |
| NanoPi R5C [v0.1.4](https://github.com/alexanderjlynn/opnsense-r5c/releases/tag/v0.1.4) | 26.7.11p1 | `FreeBSD:15:aarch64` |
| NanoPi R5C v0.1.8 boot-test image | 26.7.11p1 | `FreeBSD:15:aarch64` |

The v0.1.8 boot-test changes cover boot diagnostics, USB storage discovery timing, and sysctl collection. The OPNsense plugin interfaces and package ABI match v0.1.4.

The exact v0.1.4 image passed package install and removal, WebGUI settings and service controls, `pangolin0` assignment, packet policy tests, and TUN route creation and teardown in an ARM64 VM. The checksummed v0.1.8 boot-test image passed the native packet-policy and TUN route tests in a second ARM64 VM. On v0.1.8, pkg verified the public catalog signature and downloaded the package from GitHub Pages. OPNsense listed the package in both Firmware tables and installed it through the GUI. The ARM base mirror stalled in that VM, so the GUI test isolated the Pangolin feed. An actual signed upgrade from `0.1` to `0.1.0_1` preserved saved settings and restarted the enabled service.

Live Site enrollment and direct and relayed client-to-LAN traffic against Pangolin 1.28.3 remain to be verified.

## Validation plan

1. Boot a temporary v0.1.4 disk snapshot in ARM UEFI using UTM/QEMU and VirtIO NICs. Confirm `opnsense-version` and `uname -m`. Build and install the package in the guest, check the VPN menu and interface assignment list, and apply a configuration from the GUI.
2. Exercise the FreeBSD TUN and return-route lifecycle with the test program. Build it with `PANGOLIN_TEST=yes sh ./build-endpoint.sh dist`. On the disposable guest, run `env PANGOLIN_TEST_TUN=yes ./pangolin-arm64.test -test.v -test.run '^TestOPNsense'` as root. The policy test covers unauthorized sources and destinations, port and protocol mismatches, fragmentation, blocked Sites, address rewriting, and removal of resource grants.
3. With a test Site on Pangolin 1.28.3 and a second Pangolin client, verify direct and relayed access to one IPv4 LAN service. Capture decrypted traffic on `pangolin0`. Confirm the intended resource passes with a matching PF rule, another port and an unauthorized client fail, and the flow stops when either policy is revoked.
4. Test service stop, reconnect, reboot, and package removal. Confirm the client-pool route only exists while the TUN is present, the OPNsense assignment survives a restart, and existing routes and LAN/WAN interfaces stay usable. Repeat the live traffic checks on the R5C before using the plugin on a production firewall.
