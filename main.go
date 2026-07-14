package main

import (
	"crypto/sha1"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintf(os.Stderr, "Usage: %s <directory>\n", os.Args[0])
		os.Exit(1)
	}

	dirPath := os.Args[1]

	// Verify the directory exists
	info, err := os.Stat(dirPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error accessing directory: %v\n", err)
		os.Exit(1)
	}
	if !info.IsDir() {
		fmt.Fprintf(os.Stderr, "Error: %s is not a directory\n", dirPath)
		os.Exit(1)
	}

	// Get absolute path for consistency
	absDirPath, err := filepath.Abs(dirPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error getting absolute path: %v\n", err)
		os.Exit(1)
	}

	// First pass: collect all files and calculate total size
	type fileInfo struct {
		path string
		size int64
	}
	var files []fileInfo
	var totalSize int64

	err = filepath.Walk(absDirPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Skip directories
		if info.IsDir() {
			return nil
		}

		// Skip the output file itself
		if filepath.Base(path) == "checksum.txt" {
			return nil
		}

		files = append(files, fileInfo{
			path: path,
			size: info.Size(),
		})
		totalSize += info.Size()

		return nil
	})

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error scanning directory: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Found %d files, total size: %s\n", len(files), formatBytes(totalSize))

	// Second pass: compute checksums with progress
	type fileChecksum struct {
		relativePath string
		checksum     string
	}
	var checksums []fileChecksum
	var processedSize int64

	for i, file := range files {
		// Compute relative path
		relPath, err := filepath.Rel(absDirPath, file.path)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error computing relative path: %v\n", err)
			continue
		}

		// Convert Windows paths to use forward slashes for consistency
		relPath = filepath.ToSlash(relPath)

		// Compute SHA1 checksum
		checksum, err := computeSHA1(file.path)
		if err != nil {
			fmt.Fprintf(os.Stderr, "\nWarning: failed to compute checksum for %s: %v\n", relPath, err)
			continue
		}

		checksums = append(checksums, fileChecksum{
			relativePath: relPath,
			checksum:     checksum,
		})

		processedSize += file.size

		// Display progress
		progress := float64(processedSize) / float64(totalSize) * 100
		fmt.Printf("\rProgress: %.1f%% (%d/%d files, %s/%s)", 
			progress, i+1, len(files), 
			formatBytes(processedSize), formatBytes(totalSize))
	}
	fmt.Println() // New line after progress

	// Sort by relative path for consistent output
	sort.Slice(checksums, func(i, j int) bool {
		return checksums[i].relativePath < checksums[j].relativePath
	})

	// Write to checksum.txt
	outputPath := filepath.Join(absDirPath, "checksum.txt")
	outputFile, err := os.Create(outputPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating output file: %v\n", err)
		os.Exit(1)
	}
	defer outputFile.Close()

	for _, fc := range checksums {
		_, err := fmt.Fprintf(outputFile, "%s\t%s\n", fc.relativePath, fc.checksum)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error writing to output file: %v\n", err)
			os.Exit(1)
		}
	}

	fmt.Printf("Successfully computed checksums for %d files\n", len(checksums))
	fmt.Printf("Output written to: %s\n", outputPath)
}

func formatBytes(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

func computeSHA1(filePath string) (string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer file.Close()

	hash := sha1.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}

	return fmt.Sprintf("%x", hash.Sum(nil)), nil
}
