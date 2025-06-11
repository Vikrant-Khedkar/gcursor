package utils

import (
	"fmt"
	"os"
	"os/exec"
)

// InstallGlobal installs global binary symlinks
func InstallGlobal() error {
	// Get the current executable path
	exePath, err := os.Executable()
	if err != nil {
		return err
	}

	// Create symbolic link in /usr/local/bin for gcursor using sudo
	fmt.Println("Creating symlinks in /usr/local/bin (requires admin privileges)...")

	// Use sudo for both commands
	cmdGcursor := exec.Command("sudo", "ln", "-sf", exePath, "/usr/local/bin/gcursor")
	cmdGcursor.Stdout = os.Stdout
	cmdGcursor.Stderr = os.Stderr
	cmdGcursor.Stdin = os.Stdin // Allow password prompt
	if err := cmdGcursor.Run(); err != nil {
		return err
	}

	// Create symbolic link in /usr/local/bin for gg
	cmdGg := exec.Command("sudo", "ln", "-sf", exePath, "/usr/local/bin/gg")
	cmdGg.Stdout = os.Stdout
	cmdGg.Stderr = os.Stderr
	cmdGg.Stdin = os.Stdin // Allow password prompt
	return cmdGg.Run()
}
