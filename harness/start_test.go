package harness

import (
	"context"
	"errors"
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
	provider := &errorReasoningOptionsProvider{err: errors.New("provider error")}

	_, err := buildHarness(context.Background(), StartOptions{Registry: testRegistry()}, provider)

	require.Error(t, err)
}

func TestCreateLLM_MissingAPIKeyReturnsError(t *testing.T) {
	t.Setenv("SARVAM_API_KEY", "")

	_, err := createLLM()

	require.Error(t, err)
}

func TestCreateLLM_WithAPIKeyReturnsProvider(t *testing.T) {
	t.Setenv("SARVAM_API_KEY", "test-key")

	provider, err := createLLM()

	require.NoError(t, err)
	assert.NotNil(t, provider)
}

func TestStart_MissingAPIKeyReturnsError(t *testing.T) {
	t.Setenv("SARVAM_API_KEY", "")

	err := Start(StartOptions{Registry: testRegistry()})

	require.Error(t, err)
}
