package vault

import (
	"path/filepath"
	"strings"
)

type Note struct {
	Path     string
	RelPath  string
	Name     string
	BaseName string
}

func (n *Note) isMarkdown() bool {
	return strings.EqualFold(filepath.Ext(n.Name), ".md")
}

type Asset struct {
	Path    string
	RelPath string
	Name    string
}

type Vault struct {
	Root       string
	Notes      map[string]*Note
	Assets     map[string]*Asset
	noteIndex  map[string]*Note // lowercase relative path -> note
	nameIndex  map[string]*Note // lowercase file name -> preferred note
	assetIndex map[string]*Asset
}

func New(root string) *Vault {
	return &Vault{
		Root:       root,
		Notes:      make(map[string]*Note),
		Assets:     make(map[string]*Asset),
		noteIndex:  make(map[string]*Note),
		nameIndex:  make(map[string]*Note),
		assetIndex: make(map[string]*Asset),
	}
}

func (v *Vault) AddNote(relPath string) {
	name := filepath.Base(relPath)
	baseName := strings.TrimSuffix(name, filepath.Ext(name))

	note := &Note{
		Path:     filepath.Join(v.Root, relPath),
		RelPath:  relPath,
		Name:     name,
		BaseName: baseName,
	}

	v.Notes[relPath] = note
	v.noteIndex[strings.ToLower(relPath)] = note

	for _, key := range []string{name, baseName, baseName + ".md"} {
		key = strings.ToLower(key)
		if preferNote(note, v.nameIndex[key], key) {
			v.nameIndex[key] = note
		}
	}
}

// preferNote reports whether candidate is a better match than current for a
// link that contains only the note name. Among notes with the same name, the
// order is: exact file name, markdown file, fewest folders, alphabetical path.
func preferNote(candidate, current *Note, name string) bool {
	if current == nil {
		return true
	}
	if a, b := strings.EqualFold(candidate.Name, name), strings.EqualFold(current.Name, name); a != b {
		return a
	}
	if a, b := candidate.isMarkdown(), current.isMarkdown(); a != b {
		return a
	}
	if a, b := strings.Count(candidate.RelPath, "/"), strings.Count(current.RelPath, "/"); a != b {
		return a < b
	}
	return candidate.RelPath < current.RelPath
}

func (v *Vault) AddAsset(relPath string) {
	name := filepath.Base(relPath)
	asset := &Asset{
		Path:    filepath.Join(v.Root, relPath),
		RelPath: relPath,
		Name:    name,
	}
	v.Assets[relPath] = asset
	v.assetIndex[strings.ToLower(relPath)] = asset
	v.assetIndex[strings.ToLower(name)] = asset
}

func (v *Vault) ResolveNote(target string, sourceDir string, caseInsensitive bool) *Note {
	target = filepath.Clean(target)

	if caseInsensitive {
		return v.resolveNoteCI(target, sourceDir)
	}
	return v.resolveNoteCS(target, sourceDir)
}

func (v *Vault) resolveNoteCS(target string, sourceDir string) *Note {
	if strings.Contains(target, "/") || strings.Contains(target, string(filepath.Separator)) {
		relPath := filepath.Join(sourceDir, target)
		if note, ok := v.Notes[relPath]; ok {
			return note
		}
		if note, ok := v.Notes[relPath+".md"]; ok {
			return note
		}
	}

	if note, ok := v.Notes[target]; ok {
		return note
	}
	if note, ok := v.Notes[target+".md"]; ok {
		return note
	}

	var best *Note
	for _, note := range v.Notes {
		if (note.Name == target || note.Name == target+".md") && preferNote(note, best, target) {
			best = note
		}
	}

	return best
}

func (v *Vault) resolveNoteCI(target string, sourceDir string) *Note {
	if strings.Contains(target, "/") || strings.Contains(target, string(filepath.Separator)) {
		relPath := filepath.Join(sourceDir, target)
		if note, ok := v.noteIndex[strings.ToLower(relPath)]; ok {
			return note
		}
		if note, ok := v.noteIndex[strings.ToLower(relPath+".md")]; ok {
			return note
		}
	}

	if note, ok := v.noteIndex[strings.ToLower(target)]; ok {
		return note
	}
	if note, ok := v.noteIndex[strings.ToLower(target+".md")]; ok {
		return note
	}

	return v.nameIndex[strings.ToLower(target)]
}

func (v *Vault) ResolveAsset(target string, sourceDir string, caseInsensitive bool) *Asset {
	target = filepath.Clean(target)

	if caseInsensitive {
		if strings.Contains(target, "/") || strings.Contains(target, string(filepath.Separator)) {
			relPath := filepath.Join(sourceDir, target)
			if asset, ok := v.assetIndex[strings.ToLower(relPath)]; ok {
				return asset
			}
		}
		if asset, ok := v.assetIndex[strings.ToLower(target)]; ok {
			return asset
		}
		return nil
	}

	if strings.Contains(target, "/") || strings.Contains(target, string(filepath.Separator)) {
		relPath := filepath.Join(sourceDir, target)
		if asset, ok := v.Assets[relPath]; ok {
			return asset
		}
	}
	if asset, ok := v.Assets[target]; ok {
		return asset
	}
	for _, asset := range v.Assets {
		if asset.Name == target {
			return asset
		}
	}
	return nil
}

func (v *Vault) TotalNotes() int {
	return len(v.Notes)
}
