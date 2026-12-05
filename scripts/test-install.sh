#!/usr/bin/env bash
# Rehearse a versioned install without creating a tag or writing a fake version
# into the developer's Go module cache.
set -euo pipefail
cd "$(dirname "$0")/.."
version=${1:?provide a release version such as v1.0.0}
[[ $version =~ ^v1\.[0-9]+\.[0-9]+$ ]] || exit 2
module=github.com/bishoku/vmcp-tools
tmp=$(mktemp -d)
trap 'chmod -R u+w "$tmp"; rm -rf "$tmp"' EXIT
proxy="$tmp/proxy/$module/@v"
mkdir -p "$proxy" "$tmp/bin"
cp go.mod "$proxy/$version.mod"
printf '{"Version":"%s","Time":"2026-01-01T00:00:00Z"}\n' "$version" > "$proxy/$version.info"
printf '%s\n' "$version" > "$proxy/list"
python3 - "$proxy/$version.zip" "$module@$version" <<'PY'
import os, subprocess, sys, zipfile
paths = subprocess.check_output(["git", "ls-files", "-z"]).split(b"\0")
with zipfile.ZipFile(sys.argv[1], "w", zipfile.ZIP_DEFLATED) as archive:
    for path in filter(None, paths):
        name = os.fsdecode(path)
        archive.write(name, sys.argv[2] + "/" + name)
PY
export GOWORK=off GOBIN="$tmp/bin" GOMODCACHE="$tmp/mod" GOPATH="$tmp/gopath"
# Only the synthetic module lacks a public checksum. Verify dependencies normally.
export GONOSUMDB="$module" GONOPROXY=none GOPROXY="file://$tmp/proxy,${GOPROXY:-https://proxy.golang.org}"
export PATH="$GOBIN:$PATH"
cd "$tmp"
go install "$module/cmd/vmcp-tools@$version"
vmcp-tools version | grep -Fx "vmcp-tools $version (plugin ABI c1)"
vmcp-tools init sample
cd sample
go mod tidy
test "$(go list -m -f '{{.Version}} {{if .Replace}}replaced{{else}}original{{end}}' "$module")" = "$version original"
go mod verify
vmcp-tools test
vmcp-tools check
vmcp-tools mock
vmcp-tools build
vmcp-tools validate plugin.vmcp
vmcp-tools mock --package plugin.vmcp
