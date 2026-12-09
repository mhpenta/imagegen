package imagegen

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/mhpenta/imagegen/ratelimiter"
)

func TestManager_Generate_RateLimit(t *testing.T) {
	// Setup
	mockGen := &MockImageGenerator{
		ModelsFunc: func() []ModelInfo {
			return []ModelInfo{
				{
					Name:         "test-model",
					Provider:     "test-provider",
					APIModelName: "test-model-api",
					RateLimits: RateLimits{
						TokensPerMinute:   100, // Small limit for testing
						RequestsPerMinute: 10,
					},
				},
			}
		},
		GenerateFunc: func(ctx context.Context, prompt string, config *GenerateConfig) (*GenerateResult, error) {
			return &GenerateResult{
				Images: []GeneratedImage{{Data: []byte("fake-image")}},
			}, nil
		},
	}

	manager := NewManager(mockGen)
	defer manager.Close()

	ctx := context.Background()
	prompt := "test prompt" // 11 chars -> ~3 tokens + 100 overhead = 103 tokens

	// First request should fail because 103 > 100
	// Wait, 11 chars / 4 = 2.75 -> 3 tokens. + 100 = 103.
	// Limit is 100. So it should fail immediately.

	_, err := manager.Generate(ctx, prompt, &GenerateConfig{
		Model: "test-model",
	})

	if err == nil {
		t.Error("expected rate limit error, got nil")
	} else if !IsRateLimitError(err) {
		t.Errorf("expected RateLimitError, got %T: %v", err, err)
	}

	// Now increase limit to allow it
	manager.SetRateLimiter("test-model", ratelimiter.New(200, 10))

	result, err := manager.Generate(ctx, prompt, &GenerateConfig{
		Model: "test-model",
	})
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if len(result.Images) == 0 {
		t.Error("expected images, got none")
	}
}

func TestManager_Generate_TokenEstimation(t *testing.T) {
	// This test verifies that the token estimator is actually being used
	// We do this by setting a limit that would pass with a small prompt but fail with a large one

	mockGen := &MockImageGenerator{
		ModelsFunc: func() []ModelInfo {
			return []ModelInfo{
				{
					Name:     "test-model",
					Provider: "test-provider",
				},
			}
		},
		GenerateFunc: func(ctx context.Context, prompt string, config *GenerateConfig) (*GenerateResult, error) {
			return &GenerateResult{}, nil
		},
	}

	manager := NewManager(mockGen)

	// Set a specific limiter
	// Capacity 200.
	// Overhead is 100.
	// So we have 100 tokens left for text.
	// 100 tokens * 4 chars = 400 chars.
	limiter := ratelimiter.New(200, 100)
	manager.SetRateLimiter("test-model", limiter)

	ctx := context.Background()

	// Small prompt: "hello" -> ~2 tokens + 100 = 102. Should pass (102 <= 200).
	_, err := manager.Generate(ctx, "hello", &GenerateConfig{Model: "test-model"})
	if err != nil {
		t.Errorf("small prompt failed: %v", err)
	}

	// Remaining tokens: 200 - 102 = 98.
	// Wait, we need to reset or account for consumption.
	// Let's reset the limiter for the next step to be clean.
	limiter = ratelimiter.New(200, 100)
	manager.SetRateLimiter("test-model", limiter)

	// Large prompt: 500 chars -> ~125 tokens + 100 = 225. Should fail (225 > 200).
	largePrompt := makeString(500)
	_, err = manager.Generate(ctx, largePrompt, &GenerateConfig{Model: "test-model"})
	if err == nil {
		t.Error("large prompt should have failed rate limit")
	} else if !IsRateLimitError(err) {
		t.Errorf("expected RateLimitError, got %v", err)
	}
}

func makeString(n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = 'a'
	}
	return string(b)
}

func TestManager_DefaultModelRoutesToNanoBanana3(t *testing.T) {
	called := false
	mockGen := &MockImageGenerator{
		ModelsFunc: func() []ModelInfo {
			return []ModelInfo{
				{
					Name:         string(ModelNanoBanana3),
					Provider:     "test-provider",
					APIModelName: "nb3-api-model",
				},
				{
					Name:         string(ModelNanoBanana21),
					Provider:     "test-provider",
					APIModelName: "nb21-api-model",
				},
				{
					Name:         string(ModelNanoBanana2),
					Provider:     "test-provider",
					APIModelName: "pro-api-model",
				},
			}
		},
		GenerateFunc: func(ctx context.Context, prompt string, config *GenerateConfig) (*GenerateResult, error) {
			called = true
			if config.Model != "nb3-api-model" {
				t.Fatalf("expected nb3 api model, got %q", config.Model)
			}
			return &GenerateResult{Images: []GeneratedImage{{Data: []byte("ok")}}}, nil
		},
	}

	manager := NewManager(mockGen)
	t.Cleanup(func() { _ = manager.Close() })

	if _, err := manager.Generate(context.Background(), "hello", nil); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !called {
		t.Fatal("expected generator to be called")
	}
}

func TestManager_ListActiveModelsInfoFiltersDeprecated(t *testing.T) {
	mockGen := &MockImageGenerator{
		ModelsFunc: func() []ModelInfo {
			return []ModelInfo{
				{
					Name:         "active-model",
					Provider:     "test-provider",
					APIModelName: "active-api",
				},
				{
					Name:         "old-model",
					Provider:     "test-provider",
					APIModelName: "old-api",
					Deprecated:   true,
					Deprecation: &DeprecationInfo{
						Reason:       "superseded",
						ShutdownDate: "2027-03-15",
						Replacement:  "active-model",
					},
				},
			}
		},
	}

	manager := NewManager(mockGen)
	t.Cleanup(func() { _ = manager.Close() })

	all := manager.ListModelsInfo()
	if len(all) != 2 {
		t.Fatalf("expected 2 total models, got %d", len(all))
	}

	active := manager.ListActiveModelsInfo()
	if len(active) != 1 || active[0].Name != "active-model" {
		t.Fatalf("expected only active-model, got %+v", active)
	}
}

func TestPricing_EstimateCostFromUsageFallsBackToPerImageCost(t *testing.T) {
	p := Pricing{ImageGenerationCost: 0.03}
	got := p.EstimateCostFromUsage(&UsageMetadata{ImageCount: 2})
	if got != 0.06 {
		t.Fatalf("expected 0.06, got %v", got)
	}
}

func TestManager_WithProviderRegistersAdditionalProvider(t *testing.T) {
	defaultGen := &MockImageGenerator{
		ModelsFunc: func() []ModelInfo {
			return []ModelInfo{
				{
					Name:         "default-model",
					Provider:     "default-provider",
					APIModelName: "default-api-model",
					Capabilities: ModelCapabilities{
						SupportsTextToImage: true,
					},
				},
			}
		},
		GenerateFunc: func(ctx context.Context, prompt string, config *GenerateConfig) (*GenerateResult, error) {
			return nil, errors.New("default provider should not be called")
		},
	}

	additionalCalled := false
	additionalGen := &MockImageGenerator{
		ModelsFunc: func() []ModelInfo {
			return []ModelInfo{
				{
					Name:         "additional-model",
					Provider:     "additional-provider",
					APIModelName: "additional-api-model",
					Capabilities: ModelCapabilities{
						SupportsTextToImage: true,
					},
				},
			}
		},
		GenerateFunc: func(ctx context.Context, prompt string, config *GenerateConfig) (*GenerateResult, error) {
			additionalCalled = true
			if config.Model != "additional-api-model" {
				t.Fatalf("expected additional api model, got %q", config.Model)
			}
			return &GenerateResult{Images: []GeneratedImage{{Data: []byte("ok")}}}, nil
		},
	}

	manager := NewManager(defaultGen, WithProvider(additionalGen))
	t.Cleanup(func() { _ = manager.Close() })

	result, err := manager.Generate(context.Background(), "hello", &GenerateConfig{Model: "additional-model"})
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}
	if !additionalCalled {
		t.Fatal("expected additional provider to be called")
	}
	if got := string(result.Images[0].Data); got != "ok" {
		t.Fatalf("image data = %q", got)
	}
}

func TestManager_Generate_ValidatesModelConstraints(t *testing.T) {
	called := false
	mockGen := &MockImageGenerator{
		ModelsFunc: func() []ModelInfo {
			return []ModelInfo{
				{
					Name:         "test-model",
					Provider:     "test-provider",
					APIModelName: "test-model-api",
					Capabilities: ModelCapabilities{
						SupportsTextToImage: true,
					},
					ImageConstraints: ImageConstraints{
						SupportedSizes: []ImageSize{ImageSize1K},
					},
				},
			}
		},
		GenerateFunc: func(ctx context.Context, prompt string, config *GenerateConfig) (*GenerateResult, error) {
			called = true
			return &GenerateResult{}, nil
		},
	}

	manager := NewManager(mockGen)
	t.Cleanup(func() { _ = manager.Close() })

	_, err := manager.Generate(context.Background(), "hello", &GenerateConfig{
		Model: "test-model",
		Size:  ImageSize2K,
	})
	if err == nil {
		t.Fatal("expected constraint validation error")
	}
	if !errors.Is(err, ErrUnsupportedModelConstraint) {
		t.Fatalf("expected ErrUnsupportedModelConstraint, got %v", err)
	}
	if called {
		t.Fatal("generator should not be called when config is invalid")
	}
}

func TestManager_Generate_ValidatesUnsupportedFeatures(t *testing.T) {
	called := false
	mockGen := &MockImageGenerator{
		ModelsFunc: func() []ModelInfo {
			return []ModelInfo{
				{
					Name:         "test-model",
					Provider:     "test-provider",
					APIModelName: "test-model-api",
					Capabilities: ModelCapabilities{
						SupportsTextToImage: true,
						SupportsGrounding:   false,
					},
				},
			}
		},
		GenerateFunc: func(ctx context.Context, prompt string, config *GenerateConfig) (*GenerateResult, error) {
			called = true
			return &GenerateResult{}, nil
		},
	}

	manager := NewManager(mockGen)
	t.Cleanup(func() { _ = manager.Close() })

	_, err := manager.Generate(context.Background(), "hello", &GenerateConfig{
		Model:           "test-model",
		EnableGrounding: true,
	})
	if err == nil {
		t.Fatal("expected unsupported feature error")
	}
	if !errors.Is(err, ErrUnsupportedModelFeature) {
		t.Fatalf("expected ErrUnsupportedModelFeature, got %v", err)
	}
	if called {
		t.Fatal("generator should not be called when feature is unsupported")
	}
}

func TestManager_Generate_WaitOnRateLimitUsesWaitAndConsume(t *testing.T) {
	waitCalled := false
	limiter := &mockLimiter{
		waitAndConsumeFunc: func(ctx context.Context, tokens int, maxWait time.Duration) error {
			waitCalled = true
			if maxWait != 150*time.Millisecond {
				t.Fatalf("expected maxWait=150ms, got %v", maxWait)
			}
			return nil
		},
	}

	called := false
	mockGen := &MockImageGenerator{
		ModelsFunc: func() []ModelInfo {
			return []ModelInfo{
				{
					Name:         "test-model",
					Provider:     "test-provider",
					APIModelName: "test-model-api",
					Capabilities: ModelCapabilities{
						SupportsTextToImage: true,
					},
				},
			}
		},
		GenerateFunc: func(ctx context.Context, prompt string, config *GenerateConfig) (*GenerateResult, error) {
			called = true
			return &GenerateResult{}, nil
		},
	}

	manager := NewManager(mockGen)
	manager.SetRateLimiter("test-model", limiter)
	t.Cleanup(func() { _ = manager.Close() })

	_, err := manager.Generate(context.Background(), "hello", &GenerateConfig{
		Model:           "test-model",
		WaitOnRateLimit: true,
		MaxWaitDuration: 150 * time.Millisecond,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !waitCalled {
		t.Fatal("expected WaitAndConsume to be called")
	}
	if !called {
		t.Fatal("expected generator to be called")
	}
}

func TestManager_SetLoggerNilFallsBackToDefault(t *testing.T) {
	mockGen := &MockImageGenerator{
		ModelsFunc: func() []ModelInfo {
			return []ModelInfo{
				{
					Name:         "test-model",
					Provider:     "test-provider",
					APIModelName: "test-model-api",
					Capabilities: ModelCapabilities{
						SupportsTextToImage: true,
					},
				},
			}
		},
		GenerateFunc: func(ctx context.Context, prompt string, config *GenerateConfig) (*GenerateResult, error) {
			return &GenerateResult{}, nil
		},
	}

	manager := NewManager(mockGen)
	manager.SetLogger(nil)
	t.Cleanup(func() { _ = manager.Close() })

	if _, err := manager.Generate(context.Background(), "hello", &GenerateConfig{Model: "test-model"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

type mockLimiter struct {
	tryConsumeFunc     func(numTokens int) bool
	timeUntilFunc      func(tokens int) time.Duration
	waitAndConsumeFunc func(ctx context.Context, tokens int, maxWait time.Duration) error
}

func (m *mockLimiter) TryConsume(numTokens int) bool {
	if m.tryConsumeFunc != nil {
		return m.tryConsumeFunc(numTokens)
	}
	return true
}

func (m *mockLimiter) TimeUntilAvailable(tokens int) time.Duration {
	if m.timeUntilFunc != nil {
		return m.timeUntilFunc(tokens)
	}
	return 0
}

func (m *mockLimiter) WaitAndConsume(ctx context.Context, tokens int, maxWait time.Duration) error {
	if m.waitAndConsumeFunc != nil {
		return m.waitAndConsumeFunc(ctx, tokens, maxWait)
	}
	return nil
}
