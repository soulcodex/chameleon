// Command chameleon is the Chameleon portable agent harness CLI.
package main

import (
	"context"
	"os"

	"github.com/soulcodex/chameleon/cmd/di"
)

func main() {
	os.Exit(di.Run(context.Background(), os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
