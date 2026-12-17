package harness

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"

	"ai_agent/harness/chat"
	"ai_agent/harness/llm"
	toolspkg "ai_agent/harness/tools"
	"ai_agent/harness/ui"
	"ai_agent/llm/sarvam"
)

type StartOptions struct {
	SystemPrompt string
	Registry     *toolspkg.Registry
}

func Start(opts StartOptions) error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	setupSignalHandler(cancel)

	llmClient, err := createLLM()
	if err != nil {
		return err
	}

	h, err := buildHarness(ctx, opts, llmClient)
	if err != nil {
		return err
	}
	return h.Run(ctx)
}

func buildHarness(ctx context.Context, opts StartOptions, provider llm.Provider) (*Harness, error) {
	queue := ui.NewEventQueue(64)
	c := chat.New(queue.Emit)
	rootModel := ui.NewRootModel(queue, c.ProcessInput)

	h, err := NewHarness(ctx, c, rootModel, rootModel, provider, opts.Registry, opts.SystemPrompt)
	if err != nil {
		return nil, fmt.Errorf("initializing harness: %w", err)
	}
	return h, nil
}

func createLLM() (llm.Provider, error) {
	_ = godotenv.Load()

	apiKey := os.Getenv("SARVAM_API_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("SARVAM_API_KEY not set in .env")
	}

	return sarvam.New(apiKey), nil
}

func setupSignalHandler(cancel context.CancelFunc) {
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigCh
		cancel()
	}()
}
