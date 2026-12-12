package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/alexandre-silvaa/envcheck/internal/cli"
)

func main() {
	cmd := cli.New(os.Stdout, os.Stderr)
	if err := cmd.Execute(); err != nil {
		var exitErr *cli.ExitError
		if errors.As(err, &exitErr) {
			os.Exit(exitErr.Code)
		}
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(2)
	}
}
