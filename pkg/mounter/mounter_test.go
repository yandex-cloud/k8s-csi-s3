package mounter

import (
	"os"
	"path/filepath"
	"testing"
)

func TestUnmountNonExistentPath(t *testing.T) {
	path := filepath.Join(t.TempDir(), "does-not-exist")
	if err := Unmount(path); err != nil {
		t.Fatalf("expected nil for non-existent path, got: %v", err)
	}
}

func TestUnmountNotMountPoint(t *testing.T) {
	dir := t.TempDir()
	if err := Unmount(dir); err != nil {
		t.Fatalf("expected nil for non-mount directory, got: %v", err)
	}
	if _, err := os.Stat(dir); err != nil {
		t.Fatalf("expected non-mount directory to be preserved, got stat error: %v", err)
	}
}
