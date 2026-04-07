package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSaveAndLoad(t *testing.T) {
	dir := t.TempDir()
	cfg := DefaultConfig("test-project")

	if err := Save(dir, cfg); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	loaded, err := Load(dir)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	if loaded.ProjectName != "test-project" {
		t.Errorf("expected project name 'test-project', got %q", loaded.ProjectName)
	}
	if loaded.Version != "0.1.0" {
		t.Errorf("expected version '0.1.0', got %q", loaded.Version)
	}
}

func TestLoadMissingConfig(t *testing.T) {
	dir := t.TempDir()
	_, err := Load(dir)
	if err == nil {
		t.Fatal("expected error when config is missing")
	}
}

func TestExists(t *testing.T) {
	dir := t.TempDir()

	if Exists(dir) {
		t.Error("expected Exists to return false for empty dir")
	}

	if err := Save(dir, DefaultConfig("test")); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	if !Exists(dir) {
		t.Error("expected Exists to return true after Save")
	}
}

func TestConfigFilePermissions(t *testing.T) {
	dir := t.TempDir()
	cfg := DefaultConfig("perm-test")

	if err := Save(dir, cfg); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	path := filepath.Join(dir, ".agentforge", "agentforge.json")
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("Stat failed: %v", err)
	}

	perm := info.Mode().Perm()
	if perm&0o200 == 0 {
		t.Errorf("expected config file to be writable, got permissions %o", perm)
	}
}
