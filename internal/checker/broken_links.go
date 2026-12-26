package checker

import (
	"fmt"
	"maps"
	"os"
	"regexp"
	"slices"
	"strings"

	"github.com/marco-introini/obsidian-checker/internal/parser"
	"github.com/marco-introini/obsidian-checker/internal/resolver"
	"github.com/marco-introini/obsidian-checker/internal/vault"
)

// headingRe requires a space after the #s: "#text" is a tag, not a heading.
var headingRe = regexp.MustCompile(`^\s*#{1,6}\s+(.*)$`)

type BrokenLinksChecker struct {
	CaseInsensitive bool
	CheckHeadings   bool
}

func NewBrokenLinksChecker(caseSensitive, checkHeadings bool) *BrokenLinksChecker {
	return &BrokenLinksChecker{
		CaseInsensitive: !caseSensitive,
		CheckHeadings:   checkHeadings,
	}
}

func (c *BrokenLinksChecker) Name() string {
	return "broken-links"
}

func (c *BrokenLinksChecker) Check(v *vault.Vault) ([]Issue, Summary, error) {
	var issues []Issue
	res := resolver.New(v, c.CaseInsensitive)
	totalLinks := 0
	fileCount := 0

	for _, relPath := range slices.Sorted(maps.Keys(v.Notes)) {
		note := v.Notes[relPath]
		fileCount++
		content, err := os.ReadFile(note.Path)
		if err != nil {
			return nil, Summary{}, fmt.Errorf("error reading %s: %w", note.Path, err)
		}

		links := parser.ParseContent(string(content))
		totalLinks += len(links)

		for _, link := range links {
			resolved := resolver.ResolvedLink{TargetNote: note, Resolved: true}
			if link.Target != "" {
				resolved = res.Resolve(link, note.RelPath)
			}

			if !resolved.Resolved {
				issue := Issue{
					File:    note.RelPath,
					Line:    link.Line,
					RawLink: link.Raw,
					Target:  link.Target,
				}

				if vault.IsAssetPath(link.Target) {
					issue.Code = CodeFileNotFound
					issue.Message = fmt.Sprintf("File '%s' not found", link.Target)
				} else {
					issue.Code = CodeNoteNotFound
					issue.Message = fmt.Sprintf("Note '%s' not found in vault", link.Target)
				}

				issues = append(issues, issue)
				continue
			}

			if c.CheckHeadings && resolved.TargetNote != nil && link.Heading != "" {
				if !c.headingExists(resolved.TargetNote, link.Heading) {
					issues = append(issues, Issue{
						File:    note.RelPath,
						Line:    link.Line,
						RawLink: link.Raw,
						Target:  link.Target + "#" + link.Heading,
						Code:    "heading_not_found",
						Message: fmt.Sprintf("Heading '#%s' not found in '%s'", link.Heading, resolved.TargetNote.RelPath),
					})
				}
			}
		}
	}

	return issues, Summary{
		TotalFiles: fileCount,
		TotalLinks: totalLinks,
		IssueCount: len(issues),
	}, nil
}

func (c *BrokenLinksChecker) headingExists(note *vault.Note, heading string) bool {
	content, err := os.ReadFile(note.Path)
	if err != nil {
		return false
	}

	lines := strings.Split(string(content), "\n")

	// [[Note#Parent#Child]]: every heading must be found, in order.
	path := strings.Split(heading, "#")

	var fence parser.FenceTracker
	for _, line := range lines {
		if fence.InCode(line) {
			continue
		}
		if m := headingRe.FindStringSubmatch(line); m != nil {
			if normalizeHeading(m[1]) == normalizeHeading(path[0]) {
				path = path[1:]
			}
			if len(path) == 0 {
				return true
			}
		}
	}
	return false
}

// headingReplacer drops the characters that Obsidian replaces with a space when
// it writes a link to a heading: "## A: B" is linked as [[Note#A B]].
var headingReplacer = strings.NewReplacer("#", " ", "|", " ", "^", " ", ":", " ", "%%", " ", "[[", " ", "]]", " ", `\`, " ")

func normalizeHeading(s string) string {
	return strings.ToLower(strings.Join(strings.Fields(headingReplacer.Replace(s)), " "))
}
