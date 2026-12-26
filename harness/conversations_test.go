package harness

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/GoutamK2024/yaaa/harness/llm"
)

func TestMemory_AllMessages(t *testing.T) {
	m := &Conversations{}
	require.Nil(t, m.AllMessages())

	m.AppendUserMessage("hello")
	require.Len(t, m.AllMessages(), 1)
	require.Equal(t, "hello", m.AllMessages()[0].Content())
}

func TestMemory_AppendUserMessage(t *testing.T) {
	m := &Conversations{}
	m.AppendUserMessage("hello")
	require.Len(t, m.AllMessages(), 1)
	require.Equal(t, "hello", m.AllMessages()[0].Content())
}

func TestMemory_AppendAssistantMessage(t *testing.T) {
	m := &Conversations{}
	m.AppendAssistantMessage("hi")
	require.Len(t, m.AllMessages(), 1)
	require.Equal(t, "hi", m.AllMessages()[0].Content())
}

func TestMemory_AppendAssistantMessage_WithToolCalls(t *testing.T) {
	m := &Conversations{}
	tc := llm.ToolCall{Name: "test", CallID: "1", Arguments: nil}
	m.AppendAssistantMessage("hi", tc)
	require.Len(t, m.AllMessages(), 1)
	msg := m.AllMessages()[0]
	require.Equal(t, "hi", msg.Content())
	require.Len(t, msg.(interface{ ToolCalls() []llm.ToolCall }).ToolCalls(), 1)
}

func TestMemory_Reset(t *testing.T) {
	m := &Conversations{}
	m.AppendUserMessage("hello")
	m.AppendAssistantMessage("hi")
	m.Reset()
	require.Nil(t, m.AllMessages())
}

func TestMemory_Pop(t *testing.T) {
	m := &Conversations{}
	m.AppendUserMessage("hello")
	m.AppendAssistantMessage("hi")
	require.Len(t, m.AllMessages(), 2)

	m.Pop()
	require.Len(t, m.AllMessages(), 1)
	require.Equal(t, "hello", m.AllMessages()[0].Content())

	m.Pop()
	require.Len(t, m.AllMessages(), 0)

	m.Pop()
	require.Empty(t, m.AllMessages())
}

func TestMemory_BuildRequestMessages(t *testing.T) {
	m := &Conversations{}
	m.AppendUserMessage("first")
	m.AppendAssistantMessage("response")

	userMsg := llm.NewUserMessage("second")
	all := m.AllMessages()
	reqMessages := make([]llm.Message, len(all)+1)
	copy(reqMessages, all)
	reqMessages[len(all)] = userMsg

	require.Len(t, reqMessages, 3)
	require.Equal(t, "first", reqMessages[0].Content())
	require.Equal(t, "response", reqMessages[1].Content())
	require.Equal(t, "second", reqMessages[2].Content())

	require.Len(t, m.AllMessages(), 2)
}
