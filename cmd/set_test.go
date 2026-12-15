package cmd

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBackupOnceKeepsTheFirstBackup(t *testing.T) {
	path := filepath.Join(t.TempDir(), "mirrorlist")
	backup := path + ".mirava-bak"

	if err := os.WriteFile(path, []byte("Server = https://original.example/$repo/os/$arch\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := backupOnce(path); err != nil {
		t.Fatalf("first backup: %v", err)
	}

	// A first set rewrote the file; a second set must not back that up.
	if err := os.WriteFile(path, []byte("Server = https://mirror.example/$repo/os/$arch\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := backupOnce(path); err != nil {
		t.Fatalf("second backup: %v", err)
	}

	got, err := os.ReadFile(backup)
	if err != nil {
		t.Fatal(err)
	}
	if want := "Server = https://original.example/$repo/os/$arch\n"; string(got) != want {
		t.Fatalf("backup = %q, want the original %q", got, want)
	}
}

func TestBackupOnceWithoutFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sources.list")
	if err := backupOnce(path); err != nil {
		t.Fatalf("backupOnce on a missing file: %v", err)
	}
	if _, err := os.Stat(path + ".mirava-bak"); !os.IsNotExist(err) {
		t.Fatalf("backup created for a missing file (err=%v)", err)
	}
}
