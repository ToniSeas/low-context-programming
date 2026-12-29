// Command expenses keeps the shared costs of a group of friends.
package main

import (
	"os"

	"expenses/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
