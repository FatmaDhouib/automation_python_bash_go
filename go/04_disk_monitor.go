package main

import (
	"fmt"
	"os"
	"syscall"
)

func main() {
	path := "/"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}

	threshold := 10
	if len(os.Args) > 2 {
		fmt.Sscanf(os.Args[2], "%d", &threshold)
	}

	if checkDiskSpace(path, threshold) {
		os.Exit(0)
	} else {
		os.Exit(1)
	}
}

func checkDiskSpace(path string, threshold int) bool {
	var stat syscall.Statfs_t
	if err := syscall.Statfs(path, &stat); err != nil {
		fmt.Printf("Error checking disk space: %v\n", err)
		return false
	}

	total := stat.Blocks * uint64(stat.Bsize)
	free := stat.Bfree * uint64(stat.Bsize)
	used := total - free
	percentFree := float64(free) / float64(total) * 100

	fmt.Printf("Disk usage for %s:\n", path)
	fmt.Printf("  Total: %.2f GB\n", float64(total)/1024/1024/1024)
	fmt.Printf("  Used: %.2f GB\n", float64(used)/1024/1024/1024)
	fmt.Printf("  Free: %.2f GB (%.2f%%)\n", float64(free)/1024/1024/1024, percentFree)

	if percentFree < float64(threshold) {
		fmt.Printf("\n⚠ ALERT: Free disk space is below %d%%!\n", threshold)
		return false
	}

	fmt.Printf("\n✓ Disk space is adequate (%.2f%% free)\n", percentFree)
	return true
}
