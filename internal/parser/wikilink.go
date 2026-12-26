package parser

import (
	"regexp"
	"strconv"
	"strings"
)

var wikiLinkRe = regexp.MustCompile(`!?\[\[([^\]|#^]*)(?:#([^\]|^]+))?(?:#?\^([^\]|]+))?(?:\|([^\]]+))?\]\]`)

var backtickRe = regexp.MustCompile("`+")

type WikiLink struct {
	Raw      string
	IsEmbed  bool
	Target   string
	Heading  string
	BlockRef string
	Alias    string
	Line     int
}

func ParseContent(content string) []WikiLink {
	lines := strings.Split(content, "\n")
	var links []WikiLink
	seen := make(map[string]bool)
	var fence FenceTracker

	for lineNum, line := range lines {
		if fence.InCode(line) {
			continue
		}
		lineLinks := ParseLine(line, lineNum+1)
		for _, l := range lineLinks {
			key := l.Raw + ":" + strconv.Itoa(l.Line)
			if !seen[key] {
				seen[key] = true
				links = append(links, l)
			}
		}
	}

	return links
}

func ParseLine(line string, lineNum int) []WikiLink {
	matches := wikiLinkRe.FindAllStringSubmatch(line, -1)
	positions := wikiLinkRe.FindAllStringIndex(line, -1)
	codeSpans := inlineCodeSpans(line)
	var links []WikiLink

	for i, m := range matches {
		if insideSpan(codeSpans, positions[i][0]) {
			continue
		}
		// Inside tables the alias separator is escaped: [[Note\|alias]].
		if m[4] != "" {
			for g := 1; g <= 3; g++ {
				m[g] = strings.TrimSuffix(m[g], `\`)
			}
		}
		// The target is empty in links to the same note: [[#Heading]].
		if strings.TrimSpace(m[1]+m[2]+m[3]) == "" {
			continue
		}
		links = append(links, WikiLink{
			Raw:      m[0],
			IsEmbed:  strings.HasPrefix(m[0], "!"),
			Target:   strings.TrimSpace(m[1]),
			Heading:  strings.TrimSpace(m[2]),
			BlockRef: strings.TrimSpace(m[3]),
			Alias:    strings.TrimSpace(m[4]),
			Line:     lineNum,
		})
	}

	return links
}

// inlineCodeSpans returns the [start, end) byte ranges of the inline code in
// line. A span opened by n backticks is closed by the next run of exactly n.
func inlineCodeSpans(line string) [][2]int {
	var spans [][2]int
	runs := backtickRe.FindAllStringIndex(line, -1)

	for i := 0; i < len(runs); i++ {
		length := runs[i][1] - runs[i][0]
		for j := i + 1; j < len(runs); j++ {
			if runs[j][1]-runs[j][0] == length {
				spans = append(spans, [2]int{runs[i][0], runs[j][1]})
				i = j
				break
			}
		}
	}

	return spans
}

func insideSpan(spans [][2]int, pos int) bool {
	for _, s := range spans {
		if pos >= s[0] && pos < s[1] {
			return true
		}
	}
	return false
}
