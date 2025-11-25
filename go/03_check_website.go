package main

import (
	"fmt"
	"net/http"
	"os"
	"time"
)

func main() {
	url := "https://example.com"
	if len(os.Args) > 1 {
		url = os.Args[1]
	}

	if checkWebsite(url) {
		os.Exit(0)
	} else {
		os.Exit(1)
	}
}

func checkWebsite(url string) bool {
	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	resp, err := client.Get(url)
	if err != nil {
		fmt.Printf("✗ Error checking website: %v\n", err)
		return false
	}
	defer resp.Body.Close()

	if resp.StatusCode == 200 {
		fmt.Printf("✓ Website %s is accessible (HTTP %d)\n", url, resp.StatusCode)
		return true
	}

	fmt.Printf("✗ Website %s returned HTTP %d\n", url, resp.StatusCode)
	return false
}
