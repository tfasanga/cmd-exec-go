package main

import (
	"bytes"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestMainExecution(t *testing.T) {
	// Integration test that runs the main program
	t.Run("Main runs without error", func(t *testing.T) {
		// Build the program
		buildCmd := exec.Command("go", "build", "-o", "cmd-exec-go-test", ".")
		err := buildCmd.Run()
		if err != nil {
			t.Fatalf("Failed to build program: %v", err)
		}
		defer os.Remove("cmd-exec-go-test")

		// Run the program
		cmd := exec.Command("./cmd-exec-go-test")
		var stdout, stderr bytes.Buffer
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr

		err = cmd.Run()
		if err != nil {
			t.Logf("Stdout: %s", stdout.String())
			t.Logf("Stderr: %s", stderr.String())
			t.Fatalf("Program exited with error: %v", err)
		}

		// Check that output contains directory listing
		output := stdout.String()
		if len(output) == 0 {
			t.Error("Expected output from ls command")
		}

		// Output should contain typical ls -l output patterns
		// (permissions, links, owner, size, etc.)
		if !strings.Contains(output, "total") && len(output) < 10 {
			t.Logf("Output: %s", output)
			t.Error("Output doesn't look like ls -l output")
		}
	})

	t.Run("Main exits cleanly on success", func(t *testing.T) {
		buildCmd := exec.Command("go", "build", "-o", "cmd-exec-go-test", ".")
		err := buildCmd.Run()
		if err != nil {
			t.Fatalf("Failed to build program: %v", err)
		}
		defer os.Remove("cmd-exec-go-test")

		cmd := exec.Command("./cmd-exec-go-test")
		err = cmd.Run()

		// Should exit with code 0
		if err != nil {
			if exitErr, ok := err.(*exec.ExitError); ok {
				t.Errorf("Expected exit code 0, got %d", exitErr.ExitCode())
			} else {
				t.Errorf("Failed to run: %v", err)
			}
		}
	})
}

func TestMainPackageStructure(t *testing.T) {
	t.Run("Main package imports exec package", func(t *testing.T) {
		// Verify that the main.go file exists and is readable
		_, err := os.Stat("main.go")
		if err != nil {
			t.Fatalf("main.go not found: %v", err)
		}

		// Read main.go to verify it imports the exec package
		content, err := os.ReadFile("main.go")
		if err != nil {
			t.Fatalf("Failed to read main.go: %v", err)
		}

		contentStr := string(content)
		if !strings.Contains(contentStr, "github.com/tfasanga/cmd-exec-go/exec") {
			t.Error("main.go should import the exec package")
		}
	})

	t.Run("Main creates local machine", func(t *testing.T) {
		content, err := os.ReadFile("main.go")
		if err != nil {
			t.Fatalf("Failed to read main.go: %v", err)
		}

		contentStr := string(content)
		if !strings.Contains(contentStr, "NewLocalMachine") {
			t.Error("main.go should create a local machine")
		}
	})

	t.Run("Main uses CommandInOut", func(t *testing.T) {
		content, err := os.ReadFile("main.go")
		if err != nil {
			t.Fatalf("Failed to read main.go: %v", err)
		}

		contentStr := string(content)
		if !strings.Contains(contentStr, "NewCommandInOut") {
			t.Error("main.go should use CommandInOut")
		}
	})
}

func TestMainFunctionality(t *testing.T) {
	t.Run("Main uses RunCmd method", func(t *testing.T) {
		content, err := os.ReadFile("main.go")
		if err != nil {
			t.Fatalf("Failed to read main.go: %v", err)
		}

		contentStr := string(content)
		if !strings.Contains(contentStr, "RunCmd") {
			t.Error("main.go should use RunCmd method")
		}
	})

	t.Run("Main handles errors", func(t *testing.T) {
		content, err := os.ReadFile("main.go")
		if err != nil {
			t.Fatalf("Failed to read main.go: %v", err)
		}

		contentStr := string(content)
		if !strings.Contains(contentStr, "if err != nil") {
			t.Error("main.go should handle errors")
		}
		if !strings.Contains(contentStr, "os.Exit(1)") {
			t.Error("main.go should exit with code 1 on error")
		}
	})
}

func TestMainWithInvalidCommand(t *testing.T) {
	// This test would require modifying main.go to accept command as argument
	// For now, we test that main can be built and runs
	t.Run("Main can be compiled", func(t *testing.T) {
		cmd := exec.Command("go", "build", "-o", "/dev/null", ".")
		err := cmd.Run()
		if err != nil {
			t.Errorf("Failed to compile main: %v", err)
		}
	})
}

func TestMainDependencies(t *testing.T) {
	t.Run("Exec package is available", func(t *testing.T) {
		_, err := os.Stat("exec")
		if err != nil {
			t.Errorf("exec package directory not found: %v", err)
		}
	})

	t.Run("Go.mod exists", func(t *testing.T) {
		_, err := os.Stat("go.mod")
		if err != nil {
			t.Errorf("go.mod not found: %v", err)
		}
	})

	t.Run("Module name is correct", func(t *testing.T) {
		content, err := os.ReadFile("go.mod")
		if err != nil {
			t.Fatalf("Failed to read go.mod: %v", err)
		}

		contentStr := string(content)
		if !strings.Contains(contentStr, "github.com/tfasanga/cmd-exec-go") {
			t.Error("go.mod should declare correct module name")
		}
	})
}
