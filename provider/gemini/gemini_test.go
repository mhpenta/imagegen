package gemini

import (
	"testing"

	"github.com/mhpenta/imagegen"
)

func TestInputImageToPart_InlineData(t *testing.T) {
	part, err := inputImageToPart(imagegen.InputImage{
		Data:     []byte("image-bytes"),
		MIMEType: "image/png",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if part == nil || part.InlineData == nil {
		t.Fatal("expected inline data part")
	}
	if part.InlineData.MIMEType != "image/png" {
		t.Fatalf("expected image/png, got %s", part.InlineData.MIMEType)
	}
}

func TestInputImageToPart_URI(t *testing.T) {
	part, err := inputImageToPart(imagegen.InputImage{
		URI:      "gs://bucket/image.png",
		MIMEType: "image/png",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if part == nil || part.FileData == nil {
		t.Fatal("expected file data part")
	}
	if part.FileData.FileURI != "gs://bucket/image.png" {
		t.Fatalf("unexpected file uri: %s", part.FileData.FileURI)
	}
}

func TestInputImageToPart_URIRequiresMIME(t *testing.T) {
	_, err := inputImageToPart(imagegen.InputImage{
		URI: "gs://bucket/image.png",
	})
	if err == nil {
		t.Fatal("expected validation error")
	}
}

func TestResolveModel_DefaultsToNanoBanana3(t *testing.T) {
	g := &GeminiGenerator{}
	if got := g.resolveModel(nil); got != APIModelNanoBanana3 {
		t.Fatalf("expected %s, got %s", APIModelNanoBanana3, got)
	}
	if got := g.resolveModel(&imagegen.GenerateConfig{Model: imagegen.ModelDefault}); got != APIModelNanoBanana3 {
		t.Fatalf("expected %s for ModelDefault, got %s", APIModelNanoBanana3, got)
	}
}

func TestAPIModelConstantsUseStableIDs(t *testing.T) {
	if APIModelNanoBanana3 != "gemini-nano-banana-3" {
		t.Fatalf("expected stable nano banana 3 model, got %s", APIModelNanoBanana3)
	}
	if APIModelNanoBanana21 != "gemini-nano-banana-2.1" {
		t.Fatalf("expected stable nano banana 2.1 model, got %s", APIModelNanoBanana21)
	}
	if APIModelNanoBanana2Flash != "gemini-3.1-flash-image" {
		t.Fatalf("expected stable flash image model, got %s", APIModelNanoBanana2Flash)
	}
	if APIModelNanoBanana2Lite != "gemini-3.1-flash-lite-image" {
		t.Fatalf("expected stable flash-lite image model, got %s", APIModelNanoBanana2Lite)
	}
	if APIModelNanoBanana2 != "gemini-3-pro-image" {
		t.Fatalf("expected stable pro image model, got %s", APIModelNanoBanana2)
	}
}

func TestModels_FirstModelIsNanoBanana3AndDeprecationsMarked(t *testing.T) {
	g := &GeminiGenerator{}
	models := g.Models()
	if len(models) == 0 {
		t.Fatal("expected models")
	}
	if models[0].Name != string(imagegen.ModelNanoBanana3) {
		t.Fatalf("expected first model %s, got %s", imagegen.ModelNanoBanana3, models[0].Name)
	}
	if models[0].IsDeprecated() {
		t.Fatal("expected NanoBanana3 to be active")
	}

	byName := make(map[string]imagegen.ModelInfo, len(models))
	for _, m := range models {
		byName[m.Name] = m
	}

	if !byName[string(imagegen.ModelNanoBanana2Flash)].IsDeprecated() {
		t.Fatal("expected nano-banana-2-flash to be marked deprecated")
	}
	if !byName[string(imagegen.ModelNanoBanana1)].IsDeprecated() {
		t.Fatal("expected nano-banana-1 to be marked deprecated")
	}
	if byName[string(imagegen.ModelNanoBanana21)].IsDeprecated() {
		t.Fatal("expected nano-banana-2.1 to be active")
	}
	if byName[string(imagegen.ModelNanoBanana2Lite)].IsDeprecated() {
		t.Fatal("expected nano-banana-2-lite to be active")
	}
	if byName[string(imagegen.ModelNanoBanana2)].IsDeprecated() {
		t.Fatal("expected nano-banana-2 to be active")
	}
}

func TestBuildGenerateContentConfig_OmitsTemperatureForNanoBanana3And21(t *testing.T) {
	g := &GeminiGenerator{}
	temp := float32(1.0)
	cfg := &imagegen.GenerateConfig{
		Temperature: &temp,
		Size:        imagegen.ImageSize8K,
		AspectRatio: imagegen.AspectRatio16x9,
	}

	nb3Cfg := g.buildGenerateContentConfig(APIModelNanoBanana3, cfg, nil)
	if nb3Cfg.Temperature != nil {
		t.Fatalf("expected nil temperature for %s, got %v", APIModelNanoBanana3, *nb3Cfg.Temperature)
	}
	if nb3Cfg.ImageConfig == nil || nb3Cfg.ImageConfig.ImageSize != "8K" {
		t.Fatalf("expected 8K image size for %s, got %+v", APIModelNanoBanana3, nb3Cfg.ImageConfig)
	}

	nb21Cfg := g.buildGenerateContentConfig(APIModelNanoBanana21, cfg, nil)
	if nb21Cfg.Temperature != nil {
		t.Fatalf("expected nil temperature for %s, got %v", APIModelNanoBanana21, *nb21Cfg.Temperature)
	}

	flashCfg := g.buildGenerateContentConfig(APIModelNanoBanana2Flash, cfg, nil)
	if flashCfg.Temperature == nil || *flashCfg.Temperature != 1.0 {
		t.Fatalf("expected temperature 1.0 for %s, got %v", APIModelNanoBanana2Flash, flashCfg.Temperature)
	}
}
