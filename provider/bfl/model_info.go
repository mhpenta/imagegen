package bfl

import "github.com/mhpenta/imagegen"

const (
	APIModelFlux31Image     = "flux-3.1-image"
	APIModelFlux3Image      = "flux-3-image"
	APIModelFlux3ImageKlein = "flux-3-image-klein"
	APIModelFlux2Max        = "flux-2-max"
	APIModelFlux2Pro        = "flux-2-pro"
	APIModelFlux2Flex       = "flux-2-flex"
	APIModelFlux2Klein4B    = "flux-2-klein-4b"
	APIModelFlux2Klein9B    = "flux-2-klein-9b"

	// APIModelFlux2ProPreview is the preview endpoint for FLUX.2 Pro.
	// Deprecated: preview tag superseded by APIModelFlux31Image and APIModelFlux2Pro.
	APIModelFlux2ProPreview = "flux-2-pro-preview"

	// APIModelFlux2Klein9BPreview is the preview endpoint for FLUX.2 Klein 9B.
	// Deprecated: preview tag superseded by APIModelFlux3ImageKlein and APIModelFlux2Klein9B.
	APIModelFlux2Klein9BPreview = "flux-2-klein-9b-preview"
)

// Flux31ImageInfo is the model info for FLUX 3.1 Image (flux-3.1-image).
// Released December 2026. Supports "quality" ($0.030 at 1MP) and "fast" ($0.015 at 1MP) modes.
var Flux31ImageInfo = imagegen.ModelInfo{
	Name:         string(imagegen.ModelFlux31Image),
	Provider:     imagegen.ProviderBFLAPI,
	APIModelName: APIModelFlux31Image,
	Capabilities: imagegen.ModelCapabilities{
		SupportsTextToImage:  true,
		SupportsImageEditing: true,
		SupportsMultiImage:   true,
		SupportsGrounding:    true,
		MaxInputImages:       10,
		MaxOutputImages:      1,
	},
	ContextLength: 32768,
	ImageConstraints: imagegen.ImageConstraints{
		SupportedSizes: []imagegen.ImageSize{
			imagegen.ImageSize1K,
			imagegen.ImageSize2K,
			imagegen.ImageSize4K,
		},
	},
	Pricing: imagegen.Pricing{
		ImageGenerationCost: 0.030,
	},
}

// Flux3ImageInfo is the model info for FLUX 3 Image (flux-3-image).
// Pricing as of November 2026: 768sq $0.041, 1k $0.048, 1.5k $0.070, 2k $0.100, 4k $0.607.
var Flux3ImageInfo = imagegen.ModelInfo{
	Name:         string(imagegen.ModelFlux3Image),
	Provider:     imagegen.ProviderBFLAPI,
	APIModelName: APIModelFlux3Image,
	Capabilities: imagegen.ModelCapabilities{
		SupportsTextToImage:  true,
		SupportsImageEditing: true,
		SupportsMultiImage:   true,
		SupportsGrounding:    true,
		MaxInputImages:       10,
		MaxOutputImages:      1,
	},
	ContextLength: 32768,
	ImageConstraints: imagegen.ImageConstraints{
		SupportedSizes: []imagegen.ImageSize{
			imagegen.ImageSize1K,
			imagegen.ImageSize2K,
			imagegen.ImageSize4K,
		},
	},
	Pricing: imagegen.Pricing{
		ImageGenerationCost: 0.048,
	},
}

// Flux3ImageKleinInfo is the model info for FLUX 3 Image Klein (flux-3-image-klein).
// Pricing as of November 2026: 768sq $0.008, 1k $0.009, 1.5k $0.011, 2k $0.014, 4k $0.036.
var Flux3ImageKleinInfo = imagegen.ModelInfo{
	Name:         string(imagegen.ModelFlux3ImageKlein),
	Provider:     imagegen.ProviderBFLAPI,
	APIModelName: APIModelFlux3ImageKlein,
	Capabilities: imagegen.ModelCapabilities{
		SupportsTextToImage:  true,
		SupportsImageEditing: true,
		SupportsMultiImage:   true,
		MaxInputImages:       10,
		MaxOutputImages:      1,
	},
	ContextLength: 32768,
	ImageConstraints: imagegen.ImageConstraints{
		SupportedSizes: []imagegen.ImageSize{
			imagegen.ImageSize1K,
			imagegen.ImageSize2K,
			imagegen.ImageSize4K,
		},
	},
	Pricing: imagegen.Pricing{
		ImageGenerationCost: 0.009,
	},
}

var Flux2MaxInfo = imagegen.ModelInfo{
	Name:         string(imagegen.ModelFlux2Max),
	Provider:     imagegen.ProviderBFLAPI,
	APIModelName: APIModelFlux2Max,
	Capabilities: imagegen.ModelCapabilities{
		SupportsTextToImage:  true,
		SupportsImageEditing: true,
		SupportsMultiImage:   true,
		SupportsGrounding:    true,
		MaxInputImages:       8,
		MaxOutputImages:      1,
	},
	ContextLength: 32768,
	Pricing: imagegen.Pricing{
		ImageGenerationCost: 0.07,
	},
}

var Flux2ProInfo = imagegen.ModelInfo{
	Name:         string(imagegen.ModelFlux2Pro),
	Provider:     imagegen.ProviderBFLAPI,
	APIModelName: APIModelFlux2Pro,
	Capabilities: imagegen.ModelCapabilities{
		SupportsTextToImage:  true,
		SupportsImageEditing: true,
		SupportsMultiImage:   true,
		MaxInputImages:       8,
		MaxOutputImages:      1,
	},
	ContextLength: 32768,
	Pricing: imagegen.Pricing{
		ImageGenerationCost: 0.03,
	},
}

// Flux2ProPreviewInfo is the model info for FLUX.2 Pro Preview.
// Deprecated: preview tag superseded by Flux31ImageInfo and Flux2ProInfo.
var Flux2ProPreviewInfo = imagegen.ModelInfo{
	Name:         string(imagegen.ModelFlux2ProPreview),
	Provider:     imagegen.ProviderBFLAPI,
	APIModelName: APIModelFlux2ProPreview,
	Deprecated:   true,
	Deprecation: &imagegen.DeprecationInfo{
		Reason:      "Preview endpoint superseded by flux-3.1-image and flux-2-pro",
		Replacement: imagegen.ModelFlux31Image,
	},
	Capabilities: imagegen.ModelCapabilities{
		SupportsTextToImage:  true,
		SupportsImageEditing: true,
		SupportsMultiImage:   true,
		MaxInputImages:       8,
		MaxOutputImages:      1,
	},
	ContextLength: 32768,
	Pricing: imagegen.Pricing{
		ImageGenerationCost: 0.03,
	},
}

var Flux2FlexInfo = imagegen.ModelInfo{
	Name:         string(imagegen.ModelFlux2Flex),
	Provider:     imagegen.ProviderBFLAPI,
	APIModelName: APIModelFlux2Flex,
	Capabilities: imagegen.ModelCapabilities{
		SupportsTextToImage:  true,
		SupportsImageEditing: true,
		SupportsMultiImage:   true,
		MaxInputImages:       8,
		MaxOutputImages:      1,
	},
	ContextLength: 32768,
	Pricing: imagegen.Pricing{
		ImageGenerationCost: 0.05,
	},
}

var Flux2Klein4BInfo = imagegen.ModelInfo{
	Name:         string(imagegen.ModelFlux2Klein4B),
	Provider:     imagegen.ProviderBFLAPI,
	APIModelName: APIModelFlux2Klein4B,
	Capabilities: imagegen.ModelCapabilities{
		SupportsTextToImage:  true,
		SupportsImageEditing: true,
		SupportsMultiImage:   true,
		MaxInputImages:       4,
		MaxOutputImages:      1,
	},
	ContextLength: 32768,
	Pricing: imagegen.Pricing{
		ImageGenerationCost: 0.014,
	},
}

var Flux2Klein9BInfo = imagegen.ModelInfo{
	Name:         string(imagegen.ModelFlux2Klein9B),
	Provider:     imagegen.ProviderBFLAPI,
	APIModelName: APIModelFlux2Klein9B,
	Capabilities: imagegen.ModelCapabilities{
		SupportsTextToImage:  true,
		SupportsImageEditing: true,
		SupportsMultiImage:   true,
		MaxInputImages:       8,
		MaxOutputImages:      1,
	},
	ContextLength: 32768,
	Pricing: imagegen.Pricing{
		ImageGenerationCost: 0.015,
	},
}

// Flux2Klein9BPreviewInfo is the model info for FLUX.2 Klein 9B Preview.
// Deprecated: preview tag superseded by Flux3ImageKleinInfo and Flux2Klein9BInfo.
var Flux2Klein9BPreviewInfo = imagegen.ModelInfo{
	Name:         string(imagegen.ModelFlux2Klein9BPreview),
	Provider:     imagegen.ProviderBFLAPI,
	APIModelName: APIModelFlux2Klein9BPreview,
	Deprecated:   true,
	Deprecation: &imagegen.DeprecationInfo{
		Reason:      "Preview endpoint superseded by flux-3-image-klein and flux-2-klein-9b",
		Replacement: imagegen.ModelFlux3ImageKlein,
	},
	Capabilities: imagegen.ModelCapabilities{
		SupportsTextToImage:  true,
		SupportsImageEditing: true,
		SupportsMultiImage:   true,
		MaxInputImages:       8,
		MaxOutputImages:      1,
	},
	ContextLength: 32768,
	Pricing: imagegen.Pricing{
		ImageGenerationCost: 0.015,
	},
}
