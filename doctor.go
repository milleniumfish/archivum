package main

import (
	"fmt"
	"os/exec"
	"strings"
)

func runDoctor(args []string) error {
	remote := "protondrive"
	if len(args) > 0 {
		remote = args[0]
	}

	if _, err := exec.LookPath("rclone"); err != nil {
		return fmt.Errorf("rclone not found in PATH: install it from https://rclone.org/downloads/")
	}
	fmt.Println("rclone: found")

	if err := checkRcloneRemote(remote); err != nil {
		return err
	}
	fmt.Printf("remote %q: configured\n", remote)
	return nil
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
