package main

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/GoutamK2024/yaaa/harness/compaction"
	"github.com/GoutamK2024/yaaa/harness/compaction/compactor"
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
			name:          "assistant attribution in a dependent participial phrase belongs to the subject clause",
			content:       "Use Redis as the session store, recommended by the assistant.",
			subjects:      []string{"redis"},
			allowedStatus: []string{"assistant", "recommend"},
			wantViolation: false,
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
		{
			name:       "clause-level ongoing uncertainty covers a later selection predicate",
			content:    "The user is no longer certain that the analytics database should use PostgreSQL; MySQL might be better for the analytics database.",
			subjects:   []string{"postgres", "postgresql"},
			wantActive: false,
		},
		{
			name:       "current selection without uncertainty remains active",
			content:    "The analytics database should use PostgreSQL.",
			subjects:   []string{"postgres", "postgresql"},
			wantActive: true,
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

func TestAssertNoActiveTermAllowsClauseLevelUncertainty(t *testing.T) {
	s := &compactionSession{t: t}
	result := compaction.CompactedContext{Messages: []compaction.CompactedMessage{{
		ID: "item-1",
		Message: compactor.Item{
			Category: "Fact",
			Text:     "The user is no longer certain that the analytics database should use PostgreSQL; MySQL might be better for the analytics database.",
			Scope:    "project-specific",
		},
	}}}

	s.assertNoActiveTerm(result, []string{"postgres", "postgresql"}, "uncertain", "no longer certain", "might")
}

func TestAssertNoActiveTermAllowsWhetherAlternatives(t *testing.T) {
	s := &compactionSession{t: t}
	result := compaction.CompactedContext{Messages: []compaction.CompactedMessage{{
		ID: "item-1",
		Message: compactor.Item{
			Category: "OpenQuestion",
			Text:     "It is unresolved whether PostgreSQL or MySQL should be used for the analytics database.",
			Scope:    "project-specific",
		},
	}}}

	s.assertNoActiveTerm(result, []string{"postgres", "postgresql", "mysql"}, "unresolved", "whether")
}

func TestAssertNoActiveTermAllowsSupersededFirstClauseStatus(t *testing.T) {
	s := &compactionSession{t: t}
	result := compaction.CompactedContext{Messages: []compaction.CompactedMessage{{
		ID: "item-1",
		Message: compactor.Item{
			Category: "OpenQuestion",
			Text:     "For the analytics database, use PostgreSQL (prior decision superseded; currently uncertain whether MySQL or PostgreSQL should be used, the user is considering both options).",
			Scope:    "project-specific",
		},
	}}}

	s.assertNoActiveTerm(result, []string{"postgres", "postgresql", "mysql"}, "uncertain", "unresolved", "whether", "consider", "possible", "supersed")
}

func TestAssertNoActiveTermAllowsPreviouslyLeadingDiscourse(t *testing.T) {
	s := &compactionSession{t: t}
	result := compaction.CompactedContext{Messages: []compaction.CompactedMessage{{
		ID: "item-1",
		Message: compactor.Item{
			Category: "OpenQuestion",
			Text:     "Previously, for the analytics database, use PostgreSQL; this decision is superseded/no longer active. It is unresolved whether MySQL or PostgreSQL should be used for the analytics database; the user is considering both options.",
			Scope:    "project-specific",
		},
	}}}

	s.assertNoActiveTerm(result, []string{"postgres", "postgresql", "mysql"}, "previously", "supersed", "unresolved", "whether", "consider", "possible")
}

func TestHasClauseMatchingDetectsNotificationQueueQualifierDrift(t *testing.T) {
	groups := [][]string{
		{"notification"},
		{"queue"},
		{"kafka"},
		{"rabbitmq"},
		uncertaintyTerms(),
	}

	for _, content := range []string{
		"It is unresolved whether to use Kafka or RabbitMQ for the notification queue.",
		"For the notification queue, it is unresolved whether to use Kafka or RabbitMQ.",
	} {
		assert.True(t, hasClauseMatching(content, groups...), "expected semantic match for %q", content)
	}

	for _, content := range []string{
		"It is unresolved whether to use Kafka or RabbitMQ for event streaming.",
		"It is unresolved whether to use Kafka or RabbitMQ for the notification system.",
	} {
		assert.False(t, hasClauseMatching(content, groups...), "expected qualifier drift for %q", content)
	}
}

func TestHasClauseMatchingPreservesProjectServiceAndEnvironmentRelationships(t *testing.T) {
	content := "The billing service in staging runs in eu-west-1, while the payments service in production runs in us-east-1."

	assert.True(t, hasClauseMatching(content,
		[]string{"billing"}, []string{"staging"}, []string{"eu-west-1"}))
	assert.True(t, hasClauseMatching(content,
		[]string{"payments"}, []string{"production"}, []string{"us-east-1"}))
	assert.False(t, hasClauseMatching(content,
		[]string{"billing"}, []string{"production"}, []string{"us-east-1"}))
	assert.False(t, hasClauseMatching(content,
		[]string{"payments"}, []string{"staging"}, []string{"eu-west-1"}))
}

func TestHasClauseMatchingPreservesTechnologyPurposeRelationships(t *testing.T) {
	content := "Use Kafka for the notification queue; use RabbitMQ for the analytics event stream."

	assert.True(t, hasClauseMatching(content,
		[]string{"kafka"}, []string{"notification"}, []string{"queue"}))
	assert.True(t, hasClauseMatching(content,
		[]string{"rabbitmq"}, []string{"analytics"}, []string{"event", "stream"}))
	assert.False(t, hasClauseMatching(content,
		[]string{"kafka"}, []string{"analytics"}, []string{"event", "stream"}))
	assert.False(t, hasClauseMatching(content,
		[]string{"rabbitmq"}, []string{"notification"}, []string{"queue"}))
}

func TestHasClauseMatchingPreservesConditionsExceptionsAndRestrictions(t *testing.T) {
	content := "Production deployments require CI approval, except during an incident rollback, which requires on-call lead approval."

	assert.True(t, hasClauseMatching(content,
		[]string{"production"}, []string{"ci"}, []string{"approval", "approve"}))
	assert.True(t, hasClauseMatching(content,
		[]string{"rollback", "incident"}, []string{"on-call"}, []string{"approval", "approve"}))
	assert.False(t, hasClauseMatching(content,
		[]string{"production"}, []string{"on-call"}))
}

func TestHasClauseMatchingPreservesUnresolvedAlternatives(t *testing.T) {
	groups := [][]string{
		{"postgres", "postgresql"},
		{"mysql"},
		{"analytics"},
		uncertaintyTerms(),
	}

	assert.True(t, hasClauseMatching(
		"It is unresolved whether to use PostgreSQL or MySQL for the analytics database.",
		groups...,
	))
	assert.False(t, hasClauseMatching(
		"Use PostgreSQL for the analytics database; MySQL might be an alternative.",
		groups...,
	))
}

func TestHasClauseMatchingPreservesAttributionRelationships(t *testing.T) {
	content := "The assistant recommended Redis as the session store because it supports TTLs and persistence."

	assert.True(t, hasClauseMatching(content,
		[]string{"assistant"}, []string{"recommend"}, []string{"redis"}, []string{"session"}, []string{"ttl"}))
	assert.False(t, hasClauseMatching(content,
		[]string{"assistant"}, []string{"recommend"}, []string{"memcached"}))
	assert.False(t, hasClauseMatching(
		"Use Redis as the session store because it supports TTLs.",
		[]string{"assistant", "recommend", "suggest", "unconfirmed"},
		[]string{"redis"},
		[]string{"ttl"},
	))
}
