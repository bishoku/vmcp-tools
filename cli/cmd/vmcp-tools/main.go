package main

import (
	"fmt"
	"github.com/bishoku/vmcp-tools/cli/v2/internal/app"
	"os"
)

func main() {
	if err := app.Run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
