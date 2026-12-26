package vault

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

const (
	extMarkdown = ".md"
	extCanvas   = ".canvas"
)

var noteExtensions = map[string]bool{
	".md":     true,
	".canvas": true,
}

var assetExtensions = map[string]bool{
	".png":  true,
	".jpg":  true,
	".jpeg": true,
	".gif":  true,
	".svg":  true,
	".webp": true,
	".bmp":  true,
	".pdf":  true,
	".mp3":  true,
	".mp4":  true,
	".webm": true,
	".ogg":  true,
	".wav":  true,
	".flac": true,
	".doc":  true,
	".docx": true,
	".xls":  true,
	".xlsx": true,
	".ppt":  true,
	".pptx": true,
	".txt":  true,
	".csv":  true,
	".json": true,
	".xml":  true,
	".zip":  true,
	".mov":  true,
	".avi":  true,
	".avif": true,
	".m4a":  true,
	".3gp":  true,
	".mkv":  true,
	".ogv":  true,
	".base": true,
}

// IsAssetPath reports whether path has the extension of a known attachment.
func IsAssetPath(path string) bool {
	return assetExtensions[strings.ToLower(filepath.Ext(path))]
}

func Scan(root string, excludeDirs []string, excludePatterns []string) (*Vault, error) {
	if err := validatePatterns(excludePatterns); err != nil {
		return nil, err
	}

	// WalkDir does not follow a symbolic link passed as root.
	root, err := filepath.EvalSymlinks(root)
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(root)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("%s is not a directory", root)
	}

	v := New(root)

	excludeSet := make(map[string]bool)
	for _, d := range excludeDirs {
		excludeSet[filepath.ToSlash(filepath.Clean(d))] = true
	}

	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		relPath, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}

		if relPath == "." {
			return nil
		}

		parts := strings.Split(filepath.ToSlash(relPath), "/")
		for _, part := range parts {
			if strings.HasPrefix(part, ".") {
				if d.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
		}

		for i, part := range parts {
			if excludeSet[part] || excludeSet[strings.Join(parts[:i+1], "/")] {
				if d.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
		}

		if matchesAny(excludePatterns, filepath.ToSlash(relPath)) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		if d.IsDir() {
			return nil
		}

		ext := strings.ToLower(filepath.Ext(relPath))
		if noteExtensions[ext] {
			v.AddNote(filepath.ToSlash(relPath))
		} else if assetExtensions[ext] {
			v.AddAsset(filepath.ToSlash(relPath))
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return v, nil
}

func ReadNote(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(data), nil
}
