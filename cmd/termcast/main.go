package main

import (
	"os"

	"github.com/0froq/termcast/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], cli.Options{Stdout: os.Stdout, Stderr: os.Stderr}))
}
