package main

import (
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"runtime"
	"strings"
)

func main() {
	username := ""
	if len(os.Args) > 1 {
		username = os.Args[1]
	} else {
		currentUser, _ := user.Current()
		username = currentUser.Username
	}

	countUserProcesses(username)
}

func countUserProcesses(username string) {
	fmt.Printf("User: %s\n", username)

	system := runtime.GOOS

	if system == "linux" || system == "darwin" {
		cmd := exec.Command("ps", "-u", username)
		output, err := cmd.Output()
		if err != nil {
			fmt.Printf("Error getting processes for user %s\n", username)
			return
		}

		lines := strings.Split(strings.TrimSpace(string(output)), "\n")
		count := len(lines) - 1 // Subtract header line
		if count < 0 {
			count = 0
		}

		fmt.Printf("Number of processes: %d\n", count)
		fmt.Println("\nProcess list:")
		fmt.Print(string(output))
	} else if system == "windows" {
		cmd := exec.Command("tasklist", "/FI", fmt.Sprintf("USERNAME eq %s", username))
		output, err := cmd.Output()
		if err != nil {
			fmt.Printf("Error getting processes for user %s\n", username)
			return
		}

		lines := strings.Split(strings.TrimSpace(string(output)), "\n")
		count := 0
		for _, line := range lines {
			if line != "" && !strings.Contains(line, "=====") {
				count++
			}
		}
		count -= 3 // Subtract header lines

		fmt.Printf("Number of processes: %d\n", count)
		fmt.Println("\nProcess list:")
		fmt.Print(string(output))
	} else {
		fmt.Printf("Unsupported platform: %s\n", system)
	}
}
