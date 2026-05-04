// Package validate handles outcome validation and recommendation parsing.
package validate

import (
	"fmt"
	"strings"

	"github.com/rickhull/rincon/internal/capabilities"
)

// Recommendation represents a finding recommendation type.
type Recommendation string

const (
	RecommendationCreateIssue Recommendation = "create_issue"
	RecommendationNoIssue     Recommendation = "no_issue"
)

// CapabilityOutput validates whether harness output meets the contract.
func CapabilityOutput(entry capabilities.Entry, summary string) string {
	if strings.TrimSpace(summary) == "" {
		return "invocation"
	}
	switch entry.Name {
	case "commit_message":
		return commitMessageOutput(summary)
	case "review_diff":
		return headingsOutput(summary, "## Summary")
	case "release_notes":
		return headingsOutput(summary, "## Highlights")
	}
	if !entry.StructuredContract {
		return ""
	}
	recHeaders, countHeaders := structuredHeaderCounts(summary)
	if recHeaders != 1 || countHeaders != 1 {
		return "invocation"
	}
	rec, count, ok := FindingRecommendationFromSummary(summary)
	if !ok {
		return "invocation"
	}
	switch rec {
	case RecommendationNoIssue:
		if count != 0 || HasBodyAfterFindingCountLine(summary) {
			return "invocation"
		}
	case RecommendationCreateIssue:
		if count <= 0 || !HasBodyAfterFindingCountLine(summary) {
			return "invocation"
		}
	default:
		return "invocation"
	}
	return ""
}

func commitMessageOutput(summary string) string {
	lines := strings.Split(summary, "\n")
	subject := ""
	for _, line := range lines {
		subject = strings.TrimSpace(line)
		if subject != "" {
			break
		}
	}
	if subject == "" {
		return "invocation"
	}
	if len(subject) > 72 {
		return "invocation"
	}
	return ""
}

func headingsOutput(summary string, firstHeading string) string {
	if !strings.Contains(summary, firstHeading) {
		return "invocation"
	}
	return ""
}

func structuredHeaderCounts(s string) (int, int) {
	recHeaders := 0
	countHeaders := 0
	for _, line := range strings.Split(s, "\n") {
		line = strings.ToLower(strings.TrimSpace(line))
		switch {
		case strings.HasPrefix(line, "recommendation:"):
			recHeaders++
		case strings.HasPrefix(line, "finding count:"):
			countHeaders++
		}
	}
	return recHeaders, countHeaders
}

// RecommendationFromSummary extracts the recommendation from output.
func RecommendationFromSummary(s string) (Recommendation, bool) {
	rec, _, ok := recommendationLine(strings.Split(s, "\n"))
	return rec, ok
}

// FindingRecommendationFromSummary parses the complete recommendation block.
func FindingRecommendationFromSummary(s string) (Recommendation, int, bool) {
	lines := strings.Split(s, "\n")
	rec, recIndex, ok := recommendationLine(lines)
	if !ok {
		return "", 0, false
	}
	count, _, ok := findingCountLine(lines, recIndex)
	if !ok {
		return "", 0, false
	}
	return rec, count, true
}

// ShouldSkipIssue determines if issue creation should be skipped.
func ShouldSkipIssue(s string) bool {
	if rec, count, ok := FindingRecommendationFromSummary(s); ok {
		return rec == RecommendationNoIssue && count == 0 && !HasBodyAfterFindingCountLine(s)
	}
	return NoFindingsSummary(s)
}

// NoFindingsSummary checks if the summary indicates no findings.
func NoFindingsSummary(s string) bool {
	normalized := strings.ToLower(strings.TrimSpace(s))
	normalized = strings.TrimRight(normalized, ".!")
	switch normalized {
	case "", "no issues found", "no issue found", "no findings", "no actionable findings", "no actionable issues", "issue count: 0", "finding count: 0":
		return true
	default:
		return false
	}
}

// HasBodyAfterFindingCountLine checks for non-empty lines after the finding count header.
func HasBodyAfterFindingCountLine(s string) bool {
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		if strings.HasPrefix(strings.ToLower(strings.TrimSpace(line)), "finding count:") {
			return hasBodyAfterIndex(lines, i)
		}
	}
	return false
}

func recommendationLine(lines []string) (Recommendation, int, bool) {
	for i, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		const prefix = "recommendation:"
		lower := strings.ToLower(line)
		if !strings.HasPrefix(lower, prefix) {
			continue
		}
		value := strings.TrimSpace(line[len(prefix):])
		value = strings.ToLower(strings.TrimSpace(value))
		switch Recommendation(value) {
		case RecommendationCreateIssue, RecommendationNoIssue:
			return Recommendation(value), i, true
		default:
			return "", 0, false
		}
	}
	return "", 0, false
}

func findingCountLine(lines []string, recIndex int) (int, int, bool) {
	for i := recIndex + 1; i < len(lines); i++ {
		line := lines[i]
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		const prefix = "finding count:"
		lower := strings.ToLower(line)
		if !strings.HasPrefix(lower, prefix) {
			return 0, 0, false
		}
		var count int
		if _, err := fmt.Sscanf(strings.TrimSpace(line[len(prefix):]), "%d", &count); err != nil || count < 0 {
			return 0, 0, false
		}
		return count, i, true
	}
	return 0, 0, false
}

func hasBodyAfterIndex(lines []string, index int) bool {
	for i := index + 1; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) == "" {
			continue
		}
		return true
	}
	return false
}
