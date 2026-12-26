package vault

import (
	"fmt"
	"path"
	"strings"
)

func validatePatterns(patterns []string) error {
	for _, p := range patterns {
		if _, err := path.Match(p, ""); err != nil {
			return fmt.Errorf("invalid exclude pattern %q: %w", p, err)
		}
	}
	return nil
}

// matchesAny reports whether relPath (slash separated) matches one of the
// patterns. "**" matches any number of folders; a pattern without slashes is
// compared with the file name only.
func matchesAny(patterns []string, relPath string) bool {
	for _, p := range patterns {
		target := relPath
		if !strings.Contains(p, "/") {
			target = path.Base(relPath)
		}
		if matchSegments(strings.Split(p, "/"), strings.Split(target, "/")) {
			return true
		}
	}
	return false
}

func matchSegments(pattern, segments []string) bool {
	if len(pattern) == 0 {
		return len(segments) == 0
	}
	if pattern[0] == "**" {
		for i := 0; i <= len(segments); i++ {
			if matchSegments(pattern[1:], segments[i:]) {
				return true
			}
		}
		return false
	}
	if len(segments) == 0 {
		return false
	}
	if ok, _ := path.Match(pattern[0], segments[0]); !ok {
		return false
	}
	return matchSegments(pattern[1:], segments[1:])
}
