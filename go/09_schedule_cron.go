package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run 09_schedule_cron.go <script_path> [schedule]")
		fmt.Println("Default schedule: 0 2 * * * (Daily at 2 AM)")
		os.Exit(1)
	}

	scriptPath := os.Args[1]
	schedule := "0 2 * * *"
	if len(os.Args) > 2 {
		schedule = strings.Join(os.Args[2:], " ")
	}

	if addCronJob(scriptPath, schedule) {
		os.Exit(0)
	} else {
		os.Exit(1)
	}
}

func addCronJob(scriptPath, schedule string) bool {
	if _, err := os.Stat(scriptPath); os.IsNotExist(err) {
		fmt.Printf("Error: Script %s does not exist\n", scriptPath)
		return false
	}

	// Make script executable
	os.Chmod(scriptPath, 0755)

	// Get absolute path
	absPath, _ := filepath.Abs(scriptPath)

	// Get existing crontab
	cmd := exec.Command("crontab", "-l")
	output, _ := cmd.Output()
	existingCrontab := string(output)

	// Check if entry already exists
	if strings.Contains(existingCrontab, absPath) {
		fmt.Printf("Cron job for %s already exists\n", absPath)
		return true
	}

	// Create new cron entry
	cronEntry := fmt.Sprintf("%s %s\n", schedule, absPath)
	newCrontab := existingCrontab + cronEntry

	// Install new crontab
	cmd = exec.Command("crontab", "-")
	stdin, _ := cmd.StdinPipe()
	
	if err := cmd.Start(); err != nil {
		fmt.Println("✗ Error: crontab command not found (not available on Windows)")
		fmt.Println("On Windows, use Task Scheduler instead")
		return false
	}

	stdin.Write([]byte(newCrontab))
	stdin.Close()
	cmd.Wait()

	fmt.Println("✓ Cron job added successfully:")
	fmt.Printf("  Schedule: %s (Daily at 2 AM)\n", schedule)
	fmt.Printf("  Script: %s\n", absPath)
	return true
}
