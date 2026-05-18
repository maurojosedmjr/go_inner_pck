package cmd

import (
	"fmt"
	"os"
)

const printHelp = `
COMMAND:
  go_inner_pck print

DESCRIPTION:
  Prints the canonical inner-package message to stdout.
  Works on Windows, macOS, and Linux.

USAGE:
  go_inner_pck print

FLAGS:
  --help, -h  Show this help message

EXAMPLE:
  $ go_inner_pck print
  Inside Inner pck
`

func runPrint(args []string) {
	for _, a := range args {
		if a == "--help" || a == "-h" {
			fmt.Print(printHelp)
			os.Exit(0)
		}
	}

	fmt.Println("Inside Inner pck")
}
