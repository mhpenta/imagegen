package imagegen

import (
	"time"
)

// Model represents a specific image generation model.
type Model string

// ImageSize represents the output resolution for generated images.
type ImageSize string

const (
	ImageSizeHalfK ImageSize = "0.5K"
	ImageSize1K    ImageSize = "1K"
	ImageSize2K    ImageSize = "2K"
	ImageSize4K    ImageSize = "4K"
	ImageSize8K    ImageSize = "8K"
)

// OutputFormat represents the requested image output format.
type OutputFormat string

const (
	OutputFormatJPEG OutputFormat = "jpeg"
	OutputFormatPNG  OutputFormat = "png"
	OutputFormatWEBP OutputFormat = "webp"
	OutputFormatGIF  OutputFormat = "gif"
	OutputFormatSVG  OutputFormat = "svg"
)

// AspectRatio represents the aspect ratio for generated images.
type AspectRatio string

const (
	AspectRatio1x1  AspectRatio = "1:1"
	AspectRatio16x9 AspectRatio = "16:9"
	AspectRatio9x16 AspectRatio = "9:16"
	AspectRatio4x3  AspectRatio = "4:3"
	AspectRatio3x4  AspectRatio = "3:4"
	AspectRatio2x3  AspectRatio = "2:3"  // Photo portrait
	AspectRatio3x2  AspectRatio = "3:2"  // Photo landscape (35mm film ratio)
	AspectRatio4x5  AspectRatio = "4:5"  // Instagram portrait
	AspectRatio5x4  AspectRatio = "5:4"  // Large format photo
	AspectRatio21x9 AspectRatio = "21:9" // Ultrawide/cinematic
	AspectRatio1x4  AspectRatio = "1:4"
	AspectRatio4x1  AspectRatio = "4:1"
	AspectRatio1x8  AspectRatio = "1:8"
	AspectRatio8x1  AspectRatio = "8:1"
	AspectRatioAuto AspectRatio = ""
)

// GenerateConfig holds configuration options for image generation.
type GenerateConfig struct {
	// Model to use for generation (if empty, uses manager's default)
	Model Model

	// Size of the output image (0.5K, 1K, 2K, 4K, 8K)
	Size ImageSize

	// AspectRatio of the output image
	AspectRatio AspectRatio

	// Width and Height request exact output dimensions in pixels when supported.
	Width  int
	Height int

	// OutputFormat requests the generated image format when supported.
	OutputFormat OutputFormat

	// Seed requests deterministic generation when supported.
	Seed *int

	// EnableGrounding enables Google Search grounding for factual accuracy
	EnableGrounding bool

	// EnableThinking requests thought traces in responses when supported.
	// Some models may still use internal reasoning even when this is false.
	EnableThinking bool

	// Temperature controls randomness (0.0-2.0, default 1.0 for Gemini 3)
	Temperature *float32

	// SafetySettings for content filtering
	SafetySettings []SafetySetting

	// Metadata to attach to requests (for logging/tracking)
	Metadata map[string]string

	// ProviderOptions carries provider-specific options without expanding the
	// generic public API for every backend-specific control.
	ProviderOptions map[Provider]map[string]any

	// Rate Limiting & Fallback
	// WaitOnRateLimit, if true, causes the Manager to wait and retry when rate limited.
	// If false, a RateLimitError is returned immediately.
	WaitOnRateLimit bool

	// MaxWaitDuration is the maximum time to wait when WaitOnRateLimit is true.
	// Zero means no limit.
	MaxWaitDuration time.Duration
}

// WithModel returns a copy of the config with the specified model.
func (c *GenerateConfig) WithModel(model Model) *GenerateConfig {
	if c == nil {
		return &GenerateConfig{Model: model}
	}
	cX := *c
	cX.Model = model
	return &cX
}

// DefaultConfig returns a GenerateConfig with sensible defaults.
func DefaultConfig() *GenerateConfig {
	temp := float32(1.0)
	return &GenerateConfig{
		Model:          ModelDefault,
		Size:           ImageSize1K,
		AspectRatio:    AspectRatioAuto,
		EnableThinking: false,
		Temperature:    &temp,
	}
}

// DefaultConfigWithModel returns a default config with the specified model.
func DefaultConfigWithModel(model Model) *GenerateConfig {
	config := DefaultConfig()
	config.Model = model
	return config
}

// InputImage represents an image input for editing operations.
type InputImage struct {
	// Data is the raw image bytes
	Data []byte

	// MIMEType of the image (e.g., "image/jpeg", "image/png").
	// Required for both inline bytes and URI-based inputs.
	MIMEType string

	// URI is an optional URI reference (for cloud-stored images)
	URI string
}

// ImageSizeString returns the string representation for API calls.
func (s ImageSize) String() string {
	return string(s)
}

// String returns the output format string for API calls.
func (f OutputFormat) String() string {
	return string(f)
}

// AspectRatioString returns the string representation for API calls.
func (a AspectRatio) String() string {
	return string(a)
}

// String returns the model identifier.
func (m Model) String() string {
	return string(m)
}
