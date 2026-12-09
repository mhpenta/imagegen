// Package main demonstrates image generation with OpenAI GPT Image 2.6.
package main

import (
	"context"
	"log"
	"os"

	"github.com/mhpenta/imagegen"
	"github.com/mhpenta/imagegen/provider/openai"
)

func main() {
	ctx := context.Background()

	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		log.Fatal("OPENAI_API_KEY environment variable is required")
	}

	gen, err := openai.NewWithAPIKey(ctx, apiKey)
	if err != nil {
		log.Fatalf("Failed to create OpenAI provider: %v", err)
	}

	manager := imagegen.NewManager(gen, imagegen.WithDefaultModel(imagegen.ModelGPTImage26Sunburst))
	defer manager.Close()

	result, err := manager.Generate(ctx, "A minimalist architectural poster with crisp typography reading 'OPEN STUDIO'", &imagegen.GenerateConfig{
		Model:        imagegen.ModelGPTImage26Sunburst,
		Size:         imagegen.ImageSize1K,
		AspectRatio:  imagegen.AspectRatio3x2,
		OutputFormat: imagegen.OutputFormatPNG,
		ProviderOptions: map[imagegen.Provider]map[string]any{
			imagegen.ProviderOpenAI: {
				"quality":    "high",
				"complexity": "high",
			},
		},
	})
	if err != nil {
		log.Fatalf("Failed to generate image: %v", err)
	}

	if len(result.Images) == 0 {
		log.Fatal("No images generated")
	}
	if err := os.WriteFile("openai.png", result.Images[0].Data, 0644); err != nil {
		log.Fatalf("Failed to save image: %v", err)
	}
	log.Println("Saved openai.png")
}
