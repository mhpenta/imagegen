// Package openai provides an ImageGenerator implementation for OpenAI's Images API.
package openai

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/mhpenta/imagegen"
)

const (
	defaultBaseURL     = "https://api.openai.com/v1"
	maxInputImages     = 16
	defaultHTTPTimeout = 3 * time.Minute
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

// WithOrganization sets the optional OpenAI-Organization header.
func WithOrganization(org string) Option {
	return func(g *Generator) {
		g.organization = strings.TrimSpace(org)
	}
}

// WithProject sets the optional OpenAI-Project header.
func WithProject(project string) Option {
	return func(g *Generator) {
		g.project = strings.TrimSpace(project)
	}
}

// Generator implements ImageGenerator using OpenAI's Images API.
type Generator struct {
	apiKey       string
	baseURL      string
	organization string
	project      string
	client       *http.Client
}

var _ imagegen.ImageGenerator = (*Generator)(nil)

// New creates a new OpenAI image generator.
func New(_ context.Context, config *imagegen.ProviderConfig, opts ...Option) (*Generator, error) {
	if config == nil {
		config = &imagegen.ProviderConfig{}
	}

	apiKey := config.APIKey
	if apiKey == "" {
		apiKey = os.Getenv("OPENAI_API_KEY")
	}
	if apiKey == "" {
		return nil, errors.New("OpenAI API key is required")
	}

	baseURL := strings.TrimRight(config.BaseURL, "/")
	if baseURL == "" {
		baseURL = defaultBaseURL
	}

	g := &Generator{
		apiKey:  apiKey,
		baseURL: baseURL,
		client:  &http.Client{Timeout: defaultHTTPTimeout},
	}

	for _, opt := range opts {
		opt(g)
	}

	return g, nil
}

// NewWithAPIKey creates an OpenAI generator with an explicit API key.
func NewWithAPIKey(ctx context.Context, apiKey string, opts ...Option) (*Generator, error) {
	return New(ctx, &imagegen.ProviderConfig{
		Provider: imagegen.ProviderOpenAI,
		APIKey:   apiKey,
	}, opts...)
}

// Generate creates images from a text prompt using POST /images/generations.
func (g *Generator) Generate(ctx context.Context, prompt string, config *imagegen.GenerateConfig) (*imagegen.GenerateResult, error) {
	if err := imagegen.ValidatePrompt(prompt); err != nil {
		return nil, err
	}
	if config == nil {
		config = imagegen.DefaultConfig()
	}

	model := g.resolveModel(config)
	payload := buildGeneratePayload(model, prompt, config)

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, g.baseURL+"/images/generations", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	g.setCommonHeaders(req)
	req.Header.Set("Content-Type", "application/json")

	return g.doImageRequest(ctx, req, model, requestedOutputFormat(config))
}

// Edit modifies an existing image based on a text instruction using POST /images/edits.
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

	return g.edit(ctx, []imagegen.InputImage{image}, instruction, config)
}

// EditMultiple performs editing with multiple reference images using POST /images/edits.
func (g *Generator) EditMultiple(ctx context.Context, images []imagegen.InputImage, instruction string, config *imagegen.GenerateConfig) (*imagegen.GenerateResult, error) {
	if err := imagegen.ValidatePrompt(instruction); err != nil {
		return nil, err
	}
	if len(images) == 0 {
		return nil, imagegen.ErrEmptyImageData
	}
	if len(images) > maxInputImages {
		return nil, fmt.Errorf("%w: %d (OpenAI max %d)", imagegen.ErrTooManyImages, len(images), maxInputImages)
	}
	for i, img := range images {
		if err := imagegen.ValidateInputImage(img); err != nil {
			return nil, fmt.Errorf("image %d: %w", i, err)
		}
	}
	if config == nil {
		config = imagegen.DefaultConfig()
	}

	return g.edit(ctx, images, instruction, config)
}

// Models returns the model definitions supported by this provider.
// The first model is considered the provider default.
func (g *Generator) Models() []imagegen.ModelInfo {
	return []imagegen.ModelInfo{
		GPTImage26SunburstInfo,
		GPTImage26FlareInfo,
		GPTImage2Info,
	}
}

// Close releases resources held by the generator.
func (g *Generator) Close() error {
	return nil
}

func (g *Generator) resolveModel(config *imagegen.GenerateConfig) string {
	if config != nil && config.Model != "" && config.Model != imagegen.ModelDefault {
		return string(config.Model)
	}
	return APIModelGPTImage26Sunburst
}

func (g *Generator) edit(ctx context.Context, images []imagegen.InputImage, instruction string, config *imagegen.GenerateConfig) (*imagegen.GenerateResult, error) {
	model := g.resolveModel(config)

	if allURIOnly(images) && !hasBinaryEditOverlay(config) {
		payload := buildGeneratePayload(model, instruction, config)
		refs := make([]map[string]string, 0, len(images))
		for _, img := range images {
			refs = append(refs, map[string]string{"image_url": img.URI})
		}
		payload["images"] = refs

		body, err := json.Marshal(payload)
		if err != nil {
			return nil, err
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodPost, g.baseURL+"/images/edits", bytes.NewReader(body))
		if err != nil {
			return nil, err
		}
		g.setCommonHeaders(req)
		req.Header.Set("Content-Type", "application/json")

		return g.doImageRequest(ctx, req, model, requestedOutputFormat(config))
	}

	body, contentType, err := buildEditMultipart(model, instruction, images, config)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, g.baseURL+"/images/edits", body)
	if err != nil {
		return nil, err
	}
	g.setCommonHeaders(req)
	req.Header.Set("Content-Type", contentType)

	return g.doImageRequest(ctx, req, model, requestedOutputFormat(config))
}

func (g *Generator) setCommonHeaders(req *http.Request) {
	req.Header.Set("Authorization", "Bearer "+g.apiKey)
	req.Header.Set("Accept", "application/json")
	if g.organization != "" {
		req.Header.Set("OpenAI-Organization", g.organization)
	}
	if g.project != "" {
		req.Header.Set("OpenAI-Project", g.project)
	}
}

func (g *Generator) doImageRequest(ctx context.Context, req *http.Request, model string, fallbackFormat string) (*imagegen.GenerateResult, error) {
	resp, err := g.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, openaiHTTPError(resp, model)
	}

	var parsed imagesResponse
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return nil, fmt.Errorf("failed to decode OpenAI response: %w", err)
	}

	return g.parseResponse(ctx, &parsed, fallbackFormat)
}

func (g *Generator) parseResponse(ctx context.Context, parsed *imagesResponse, fallbackFormat string) (*imagegen.GenerateResult, error) {
	if parsed == nil || len(parsed.Data) == 0 {
		return nil, errors.New("empty response from OpenAI images API")
	}

	format := parsed.OutputFormat
	if format == "" {
		format = fallbackFormat
	}
	defaultMIME := mimeTypeForFormat(format)

	result := &imagegen.GenerateResult{
		Images: make([]imagegen.GeneratedImage, 0, len(parsed.Data)),
	}

	for i, item := range parsed.Data {
		var (
			data     []byte
			mimeType = defaultMIME
			err      error
		)

		switch {
		case item.B64JSON != "":
			data, err = base64.StdEncoding.DecodeString(item.B64JSON)
			if err != nil {
				return nil, fmt.Errorf("failed to decode image %d base64: %w", i, err)
			}
		case item.URL != "":
			data, mimeType, err = g.downloadImage(ctx, item.URL, defaultMIME)
			if err != nil {
				return nil, fmt.Errorf("failed to download image %d: %w", i, err)
			}
		default:
			return nil, fmt.Errorf("image %d missing b64_json and url", i)
		}

		result.Images = append(result.Images, imagegen.GeneratedImage{
			Data:          data,
			MIMEType:      mimeType,
			Index:         i,
			RevisedPrompt: item.RevisedPrompt,
		})
	}

	usage := &imagegen.UsageMetadata{
		ImageCount: len(result.Images),
	}
	if parsed.Usage != nil {
		usage.PromptTokens = parsed.Usage.InputTokens
		usage.CandidatesTokens = parsed.Usage.OutputTokens
		usage.TotalTokens = parsed.Usage.TotalTokens
	}
	result.UsageMetadata = usage

	return result, nil
}

func (g *Generator) downloadImage(ctx context.Context, rawURL string, fallbackMIME string) ([]byte, string, error) {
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
		return nil, "", openaiHTTPError(resp, rawURL)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "", err
	}

	mimeType := fallbackMIME
	if ct := resp.Header.Get("Content-Type"); ct != "" {
		if mediaType, _, err := mime.ParseMediaType(ct); err == nil && mediaType != "" {
			mimeType = mediaType
		}
	}

	return data, mimeType, nil
}

func buildGeneratePayload(model string, prompt string, config *imagegen.GenerateConfig) map[string]any {
	payload := map[string]any{
		"model":  model,
		"prompt": prompt,
	}

	if config == nil {
		return payload
	}

	if size := resolveSize(model, config); size != "" {
		payload["size"] = size
	}

	if config.OutputFormat != "" {
		payload["output_format"] = config.OutputFormat.String()
	}

	for key, value := range config.ProviderOptions[imagegen.ProviderOpenAI] {
		if isAllowedJSONOption(key) {
			payload[key] = value
		}
	}

	return payload
}

func buildEditMultipart(model string, instruction string, images []imagegen.InputImage, config *imagegen.GenerateConfig) (*bytes.Buffer, string, error) {
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)

	if err := writer.WriteField("model", model); err != nil {
		return nil, "", err
	}
	if err := writer.WriteField("prompt", instruction); err != nil {
		return nil, "", err
	}

	fieldName := "image"
	if len(images) > 1 {
		fieldName = "image[]"
	}
	for i, img := range images {
		if len(img.Data) == 0 {
			return nil, "", fmt.Errorf("image %d: multipart edit requires inline image bytes when mixing binary inputs", i)
		}
		filename := fmt.Sprintf("image_%d.%s", i, extensionForMIME(img.MIMEType))
		if err := writeImagePart(writer, fieldName, filename, img.MIMEType, img.Data); err != nil {
			return nil, "", err
		}
	}

	if config != nil {
		opts := config.ProviderOptions[imagegen.ProviderOpenAI]

		if size := resolveSize(model, config); size != "" {
			if _, overridden := opts["size"]; !overridden {
				if err := writer.WriteField("size", size); err != nil {
					return nil, "", err
				}
			}
		}

		if config.OutputFormat != "" {
			if _, overridden := opts["output_format"]; !overridden {
				if err := writer.WriteField("output_format", config.OutputFormat.String()); err != nil {
					return nil, "", err
				}
			}
		}

		for key, value := range opts {
			if key == "mask" || key == "markup" {
				if err := writeOverlayOption(writer, key, value); err != nil {
					return nil, "", err
				}
				continue
			}
			if !isAllowedMultipartOption(key) {
				continue
			}
			if err := writer.WriteField(key, fmt.Sprint(value)); err != nil {
				return nil, "", err
			}
		}
	}

	if err := writer.Close(); err != nil {
		return nil, "", err
	}

	return &buf, writer.FormDataContentType(), nil
}

func writeOverlayOption(writer *multipart.Writer, field string, value any) error {
	switch v := value.(type) {
	case imagegen.InputImage:
		if len(v.Data) == 0 {
			return fmt.Errorf("%s requires inline PNG image data", field)
		}
		mimeType := v.MIMEType
		if mimeType == "" {
			mimeType = "image/png"
		}
		return writeImagePart(writer, field, field+"."+extensionForMIME(mimeType), mimeType, v.Data)
	case *imagegen.InputImage:
		if v == nil || len(v.Data) == 0 {
			return fmt.Errorf("%s requires inline PNG image data", field)
		}
		mimeType := v.MIMEType
		if mimeType == "" {
			mimeType = "image/png"
		}
		return writeImagePart(writer, field, field+"."+extensionForMIME(mimeType), mimeType, v.Data)
	case []byte:
		if len(v) == 0 {
			return fmt.Errorf("%s cannot be empty", field)
		}
		return writeImagePart(writer, field, field+".png", "image/png", v)
	default:
		return fmt.Errorf("unsupported %s option type %T", field, value)
	}
}

func writeImagePart(writer *multipart.Writer, fieldName, filename, mimeType string, data []byte) error {
	h := make(textproto.MIMEHeader)
	h.Set("Content-Disposition", fmt.Sprintf(`form-data; name="%s"; filename="%s"`, fieldName, filename))
	if mimeType == "" {
		mimeType = "image/png"
	}
	h.Set("Content-Type", mimeType)

	part, err := writer.CreatePart(h)
	if err != nil {
		return err
	}
	_, err = part.Write(data)
	return err
}

func allURIOnly(images []imagegen.InputImage) bool {
	if len(images) == 0 {
		return false
	}
	for _, img := range images {
		if len(img.Data) > 0 || img.URI == "" {
			return false
		}
	}
	return true
}

func hasBinaryEditOverlay(config *imagegen.GenerateConfig) bool {
	if config == nil {
		return false
	}
	opts := config.ProviderOptions[imagegen.ProviderOpenAI]
	if opts == nil {
		return false
	}
	_, hasMask := opts["mask"]
	_, hasMarkup := opts["markup"]
	return hasMask || hasMarkup
}

func requestedOutputFormat(config *imagegen.GenerateConfig) string {
	if config == nil {
		return "png"
	}
	if opts := config.ProviderOptions[imagegen.ProviderOpenAI]; opts != nil {
		if format, ok := opts["output_format"].(string); ok && format != "" {
			return format
		}
	}
	if config.OutputFormat != "" {
		return config.OutputFormat.String()
	}
	return "png"
}

func isAllowedJSONOption(key string) bool {
	switch key {
	case "quality", "complexity", "background", "output_compression",
		"output_format", "n", "size", "moderation", "user",
		"input_fidelity", "frame_count", "frame_duration_ms":
		return true
	default:
		return false
	}
}

func isAllowedMultipartOption(key string) bool {
	return isAllowedJSONOption(key)
}

// resolveSize maps GenerateConfig dimensions/size/aspect ratio to an OpenAI size string.
func resolveSize(model string, config *imagegen.GenerateConfig) string {
	if config == nil {
		return ""
	}
	if config.Width > 0 && config.Height > 0 {
		return fmt.Sprintf("%dx%d", config.Width, config.Height)
	}

	if config.Size == "" && (config.AspectRatio == "" || config.AspectRatio == imagegen.AspectRatioAuto) {
		return ""
	}

	// Legacy gpt-image-2 supports standard 1024x1024, 1536x1024, 1024x1536 presets.
	if model == APIModelGPTImage2 {
		switch config.AspectRatio {
		case imagegen.AspectRatio3x2, imagegen.AspectRatio16x9, imagegen.AspectRatio4x3, imagegen.AspectRatio21x9:
			return "1536x1024"
		case imagegen.AspectRatio2x3, imagegen.AspectRatio9x16, imagegen.AspectRatio3x4:
			return "1024x1536"
		default:
			return "1024x1024"
		}
	}

	// Base 1K dimensions (all multiples of 16, within OpenAI's 1:3 to 3:1 aspect bounds).
	var w, h int
	switch config.AspectRatio {
	case "", imagegen.AspectRatio1x1:
		w, h = 1024, 1024
	case imagegen.AspectRatio3x2:
		w, h = 1536, 1024
	case imagegen.AspectRatio2x3:
		w, h = 1024, 1536
	case imagegen.AspectRatio4x3:
		w, h = 1280, 960
	case imagegen.AspectRatio3x4:
		w, h = 960, 1280
	case imagegen.AspectRatio4x5:
		w, h = 1024, 1280
	case imagegen.AspectRatio5x4:
		w, h = 1280, 1024
	case imagegen.AspectRatio16x9:
		w, h = 1536, 864
	case imagegen.AspectRatio9x16:
		w, h = 864, 1536
	case imagegen.AspectRatio21x9:
		w, h = 1792, 768
	default:
		return "auto"
	}

	switch config.Size {
	case imagegen.ImageSize2K:
		w, h = scaleToMaxEdge(w, h, 2048)
	case imagegen.ImageSize4K:
		w, h = scaleToMaxEdge(w, h, 4096)
	}

	return fmt.Sprintf("%dx%d", w, h)
}

func scaleToMaxEdge(w, h, maxEdge int) (int, int) {
	if w >= h {
		scaledH := roundToMultiple16(h * maxEdge / w)
		return roundToMultiple16(maxEdge), scaledH
	}
	scaledW := roundToMultiple16(w * maxEdge / h)
	return scaledW, roundToMultiple16(maxEdge)
}

func roundToMultiple16(v int) int {
	r := ((v + 8) / 16) * 16
	if r < 16 {
		return 16
	}
	return r
}

func mimeTypeForFormat(format string) string {
	switch strings.ToLower(strings.TrimSpace(format)) {
	case "jpeg", "jpg":
		return "image/jpeg"
	case "webp":
		return "image/webp"
	case "gif":
		return "image/gif"
	case "svg":
		return "image/svg+xml"
	default:
		return "image/png"
	}
}

func extensionForMIME(mimeType string) string {
	switch strings.ToLower(strings.TrimSpace(mimeType)) {
	case "image/jpeg":
		return "jpg"
	case "image/webp":
		return "webp"
	case "image/gif":
		return "gif"
	case "image/svg+xml":
		return "svg"
	default:
		return "png"
	}
}

func openaiHTTPError(resp *http.Response, model string) error {
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 8192))

	msg := strings.TrimSpace(string(body))
	var apiErr struct {
		Error struct {
			Message string `json:"message"`
			Type    string `json:"type"`
			Code    any    `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(body, &apiErr); err == nil && apiErr.Error.Message != "" {
		msg = apiErr.Error.Message
	}
	if msg == "" {
		msg = resp.Status
	}

	if resp.StatusCode == http.StatusTooManyRequests {
		retryAfter := 60 * time.Second
		if raw := strings.TrimSpace(resp.Header.Get("Retry-After")); raw != "" {
			if secs, err := strconv.Atoi(raw); err == nil && secs > 0 {
				retryAfter = time.Duration(secs) * time.Second
			}
		}
		return &imagegen.RateLimitError{
			RetryAfter: retryAfter,
			LimitType:  "requests",
			Model:      model,
			Err:        fmt.Errorf("OpenAI API error: %s", msg),
		}
	}

	return fmt.Errorf("OpenAI API error %d: %s", resp.StatusCode, msg)
}

type imagesResponse struct {
	Created      int64           `json:"created"`
	Data         []imageDataItem `json:"data"`
	OutputFormat string          `json:"output_format"`
	Usage        *imageUsage     `json:"usage"`
}

type imageDataItem struct {
	B64JSON       string `json:"b64_json"`
	URL           string `json:"url"`
	RevisedPrompt string `json:"revised_prompt"`
}

type imageUsage struct {
	InputTokens  int `json:"input_tokens"`
	OutputTokens int `json:"output_tokens"`
	TotalTokens  int `json:"total_tokens"`
}
