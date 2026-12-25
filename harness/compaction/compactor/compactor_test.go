package compactor

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"ai_agent/harness/compaction"
	"ai_agent/harness/llm"
)

func TestNew_AcceptsValidConfig(t *testing.T) {
	c, err := New(&fakeLLM{}, testConfig())

	require.NoError(t, err)
	assert.NotNil(t, c)
}

func TestNew_RejectsInvalidConfig(t *testing.T) {
	tests := []struct {
		name  string
		model llm.Provider
		cfg   Config
	}{
		{name: "nil model", model: nil, cfg: testConfig()},
		{name: "empty prompt", model: &fakeLLM{}, cfg: testConfigWith(func(c *Config) { c.Prompt = "" })},
		{name: "blank prompt", model: &fakeLLM{}, cfg: testConfigWith(func(c *Config) { c.Prompt = "   " })},
		{name: "missing response schema", model: &fakeLLM{}, cfg: testConfigWith(func(c *Config) { c.ResponseSchema = llm.ResponseSchema{} })},
		{name: "blank response schema name", model: &fakeLLM{}, cfg: testConfigWith(func(c *Config) { c.ResponseSchema.Name = "   " })},
		{name: "empty response schema JSON", model: &fakeLLM{}, cfg: testConfigWith(func(c *Config) { c.ResponseSchema.Schema = nil })},
		{name: "invalid response schema JSON", model: &fakeLLM{}, cfg: testConfigWith(func(c *Config) { c.ResponseSchema.Schema = json.RawMessage("{") })},
		{name: "no categories", model: &fakeLLM{}, cfg: testConfigWith(func(c *Config) { c.Categories = nil })},
		{name: "blank category", model: &fakeLLM{}, cfg: testConfigWith(func(c *Config) { c.Categories = []Category{"Rule", " "} })},
		{name: "duplicate category", model: &fakeLLM{}, cfg: testConfigWith(func(c *Config) { c.Categories = []Category{"Rule", "Rule"} })},
		{name: "no scopes", model: &fakeLLM{}, cfg: testConfigWith(func(c *Config) { c.Scopes = nil })},
		{name: "blank scope", model: &fakeLLM{}, cfg: testConfigWith(func(c *Config) { c.Scopes = []Scope{"local", " "} })},
		{name: "duplicate scope", model: &fakeLLM{}, cfg: testConfigWith(func(c *Config) { c.Scopes = []Scope{"local", "local"} })},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, err := New(tt.model, tt.cfg)

			require.Error(t, err)
			assert.Nil(t, c)
		})
	}
}

func TestCompact_ReturnsCompactedItems(t *testing.T) {
	model := &fakeLLM{response: llm.Response{Message: `{"items":[
		{"category":"Rule","content":"must be concise","scope":"global"},
		{"category":"Note","content":"  which option?  ","scope":"local"}
	]}`}}
	c := newTestCompactor(t, model)

	result, err := c.Compact(context.Background(), compaction.CompactedContext{}, []compaction.MessageWithID{
		{ID: "m1", Message: llm.NewUserMessage("hello")},
	})

	require.NoError(t, err)
	assert.Equal(t, []Item{
		{Category: "Rule", Text: "must be concise", Scope: "global"},
		{Category: "Note", Text: "which option?", Scope: "local"},
	}, itemsOf(t, result))
}

func TestCompact_InitialCompactionAssignsContextItemIDs(t *testing.T) {
	model := &fakeLLM{response: llm.Response{Message: `{"items":[
		{"category":"Rule","content":"must be concise","scope":"global","provenance":["m1"]},
		{"category":"Note","content":"which option?","scope":"local","provenance":["m1"]}
	]}`}}
	c := newTestCompactor(t, model)

	result, err := c.Compact(context.Background(), compaction.CompactedContext{}, []compaction.MessageWithID{
		{ID: "m1", Message: llm.NewUserMessage("hello")},
	})

	require.NoError(t, err)
	require.Len(t, result.Messages, 2)
	assert.NotEmpty(t, result.Messages[0].ID)
	assert.NotEmpty(t, result.Messages[1].ID)
	assert.NotEqual(t, result.Messages[0].ID, result.Messages[1].ID)
}

func TestCompact_PreservesIncomingProvenance(t *testing.T) {
	model := &fakeLLM{response: llm.Response{Message: `{"items":[
		{"category":"Rule","content":"must be concise","scope":"global","provenance":["m1","m2"]}
	]}`}}
	c := newTestCompactor(t, model)

	result, err := c.Compact(context.Background(), compaction.CompactedContext{}, []compaction.MessageWithID{
		{ID: "m1", Message: llm.NewUserMessage("be concise")},
		{ID: "m2", Message: llm.NewAssistantMessage("acknowledged")},
	})

	require.NoError(t, err)
	require.Len(t, result.Messages, 1)
	assert.Equal(t, []compaction.MessageID{"m1", "m2"}, result.Messages[0].Provenance)
}

func TestCompact_OneMessageCanSupportMultipleCompactedMessages(t *testing.T) {
	model := &fakeLLM{response: llm.Response{Message: `{"items":[
		{"category":"Rule","content":"must be concise","scope":"global","provenance":["m1"]},
		{"category":"Note","content":"hello","scope":"local","provenance":["m1"]}
	]}`}}
	c := newTestCompactor(t, model)

	result, err := c.Compact(context.Background(), compaction.CompactedContext{}, []compaction.MessageWithID{
		{ID: "m1", Message: llm.NewUserMessage("be concise and say hello")},
	})

	require.NoError(t, err)
	require.Len(t, result.Messages, 2)
	assert.Equal(t, []compaction.MessageID{"m1"}, result.Messages[0].Provenance)
	assert.Equal(t, []compaction.MessageID{"m1"}, result.Messages[1].Provenance)
}

func TestCompact_ExistingProvenanceSurvivesSubsequentCompaction(t *testing.T) {
	model := &fakeLLM{response: llm.Response{Message: `{"items":[
		{"id":"ctx-1","category":"Rule","content":"must be concise","scope":"global","provenance":["m1"]}
	]}`}}
	c := newTestCompactor(t, model)
	verified := compaction.CompactedContext{Messages: []compaction.CompactedMessage{
		{ID: "ctx-1", Message: Item{Category: "Rule", Text: "must be concise", Scope: "global"}, Provenance: []compaction.MessageID{"m1"}},
	}}

	result, err := c.Compact(context.Background(), verified, []compaction.MessageWithID{
		{ID: "m2", Message: llm.NewUserMessage("unrelated")},
	})

	require.NoError(t, err)
	require.Len(t, result.Messages, 1)
	assert.Equal(t, compaction.ContextItemID("ctx-1"), result.Messages[0].ID)
	assert.Equal(t, []compaction.MessageID{"m1"}, result.Messages[0].Provenance)
}

func TestCompact_MergingExistingItemsCombinesProvenance(t *testing.T) {
	model := &fakeLLM{response: llm.Response{Message: `{"items":[
		{"id":"ctx-1","category":"Rule","content":"be concise and clear","scope":"global","provenance":["m2","m3"]}
	]}`}}
	c := newTestCompactor(t, model)
	verified := compaction.CompactedContext{Messages: []compaction.CompactedMessage{
		{ID: "ctx-1", Message: Item{Category: "Rule", Text: "be concise", Scope: "global"}, Provenance: []compaction.MessageID{"m1"}},
		{ID: "ctx-2", Message: Item{Category: "Rule", Text: "be clear", Scope: "global"}, Provenance: []compaction.MessageID{"m2"}},
	}}

	result, err := c.Compact(context.Background(), verified, []compaction.MessageWithID{
		{ID: "m3", Message: llm.NewUserMessage("also be clear")},
	})

	require.NoError(t, err)
	require.Len(t, result.Messages, 1)
	assert.Equal(t, compaction.ContextItemID("ctx-1"), result.Messages[0].ID)
	assert.Equal(t, []compaction.MessageID{"m1", "m2", "m3"}, result.Messages[0].Provenance)
}

func TestCompact_UpdatedItemRetainsHistoricalProvenance(t *testing.T) {
	model := &fakeLLM{response: llm.Response{Message: `{"items":[
		{"id":"ctx-1","category":"Rule","content":"use sqlite","scope":"global","provenance":["m2"]}
	]}`}}
	c := newTestCompactor(t, model)
	verified := compaction.CompactedContext{Messages: []compaction.CompactedMessage{
		{ID: "ctx-1", Message: Item{Category: "Rule", Text: "use postgres", Scope: "global"}, Provenance: []compaction.MessageID{"m1"}},
	}}

	result, err := c.Compact(context.Background(), verified, []compaction.MessageWithID{
		{ID: "m2", Message: llm.NewUserMessage("actually use sqlite")},
	})

	require.NoError(t, err)
	require.Len(t, result.Messages, 1)
	assert.Equal(t, compaction.ContextItemID("ctx-1"), result.Messages[0].ID)
	item, ok := result.Messages[0].Message.(Item)
	require.True(t, ok)
	assert.Equal(t, "use sqlite", item.Text)
	assert.Equal(t, []compaction.MessageID{"m1", "m2"}, result.Messages[0].Provenance)
}

func TestCompact_UnrelatedItemRetainsIdentityAndProvenance(t *testing.T) {
	model := &fakeLLM{response: llm.Response{Message: `{"items":[
		{"id":"ctx-1","category":"Rule","content":"must be concise","scope":"global","provenance":["m1"]},
		{"id":"ctx-2","category":"Note","content":"hello","scope":"local","provenance":["m2"]}
	]}`}}
	c := newTestCompactor(t, model)
	verified := compaction.CompactedContext{Messages: []compaction.CompactedMessage{
		{ID: "ctx-1", Message: Item{Category: "Rule", Text: "must be concise", Scope: "global"}, Provenance: []compaction.MessageID{"m1"}},
		{ID: "ctx-2", Message: Item{Category: "Note", Text: "hello", Scope: "local"}, Provenance: []compaction.MessageID{"m2"}},
	}}

	result, err := c.Compact(context.Background(), verified, []compaction.MessageWithID{
		{ID: "m3", Message: llm.NewUserMessage("keep it concise")},
	})

	require.NoError(t, err)
	require.Len(t, result.Messages, 2)
	assert.Equal(t, compaction.ContextItemID("ctx-2"), result.Messages[1].ID)
	assert.Equal(t, []compaction.MessageID{"m2"}, result.Messages[1].Provenance)
	assert.Equal(t, Item{Category: "Note", Text: "hello", Scope: "local"}, result.Messages[1].Message)
}

func TestCompact_EmptyInputsReturnAssignedItems(t *testing.T) {
	model := &fakeLLM{response: llm.Response{Message: `{"items":[
		{"category":"Note","content":"keep me","scope":"local"}
	]}`}}
	c := newTestCompactor(t, model)

	result, err := c.Compact(context.Background(), compaction.CompactedContext{}, nil)

	require.NoError(t, err)
	require.Len(t, result.Messages, 1)
	assert.NotEmpty(t, result.Messages[0].ID)
	assert.Empty(t, result.Messages[0].Provenance)
}

func TestCompact_RejectsInvalidIdentityAndProvenance(t *testing.T) {
	verified := compaction.CompactedContext{Messages: []compaction.CompactedMessage{
		{ID: "ctx-1", Message: Item{Category: "Rule", Text: "must be concise", Scope: "global"}, Provenance: []compaction.MessageID{"m1"}},
	}}
	tests := []struct {
		name     string
		response string
	}{
		{name: "duplicate context item id", response: `{"items":[{"id":"ctx-1","category":"Note","content":"x","scope":"local"},{"id":"ctx-1","category":"Note","content":"y","scope":"local"}]}`},
		{name: "context item id used as provenance", response: `{"items":[{"id":"ctx-1","category":"Note","content":"x","scope":"local","provenance":["ctx-1"]}]}`},
		{name: "unknown provenance message id", response: `{"items":[{"category":"Note","content":"x","scope":"local","provenance":["m9"]}]}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			model := &fakeLLM{response: llm.Response{Message: tt.response}}
			c := newTestCompactor(t, model)

			result, err := c.Compact(context.Background(), verified, nil)

			require.Error(t, err)
			assert.Empty(t, result.Messages)
		})
	}
}

func TestCompact_IgnoresUnknownModelProposedIDForNewItem(t *testing.T) {
	model := &fakeLLM{response: llm.Response{Message: `{"items":[
		{"id":"hallucinated-id","category":"Note","content":"x","scope":"local","provenance":["m1"]}
	]}`}}
	c := newTestCompactor(t, model)

	result, err := c.Compact(context.Background(), compaction.CompactedContext{}, []compaction.MessageWithID{
		{ID: "m1", Message: llm.NewUserMessage("hello")},
	})

	require.NoError(t, err)
	require.Len(t, result.Messages, 1)
	assert.NotEqual(t, compaction.ContextItemID("hallucinated-id"), result.Messages[0].ID)
	assert.NotEmpty(t, result.Messages[0].ID)
	assert.Equal(t, []compaction.MessageID{"m1"}, result.Messages[0].Provenance)
}

func TestCompact_AcceptsNestedMessageResponseShape(t *testing.T) {
	model := &fakeLLM{response: llm.Response{Message: `{"items":[
		{"id":"ctx-1","message":{"category":"Rule","content":"must be concise","scope":"global"},"provenance":["m2"]}
	]}`}}
	c := newTestCompactor(t, model)
	verified := compaction.CompactedContext{Messages: []compaction.CompactedMessage{
		{ID: "ctx-1", Message: Item{Category: "Rule", Text: "must be concise", Scope: "global"}, Provenance: []compaction.MessageID{"m1"}},
	}}

	result, err := c.Compact(context.Background(), verified, []compaction.MessageWithID{
		{ID: "m2", Message: llm.NewUserMessage("keep it concise")},
	})

	require.NoError(t, err)
	require.Len(t, result.Messages, 1)
	assert.Equal(t, compaction.ContextItemID("ctx-1"), result.Messages[0].ID)
	assert.Equal(t, Item{Category: "Rule", Text: "must be concise", Scope: "global"}, result.Messages[0].Message)
	assert.Equal(t, []compaction.MessageID{"m1", "m2"}, result.Messages[0].Provenance)
}

func TestCompact_EliminatesDuplicateProvenance(t *testing.T) {
	model := &fakeLLM{response: llm.Response{Message: `{"items":[
		{"id":"ctx-1","category":"Rule","content":"updated","scope":"global","provenance":["m1","m2","m2"]}
	]}`}}
	c := newTestCompactor(t, model)
	verified := compaction.CompactedContext{Messages: []compaction.CompactedMessage{
		{ID: "ctx-1", Message: Item{Category: "Rule", Text: "original", Scope: "global"}, Provenance: []compaction.MessageID{"m1"}},
	}}

	result, err := c.Compact(context.Background(), verified, []compaction.MessageWithID{
		{ID: "m2", Message: llm.NewUserMessage("update")},
	})

	require.NoError(t, err)
	require.Len(t, result.Messages, 1)
	assert.Equal(t, []compaction.MessageID{"m1", "m2"}, result.Messages[0].Provenance)
}

func TestCompact_UnchangedMatchedItemWithoutProvenancePreservesExistingOnly(t *testing.T) {
	model := &fakeLLM{response: llm.Response{Message: `{"items":[
		{"id":"ctx-1","category":"Rule","content":"must be concise","scope":"global"}
	]}`}}
	c := newTestCompactor(t, model)
	verified := compaction.CompactedContext{Messages: []compaction.CompactedMessage{
		{ID: "ctx-1", Message: Item{Category: "Rule", Text: "must be concise", Scope: "global"}, Provenance: []compaction.MessageID{"m1"}},
	}}

	result, err := c.Compact(context.Background(), verified, []compaction.MessageWithID{
		{ID: "m2", Message: llm.NewUserMessage("unrelated")},
	})

	require.NoError(t, err)
	require.Len(t, result.Messages, 1)
	assert.Equal(t, []compaction.MessageID{"m1"}, result.Messages[0].Provenance)
}

func TestCompact_UpdatedItemWithoutProvenanceDoesNotInheritIncomingIDs(t *testing.T) {
	model := &fakeLLM{response: llm.Response{Message: `{"items":[
		{"id":"ctx-1","category":"Rule","content":"updated","scope":"global"}
	]}`}}
	c := newTestCompactor(t, model)
	verified := compaction.CompactedContext{Messages: []compaction.CompactedMessage{
		{ID: "ctx-1", Message: Item{Category: "Rule", Text: "original", Scope: "global"}, Provenance: []compaction.MessageID{"m1"}},
	}}

	result, err := c.Compact(context.Background(), verified, []compaction.MessageWithID{
		{ID: "m2", Message: llm.NewUserMessage("unrelated update")},
	})

	require.NoError(t, err)
	require.Len(t, result.Messages, 1)
	assert.Equal(t, []compaction.MessageID{"m1"}, result.Messages[0].Provenance)
}

func TestCompact_NewItemWithoutProvenanceDoesNotInheritOtherProvenance(t *testing.T) {
	model := &fakeLLM{response: llm.Response{Message: `{"items":[
		{"category":"Note","content":"new","scope":"local"}
	]}`}}
	c := newTestCompactor(t, model)
	verified := compaction.CompactedContext{Messages: []compaction.CompactedMessage{
		{ID: "ctx-1", Message: Item{Category: "Rule", Text: "existing", Scope: "global"}, Provenance: []compaction.MessageID{"m1"}},
	}}

	result, err := c.Compact(context.Background(), verified, []compaction.MessageWithID{
		{ID: "m2", Message: llm.NewUserMessage("new")},
	})

	require.NoError(t, err)
	require.Len(t, result.Messages, 1)
	assert.NotEqual(t, compaction.ContextItemID("ctx-1"), result.Messages[0].ID)
	assert.Empty(t, result.Messages[0].Provenance)
}

func TestCompact_GeneratedIDAvoidsExistingContextID(t *testing.T) {
	model := &fakeLLM{response: llm.Response{Message: `{"items":[
		{"category":"Note","content":"new","scope":"local"}
	]}`}}
	c := newTestCompactor(t, model)
	verified := compaction.CompactedContext{Messages: []compaction.CompactedMessage{
		{ID: "item-1", Message: Item{Category: "Rule", Text: "existing", Scope: "global"}, Provenance: []compaction.MessageID{"m1"}},
	}}

	result, err := c.Compact(context.Background(), verified, nil)

	require.NoError(t, err)
	require.Len(t, result.Messages, 1)
	assert.Equal(t, compaction.ContextItemID("item-2"), result.Messages[0].ID)
}

func TestCompact_RejectsDuplicateCompactedItems(t *testing.T) {
	model := &fakeLLM{response: llm.Response{Message: `{"items":[
		{"category":"Note","content":"same","scope":"local"},
		{"category":"Note","content":"same","scope":"local"}
	]}`}}
	c := newTestCompactor(t, model)

	result, err := c.Compact(context.Background(), compaction.CompactedContext{}, nil)

	require.Error(t, err)
	assert.Empty(t, result.Messages)
}

func TestCompact_ParsesJSONWrappedInMarkdown(t *testing.T) {
	model := &fakeLLM{response: llm.Response{Message: "```json\n{\"items\":[{\"category\":\"Note\",\"content\":\"ship v1\",\"scope\":\"local\"}]}\n```"}}
	c := newTestCompactor(t, model)

	result, err := c.Compact(context.Background(), compaction.CompactedContext{}, nil)

	require.NoError(t, err)
	require.Len(t, result.Messages, 1)
	assert.Equal(t, Item{Category: "Note", Text: "ship v1", Scope: "local"}, result.Messages[0].Message)
}

func TestCompact_AcceptsEmptyItems(t *testing.T) {
	model := &fakeLLM{response: llm.Response{Message: `{"items":[]}`}}
	c := newTestCompactor(t, model)

	result, err := c.Compact(context.Background(), compaction.CompactedContext{}, nil)

	require.NoError(t, err)
	assert.Empty(t, result.Messages)
}

func TestCompact_RejectsInvalidResponses(t *testing.T) {
	tests := []struct {
		name     string
		response string
	}{
		{name: "empty response", response: ""},
		{name: "invalid JSON", response: "not json"},
		{name: "trailing data", response: `{"items":[]}{"items":[]}`},
		{name: "missing items field", response: `{}`},
		{name: "null items field", response: `{"items":null}`},
		{name: "items is not an array", response: `{"items":"none"}`},
		{name: "item is not an object", response: `{"items":["Note"]}`},
		{name: "missing category", response: `{"items":[{"content":"needs review","scope":"local"}]}`},
		{name: "unconfigured category", response: `{"items":[{"category":"Constraint","content":"needs review","scope":"local"}]}`},
		{name: "lowercase category", response: `{"items":[{"category":"rule","content":"needs review","scope":"local"}]}`},
		{name: "missing content", response: `{"items":[{"category":"Note","scope":"local"}]}`},
		{name: "blank content", response: `{"items":[{"category":"Note","content":"   ","scope":"local"}]}`},
		{name: "missing scope", response: `{"items":[{"category":"Note","content":"needs review"}]}`},
		{name: "unconfigured scope", response: `{"items":[{"category":"Note","content":"needs review","scope":"project"}]}`},
		{name: "unexpected top-level field", response: `{"items":[],"version":1}`},
		{name: "unexpected item field", response: `{"items":[{"category":"Note","content":"needs review","scope":"local","source":"m1"}]}`},
		{name: "mixed valid and invalid items", response: `{"items":[{"category":"Note","content":"needs review","scope":"local"},{"category":"Unknown","content":"bad","scope":"local"}]}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			model := &fakeLLM{response: llm.Response{Message: tt.response}}
			c := newTestCompactor(t, model)

			result, err := c.Compact(context.Background(), compaction.CompactedContext{}, nil)

			require.Error(t, err)
			assert.Empty(t, result.Messages)
		})
	}
}

func TestCompact_SendsConfiguredPromptAndInput(t *testing.T) {
	model := &fakeLLM{response: llm.Response{Message: `{"items":[]}`}}
	cfg := testConfig()
	c, err := New(model, cfg)
	require.NoError(t, err)
	existing := compaction.CompactedContext{Messages: []compaction.CompactedMessage{
		{ID: "ctx-1", Message: Item{Category: "Rule", Text: "must be concise", Scope: "global"}, Provenance: []compaction.MessageID{"m0"}},
	}}

	_, err = c.Compact(context.Background(), existing, []compaction.MessageWithID{
		{ID: "m1", Message: llm.NewSystemMessage("system instructions")},
		{ID: "m2", Message: llm.NewUserMessage("hello")},
		{ID: "m3", Message: llm.NewAssistantMessage("hi")},
		{ID: "m4", Message: llm.NewToolMessage("tool result", "call-1")},
	})
	require.NoError(t, err)

	require.Len(t, model.requests, 1)
	request := model.requests[0]
	require.Len(t, request.Messages, 2)
	assert.Equal(t, cfg.Prompt, request.Messages[0].Content())
	input := request.Messages[1].Content()
	assert.Contains(t, input, `## Existing context
{"items":[{"id":"ctx-1","category":"Rule","content":"must be concise","scope":"global","provenance":["m0"]}]}`)
	assert.Contains(t, input, `## New messages
[m1] system: system instructions
[m2] user: hello
[m3] assistant: hi
[m4] tool: tool result`)
}

func TestCompact_SendsResponseSchema(t *testing.T) {
	model := &fakeLLM{response: llm.Response{Message: `{"items":[]}`}}
	cfg := testConfig()
	cfg.ResponseSchema = llm.ResponseSchema{
		Name:        "custom_result",
		Description: "custom schema description",
		Schema:      json.RawMessage(`{"type":"object","properties":{"items":{"type":"array"}}}`),
		Strict:      true,
	}
	c, err := New(model, cfg)
	require.NoError(t, err)

	_, err = c.Compact(context.Background(), compaction.CompactedContext{}, nil)
	require.NoError(t, err)

	require.Len(t, model.requests, 1)
	responseSchema := model.requests[0].ResponseSchema
	require.NotNil(t, responseSchema)
	assert.Equal(t, cfg.ResponseSchema, *responseSchema)
}

func TestCompact_AcceptsNullIdentityAndProvenanceFromSchema(t *testing.T) {
	model := &fakeLLM{response: llm.Response{Message: `{"items":[
		{"id":null,"category":"Note","content":"needs review","scope":"local","provenance":null}
	]}`}}
	c := newTestCompactor(t, model)

	result, err := c.Compact(context.Background(), compaction.CompactedContext{}, nil)

	require.NoError(t, err)
	require.Len(t, result.Messages, 1)
	assert.Equal(t, compaction.ContextItemID("item-1"), result.Messages[0].ID)
	assert.Equal(t, Item{Category: "Note", Text: "needs review", Scope: "local"}, result.Messages[0].Message)
	assert.Nil(t, result.Messages[0].Provenance)
}

func TestCompact_AcceptsEmptyProvenanceArrayFromSchema(t *testing.T) {
	model := &fakeLLM{response: llm.Response{Message: `{"items":[
		{"id":null,"category":"Note","content":"needs review","scope":"local","provenance":[]}
	]}`}}
	c := newTestCompactor(t, model)

	result, err := c.Compact(context.Background(), compaction.CompactedContext{}, nil)

	require.NoError(t, err)
	require.Len(t, result.Messages, 1)
	assert.Equal(t, compaction.ContextItemID("item-1"), result.Messages[0].ID)
	assert.Nil(t, result.Messages[0].Provenance)
}

func TestCompact_SerializesEmptyExistingContextAsEmptyArray(t *testing.T) {
	model := &fakeLLM{response: llm.Response{Message: `{"items":[]}`}}
	c := newTestCompactor(t, model)

	_, err := c.Compact(context.Background(), compaction.CompactedContext{}, nil)
	require.NoError(t, err)

	assert.Equal(t, "## Existing context\n{\"items\":[]}\n\n## New messages\n", model.requests[0].Messages[1].Content())
}

func TestCompact_PropagatesLLMError(t *testing.T) {
	providerErr := errors.New("provider unavailable")
	model := &fakeLLM{err: providerErr}
	c := newTestCompactor(t, model)

	_, err := c.Compact(context.Background(), compaction.CompactedContext{}, nil)

	require.ErrorIs(t, err, providerErr)
}

func TestCompact_NilCompactorReturnsError(t *testing.T) {
	var c *Compactor

	_, err := c.Compact(context.Background(), compaction.CompactedContext{}, nil)

	require.Error(t, err)
}

func itemsOf(t *testing.T, context compaction.CompactedContext) []Item {
	t.Helper()
	items := make([]Item, 0, len(context.Messages))
	for _, message := range context.Messages {
		item, ok := message.Message.(Item)
		require.True(t, ok)
		items = append(items, item)
	}
	return items
}

func newTestCompactor(t *testing.T, model llm.Provider) *Compactor {
	t.Helper()
	c, err := New(model, testConfig())
	require.NoError(t, err)
	return c
}

func testConfig() Config {
	return Config{
		Prompt: "compact the conversation",
		ResponseSchema: llm.ResponseSchema{
			Name:        "compaction_result",
			Description: "test schema",
			Schema:      json.RawMessage(`{"type":"object"}`),
			Strict:      true,
		},
		Categories: []Category{"Rule", "Note"},
		Scopes:     []Scope{"local", "global"},
	}
}

func testConfigWith(mutate func(*Config)) Config {
	cfg := testConfig()
	mutate(&cfg)
	return cfg
}

type fakeLLM struct {
	response llm.Response
	err      error
	requests []llm.Request
}

func (f *fakeLLM) NextMessage(_ context.Context, request llm.Request) (llm.Response, error) {
	f.requests = append(f.requests, request)
	return f.response, f.err
}

func (f *fakeLLM) ContextWindow(context.Context) (int, error) {
	return 0, nil
}

func (f *fakeLLM) ReasoningOptions(context.Context) (llm.ReasoningOptions, error) {
	return llm.ReasoningOptions{}, nil
}
