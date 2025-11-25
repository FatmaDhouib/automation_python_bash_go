package main

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

func main() {
	logDir := "/var/log/myapp"
	if len(os.Args) > 1 {
		logDir = os.Args[1]
	}

	days := 7
	if len(os.Args) > 2 {
		fmt.Sscanf(os.Args[2], "%d", &days)
	}

	cleanOldLogs(logDir, days)
}

func cleanOldLogs(logDir string, days int) {
	if _, err := os.Stat(logDir); os.IsNotExist(err) {
		fmt.Printf("Directory %s does not exist\n", logDir)
		return
	}

	cutoffTime := time.Now().AddDate(0, 0, -days)
	deletedCount := 0

	filepath.Walk(logDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}

		if !info.IsDir() && info.ModTime().Before(cutoffTime) {
			if err := os.Remove(path); err != nil {
				fmt.Printf("Error deleting %s: %v\n", path, err)
			} else {
				fmt.Printf("Deleted: %s\n", path)
				deletedCount++
			}
		}
		return nil
	})

	fmt.Printf("Total files deleted: %d\n", deletedCount)
}
