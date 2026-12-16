#!/bin/sh
# Stage a signed GitHub Pages snapshot from an ARM64 OPNsense package.
set -eu

if [ "$#" -ne 3 ]; then
    echo "Usage: $0 OS_PANGOLIN_PKG SIGNING_KEY NEW_SITE_DIRECTORY" >&2
    exit 64
fi

here=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
package=$1
key=$2
site=$3
abi=FreeBSD:15:aarch64
version=$(pkg query -F "$package" '%v')
case "$version" in
    ''|*[!0-9._]*) echo 'Unexpected package version.' >&2; exit 1 ;;
esac
if [ "$(pkg query -F "$package" '%n %q')" != "os-pangolin $abi" ]; then
    echo "Expected an os-pangolin package for $abi." >&2
    exit 1
fi

work=$(mktemp -d)
trap 'rm -rf -- "$work"' EXIT
trap 'exit 1' HUP INT TERM
openssl pkey -in "$key" -pubout -out "$work/pangolin.pub"
if ! cmp -s "$work/pangolin.pub" "$here/pangolin.pub"; then
    echo 'The signing key must match the published Pangolin public key.' >&2
    exit 1
fi

mkdir -- "$site"
feed="$site/pkg/26.7/$abi"
mkdir -p "$feed/All"
install -m 0644 "$package" "$feed/All/os-pangolin-$version.pkg"
pkg repo "$feed" "rsa:$key"
install -m 0644 "$here/pangolin.conf" "$here/pangolin.pub" "$site/"
touch "$site/.nojekyll"
cat > "$site/index.html" <<'HTML'
<!doctype html>
<html lang="en">
<meta charset="utf-8">
<title>Pangolin Site for OPNsense ARM64</title>
<h1>Pangolin Site for OPNsense ARM64</h1>
<p>Signed package feed for OPNsense 26.7 on FreeBSD 15 ARM64.</p>
<p><a href="https://github.com/alexanderjlynn/opnsense-pangolin#install-from-the-opnsense-gui">Installation and updates</a></p>
</html>
HTML
