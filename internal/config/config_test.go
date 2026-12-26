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
