//go:build !windows

package get

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAtomicCopyFile(t *testing.T) {
	for _, tc := range []struct {
		name    string
		oldMode os.FileMode
		mode    int
	}{
		{name: "new file", mode: 0755},
		{name: "new owner-only file", mode: 0700},
		{name: "retain owner-only permissions", oldMode: 0700, mode: 0755},
		{name: "retain shared execute permissions", oldMode: 0755, mode: 0700},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			src := filepath.Join(dir, "source")
			dst := filepath.Join(dir, "binary")
			contents := []byte("new binary contents")
			if err := os.WriteFile(src, contents, 0600); err != nil {
				t.Fatal(err)
			}
			if tc.oldMode != 0 {
				if err := os.WriteFile(dst, []byte("old binary"), tc.oldMode); err != nil {
					t.Fatal(err)
				}
			}

			n, err := AtomicCopyFile(src, dst, tc.mode)
			if err != nil {
				t.Fatal(err)
			}
			if n != int64(len(contents)) {
				t.Errorf("copied %d bytes, want %d", n, len(contents))
			}
			for _, path := range []string{src, dst} {
				got, err := os.ReadFile(path)
				if err != nil || string(got) != string(contents) {
					t.Fatalf("contents of %s: %q, %v", path, got, err)
				}
			}
			info, err := os.Stat(dst)
			if err != nil {
				t.Fatal(err)
			}
			wantMode := os.FileMode(tc.mode)
			if tc.oldMode != 0 {
				wantMode = tc.oldMode
			}
			if info.Mode().Perm() != wantMode {
				t.Errorf("permissions = %o, want %o", info.Mode().Perm(), wantMode)
			}
			entries, err := os.ReadDir(dir)
			if err != nil || len(entries) != 2 {
				t.Fatalf("unexpected files after installation: %v, %v", entries, err)
			}
		})
	}
}

func TestAtomicCopyFilePreservesDestinationSymlink(t *testing.T) {
	for _, tc := range []struct {
		name     string
		relative bool
		missing  bool
		chained  bool
	}{
		{name: "absolute link"},
		{name: "relative link", relative: true},
		{name: "absolute dangling link", missing: true},
		{name: "relative dangling link", relative: true, missing: true},
		{name: "chained link", relative: true, chained: true},
		{name: "chained dangling link", relative: true, chained: true, missing: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			src := filepath.Join(dir, "source")
			targetDir := filepath.Join(dir, "versions")
			if err := os.Mkdir(targetDir, 0755); err != nil {
				t.Fatal(err)
			}
			target := filepath.Join(targetDir, "binary")
			dst := filepath.Join(dir, "binary")
			if err := os.WriteFile(src, []byte("new binary"), 0755); err != nil {
				t.Fatal(err)
			}
			if !tc.missing {
				if err := os.WriteFile(target, []byte("old binary"), 0755); err != nil {
					t.Fatal(err)
				}
			}
			link := target
			if tc.relative {
				link = filepath.Join("versions", "binary")
			}
			if tc.chained {
				if err := os.Symlink(link, filepath.Join(dir, "indirect")); err != nil {
					t.Fatal(err)
				}
				link = "indirect"
			}
			if err := os.Symlink(link, dst); err != nil {
				t.Fatal(err)
			}
			if _, err := AtomicCopyFile(src, dst, 0755); err != nil {
				t.Fatal(err)
			}
			if got, err := os.Readlink(dst); err != nil || got != link {
				t.Fatalf("destination symlink changed: %q, %v", got, err)
			}
			if got, err := os.ReadFile(target); err != nil || string(got) != "new binary" {
				t.Fatalf("symlink target was not updated: %q, %v", got, err)
			}
			entries, err := os.ReadDir(targetDir)
			if err != nil || len(entries) != 1 {
				t.Fatalf("unexpected target directory entries: %v, %v", entries, err)
			}
		})
	}
}

func TestAtomicCopyFileRejectsSymlinkLoop(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "source")
	dst := filepath.Join(dir, "binary")
	if err := os.WriteFile(src, []byte("new binary"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("binary", dst); err != nil {
		t.Fatal(err)
	}
	if _, err := AtomicCopyFile(src, dst, 0755); err == nil {
		t.Fatal("expected symlink loop to be rejected")
	}
	if got, err := os.Readlink(dst); err != nil || got != "binary" {
		t.Fatalf("symlink loop was changed: %q, %v", got, err)
	}
}
