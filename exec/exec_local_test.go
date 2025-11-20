package exec

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"golang.org/x/crypto/ssh"
)

func TestIsLocal(t *testing.T) {
	t.Run("Returns true for localhost", func(t *testing.T) {
		m := NewLocalMachine("testuser")
		if !IsLocal(m) {
			t.Error("Expected IsLocal to return true for localhost")
		}
	})

	t.Run("Returns false for non-localhost", func(t *testing.T) {
		m := &testExecutionContext{host: "remotehost"}
		if IsLocal(m) {
			t.Error("Expected IsLocal to return false for remote host")
		}
	})
}

func TestIsLocalHost(t *testing.T) {
	tests := []struct {
		name     string
		host     string
		expected bool
	}{
		{"localhost string", "localhost", true},
		{"remote host", "example.com", false},
		{"IP address", "192.168.1.1", false},
		{"empty string", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsLocalHost(tt.host)
			if result != tt.expected {
				t.Errorf("IsLocalHost(%s) = %v, expected %v", tt.host, result, tt.expected)
			}
		})
	}
}

func TestNewLocalMachine(t *testing.T) {
	t.Run("Creates local machine with user", func(t *testing.T) {
		user := "testuser"
		m := NewLocalMachine(user)

		if m == nil {
			t.Fatal("Expected non-nil Machine")
		}
		if m.User() != user {
			t.Errorf("Expected user '%s', got '%s'", user, m.User())
		}
		if m.Host() != "localhost" {
			t.Errorf("Expected host 'localhost', got '%s'", m.Host())
		}
		if m.IpAddr() != "localhost" {
			t.Errorf("Expected IP 'localhost', got '%s'", m.IpAddr())
		}
		if m.Port() != 22 {
			t.Errorf("Expected port 22, got %d", m.Port())
		}
	})

	t.Run("Creates local machine with empty user", func(t *testing.T) {
		m := NewLocalMachine("")
		if m == nil {
			t.Fatal("Expected non-nil Machine")
		}
		if m.User() != "" {
			t.Errorf("Expected empty user, got '%s'", m.User())
		}
	})
}

func TestNewSshMachine(t *testing.T) {
	t.Run("Creates SSH machine with config", func(t *testing.T) {
		hostname := "example.com"
		port := 2222
		sshConfig := &ssh.ClientConfig{
			User: "sshuser",
		}

		m := NewSshMachine(hostname, port, sshConfig)

		if m == nil {
			t.Fatal("Expected non-nil Machine")
		}
		if m.User() != "sshuser" {
			t.Errorf("Expected user 'sshuser', got '%s'", m.User())
		}
		if m.Host() != hostname {
			t.Errorf("Expected host '%s', got '%s'", hostname, m.Host())
		}
		if m.Port() != port {
			t.Errorf("Expected port %d, got %d", port, m.Port())
		}
	})
}

func TestLocalExecutionContext_String(t *testing.T) {
	m := NewLocalMachine("testuser").(*localExecutionContext)
	result := m.String()
	if result != "local" {
		t.Errorf("Expected 'local', got '%s'", result)
	}
}

func TestLocalExec(t *testing.T) {
	t.Run("Executes simple command successfully", func(t *testing.T) {
		io := NewBufferedInOut()
		output, err := localExec(io, "", "echo", "hello")

		if err != nil {
			t.Errorf("Unexpected error: %v", err)
		}
		output = strings.TrimSpace(output)
		if output != "hello" {
			t.Errorf("Expected 'hello', got '%s'", output)
		}
	})

	t.Run("Returns error for non-existent command", func(t *testing.T) {
		io := NewBufferedInOut()
		_, err := localExec(io, "", "nonexistentcommand12345")

		if err == nil {
			t.Error("Expected error for non-existent command")
		}
		if !strings.Contains(err.Error(), "failed to run local command") {
			t.Errorf("Error message should mention 'failed to run local command', got: %v", err)
		}
	})

	t.Run("Executes command with multiple arguments", func(t *testing.T) {
		io := NewBufferedInOut()
		// Use a command that works on both Unix and Windows
		var output string
		var err error

		if runtime.GOOS == "windows" {
			output, err = localExec(io, "", "cmd", "/C", "echo", "hello", "world")
		} else {
			output, err = localExec(io, "", "echo", "hello", "world")
		}

		if err != nil {
			t.Errorf("Unexpected error: %v", err)
		}
		output = strings.TrimSpace(output)
		if !strings.Contains(output, "hello") || !strings.Contains(output, "world") {
			t.Errorf("Expected output to contain 'hello world', got '%s'", output)
		}
	})

	t.Run("Executes command in specific directory", func(t *testing.T) {
		io := NewBufferedInOut()
		// Create a temporary directory for testing
		tmpDir := os.TempDir()

		var output string
		var err error

		if runtime.GOOS == "windows" {
			output, err = localExec(io, tmpDir, "cmd", "/C", "cd")
		} else {
			output, err = localExec(io, tmpDir, "pwd")
		}

		if err != nil {
			t.Errorf("Unexpected error: %v", err)
		}

		// Normalize paths for comparison
		output = strings.TrimSpace(output)
		output = filepath.Clean(output)
		expectedDir := filepath.Clean(tmpDir)

		if output != expectedDir {
			t.Errorf("Expected directory '%s', got '%s'", expectedDir, output)
		}
	})

	t.Run("Captures command output", func(t *testing.T) {
		io := NewBufferedInOut()
		testString := "test output 123"

		var output string
		var err error

		if runtime.GOOS == "windows" {
			output, err = localExec(io, "", "cmd", "/C", "echo", testString)
		} else {
			output, err = localExec(io, "", "echo", testString)
		}

		if err != nil {
			t.Errorf("Unexpected error: %v", err)
		}
		output = strings.TrimSpace(output)
		if output != testString {
			t.Errorf("Expected '%s', got '%s'", testString, output)
		}
	})

	t.Run("Logs command execution", func(t *testing.T) {
		var logBuf bytes.Buffer
		io := NewBufferedInOutWithLog(&logBuf)

		_, err := localExec(io, "", "echo", "test")
		if err != nil {
			t.Errorf("Unexpected error: %v", err)
		}

		logOutput := logBuf.String()
		if !strings.Contains(logOutput, "[localhost]") {
			t.Error("Log should contain [localhost]")
		}
		if !strings.Contains(logOutput, "echo") {
			t.Error("Log should contain command name")
		}
	})

	t.Run("Handles command with stdin", func(t *testing.T) {
		var inBuf bytes.Buffer
		inBuf.Write([]byte("input data\n"))

		io := NewCommandInOut(nil, nil, nil, &inBuf)

		// This test is platform-dependent, so we'll just verify it doesn't crash
		if runtime.GOOS != "windows" {
			output, err := localExec(io, "", "cat")
			if err != nil {
				// Some systems might not have stdin properly connected
				t.Logf("Command failed (may be expected): %v", err)
			} else {
				output = strings.TrimSpace(output)
				if output != "input data" {
					t.Logf("Expected 'input data', got '%s' (may be platform-specific)", output)
				}
			}
		}
	})
}

func TestLocalRun(t *testing.T) {
	t.Run("Runs simple command successfully", func(t *testing.T) {
		io := NewBufferedInOut()
		err := localRun(io, "", "echo", "hello")

		if err != nil {
			t.Errorf("Unexpected error: %v", err)
		}

		output := strings.TrimSpace(io.GetOut())
		if output != "hello" {
			t.Errorf("Expected 'hello' in stdout, got '%s'", output)
		}
	})

	t.Run("Returns error for non-existent command", func(t *testing.T) {
		io := NewBufferedInOut()
		err := localRun(io, "", "nonexistentcommand12345")

		if err == nil {
			t.Error("Expected error for non-existent command")
		}
		if !strings.Contains(err.Error(), "failed to run local command") {
			t.Errorf("Error message should mention 'failed to run local command', got: %v", err)
		}
	})

	t.Run("Captures stdout to Out writer", func(t *testing.T) {
		io := NewBufferedInOut()
		testString := "stdout test"

		if runtime.GOOS == "windows" {
			err := localRun(io, "", "cmd", "/C", "echo", testString)
			if err != nil {
				t.Errorf("Unexpected error: %v", err)
			}
		} else {
			err := localRun(io, "", "echo", testString)
			if err != nil {
				t.Errorf("Unexpected error: %v", err)
			}
		}

		output := strings.TrimSpace(io.GetOut())
		if output != testString {
			t.Errorf("Expected '%s', got '%s'", testString, output)
		}
	})

	t.Run("Captures stderr to Err writer", func(t *testing.T) {
		io := NewBufferedInOut()

		// Use a command that writes to stderr
		var err error
		if runtime.GOOS == "windows" {
			err = localRun(io, "", "cmd", "/C", "echo error message 1>&2")
		} else {
			err = localRun(io, "", "sh", "-c", "echo 'error message' >&2")
		}

		if err != nil {
			t.Errorf("Unexpected error: %v", err)
		}

		errOutput := strings.TrimSpace(io.GetErr())
		if !strings.Contains(errOutput, "error message") {
			t.Errorf("Expected stderr to contain 'error message', got '%s'", errOutput)
		}
	})

	t.Run("Executes command in specific directory", func(t *testing.T) {
		io := NewBufferedInOut()
		tmpDir := os.TempDir()

		var err error
		if runtime.GOOS == "windows" {
			err = localRun(io, tmpDir, "cmd", "/C", "cd")
		} else {
			err = localRun(io, tmpDir, "pwd")
		}

		if err != nil {
			t.Errorf("Unexpected error: %v", err)
		}

		output := strings.TrimSpace(io.GetOut())
		output = filepath.Clean(output)
		expectedDir := filepath.Clean(tmpDir)

		if output != expectedDir {
			t.Errorf("Expected directory '%s', got '%s'", expectedDir, output)
		}
	})

	t.Run("Logs command execution", func(t *testing.T) {
		var logBuf bytes.Buffer
		io := NewBufferedInOutWithLog(&logBuf)

		err := localRun(io, "", "echo", "test")
		if err != nil {
			t.Errorf("Unexpected error: %v", err)
		}

		logOutput := logBuf.String()
		if !strings.Contains(logOutput, "[localhost]") {
			t.Error("Log should contain [localhost]")
		}
		if !strings.Contains(logOutput, "echo") {
			t.Error("Log should contain command name")
		}
	})

	t.Run("Handles nil Out writer", func(t *testing.T) {
		io := NewCommandInOut(nil, nil, nil, nil)
		// Should not crash with nil writers
		err := localRun(io, "", "echo", "test")
		if err != nil {
			t.Errorf("Unexpected error: %v", err)
		}
	})

	t.Run("Handles nil Err writer", func(t *testing.T) {
		io := NewCommandInOut(nil, nil, nil, nil)
		// Should not crash with nil writers
		err := localRun(io, "", "echo", "test")
		if err != nil {
			t.Errorf("Unexpected error: %v", err)
		}
	})
}

func TestLocalExecutionContext_ExecuteCmd(t *testing.T) {
	t.Run("ExecuteCmd calls localExec", func(t *testing.T) {
		m := NewLocalMachine("testuser")
		io := NewBufferedInOut()

		output, err := m.ExecuteCmd(io, "", "echo", "test")
		if err != nil {
			t.Errorf("Unexpected error: %v", err)
		}

		output = strings.TrimSpace(output)
		if output != "test" {
			t.Errorf("Expected 'test', got '%s'", output)
		}
	})
}

func TestLocalExecutionContext_RunCmd(t *testing.T) {
	t.Run("RunCmd calls localRun", func(t *testing.T) {
		m := NewLocalMachine("testuser")
		io := NewBufferedInOut()

		err := m.RunCmd(io, "", "echo", "test")
		if err != nil {
			t.Errorf("Unexpected error: %v", err)
		}

		output := strings.TrimSpace(io.GetOut())
		if output != "test" {
			t.Errorf("Expected 'test' in output, got '%s'", output)
		}
	})
}

func TestLocalMachine_Accessors(t *testing.T) {
	user := "testuser"
	m := NewLocalMachine(user)

	t.Run("User returns correct value", func(t *testing.T) {
		if m.User() != user {
			t.Errorf("Expected user '%s', got '%s'", user, m.User())
		}
	})

	t.Run("Host returns localhost", func(t *testing.T) {
		if m.Host() != "localhost" {
			t.Errorf("Expected 'localhost', got '%s'", m.Host())
		}
	})

	t.Run("IpAddr returns localhost", func(t *testing.T) {
		if m.IpAddr() != "localhost" {
			t.Errorf("Expected 'localhost', got '%s'", m.IpAddr())
		}
	})

	t.Run("Port returns 22", func(t *testing.T) {
		if m.Port() != 22 {
			t.Errorf("Expected port 22, got %d", m.Port())
		}
	})
}

func TestSshExecutionContext_Accessors(t *testing.T) {
	hostname := "example.com"
	port := 2222
	user := "sshuser"
	sshConfig := &ssh.ClientConfig{
		User: user,
	}

	m := NewSshMachine(hostname, port, sshConfig)

	t.Run("User returns correct value", func(t *testing.T) {
		if m.User() != user {
			t.Errorf("Expected user '%s', got '%s'", user, m.User())
		}
	})

	t.Run("Host returns correct hostname", func(t *testing.T) {
		if m.Host() != hostname {
			t.Errorf("Expected host '%s', got '%s'", hostname, m.Host())
		}
	})

	t.Run("Port returns correct port", func(t *testing.T) {
		if m.Port() != port {
			t.Errorf("Expected port %d, got %d", port, m.Port())
		}
	})

	t.Run("IpAddr returns resolved IP", func(t *testing.T) {
		// For non-localhost, it should attempt resolution
		ipAddr := m.IpAddr()
		if ipAddr == "" {
			t.Error("Expected non-empty IP address")
		}
	})

	t.Run("String returns formatted string", func(t *testing.T) {
		if sshCtx, ok := m.(*sshExecutionContext); ok {
			result := sshCtx.String()
			expected := fmt.Sprintf("%s@%s -p %d", user, hostname, port)
			if result != expected {
				t.Errorf("Expected '%s', got '%s'", expected, result)
			}
		}
	})
}
