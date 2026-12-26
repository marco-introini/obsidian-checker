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

func TestResolveAssetByName(t *testing.T) {
	v := New("/vault")
	v.AddAsset("img/foto.png")

	for _, ci := range []bool{true, false} {
		if v.ResolveAsset("foto.png", "", ci) == nil {
			t.Errorf("ci=%v: foto.png should resolve to img/foto.png", ci)
		}
	}
	if v.ResolveAsset("Foto.png", "", false) != nil {
		t.Error("Foto.png should not resolve in case-sensitive mode")
	}
}

func TestResolveNoteByNameWithExtension(t *testing.T) {
	v := New("/vault")
	v.AddNote("sub/Nota.md")
	v.AddNote("sub/Board.canvas")

	assertNote(t, v, "nota.md", "", true, "sub/Nota.md")
	assertNote(t, v, "Board.canvas", "", true, "sub/Board.canvas")
}
