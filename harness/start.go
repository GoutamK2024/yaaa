package harness

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/GoutamK2024/yaaa/harness/chat"
	"github.com/GoutamK2024/yaaa/harness/llm"
	"github.com/GoutamK2024/yaaa/harness/tools/registry"
	"github.com/GoutamK2024/yaaa/harness/ui"
)

type StartOptions struct {
	SystemPrompt string
	Registry     *registry.Registry
	Runner       Runner
}

func Start(ctx context.Context, opts StartOptions, provider llm.Provider) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	setupSignalHandler(cancel)

	h, err := buildHarness(ctx, opts, provider)
	if err != nil {
		return err
	}
	return h.Run(ctx)
}

func buildHarness(ctx context.Context, opts StartOptions, provider llm.Provider) (*Harness, error) {
	queue := ui.NewEventQueue(64)
	c := chat.New(queue.Emit)
	rootModel := ui.NewRootModel(queue, c.ProcessInput)

	runner := opts.Runner
	selector := rootModel

	h, err := NewHarness(ctx, c, selector, runner, provider, opts.Registry, opts.SystemPrompt)
	if err != nil {
		return nil, fmt.Errorf("initializing harness: %w", err)
	}
	return h, nil
}

func setupSignalHandler(cancel context.CancelFunc) {
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigCh
		cancel()
	}()
}
