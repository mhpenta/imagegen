// Package main demonstrates image generation with Black Forest Labs FLUX 3.1.
package main

import (
	"context"
	"log"
	"os"

	"github.com/mhpenta/imagegen"
	"github.com/mhpenta/imagegen/provider/bfl"
)

func main() {
	ctx := context.Background()

	apiKey := os.Getenv("BFL_API_KEY")
	if apiKey == "" {
		log.Fatal("BFL_API_KEY environment variable is required")
	}

	gen, err := bfl.NewWithAPIKey(ctx, apiKey)
	if err != nil {
		log.Fatalf("Failed to create BFL provider: %v", err)
	}

	manager := imagegen.NewManager(gen, imagegen.WithDefaultModel(imagegen.ModelFlux31Image))
	defer manager.Close()

	result, err := manager.Generate(ctx, "A clean product poster with the headline 'SUMMER SALE' in crisp readable text", &imagegen.GenerateConfig{
		Model:        imagegen.ModelFlux31Image,
		Size:         imagegen.ImageSize2K,
		AspectRatio:  imagegen.AspectRatio1x1,
		OutputFormat: imagegen.OutputFormatPNG,
	})
	if err != nil {
		log.Fatalf("Failed to generate image: %v", err)
	}

	if len(result.Images) == 0 {
		log.Fatal("No images generated")
	}
	if err := os.WriteFile("flux.png", result.Images[0].Data, 0644); err != nil {
		log.Fatalf("Failed to save image: %v", err)
	}
	log.Println("Saved flux.png")
}
