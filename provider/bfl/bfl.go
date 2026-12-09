// Package bfl provides an ImageGenerator implementation for Black Forest Labs.
package bfl

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/mhpenta/imagegen"
)

const (
	defaultBaseURL         = "https://api.bfl.ai/v1"
	defaultPollInterval    = 500 * time.Millisecond
	defaultMaxPollDuration = 5 * time.Minute
	defaultMaxActiveTasks  = 24
)

// Option configures a Generator.
type Option func(*Generator)

// WithHTTPClient sets the HTTP client used by the provider.
func WithHTTPClient(client *http.Client) Option {
	return func(g *Generator) {
		if client != nil {
			g.client = client
		}
	}
}

// WithPollInterval sets the interval used while polling async BFL tasks.
func WithPollInterval(interval time.Duration) Option {
	return func(g *Generator) {
		if interval > 0 {
			g.pollInterval = interval
		}
	}
}

// WithMaxPollDuration sets the maximum duration for a synchronous generation call.
func WithMaxPollDuration(duration time.Duration) Option {
	return func(g *Generator) {
		if duration > 0 {
			g.maxPollDuration = duration
		}
	}
}

// WithMaxActiveTasks limits local concurrent BFL tasks.
func WithMaxActiveTasks(maxActiveTasks int) Option {
	return func(g *Generator) {
		if maxActiveTasks > 0 {
			g.activeTasks = make(chan struct{}, maxActiveTasks)
		}
	}
}

// Generator implements ImageGenerator using the Black Forest Labs API.
type Generator struct {
	apiKey          string
	baseURL         string
	client          *http.Client
	pollInterval    time.Duration
	maxPollDuration time.Duration
	activeTasks     chan struct{}
}

var _ imagegen.ImageGenerator = (*Generator)(nil)

// New creates a Black Forest Labs generator.
func New(_ context.Context, config *imagegen.ProviderConfig, opts ...Option) (*Generator, error) {
	if config == nil {
		config = &imagegen.ProviderConfig{}
	}

	apiKey := config.APIKey
	if apiKey == "" {
		apiKey = os.Getenv("BFL_API_KEY")
	}
	if apiKey == "" {
		return nil, errors.New("BFL API key is required")
	}

	baseURL := strings.TrimRight(config.BaseURL, "/")
	if baseURL == "" {
		baseURL = defaultBaseURL
	}

	g := &Generator{
		apiKey:          apiKey,
		baseURL:         baseURL,
		client:          &http.Client{Timeout: 2 * time.Minute},
		pollInterval:    defaultPollInterval,
		maxPollDuration: defaultMaxPollDuration,
		activeTasks:     make(chan struct{}, defaultMaxActiveTasks),
	}

	for _, opt := range opts {
		opt(g)
	}

	return g, nil
}

// NewWithAPIKey creates a Black Forest Labs generator with an explicit API key.
func NewWithAPIKey(ctx context.Context, apiKey string, opts ...Option) (*Generator, error) {
	return New(ctx, &imagegen.ProviderConfig{
		Provider: imagegen.ProviderBFLAPI,
		APIKey:   apiKey,
	}, opts...)
}

// Generate creates images from a text prompt.
func (g *Generator) Generate(ctx context.Context, prompt string, config *imagegen.GenerateConfig) (*imagegen.GenerateResult, error) {
	if err := imagegen.ValidatePrompt(prompt); err != nil {
		return nil, err
	}
	if config == nil {
		config = imagegen.DefaultConfig()
	}
	return g.generate(ctx, prompt, nil, config)
}

// Edit modifies an image based on a text instruction.
func (g *Generator) Edit(ctx context.Context, image imagegen.InputImage, instruction string, config *imagegen.GenerateConfig) (*imagegen.GenerateResult, error) {
	if err := imagegen.ValidatePrompt(instruction); err != nil {
		return nil, err
	}
	if err := imagegen.ValidateInputImage(image); err != nil {
		return nil, err
	}
	if config == nil {
		config = imagegen.DefaultConfig()
	}
	return g.generate(ctx, instruction, []imagegen.InputImage{image}, config)
}

// EditMultiple performs editing with multiple reference images.
func (g *Generator) EditMultiple(ctx context.Context, images []imagegen.InputImage, instruction string, config *imagegen.GenerateConfig) (*imagegen.GenerateResult, error) {
	if err := imagegen.ValidatePrompt(instruction); err != nil {
		return nil, err
	}
	if err := imagegen.ValidateInputImages(images); err != nil {
		return nil, err
	}
	if config == nil {
		config = imagegen.DefaultConfig()
	}
	model := g.resolveModel(config)
	maxImages := maxInputImagesForModel(model)
	if len(images) > maxImages {
		return nil, fmt.Errorf("%w: %d (BFL %s max %d)", imagegen.ErrTooManyImages, len(images), model, maxImages)
	}
	return g.generate(ctx, instruction, images, config)
}

// Models returns the model definitions supported by this provider.
func (g *Generator) Models() []imagegen.ModelInfo {
	return []imagegen.ModelInfo{
		Flux31ImageInfo,
		Flux3ImageInfo,
		Flux3ImageKleinInfo,
		Flux2ProInfo,
		Flux2FlexInfo,
		Flux2MaxInfo,
		Flux2Klein9BInfo,
		Flux2Klein4BInfo,
		Flux2ProPreviewInfo,
		Flux2Klein9BPreviewInfo,
	}
}

// Close releases resources held by the generator.
func (g *Generator) Close() error {
	return nil
}

func (g *Generator) generate(ctx context.Context, prompt string, images []imagegen.InputImage, config *imagegen.GenerateConfig) (*imagegen.GenerateResult, error) {
	model := g.resolveModel(config)

	payload, err := buildPayload(model, prompt, images, config)
	if err != nil {
		return nil, err
	}

	release, err := g.acquireTask(ctx)
	if err != nil {
		return nil, err
	}
	defer release()

	asyncResp, err := g.submit(ctx, model, payload)
	if err != nil {
		return nil, err
	}

	pollCtx := ctx
	cancel := func() {}
	if g.maxPollDuration > 0 {
		pollCtx, cancel = context.WithTimeout(ctx, g.maxPollDuration)
	}
	defer cancel()

	result, err := g.poll(pollCtx, asyncResp)
	if err != nil {
		return nil, err
	}

	imageBytes, mimeType, err := g.download(ctx, result.Sample)
	if err != nil {
		return nil, err
	}

	return &imagegen.GenerateResult{
		Images: []imagegen.GeneratedImage{
			{
				Data:     imageBytes,
				MIMEType: mimeType,
				Index:    0,
			},
		},
		UsageMetadata: &imagegen.UsageMetadata{
			ImageCount: 1,
		},
	}, nil
}

func (g *Generator) acquireTask(ctx context.Context) (func(), error) {
	if g.activeTasks == nil {
		return func() {}, nil
	}
	select {
	case g.activeTasks <- struct{}{}:
		return func() { <-g.activeTasks }, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (g *Generator) resolveModel(config *imagegen.GenerateConfig) string {
	if config != nil && config.Model != "" && config.Model != imagegen.ModelDefault {
		return string(config.Model)
	}
	return APIModelFlux31Image
}

func isFlux3Model(model string) bool {
	return model == APIModelFlux31Image ||
		model == APIModelFlux3Image ||
		model == APIModelFlux3ImageKlein ||
		strings.HasPrefix(model, "flux-3-") ||
		strings.HasPrefix(model, "flux-3.")
}

func maxInputImagesForModel(model string) int {
	switch {
	case isFlux3Model(model):
		return 10
	case model == APIModelFlux2Klein4B:
		return 4
	default:
		return 8
	}
}

func flux3Resolution(size imagegen.ImageSize) string {
	switch size {
	case imagegen.ImageSize1K:
		return "1k"
	case imagegen.ImageSize2K:
		return "2k"
	case imagegen.ImageSize4K:
		return "4k"
	default:
		return ""
	}
}

func buildPayload(model string, prompt string, images []imagegen.InputImage, config *imagegen.GenerateConfig) (map[string]any, error) {
	payload := map[string]any{
		"prompt": prompt,
	}

	if isFlux3Model(model) {
		if len(images) > 0 {
			encoded := make([]string, 0, len(images))
			for _, img := range images {
				value, err := imageValue(img)
				if err != nil {
					return nil, err
				}
				encoded = append(encoded, value)
			}
			payload["images"] = encoded
		}
	} else {
		for i, img := range images {
			value, err := imageValue(img)
			if err != nil {
				return nil, err
			}
			key := "input_image"
			if i > 0 {
				key = fmt.Sprintf("input_image_%d", i+1)
			}
			payload[key] = value
		}
	}

	if config == nil {
		return payload, nil
	}

	if config.Seed != nil {
		payload["seed"] = *config.Seed
	}
	if isFlux3Model(model) {
		if res := flux3Resolution(config.Size); res != "" {
			payload["resolution"] = res
		}
		if config.AspectRatio != "" && config.AspectRatio != imagegen.AspectRatioAuto {
			payload["aspect_ratio"] = config.AspectRatio.String()
		}
		if config.EnableGrounding {
			switch model {
			case APIModelFlux31Image:
				payload["grounding"] = "force"
			case APIModelFlux3Image:
				payload["grounding"] = true
			}
		}
	} else {
		if config.Width > 0 {
			payload["width"] = config.Width
		}
		if config.Height > 0 {
			payload["height"] = config.Height
		}
	}
	if config.OutputFormat != "" {
		payload["output_format"] = config.OutputFormat.String()
	}

	for key, value := range config.ProviderOptions[imagegen.ProviderBFLAPI] {
		if isAllowedOption(model, key) {
			payload[key] = value
		}
	}

	return payload, nil
}

func imageValue(img imagegen.InputImage) (string, error) {
	if err := imagegen.ValidateInputImage(img); err != nil {
		return "", err
	}
	if img.URI != "" {
		return img.URI, nil
	}
	return "data:" + img.MIMEType + ";base64," + base64.StdEncoding.EncodeToString(img.Data), nil
}

func isAllowedOption(model string, key string) bool {
	if isFlux3Model(model) {
		switch key {
		case "safety_tolerance", "webhook_url", "webhook_secret", "resolution", "aspect_ratio", "prompt_upsampling":
			return true
		case "grounding":
			return model == APIModelFlux31Image || model == APIModelFlux3Image
		case "mode", "mask", "bounding_boxes":
			return model == APIModelFlux31Image
		case "steps":
			return model == APIModelFlux3ImageKlein
		default:
			return false
		}
	}
	switch key {
	case "input_image_blob_path", "safety_tolerance", "webhook_url", "webhook_secret":
		return true
	case "disable_pup":
		return model != APIModelFlux2Flex
	case "prompt_upsampling", "guidance", "steps":
		return model == APIModelFlux2Flex
	default:
		return false
	}
}

func (g *Generator) submit(ctx context.Context, model string, payload map[string]any) (*asyncResponse, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, g.baseURL+"/"+model, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("accept", "application/json")
	req.Header.Set("content-type", "application/json")
	req.Header.Set("x-key", g.apiKey)

	resp, err := g.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, bflHTTPError(resp, model)
	}

	var asyncResp asyncResponse
	if err := json.NewDecoder(resp.Body).Decode(&asyncResp); err != nil {
		return nil, err
	}
	if asyncResp.ID == "" || asyncResp.PollingURL == "" {
		return nil, errors.New("BFL response missing task id or polling_url")
	}
	return &asyncResp, nil
}

func (g *Generator) poll(ctx context.Context, task *asyncResponse) (*readyResult, error) {
	ticker := time.NewTicker(g.pollInterval)
	defer ticker.Stop()

	for {
		result, err := g.getResult(ctx, task)
		if err != nil {
			return nil, err
		}

		switch result.Status {
		case "Ready":
			sample, err := result.sampleURL()
			if err != nil {
				return nil, err
			}
			return &readyResult{Sample: sample}, nil
		case "Error", "Failed", "Request Moderated", "Content Moderated", "Task not found":
			return nil, fmt.Errorf("BFL task %s failed with status %q: %v", task.ID, result.Status, result.Details)
		}

		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-ticker.C:
		}
	}
}

func (g *Generator) getResult(ctx context.Context, task *asyncResponse) (*resultResponse, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, task.PollingURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("accept", "application/json")
	req.Header.Set("x-key", g.apiKey)

	resp, err := g.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, bflHTTPError(resp, task.ID)
	}

	var result resultResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (g *Generator) download(ctx context.Context, rawURL string) ([]byte, string, error) {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return nil, "", err
	}
	if parsed.Scheme == "data" {
		data, mimeType, err := decodeDataURL(rawURL)
		return data, mimeType, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, "", err
	}

	resp, err := g.client.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, "", bflHTTPError(resp, rawURL)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "", err
	}

	mimeType := responseMIMEType(resp.Header.Get("content-type"))
	return data, mimeType, nil
}

func responseMIMEType(contentType string) string {
	if contentType == "" {
		return "image/jpeg"
	}
	mediaType, _, err := mime.ParseMediaType(contentType)
	if err != nil || mediaType == "" {
		return "image/jpeg"
	}
	return mediaType
}

func decodeDataURL(rawURL string) ([]byte, string, error) {
	const marker = ";base64,"
	parts := strings.SplitN(rawURL, marker, 2)
	if len(parts) != 2 || !strings.HasPrefix(parts[0], "data:") {
		return nil, "", errors.New("unsupported data URL")
	}
	data, err := base64.StdEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, "", err
	}
	mimeType := strings.TrimPrefix(parts[0], "data:")
	if mimeType == "" {
		mimeType = "image/jpeg"
	}
	return data, mimeType, nil
}

func bflHTTPError(resp *http.Response, model string) error {
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	msg := strings.TrimSpace(string(body))
	if msg == "" {
		msg = resp.Status
	}
	if resp.StatusCode == http.StatusTooManyRequests {
		return &imagegen.RateLimitError{
			RetryAfter: time.Second,
			LimitType:  "requests",
			Model:      model,
			Err:        fmt.Errorf("BFL API error: %s", msg),
		}
	}
	return fmt.Errorf("BFL API error %d: %s", resp.StatusCode, msg)
}

type asyncResponse struct {
	ID         string  `json:"id"`
	PollingURL string  `json:"polling_url"`
	Cost       float64 `json:"cost,omitempty"`
	InputMP    float64 `json:"input_mp,omitempty"`
	OutputMP   float64 `json:"output_mp,omitempty"`
}

type resultResponse struct {
	ID      string         `json:"id"`
	Status  string         `json:"status"`
	Result  map[string]any `json:"result"`
	Details map[string]any `json:"details"`
}

func (r *resultResponse) sampleURL() (string, error) {
	if r.Result == nil {
		return "", errors.New("BFL ready response missing result")
	}
	sample, ok := r.Result["sample"].(string)
	if !ok || sample == "" {
		return "", errors.New("BFL ready response missing result.sample")
	}
	return sample, nil
}

type readyResult struct {
	Sample string
}
