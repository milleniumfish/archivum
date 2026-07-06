package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
)

// archiveParams describes a single archive operation, independent of
// whether it was triggered from the CLI or an MCP tool call.
type archiveParams struct {
	Src    string
	Remote string
	Dest   string
	DryRun bool
}

// archiveFile runs the actual rclone copy. stdout/stderr let callers choose
// where rclone's output goes: the real process streams (CLI) or an in-memory
// buffer (MCP tool calls, which must never write to the process's real
// stdout since that stream carries the MCP JSON-RPC protocol).
func archiveFile(p archiveParams, stdout, stderr io.Writer) error {
	if _, err := os.Stat(p.Src); err != nil {
		return fmt.Errorf("cannot access %q: %w", p.Src, err)
	}

	if err := checkRcloneRemote(p.Remote); err != nil {
		return err
	}

	rcloneArgs := []string{"copy", p.Src, fmt.Sprintf("%s:%s", p.Remote, p.Dest), "--progress"}
	if p.DryRun {
		rcloneArgs = append(rcloneArgs, "--dry-run")
	}

	cmd := exec.Command("rclone", rcloneArgs...)
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("rclone copy failed: %w", err)
	}
	return nil
}

func runArchive(args []string) error {
	fs := flag.NewFlagSet("archive", flag.ContinueOnError)
	remote := fs.String("remote", "protondrive", "rclone remote name configured for Proton Drive")
	dest := fs.String("dest", "/", "destination path within Proton Drive")
	dryRun := fs.Bool("dry-run", false, "pass --dry-run through to rclone")
	if err := fs.Parse(args); err != nil {
		return err
	}

	if fs.NArg() != 1 {
		return fmt.Errorf("usage: archivum archive [--remote=NAME] [--dest=PATH] [--dry-run] <file-or-directory>")
	}

	p := archiveParams{Src: fs.Arg(0), Remote: *remote, Dest: *dest, DryRun: *dryRun}
	if err := archiveFile(p, os.Stdout, os.Stderr); err != nil {
		return err
	}

	fmt.Printf("archived %s -> %s:%s\n", p.Src, p.Remote, p.Dest)
	return nil
}
