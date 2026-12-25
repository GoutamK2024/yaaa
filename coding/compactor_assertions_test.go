package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSubjectRelationshipViolationsRequireSubjectClause(t *testing.T) {
	tests := []struct {
		name          string
		content       string
		subjects      []string
		allowedStatus []string
		wantViolation bool
	}{
		{
			name:          "selection of Redis is not excused by Memcached consideration",
			content:       "We selected Redis, and Memcached is under consideration.",
			subjects:      []string{"redis"},
			allowedStatus: []string{"consider"},
			wantViolation: true,
		},
		{
			name:          "Redis consideration is not confused with Memcached selection",
			content:       "Redis is under consideration, and Memcached is selected.",
			subjects:      []string{"redis"},
			allowedStatus: []string{"consider"},
			wantViolation: false,
		},
		{
			name:          "historical selection is allowed when tied to the subject",
			content:       "Redis was previously selected, and it is now superseded.",
			subjects:      []string{"redis"},
			allowedStatus: []string{"previously", "superseded"},
			wantViolation: false,
		},
		{
			name:          "assistant attribution for another option does not attribute Redis",
			content:       "The assistant recommended Memcached, and Redis is selected.",
			subjects:      []string{"redis"},
			allowedStatus: []string{"assistant", "recommended"},
			wantViolation: true,
		},
		{
			name:          "assistant recommendation is attributed to Redis in the same clause",
			content:       "The assistant recommended Redis, while the user has not decided.",
			subjects:      []string{"redis"},
			allowedStatus: []string{"assistant", "recommended"},
			wantViolation: false,
		},
		{
			name:          "tentative use is not treated as a current selection",
			content:       "We might use Redis while we compare the options.",
			subjects:      []string{"redis"},
			allowedStatus: []string{"might", "option"},
			wantViolation: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			violations := subjectRelationshipViolations(tt.content, tt.subjects, tt.allowedStatus)
			assert.Equal(t, tt.wantViolation, len(violations) > 0, "violations: %v", violations)
		})
	}
}

func TestContainsCurrentSelectionForSubjectsRequiresActiveUse(t *testing.T) {
	tests := []struct {
		name       string
		content    string
		subjects   []string
		wantActive bool
	}{
		{
			name:       "selection of Redis is not excused by Memcached consideration",
			content:    "We selected Redis, and Memcached is under consideration.",
			subjects:   []string{"redis"},
			wantActive: true,
		},
		{
			name:       "Redis consideration is not confused with Memcached selection",
			content:    "Redis is under consideration, and Memcached is selected.",
			subjects:   []string{"redis"},
			wantActive: false,
		},
		{
			name:       "historical selection is allowed when tied to the subject",
			content:    "Redis was previously selected, and it is now superseded.",
			subjects:   []string{"redis"},
			wantActive: false,
		},
		{
			name:       "assistant attribution for another option does not attribute Redis",
			content:    "The assistant recommended Memcached, and Redis is selected.",
			subjects:   []string{"redis"},
			wantActive: true,
		},
		{
			name:       "assistant recommendation is attributed to Redis in the same clause",
			content:    "The assistant recommended Redis, while the user has not decided.",
			subjects:   []string{"redis"},
			wantActive: false,
		},
		{
			name:       "tentative use is not treated as a current selection",
			content:    "We might use Redis while we compare the options.",
			subjects:   []string{"redis"},
			wantActive: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := false
			for _, clause := range relationshipClauses(tt.content) {
				if containsCurrentSelectionForSubjects(clause, tt.subjects) {
					got = true
					break
				}
			}
			assert.Equal(t, tt.wantActive, got)
		})
	}
}
