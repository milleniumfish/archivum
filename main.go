package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	var err error
	switch os.Args[1] {
	case "archive":
		err = runArchive(os.Args[2:])
	case "doctor":
		err = runDoctor(os.Args[2:])
	case "mcp":
		err = runMCPServer(os.Args[2:])
	case "-h", "--help", "help":
		printUsage()
	default:
		fmt.Fprintf(os.Stderr, "archivum: unknown command %q\n\n", os.Args[1])
		printUsage()
		os.Exit(1)
	}

	if err != nil {
		fmt.Fprintln(os.Stderr, "archivum: "+err.Error())
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println(`archivum - archive files to Proton Drive via rclone

Usage:
  archivum archive [--remote=NAME] [--dest=PATH] [--dry-run] <file-or-directory>
      Copy a file or directory to your configured Proton Drive remote.

  archivum doctor [remote-name]
      Check that rclone is installed and the given remote (default "protondrive") is configured.

  archivum mcp
      Run as an MCP server over stdio (for use as a Claude Desktop MCP server).

Setup:
  1. Install rclone: https://rclone.org/downloads/
  2. Run 'rclone config' and create a new remote of type "Proton Drive", named "protondrive".
     See README.md for details and security notes.`)
}
