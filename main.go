package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: webm-to-gif <input.webm> [output.gif]")
		os.Exit(1)
	}

	inputPath := os.Args[1]
	outputPath := "output.gif"
	if len(os.Args) >= 3 {
		outputPath = os.Args[2]
	}

	// Check if input file exists
	if _, err := os.Stat(inputPath); os.IsNotExist(err) {
		log.Fatalf("Input file not found: %s", inputPath)
	}

	// Create output directory if needed
	if err := os.MkdirAll(filepath.Dir(outputPath), 0755); err != nil {
		log.Fatalf("Failed to create output directory: %v", err)
	}

	// Convert webm to gif using ffmpeg
	cmd := exec.Command("ffmpeg",
		"-i", inputPath,
		"-vf", "fps=10,scale=480:-1:flags=lanczos",
		"-c:v", "gif",
		outputPath,
	)

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	fmt.Printf("Converting %s to %s...\n", inputPath, outputPath)
	if err := cmd.Run(); err != nil {
		log.Fatalf("Failed to convert: %v", err)
	}

	fmt.Printf("Conversion complete: %s\n", outputPath)
}
