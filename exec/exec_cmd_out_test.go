package exec

import (
	"bytes"
	"strings"
	"testing"
)

func TestNewCommandInOut(t *testing.T) {
	t.Run("Creates CommandInOut with all writers and reader", func(t *testing.T) {
		var out, err, log bytes.Buffer
		var in bytes.Buffer

		io := NewCommandInOut(&out, &err, &log, &in)

		if io == nil {
			t.Fatal("Expected non-nil CommandInOut")
		}
		if io.Out() != &out {
			t.Error("Out() doesn't match expected writer")
		}
		if io.Err() != &err {
			t.Error("Err() doesn't match expected writer")
		}
		if io.Log() != &log {
			t.Error("Log() doesn't match expected writer")
		}
		if io.In() != &in {
			t.Error("In() doesn't match expected reader")
		}
	})

	t.Run("Creates CommandInOut with nil values", func(t *testing.T) {
		io := NewCommandInOut(nil, nil, nil, nil)

		if io == nil {
			t.Fatal("Expected non-nil CommandInOut")
		}
		if io.Out() != nil {
			t.Error("Out() should be nil")
		}
		if io.Err() != nil {
			t.Error("Err() should be nil")
		}
		if io.Log() != nil {
			t.Error("Log() should be nil")
		}
		if io.In() != nil {
			t.Error("In() should be nil")
		}
	})
}

func TestNewBufferedInOut(t *testing.T) {
	t.Run("Creates BufferedInOut with empty buffers", func(t *testing.T) {
		io := NewBufferedInOut()

		if io == nil {
			t.Fatal("Expected non-nil BufferedInOut")
		}
		if io.Out() == nil {
			t.Error("Out() should not be nil")
		}
		if io.Err() == nil {
			t.Error("Err() should not be nil")
		}
		if io.Log() == nil {
			t.Error("Log() should not be nil")
		}
		if io.In() == nil {
			t.Error("In() should not be nil")
		}
	})

	t.Run("Buffers are writable", func(t *testing.T) {
		io := NewBufferedInOut()

		_, err := io.Out().Write([]byte("test output"))
		if err != nil {
			t.Errorf("Failed to write to Out(): %v", err)
		}

		_, err = io.Err().Write([]byte("test error"))
		if err != nil {
			t.Errorf("Failed to write to Err(): %v", err)
		}

		_, err = io.Log().Write([]byte("test log"))
		if err != nil {
			t.Errorf("Failed to write to Log(): %v", err)
		}
	})
}

func TestNewBufferedInOutWithLog(t *testing.T) {
	t.Run("Creates BufferedInOut with custom log writer", func(t *testing.T) {
		var logBuffer bytes.Buffer
		io := NewBufferedInOutWithLog(&logBuffer)

		if io == nil {
			t.Fatal("Expected non-nil BufferedInOut")
		}
		if io.Out() == nil {
			t.Error("Out() should not be nil")
		}
		if io.Err() == nil {
			t.Error("Err() should not be nil")
		}
		if io.Log() == nil {
			t.Error("Log() should not be nil")
		}
		if io.In() == nil {
			t.Error("In() should not be nil")
		}
	})

	t.Run("Log writes to custom writer", func(t *testing.T) {
		var logBuffer bytes.Buffer
		io := NewBufferedInOutWithLog(&logBuffer)

		testMsg := "test log message"
		_, err := io.Log().Write([]byte(testMsg))
		if err != nil {
			t.Errorf("Failed to write to Log(): %v", err)
		}

		if logBuffer.String() != testMsg {
			t.Errorf("Expected log buffer to contain '%s', got '%s'", testMsg, logBuffer.String())
		}
	})

	t.Run("Creates BufferedInOut with nil log writer", func(t *testing.T) {
		io := NewBufferedInOutWithLog(nil)

		if io == nil {
			t.Fatal("Expected non-nil BufferedInOut")
		}
		if io.Log() == nil {
			t.Error("Log() should not be nil even with nil writer")
		}
	})
}

func TestBufferedInOut_GetOut(t *testing.T) {
	t.Run("Returns empty string for empty buffer", func(t *testing.T) {
		io := NewBufferedInOut()
		if io.GetOut() != "" {
			t.Error("Expected empty string")
		}
	})

	t.Run("Returns written output", func(t *testing.T) {
		io := NewBufferedInOut()
		testOutput := "test output data"
		io.Out().Write([]byte(testOutput))

		if io.GetOut() != testOutput {
			t.Errorf("Expected '%s', got '%s'", testOutput, io.GetOut())
		}
	})

	t.Run("Returns multi-line output", func(t *testing.T) {
		io := NewBufferedInOut()
		testOutput := "line 1\nline 2\nline 3"
		io.Out().Write([]byte(testOutput))

		if io.GetOut() != testOutput {
			t.Errorf("Expected '%s', got '%s'", testOutput, io.GetOut())
		}
	})
}

func TestBufferedInOut_GetErr(t *testing.T) {
	t.Run("Returns empty string for empty buffer", func(t *testing.T) {
		io := NewBufferedInOut()
		if io.GetErr() != "" {
			t.Error("Expected empty string")
		}
	})

	t.Run("Returns written error", func(t *testing.T) {
		io := NewBufferedInOut()
		testError := "test error data"
		io.Err().Write([]byte(testError))

		if io.GetErr() != testError {
			t.Errorf("Expected '%s', got '%s'", testError, io.GetErr())
		}
	})
}

func TestBufferedInOut_GetLog(t *testing.T) {
	t.Run("Returns empty string for empty buffer", func(t *testing.T) {
		io := NewBufferedInOut()
		if io.GetLog() != "" {
			t.Error("Expected empty string")
		}
	})

	t.Run("Returns written log", func(t *testing.T) {
		io := NewBufferedInOut()
		testLog := "test log data"
		io.Log().Write([]byte(testLog))

		if io.GetLog() != testLog {
			t.Errorf("Expected '%s', got '%s'", testLog, io.GetLog())
		}
	})

	t.Run("Returns empty string when using custom log writer", func(t *testing.T) {
		var logBuffer bytes.Buffer
		io := NewBufferedInOutWithLog(&logBuffer)

		io.Log().Write([]byte("test"))

		// GetLog should return empty string because logBuffer is nil
		if io.GetLog() != "" {
			t.Errorf("Expected empty string, got '%s'", io.GetLog())
		}
	})
}

func TestBufferedInOut_GetCombinedOutput(t *testing.T) {
	t.Run("Returns only stdout when stderr is empty", func(t *testing.T) {
		io := NewBufferedInOut()
		testOut := "stdout content"
		io.Out().Write([]byte(testOut))

		result := io.GetCombinedOutput()
		if result != testOut {
			t.Errorf("Expected '%s', got '%s'", testOut, result)
		}
	})

	t.Run("Returns formatted output when both stdout and stderr have content", func(t *testing.T) {
		io := NewBufferedInOut()
		testOut := "stdout content"
		testErr := "stderr content"
		io.Out().Write([]byte(testOut))
		io.Err().Write([]byte(testErr))

		result := io.GetCombinedOutput()
		expected := "stdout:\nstdout content\nstderr:\nstderr content\n"

		if result != expected {
			t.Errorf("Expected:\n%s\nGot:\n%s", expected, result)
		}
	})

	t.Run("Returns empty string when both are empty", func(t *testing.T) {
		io := NewBufferedInOut()

		result := io.GetCombinedOutput()
		if result != "" {
			t.Errorf("Expected empty string, got '%s'", result)
		}
	})

	t.Run("Handles multi-line output correctly", func(t *testing.T) {
		io := NewBufferedInOut()
		testOut := "line 1\nline 2"
		testErr := "error 1\nerror 2"
		io.Out().Write([]byte(testOut))
		io.Err().Write([]byte(testErr))

		result := io.GetCombinedOutput()
		if !strings.Contains(result, testOut) {
			t.Error("Result should contain stdout")
		}
		if !strings.Contains(result, testErr) {
			t.Error("Result should contain stderr")
		}
	})
}

func TestBufferedInOut_In(t *testing.T) {
	t.Run("Can read from input buffer", func(t *testing.T) {
		// BufferedInOut uses bytes.Buffer for input, we need to write to it through reflection
		// or use NewCommandInOut instead for testing input
		var inBuf bytes.Buffer
		inBuf.Write([]byte("test input"))

		testIO := NewCommandInOut(nil, nil, nil, &inBuf)

		buf := make([]byte, 10)
		n, err := testIO.In().Read(buf)
		if err != nil {
			t.Errorf("Failed to read from In(): %v", err)
		}
		if n != 10 {
			t.Errorf("Expected to read 10 bytes, got %d", n)
		}
		if string(buf) != "test input" {
			t.Errorf("Expected 'test input', got '%s'", string(buf))
		}
	})
}

func TestInOut_Interfaces(t *testing.T) {
	t.Run("inOut implements CommandInOut", func(t *testing.T) {
		var _ CommandInOut = &inOut{}
	})

	t.Run("BufferedInOut implements CommandInOut", func(t *testing.T) {
		var _ CommandInOut = &BufferedInOut{}
	})
}
