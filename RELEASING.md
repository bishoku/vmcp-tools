# Release verification

The CLI and SDK ship together as a Go module. The release tag belongs on a
verified merged commit. The checks below never create a tag or publish a release.

1. Update compatibility guidance and release notes. Keep the plugin package
   version and ABI independent of the Go module version.
2. With Go, Python 3, TinyGo and wasm-opt on PATH, run
   `VMCP_TEST_TINYGO=1 go test -race -count=1 ./...`, `go vet ./...` and
   `scripts/test-install.sh v1.0.0`. The script serves tracked files through
   a temporary file proxy and checks the installed CLI and generated SDK pin.
   Its synthetic version stays in an isolated module cache.
3. Pin the reviewed commit in vMCP CI and verify Linux gateway and two-pod
   compatibility. Review both repositories' checks before requesting merge.
4. After merge, repeat the install check on the exact main commit. Obtain
   explicit release approval before creating the immutable tag and GitHub
   release. Use the matching release notes. Never move an existing tag.
5. Verify installation from the public Go module path with default checksum
   verification and a fresh cache. Update the README release status and the
   gateway pin. Confirm the final gateway checks before releasing vMCP.
