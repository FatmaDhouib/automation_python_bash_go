package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

type FileInfo struct {
	Path string
	Size int64
}

func main() {
	directory := "."
	if len(os.Args) > 1 {
		directory = os.Args[1]
	}

	count := 5
	if len(os.Args) > 2 {
		fmt.Sscanf(os.Args[2], "%d", &count)
	}

	getLargestFiles(directory, count)
}

func getLargestFiles(directory string, count int) {
	var files []FileInfo

	filepath.Walk(directory, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}

		if !info.IsDir() && filepath.Dir(path) == directory {
			files = append(files, FileInfo{Path: path, Size: info.Size()})
		}
		return nil
	})

	sort.Slice(files, func(i, j int) bool {
		return files[i].Size > files[j].Size
	})

	fmt.Printf("Top %d largest files in %s:\n", count, directory)
	fmt.Printf("%-15s %s\n", "Size", "File")
	fmt.Println("------------------------------------------------------------")

	for i := 0; i < count && i < len(files); i++ {
		fmt.Printf("%-15s %s\n", formatSize(files[i].Size), filepath.Base(files[i].Path))
	}
}

func formatSize(size int64) string {
	units := []string{"B", "KB", "MB", "GB", "TB"}
	s := float64(size)
	i := 0

	for s >= 1024 && i < len(units)-1 {
		s /= 1024
		i++
	}

	return fmt.Sprintf("%.2f %s", s, units[i])
}
