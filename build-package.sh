#!/bin/sh
set -eu

if [ "$#" -ne 2 ]; then
    echo "Usage: $0 ENDPOINT_BUILD_DIRECTORY OUTPUT_DIRECTORY" >&2
    exit 64
fi
if [ "$(uname -s)" != FreeBSD ] || [ "$(uname -p)" != aarch64 ]; then
    echo 'Package creation requires FreeBSD aarch64 and pkg.' >&2
    exit 1
fi

here=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
. "$here/sources.sh"
bin=$(CDPATH= cd -- "$1" && pwd)
mkdir -p -- "$2"
out=$(CDPATH= cd -- "$2" && pwd)
work=$(mktemp -d)
trap 'rm -rf -- "$work"' EXIT
trap 'exit 1' HUP INT TERM

if ! file -b "$bin/pangolin" | grep -q 'ARM aarch64.*FreeBSD'; then
    echo 'Expected the FreeBSD ARM64 endpoint from build-endpoint.sh.' >&2
    exit 1
fi
verified_archive "$out/plugins-$PLUGINS_VERSION.tar.gz" \
    "https://codeload.github.com/opnsense/plugins/tar.gz/refs/tags/$PLUGINS_VERSION" \
    8d512d837b39f58d2e9028fa04a19a743ab264f078fd9d88c4af60348b7a27f2
tar -xf "$out/plugins-$PLUGINS_VERSION.tar.gz" -C "$work" \
    "plugins-$PLUGINS_VERSION/Mk" "plugins-$PLUGINS_VERSION/Templates"
root="$work/plugins-$PLUGINS_VERSION"
plugin="$root/security/pangolin"
mkdir -p "$plugin"
cp -Rp "$here/plugin/." "$plugin/"
install -d "$plugin/src/libexec" "$plugin/src/share/licenses/os-pangolin"
install -m 0555 "$bin/pangolin" "$plugin/src/libexec/pangolin"
install -m 0444 "$bin/LICENSE.pangolin-cli" "$bin/LICENSE.newt" "$plugin/src/share/licenses/os-pangolin/"
make -C "$plugin" PLUGIN_ABI=26.7 PKGDIR="$out" package
