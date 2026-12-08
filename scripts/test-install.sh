#!/usr/bin/env bash
# Rehearse a versioned install without creating a tag or writing a fake version
# into the developer's Go module cache.
set -euo pipefail
cd "$(dirname "$0")/.."
version=${1:?provide a release version such as v2.0.0}
[[ $version =~ ^v2\.[0-9]+\.[0-9]+$ ]] || exit 2
smoke="$PWD/scripts/smoke-plugin.sh"
cd cli
module=github.com/bishoku/vmcp-tools/cli/v2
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
vmcp-tools version | grep -Fx "vmcp-tools $version (default SDK v1.0.0, plugin ABI c1)"
vmcp-tools composite-rest initialize example.org/sample
cd sample
test -s .github/copilot-instructions.md
test -s .agents/skills/vmcp-compose/SKILL.md
test -s .agents/skills/vmcp-sdk/SKILL.md
test -s .agents/skills/vmcp-verify/SKILL.md
vmcp-tools composite-rest agents show AGENT.md | cmp - AGENT.md
go mod tidy
test "$(go list -m -f '{{.Version}} {{if .Replace}}replaced{{else}}original{{end}}' github.com/bishoku/vmcp-tools)" = "v1.0.0 original"
go mod verify
bash "$smoke"
