package utils

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// InstallGlobal installs global binary symlinks
func InstallGlobal() error {
	// Get the current executable path
	exePath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("failed to get executable path: %w", err)
	}

	// Try to create directories if they don't exist
	if _, err := os.Stat("/usr/local/bin"); os.IsNotExist(err) {
		cmdDir := exec.Command("sudo", "mkdir", "-p", "/usr/local/bin")
		cmdDir.Stdout = os.Stdout
		cmdDir.Stderr = os.Stderr
		cmdDir.Stdin = os.Stdin
		if err := cmdDir.Run(); err != nil {
			return fmt.Errorf("failed to create /usr/local/bin directory: %w", err)
		}
	}

	// Create symbolic link in /usr/local/bin for gcursor using sudo

	// Use sudo for gcursor command
	cmdGcursor := exec.Command("sudo", "ln", "-sf", exePath, "/usr/local/bin/gcursor")
	cmdGcursor.Stdout = os.Stdout
	cmdGcursor.Stderr = os.Stderr
	cmdGcursor.Stdin = os.Stdin // Allow password prompt
	if err := cmdGcursor.Run(); err != nil {
		// If sudo fails, provide instructions for manual installation
		fmt.Println("\n⚠️  Sudo installation failed. You can manually install gcursor with these commands:")
		fmt.Printf("\n   sudo ln -sf %s /usr/local/bin/gcursor\n", exePath)
		fmt.Printf("   sudo ln -sf %s /usr/local/bin/gg\n\n", exePath)
		fmt.Println("Alternatively, you can install to your home directory with:")
		
		// Check if ~/bin exists, and suggest creating it if not
		homeBin := filepath.Join(os.Getenv("HOME"), "bin")
		if _, err := os.Stat(homeBin); os.IsNotExist(err) {
			fmt.Printf("\n   mkdir -p %s\n", homeBin)
		}
		
		fmt.Printf("   ln -sf %s %s/gcursor\n", exePath, homeBin)
		fmt.Printf("   ln -sf %s %s/gg\n\n", exePath, homeBin)
		fmt.Printf("   # Then add this to your ~/.bashrc or ~/.zshrc:\n")
		fmt.Printf("   export PATH=\"$HOME/bin:$PATH\"\n\n")
		
		return fmt.Errorf("installation requires sudo privileges")
	}

	// Create symbolic link in /usr/local/bin for gg
	cmdGg := exec.Command("sudo", "ln", "-sf", exePath, "/usr/local/bin/gg")
	cmdGg.Stdout = os.Stdout
	cmdGg.Stderr = os.Stderr
	cmdGg.Stdin = os.Stdin // Allow password prompt
	if err := cmdGg.Run(); err != nil {
		return fmt.Errorf("failed to create gg symlink: %w", err)
	}
	
	return nil
}
