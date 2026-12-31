package compaction

import (
	"context"

	"github.com/GoutamK2024/yaaa/harness/llm"
)

type Message = llm.Message

type MessageID string

type ContextItemID string

type MessageWithID struct {
	ID      MessageID
	Message Message
}

type CompactedMessage struct {
	ID         ContextItemID
	Message    Message
	Provenance []MessageID
}

type CompactedContext struct {
	Messages []CompactedMessage
}

type Compactor interface {
	Compact(
		ctx context.Context,
		verified CompactedContext,
		messages []MessageWithID,
	) (CompactedContext, error)
}
