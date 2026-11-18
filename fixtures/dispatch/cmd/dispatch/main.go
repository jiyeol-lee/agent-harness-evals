package main

import (
	"os"

	"example.com/dispatch/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
