package field

import (
	"sort"
	"strings"
	"time"

	"heritage-field-briefing/internal/briefing"
	"heritage-field-briefing/internal/evidence"
)

type Finding struct {
	Code     string `json:"code"`
	Severity string `json:"severity"`
	Detail   string `json:"detail"`
}

type Inspection struct {
	BriefingID string    `json:"briefing_id"`
	Findings   []Finding `json:"findings"`
	Passed     bool      `json:"passed"`
	ReviewedAt time.Time `json:"reviewed_at"`
}

func Inspect(snapshot briefing.Snapshot, at time.Time) Inspection {
	findings := make([]Finding, 0, 5)
	quality := evidence.Assess(snapshot.Evidence)
	review := Review(snapshot.Briefing, snapshot.Evidence)
	if !snapshot.Readiness.WindowOpen {
		findings = append(findings, Finding{Code: "window-closed", Severity: "high", Detail: "The work window is not currently open."})
	}
	if quality.Score < 70 {
		findings = append(findings, Finding{Code: "quality-low", Severity: "high", Detail: "The evidence profile is below the minimum quality threshold."})
	}
	if quality.Independent < 2 {
		findings = append(findings, Finding{Code: "sources-narrow", Severity: "moderate", Detail: "Evidence must include independent source kinds."})
	}
	for _, flag := range review.Flags {
		findings = append(findings, Finding{Code: "risk-review", Severity: "moderate", Detail: flag})
	}
	return Inspection{BriefingID: snapshot.Briefing.ID, Findings: UniqueFindings(findings), Passed: len(findings) == 0, ReviewedAt: at.UTC()}
}

func UniqueFindings(items []Finding) []Finding {
	seen := map[string]bool{}
	result := make([]Finding, 0, len(items))
	for _, item := range items {
		key := item.Code + "|" + item.Detail
		if !seen[key] {
			seen[key] = true
			result = append(result, item)
		}
	}
	sort.SliceStable(result, func(i, j int) bool { return SeverityRank(result[i].Severity) > SeverityRank(result[j].Severity) })
	return result
}

func SeverityRank(value string) int {
	switch value {
	case "critical":
		return 4
	case "high":
		return 3
	case "moderate":
		return 2
	default:
		return 1
	}
}

func HasSeverity(value Inspection, severity string) bool {
	for _, finding := range value.Findings {
		if finding.Severity == severity {
			return true
		}
	}
	return false
}

func Codes(value Inspection) []string {
	result := make([]string, 0, len(value.Findings))
	for _, finding := range value.Findings {
		if finding.Code != "" {
			result = append(result, finding.Code)
		}
	}
	return result
}

func Summary(value Inspection) string {
	if value.Passed {
		return "inspection passed"
	}
	parts := make([]string, 0, len(value.Findings))
	for _, finding := range value.Findings {
		parts = append(parts, finding.Detail)
	}
	return strings.Join(parts, " ")
}

func Count(value Inspection) int { return len(value.Findings) }

func IsBlocking(finding Finding) bool {
	return finding.Severity == "critical" || finding.Severity == "high"
}

func Blocking(value Inspection) []Finding {
	result := make([]Finding, 0)
	for _, finding := range value.Findings {
		if IsBlocking(finding) {
			result = append(result, finding)
		}
	}
	return result
}

func HasCode(value Inspection, code string) bool {
	for _, finding := range value.Findings {
		if finding.Code == code {
			return true
		}
	}
	return false
}
