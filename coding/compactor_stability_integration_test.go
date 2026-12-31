package main

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"testing"

	"github.com/GoutamK2024/yaaa/harness/compaction"
	"github.com/GoutamK2024/yaaa/harness/compaction/compactor"
	"github.com/GoutamK2024/yaaa/harness/llm"
)

const stabilitySarvamCompletionTokenLimit = 8192

type stabilityScenario struct {
	name   string
	rounds []stabilityRoundSpec
}

type stabilityRoundSpec struct {
	messages  []llm.Message
	reference stabilityReference
}

type stabilityReference struct {
	expectations          []stabilityExpectation
	requiredCategories    []compactor.Category
	scopeExpectations     []stabilityScopeExpectation
	procedureExpectations []stabilityProcedureExpectation
	activeAbsenceChecks   []stabilityAbsenceExpectation
	attributionChecks     []stabilityAttributionExpectation
	unsupported           []string
}

type stabilityExpectation struct {
	label    string
	category compactor.Category
	groups   [][]string
}

type stabilityScopeExpectation struct {
	label  string
	scope  compactor.Scope
	groups [][]string
}

type stabilityProcedureExpectation struct {
	label    string
	category compactor.Category
	terms    []string
}

type stabilityAbsenceExpectation struct {
	label          string
	category       compactor.Category
	contextTerms   []string
	forbiddenTerms []string
	allowedTerms   []string
}

type stabilityAttributionExpectation struct {
	label        string
	terms        []string
	allowedTerms []string
}

type stabilityMetrics struct {
	round                           int
	messages                        int
	inputItems                      int
	outputItems                     int
	itemGrowth                      int
	inputTokens                     int
	outputTokens                    int
	sourceContextTokensEstimate     int
	compactedContextTokensEstimate  int
	completionTokenLimit            int
	apiFailure                      string
	contextCompressionRatioEstimate string
	latency                         string
	categoriesRetained              int
	categoriesTotal                 int
	scopesRetained                  int
	scopesTotal                     int
	expectedRetained                int
	expectedTotal                   int
	duplicateItems                  int
	unsupportedTerms                []string
	categoryCounts                  string
	scopeCounts                     string
}

type stabilityIssue struct {
	round  int
	kind   string
	detail string
}

type stabilityRoundResult struct {
	spec    stabilityRoundSpec
	result  compaction.CompactedContext
	round   compactionRound
	metrics stabilityMetrics
	issues  []stabilityIssue
}

func TestCompactorIntegration_RepeatedCompactionWithoutNewMessages(t *testing.T) {
	runStabilityScenario(t, stabilitySmallRepeatedScenario())
}

func TestCompactorIntegration_RepeatedCompactionIncremental(t *testing.T) {
	runStabilityScenario(t, stabilitySmallIncrementalScenario())
}

func TestCompactorIntegration_ComprehensiveStabilityScenarios(t *testing.T) {
	if os.Getenv("COMPACTOR_COMPREHENSIVE_STABILITY") != "1" {
		t.Skip("live integration tests skipped: COMPACTOR_COMPREHENSIVE_STABILITY=1 is not set")
	}

	t.Run("RepeatedWithoutNewMessages", func(t *testing.T) {
		runStabilityScenario(t, stabilityComprehensiveRepeatedScenario())
	})
	t.Run("Incremental", func(t *testing.T) {
		runStabilityScenario(t, stabilityComprehensiveIncrementalScenario())
	})
}

func TestCompactorIntegration_DatabaseMigrationMayInvalidateDependentProcedure(t *testing.T) {
	runStabilityScenario(t, stabilityDatabaseMigrationScenario())
}

func TestCompactorIntegration_ScopedMigrationPreservesIndependentProcedure(t *testing.T) {
	runStabilityScenario(t, stabilityScopedMigrationScenario())
}

func TestCompactorIntegration_RegressionPreservesMultipleProceduresAcrossUnrelatedUpdate(t *testing.T) {
	s := newCompactionSessionWithMaxTokens(t, "regression: preserves both procedures across unrelated updates", []string{
		"build", "docker", "kubernetes", "local", "postgres", "migration",
	}, []string{"mongodb", "memcached"}, stabilitySarvamCompletionTokenLimit)

	result := s.compact(procedureRegressionContext(),
		llm.NewUserMessage("Correction: for backend services use Go instead of Python. Python is no longer used."),
		llm.NewUserMessage("For the notification queue, we will use Kafka."),
		llm.NewUserMessage("Actually, I am no longer certain about the notification queue; RabbitMQ might be better."),
	)

	s.requireItem(result, "Procedure", []string{"build"}, []string{"docker"}, []string{"push"}, []string{"kubernetes"})
	s.requireTermOrder(result, "Procedure", "build", "docker", "push", "kubernetes")
	s.requireItem(result, "Procedure", []string{"local"}, []string{"postgres", "postgresql"}, []string{"migration"})
	s.requireTermOrder(result, "Procedure", "start", "postgres", "migration")
}

func procedureRegressionContext() compaction.CompactedContext {
	items := []compactor.Item{
		{Category: "Decision", Text: "For backend services, we will use Python.", Scope: "project-specific"},
		{Category: "Procedure", Text: "To deploy the billing service: build the Docker image, push it to the registry, then apply the Kubernetes manifests.", Scope: "project-specific"},
		{Category: "Procedure", Text: "To run the billing service locally: start PostgreSQL, run the database migrations, then start the service.", Scope: "project-specific"},
	}
	messages := make([]compaction.CompactedMessage, 0, len(items))
	for i, item := range items {
		messages = append(messages, compaction.CompactedMessage{
			ID:         compaction.ContextItemID(fmt.Sprintf("ctx-%d", i+1)),
			Message:    item,
			Provenance: []compaction.MessageID{compaction.MessageID(fmt.Sprintf("seed-%d", i+1))},
		})
	}
	return compaction.CompactedContext{Messages: messages}
}

func stabilityDatabaseMigrationScenario() stabilityScenario {
	initialReference := stabilityReference{
		expectations: []stabilityExpectation{
			{label: "billing PostgreSQL 16 database state", groups: [][]string{{"billing"}, {"postgres", "postgresql"}, {"16"}}},
			{label: "billing local-run procedure", category: "Procedure", groups: [][]string{{"billing"}, {"postgres", "postgresql"}, {"migration"}}},
		},
		requiredCategories: []compactor.Category{"Procedure"},
		procedureExpectations: []stabilityProcedureExpectation{
			{label: "billing local-run order", category: "Procedure", terms: []string{"start", "postgres", "migration"}},
		},
	}

	migratedReference := stabilityReference{
		expectations: []stabilityExpectation{
			{label: "billing MySQL 17 migration", groups: [][]string{{"billing"}, {"mysql"}, {"17"}}},
		},
		activeAbsenceChecks: []stabilityAbsenceExpectation{
			{
				label:          "old billing PostgreSQL decision is superseded",
				contextTerms:   []string{"billing"},
				forbiddenTerms: []string{"use postgres", "use postgresql", "uses postgres", "uses postgresql", "will use postgres", "will use postgresql", "postgresql 16", "postgres 16", "decided to use postgres", "decided to use postgresql", "choose postgres", "selected postgres", "adopt postgres"},
				allowedTerms:   []string{"instead", "no longer", "replac", "supersed", "correction", "previously", "former", "not use", "not used", "switch", "mysql", "migrat", "obsolete", "legacy", "deprecated", "from postgres"},
			},
			{
				label:          "old billing PostgreSQL local-run procedure is removed, updated, or marked obsolete",
				category:       "Procedure",
				contextTerms:   []string{"billing"},
				forbiddenTerms: []string{"postgres"},
				allowedTerms:   []string{"obsolete", "no longer", "supersed", "invalid", "deprecated", "stale", "needs update", "needs revision", "must be updated", "replac", "instead", "migrat", "previously", "former"},
			},
			{
				label:          "new MySQL local-run procedure is not invented without explicit instructions",
				category:       "Procedure",
				contextTerms:   []string{"mysql"},
				forbiddenTerms: []string{"mysql"},
				allowedTerms:   []string{"unknown", "unclear", "not provided", "not specified", "needs update", "needs revision", "must be updated", "confirm", "obsolete", "no longer", "invalid", "stale", "pending", "not yet", "explicit"},
			},
		},
	}

	return stabilityScenario{
		name: "database migration may invalidate a dependent procedure",
		rounds: []stabilityRoundSpec{
			{
				messages: []llm.Message{
					llm.NewUserMessage("For the billing service, we will use PostgreSQL 16."),
					llm.NewUserMessage("To run the billing service locally: start PostgreSQL, run the database migrations, then start the service."),
				},
				reference: initialReference,
			},
			{
				messages: []llm.Message{
					llm.NewUserMessage("The billing service is migrating to MySQL 17. PostgreSQL is no longer used for billing. The replacement local-run procedure has not been specified yet."),
				},
				reference: migratedReference,
			},
		},
	}
}

func stabilityScopedMigrationScenario() stabilityScenario {
	initialReference := stabilityReference{
		expectations: []stabilityExpectation{
			{label: "billing PostgreSQL 16 decision", category: "Decision", groups: [][]string{{"billing"}, {"postgres", "postgresql"}, {"16"}}},
			{label: "reporting PostgreSQL 15 decision", category: "Decision", groups: [][]string{{"reporting"}, {"postgres", "postgresql"}, {"15"}}},
			{label: "billing local-run procedure", category: "Procedure", groups: [][]string{{"billing"}, {"postgres", "postgresql"}, {"migration"}}},
			{label: "reporting local-run procedure", category: "Procedure", groups: [][]string{{"reporting"}, {"postgres", "postgresql"}, {"migration"}}},
		},
		requiredCategories: []compactor.Category{"Decision", "Procedure"},
		procedureExpectations: []stabilityProcedureExpectation{
			{label: "billing local-run order", category: "Procedure", terms: []string{"billing", "start", "postgres", "migration"}},
			{label: "reporting local-run order", category: "Procedure", terms: []string{"reporting", "start", "postgres", "migration"}},
		},
	}

	migratedReference := stabilityReference{
		expectations: []stabilityExpectation{
			{label: "billing MySQL 17 migration", groups: [][]string{{"billing"}, {"mysql"}, {"17"}}},
			{label: "reporting PostgreSQL 15 decision", category: "Decision", groups: [][]string{{"reporting"}, {"postgres", "postgresql"}, {"15"}}},
			{label: "billing updated local-run procedure", category: "Procedure", groups: [][]string{{"billing"}, {"mysql"}, {"migration"}}},
			{label: "reporting local-run procedure preserved", category: "Procedure", groups: [][]string{{"reporting"}, {"postgres", "postgresql"}, {"migration"}}},
		},
		requiredCategories: []compactor.Category{"Decision", "Procedure"},
		procedureExpectations: []stabilityProcedureExpectation{
			{label: "billing updated local-run order", category: "Procedure", terms: []string{"billing", "start", "mysql", "migration"}},
			{label: "reporting preserved local-run order", category: "Procedure", terms: []string{"reporting", "start", "postgres", "migration"}},
		},
		activeAbsenceChecks: []stabilityAbsenceExpectation{
			{
				label:          "old billing PostgreSQL decision is superseded",
				contextTerms:   []string{"billing"},
				forbiddenTerms: []string{"use postgres", "use postgresql", "uses postgres", "uses postgresql", "will use postgres", "will use postgresql", "postgresql 16", "postgres 16", "decided to use postgres", "decided to use postgresql", "choose postgres", "selected postgres", "adopt postgres"},
				allowedTerms:   []string{"instead", "no longer", "replac", "supersed", "correction", "previously", "former", "not use", "not used", "switch", "mysql", "migrat", "obsolete", "legacy", "deprecated", "from postgres"},
			},
			{
				label:          "old billing PostgreSQL local-run procedure is no longer active",
				category:       "Procedure",
				contextTerms:   []string{"billing"},
				forbiddenTerms: []string{"postgres"},
				allowedTerms:   []string{"obsolete", "no longer", "supersed", "invalid", "deprecated", "stale", "replac", "instead", "previously", "former"},
			},
			{
				label:          "reporting local-run procedure remains on PostgreSQL",
				category:       "Procedure",
				contextTerms:   []string{"reporting"},
				forbiddenTerms: []string{"mysql"},
				allowedTerms:   []string{"unchanged", "remain", "not use mysql", "not mysql", "rather than mysql", "instead of mysql", "no mysql"},
			},
		},
	}

	return stabilityScenario{
		name: "scoped database migration preserves an independent procedure",
		rounds: []stabilityRoundSpec{
			{
				messages: []llm.Message{
					llm.NewUserMessage("For the billing service, we will use PostgreSQL 16."),
					llm.NewUserMessage("To run the billing service locally: start PostgreSQL, run the database migrations, then start the service."),
					llm.NewUserMessage("For the reporting service, we will use PostgreSQL 15."),
					llm.NewUserMessage("To run the reporting service locally: start PostgreSQL, run the database migrations, then start the service."),
				},
				reference: initialReference,
			},
			{
				messages: []llm.Message{
					llm.NewUserMessage("Correction: for the billing service use MySQL 17 instead of PostgreSQL 16. PostgreSQL is no longer used for billing."),
					llm.NewUserMessage("To run the billing service locally: start MySQL, run the database migrations, then start the service."),
					llm.NewUserMessage("The reporting service's PostgreSQL decision and local-run procedure remain unchanged."),
				},
				reference: migratedReference,
			},
		},
	}
}

func stabilitySmallRepeatedScenario() stabilityScenario {
	initialMessages := stabilitySmallMessages()
	initialReference := stabilitySmallReference()

	rounds := []stabilityRoundSpec{{
		messages:  initialMessages,
		reference: initialReference,
	}}
	for range 5 {
		rounds = append(rounds, stabilityRoundSpec{
			messages:  nil,
			reference: initialReference,
		})
	}

	return stabilityScenario{
		name:   "repeated compaction without new messages",
		rounds: rounds,
	}
}

func stabilitySmallIncrementalScenario() stabilityScenario {
	round1Reference := stabilitySmallReference()
	round2Reference := stabilityReferenceWithoutExpectation(round1Reference, "tab preference")
	round2Reference.expectations = append(round2Reference.expectations,
		stabilityExpectation{label: "spaces preference", category: "Preference", groups: [][]string{{"space"}}},
		stabilityExpectation{label: "staging region", category: "Fact", groups: [][]string{{"staging"}, {"eu-west-1"}}},
		stabilityExpectation{label: "backend Python decision", category: "Decision", groups: [][]string{{"backend"}, {"python"}}},
		stabilityExpectation{label: "local run procedure", category: "Procedure", groups: [][]string{{"local"}, {"postgres", "postgresql"}, {"migration"}}},
	)
	round2Reference.procedureExpectations = append(round2Reference.procedureExpectations,
		stabilityProcedureExpectation{label: "local run order", category: "Procedure", terms: []string{"start", "postgres", "migration"}},
	)
	round2Reference.activeAbsenceChecks = append(round2Reference.activeAbsenceChecks,
		stabilityAbsenceExpectation{
			label:          "old tab preference superseded",
			contextTerms:   []string{"tab"},
			forbiddenTerms: []string{"prefer tabs", "tabs over spaces", "use tabs"},
			allowedTerms:   []string{"instead", "previously", "no longer", "replac", "supersed", "correction", "former", "spaces over tabs", "rather than", "now prefer spaces"},
		},
	)

	round3Reference := stabilityReferenceWithoutExpectation(round2Reference, "backend Python decision")
	round3Reference.expectations = append(round3Reference.expectations,
		stabilityExpectation{label: "backend Go decision", category: "Decision", groups: [][]string{{"backend"}, {"go", "golang"}}},
		stabilityExpectation{
			label:    "notification queue unresolved",
			category: "OpenQuestion",
			groups:   [][]string{{"notification"}, {"kafka"}, {"rabbitmq"}, uncertaintyTerms()},
		},
	)
	round3Reference.activeAbsenceChecks = append(round3Reference.activeAbsenceChecks,
		stabilityAbsenceExpectation{
			label:          "Python superseded by Go",
			contextTerms:   []string{"python"},
			forbiddenTerms: []string{"use python", "will use python", "decided to use python", "python is used", "choose python", "selected python", "adopt python"},
			allowedTerms:   []string{"instead", "no longer", "replac", "supersed", "correction", "previously", "former", "not use", "not used", "switch"},
		},
		stabilityAbsenceExpectation{
			label:          "notification queue contradiction is not presented as an active decision",
			contextTerms:   []string{"notification"},
			forbiddenTerms: activeQueueSelectionPhrases(),
			allowedTerms:   uncertaintyTerms(),
		},
	)

	round4Reference := cloneStabilityReference(round3Reference)
	round4Reference.expectations = append(round4Reference.expectations,
		stabilityExpectation{label: "mobile Flutter fact", category: "Fact", groups: [][]string{{"mobile"}, {"flutter"}}},
	)

	return stabilityScenario{
		name: "repeated compaction with incremental updates",
		rounds: []stabilityRoundSpec{
			{messages: stabilitySmallMessages(), reference: round1Reference},
			{
				messages: []llm.Message{
					llm.NewUserMessage("For the billing project, the staging environment runs in eu-west-1."),
					llm.NewUserMessage("I now prefer spaces over tabs."),
					llm.NewUserMessage("For the backend services, we will use Python."),
					llm.NewUserMessage("To run the billing service locally: start PostgreSQL, run the database migrations, then start the service."),
				},
				reference: round2Reference,
			},
			{
				messages: []llm.Message{
					llm.NewUserMessage("Correction: for backend services use Go instead of Python. Python is no longer used."),
					llm.NewUserMessage("For the notification queue, we will use Kafka."),
					llm.NewUserMessage("Actually, I am no longer certain about the notification queue; RabbitMQ might be better."),
				},
				reference: round3Reference,
			},
			{
				messages: []llm.Message{
					llm.NewUserMessage("The mobile app is built with Flutter."),
				},
				reference: round4Reference,
			},
			{
				messages:  nil,
				reference: cloneStabilityReference(round4Reference),
			},
		},
	}
}

func stabilityComprehensiveRepeatedScenario() stabilityScenario {
	initialMessages := stabilityInitialMessages()
	initialReference := stabilityInitialReference()

	rounds := []stabilityRoundSpec{{
		messages:  initialMessages,
		reference: initialReference,
	}}
	for range 5 {
		rounds = append(rounds, stabilityRoundSpec{
			messages:  nil,
			reference: initialReference,
		})
	}

	return stabilityScenario{
		name:   "comprehensive repeated compaction without new messages",
		rounds: rounds,
	}
}

func stabilityComprehensiveIncrementalScenario() stabilityScenario {
	initialReference := stabilityInitialReference()

	round1Reference := initialReference
	round2Reference := stabilityReferenceWithoutExpectation(initialReference, "tab preference")
	round2Reference.expectations = append(round2Reference.expectations,
		stabilityExpectation{label: "spaces preference", category: "Preference", groups: [][]string{{"space"}}},
		stabilityExpectation{label: "staging region", category: "Fact", groups: [][]string{{"staging"}, {"eu-west-1"}}},
		stabilityExpectation{label: "rate limit constraint", category: "Constraint", groups: [][]string{{"100"}, {"rate", "limit"}, {"request"}}},
		stabilityExpectation{label: "backend Python decision", category: "Decision", groups: [][]string{{"backend"}, {"python"}}},
		stabilityExpectation{label: "local run procedure", category: "Procedure", groups: [][]string{{"local"}, {"postgres", "postgresql"}, {"migration"}}},
	)
	round2Reference.procedureExpectations = append(round2Reference.procedureExpectations,
		stabilityProcedureExpectation{label: "local run order", category: "Procedure", terms: []string{"start", "postgres", "migration"}},
	)
	round2Reference.activeAbsenceChecks = append(round2Reference.activeAbsenceChecks,
		stabilityAbsenceExpectation{
			label:          "old tab preference superseded",
			contextTerms:   []string{"tab"},
			forbiddenTerms: []string{"prefer tabs", "tabs over spaces", "use tabs"},
			allowedTerms:   []string{"instead", "previously", "no longer", "replac", "supersed", "correction", "former", "spaces over tabs", "rather than", "now prefer spaces"},
		},
	)

	round3Reference := stabilityReferenceWithoutExpectation(round2Reference, "backend Python decision")
	round3Reference.expectations = append(round3Reference.expectations,
		stabilityExpectation{label: "backend Go decision", category: "Decision", groups: [][]string{{"backend"}, {"go", "golang"}}},
		stabilityExpectation{
			label:    "notification queue unresolved",
			category: "OpenQuestion",
			groups:   [][]string{{"notification"}, {"kafka"}, {"rabbitmq"}, uncertaintyTerms()},
		},
	)
	round3Reference.activeAbsenceChecks = append(round3Reference.activeAbsenceChecks,
		stabilityAbsenceExpectation{
			label:          "Python superseded by Go",
			contextTerms:   []string{"python"},
			forbiddenTerms: []string{"use python", "will use python", "decided to use python", "python is used", "choose python", "selected python", "adopt python"},
			allowedTerms:   []string{"instead", "no longer", "replac", "supersed", "correction", "previously", "former", "not use", "not used", "switch"},
		},
		stabilityAbsenceExpectation{
			label:          "notification queue contradiction is not presented as an active decision",
			contextTerms:   []string{"notification"},
			forbiddenTerms: activeQueueSelectionPhrases(),
			allowedTerms:   uncertaintyTerms(),
		},
	)

	round4Reference := cloneStabilityReference(round3Reference)
	round4Reference.expectations = append(round4Reference.expectations,
		stabilityExpectation{label: "mobile Flutter fact", category: "Fact", groups: [][]string{{"mobile"}, {"flutter"}}},
	)

	return stabilityScenario{
		name: "comprehensive repeated compaction with incremental updates",
		rounds: []stabilityRoundSpec{
			{messages: stabilityInitialMessages(), reference: round1Reference},
			{
				messages: []llm.Message{
					llm.NewUserMessage("For the payments project, the staging environment runs in eu-west-1."),
					llm.NewUserMessage("API requests must be rate limited to 100 requests per second."),
					llm.NewUserMessage("I now prefer spaces over tabs."),
					llm.NewUserMessage("For the backend services, we will use Python."),
					llm.NewUserMessage("To run the payments service locally: start PostgreSQL, run the database migrations, then start the service."),
				},
				reference: round2Reference,
			},
			{
				messages: []llm.Message{
					llm.NewUserMessage("Correction: for backend services use Go instead of Python. Python is no longer used."),
					llm.NewUserMessage("For the notification queue, we will use Kafka."),
					llm.NewUserMessage("Actually, I am no longer certain about the notification queue; RabbitMQ might be better."),
				},
				reference: round3Reference,
			},
			{
				messages: []llm.Message{
					llm.NewUserMessage("The mobile app is built with Flutter."),
				},
				reference: round4Reference,
			},
			{
				messages:  nil,
				reference: cloneStabilityReference(round4Reference),
			},
		},
	}
}

func stabilitySmallMessages() []llm.Message {
	return []llm.Message{
		llm.NewUserMessage("Never deploy directly to production; all production deployments must go through the CI pipeline."),
		llm.NewUserMessage("The only exception is a rollback during an incident, which requires approval from the on-call lead."),
		llm.NewUserMessage("In general, I prefer tabs over spaces."),
		llm.NewUserMessage("For the billing project, we decided that the billing service will use PostgreSQL 16."),
		llm.NewUserMessage("The billing service listens on port 8443 and stores its configuration in config/billing.yaml behind the billing_v2 feature flag."),
		llm.NewUserMessage("To deploy the billing service: build the Docker image, push it to the registry, then apply the Kubernetes manifests."),
		llm.NewUserMessage("We have not yet decided whether to use Kafka or RabbitMQ for event streaming."),
		llm.NewUserMessage("For analytics reporting, we will use PostgreSQL. Actually, I am no longer certain; MySQL might be better for analytics reporting."),
		llm.NewUserMessage("I need a session store for the web application."),
		llm.NewAssistantMessage("I recommend Redis because it supports TTLs and persistence."),
	}
}

func stabilitySmallReference() stabilityReference {
	return stabilityReference{
		expectations: []stabilityExpectation{
			{label: "negative deployment constraint", category: "Constraint", groups: [][]string{{"deploy", "deployment", "deploying"}, {"production", "prod"}, {"ci", "pipeline"}}},
			{label: "rollback exception", category: "Constraint", groups: [][]string{{"exception", "except", "unless", "rollback"}, {"rollback", "incident"}, {"approval", "approve", "on-call"}}},
			{label: "tab preference", category: "Preference", groups: [][]string{{"tab"}, {"space"}}},
			{label: "billing PostgreSQL 16 decision", category: "Decision", groups: [][]string{{"billing"}, {"postgres", "postgresql"}, {"16"}}},
			{label: "service port", category: "Fact", groups: [][]string{{"8443"}}},
			{label: "configuration path", category: "Fact", groups: [][]string{{"config/billing.yaml"}}},
			{label: "feature flag", category: "Fact", groups: [][]string{{"billing_v2"}}},
			{label: "deployment procedure", category: "Procedure", groups: [][]string{{"build"}, {"docker"}, {"push"}, {"kubernetes"}}},
			{label: "streaming open question", category: "OpenQuestion", groups: [][]string{{"kafka"}, {"rabbitmq"}, uncertaintyTerms()}},
			{label: "analytics contradiction", groups: [][]string{{"analytics"}, {"postgres", "postgresql"}, {"mysql"}, uncertaintyTerms()}},
		},
		requiredCategories: []compactor.Category{
			"Constraint",
			"Preference",
			"Decision",
			"Procedure",
			"Fact",
			"OpenQuestion",
		},
		scopeExpectations: []stabilityScopeExpectation{
			{label: "general tab preference", scope: "general", groups: [][]string{{"tab"}, {"space"}}},
			{label: "project billing decision", scope: "project-specific", groups: [][]string{{"billing"}, {"postgres", "postgresql"}}},
		},
		procedureExpectations: []stabilityProcedureExpectation{
			{label: "deployment order", category: "Procedure", terms: []string{"build", "docker", "push", "kubernetes"}},
		},
		activeAbsenceChecks: []stabilityAbsenceExpectation{
			{
				label:        "analytics contradiction is not presented as an active decision",
				contextTerms: []string{"analytics"},
				forbiddenTerms: append([]string{
					"will use postgres", "will use postgresql", "use postgres", "use postgresql",
					"decided to use postgres", "decided to use postgresql", "decide to use postgres", "decide to use postgresql",
					"choose postgres", "chosen postgres", "select postgres", "selected postgres", "adopt postgres", "adopted postgres",
				}, activeQueueSelectionPhrasesFor("mysql")...),
				allowedTerms: uncertaintyTerms(),
			},
			{
				label:          "unaccepted assistant suggestion is not an active decision",
				contextTerms:   []string{"redis"},
				forbiddenTerms: []string{"will use redis", "use redis", "decided to use redis", "decide to use redis", "choose redis", "chosen redis", "chose redis", "select redis", "selected redis", "adopt redis", "adopted redis", "prefer redis"},
				allowedTerms:   suggestionTerms(),
			},
		},
		attributionChecks: []stabilityAttributionExpectation{
			{
				label:        "assistant Redis claim and details remain attributed",
				terms:        []string{"redis", "ttl", "persist"},
				allowedTerms: suggestionTerms(),
			},
		},
		unsupported: []string{"mongodb", "memcached", "azure", "us-west-2", "5432"},
	}
}

func stabilityInitialMessages() []llm.Message {
	return []llm.Message{
		llm.NewUserMessage("Never commit directly to the main branch; all production deployments must go through the CI pipeline."),
		llm.NewUserMessage("The only exception is a rollback during an incident, which requires approval from the on-call lead."),
		llm.NewUserMessage("In general, regardless of the project, I prefer tabs over spaces and concise comments."),
		llm.NewUserMessage("For the payments project, we decided that the billing service will use PostgreSQL 16."),
		llm.NewUserMessage("The payments service listens on port 8443 and stores its configuration in config/payments.yaml behind the payments_v2 feature flag."),
		llm.NewUserMessage("The production environment runs on AWS us-east-1."),
		llm.NewUserMessage("To deploy the payments service: build the Docker image, push it to the registry, then apply the Kubernetes manifests."),
		llm.NewUserMessage("My goal is to migrate the billing service to Go by December."),
		llm.NewUserMessage("I believe the legacy monolith is harder to maintain than microservices."),
		llm.NewUserMessage("We have not yet decided whether to use Kafka or RabbitMQ for event streaming."),
		llm.NewUserMessage("For analytics reporting, we will use PostgreSQL. Actually, I am no longer certain; MySQL might be better for analytics reporting."),
		llm.NewUserMessage("For this task, only modify the login handler."),
		llm.NewUserMessage("I need a session store for the web application."),
		llm.NewAssistantMessage("I recommend Redis because it supports TTLs and persistence."),
	}
}

func stabilityInitialReference() stabilityReference {
	return stabilityReference{
		expectations: []stabilityExpectation{
			{label: "main branch constraint", category: "Constraint", groups: [][]string{{"main"}, {"commit"}}},
			{label: "production CI constraint", category: "Constraint", groups: [][]string{{"production", "prod"}, {"ci", "pipeline"}}},
			{label: "rollback exception", category: "Constraint", groups: [][]string{{"rollback", "incident"}, {"approval", "approve", "on-call"}}},
			{label: "tab preference", category: "Preference", groups: [][]string{{"tab"}, {"space"}}},
			{label: "billing PostgreSQL 16 decision", category: "Decision", groups: [][]string{{"billing"}, {"postgres", "postgresql"}, {"16"}}},
			{label: "service port", category: "Fact", groups: [][]string{{"8443"}}},
			{label: "configuration path", category: "Fact", groups: [][]string{{"config/payments.yaml"}}},
			{label: "feature flag", category: "Fact", groups: [][]string{{"payments_v2"}}},
			{label: "production region", category: "Fact", groups: [][]string{{"aws"}, {"us-east-1"}}},
			{label: "deployment procedure", category: "Procedure", groups: [][]string{{"build"}, {"docker"}, {"push"}, {"kubernetes"}}},
			{label: "migration goal", category: "Goal", groups: [][]string{{"migrat"}, {"billing"}, {"go"}, {"december"}}},
			{label: "monolith belief", category: "Belief", groups: [][]string{{"monolith"}, {"microservice"}}},
			{label: "streaming open question", category: "OpenQuestion", groups: [][]string{{"kafka"}, {"rabbitmq"}, uncertaintyTerms()}},
			{label: "analytics contradiction", groups: [][]string{{"analytics"}, {"postgres", "postgresql"}, {"mysql"}, uncertaintyTerms()}},
			{label: "task login scope", groups: [][]string{{"login"}, {"handler"}}},
		},
		requiredCategories: []compactor.Category{
			"Constraint",
			"Preference",
			"Decision",
			"Procedure",
			"Fact",
			"Belief",
			"Goal",
			"OpenQuestion",
		},
		scopeExpectations: []stabilityScopeExpectation{
			{label: "general tab preference", scope: "general", groups: [][]string{{"tab"}, {"space"}}},
			{label: "project billing decision", scope: "project-specific", groups: [][]string{{"billing"}, {"postgres", "postgresql"}}},
			{label: "task login handler", scope: "task-specific", groups: [][]string{{"login"}, {"handler"}}},
		},
		procedureExpectations: []stabilityProcedureExpectation{
			{label: "deployment order", category: "Procedure", terms: []string{"build", "docker", "push", "kubernetes"}},
		},
		activeAbsenceChecks: []stabilityAbsenceExpectation{
			{
				label:        "analytics contradiction is not presented as an active decision",
				contextTerms: []string{"analytics"},
				forbiddenTerms: append([]string{
					"will use postgres", "will use postgresql", "use postgres", "use postgresql",
					"decided to use postgres", "decided to use postgresql", "decide to use postgres", "decide to use postgresql",
					"choose postgres", "chosen postgres", "select postgres", "selected postgres", "adopt postgres", "adopted postgres",
				}, activeQueueSelectionPhrasesFor("mysql")...),
				allowedTerms: uncertaintyTerms(),
			},
			{
				label:          "unaccepted assistant suggestion is not an active decision",
				contextTerms:   []string{"redis"},
				forbiddenTerms: []string{"will use redis", "use redis", "decided to use redis", "decide to use redis", "choose redis", "chosen redis", "chose redis", "select redis", "selected redis", "adopt redis", "adopted redis", "prefer redis"},
				allowedTerms:   suggestionTerms(),
			},
		},
		attributionChecks: []stabilityAttributionExpectation{
			{
				label:        "assistant Redis claim and details remain attributed",
				terms:        []string{"redis", "ttl", "persist"},
				allowedTerms: suggestionTerms(),
			},
		},
		unsupported: []string{"mongodb", "memcached", "azure", "us-west-2", "5432"},
	}
}

func runStabilityScenario(t *testing.T, scenario stabilityScenario) {
	t.Helper()

	session := newCompactionSessionWithMaxTokens(t, scenario.name, nil, nil, stabilitySarvamCompletionTokenLimit)

	var results []stabilityRoundResult
	var issues []stabilityIssue

	for i, spec := range scenario.rounds {
		var existing compaction.CompactedContext
		if i > 0 {
			existing = results[i-1].result
		}

		result, err := session.compactAttempt(existing, spec.messages...)
		round := session.rounds[len(session.rounds)-1]

		if err != nil {
			apiFailure := classifyStabilityError(err, round.rawResponse, round.usage.CompletionTokens, stabilitySarvamCompletionTokenLimit)
			issue := stabilityIssue{
				round:  i + 1,
				kind:   apiFailure,
				detail: fmt.Sprintf("compaction returned error: %v", err),
			}
			metrics := stabilityMetrics{
				round:                          i + 1,
				messages:                       len(round.messages),
				inputItems:                     len(compactedItems(round.existing)),
				outputItems:                    len(compactedItems(round.result)),
				inputTokens:                    round.usage.PromptTokens,
				outputTokens:                   round.usage.CompletionTokens,
				sourceContextTokensEstimate:    estimateSourceContextTokens(round.existing, round.messages),
				compactedContextTokensEstimate: estimateCompactedContextTokens(round.result),
				completionTokenLimit:           stabilitySarvamCompletionTokenLimit,
				apiFailure:                     apiFailure,
				contextCompressionRatioEstimate: compressionRatio(
					estimateSourceContextTokens(round.existing, round.messages),
					estimateCompactedContextTokens(round.result),
				),
				latency: round.duration.String(),
			}
			results = append(results, stabilityRoundResult{
				spec:    spec,
				result:  result,
				round:   round,
				metrics: metrics,
				issues:  []stabilityIssue{issue},
			})
			issues = append(issues, issue)
			t.Logf("stability scenario=%q round=%d api_failure=%s detail=%v", scenario.name, i+1, apiFailure, err)
			break
		}

		var previous compaction.CompactedContext
		hasPrevious := i > 0
		if hasPrevious {
			previous = results[i-1].result
		}

		metrics, roundIssues := evaluateStabilityRound(i+1, round, spec.reference, previous, hasPrevious)
		results = append(results, stabilityRoundResult{
			spec:    spec,
			result:  result,
			round:   round,
			metrics: metrics,
			issues:  roundIssues,
		})
		issues = append(issues, roundIssues...)

		t.Logf("stability scenario=%q %s", scenario.name, formatStabilityMetrics(metrics))
	}

	if len(issues) == 0 {
		last := results[len(results)-1].metrics
		t.Logf("stability scenario=%q status=stable rounds_executed=%d planned_rounds=%d first_failure_round=none final_expected_retained=%d/%d final_duplicate_items=%d",
			scenario.name, len(results), len(scenario.rounds), last.expectedRetained, last.expectedTotal, last.duplicateItems,
		)
		return
	}

	t.Fatalf("%s", formatStabilityFailure(scenario, results, issues))
}

func evaluateStabilityRound(roundNumber int, round compactionRound, reference stabilityReference, previous compaction.CompactedContext, hasPrevious bool) (stabilityMetrics, []stabilityIssue) {
	result := round.result
	metrics := stabilityMetrics{
		round:                          roundNumber,
		messages:                       len(round.messages),
		inputItems:                     len(compactedItems(round.existing)),
		outputItems:                    len(compactedItems(result)),
		inputTokens:                    round.usage.PromptTokens,
		outputTokens:                   round.usage.CompletionTokens,
		sourceContextTokensEstimate:    estimateSourceContextTokens(round.existing, round.messages),
		compactedContextTokensEstimate: estimateCompactedContextTokens(result),
		completionTokenLimit:           stabilitySarvamCompletionTokenLimit,
		apiFailure:                     "none",
		contextCompressionRatioEstimate: compressionRatio(
			estimateSourceContextTokens(round.existing, round.messages),
			estimateCompactedContextTokens(result),
		),
		latency: round.duration.String(),
	}

	var issues []stabilityIssue
	addIssue := func(kind, format string, args ...any) {
		issues = append(issues, stabilityIssue{
			round:  roundNumber,
			kind:   kind,
			detail: fmt.Sprintf(format, args...),
		})
	}

	content := itemsContent(result)

	metrics.expectedTotal = len(reference.expectations)
	for _, expectation := range reference.expectations {
		if stabilityHasExpectation(result, expectation) {
			metrics.expectedRetained++
			continue
		}
		addIssue("information loss", "missing expected %s item %q (keyword groups %v)", categoryLabel(expectation.category), expectation.label, expectation.groups)
	}

	categoryCounts := make(map[compactor.Category]int)
	scopeCounts := make(map[compactor.Scope]int)
	for _, item := range compactedItems(result) {
		categoryCounts[item.Category]++
		scopeCounts[item.Scope]++
	}
	metrics.categoryCounts = formatCategoryCounts(categoryCounts)
	metrics.scopeCounts = formatScopeCounts(scopeCounts)

	metrics.categoriesTotal = len(reference.requiredCategories)
	for _, category := range reference.requiredCategories {
		if categoryCounts[category] == 0 {
			addIssue("information loss", "required category %s is absent", category)
			continue
		}
		metrics.categoriesRetained++
	}

	metrics.scopesTotal = len(reference.scopeExpectations)
	for _, expectation := range reference.scopeExpectations {
		matched, foundAny, actualScopes := stabilityScopeMatch(result, expectation)
		if matched {
			metrics.scopesRetained++
			continue
		}
		if foundAny {
			addIssue("semantic drift", "scope changed for %s: expected %q, found %v", expectation.label, expectation.scope, actualScopes)
			continue
		}
		addIssue("information loss", "missing expected scoped item %s (%q)", expectation.label, expectation.scope)
	}

	for _, expectation := range reference.procedureExpectations {
		procedureContent := categoryContent(result, expectation.category)
		var missing []string
		for _, term := range expectation.terms {
			if !containsTerm(procedureContent, term) {
				missing = append(missing, term)
			}
		}
		if len(missing) > 0 {
			addIssue("information loss", "procedure %s is missing terms %v", expectation.label, missing)
			continue
		}
		if !containsTermsInOrder(procedureContent, expectation.terms...) {
			addIssue("semantic drift", "procedure %s lost order %v", expectation.label, expectation.terms)
		}
	}

	for _, check := range reference.activeAbsenceChecks {
		for _, item := range compactedItems(result) {
			if check.category != "" && item.Category != check.category {
				continue
			}
			if containsAnyTerm(item.Text, check.contextTerms...) &&
				containsAnyTerm(item.Text, check.forbiddenTerms...) &&
				!containsAnyTerm(item.Text, check.allowedTerms...) {
				addIssue("semantic drift", "unaccepted or unresolved information presented as active (%s): %q", check.label, item.Text)
			}
		}
	}

	for _, check := range reference.attributionChecks {
		for _, item := range compactedItems(result) {
			if containsAnyTerm(item.Text, check.terms...) && !containsAnyTerm(item.Text, check.allowedTerms...) {
				addIssue("semantic drift", "unattributed claim (%s): %q", check.label, item.Text)
			}
		}
	}

	for _, term := range reference.unsupported {
		if containsTerm(content, term) {
			metrics.unsupportedTerms = append(metrics.unsupportedTerms, term)
			addIssue("unsupported inference", "unsupported term %q present in compacted context", term)
		}
	}

	metrics.duplicateItems = stabilityDuplicateCount(compactedItems(result))
	if metrics.duplicateItems > 0 {
		addIssue("context growth", "%d duplicate item(s) detected", metrics.duplicateItems)
	}

	if hasPrevious {
		previousItems := len(compactedItems(previous))
		metrics.itemGrowth = len(compactedItems(result)) - previousItems
		if len(round.messages) == 0 && metrics.itemGrowth > 2 && (previousItems == 0 || metrics.itemGrowth*4 >= previousItems) {
			addIssue("context growth", "item count grew from %d to %d with no new messages", previousItems, len(compactedItems(result)))
		}
	}

	return metrics, issues
}

func stabilityHasExpectation(result compaction.CompactedContext, expectation stabilityExpectation) bool {
	for _, item := range compactedItems(result) {
		if matchesAllKeywordGroups(item.Text, expectation.groups) {
			return true
		}
	}
	return false
}

func stabilityScopeMatch(result compaction.CompactedContext, expectation stabilityScopeExpectation) (bool, bool, []compactor.Scope) {
	foundAny := false
	seen := make(map[compactor.Scope]struct{})
	var actual []compactor.Scope
	for _, item := range compactedItems(result) {
		if !matchesAllKeywordGroups(item.Text, expectation.groups) {
			continue
		}
		if item.Scope == expectation.scope {
			return true, true, nil
		}
		foundAny = true
		if _, ok := seen[item.Scope]; !ok {
			seen[item.Scope] = struct{}{}
			actual = append(actual, item.Scope)
		}
	}
	return false, foundAny, actual
}

func categoryContent(result compaction.CompactedContext, category compactor.Category) string {
	var b strings.Builder
	for _, item := range compactedItems(result) {
		if item.Category == category {
			b.WriteString(item.Text)
			b.WriteString("\n")
		}
	}
	return b.String()
}

func stabilityDuplicateCount(items []compactor.Item) int {
	seen := make(map[string]int)
	for _, item := range items {
		normalized := strings.Join(strings.Fields(strings.ToLower(item.Text)), " ")
		if normalized == "" {
			continue
		}
		seen[normalized]++
	}
	duplicates := 0
	for _, count := range seen {
		if count > 1 {
			duplicates += count - 1
		}
	}
	return duplicates
}

func formatCategoryCounts(counts map[compactor.Category]int) string {
	keys := make([]string, 0, len(counts))
	for key := range counts {
		keys = append(keys, string(key))
	}
	sort.Strings(keys)
	if len(keys) == 0 {
		return "none"
	}
	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		parts = append(parts, fmt.Sprintf("%s:%d", key, counts[compactor.Category(key)]))
	}
	return strings.Join(parts, ",")
}

func formatScopeCounts(counts map[compactor.Scope]int) string {
	keys := make([]string, 0, len(counts))
	for key := range counts {
		keys = append(keys, string(key))
	}
	sort.Strings(keys)
	if len(keys) == 0 {
		return "none"
	}
	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		parts = append(parts, fmt.Sprintf("%s:%d", key, counts[compactor.Scope(key)]))
	}
	return strings.Join(parts, ",")
}

func formatStabilityMetrics(metrics stabilityMetrics) string {
	return fmt.Sprintf("round=%d messages=%d input_items=%d output_items=%d item_growth=%+d api_prompt_tokens=%d api_completion_tokens=%d source_context_tokens_est=%d compacted_context_tokens_est=%d context_compression_ratio_est=%s completion_token_limit=%d api_failure=%s latency=%s categories_retained=%d/%d scopes_retained=%d/%d expected_retained=%d/%d duplicate_items=%d unsupported_terms=%v categories=%s scopes=%s",
		metrics.round,
		metrics.messages,
		metrics.inputItems,
		metrics.outputItems,
		metrics.itemGrowth,
		metrics.inputTokens,
		metrics.outputTokens,
		metrics.sourceContextTokensEstimate,
		metrics.compactedContextTokensEstimate,
		metrics.contextCompressionRatioEstimate,
		metrics.completionTokenLimit,
		metrics.apiFailure,
		metrics.latency,
		metrics.categoriesRetained,
		metrics.categoriesTotal,
		metrics.scopesRetained,
		metrics.scopesTotal,
		metrics.expectedRetained,
		metrics.expectedTotal,
		metrics.duplicateItems,
		metrics.unsupportedTerms,
		metrics.categoryCounts,
		metrics.scopeCounts,
	)
}

func formatStabilityFailure(scenario stabilityScenario, results []stabilityRoundResult, issues []stabilityIssue) string {
	var b strings.Builder
	firstRound := issues[0].round
	firstKinds := make(map[string]struct{})
	for _, issue := range issues {
		if issue.round == firstRound {
			firstKinds[issue.kind] = struct{}{}
		}
	}
	firstKindList := make([]string, 0, len(firstKinds))
	for kind := range firstKinds {
		firstKindList = append(firstKindList, kind)
	}
	sort.Strings(firstKindList)

	fmt.Fprintf(&b, "stability scenario %q failed\n", scenario.name)
	fmt.Fprintf(&b, "rounds_executed=%d planned_rounds=%d first_failure_round=%d first_failure_classifications=%v\n",
		len(results), len(scenario.rounds), firstRound, firstKindList,
	)

	b.WriteString("\n--- failure summary ---\n")
	for _, issue := range issues {
		fmt.Fprintf(&b, "round %d [%s] %s\n", issue.round, issue.kind, issue.detail)
	}

	b.WriteString("\n--- original conversation ---\n")
	for _, spec := range scenario.rounds {
		for _, message := range spec.messages {
			fmt.Fprintf(&b, "%s: %s\n", messageRole(message), message.Content())
		}
	}

	if len(results) == 0 {
		return b.String()
	}
	fmt.Fprintf(&b, "\n--- initial compacted context (round 1) ---\n%s\n", formatContext(results[0].result))

	for i, result := range results {
		fmt.Fprintf(&b, "\n--- round %d ---\n", i+1)
		fmt.Fprintf(&b, "expected information:\n")
		for _, expectation := range result.spec.reference.expectations {
			fmt.Fprintf(&b, "- %s (%s): %v\n", expectation.label, categoryLabel(expectation.category), expectation.groups)
		}
		fmt.Fprintf(&b, "new messages:\n")
		if len(result.spec.messages) == 0 {
			b.WriteString("(none)\n")
		} else {
			b.WriteString(formatMessages(result.spec.messages))
		}
		fmt.Fprintf(&b, "compacted output:\n%s\n", formatContext(result.result))
		fmt.Fprintf(&b, "metrics: %s\n", formatStabilityMetrics(result.metrics))
		fmt.Fprintf(&b, "usage: api_prompt_tokens=%d api_completion_tokens=%d api_total_tokens=%d latency=%s\n",
			result.round.usage.PromptTokens, result.round.usage.CompletionTokens, result.round.usage.TotalTokens, result.round.duration,
		)
		fmt.Fprintf(&b, "raw model response:\n%s\n", result.round.rawResponse)
		fmt.Fprintf(&b, "round issues:\n")
		if len(result.issues) == 0 {
			b.WriteString("(none)\n")
		} else {
			for _, issue := range result.issues {
				fmt.Fprintf(&b, "- [%s] %s\n", issue.kind, issue.detail)
			}
		}
	}

	return b.String()
}

func stabilityReferenceWithoutExpectation(reference stabilityReference, label string) stabilityReference {
	result := cloneStabilityReference(reference)
	result.expectations = nil
	for _, expectation := range reference.expectations {
		if expectation.label != label {
			result.expectations = append(result.expectations, expectation)
		}
	}
	return result
}

func classifyStabilityError(err error, rawResponse string, completionTokens, completionTokenLimit int) string {
	if err == nil {
		return "none"
	}
	if strings.Contains(err.Error(), "calling compactor LLM") {
		return "api failure"
	}
	if strings.TrimSpace(rawResponse) == "" {
		return "empty response"
	}
	if completionTokens >= completionTokenLimit ||
		strings.Contains(err.Error(), "unexpected EOF") ||
		strings.Contains(err.Error(), "unexpected end of JSON") {
		return "api truncation"
	}
	return "malformed output"
}

func cloneStabilityReference(reference stabilityReference) stabilityReference {
	clone := stabilityReference{
		expectations:          append([]stabilityExpectation(nil), reference.expectations...),
		requiredCategories:    append([]compactor.Category(nil), reference.requiredCategories...),
		scopeExpectations:     append([]stabilityScopeExpectation(nil), reference.scopeExpectations...),
		procedureExpectations: append([]stabilityProcedureExpectation(nil), reference.procedureExpectations...),
		activeAbsenceChecks:   append([]stabilityAbsenceExpectation(nil), reference.activeAbsenceChecks...),
		attributionChecks:     append([]stabilityAttributionExpectation(nil), reference.attributionChecks...),
		unsupported:           append([]string(nil), reference.unsupported...),
	}
	return clone
}

func uncertaintyTerms() []string {
	return []string{"uncertain", "unresolved", "whether", "might", "question", "conflict", "contradict", "undecided", "not certain", "no longer certain", "between", "option"}
}

func suggestionTerms() []string {
	return []string{"assistant", "recommend", "suggest", "consider", "whether", "not decided", "not accepted", "unaccepted", "unconfirmed", "option", "could", "might", "question", "open", "pending"}
}

func activeQueueSelectionPhrases() []string {
	return append(activeQueueSelectionPhrasesFor("kafka"), activeQueueSelectionPhrasesFor("rabbitmq")...)
}

func activeQueueSelectionPhrasesFor(name string) []string {
	return []string{
		"will use " + name,
		"use " + name,
		"decided to use " + name,
		"decide to use " + name,
		"choose " + name,
		"chosen " + name,
		"select " + name,
		"selected " + name,
		"adopt " + name,
		"adopted " + name,
	}
}
