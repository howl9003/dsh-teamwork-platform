// Package modelmeta keeps the model-reference validation used by the hardened
// local-first fork. Upstream lookups against Models.dev, OpenRouter and
// Frankfurter are intentionally removed: no outbound catalogue or FX requests
// are made from this package.
package modelmeta

import (
	"context"
	"errors"
	"net/http"
	"slices"
)

// ErrDisabled is returned by lookup functions removed from this fork.
var ErrDisabled = errors.New("external model metadata and pricing lookups are disabled in this local-first fork")

// Model is retained as the API wire shape for generated clients. No local or
// remote lookup produces instances of it in this fork.
type Model struct {
	ID               string            `json:"id"`
	Name             string            `json:"name"`
	Provider         string            `json:"provider"`
	ContextWindow    *int64            `json:"contextWindow,omitempty"`
	MaxTokens        *int64            `json:"maxTokens,omitempty"`
	Vision           *bool             `json:"vision,omitempty"`
	ReasoningEfforts *[]string         `json:"reasoningEfforts,omitempty"`
	OutputModalities []string          `json:"outputModalities,omitempty"`
	Prices           map[string]string `json:"prices"`
}

// Query is the former lookup input, retained only for source compatibility.
type Query struct {
	Source   string
	Provider string
	Query    string
}

// Endpoint is the former OpenRouter endpoint wire shape.
type Endpoint struct {
	Tag           string            `json:"tag"`
	Provider      string            `json:"provider"`
	Quantization  string            `json:"quantization,omitempty"`
	ContextWindow *int64            `json:"contextWindow,omitempty"`
	MaxTokens     *int64            `json:"maxTokens,omitempty"`
	Prices        map[string]string `json:"prices"`
}

// Search is disabled: the fork never contacts Models.dev or OpenRouter.
func Search(context.Context, *http.Client, Query) ([]Model, error) {
	return nil, ErrDisabled
}

// ExchangeRate is disabled: the fork never contacts a currency-rate service.
func ExchangeRate(context.Context, *http.Client) (string, string) {
	return "", ""
}

// Endpoints is disabled: the fork never contacts OpenRouter.
func Endpoints(context.Context, *http.Client, string) ([]Endpoint, error) {
	return nil, ErrDisabled
}

// ValidReasoningEfforts accepts the effort IDs the desktop adapter can send.
func ValidReasoningEfforts(efforts []string) bool {
	seen := map[string]bool{}
	for _, effort := range efforts {
		if !slices.Contains([]string{"minimal", "low", "medium", "high", "xhigh", "max"}, effort) || seen[effort] {
			return false
		}
		seen[effort] = true
	}
	return true
}
