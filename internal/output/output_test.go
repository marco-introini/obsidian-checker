package output

import (
	"encoding/csv"
	"strings"
	"testing"

	"github.com/marco-introini/obsidian-checker/internal/checker"
)

func TestCSVIsParsable(t *testing.T) {
	issues := []checker.Issue{{File: "a.md", Line: 1, RawLink: "[[x, y]]", Target: "x, y"}}
	out, err := (&CSVFormatter{}).Format(issues, checker.Summary{})
	if err != nil {
		t.Fatal(err)
	}
	rows, err := csv.NewReader(strings.NewReader(out)).ReadAll()
	if err != nil {
		t.Fatalf("invalid CSV: %v", err)
	}
	if len(rows) != 2 {
		t.Errorf("expected header and 1 row, got %d rows", len(rows))
	}
}
