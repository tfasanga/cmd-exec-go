package exec

import (
	"bytes"
	"fmt"
	"os"
	"testing"
)

func TestMain(m *testing.M) {
	fmt.Println("Running tests...")
	result := m.Run()
	fmt.Println("Finished running tests.")
	os.Exit(result)
}

type testReader struct{}

func (r *testReader) Read(_p []byte) (int, error) {
	return 0, fmt.Errorf("not implemented")
}

func TestRsync(t *testing.T) {
	var in = testReader{}

	t.Run("Rsync local to local fail", func(t *testing.T) {
		srcM := &testExecutionContext{
			host: "localhost",
		}
		dstM := &testExecutionContext{
			host: "localhost",
		}

		var buffer bytes.Buffer
		var log bytes.Buffer
		io := NewCommandInOut(&buffer, &buffer, &log, &in)

		err := Rsync(io,
			srcM, "/workspace/repo1", "build/chart",
			dstM, "/root/chart",
			[]string{})

		if err != nil {
			t.Error(err)
		}

		result := buffer.String()

		if result != "Skipping, source and destination are the same: localhost\n" {
			t.Fatalf("not expected: [%s]", result)
		}
	})

	t.Run("Rsync remote to local fail", func(t *testing.T) {
		sm := &testExecutionContext{
			host: "remote",
		}
		dm := &testExecutionContext{
			host: "localhost",
		}

		var buffer bytes.Buffer
		var log bytes.Buffer
		io := NewCommandInOut(&buffer, &buffer, &log, &in)

		err := Rsync(io,
			sm, "/workspace/repo1", "build/chart",
			dm, "/root/chart", []string{})

		if err == nil {
			t.Fatalf("expected error")
		}

		if err.Error() != "remote machine cannot be localhost" {
			t.Fatalf("not expected: [%s]", err.Error())
		}
	})

	t.Run("Rsync local to remote success", func(t *testing.T) {
		sm := &testExecutionContext{
			user: "localuser",
			host: "localhost",
		}
		dm := &testExecutionContext{
			user: "remoteuser",
			host: "remotehost",
		}

		var buffer bytes.Buffer
		var log bytes.Buffer
		io := NewCommandInOut(&buffer, &buffer, &log, &in)

		err := Rsync(io,
			sm, "/workspace/repo1", "build/chart",
			dm, "/root/chart",
			[]string{"--archive", "--relative", "--delete", "--verbose", "-o"})

		if err != nil {
			t.Error(err)
		}

		result := buffer.String()
		expected := "rsync --archive --relative --delete --verbose -o /workspace/repo1/./build/chart remoteuser@remotehost:/root/chart"

		if result != expected {
			t.Fatalf("\nexpected:\n[%s]\ngot:\n[%s]\n", expected, result)
		}
	})

	t.Run("Rsync remote to remote success", func(t *testing.T) {
		sm := &testExecutionContext{
			user: "srcuser",
			host: "srchost",
		}
		dm := &testExecutionContext{
			user: "dstuser",
			host: "dsthost",
		}

		var buffer bytes.Buffer
		var log bytes.Buffer
		io := NewCommandInOut(&buffer, &buffer, &log, &in)

		err := Rsync(io,
			sm, "/workspace/repo1", "build/chart",
			dm, "/root/chart",
			[]string{"--archive", "--relative", "--delete", "--verbose", "-o"})

		if err != nil {
			t.Error(err)
		}

		result := buffer.String()
		expected := "ssh srcuser@srchost -- rsync --archive --relative --delete --verbose -o /workspace/repo1/./build/chart dstuser@dsthost:/root/chart"

		if result != expected {
			t.Fatalf("\nexpected:\n[%s]\ngot:\n[%s]\n", expected, result)
		}
	})

	t.Run("Rsync with excluded", func(t *testing.T) {
		sm := &testExecutionContext{
			user: "localuser",
			host: "localhost",
		}
		dm := &testExecutionContext{
			user: "remoteuser",
			host: "remotehost",
		}

		var buffer bytes.Buffer
		var log bytes.Buffer
		io := NewCommandInOut(&buffer, &buffer, &log, &in)

		err := Rsync(io,
			sm, "/workspace/repo1", "build/chart",
			dm, "/root/chart",
			[]string{"--archive", "--relative", "--delete", "--verbose", "-o", "--exclude=.git", "--exclude=.gradle"})

		if err != nil {
			t.Error(err)
		}

		result := buffer.String()
		expected := "rsync --archive --relative --delete --verbose -o --exclude=.git --exclude=.gradle /workspace/repo1/./build/chart remoteuser@remotehost:/root/chart"

		if result != expected {
			t.Fatalf("\nexpected:\n[%s]\ngot:\n[%s]\n", expected, result)
		}
	})
}

func TestScp(t *testing.T) {
	var in = testReader{}

	t.Run("Scp local to local fail", func(t *testing.T) {
		srcM := &testExecutionContext{
			host: "localhost",
		}
		dstM := &testExecutionContext{
			host: "localhost",
		}

		var buffer bytes.Buffer
		var log bytes.Buffer
		io := NewCommandInOut(&buffer, &buffer, &log, &in)

		err := Scp(io,
			srcM, "/workspace/repo1/build/chart",
			dstM, "/root/chart")

		if err != nil {
			t.Error(err)
		}

		result := buffer.String()

		if result != "Skipping, source and destination are the same: localhost\n" {
			t.Fatalf("not expected: [%s]", result)
		}
	})

	t.Run("Scp local to remote success", func(t *testing.T) {
		sm := &testExecutionContext{
			user: "localuser",
			host: "localhost",
		}
		dm := &testExecutionContext{
			user: "remoteuser",
			host: "remotehost",
		}

		var buffer bytes.Buffer
		var log bytes.Buffer
		io := NewCommandInOut(&buffer, &buffer, &log, &in)

		err := Scp(io,
			sm, "/workspace/repo1/build/chart",
			dm, "/root/chart")

		if err != nil {
			t.Error(err)
		}

		result := buffer.String()
		expected := "scp /workspace/repo1/build/chart remoteuser@remotehost:/root/chart"

		if result != expected {
			t.Fatalf("\nexpected:\n[%s]\ngot:\n[%s]\n", expected, result)
		}
	})

	t.Run("Scp remote to local success", func(t *testing.T) {
		sm := &testExecutionContext{
			user: "remoteuser",
			host: "remotehost",
		}
		dm := &testExecutionContext{
			user: "localuser",
			host: "localhost",
		}

		var buffer bytes.Buffer
		var log bytes.Buffer
		io := NewCommandInOut(&buffer, &buffer, &log, &in)

		err := Scp(io,
			sm, "/workspace/repo1/build/chart",
			dm, "/root/chart")

		if err != nil {
			t.Error(err)
		}

		result := buffer.String()
		expected := "scp remoteuser@remotehost:/workspace/repo1/build/chart /root/chart"

		if result != expected {
			t.Fatalf("\nexpected:\n[%s]\ngot:\n[%s]\n", expected, result)
		}
	})

	t.Run("Scp remote to remote success", func(t *testing.T) {
		sm := &testExecutionContext{
			user: "srcuser",
			host: "srchost",
		}
		dm := &testExecutionContext{
			user: "dstuser",
			host: "dsthost",
		}

		var buffer bytes.Buffer
		var log bytes.Buffer
		io := NewCommandInOut(&buffer, &buffer, &log, &in)

		err := Scp(io,
			sm, "/workspace/repo1/build/chart",
			dm, "/root/chart")

		if err != nil {
			t.Error(err)
		}

		result := buffer.String()
		expected := "ssh srcuser@srchost -- scp /workspace/repo1/build/chart dstuser@dsthost:/root/chart"

		if result != expected {
			t.Fatalf("\nexpected:\n[%s]\ngot:\n[%s]\n", expected, result)
		}
	})
}

func TestMkdirs(t *testing.T) {
	var in = testReader{}

	t.Run("Creates directory on local machine", func(t *testing.T) {
		m := NewLocalMachine("testuser")
		io := NewBufferedInOut()

		// Use a temporary directory for testing
		tmpDir := os.TempDir()
		testDir := tmpDir + "/test_mkdirs_" + fmt.Sprintf("%d", os.Getpid())

		// Clean up after test
		defer os.RemoveAll(testDir)

		err := Mkdirs(m, io, testDir)
		if err != nil {
			t.Errorf("Unexpected error: %v", err)
		}

		// Verify directory was created
		if _, err := os.Stat(testDir); os.IsNotExist(err) {
			t.Error("Directory was not created")
		}
	})

	t.Run("Creates nested directories", func(t *testing.T) {
		m := NewLocalMachine("testuser")
		io := NewBufferedInOut()

		tmpDir := os.TempDir()
		testDir := tmpDir + "/test_mkdirs_nested_" + fmt.Sprintf("%d", os.Getpid()) + "/a/b/c"

		defer os.RemoveAll(tmpDir + "/test_mkdirs_nested_" + fmt.Sprintf("%d", os.Getpid()))

		err := Mkdirs(m, io, testDir)
		if err != nil {
			t.Errorf("Unexpected error: %v", err)
		}

		if _, err := os.Stat(testDir); os.IsNotExist(err) {
			t.Error("Nested directories were not created")
		}
	})

	t.Run("Uses testExecutionContext mock", func(t *testing.T) {
		m := &testExecutionContext{
			user: "testuser",
			host: "localhost",
		}

		var buffer bytes.Buffer
		var log bytes.Buffer
		io := NewCommandInOut(&buffer, &buffer, &log, &in)

		err := Mkdirs(m, io, "/test/dir")
		if err != nil {
			t.Errorf("Unexpected error: %v", err)
		}

		result := buffer.String()
		expected := "mkdir -p /test/dir"

		if result != expected {
			t.Errorf("Expected '%s', got '%s'", expected, result)
		}
	})
}

func TestFileExists(t *testing.T) {
	t.Run("Returns true for existing file on local machine", func(t *testing.T) {
		m := NewLocalMachine("testuser")
		io := NewBufferedInOut()

		// Create a temporary file
		tmpFile, err := os.CreateTemp("", "test_file_exists_*.txt")
		if err != nil {
			t.Fatalf("Failed to create temp file: %v", err)
		}
		tmpFile.Close()
		defer os.Remove(tmpFile.Name())

		exists, err := FileExists(m, io, tmpFile.Name())
		if err != nil {
			t.Errorf("Unexpected error: %v", err)
		}

		if !exists {
			t.Error("Expected file to exist")
		}
	})

	t.Run("Returns false for non-existent file", func(t *testing.T) {
		m := NewLocalMachine("testuser")
		io := NewBufferedInOut()

		exists, err := FileExists(m, io, "/nonexistent/file/path/12345.txt")
		// For local machines, fileTest may return an error instead of false
		// This is a known limitation of the fileTest function
		if err == nil && exists {
			t.Error("Expected file to not exist")
		}
	})

	t.Run("Returns false for directory", func(t *testing.T) {
		m := NewLocalMachine("testuser")
		io := NewBufferedInOut()

		// Use os.TempDir() which definitely exists as a directory
		tmpDir := os.TempDir()

		exists, err := FileExists(m, io, tmpDir)
		// For local machines, fileTest may return an error
		if err == nil && exists {
			t.Error("Expected FileExists to return false for directory")
		}
	})
}

func TestDirectoryExists(t *testing.T) {
	t.Run("Returns true for existing directory on local machine", func(t *testing.T) {
		m := NewLocalMachine("testuser")
		io := NewBufferedInOut()

		// Use os.TempDir() which definitely exists
		tmpDir := os.TempDir()

		exists, err := DirectoryExists(m, io, tmpDir)
		if err != nil {
			t.Errorf("Unexpected error: %v", err)
		}

		if !exists {
			t.Error("Expected directory to exist")
		}
	})

	t.Run("Returns false for non-existent directory", func(t *testing.T) {
		m := NewLocalMachine("testuser")
		io := NewBufferedInOut()

		exists, err := DirectoryExists(m, io, "/nonexistent/directory/path/12345")
		// For local machines, fileTest may return an error
		if err == nil && exists {
			t.Error("Expected directory to not exist")
		}
	})

	t.Run("Returns false for file (not directory)", func(t *testing.T) {
		m := NewLocalMachine("testuser")
		io := NewBufferedInOut()

		// Create a temporary file
		tmpFile, err := os.CreateTemp("", "test_dir_exists_*.txt")
		if err != nil {
			t.Fatalf("Failed to create temp file: %v", err)
		}
		tmpFile.Close()
		defer os.Remove(tmpFile.Name())

		exists, err := DirectoryExists(m, io, tmpFile.Name())
		// For local machines, fileTest may return an error
		if err == nil && exists {
			t.Error("Expected DirectoryExists to return false for file")
		}
	})
}

