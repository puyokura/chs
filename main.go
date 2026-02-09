package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
)

const version = "1.0.0"

func main() {
	args := os.Args[1:]

	// Check for --help, --version, or --edit first
	if len(args) >= 1 {
		switch args[0] {
		case "--help":
			showHelp()
			os.Exit(0)
		case "--version":
			fmt.Printf("chs version %s\n", version)
			os.Exit(0)
		case "--edit", "-e":
			editCheatSheet(args[1:])
			os.Exit(0)
		}
	}

	// Validate arguments
	if len(args) == 0 {
		showHelp()
		os.Exit(1)
	}

	// Build path from arguments
	homeDir, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintf(os.Stderr, "chs: failed to get home directory: %v\n", err)
		os.Exit(1)
	}

	cheatsheetPath := filepath.Join(homeDir, ".chs", filepath.Join(args...))

	// Check if file exists
	fileInfo, err := os.Stat(cheatsheetPath)
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Fprintf(os.Stderr, "chs: no entry for %s\n", args[0])
			os.Exit(1)
		} else {
			fmt.Fprintf(os.Stderr, "chs: error accessing file: %v\n", err)
			os.Exit(1)
		}
	}

	// Ensure it's a regular file
	if !fileInfo.Mode().IsRegular() {
		fmt.Fprintf(os.Stderr, "chs: not a regular file: %s\n", cheatsheetPath)
		os.Exit(1)
	}

	// Open and copy file to stdout
	file, err := os.Open(cheatsheetPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "chs: error opening file: %v\n", err)
		os.Exit(1)
	}
	defer file.Close()

	_, err = io.Copy(os.Stdout, file)
	if err != nil {
		fmt.Fprintf(os.Stderr, "chs: error reading file: %v\n", err)
		os.Exit(1)
	}
}

func editCheatSheet(args []string) {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "chs: no command specified for editing")
		os.Exit(1)
	}

	homeDir, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintf(os.Stderr, "chs: failed to get home directory: %v\n", err)
		os.Exit(1)
	}

	cheatsheetPath := filepath.Join(homeDir, ".chs", filepath.Join(args...))

	// Ensure the directory exists
	dir := filepath.Dir(cheatsheetPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		fmt.Fprintf(os.Stderr, "chs: failed to create directory: %v\n", err)
		os.Exit(1)
	}

	// Determine editor
	editor := os.Getenv("EDITOR")
	if editor == "" {
		editor = "nano"
	}

	// Execute editor
	cmd := exec.Command(editor, cheatsheetPath)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "chs: error running editor: %v\n", err)
		os.Exit(1)
	}
}

func showHelp() {
	helpText := `Usage:
  chs <command> [subcommand ...]

Description:
  Print a personal command cheatsheet from ~/.chs/

Examples:
  chs tar
  chs git commit

Options:
  --help      Show this help and exit
  --version   Show version and exit
  --edit, -e  Edit the cheat sheet file`
	fmt.Println(helpText)
}