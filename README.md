# imagegen

Go library for AI image generation with provider-based model routing.

## Installation

```bash
go get github.com/mhpenta/imagegen
```

## Supported Providers & Models

### Google Gemini (`provider/gemini`)
- **`nano-banana-3`** (`gemini-nano-banana-3`) — default; flagship image generation & multi-turn editing (1K–8K)
- **`nano-banana-2.1`** (`gemini-nano-banana-2.1`) — workhorse image generation & editing (1K–4K)
- **`nano-banana-2-lite`** (`gemini-3.1-flash-lite-image`) — lowest-latency, lowest-cost (1K)
- **`nano-banana-2`** (`gemini-3-pro-image`) — Nano Banana Pro (1K–4K)
- **`nano-banana-2-flash`** (`gemini-3.1-flash-image`) — *deprecated* (superseded by `nano-banana-3` / `nano-banana-2.1`)
- **`nano-banana-1`** (`gemini-2.5-flash-image`) — *deprecated* (shutdown March 15, 2027; migrate to `nano-banana-2-lite`)

### OpenAI (`provider/openai`)
- **`gpt-image-2.6-sunburst`** (`gpt-image-2.6-sunburst`) — provider default; high-fidelity generation, markup-guided editing, PNG/JPEG/WEBP/GIF/SVG
- **`gpt-image-2.6-flare`** (`gpt-image-2.6-flare`) — fast, low-latency generation & editing
- **`gpt-image-2`** (`gpt-image-2`) — *deprecated* (shutdown February 10, 2027; migrate to `gpt-image-2.6-sunburst` or `gpt-image-2.6-flare`)

### Black Forest Labs (`provider/bfl`)
- **`flux-3.1-image`** (`flux-3.1-image`) — provider default; supports `quality` and `fast` modes, up to 10 references, 1K–4K
- **`flux-3-image`** (`flux-3-image`) — FLUX 3 Image (1K–4K)
- **`flux-3-image-klein`** (`flux-3-image-klein`) — fast distilled / open-weights FLUX 3 variant
- **`flux-2-pro`**, **`flux-2-max`**, **`flux-2-flex`**, **`flux-2-klein-9b`**, **`flux-2-klein-4b`** — FLUX.2 production snapshots
- **`flux-2-pro-preview`**, **`flux-2-klein-9b-preview`** — *deprecated* preview endpoints

## Usage

```go
gen, _ := gemini.NewWithAPIKey(ctx, os.Getenv("GEMINI_API_KEY"))
manager := imagegen.NewManager(gen)
defer manager.Close()

result, _ := manager.Generate(ctx, "A sunset over mountains", nil)
os.WriteFile("output.png", result.Images[0].Data, 0644)
```

## Multiple Providers

```go
geminiGen, _ := gemini.NewWithAPIKey(ctx, os.Getenv("GEMINI_API_KEY"))
openaiGen, _ := openai.NewWithAPIKey(ctx, os.Getenv("OPENAI_API_KEY"))
bflGen, _ := bfl.NewWithAPIKey(ctx, os.Getenv("BFL_API_KEY"))

manager := imagegen.NewManager(geminiGen, imagegen.WithProviders(openaiGen, bflGen))
defer manager.Close()

// OpenAI GPT Image 2.6 Sunburst
openaiRes, _ := manager.Generate(ctx, "A poster with crisp readable text", &imagegen.GenerateConfig{
	Model:        imagegen.ModelGPTImage26Sunburst,
	Size:         imagegen.ImageSize1K,
	AspectRatio:  imagegen.AspectRatio3x2,
	OutputFormat: imagegen.OutputFormatPNG,
	ProviderOptions: map[imagegen.Provider]map[string]any{
		imagegen.ProviderOpenAI: {"quality": "high"},
	},
})
os.WriteFile("openai.png", openaiRes.Images[0].Data, 0644)

// Black Forest Labs FLUX 3.1 Image
bflRes, _ := manager.Generate(ctx, "An architectural blue-hour photograph", &imagegen.GenerateConfig{
	Model:        imagegen.ModelFlux31Image,
	Size:         imagegen.ImageSize2K,
	AspectRatio:  imagegen.AspectRatio21x9,
	OutputFormat: imagegen.OutputFormatPNG,
	ProviderOptions: map[imagegen.Provider]map[string]any{
		imagegen.ProviderBFLAPI: {"mode": "quality"},
	},
})
os.WriteFile("flux.png", bflRes.Images[0].Data, 0644)
```

## License

MIT
