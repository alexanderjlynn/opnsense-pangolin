# Pinned source archives. Read by both build scripts.
CLI_VERSION=0.24.3
NEWT_VERSION=1.22.2
PLUGINS_VERSION=26.7.11

verified_archive()
{
    output=$1
    url=$2
    expected=$3

    if [ ! -f "$output" ]; then
        downloading="$output.partial"
        if command -v fetch >/dev/null 2>&1; then
            fetch -o "$downloading" "$url"
        else
            curl -fLsS --retry 2 -o "$downloading" "$url"
        fi
    else
        downloading=$output
    fi
    if command -v sha256 >/dev/null 2>&1; then
        actual=$(sha256 -q "$downloading")
    else
        actual=$(shasum -a 256 "$downloading" | cut -d ' ' -f 1)
    fi
    if [ "$actual" != "$expected" ]; then
        printf 'Unexpected SHA-256 for %s\n' "$output" >&2
        exit 1
    fi
    if [ "$downloading" != "$output" ]; then
        mv -f "$downloading" "$output"
    fi
}
