package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoad(t *testing.T) {
	dir := t.TempDir()

	cfg, err := Load("", dir)
	if err != nil || cfg.CheckHeadings {
		t.Fatalf("without config file: cfg=%+v err=%v", cfg, err)
	}

	if err := os.WriteFile(filepath.Join(dir, DefaultFile), []byte("check_headings: true\n"), 0644); err != nil {
		t.Fatal(err)
	}
	cfg, err = Load("", dir)
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.CheckHeadings {
		t.Error("config file in the vault root not loaded")
	}
}

func TestLoadExplicitMissingFile(t *testing.T) {
	dir := t.TempDir()
	if _, err := Load(filepath.Join(dir, "missing.yaml"), dir); err == nil {
		t.Error("expected an error for a missing explicit config file")
	}
}
