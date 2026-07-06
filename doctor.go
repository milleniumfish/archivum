package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
)

// doctorCheck verifies rclone is installed and the given remote is
// configured, writing human-readable progress to out. Shared by the CLI
// "doctor" command and the MCP "check_setup" tool.
func doctorCheck(remote string, out io.Writer) error {
	if _, err := exec.LookPath("rclone"); err != nil {
		return fmt.Errorf("rclone not found in PATH: install it from https://rclone.org/downloads/")
	}
	fmt.Fprintln(out, "rclone: found")

	if err := checkRcloneRemote(remote); err != nil {
		return err
	}
	fmt.Fprintf(out, "remote %q: configured\n", remote)
	return nil
}

func runDoctor(args []string) error {
	remote := "protondrive"
	if len(args) > 0 {
		remote = args[0]
	}
	return doctorCheck(remote, os.Stdout)
}

// checkRcloneRemote verifies that the given remote name exists in rclone's
// configured remotes, so archive failures surface a clear setup error
// instead of an opaque rclone stderr dump.
func checkRcloneRemote(remote string) error {
	out, err := exec.Command("rclone", "listremotes").Output()
	if err != nil {
		return fmt.Errorf("failed to run 'rclone listremotes' (is rclone installed?): %w", err)
	}

	if !remoteConfigured(strings.Split(string(out), "\n"), remote) {
		return fmt.Errorf("remote %q not found; run 'rclone config' and create a Proton Drive remote named %q (see README.md)", remote, remote)
	}
	return nil
}

func remoteConfigured(remotes []string, remote string) bool {
	for _, r := range remotes {
		if strings.TrimSuffix(strings.TrimSpace(r), ":") == remote {
			return true
		}
	}
	return false
}
