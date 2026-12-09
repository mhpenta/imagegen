package openai

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/mhpenta/imagegen"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func jsonResponse(status int, payload any) *http.Response {
	b, _ := json.Marshal(payload)
	return &http.Response{
		StatusCode: status,
		Status:     http.StatusText(status),
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(bytes.NewReader(b)),
	}
}

func TestModels_DefaultsToGPTImage26SunburstAndDeprecatesGPTImage2(t *testing.T) {
	g := &Generator{}
	models := g.Models()
	if len(models) != 3 {
		t.Fatalf("expected 3 models, got %d", len(models))
	}
	if models[0].Name != string(imagegen.ModelGPTImage26Sunburst) {
		t.Fatalf("expected first model %s, got %s", imagegen.ModelGPTImage26Sunburst, models[0].Name)
	}
	if got := g.resolveModel(nil); got != APIModelGPTImage26Sunburst {
		t.Fatalf("expected default %s, got %s", APIModelGPTImage26Sunburst, got)
	}
	if got := g.resolveModel(&imagegen.GenerateConfig{Model: imagegen.ModelDefault}); got != APIModelGPTImage26Sunburst {
		t.Fatalf("expected %s for ModelDefault, got %s", APIModelGPTImage26Sunburst, got)
	}

	if models[0].IsDeprecated() || models[1].IsDeprecated() {
		t.Fatal("expected gpt-image-2.6 models to be active")
	}
	if !models[2].IsDeprecated() || models[2].Name != string(imagegen.ModelGPTImage2) {
		t.Fatalf("expected gpt-image-2 to be marked deprecated, got %+v", models[2])
	}
	if models[2].Deprecation == nil || models[2].Deprecation.ShutdownDate != "2027-02-10" {
		t.Fatalf("expected shutdown date 2027-02-10, got %+v", models[2].Deprecation)
	}
}

func TestGeneratorGenerate_SendsJSONAndParsesResponse(t *testing.T) {
	var (
		capturedPath string
		capturedAuth string
		capturedOrg  string
		capturedProj string
		payload      map[string]any
	)

	client := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			capturedPath = r.URL.Path
			capturedAuth = r.Header.Get("Authorization")
			capturedOrg = r.Header.Get("OpenAI-Organization")
			capturedProj = r.Header.Get("OpenAI-Project")

			if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
				t.Fatalf("decode payload: %v", err)
			}

			return jsonResponse(http.StatusOK, map[string]any{
				"created":       1765300000,
				"output_format": "webp",
				"data": []map[string]any{
					{
						"b64_json":       base64.StdEncoding.EncodeToString([]byte("fake-webp")),
						"revised_prompt": "revised sunset",
					},
				},
				"usage": map[string]any{
					"input_tokens":  120,
					"output_tokens": 1100,
					"total_tokens":  1220,
				},
			}), nil
		}),
	}

	gen, err := New(context.Background(), &imagegen.ProviderConfig{
		APIKey:  "sk-test",
		BaseURL: "https://api.openai.test/v1",
	}, WithHTTPClient(client), WithOrganization("org-123"), WithProject("proj-456"))
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	result, err := gen.Generate(context.Background(), "a vibrant poster", &imagegen.GenerateConfig{
		Model:        imagegen.Model(APIModelGPTImage26Sunburst),
		Size:         imagegen.ImageSize1K,
		AspectRatio:  imagegen.AspectRatio3x2,
		OutputFormat: imagegen.OutputFormatWEBP,
		ProviderOptions: map[imagegen.Provider]map[string]any{
			imagegen.ProviderOpenAI: {
				"quality":            "high",
				"complexity":         "high",
				"background":         "transparent",
				"output_compression": 85,
				"unknown_field":      "ignored",
			},
		},
	})
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}

	if capturedPath != "/v1/images/generations" {
		t.Fatalf("path = %q, want /v1/images/generations", capturedPath)
	}
	if capturedAuth != "Bearer sk-test" || capturedOrg != "org-123" || capturedProj != "proj-456" {
		t.Fatalf("unexpected headers: auth=%q org=%q proj=%q", capturedAuth, capturedOrg, capturedProj)
	}
	if payload["model"] != APIModelGPTImage26Sunburst {
		t.Fatalf("model = %v", payload["model"])
	}
	if payload["size"] != "1536x1024" {
		t.Fatalf("size = %v, want 1536x1024", payload["size"])
	}
	if payload["output_format"] != "webp" {
		t.Fatalf("output_format = %v", payload["output_format"])
	}
	if payload["quality"] != "high" || payload["complexity"] != "high" || payload["background"] != "transparent" {
		t.Fatalf("unexpected provider options: %+v", payload)
	}
	if _, ok := payload["unknown_field"]; ok {
		t.Fatal("unknown_field should not be forwarded")
	}

	if len(result.Images) != 1 {
		t.Fatalf("expected 1 image, got %d", len(result.Images))
	}
	if string(result.Images[0].Data) != "fake-webp" {
		t.Fatalf("image data = %q", string(result.Images[0].Data))
	}
	if result.Images[0].MIMEType != "image/webp" {
		t.Fatalf("mime = %q, want image/webp", result.Images[0].MIMEType)
	}
	if result.Images[0].RevisedPrompt != "revised sunset" {
		t.Fatalf("revised prompt = %q", result.Images[0].RevisedPrompt)
	}
	if result.UsageMetadata == nil || result.UsageMetadata.PromptTokens != 120 || result.UsageMetadata.CandidatesTokens != 1100 || result.UsageMetadata.TotalTokens != 1220 {
		t.Fatalf("unexpected usage metadata: %+v", result.UsageMetadata)
	}
}

func TestGeneratorEditMultiple_MultipartWithMarkup(t *testing.T) {
	var (
		capturedPath  string
		formFields    = map[string]string{}
		uploadedParts = map[string][]string{}
	)

	client := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			capturedPath = r.URL.Path
			mediaType, params, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
			if err != nil {
				t.Fatalf("parse content-type: %v", err)
			}
			if mediaType != "multipart/form-data" {
				t.Fatalf("content-type = %q, want multipart/form-data", mediaType)
			}

			mr := multipart.NewReader(r.Body, params["boundary"])
			for {
				part, err := mr.NextPart()
				if err == io.EOF {
					break
				}
				if err != nil {
					t.Fatalf("next part: %v", err)
				}
				data, _ := io.ReadAll(part)
				if part.FileName() != "" {
					uploadedParts[part.FormName()] = append(uploadedParts[part.FormName()], part.Header.Get("Content-Type")+":"+string(data))
				} else {
					formFields[part.FormName()] = string(data)
				}
			}

			return jsonResponse(http.StatusOK, map[string]any{
				"output_format": "png",
				"data": []map[string]any{
					{"b64_json": base64.StdEncoding.EncodeToString([]byte("edited-png"))},
				},
			}), nil
		}),
	}

	gen, err := NewWithAPIKey(context.Background(), "sk-test", WithHTTPClient(client))
	if err != nil {
		t.Fatalf("NewWithAPIKey() error = %v", err)
	}

	result, err := gen.EditMultiple(context.Background(), []imagegen.InputImage{
		{Data: []byte("img-a"), MIMEType: "image/png"},
		{Data: []byte("img-b"), MIMEType: "image/jpeg"},
	}, "blend cleanly", &imagegen.GenerateConfig{
		Model: imagegen.Model(APIModelGPTImage26Flare),
		ProviderOptions: map[imagegen.Provider]map[string]any{
			imagegen.ProviderOpenAI: {
				"quality": "low",
				"markup": imagegen.InputImage{
					Data:     []byte("markup-png"),
					MIMEType: "image/png",
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("EditMultiple() error = %v", err)
	}

	if capturedPath != "/v1/images/edits" {
		t.Fatalf("path = %q, want /v1/images/edits", capturedPath)
	}
	if formFields["model"] != APIModelGPTImage26Flare || formFields["prompt"] != "blend cleanly" || formFields["quality"] != "low" {
		t.Fatalf("unexpected form fields: %+v", formFields)
	}
	if len(uploadedParts["image[]"]) != 2 {
		t.Fatalf("expected 2 image[] parts, got %+v", uploadedParts["image[]"])
	}
	if len(uploadedParts["markup"]) != 1 || !strings.HasPrefix(uploadedParts["markup"][0], "image/png:") {
		t.Fatalf("expected markup png part, got %+v", uploadedParts["markup"])
	}
	if string(result.Images[0].Data) != "edited-png" {
		t.Fatalf("unexpected image data: %q", string(result.Images[0].Data))
	}
}

func TestGeneratorEdit_URIUsesJSONMode(t *testing.T) {
	var (
		contentType string
		payload     map[string]any
	)

	client := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			contentType = r.Header.Get("Content-Type")
			if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
				t.Fatalf("decode payload: %v", err)
			}
			return jsonResponse(http.StatusOK, map[string]any{
				"output_format": "png",
				"data": []map[string]any{
					{"b64_json": base64.StdEncoding.EncodeToString([]byte("uri-edit"))},
				},
			}), nil
		}),
	}

	gen, err := NewWithAPIKey(context.Background(), "sk-test", WithHTTPClient(client))
	if err != nil {
		t.Fatalf("NewWithAPIKey() error = %v", err)
	}

	_, err = gen.Edit(context.Background(), imagegen.InputImage{
		URI:      "https://example.com/source.png",
		MIMEType: "image/png",
	}, "warm sunset", &imagegen.GenerateConfig{
		Model: imagegen.Model(APIModelGPTImage26Sunburst),
	})
	if err != nil {
		t.Fatalf("Edit() error = %v", err)
	}

	if contentType != "application/json" {
		t.Fatalf("content-type = %q, want application/json", contentType)
	}
	images, ok := payload["images"].([]any)
	if !ok || len(images) != 1 {
		t.Fatalf("expected 1 image ref, got %#v", payload["images"])
	}
}

func TestGenerator_RateLimitErrorHonorsRetryAfter(t *testing.T) {
	client := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			resp := jsonResponse(http.StatusTooManyRequests, map[string]any{
				"error": map[string]any{
					"message": "rate limit reached",
				},
			})
			resp.Header.Set("Retry-After", "12")
			return resp, nil
		}),
	}

	gen, err := NewWithAPIKey(context.Background(), "sk-test", WithHTTPClient(client))
	if err != nil {
		t.Fatalf("NewWithAPIKey() error = %v", err)
	}

	_, err = gen.Generate(context.Background(), "hello", nil)
	if !imagegen.IsRateLimitError(err) {
		t.Fatalf("expected RateLimitError, got %v", err)
	}
	rlErr := err.(*imagegen.RateLimitError)
	if rlErr.RetryAfter != 12*time.Second {
		t.Fatalf("RetryAfter = %v, want 12s", rlErr.RetryAfter)
	}
}

func TestResolveSize(t *testing.T) {
	tests := []struct {
		name  string
		model string
		cfg   *imagegen.GenerateConfig
		want  string
	}{
		{
			name:  "explicit width height",
			model: APIModelGPTImage26Sunburst,
			cfg:   &imagegen.GenerateConfig{Width: 1600, Height: 960},
			want:  "1600x960",
		},
		{
			name:  "1k square",
			model: APIModelGPTImage26Sunburst,
			cfg:   &imagegen.GenerateConfig{Size: imagegen.ImageSize1K, AspectRatio: imagegen.AspectRatio1x1},
			want:  "1024x1024",
		},
		{
			name:  "2k square",
			model: APIModelGPTImage26Sunburst,
			cfg:   &imagegen.GenerateConfig{Size: imagegen.ImageSize2K, AspectRatio: imagegen.AspectRatio1x1},
			want:  "2048x2048",
		},
		{
			name:  "4k landscape",
			model: APIModelGPTImage26Sunburst,
			cfg:   &imagegen.GenerateConfig{Size: imagegen.ImageSize4K, AspectRatio: imagegen.AspectRatio16x9},
			want:  "4096x2304",
		},
		{
			name:  "legacy gpt-image-2 landscape",
			model: APIModelGPTImage2,
			cfg:   &imagegen.GenerateConfig{Size: imagegen.ImageSize1K, AspectRatio: imagegen.AspectRatio16x9},
			want:  "1536x1024",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := resolveSize(tt.model, tt.cfg); got != tt.want {
				t.Fatalf("resolveSize() = %q, want %q", got, tt.want)
			}
		})
	}
}
