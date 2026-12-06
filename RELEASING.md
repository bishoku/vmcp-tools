# Release verification

The CLI and SDK ship together as a Go module. The release tag belongs on a
verified merged commit. The local rehearsal never creates a tag or publishes a release.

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

## Signed CLI assets

For a read-only Linux rehearsal run `gh workflow run ci.yml --ref BRANCH -f rehearse_tag=v1.0.0`.
This builds all four archives and exercises the extracted Linux CLI.

Publishing a stable v1 GitHub release triggers `release.yml` when the workflow
exists at the tag. For the earlier v1.0.0 release, dispatch it from main after
the workflow merges. Use the existing tag without moving it.

```sh
gh workflow run release.yml --ref main -f tag=v1.0.0
```

The build checks the release, main ancestry, successful main push CI and
public Go module origin. It uses the tagged Go version, checks embedded module
identity and packages Linux and macOS for both CPU architectures. Archives
normalize timestamps and permissions. Only the signing job receives OIDC.
It signs the combined checksum file with Cosign and verifies the bundle.
Only the upload job can write release assets. It rechecks the tag and verifies
downloaded bytes and identity. Record the workflow URL and signing ref.

If Go publication has not propagated, wait for the public module and rerun.
For signing or upload outages use **Re-run failed jobs** within 30 days to
reuse the successful artifact. Existing archives must match exactly. A prior
bundle must verify against the same manifest and a permitted workflow identity.
Investigate conflicts without replacing assets. Use a new version for changed
bytes. Release assets appear individually. Consumers must wait for the verified
bundle. See the [download checks](README.md#prebuilt-cli-archives).
