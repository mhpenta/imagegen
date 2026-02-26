# imagegen

Go library for AI image generation using Google Gemini.

## Installation

```bash
go get github.com/mhpenta/imagegen
```

## Usage

```go
gen, _ := gemini.NewWithAPIKey(ctx, os.Getenv("GEMINI_API_KEY"))
manager := imagegen.NewManager(gen)
defer manager.Close()

result, _ := manager.Generate(ctx, "A sunset over mountains", nil)
os.WriteFile("output.png", result.Images[0].Data, 0644)
```

## License

MIT