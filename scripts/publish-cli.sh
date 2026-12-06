#!/usr/bin/env bash
set -euo pipefail
[[ "$TAG" =~ ^cli/v1\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$ ]]
[[ "$EXPECTED_SHA" =~ ^[0-9a-f]{40}$ ]]
check_tag() {
  test "$(gh api "repos/$GH_REPO/commits/refs/tags/$TAG" --jq .sha)" = "$EXPECTED_SHA"
}
verify() {
  local dir=$1
  # A backfill on main and an automatic run on the exact tag are both allowed.
  for ref in "refs/tags/$TAG" refs/heads/main; do
    if cosign verify-blob --bundle "$dir/SHA256SUMS.sigstore.json" \
        --certificate-identity "https://github.com/$GH_REPO/.github/workflows/release.yml@$ref" \
        --certificate-oidc-issuer https://token.actions.githubusercontent.com "$dir/SHA256SUMS"; then
      return 0
    fi
  done
  return 1
}
check_tag
archives=(vmcp-tools_"${TAG#cli/}"_{darwin,linux}_{amd64,arm64}.tar.gz)
(cd dist && sha256sum "${archives[@]}") | cmp - dist/SHA256SUMS
verify dist
remote=$(mktemp -d)
gh release view "$TAG" --json assets --jq '.assets[].name' > "$remote/list"
# Publish the signature last. Never replace an existing release asset.
for name in "${archives[@]}" SHA256SUMS SHA256SUMS.sigstore.json; do
  if ! grep -Fxq "$name" "$remote/list"; then
    check_tag
    gh release upload "$TAG" "dist/$name"
  fi
  gh release download "$TAG" --pattern "$name" --dir "$remote"
  if [[ "$name" != SHA256SUMS.sigstore.json ]]; then
    cmp "dist/$name" "$remote/$name"
  fi
done
verify "$remote"
(cd "$remote" && sha256sum -c SHA256SUMS)
check_tag
