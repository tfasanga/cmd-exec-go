package exec

import (
	"fmt"
	"strings"
	"testing"

	"golang.org/x/crypto/ssh"
)

func TestSshExecutionContext_String(t *testing.T) {
	t.Run("Formats string with default port", func(t *testing.T) {
		sshConfig := &ssh.ClientConfig{User: "testuser"}
		m := NewSshMachine("example.com", 22, sshConfig)
		sshCtx, ok := m.(*sshExecutionContext)
		if !ok {
			t.Fatal("Expected *sshExecutionContext")
		}

		result := sshCtx.String()
		expected := "testuser@example.com -p 22"

		if result != expected {
			t.Errorf("Expected '%s', got '%s'", expected, result)
		}
	})

	t.Run("Formats string with custom port", func(t *testing.T) {
		sshConfig := &ssh.ClientConfig{User: "admin"}
		m := NewSshMachine("server.local", 2222, sshConfig)
		sshCtx, ok := m.(*sshExecutionContext)
		if !ok {
			t.Fatal("Expected *sshExecutionContext")
		}

		result := sshCtx.String()
		expected := "admin@server.local -p 2222"

		if result != expected {
			t.Errorf("Expected '%s', got '%s'", expected, result)
		}
	})

	t.Run("Formats string with empty user", func(t *testing.T) {
		sshConfig := &ssh.ClientConfig{User: ""}
		m := NewSshMachine("host", 22, sshConfig)
		sshCtx, ok := m.(*sshExecutionContext)
		if !ok {
			t.Fatal("Expected *sshExecutionContext")
		}

		result := sshCtx.String()
		if !strings.Contains(result, "@host") {
			t.Errorf("Expected result to contain '@host', got '%s'", result)
		}
	})
}

func TestSshExecutionContext_ExecuteCmd_EmptyHost(t *testing.T) {
	t.Run("Returns error when host is empty", func(t *testing.T) {
		sshConfig := &ssh.ClientConfig{User: "user"}
		m := NewSshMachine("", 22, sshConfig)

		io := NewBufferedInOut()

		_, err := m.ExecuteCmd(io, "", "echo", "test")
		if err == nil {
			t.Error("Expected error for empty hostname")
		}

		if !strings.Contains(err.Error(), "remote hostname is not set") {
			t.Errorf("Error should mention hostname not set, got: %v", err)
		}
	})
}

func TestSshExecutionContext_AccessorMethods(t *testing.T) {
	hostname := "test.example.com"
	port := 2222
	user := "sshuser"
	sshConfig := &ssh.ClientConfig{User: user}

	m := NewSshMachine(hostname, port, sshConfig)

	t.Run("User returns config user", func(t *testing.T) {
		if m.User() != user {
			t.Errorf("Expected user '%s', got '%s'", user, m.User())
		}
	})

	t.Run("Host returns hostname", func(t *testing.T) {
		if m.Host() != hostname {
			t.Errorf("Expected host '%s', got '%s'", hostname, m.Host())
		}
	})

	t.Run("Port returns port number", func(t *testing.T) {
		if m.Port() != port {
			t.Errorf("Expected port %d, got %d", port, m.Port())
		}
	})

	t.Run("IpAddr returns resolved address", func(t *testing.T) {
		ipAddr := m.IpAddr()
		if ipAddr == "" {
			t.Error("Expected non-empty IP address")
		}
	})
}

func TestSshExecutionContext_IpAddr_Caching(t *testing.T) {
	t.Run("IpAddr is cached after first call", func(t *testing.T) {
		sshConfig := &ssh.ClientConfig{User: "user"}
		m := NewSshMachine("localhost", 22, sshConfig)
		sshCtx, ok := m.(*sshExecutionContext)
		if !ok {
			t.Fatal("Expected *sshExecutionContext")
		}

		// First call
		ip1 := m.IpAddr()
		if sshCtx.ipAddr == "" {
			t.Error("Expected ipAddr to be cached after first call")
		}

		// Second call
		ip2 := m.IpAddr()
		if ip1 != ip2 {
			t.Error("Expected same IP address on subsequent calls")
		}
	})

	t.Run("IpAddr initially empty", func(t *testing.T) {
		sshConfig := &ssh.ClientConfig{User: "user"}
		m := NewSshMachine("example.com", 22, sshConfig)
		sshCtx, ok := m.(*sshExecutionContext)
		if !ok {
			t.Fatal("Expected *sshExecutionContext")
		}

		if sshCtx.ipAddr != "" {
			t.Error("Expected ipAddr to be empty before first IpAddr() call")
		}
	})
}

func TestJoinHostPort_WithSshMachine(t *testing.T) {
	t.Run("Joins host and port correctly for SSH connection", func(t *testing.T) {
		result := joinHostPort("example.com", 22)
		expected := "example.com:22"
		if result != expected {
			t.Errorf("Expected '%s', got '%s'", expected, result)
		}
	})

	t.Run("Joins IPv6 and port with brackets", func(t *testing.T) {
		result := joinHostPort("::1", 2222)
		expected := "[::1]:2222"
		if result != expected {
			t.Errorf("Expected '%s', got '%s'", expected, result)
		}
	})
}

func TestSshExecutionContext_UserFromConfig(t *testing.T) {
	t.Run("Uses user from SSH config", func(t *testing.T) {
		users := []string{"root", "admin", "deploy", ""}

		for _, user := range users {
			t.Run(fmt.Sprintf("user=%s", user), func(t *testing.T) {
				sshConfig := &ssh.ClientConfig{User: user}
				m := NewSshMachine("host", 22, sshConfig)

				if m.User() != user {
					t.Errorf("Expected user '%s', got '%s'", user, m.User())
				}
			})
		}
	})
}

func TestSshExecutionContext_PortVariations(t *testing.T) {
	tests := []struct {
		name string
		port int
	}{
		{"Standard SSH port", 22},
		{"Custom port", 2222},
		{"High port", 8022},
		{"Port 0", 0},
		{"Max port", 65535},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sshConfig := &ssh.ClientConfig{User: "user"}
			m := NewSshMachine("host", tt.port, sshConfig)

			if m.Port() != tt.port {
				t.Errorf("Expected port %d, got %d", tt.port, m.Port())
			}

			// Verify String() includes the port
			str := m.(*sshExecutionContext).String()
			expectedPort := fmt.Sprintf("-p %d", tt.port)
			if !strings.Contains(str, expectedPort) {
				t.Errorf("Expected String() to contain '%s', got '%s'", expectedPort, str)
			}
		})
	}
}

// Note: Tests for actual SSH connection (remoteExec, remoteRun) are skipped
// because they require a real SSH server to test against. These functions
// are integration tested through the main program execution.
// The error handling paths (empty host, etc.) are tested above.
