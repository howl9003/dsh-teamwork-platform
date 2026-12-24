package modelmeta

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

type panicTransport struct{}

func (panicTransport) RoundTrip(*http.Request) (*http.Response, error) {
	panic("external model metadata transport must not be used")
}

func TestLookupsAreOffline(t *testing.T) {
	client := &http.Client{Transport: panicTransport{}}
	if got, err := Search(context.Background(), client, Query{Source: "models_dev", Provider: "openai", Query: "gpt"}); got != nil || !errors.Is(err, ErrDisabled) {
		t.Fatalf("Search = %v, %v; want nil, ErrDisabled", got, err)
	}
	if rate, date := ExchangeRate(context.Background(), client); rate != "" || date != "" {
		t.Fatalf("ExchangeRate = %q, %q; want empty", rate, date)
	}
	if got, err := Endpoints(context.Background(), client, "openai/gpt"); got != nil || !errors.Is(err, ErrDisabled) {
		t.Fatalf("Endpoints = %v, %v; want nil, ErrDisabled", got, err)
	}
}

func TestValidReasoningEfforts(t *testing.T) {
	if !ValidReasoningEfforts([]string{"low", "high", "max"}) {
		t.Fatal("valid efforts rejected")
	}
	if ValidReasoningEfforts([]string{"high", "high"}) || ValidReasoningEfforts([]string{"extreme"}) {
		t.Fatal("invalid efforts accepted")
	}
}
