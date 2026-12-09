package gemini

import "github.com/mhpenta/imagegen"

// NanoBanana3Info is the model info for Nano Banana 3.
//
// Official model: gemini-nano-banana-3 (released December 2026).
// Flagship Google image generation and multi-turn editing model with native
// alpha transparency, layer decomposition, and 1K-8K resolution support.
var NanoBanana3Info = imagegen.ModelInfo{
	Name:         string(imagegen.ModelNanoBanana3),
	Provider:     imagegen.ProviderGeminiAPI,
	APIModelName: APIModelNanoBanana3,

	Capabilities: imagegen.ModelCapabilities{
		SupportsTextToImage:  true,
		SupportsImageEditing: true,
		SupportsMultiImage:   true,
		SupportsConversation: true,
		SupportsStreaming:    false,
		SupportsGrounding:    true,
		SupportsThinking:     true,
		MaxInputImages:       14,
		MaxOutputImages:      4,
	},

	ContextLength: 131072, // 131K tokens

	ImageConstraints: imagegen.ImageConstraints{
		SupportedAspectRatios: []imagegen.AspectRatio{
			imagegen.AspectRatio1x1,
			imagegen.AspectRatio16x9,
			imagegen.AspectRatio9x16,
			imagegen.AspectRatio4x3,
			imagegen.AspectRatio3x4,
			imagegen.AspectRatio2x3,
			imagegen.AspectRatio3x2,
			imagegen.AspectRatio4x5,
			imagegen.AspectRatio5x4,
			imagegen.AspectRatio21x9,
			imagegen.AspectRatio1x4,
			imagegen.AspectRatio4x1,
			imagegen.AspectRatio1x8,
			imagegen.AspectRatio8x1,
		},
		SupportedSizes: []imagegen.ImageSize{
			imagegen.ImageSize1K,
			imagegen.ImageSize2K,
			imagegen.ImageSize4K,
			imagegen.ImageSize8K,
		},
	},

	RateLimits: imagegen.RateLimits{
		TokensPerMinute:   4000000,
		RequestsPerMinute: 360,
		TokensPerDay:      1000000000,
	},

	// Pricing as of December 2026.
	// Image output is priced at ~$30/million tokens (~$0.0336 1K, ~$0.0504 2K, ~$0.113 4K, ~$0.340 8K).
	Pricing: imagegen.Pricing{
		InputTokensPerMillion:  1.50,
		OutputTokensPerMillion: 7.50,
	},
}

// NanoBanana21Info is the model info for Nano Banana 2.1.
//
// Official model: gemini-nano-banana-2.1.
// Recommended workhorse model for image generation and multi-turn editing.
var NanoBanana21Info = imagegen.ModelInfo{
	Name:         string(imagegen.ModelNanoBanana21),
	Provider:     imagegen.ProviderGeminiAPI,
	APIModelName: APIModelNanoBanana21,

	Capabilities: imagegen.ModelCapabilities{
		SupportsTextToImage:  true,
		SupportsImageEditing: true,
		SupportsMultiImage:   true,
		SupportsConversation: true,
		SupportsStreaming:    false,
		SupportsGrounding:    true,
		SupportsThinking:     true,
		MaxInputImages:       14,
		MaxOutputImages:      4,
	},

	ContextLength: 131072, // 131K tokens

	ImageConstraints: imagegen.ImageConstraints{
		SupportedAspectRatios: []imagegen.AspectRatio{
			imagegen.AspectRatio1x1,
			imagegen.AspectRatio16x9,
			imagegen.AspectRatio9x16,
			imagegen.AspectRatio4x3,
			imagegen.AspectRatio3x4,
			imagegen.AspectRatio2x3,
			imagegen.AspectRatio3x2,
			imagegen.AspectRatio4x5,
			imagegen.AspectRatio5x4,
			imagegen.AspectRatio21x9,
			imagegen.AspectRatio1x4,
			imagegen.AspectRatio4x1,
			imagegen.AspectRatio1x8,
			imagegen.AspectRatio8x1,
		},
		SupportedSizes: []imagegen.ImageSize{
			imagegen.ImageSize1K,
			imagegen.ImageSize2K,
			imagegen.ImageSize4K,
		},
	},

	RateLimits: imagegen.RateLimits{
		TokensPerMinute:   4000000,
		RequestsPerMinute: 360,
		TokensPerDay:      1000000000,
	},

	// Pricing as of November 2026.
	// Image output is priced at ~$30/million tokens (~$0.0336 1K, ~$0.0504 2K, ~$0.113 4K).
	Pricing: imagegen.Pricing{
		InputTokensPerMillion:  1.50,
		OutputTokensPerMillion: 7.50,
	},
}

// NanoBanana2LiteInfo is the model info for Nano Banana 2 Lite.
//
// Official model: Gemini 3.1 Flash-Lite Image (gemini-3.1-flash-lite-image).
// Fastest, lowest-cost Gemini image model and recommended replacement for gemini-2.5-flash-image.
var NanoBanana2LiteInfo = imagegen.ModelInfo{
	Name:         string(imagegen.ModelNanoBanana2Lite),
	Provider:     imagegen.ProviderGeminiAPI,
	APIModelName: APIModelNanoBanana2Lite,

	Capabilities: imagegen.ModelCapabilities{
		SupportsTextToImage:  true,
		SupportsImageEditing: true,
		SupportsMultiImage:   true,
		SupportsConversation: true,
		SupportsStreaming:    false,
		SupportsGrounding:    false,
		SupportsThinking:     true,
		MaxInputImages:       14,
		MaxOutputImages:      4,
	},

	ContextLength: 65536, // 65K tokens

	ImageConstraints: imagegen.ImageConstraints{
		SupportedAspectRatios: []imagegen.AspectRatio{
			imagegen.AspectRatio1x1,
			imagegen.AspectRatio16x9,
			imagegen.AspectRatio9x16,
			imagegen.AspectRatio4x3,
			imagegen.AspectRatio3x4,
			imagegen.AspectRatio2x3,
			imagegen.AspectRatio3x2,
			imagegen.AspectRatio4x5,
			imagegen.AspectRatio5x4,
			imagegen.AspectRatio21x9,
			imagegen.AspectRatio1x4,
			imagegen.AspectRatio4x1,
			imagegen.AspectRatio1x8,
			imagegen.AspectRatio8x1,
		},
		SupportedSizes: []imagegen.ImageSize{
			imagegen.ImageSize1K,
		},
	},

	RateLimits: imagegen.RateLimits{
		TokensPerMinute:   4000000,
		RequestsPerMinute: 500,
		TokensPerDay:      1000000000,
	},

	// Pricing as of November 2026.
	// Image output is priced at ~$30/million tokens (~$0.0336 per 1K image).
	Pricing: imagegen.Pricing{
		InputTokensPerMillion:  0.25,
		OutputTokensPerMillion: 1.50,
	},
}

// NanoBanana2Info is the model info for Gemini 3 Pro Image (nano-banana-2).
//
// Nano Banana Pro (official name: Gemini 3 Pro Image) is Google DeepMind's
// image generation and editing model, built on Gemini 3 Pro.
var NanoBanana2Info = imagegen.ModelInfo{
	Name:         "nano-banana-2",
	Provider:     imagegen.ProviderGeminiAPI,
	APIModelName: APIModelNanoBanana2,

	Capabilities: imagegen.ModelCapabilities{
		SupportsTextToImage:  true,
		SupportsImageEditing: true,
		SupportsMultiImage:   true,
		SupportsConversation: true,
		SupportsStreaming:    false,
		SupportsGrounding:    true,
		SupportsThinking:     true,
		MaxInputImages:       14,
		MaxOutputImages:      4,
	},

	ContextLength: 65536,

	ImageConstraints: imagegen.ImageConstraints{
		SupportedAspectRatios: []imagegen.AspectRatio{
			imagegen.AspectRatio1x1,
			imagegen.AspectRatio16x9,
			imagegen.AspectRatio9x16,
			imagegen.AspectRatio4x3,
			imagegen.AspectRatio3x4,
			imagegen.AspectRatio2x3,
			imagegen.AspectRatio3x2,
			imagegen.AspectRatio4x5,
			imagegen.AspectRatio5x4,
			imagegen.AspectRatio21x9,
		},
		SupportedSizes: []imagegen.ImageSize{
			imagegen.ImageSize1K,
			imagegen.ImageSize2K,
			imagegen.ImageSize4K,
		},
	},

	RateLimits: imagegen.RateLimits{
		TokensPerMinute:   4000000,
		RequestsPerMinute: 360,
		TokensPerDay:      1000000000,
	},

	// Pricing as of June 2026.
	// Image output is priced at ~$120/million tokens.
	// Approximate costs: 4K image ~$0.24, 1K/2K image ~$0.134.
	Pricing: imagegen.Pricing{
		InputTokensPerMillion:  2.00,
		OutputTokensPerMillion: 12.00,
	},
}

// NanoBanana2FlashInfo is the model info for Nano Banana 2.
//
// Official model: Gemini 3.1 Flash Image (gemini-3.1-flash-image).
// Deprecated: superseded by NanoBanana3Info and NanoBanana21Info.
var NanoBanana2FlashInfo = imagegen.ModelInfo{
	Name:         string(imagegen.ModelNanoBanana2Flash),
	Provider:     imagegen.ProviderGeminiAPI,
	APIModelName: APIModelNanoBanana2Flash,
	Deprecated:   true,
	Deprecation: &imagegen.DeprecationInfo{
		Reason:      "Superseded by gemini-nano-banana-3 and gemini-nano-banana-2.1",
		Replacement: imagegen.ModelNanoBanana3,
	},

	Capabilities: imagegen.ModelCapabilities{
		SupportsTextToImage:  true,
		SupportsImageEditing: true,
		SupportsMultiImage:   true,
		SupportsConversation: true,
		SupportsStreaming:    false,
		SupportsGrounding:    true,
		SupportsThinking:     true,
		MaxInputImages:       14,
		MaxOutputImages:      4,
	},

	ContextLength: 131072, // 131K tokens (Gemini API model card)

	ImageConstraints: imagegen.ImageConstraints{
		SupportedAspectRatios: []imagegen.AspectRatio{
			imagegen.AspectRatio1x1,
			imagegen.AspectRatio16x9,
			imagegen.AspectRatio9x16,
			imagegen.AspectRatio4x3,
			imagegen.AspectRatio3x4,
			imagegen.AspectRatio2x3,
			imagegen.AspectRatio3x2,
			imagegen.AspectRatio4x5,
			imagegen.AspectRatio5x4,
			imagegen.AspectRatio21x9,
			imagegen.AspectRatio1x4,
			imagegen.AspectRatio4x1,
			imagegen.AspectRatio1x8,
			imagegen.AspectRatio8x1,
		},
		SupportedSizes: []imagegen.ImageSize{
			imagegen.ImageSizeHalfK,
			imagegen.ImageSize1K,
			imagegen.ImageSize2K,
			imagegen.ImageSize4K,
		},
	},

	RateLimits: imagegen.RateLimits{
		TokensPerMinute:   4000000,
		RequestsPerMinute: 360,
		TokensPerDay:      1000000000,
	},

	// Pricing as of June 2026.
	// Image output is priced at ~$60/million tokens.
	Pricing: imagegen.Pricing{
		InputTokensPerMillion:  0.50,
		OutputTokensPerMillion: 3.00,
	},
}

// NanoBanana1Info is the model info for Gemini 2.5 Flash Image (nano-banana-1).
//
// Deprecated: scheduled for shutdown on March 15, 2027. Migrate to NanoBanana2LiteInfo.
var NanoBanana1Info = imagegen.ModelInfo{
	Name:         string(imagegen.ModelNanoBanana1),
	Provider:     imagegen.ProviderGeminiAPI,
	APIModelName: APIModelNanoBanana1,
	Deprecated:   true,
	Deprecation: &imagegen.DeprecationInfo{
		Reason:       "Scheduled for shutdown on March 15, 2027",
		ShutdownDate: "2027-03-15",
		Replacement:  imagegen.ModelNanoBanana2Lite,
	},

	Capabilities: imagegen.ModelCapabilities{
		SupportsTextToImage:  true,
		SupportsImageEditing: true,
		SupportsMultiImage:   true,
		SupportsConversation: true,
		SupportsStreaming:    false,
		SupportsGrounding:    true,
		SupportsThinking:     true,
		MaxInputImages:       14, // Practical limit
		MaxOutputImages:      4,
	},

	ContextLength: 1048576, // 1M tokens

	ImageConstraints: imagegen.ImageConstraints{
		SupportedAspectRatios: []imagegen.AspectRatio{
			imagegen.AspectRatio1x1,
			imagegen.AspectRatio16x9,
			imagegen.AspectRatio9x16,
			imagegen.AspectRatio4x3,
			imagegen.AspectRatio3x4,
			imagegen.AspectRatio2x3,
			imagegen.AspectRatio3x2,
			imagegen.AspectRatio4x5,
			imagegen.AspectRatio5x4,
			imagegen.AspectRatio21x9,
		},

		// Flash Image only supports ~1024px output (1K)
		SupportedSizes: []imagegen.ImageSize{
			imagegen.ImageSize1K,
		},
	},

	RateLimits: imagegen.RateLimits{
		TokensPerMinute:   4000000,
		RequestsPerMinute: 500, // ~500 RPM for Tier 1
		TokensPerDay:      1000000000,
	},

	Pricing: imagegen.Pricing{
		InputTokensPerMillion:  0.15,
		OutputTokensPerMillion: 0.60,
	},
}
