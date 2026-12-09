package openai

import "github.com/mhpenta/imagegen"

// Model name constants - the actual OpenAI API model IDs.
//
// Note: Legacy dall-e-2 and dall-e-3 were shut down on May 12, 2026, and
// gpt-image-1, gpt-image-1-mini, gpt-image-1.5, and chatgpt-image-latest
// were shut down on December 1, 2026.
const (
	// APIModelGPTImage26Sunburst is OpenAI's flagship high-fidelity image model (GPT Image 2.6 Sunburst).
	APIModelGPTImage26Sunburst = "gpt-image-2.6-sunburst"

	// APIModelGPTImage26Flare is OpenAI's fast, low-latency image model (GPT Image 2.6 Flare).
	APIModelGPTImage26Flare = "gpt-image-2.6-flare"

	// APIModelGPTImage2 is OpenAI's previous-generation GPT Image 2 model.
	// Deprecated: scheduled for shutdown on February 10, 2027; migrate to APIModelGPTImage26Sunburst or APIModelGPTImage26Flare.
	APIModelGPTImage2 = "gpt-image-2"
)

var gptImage26AspectRatios = []imagegen.AspectRatio{
	imagegen.AspectRatio1x1,
	imagegen.AspectRatio3x2,
	imagegen.AspectRatio2x3,
	imagegen.AspectRatio4x3,
	imagegen.AspectRatio3x4,
	imagegen.AspectRatio4x5,
	imagegen.AspectRatio5x4,
	imagegen.AspectRatio16x9,
	imagegen.AspectRatio9x16,
	imagegen.AspectRatio21x9,
}

// GPTImage26SunburstInfo is the model info for OpenAI GPT Image 2.6 Sunburst.
//
// Optimized for high-detail compositions, dense typography, markup-guided edits,
// and strict character/brand consistency across edits.
var GPTImage26SunburstInfo = imagegen.ModelInfo{
	Name:         string(imagegen.ModelGPTImage26Sunburst),
	Provider:     imagegen.ProviderOpenAI,
	APIModelName: APIModelGPTImage26Sunburst,

	Capabilities: imagegen.ModelCapabilities{
		SupportsTextToImage:  true,
		SupportsImageEditing: true,
		SupportsMultiImage:   true,
		SupportsConversation: false,
		SupportsStreaming:    false,
		SupportsGrounding:    false,
		SupportsThinking:     false,
		MaxInputImages:       16,
		MaxOutputImages:      10,
	},

	ContextLength: 32000,

	ImageConstraints: imagegen.ImageConstraints{
		SupportedAspectRatios: gptImage26AspectRatios,
		SupportedSizes: []imagegen.ImageSize{
			imagegen.ImageSize1K,
			imagegen.ImageSize2K,
			imagegen.ImageSize4K,
		},
	},

	// Pricing as of December 2026:
	// Text input: $5.00/M tokens, image input: $8.00/M tokens, image output: $30.00/M tokens.
	Pricing: imagegen.Pricing{
		InputTokensPerMillion:  5.00,
		OutputTokensPerMillion: 30.00,
	},
}

// GPTImage26FlareInfo is the model info for OpenAI GPT Image 2.6 Flare.
//
// Optimized for rapid iteration and low-latency generation/editing.
var GPTImage26FlareInfo = imagegen.ModelInfo{
	Name:         string(imagegen.ModelGPTImage26Flare),
	Provider:     imagegen.ProviderOpenAI,
	APIModelName: APIModelGPTImage26Flare,

	Capabilities: imagegen.ModelCapabilities{
		SupportsTextToImage:  true,
		SupportsImageEditing: true,
		SupportsMultiImage:   true,
		SupportsConversation: false,
		SupportsStreaming:    false,
		SupportsGrounding:    false,
		SupportsThinking:     false,
		MaxInputImages:       16,
		MaxOutputImages:      10,
	},

	ContextLength: 32000,

	ImageConstraints: imagegen.ImageConstraints{
		SupportedAspectRatios: gptImage26AspectRatios,
		SupportedSizes: []imagegen.ImageSize{
			imagegen.ImageSize1K,
			imagegen.ImageSize2K,
			imagegen.ImageSize4K,
		},
	},

	// Pricing as of December 2026:
	// Text input: $5.00/M tokens, image input: $8.00/M tokens, image output: $30.00/M tokens.
	Pricing: imagegen.Pricing{
		InputTokensPerMillion:  5.00,
		OutputTokensPerMillion: 30.00,
	},
}

// GPTImage2Info is the model info for OpenAI GPT Image 2.
//
// Deprecated: scheduled for shutdown on February 10, 2027. Migrate to GPTImage26SunburstInfo or GPTImage26FlareInfo.
var GPTImage2Info = imagegen.ModelInfo{
	Name:         string(imagegen.ModelGPTImage2),
	Provider:     imagegen.ProviderOpenAI,
	APIModelName: APIModelGPTImage2,
	Deprecated:   true,
	Deprecation: &imagegen.DeprecationInfo{
		Reason:       "Scheduled for shutdown on February 10, 2027",
		ShutdownDate: "2027-02-10",
		Replacement:  imagegen.ModelGPTImage26Sunburst,
	},

	Capabilities: imagegen.ModelCapabilities{
		SupportsTextToImage:  true,
		SupportsImageEditing: true,
		SupportsMultiImage:   true,
		SupportsConversation: false,
		SupportsStreaming:    false,
		SupportsGrounding:    false,
		SupportsThinking:     false,
		MaxInputImages:       16,
		MaxOutputImages:      10,
	},

	ContextLength: 32000,

	ImageConstraints: imagegen.ImageConstraints{
		SupportedAspectRatios: []imagegen.AspectRatio{
			imagegen.AspectRatio1x1,
			imagegen.AspectRatio3x2,
			imagegen.AspectRatio2x3,
		},
		SupportedSizes: []imagegen.ImageSize{
			imagegen.ImageSize1K,
		},
	},

	Pricing: imagegen.Pricing{
		InputTokensPerMillion:  5.00,
		OutputTokensPerMillion: 30.00,
	},
}
