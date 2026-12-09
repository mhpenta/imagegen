package bfl

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/mhpenta/imagegen"
)

func TestGeneratorGenerateSubmitsPollsAndDownloads(t *testing.T) {
	var (
		mu      sync.Mutex
		payload map[string]any
		polls   int
	)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/image" && r.Header.Get("x-key") != "test-key" {
			t.Errorf("missing x-key header")
		}

		switch r.URL.Path {
		case "/" + APIModelFlux2Flex:
			if r.Method != http.MethodPost {
				t.Errorf("expected POST, got %s", r.Method)
			}
			if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
				t.Errorf("decode payload: %v", err)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id":          "task-1",
				"polling_url": serverURL(r) + "/poll",
			})
		case "/poll":
			mu.Lock()
			polls++
			currentPoll := polls
			mu.Unlock()

			status := "Pending"
			result := map[string]any(nil)
			if currentPoll >= 2 {
				status = "Ready"
				result = map[string]any{"sample": serverURL(r) + "/image"}
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id":     "task-1",
				"status": status,
				"result": result,
			})
		case "/image":
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write([]byte("fake-png"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	gen, err := New(context.Background(), &imagegen.ProviderConfig{
		APIKey:  "test-key",
		BaseURL: server.URL,
	}, WithPollInterval(time.Millisecond), WithMaxPollDuration(time.Second))
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	seed := 42
	result, err := gen.Generate(context.Background(), "draw exact text", &imagegen.GenerateConfig{
		Model:        imagegen.Model(APIModelFlux2Flex),
		Seed:         &seed,
		Width:        1024,
		Height:       768,
		OutputFormat: imagegen.OutputFormatPNG,
		ProviderOptions: map[imagegen.Provider]map[string]any{
			imagegen.ProviderBFLAPI: {
				"guidance":          4.5,
				"steps":             30,
				"prompt_upsampling": false,
				"disable_pup":       true, // ignored for flex
			},
		},
	})
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}
	if got := string(result.Images[0].Data); got != "fake-png" {
		t.Fatalf("image data = %q", got)
	}
	if result.Images[0].MIMEType != "image/png" {
		t.Fatalf("mime type = %q", result.Images[0].MIMEType)
	}

	if payload["prompt"] != "draw exact text" {
		t.Fatalf("prompt payload = %v", payload["prompt"])
	}
	if payload["seed"].(float64) != 42 {
		t.Fatalf("seed payload = %v", payload["seed"])
	}
	if payload["width"].(float64) != 1024 || payload["height"].(float64) != 768 {
		t.Fatalf("dimension payload = %vx%v", payload["width"], payload["height"])
	}
	if payload["output_format"] != "png" {
		t.Fatalf("output_format payload = %v", payload["output_format"])
	}
	if payload["guidance"].(float64) != 4.5 || payload["steps"].(float64) != 30 {
		t.Fatalf("provider option payload = %+v", payload)
	}
	if _, ok := payload["disable_pup"]; ok {
		t.Fatalf("disable_pup should not be sent to flex")
	}
}

func TestGeneratorEditMultipleEncodesInputImages(t *testing.T) {
	var payload map[string]any

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/" + APIModelFlux2Pro:
			if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
				t.Errorf("decode payload: %v", err)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id":          "task-1",
				"polling_url": serverURL(r) + "/poll",
			})
		case "/poll":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id":     "task-1",
				"status": "Ready",
				"result": map[string]any{"sample": "data:image/jpeg;base64,aW1hZ2U="},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	gen, err := New(context.Background(), &imagegen.ProviderConfig{
		APIKey:  "test-key",
		BaseURL: server.URL,
	}, WithPollInterval(time.Millisecond), WithMaxPollDuration(time.Second))
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	result, err := gen.EditMultiple(context.Background(), []imagegen.InputImage{
		{URI: "https://example.com/a.png", MIMEType: "image/png"},
		{Data: []byte("ref"), MIMEType: "image/jpeg"},
	}, "combine", &imagegen.GenerateConfig{
		Model: imagegen.Model(APIModelFlux2Pro),
		ProviderOptions: map[imagegen.Provider]map[string]any{
			imagegen.ProviderBFLAPI: {
				"disable_pup": true,
				"steps":       10, // ignored for pro
			},
		},
	})
	if err != nil {
		t.Fatalf("EditMultiple() error = %v", err)
	}
	if got := string(result.Images[0].Data); got != "image" {
		t.Fatalf("image data = %q", got)
	}
	if payload["input_image"] != "https://example.com/a.png" {
		t.Fatalf("input_image payload = %v", payload["input_image"])
	}
	input2, _ := payload["input_image_2"].(string)
	if !strings.HasPrefix(input2, "data:image/jpeg;base64,") {
		t.Fatalf("input_image_2 should be data URL, got %q", input2)
	}
	if payload["disable_pup"] != true {
		t.Fatalf("disable_pup payload = %v", payload["disable_pup"])
	}
	if _, ok := payload["steps"]; ok {
		t.Fatalf("steps should not be sent to pro")
	}
}

func TestGeneratorSubmitRateLimit(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "too many", http.StatusTooManyRequests)
	}))
	defer server.Close()

	gen, err := New(context.Background(), &imagegen.ProviderConfig{
		APIKey:  "test-key",
		BaseURL: server.URL,
	}, WithPollInterval(time.Millisecond), WithMaxPollDuration(time.Second))
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	_, err = gen.Generate(context.Background(), "hello", &imagegen.GenerateConfig{Model: imagegen.Model(APIModelFlux2Pro)})
	if !imagegen.IsRateLimitError(err) {
		t.Fatalf("expected rate limit error, got %v", err)
	}
}

func TestModels_DefaultsToFlux31ImageAndDeprecatesPreviews(t *testing.T) {
	g := &Generator{}
	models := g.Models()
	if len(models) == 0 {
		t.Fatal("expected models")
	}
	if models[0].Name != string(imagegen.ModelFlux31Image) {
		t.Fatalf("expected first model %s, got %s", imagegen.ModelFlux31Image, models[0].Name)
	}
	if got := g.resolveModel(nil); got != APIModelFlux31Image {
		t.Fatalf("expected default %s, got %s", APIModelFlux31Image, got)
	}

	byName := make(map[string]imagegen.ModelInfo, len(models))
	for _, m := range models {
		byName[m.Name] = m
	}
	if !byName[string(imagegen.ModelFlux2ProPreview)].IsDeprecated() {
		t.Fatal("expected flux-2-pro-preview to be marked deprecated")
	}
	if !byName[string(imagegen.ModelFlux2Klein9BPreview)].IsDeprecated() {
		t.Fatal("expected flux-2-klein-9b-preview to be marked deprecated")
	}
	if byName[string(imagegen.ModelFlux31Image)].IsDeprecated() {
		t.Fatal("expected flux-3.1-image to be active")
	}
}

func TestBuildPayload_Flux31Image(t *testing.T) {
	payload, err := buildPayload(APIModelFlux31Image, "architectural blue-hour shot", []imagegen.InputImage{
		{URI: "https://example.com/a.png", MIMEType: "image/png"},
	}, &imagegen.GenerateConfig{
		Model:           imagegen.ModelFlux31Image,
		Size:            imagegen.ImageSize2K,
		AspectRatio:     imagegen.AspectRatio21x9,
		OutputFormat:    imagegen.OutputFormatPNG,
		EnableGrounding: true,
		ProviderOptions: map[imagegen.Provider]map[string]any{
			imagegen.ProviderBFLAPI: {
				"mode":             "fast",
				"safety_tolerance": 2,
				"steps":            20, // ignored for flux-3.1-image
			},
		},
	})
	if err != nil {
		t.Fatalf("buildPayload() error = %v", err)
	}

	if payload["grounding"] != "force" {
		t.Fatalf("grounding = %v, want \"force\"", payload["grounding"])
	}
	if payload["mode"] != "fast" {
		t.Fatalf("mode = %v, want \"fast\"", payload["mode"])
	}
	if payload["resolution"] != "2k" || payload["aspect_ratio"] != "21:9" {
		t.Fatalf("unexpected sizing: %+v", payload)
	}
	if _, ok := payload["steps"]; ok {
		t.Fatal("steps should not be sent to flux-3.1-image")
	}
}

func TestBuildPayload_Flux3Image(t *testing.T) {
	payload, err := buildPayload(APIModelFlux3Image, "a misty mountain highway", []imagegen.InputImage{
		{URI: "https://example.com/a.png", MIMEType: "image/png"},
		{Data: []byte("ref"), MIMEType: "image/jpeg"},
	}, &imagegen.GenerateConfig{
		Model:           imagegen.ModelFlux3Image,
		Size:            imagegen.ImageSize2K,
		AspectRatio:     imagegen.AspectRatio21x9,
		Width:           1024, // ignored for flux-3
		Height:          1024, // ignored for flux-3
		OutputFormat:    imagegen.OutputFormatPNG,
		EnableGrounding: true,
		ProviderOptions: map[imagegen.Provider]map[string]any{
			imagegen.ProviderBFLAPI: {
				"safety_tolerance": 3,
				"disable_pup":      true, // ignored for flux-3
				"steps":            20,   // ignored for flux-3-image
			},
		},
	})
	if err != nil {
		t.Fatalf("buildPayload() error = %v", err)
	}

	if _, ok := payload["input_image"]; ok {
		t.Fatalf("flux-3-image must not send input_image")
	}
	images, ok := payload["images"].([]string)
	if !ok || len(images) != 2 {
		t.Fatalf("expected images slice of length 2, got %#v", payload["images"])
	}
	if images[0] != "https://example.com/a.png" {
		t.Fatalf("images[0] = %q", images[0])
	}
	if !strings.HasPrefix(images[1], "data:image/jpeg;base64,") {
		t.Fatalf("images[1] should be data URL, got %q", images[1])
	}
	if payload["resolution"] != "2k" {
		t.Fatalf("resolution = %v, want 2k", payload["resolution"])
	}
	if payload["aspect_ratio"] != "21:9" {
		t.Fatalf("aspect_ratio = %v, want 21:9", payload["aspect_ratio"])
	}
	if _, ok := payload["width"]; ok {
		t.Fatalf("flux-3-image must not send width")
	}
	if _, ok := payload["height"]; ok {
		t.Fatalf("flux-3-image must not send height")
	}
	if payload["grounding"] != true {
		t.Fatalf("grounding = %v, want true", payload["grounding"])
	}
	if payload["safety_tolerance"] != 3 {
		t.Fatalf("safety_tolerance = %v, want 3", payload["safety_tolerance"])
	}
	if _, ok := payload["disable_pup"]; ok {
		t.Fatalf("disable_pup should not be sent to flux-3-image")
	}
	if _, ok := payload["steps"]; ok {
		t.Fatalf("steps should not be sent to flux-3-image")
	}
}

func TestBuildPayload_Flux3ImageKleinAllowsStepsAndOverrides(t *testing.T) {
	seed := 99
	payload, err := buildPayload(APIModelFlux3ImageKlein, "fast sketch", nil, &imagegen.GenerateConfig{
		Model: imagegen.ModelFlux3ImageKlein,
		Size:  imagegen.ImageSize1K,
		Seed:  &seed,
		ProviderOptions: map[imagegen.Provider]map[string]any{
			imagegen.ProviderBFLAPI: {
				"resolution": "768sq",
				"steps":      16,
				"grounding":  true, // ignored for klein
			},
		},
	})
	if err != nil {
		t.Fatalf("buildPayload() error = %v", err)
	}
	if payload["resolution"] != "768sq" {
		t.Fatalf("resolution = %v, want 768sq override", payload["resolution"])
	}
	if payload["steps"] != 16 {
		t.Fatalf("steps = %v, want 16", payload["steps"])
	}
	if payload["seed"] != 99 {
		t.Fatalf("seed = %v, want 99", payload["seed"])
	}
	if _, ok := payload["grounding"]; ok {
		t.Fatalf("grounding should not be sent to flux-3-image-klein")
	}
}

func TestMaxInputImagesForModel(t *testing.T) {
	if got := maxInputImagesForModel(APIModelFlux31Image); got != 10 {
		t.Fatalf("flux-3.1-image max = %d, want 10", got)
	}
	if got := maxInputImagesForModel(APIModelFlux3Image); got != 10 {
		t.Fatalf("flux-3-image max = %d, want 10", got)
	}
	if got := maxInputImagesForModel(APIModelFlux3ImageKlein); got != 10 {
		t.Fatalf("flux-3-image-klein max = %d, want 10", got)
	}
	if got := maxInputImagesForModel(APIModelFlux2Pro); got != 8 {
		t.Fatalf("flux-2-pro max = %d, want 8", got)
	}
	if got := maxInputImagesForModel(APIModelFlux2Klein4B); got != 4 {
		t.Fatalf("flux-2-klein-4b max = %d, want 4", got)
	}
}

func serverURL(r *http.Request) string {
	return "http://" + r.Host
}
