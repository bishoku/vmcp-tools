#!/usr/bin/env bash
# Run in a freshly initialized project.
set -euo pipefail
vmcp-tools composite-rest tool add lookup
cat > vmcp.yaml <<'YAML'
schemaVersion: 2
name: sample
version: 0.1.0
tools:
  lookup:
    description: Look up a customer.
    dependencies: [customer]
dependencies: {}
YAML
cat > internal/tools/lookup/handler.go <<'GO'
package lookup

import "github.com/bishoku/vmcp-tools/sdk"

type Input struct {
    ID string `json:"id" description:"Customer identifier."`
}
type Output struct {
    Name string `json:"name"`
}

func Handle(c sdk.Context, in Input) (Output, error) {
    var out Output
    err := c.Call("customer", in, &out)
    return out, err
}
GO
cat > internal/tools/lookup/testdata/success.json <<'JSON'
[{"tool":"lookup","name":"found","input":{"id":"A"},"batches":[[{"name":"customer","args":{"id":"A"},"reply":{"name":"Ada"}}]],"want":{"name":"Ada"}}]
JSON
vmcp-tools composite-rest generate
vmcp-tools composite-rest generate --check
vmcp-tools composite-rest test
vmcp-tools composite-rest check "$@"
vmcp-tools composite-rest build "$@"
vmcp-tools composite-rest validate
vmcp-tools composite-rest mock --package dist/plugin.vmcp
