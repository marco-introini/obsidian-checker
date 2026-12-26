package vault

import "testing"

func assertNote(t *testing.T, v *Vault, target, sourceDir string, caseInsensitive bool, want string) {
	t.Helper()
	got := ""
	if n := v.ResolveNote(target, sourceDir, caseInsensitive); n != nil {
		got = n.RelPath
	}
	if got != want {
		t.Errorf("ResolveNote(%q, %q, ci=%v): want %q, got %q", target, sourceDir, caseInsensitive, want, got)
	}
}

func TestResolveNoteCaseSensitive(t *testing.T) {
	v := New("/vault")
	v.AddNote("sub/Nota.md")

	assertNote(t, v, "Nota", "", false, "sub/Nota.md")
	assertNote(t, v, "Nota.md", "", false, "sub/Nota.md")
	assertNote(t, v, "nota", "", false, "")
	assertNote(t, v, "sub/nota", "", false, "")
	assertNote(t, v, "./nota", "sub", false, "")
}
