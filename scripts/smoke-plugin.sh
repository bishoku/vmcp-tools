#!/usr/bin/env bash
# Run in a freshly initialized project.
set -euo pipefail
vmcp-tools composite-rest tool add lookup
cat > tool_lookup_handler.go <<'GO'
package main

import "github.com/bishoku/vmcp-tools/sdk"

type Input struct {
    ID string `json:"id" description:"Customer identifier."`
}
type Output struct {
    Name string `json:"name"`
}

// @description Look up a customer.
func handle_lookup(c sdk.Context, in Input) (Output, error) {
    var out Output
    err := c.Call("customer", in, &out)
    return out, err
}
GO
cat > mock.json <<'JSON'
[{"tool":"lookup","name":"found","input":{"id":"A"},"batches":[[{"name":"customer","args":{"id":"A"},"reply":{"name":"Ada"}}]],"want":{"name":"Ada"}}]
JSON
vmcp-tools composite-rest test
vmcp-tools composite-rest check "$@"
vmcp-tools composite-rest build "$@"
vmcp-tools composite-rest validate plugin.vmcp
vmcp-tools composite-rest mock --package plugin.vmcp
