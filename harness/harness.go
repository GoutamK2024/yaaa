package harness

import (
	"context"
	"fmt"
	"os"
	"strings"

	"ai_agent/harness/llm"
	"golang.org/x/term"
)

func Start(ctx context.Context, l llm.LLM) error {
	oldState, err := term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		return fmt.Errorf("failed to set raw mode: %w", err)
	}
	defer term.Restore(int(os.Stdin.Fd()), oldState)

	fmt.Println("Chat started. Press Ctrl+C to exit.")
	fmt.Println("Shift+Enter for new line, Enter to send.")
	fmt.Println()

	var input strings.Builder
	for {
		fmt.Print("> ")
		input.Reset()

		for {
			b := make([]byte, 3)
			n, err := os.Stdin.Read(b)
			if err != nil {
				return err
			}
			if n == 0 {
				continue
			}

			if b[0] == 3 {
				fmt.Println("\nGoodbye!")
				return nil
			}

			if b[0] == '\r' || b[0] == '\n' {
				if len(b) >= 2 && (b[1] == '\r' || b[1] == '\n') {
					input.WriteByte('\n')
					continue
				}
				fmt.Println()
				break
			}

			if b[0] == 27 && n >= 3 && b[1] == 91 {
				continue
			}

			input.Write(b[:n])
			fmt.Print(string(b[:n]))
		}

		text := strings.TrimSpace(input.String())
		if text == "" {
			continue
		}

		req := llm.Request{
			Messages: []llm.Message{
				llm.NewUserMessage(text),
			},
		}

		resp, err := l.NextMessage(ctx, req)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			continue
		}

		if resp.Message != "" {
			fmt.Printf("Assistant: %s\n", resp.Message)
		}
		for _, tc := range resp.ToolCalls {
			fmt.Printf("Tool call: %s\n", tc.Name)
		}
		fmt.Println()
	}
}
