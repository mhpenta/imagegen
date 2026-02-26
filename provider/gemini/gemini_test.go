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

func TestResolveModel_DefaultsToFlash(t *testing.T) {
	g := &GeminiGenerator{}
	if got := g.resolveModel(nil); got != APIModelNanoBanana2Flash {
		t.Fatalf("expected %s, got %s", APIModelNanoBanana2Flash, got)
	}
}

func TestModels_FirstModelIsFlash(t *testing.T) {
	g := &GeminiGenerator{}
	models := g.Models()
	if len(models) == 0 {
		t.Fatal("expected models")
	}
	if models[0].Name != string(imagegen.ModelNanoBanana2Flash) {
		t.Fatalf("expected first model %s, got %s", imagegen.ModelNanoBanana2Flash, models[0].Name)
	}
}
