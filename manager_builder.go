package imagegen

import (
	"log/slog"
)

// ManagerOption configures the Manager.
type ManagerOption func(*Manager)

// WithLogger sets a structured logger for the manager.
func WithLogger(logger *slog.Logger) ManagerOption {
	return func(m *Manager) {
		if logger == nil {
			logger = slog.Default()
		}
		m.logger = logger
	}
}

// WithStorage sets a storage backend for persisting generated images.
func WithStorage(storage Storage) ManagerOption {
	return func(m *Manager) {
		m.storage = storage
	}
}

// WithDefaultModel sets the default model used when config.Model is empty.
func WithDefaultModel(model Model) ManagerOption {
	return func(m *Manager) {
		m.defaultModel = model
	}
}

// WithProvider registers an additional provider and all models it supports.
func WithProvider(provider ImageGenerator) ManagerOption {
	return func(m *Manager) {
		m.RegisterProvider(provider)
	}
}

// WithProviders registers additional providers and all models they support.
func WithProviders(providers ...ImageGenerator) ManagerOption {
	return func(m *Manager) {
		for _, provider := range providers {
			m.RegisterProvider(provider)
		}
	}
}

// NewManager creates a Manager with the given providers and options.
//
// Example:
//
//	gen, err := gemini.NewWithAPIKey(ctx, apiKey)
//	if err != nil {
//	    return err
//	}
//	manager := imagegen.NewManager(gen)
//
// With options:
//
//	manager := imagegen.NewManager(gen,
//	    imagegen.WithLogger(slog.Default()),
//	    imagegen.WithDefaultModel(imagegen.ModelNanoBanana2),
//	)
func NewManager(defaultProvider ImageGenerator, opts ...ManagerOption) *Manager {
	m := New()

	m.RegisterProvider(defaultProvider)

	for _, opt := range opts {
		opt(m)
	}

	return m
}
