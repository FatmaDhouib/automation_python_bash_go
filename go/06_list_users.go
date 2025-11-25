package main

import (
	"fmt"
	"os/exec"
	"runtime"
	"strings"
)

func main() {
	listLoggedUsers()
}

func listLoggedUsers() {
	system := runtime.GOOS

	if system == "linux" || system == "darwin" {
		cmd := exec.Command("who")
		output, err := cmd.Output()
		if err != nil {
			fmt.Println("Error getting user list")
			return
		}

		fmt.Println("Currently logged-in users:")
		fmt.Print(string(output))

		// Count unique users
		lines := strings.Split(strings.TrimSpace(string(output)), "\n")
		users := make(map[string]bool)
		for _, line := range lines {
			if line != "" {
				parts := strings.Fields(line)
				if len(parts) > 0 {
					users[parts[0]] = true
				}
			}
		}

		fmt.Printf("\nTotal users: %d\n", len(users))
	} else if system == "windows" {
		cmd := exec.Command("query", "user")
		output, err := cmd.Output()
		if err != nil {
			fmt.Println("No users logged in or error getting user list")
			return
		}

		fmt.Println("Currently logged-in users:")
		fmt.Print(string(output))
	} else {
		fmt.Printf("Unsupported platform: %s\n", system)
	}
}
