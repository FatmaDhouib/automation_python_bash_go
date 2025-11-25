package main

import (
	"fmt"
	"os"
	"os/exec"
)

func main() {
	service := "nginx"
	if len(os.Args) > 1 {
		service = os.Args[1]
	}

	if restartService(service) {
		os.Exit(0)
	} else {
		os.Exit(1)
	}
}

func restartService(service string) bool {
	fmt.Printf("Restarting service: %s\n", service)

	// Try systemctl first
	cmd := exec.Command("systemctl", "restart", service)
	if err := cmd.Run(); err == nil {
		fmt.Printf("✓ Service %s restarted successfully\n", service)
		return true
	}

	// Try service command
	cmd = exec.Command("service", service, "restart")
	if err := cmd.Run(); err == nil {
		fmt.Printf("✓ Service %s restarted successfully\n", service)
		return true
	}

	fmt.Printf("✗ Failed to restart service\n")
	fmt.Println("Note: Requires root/sudo privileges")
	return false
}
