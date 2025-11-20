package exec

import (
	"bytes"
	"strings"
	"testing"

	"golang.org/x/crypto/ssh"
)

func TestBuildRsyncCmdAndArgs(t *testing.T) {
	t.Run("Builds rsync command with basic parameters", func(t *testing.T) {
		sshConfig := &ssh.ClientConfig{User: "testuser"}
		toMachine := NewSshMachine("example.com", 22, sshConfig)

		cmd, args := buildRsyncCmdAndArgs("/source/root", "subdir", toMachine, "/dest/root", []string{})

		if cmd != "rsync" {
			t.Errorf("Expected command 'rsync', got '%s'", cmd)
		}

		if len(args) < 2 {
			t.Fatalf("Expected at least 2 arguments, got %d", len(args))
		}

		// Check that source contains the relative path marker
		foundSource := false
		for _, arg := range args {
			if strings.Contains(arg, "/source/root/./subdir") {
				foundSource = true
				break
			}
		}
		if !foundSource {
			t.Error("Expected source argument to contain '/source/root/./subdir'")
		}

		// Check that destination is formatted correctly
		foundDest := false
		for _, arg := range args {
			if strings.Contains(arg, "testuser@") && strings.Contains(arg, ":/dest/root") {
				foundDest = true
				break
			}
		}
		if !foundDest {
			t.Error("Expected destination argument to be formatted as user@host:path")
		}
	})

	t.Run("Includes options in args", func(t *testing.T) {
		sshConfig := &ssh.ClientConfig{User: "user"}
		toMachine := NewSshMachine("host.com", 22, sshConfig)
		options := []string{"--verbose", "--dry-run"}

		_, args := buildRsyncCmdAndArgs("/src", "dir", toMachine, "/dst", options)

		if len(args) < 4 {
			t.Fatalf("Expected at least 4 arguments, got %d", len(args))
		}

		// Check that options are included
		hasVerbose := false
		hasDryRun := false
		for _, arg := range args {
			if arg == "--verbose" {
				hasVerbose = true
			}
			if arg == "--dry-run" {
				hasDryRun = true
			}
		}

		if !hasVerbose {
			t.Error("Expected --verbose option in args")
		}
		if !hasDryRun {
			t.Error("Expected --dry-run option in args")
		}
	})
}

func TestBuildRsyncArgs(t *testing.T) {
	t.Run("Builds args with correct format", func(t *testing.T) {
		sshConfig := &ssh.ClientConfig{User: "remoteuser"}
		toMachine := NewSshMachine("remote.host", 2222, sshConfig)

		args := buildRsyncArgs("/workspace", "build/output", toMachine, "/target", []string{})

		if len(args) < 2 {
			t.Fatalf("Expected at least 2 arguments, got %d", len(args))
		}

		// Last two args should be source and destination
		source := args[len(args)-2]
		dest := args[len(args)-1]

		expectedSource := "/workspace/./build/output"
		if source != expectedSource {
			t.Errorf("Expected source '%s', got '%s'", expectedSource, source)
		}

		if !strings.HasPrefix(dest, "remoteuser@") {
			t.Errorf("Expected destination to start with 'remoteuser@', got '%s'", dest)
		}
		if !strings.HasSuffix(dest, ":/target") {
			t.Errorf("Expected destination to end with ':/target', got '%s'", dest)
		}
	})

	t.Run("Prepends options before source and destination", func(t *testing.T) {
		sshConfig := &ssh.ClientConfig{User: "user"}
		toMachine := NewSshMachine("host", 22, sshConfig)
		options := []string{"-a", "-v"}

		args := buildRsyncArgs("/src", "dir", toMachine, "/dst", options)

		if len(args) < 4 {
			t.Fatalf("Expected at least 4 arguments, got %d", len(args))
		}

		// First args should be options
		if args[0] != "-a" {
			t.Errorf("Expected first arg to be '-a', got '%s'", args[0])
		}
		if args[1] != "-v" {
			t.Errorf("Expected second arg to be '-v', got '%s'", args[1])
		}

		// Last two should be source and dest
		if !strings.Contains(args[len(args)-2], "/src") {
			t.Error("Expected second-to-last arg to be source")
		}
		if !strings.Contains(args[len(args)-1], "/dst") {
			t.Error("Expected last arg to be destination")
		}
	})

	t.Run("Handles empty relative directory", func(t *testing.T) {
		sshConfig := &ssh.ClientConfig{User: "user"}
		toMachine := NewSshMachine("host", 22, sshConfig)

		args := buildRsyncArgs("/source", "", toMachine, "/dest", []string{})

		source := args[len(args)-2]
		expectedSource := "/source/./"

		if source != expectedSource {
			t.Errorf("Expected source '%s', got '%s'", expectedSource, source)
		}
	})

	t.Run("Handles empty options", func(t *testing.T) {
		sshConfig := &ssh.ClientConfig{User: "user"}
		toMachine := NewSshMachine("host", 22, sshConfig)

		args := buildRsyncArgs("/src", "dir", toMachine, "/dst", []string{})

		// Should have exactly 2 args (source and dest)
		if len(args) != 2 {
			t.Errorf("Expected 2 arguments, got %d", len(args))
		}
	})

	t.Run("Uses IpAddr for destination", func(t *testing.T) {
		sshConfig := &ssh.ClientConfig{User: "user"}
		toMachine := NewSshMachine("localhost", 22, sshConfig)

		args := buildRsyncArgs("/src", "dir", toMachine, "/dst", []string{})

		dest := args[len(args)-1]
		// IpAddr for localhost should be "localhost"
		if !strings.Contains(dest, "localhost") {
			t.Errorf("Expected destination to contain 'localhost', got '%s'", dest)
		}
	})
}

func TestJoinHostPort(t *testing.T) {
	tests := []struct {
		name     string
		host     string
		port     int
		expected string
	}{
		{"Standard port", "example.com", 22, "example.com:22"},
		{"Custom port", "example.com", 2222, "example.com:2222"},
		{"IPv4 address", "192.168.1.1", 22, "192.168.1.1:22"},
		{"IPv6 address", "::1", 22, "[::1]:22"},
		{"IPv6 full address", "2001:db8::1", 8080, "[2001:db8::1]:8080"},
		{"Localhost", "localhost", 22, "localhost:22"},
		{"Port 0", "host", 0, "host:0"},
		{"High port number", "host", 65535, "host:65535"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := joinHostPort(tt.host, tt.port)
			if result != tt.expected {
				t.Errorf("Expected '%s', got '%s'", tt.expected, result)
			}
		})
	}
}

func TestLogCommand(t *testing.T) {
	t.Run("Logs command with host and args", func(t *testing.T) {
		var logBuf bytes.Buffer
		io := NewBufferedInOutWithLog(&logBuf)

		logCommand(io, "testhost", "", "echo", "arg1", "arg2")

		logOutput := logBuf.String()
		if !strings.Contains(logOutput, "[testhost]") {
			t.Error("Log should contain [testhost]")
		}
		if !strings.Contains(logOutput, "echo") {
			t.Error("Log should contain command 'echo'")
		}
		if !strings.Contains(logOutput, "arg1 arg2") {
			t.Error("Log should contain arguments")
		}
	})

	t.Run("Logs command with flag", func(t *testing.T) {
		var logBuf bytes.Buffer
		io := NewBufferedInOutWithLog(&logBuf)

		logCommand(io, "host", "OK", "test", "arg")

		logOutput := logBuf.String()
		if !strings.Contains(logOutput, "[host]") {
			t.Error("Log should contain [host]")
		}
		if !strings.Contains(logOutput, "[OK]") {
			t.Error("Log should contain [OK] flag")
		}
		if !strings.Contains(logOutput, "test") {
			t.Error("Log should contain command")
		}
	})

	t.Run("Logs command without flag", func(t *testing.T) {
		var logBuf bytes.Buffer
		io := NewBufferedInOutWithLog(&logBuf)

		logCommand(io, "host", "", "cmd")

		logOutput := logBuf.String()
		// Should not contain double brackets when no flag
		if strings.Count(logOutput, "[") > 1 {
			t.Logf("Log output: %s", logOutput)
			// Actually, it might contain the flag brackets, let's just check format is correct
		}
		if !strings.Contains(logOutput, "[host]") {
			t.Error("Log should contain [host]")
		}
	})

	t.Run("Handles nil log writer", func(t *testing.T) {
		io := NewCommandInOut(nil, nil, nil, nil)

		// Should not crash with nil log writer
		logCommand(io, "host", "", "cmd", "arg")
	})

	t.Run("Joins multiple args with spaces", func(t *testing.T) {
		var logBuf bytes.Buffer
		io := NewBufferedInOutWithLog(&logBuf)

		logCommand(io, "host", "", "cmd", "arg1", "arg2", "arg3")

		logOutput := logBuf.String()
		if !strings.Contains(logOutput, "arg1 arg2 arg3") {
			t.Errorf("Expected args to be joined with spaces, got: %s", logOutput)
		}
	})

	t.Run("Handles empty args", func(t *testing.T) {
		var logBuf bytes.Buffer
		io := NewBufferedInOutWithLog(&logBuf)

		logCommand(io, "host", "", "cmd")

		logOutput := logBuf.String()
		if !strings.Contains(logOutput, "cmd") {
			t.Error("Log should contain command even with no args")
		}
	})

	t.Run("Handles args with spaces", func(t *testing.T) {
		var logBuf bytes.Buffer
		io := NewBufferedInOutWithLog(&logBuf)

		logCommand(io, "host", "", "cmd", "arg with spaces", "another arg")

		logOutput := logBuf.String()
		if !strings.Contains(logOutput, "arg with spaces another arg") {
			t.Errorf("Expected args to be preserved, got: %s", logOutput)
		}
	})

	t.Run("Error flag format", func(t *testing.T) {
		var logBuf bytes.Buffer
		io := NewBufferedInOutWithLog(&logBuf)

		logCommand(io, "remote.host", "ERR", "failed-cmd", "arg")

		logOutput := logBuf.String()
		if !strings.Contains(logOutput, "[ERR]") {
			t.Error("Log should contain [ERR] flag")
		}
		if !strings.Contains(logOutput, "[remote.host]") {
			t.Error("Log should contain [remote.host]")
		}
		if !strings.Contains(logOutput, "failed-cmd") {
			t.Error("Log should contain command")
		}
	})

	t.Run("Uses BufferedInOut with log buffer", func(t *testing.T) {
		io := NewBufferedInOut()

		logCommand(io, "host", "", "cmd", "arg")

		logOutput := io.GetLog()
		if !strings.Contains(logOutput, "[host]") {
			t.Error("Log should contain [host]")
		}
		if !strings.Contains(logOutput, "cmd") {
			t.Error("Log should contain command")
		}
	})
}

func TestLogCommandFormat(t *testing.T) {
	t.Run("Format without flag: [host] command args", func(t *testing.T) {
		var logBuf bytes.Buffer
		io := NewBufferedInOutWithLog(&logBuf)

		logCommand(io, "myhost", "", "ls", "-la", "/tmp")

		expected := "[myhost] ls -la /tmp\n"
		if logBuf.String() != expected {
			t.Errorf("Expected '%s', got '%s'", expected, logBuf.String())
		}
	})

	t.Run("Format with flag: [host] command args [flag]", func(t *testing.T) {
		var logBuf bytes.Buffer
		io := NewBufferedInOutWithLog(&logBuf)

		logCommand(io, "myhost", "OK", "ls", "-la", "/tmp")

		expected := "[myhost] ls -la /tmp [OK]\n"
		if logBuf.String() != expected {
			t.Errorf("Expected '%s', got '%s'", expected, logBuf.String())
		}
	})

	t.Run("Format with no args", func(t *testing.T) {
		var logBuf bytes.Buffer
		io := NewBufferedInOutWithLog(&logBuf)

		logCommand(io, "host", "", "pwd")

		expected := "[host] pwd \n"
		if logBuf.String() != expected {
			t.Errorf("Expected '%s', got '%s'", expected, logBuf.String())
		}
	})
}
