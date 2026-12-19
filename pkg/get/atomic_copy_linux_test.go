package get

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func TestAtomicCopyFileRunningExecutable(t *testing.T) {
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	dst := filepath.Join(t.TempDir(), "binary")
	if _, err := CopyFileP(executable, dst, 0755); err != nil {
		t.Fatal(err)
	}
	before, err := os.Stat(dst)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, dst, "-test.run=^TestAtomicCopyFileProcess$")
	cmd.Env = append(os.Environ(), "ARKADE_TEST_RUNNING_BINARY=1")
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		stdin.Close()
		if cmd.ProcessState == nil {
			cmd.Process.Kill()
			cmd.Wait()
		}
	}()
	reader := bufio.NewReader(stdout)
	if line, err := reader.ReadString('\n'); err != nil || line != "ready\n" {
		t.Fatalf("process did not become ready: %q, %v", line, err)
	}

	if _, err := CopyFileP(executable, dst, 0755); !errors.Is(err, syscall.ETXTBSY) {
		t.Fatalf("expected direct copy to fail with text file busy, got %v", err)
	}
	if _, err := AtomicCopyFile(executable, dst, 0755); err != nil {
		t.Fatalf("replace running binary: %v", err)
	}
	after, err := os.Stat(dst)
	if err != nil {
		t.Fatal(err)
	}
	if os.SameFile(before, after) {
		t.Fatal("replacement reused the running executable's inode")
	}
	if err := stdin.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := io.Copy(io.Discard, reader); err != nil {
		t.Fatal(err)
	}
	if err := cmd.Wait(); err != nil {
		t.Fatalf("original process failed after replacement: %v", err)
	}
	if output, err := exec.CommandContext(ctx, dst, "-test.run=^TestAtomicCopyFileProcess$").CombinedOutput(); err != nil {
		t.Fatalf("replacement executable failed: %s, %v", output, err)
	}
}

func TestAtomicCopyFileProcess(t *testing.T) {
	if os.Getenv("ARKADE_TEST_RUNNING_BINARY") != "1" {
		return
	}
	fmt.Println("ready")
	if _, err := io.Copy(io.Discard, os.Stdin); err != nil {
		t.Fatal(err)
	}
}
