package get

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAtomicCopyFileFailurePreservesDestination(t *testing.T) {
	for _, failure := range []string{"missing source", "source directory", "destination directory"} {
		t.Run(failure, func(t *testing.T) {
			dir := t.TempDir()
			src := filepath.Join(dir, "source")
			dst := filepath.Join(dir, "binary")
			if failure == "destination directory" {
				if err := os.Mkdir(dst, 0755); err != nil {
					t.Fatal(err)
				}
			}
			oldPath := dst
			if failure == "destination directory" {
				oldPath = filepath.Join(dst, "existing")
			}
			if err := os.WriteFile(oldPath, []byte("old contents"), 0700); err != nil {
				t.Fatal(err)
			}
			switch failure {
			case "source directory":
				if err := os.Mkdir(src, 0755); err != nil {
					t.Fatal(err)
				}
			case "destination directory":
				if err := os.WriteFile(src, []byte("new contents"), 0600); err != nil {
					t.Fatal(err)
				}
			}

			if _, err := AtomicCopyFile(src, dst, 0755); err == nil {
				t.Fatal("expected installation to fail")
			}
			got, err := os.ReadFile(oldPath)
			if err != nil || string(got) != "old contents" {
				t.Fatalf("old destination changed: %q, %v", got, err)
			}
			leftovers, err := filepath.Glob(filepath.Join(dir, ".arkade-tmp-*"))
			if err != nil || len(leftovers) != 0 {
				t.Fatalf("temporary files left after failure: %v, %v", leftovers, err)
			}
		})
	}
}
