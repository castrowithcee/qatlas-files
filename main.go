// Command qfiles is a terminal file manager for local and remote hosts.
package main

import (
	"os"

	"github.com/castrowithcee/qatlas-files/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
