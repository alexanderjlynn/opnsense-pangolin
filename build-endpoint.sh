#!/bin/sh
set -eu

if [ "$#" -ne 1 ]; then
    echo "Usage: $0 OUTPUT_DIRECTORY" >&2
    exit 64
fi

here=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
. "$here/sources.sh"
mkdir -p -- "$1"
out=$(CDPATH= cd -- "$1" && pwd)
work=$(mktemp -d)
trap 'rm -rf -- "$work"' EXIT
trap 'exit 1' HUP INT TERM

verified_archive "$out/cli-$CLI_VERSION.tar.gz" \
    "https://codeload.github.com/fosrl/cli/tar.gz/refs/tags/$CLI_VERSION" \
    6da76ce7cbb74819e9a87305fa93f127e09b615c8f3fbd5364f3cbf2038d8ec1
verified_archive "$out/newt-$NEWT_VERSION.tar.gz" \
    "https://codeload.github.com/fosrl/newt/tar.gz/refs/tags/$NEWT_VERSION" \
    107361dabb8de6b5ca1220098270198bc087222de869c813b8587ee1ced360c0
tar -xf "$out/cli-$CLI_VERSION.tar.gz" -C "$work"
tar -xf "$out/newt-$NEWT_VERSION.tar.gz" -C "$work"

newt="$work/newt-$NEWT_VERSION"
cli="$work/cli-$CLI_VERSION"
patch -d "$newt" -p1 < "$here/patches/newt-routed-clients.patch"
patch -d "$cli" -p1 < "$here/patches/cli-package-updates.patch"
cp "$here/overlay/routed_client.go" "$newt/clients/"
cp "$here/overlay/main.go" "$cli/main.go"

cd "$cli"
export GOWORK=off
go mod edit -replace "github.com/fosrl/newt=../newt-$NEWT_VERSION"

if [ "${PANGOLIN_TEST:-no}" = yes ]; then
    cp "$here/overlay/routed_client_test.go" "$newt/clients/"
    go test -mod=readonly github.com/fosrl/newt/clients -run '^TestOPNsense'
    CGO_ENABLED=0 GOOS=freebsd GOARCH=arm64 go test -mod=readonly -c \
        -o "$out/pangolin-arm64.test" github.com/fosrl/newt/clients
fi

CGO_ENABLED=0 GOOS=freebsd GOARCH=arm64 go build -mod=readonly -trimpath \
    -ldflags "-s -w -X github.com/fosrl/cli/internal/version.Version=$CLI_VERSION -X github.com/fosrl/cli/internal/version.NewtVersionOverride=$NEWT_VERSION" \
    -o "$work/pangolin" .
install -m 0555 "$work/pangolin" "$out/pangolin"
install -m 0444 "$cli/LICENSE" "$out/LICENSE.pangolin-cli"
install -m 0444 "$newt/LICENSE" "$out/LICENSE.newt"
printf 'Built %s/pangolin for FreeBSD ARM64\n' "$out"
