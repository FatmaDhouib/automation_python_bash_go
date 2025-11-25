package main

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

func main() {
	sourceDir := "/etc"
	if len(os.Args) > 1 {
		sourceDir = os.Args[1]
	}

	backupPath := "/tmp/backup.zip"
	if len(os.Args) > 2 {
		backupPath = os.Args[2]
	}

	if err := backupDirectory(sourceDir, backupPath); err != nil {
		fmt.Printf("Error creating backup: %v\n", err)
		os.Exit(1)
	}
}

func backupDirectory(sourceDir, backupPath string) error {
	if _, err := os.Stat(sourceDir); os.IsNotExist(err) {
		return fmt.Errorf("source directory %s does not exist", sourceDir)
	}

	zipFile, err := os.Create(backupPath)
	if err != nil {
		return err
	}
	defer zipFile.Close()

	zipWriter := zip.NewWriter(zipFile)
	defer zipWriter.Close()

	err = filepath.Walk(sourceDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}

		if info.IsDir() {
			return nil
		}

		relPath, err := filepath.Rel(filepath.Dir(sourceDir), path)
		if err != nil {
			return nil
		}

		zipFileWriter, err := zipWriter.Create(relPath)
		if err != nil {
			return nil
		}

		file, err := os.Open(path)
		if err != nil {
			return nil
		}
		defer file.Close()

		_, err = io.Copy(zipFileWriter, file)
		return err
	})

	if err != nil {
		return err
	}

	stat, _ := os.Stat(backupPath)
	fmt.Printf("✓ Backup created successfully: %s\n", backupPath)
	fmt.Printf("Size: %d bytes\n", stat.Size())
	return nil
}
