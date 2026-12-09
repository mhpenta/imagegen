package imagegen

// ModelCapabilities describes what features a model supports.
type ModelCapabilities struct {
	// Generation modes
	SupportsTextToImage  bool
	SupportsImageEditing bool
	SupportsMultiImage   bool // Multiple input images for editing
	SupportsConversation bool
	SupportsStreaming    bool

	// Features
	SupportsGrounding bool // Google Search grounding
	SupportsThinking  bool // Reasoning/thinking mode

	// Limits
	MaxInputImages  int // Max images per request (e.g., 14 for Gemini)
	MaxOutputImages int // Max images generated per request
}

// RateLimits defines rate limiting parameters for a model.
type RateLimits struct {
	TokensPerMinute   int
	RequestsPerMinute int
	TokensPerDay      int // 0 = unlimited
}

// Pricing defines cost information for a model.
type Pricing struct {
	InputTokensPerMillion  float64
	OutputTokensPerMillion float64
	ImageGenerationCost    float64 // Per image (if applicable)
}

// EstimateCost calculates the estimated cost in USD for a request.
func (p Pricing) EstimateCost(inputTokens, outputTokens int) float64 {
	inputCost := float64(inputTokens) * p.InputTokensPerMillion / 1_000_000
	outputCost := float64(outputTokens) * p.OutputTokensPerMillion / 1_000_000
	return inputCost + outputCost
}

// EstimateCostFromUsage calculates the estimated cost from UsageMetadata.
// If token usage is zero and ImageGenerationCost is configured, it falls back
// to per-image pricing.
func (p Pricing) EstimateCostFromUsage(usage *UsageMetadata) float64 {
	if usage == nil {
		return 0
	}
	cost := p.EstimateCost(usage.PromptTokens, usage.CandidatesTokens)
	if cost == 0 && p.ImageGenerationCost > 0 && usage.ImageCount > 0 {
		return p.ImageGenerationCost * float64(usage.ImageCount)
	}
	return cost
}

// DeprecationInfo describes why a model is deprecated and how to migrate.
type DeprecationInfo struct {
	Reason       string // Human-readable deprecation details
	ShutdownDate string // Scheduled shutdown date (YYYY-MM-DD), if announced
	Replacement  Model  // Recommended replacement model, if applicable
}

// ImageConstraints defines supported image configurations for a model.
type ImageConstraints struct {
	SupportedAspectRatios []AspectRatio
	SupportedSizes        []ImageSize
}

// ModelInfo contains complete metadata for a model.
type ModelInfo struct {
	// Identity
	Name         string   // Public model name (e.g., "nano-banana-3")
	Provider     Provider // Which provider serves this model
	APIModelName string   // Actual API name (e.g., "gemini-nano-banana-3")

	// Lifecycle
	Deprecated  bool             // True if the upstream provider has deprecated this model
	Deprecation *DeprecationInfo // Optional details about deprecation and migration

	// Capabilities
	Capabilities ModelCapabilities

	// Constraints
	ContextLength    int
	ImageConstraints ImageConstraints

	// Rate Limits
	RateLimits RateLimits

	// Pricing
	Pricing Pricing
}

// IsDeprecated reports whether the model is marked as deprecated.
func (m ModelInfo) IsDeprecated() bool {
	return m.Deprecated || m.Deprecation != nil
}
