package vault

import (
	"os"
	"path/filepath"
	"testing"
)

func writeFiles(t *testing.T, root string, paths ...string) {
	t.Helper()
	for _, p := range paths {
		full := filepath.Join(root, p)
		if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte("x"), 0644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestScanObsidianFormats(t *testing.T) {
	dir := t.TempDir()
	files := []string{"a.avif", "a.m4a", "a.3gp", "a.mkv", "a.ogv", "a.base"}
	writeFiles(t, dir, files...)

	v, err := Scan(dir, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if v.Assets[f] == nil {
			t.Errorf("%s not recognized as attachment", f)
		}
	}
}

func TestScanRoot(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, "vault/Home.md")

	if _, err := Scan(filepath.Join(dir, "vault", "Home.md"), nil, nil); err == nil {
		t.Error("expected an error when the vault is a file")
	}
	if _, err := Scan(filepath.Join(dir, "missing"), nil, nil); err == nil {
		t.Error("expected an error when the vault does not exist")
	}

	link := filepath.Join(dir, "link")
	if err := os.Symlink(filepath.Join(dir, "vault"), link); err != nil {
		t.Skip(err)
	}
	v, err := Scan(link, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(v.Notes) != 1 {
		t.Errorf("symlinked vault: expected 1 note, got %d", len(v.Notes))
	}
}

func TestScanExcludeNestedDir(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, "a/old/X.md", "b/old/Y.md", "a/Z.md")

	v, err := Scan(dir, []string{"a/old/"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if v.Notes["a/old/X.md"] != nil {
		t.Error("a/old should be excluded")
	}
	if v.Notes["b/old/Y.md"] == nil || v.Notes["a/Z.md"] == nil {
		t.Error("only a/old should be excluded")
	}
}
