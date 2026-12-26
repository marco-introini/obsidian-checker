package parser

import "strings"

// FenceTracker follows fenced code blocks (``` or ~~~) across the lines of a
// markdown document. The zero value is ready to use.
type FenceTracker struct {
	char   byte
	length int
	quoted bool
}

// InCode reports whether line belongs to a fenced code block, including the
// opening and closing fence lines. Lines must be passed in document order.
func (f *FenceTracker) InCode(line string) bool {
	text := strings.TrimSpace(line)
	quoted := strings.HasPrefix(text, ">")
	for strings.HasPrefix(text, ">") {
		text = strings.TrimSpace(text[1:])
	}

	// A fence opened inside a blockquote ends with the blockquote.
	if f.length > 0 && f.quoted && !quoted {
		f.length = 0
	}

	char, length, rest := splitFence(text)

	if f.length > 0 {
		if char == f.char && length >= f.length && strings.TrimSpace(rest) == "" {
			f.length = 0
		}
		return true
	}

	// The info string of a backtick fence cannot contain backticks:
	// ```code``` on a single line is inline code.
	if length == 0 || (char == '`' && strings.Contains(rest, "`")) {
		return false
	}

	f.char, f.length, f.quoted = char, length, quoted
	return true
}

func splitFence(text string) (char byte, length int, rest string) {
	if text == "" || (text[0] != '`' && text[0] != '~') {
		return 0, 0, text
	}
	char = text[0]
	for length < len(text) && text[length] == char {
		length++
	}
	if length < 3 {
		return 0, 0, text
	}
	return char, length, text[length:]
}
