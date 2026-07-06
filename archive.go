package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
)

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
	src := fs.Arg(0)

	if _, err := os.Stat(src); err != nil {
		return fmt.Errorf("cannot access %q: %w", src, err)
	}

	if err := checkRcloneRemote(*remote); err != nil {
		return err
	}

	rcloneArgs := []string{"copy", src, fmt.Sprintf("%s:%s", *remote, *dest), "--progress"}
	if *dryRun {
		rcloneArgs = append(rcloneArgs, "--dry-run")
	}

	cmd := exec.Command("rclone", rcloneArgs...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("rclone copy failed: %w", err)
	}

	fmt.Printf("archived %s -> %s:%s\n", src, *remote, *dest)
	return nil
}
