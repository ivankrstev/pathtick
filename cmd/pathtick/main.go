package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/ivankrstev/pathtick/internal/cli"
)

var version = "dev"

func main() {
	command := cli.NewRootCmd()
	command.Version = version

	if err := command.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		if _, ok := errors.AsType[*cli.UsageError](err); ok {
			os.Exit(2)
		}
		os.Exit(1)
	}
}
