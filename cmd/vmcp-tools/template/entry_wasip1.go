package main

import "github.com/bishoku/vmcp-tools/sdk"

//go:wasmexport run
func run() { sdk.Run(overview) }
