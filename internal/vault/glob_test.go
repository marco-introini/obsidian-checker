package vault

import "testing"

func TestMatchesAny(t *testing.T) {
	tests := []struct {
		pattern, path string
		want          bool
	}{
		{"**/*.excalidraw.md", "a.excalidraw.md", true},
		{"**/*.excalidraw.md", "x/y/a.excalidraw.md", true},
		{"**/*.excalidraw.md", "x/a.md", false},
		{"*.tmp.md", "x/a.tmp.md", true},
		{"x/*.md", "x/a.md", true},
		{"x/*.md", "x/y/a.md", false},
		{"x/**", "x/y/a.md", true},
		{"x/**/a.md", "x/a.md", true},
	}
	for _, tt := range tests {
		if got := matchesAny([]string{tt.pattern}, tt.path); got != tt.want {
			t.Errorf("%q on %q: want %v, got %v", tt.pattern, tt.path, tt.want, got)
		}
	}
}

func TestScanExcludePatterns(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, "Home.md", "x/d.excalidraw.md")

	v, err := Scan(dir, nil, []string{"**/*.excalidraw.md"})
	if err != nil {
		t.Fatal(err)
	}
	if len(v.Notes) != 1 {
		t.Errorf("expected 1 note, got %d", len(v.Notes))
	}
	if _, err := Scan(dir, nil, []string{"[a"}); err == nil {
		t.Error("expected an error for an invalid pattern")
	}
}
