package compactor

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/GoutamK2024/yaaa/harness/compaction"
	"github.com/GoutamK2024/yaaa/harness/llm"
)

const maxValidationAttempts = 3

type Category string

type Scope string

type Item struct {
	Category Category `json:"category"`
	Text     string   `json:"content"`
	Scope    Scope    `json:"scope"`
}

func (i Item) Content() string { return i.Text }

type Config struct {
	Prompt                       string
	ResponseSchema               llm.ResponseSchema
	Categories                   []Category
	Scopes                       []Scope
	AllowAssistantOnlyProvenance []Category
}

type Compactor struct {
	model                        llm.Provider
	prompt                       string
	categories                   map[Category]struct{}
	scopes                       map[Scope]struct{}
	allowAssistantOnlyProvenance map[Category]struct{}
	responseSchema               llm.ResponseSchema
}

var _ compaction.Compactor = (*Compactor)(nil)

func New(model llm.Provider, cfg Config) (*Compactor, error) {
	if model == nil {
		return nil, errors.New("compactor requires an LLM")
	}
	if strings.TrimSpace(cfg.Prompt) == "" {
		return nil, errors.New("compactor prompt must not be empty")
	}
	if strings.TrimSpace(cfg.ResponseSchema.Name) == "" {
		return nil, errors.New("compactor response schema name must not be empty")
	}
	if len(cfg.ResponseSchema.Schema) == 0 {
		return nil, errors.New("compactor response schema must not be empty")
	}
	if !json.Valid(cfg.ResponseSchema.Schema) {
		return nil, errors.New("compactor response schema must be valid JSON")
	}
	categories, err := buildSet(cfg.Categories, "category")
	if err != nil {
		return nil, err
	}
	scopes, err := buildSet(cfg.Scopes, "scope")
	if err != nil {
		return nil, err
	}
	allowAssistantOnly := make(map[Category]struct{}, len(cfg.AllowAssistantOnlyProvenance))
	for _, category := range cfg.AllowAssistantOnlyProvenance {
		if _, ok := categories[category]; !ok {
			return nil, fmt.Errorf("assistant-only provenance category %q is not configured", category)
		}
		allowAssistantOnly[category] = struct{}{}
	}
	return &Compactor{
		model:                        model,
		prompt:                       cfg.Prompt,
		categories:                   categories,
		scopes:                       scopes,
		allowAssistantOnlyProvenance: allowAssistantOnly,
		responseSchema:               cfg.ResponseSchema,
	}, nil
}

func (c *Compactor) Compact(ctx context.Context, verified compaction.CompactedContext, messages []compaction.MessageWithID) (compaction.CompactedContext, error) {
	if c == nil || c.model == nil {
		return compaction.CompactedContext{}, errors.New("compactor has no LLM")
	}
	if err := validateContext(verified); err != nil {
		return compaction.CompactedContext{}, err
	}
	if err := validateMessages(messages); err != nil {
		return compaction.CompactedContext{}, err
	}
	if len(messages) == 0 && len(verified.Messages) > 0 {
		return verified, nil
	}

	input, err := buildInput(verified, messages)
	if err != nil {
		return compaction.CompactedContext{}, err
	}

	var lastValidationErr error
	for attempt := 0; attempt < maxValidationAttempts; attempt++ {
		attemptInput := input
		if lastValidationErr != nil {
			attemptInput += fmt.Sprintf("\n\n## Validation retry\nYour previous response was invalid: %v\nReturn a corrected JSON response that matches the schema and fixes this error without explanations.", lastValidationErr)
		}
		response, err := c.model.NextMessage(ctx, llm.Request{
			Messages: []llm.Message{
				llm.NewSystemMessage(c.prompt),
				llm.NewUserMessage(attemptInput),
			},
			ReasoningEffort: llm.ReasoningEffort("none"),
			ResponseSchema:  &c.responseSchema,
		})
		if err != nil {
			return compaction.CompactedContext{}, fmt.Errorf("calling compactor LLM: %w", err)
		}

		result, err := c.parseResult(response.Message, verified, messages)
		if err == nil {
			return result, nil
		}
		lastValidationErr = err
	}
	return compaction.CompactedContext{}, lastValidationErr
}

func buildSet[T ~string](values []T, kind string) (map[T]struct{}, error) {
	if len(values) == 0 {
		return nil, fmt.Errorf("compactor requires at least one %s", kind)
	}
	set := make(map[T]struct{}, len(values))
	for _, value := range values {
		if strings.TrimSpace(string(value)) == "" {
			return nil, fmt.Errorf("compactor %s must not be blank", kind)
		}
		if _, exists := set[value]; exists {
			return nil, fmt.Errorf("duplicate compactor %s %q", kind, value)
		}
		set[value] = struct{}{}
	}
	return set, nil
}

func validateContext(verified compaction.CompactedContext) error {
	seenIDs := make(map[compaction.ContextItemID]struct{}, len(verified.Messages))
	for i, message := range verified.Messages {
		if message.ID == "" {
			return fmt.Errorf("invalid verified context message %d: empty id", i)
		}
		if _, exists := seenIDs[message.ID]; exists {
			return fmt.Errorf("invalid verified context message %d: duplicate id %q", i, message.ID)
		}
		seenIDs[message.ID] = struct{}{}
		if _, err := itemFromMessage(message.Message); err != nil {
			return fmt.Errorf("invalid verified context message %d: %w", i, err)
		}
		for j, sourceID := range message.Provenance {
			if sourceID == "" {
				return fmt.Errorf("invalid verified context message %d: empty provenance id at index %d", i, j)
			}
		}
	}
	return nil
}

func validateMessages(messages []compaction.MessageWithID) error {
	seenIDs := make(map[compaction.MessageID]struct{}, len(messages))
	for i, message := range messages {
		if message.ID == "" {
			return fmt.Errorf("invalid new message %d: empty id", i)
		}
		if _, exists := seenIDs[message.ID]; exists {
			return fmt.Errorf("invalid new message %d: duplicate id %q", i, message.ID)
		}
		seenIDs[message.ID] = struct{}{}
		if message.Message == nil {
			return fmt.Errorf("invalid new message %d: nil message", i)
		}
	}
	return nil
}

func itemFromMessage(message compaction.Message) (Item, error) {
	switch item := message.(type) {
	case Item:
		return item, nil
	case *Item:
		if item == nil {
			return Item{}, errors.New("nil compacted item")
		}
		return *item, nil
	default:
		return Item{}, fmt.Errorf("unsupported compacted message type %T", message)
	}
}

type inputContext struct {
	Items []inputContextItem `json:"items"`
}

type inputContextItem struct {
	ID         compaction.ContextItemID `json:"id"`
	Category   Category                 `json:"category"`
	Content    string                   `json:"content"`
	Scope      Scope                    `json:"scope"`
	Provenance []compaction.MessageID   `json:"provenance"`
}

func buildInput(verified compaction.CompactedContext, messages []compaction.MessageWithID) (string, error) {
	existing := inputContext{Items: make([]inputContextItem, 0, len(verified.Messages))}
	for _, message := range verified.Messages {
		item, err := itemFromMessage(message.Message)
		if err != nil {
			return "", err
		}
		provenance := append([]compaction.MessageID(nil), message.Provenance...)
		if provenance == nil {
			provenance = []compaction.MessageID{}
		}
		existing.Items = append(existing.Items, inputContextItem{
			ID:         message.ID,
			Category:   item.Category,
			Content:    item.Text,
			Scope:      item.Scope,
			Provenance: provenance,
		})
	}
	existingJSON, err := json.Marshal(existing)
	if err != nil {
		return "", fmt.Errorf("encoding existing context: %w", err)
	}

	var b strings.Builder
	b.WriteString("## Existing context\n")
	b.Write(existingJSON)
	b.WriteString("\n\n## New messages\n")
	for _, message := range messages {
		fmt.Fprintf(&b, "[%s] %s: %s\n", message.ID, roleOf(message.Message), message.Message.Content())
	}
	return b.String(), nil
}

func roleOf(message compaction.Message) string {
	switch message.(type) {
	case *llm.SystemMessage:
		return "system"
	case *llm.UserMessage:
		return "user"
	case *llm.AssistantMessage:
		return "assistant"
	case *llm.ToolMessage:
		return "tool"
	default:
		return "unknown"
	}
}

type rawResult struct {
	Items   *[]rawItem   `json:"items"`
	Removed []rawRemoved `json:"removed"`
}

type rawRemoved struct {
	ID     compaction.ContextItemID `json:"id"`
	Reason string                   `json:"reason"`
}

type rawItem struct {
	ID         compaction.ContextItemID `json:"id"`
	Category   Category                 `json:"category"`
	Content    string                   `json:"content"`
	Scope      Scope                    `json:"scope"`
	Message    *rawItemMessage          `json:"message"`
	Provenance *[]compaction.MessageID  `json:"provenance"`
}

type rawItemMessage struct {
	Category Category `json:"category"`
	Content  string   `json:"content"`
	Scope    Scope    `json:"scope"`
}

type itemKey struct {
	Category Category
	Text     string
	Scope    Scope
}

func (c *Compactor) parseResult(raw string, verified compaction.CompactedContext, messages []compaction.MessageWithID) (compaction.CompactedContext, error) {
	if strings.TrimSpace(raw) == "" {
		return compaction.CompactedContext{}, errors.New("decoding compaction response: empty response")
	}

	decoder := json.NewDecoder(strings.NewReader(extractJSONObject(raw)))
	decoder.DisallowUnknownFields()

	var parsed rawResult
	if err := decoder.Decode(&parsed); err != nil {
		return compaction.CompactedContext{}, fmt.Errorf("decoding compaction response: %w", err)
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return compaction.CompactedContext{}, errors.New("decoding compaction response: trailing data")
	}
	if parsed.Items == nil {
		return compaction.CompactedContext{}, errors.New("decoding compaction response: missing required field \"items\"")
	}
	if len(*parsed.Items) == 0 && hasSubstantiveUserMessage(messages) {
		return compaction.CompactedContext{}, errors.New("invalid items: empty items array when new user messages contain substantive content")
	}

	existingByID := make(map[compaction.ContextItemID]compaction.CompactedMessage, len(verified.Messages))
	existingByKey := make(map[itemKey]compaction.ContextItemID)
	ambiguousKeys := make(map[itemKey]struct{})
	reservedIDs := make(map[compaction.ContextItemID]struct{}, len(verified.Messages))
	knownOrigins := make(map[compaction.MessageID]struct{})

	for _, message := range verified.Messages {
		existingByID[message.ID] = message
		reservedIDs[message.ID] = struct{}{}
		item, err := itemFromMessage(message.Message)
		if err != nil {
			return compaction.CompactedContext{}, err
		}
		key := itemKey{Category: item.Category, Text: item.Text, Scope: item.Scope}
		if _, exists := existingByKey[key]; exists {
			ambiguousKeys[key] = struct{}{}
		} else {
			existingByKey[key] = message.ID
		}
		for _, sourceID := range message.Provenance {
			knownOrigins[sourceID] = struct{}{}
		}
	}
	messageRoles := make(map[compaction.MessageID]string, len(messages))
	for _, message := range messages {
		knownOrigins[message.ID] = struct{}{}
		messageRoles[message.ID] = roleOf(message.Message)
	}
	removedIDs := make(map[compaction.ContextItemID]struct{}, len(parsed.Removed))
	for i, removed := range parsed.Removed {
		if _, ok := existingByID[removed.ID]; !ok {
			return compaction.CompactedContext{}, fmt.Errorf("invalid removed item %d: unknown existing context item id %q", i, removed.ID)
		}
		if _, duplicate := removedIDs[removed.ID]; duplicate {
			return compaction.CompactedContext{}, fmt.Errorf("invalid removed item %d: duplicate removed context item id %q", i, removed.ID)
		}
		if strings.TrimSpace(removed.Reason) == "" {
			return compaction.CompactedContext{}, fmt.Errorf("invalid removed item %d: empty removal reason for context item id %q", i, removed.ID)
		}
		removedIDs[removed.ID] = struct{}{}
	}
	usedOutputIDs := make(map[compaction.ContextItemID]struct{}, len(*parsed.Items))
	outputKeys := make(map[itemKey]struct{}, len(*parsed.Items))
	outputMessages := make([]compaction.CompactedMessage, 0, len(*parsed.Items))
	retainedExistingIDs := make(map[compaction.ContextItemID]struct{}, len(verified.Messages))
	for i, rawItem := range *parsed.Items {
		category, content, scope := rawItem.Category, rawItem.Content, rawItem.Scope
		if rawItem.Message != nil {
			if category != "" || content != "" || scope != "" {
				return compaction.CompactedContext{}, fmt.Errorf("invalid item %d: mix of flat and nested item fields", i)
			}
			category = rawItem.Message.Category
			content = rawItem.Message.Content
			scope = rawItem.Message.Scope
		}
		if _, ok := c.categories[category]; !ok {
			return compaction.CompactedContext{}, fmt.Errorf("invalid item %d: unknown category %q", i, category)
		}
		if _, ok := c.scopes[scope]; !ok {
			return compaction.CompactedContext{}, fmt.Errorf("invalid item %d: unknown scope %q", i, scope)
		}
		content = strings.TrimSpace(content)
		if content == "" {
			return compaction.CompactedContext{}, fmt.Errorf("invalid item %d: empty content", i)
		}
		item := Item{Category: category, Text: content, Scope: scope}

		id := rawItem.ID
		var matched *compaction.CompactedMessage
		if id != "" {
			if existing, ok := existingByID[id]; ok {
				if _, duplicate := usedOutputIDs[id]; duplicate {
					return compaction.CompactedContext{}, fmt.Errorf("invalid item %d: duplicate context item id %q", i, id)
				}
				matched = &existing
			} else {
				id = ""
			}
		}
		if matched == nil {
			key := itemKey{Category: item.Category, Text: item.Text, Scope: item.Scope}
			if _, ambiguous := ambiguousKeys[key]; !ambiguous {
				if existingID, ok := existingByKey[key]; ok {
					if _, alreadyUsed := usedOutputIDs[existingID]; !alreadyUsed {
						existing := existingByID[existingID]
						id = existingID
						matched = &existing
					}
				}
			}
		}
		if rawItem.Provenance != nil {
			for _, sourceID := range *rawItem.Provenance {
				if _, ok := knownOrigins[sourceID]; !ok {
					return compaction.CompactedContext{}, fmt.Errorf("invalid item %d: unknown provenance message id %q", i, sourceID)
				}
			}
			if _, allowed := c.allowAssistantOnlyProvenance[category]; !allowed {
				hasKnownUser, hasKnownNonUser := false, false
				for _, sourceID := range *rawItem.Provenance {
					role, ok := messageRoles[sourceID]
					if !ok {
						continue
					}
					if role == "user" {
						hasKnownUser = true
					} else {
						hasKnownNonUser = true
					}
				}
				if hasKnownNonUser && !hasKnownUser {
					if matched != nil {
						usedOutputIDs[matched.ID] = struct{}{}
						retainedExistingIDs[matched.ID] = struct{}{}
						outputMessages = append(outputMessages, *matched)
					}
					continue
				}
			}
		}
		if matched == nil {
			id = newContextItemID(reservedIDs)
		}
		usedOutputIDs[id] = struct{}{}

		key := itemKey{Category: item.Category, Text: item.Text, Scope: item.Scope}
		if _, duplicate := outputKeys[key]; duplicate {
			return compaction.CompactedContext{}, fmt.Errorf("invalid item %d: duplicate compacted item", i)
		}
		outputKeys[key] = struct{}{}

		var provenance []compaction.MessageID
		if matched != nil {
			provenance = append(provenance, matched.Provenance...)
			retainedExistingIDs[matched.ID] = struct{}{}
		}
		if rawItem.Provenance != nil {
			provenance = append(provenance, (*rawItem.Provenance)...)
		}

		outputMessages = append(outputMessages, compaction.CompactedMessage{
			ID:         id,
			Message:    item,
			Provenance: dedupeMessageIDs(provenance),
		})
	}
	if len(outputMessages) == 0 && hasSubstantiveUserMessage(messages) {
		return compaction.CompactedContext{}, errors.New("invalid items: no valid items retained from substantive new user messages")
	}
	for id := range removedIDs {
		if _, retained := retainedExistingIDs[id]; retained {
			return compaction.CompactedContext{}, fmt.Errorf("invalid removed item: context item id %q is both retained and removed", id)
		}
	}
	for _, existing := range verified.Messages {
		if _, retained := retainedExistingIDs[existing.ID]; retained {
			continue
		}
		if _, removed := removedIDs[existing.ID]; removed {
			continue
		}
		return compaction.CompactedContext{}, fmt.Errorf("invalid context accounting: existing context item id %q is neither retained nor explicitly removed", existing.ID)
	}
	return compaction.CompactedContext{Messages: outputMessages}, nil
}

func hasSubstantiveUserMessage(messages []compaction.MessageWithID) bool {
	for _, message := range messages {
		if roleOf(message.Message) != "user" {
			continue
		}
		if len(strings.Fields(message.Message.Content())) >= 4 {
			return true
		}
	}
	return false
}

func newContextItemID(reserved map[compaction.ContextItemID]struct{}) compaction.ContextItemID {
	for n := 1; ; n++ {
		id := compaction.ContextItemID(fmt.Sprintf("item-%d", n))
		if _, exists := reserved[id]; exists {
			continue
		}
		reserved[id] = struct{}{}
		return id
	}
}

func dedupeMessageIDs(ids []compaction.MessageID) []compaction.MessageID {
	if len(ids) == 0 {
		return nil
	}
	seen := make(map[compaction.MessageID]struct{}, len(ids))
	result := make([]compaction.MessageID, 0, len(ids))
	for _, id := range ids {
		if _, exists := seen[id]; exists {
			continue
		}
		seen[id] = struct{}{}
		result = append(result, id)
	}
	return result
}

func extractJSONObject(raw string) string {
	start := strings.Index(raw, "{")
	end := strings.LastIndex(raw, "}")
	if start == -1 || end == -1 || end < start {
		return raw
	}
	return raw[start : end+1]
}
