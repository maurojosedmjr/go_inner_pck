package cmd

import (
	"fmt"
	"os"
)

const banner = `
  __ _       _                         _        
 / _` + "`" + ` |     (_)                       | |       
| (_| | ___  _ _ __  _ __   ___ _ __  | |_ __  
 \__, |/ _ \| | '_ \| '_ \ / _ \ '__| | | '_ \ 
  __/ | (_) | | | | | | | |  __/ |    | | |_) |
 |___/ \___/|_|_| |_|_| |_|\___|_|    |_| .__/ 
                                         | |    
                                         |_|    
`

const helpText = banner + `
go_inner_pck — A minimal cross-platform CLI tool.

USAGE:
  go_inner_pck <command> [flags]

COMMANDS:
  print       Print the inner package message to stdout
  help        Show this help message

FLAGS:
  --help, -h  Show help for a command

EXAMPLES:
  go_inner_pck print
  go_inner_pck --help
  go_inner_pck print --help

SOURCE:
  https://github.com/maurojosedmjr/goinnerpck
`

// Execute is the entry point called from main.
func Execute() {
	args := os.Args[1:]

	// No arguments → show help
	if len(args) == 0 {
		fmt.Print(helpText)
		os.Exit(0)
	}

	switch args[0] {
	case "print":
		runPrint(args[1:])
	case "--help", "-h", "help":
		fmt.Print(helpText)
		os.Exit(0)
	default:
		fmt.Fprintf(os.Stderr, "go_inner_pck: unknown command %q\n\nRun 'go_inner_pck --help' for usage.\n", args[0])
		os.Exit(1)
	}
}
