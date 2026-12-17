package harness

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBuildHarness_ReturnsHarness(t *testing.T) {
	h, err := buildHarness(context.Background(), StartOptions{Registry: testRegistry()}, &stubProvider{response: "ok"})

	require.NoError(t, err)
	assert.NotNil(t, h)
}

func TestBuildHarness_ProviderErrorReturnsError(t *testing.T) {
	provider := &errorReasoningOptionsProvider{err: assert.AnError}

	_, err := buildHarness(context.Background(), StartOptions{Registry: testRegistry()}, provider)

	require.Error(t, err)
}

func TestStart_Success(t *testing.T) {
	provider := &stubProvider{response: "ok"}
	runner := &fakeRunner{}
	err := Start(context.Background(), StartOptions{Registry: testRegistry(), Runner: runner}, provider)

	require.NoError(t, err)
}

func TestStart_ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	provider := &stubProvider{response: "ok"}
	runner := &fakeRunner{}
	err := Start(ctx, StartOptions{Registry: testRegistry(), Runner: runner}, provider)

	assert.ErrorIs(t, err, context.Canceled)
}
