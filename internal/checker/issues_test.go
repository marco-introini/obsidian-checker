package checker

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/marco-introini/obsidian-checker/internal/vault"
)

// check builds a vault from files (path -> content) and returns its issues.
func check(t *testing.T, headings bool, files map[string]string) []Issue {
	t.Helper()
	dir := t.TempDir()
	for p, content := range files {
		full := filepath.Join(dir, p)
		if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	v, err := vault.Scan(dir, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	issues, _, err := NewBrokenLinksChecker(true, headings).Check(v)
	if err != nil {
		t.Fatal(err)
	}
	return issues
}

func assertLinks(t *testing.T, issues []Issue, want ...string) {
	t.Helper()
	got := make([]string, 0, len(issues))
	for _, i := range issues {
		got = append(got, i.RawLink)
	}
	if !slices.Equal(got, want) {
		t.Errorf("want issues for %q, got %q", want, got)
	}
}

func TestIssuesAreSortedByFile(t *testing.T) {
	issues := check(t, false, map[string]string{
		"e.md": "[[5]]", "c.md": "[[3]]", "a.md": "[[1]]", "d.md": "[[4]]", "b.md": "[[2]]",
	})
	assertLinks(t, issues, "[[1]]", "[[2]]", "[[3]]", "[[4]]", "[[5]]")
}

func TestMissingAttachmentCode(t *testing.T) {
	issues := check(t, false, map[string]string{"a.md": "[[lost.pdf]]\n[[lost.PNG]]\n[[v1.2]]"})
	want := []IssueCode{CodeFileNotFound, CodeFileNotFound, CodeNoteNotFound}
	for i, issue := range issues {
		if issue.Code != want[i] {
			t.Errorf("%s: want %s, got %s", issue.RawLink, want[i], issue.Code)
		}
	}
}

func TestOnlyRealHeadingsMatch(t *testing.T) {
	issues := check(t, true, map[string]string{
		"a.md": "[[b#Real]]\n[[b#comment]]\n[[b#tag]]",
		"b.md": "## Real\n#tag\n```sh\n# comment\n```\n",
	})
	assertLinks(t, issues, "[[b#comment]]", "[[b#tag]]")
}

func TestHeadingSpecialCharacters(t *testing.T) {
	issues := check(t, true, map[string]string{
		"a.md": "[[b#Intro uno]]\n[[b#Intro: uno]]\n[[b#C D]]\n[[b#Intro due]]",
		"b.md": "## Intro: uno\n## C | D\n",
	})
	assertLinks(t, issues, "[[b#Intro due]]")
}

func TestNestedHeadings(t *testing.T) {
	issues := check(t, true, map[string]string{
		"a.md": "[[b#One#Two]]\n[[b#One#Nope]]\n[[b#Two#One]]",
		"b.md": "# One\n## Two\n",
	})
	assertLinks(t, issues, "[[b#One#Nope]]", "[[b#Two#One]]")
}

func TestSameNoteHeading(t *testing.T) {
	files := map[string]string{"a.md": "# Top\n[[#Top]]\n[[#Nope]]\n[[#^block]]\n[[]] [[ ]]"}
	assertLinks(t, check(t, true, files), "[[#Nope]]")
	assertLinks(t, check(t, false, files))
}
