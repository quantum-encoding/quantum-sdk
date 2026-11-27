package qai

import (
	"context"
	"net/http"
	"testing"
)

// modelDeprecatedBody is what deprecated_models.go writes for a request
// naming a deprecated model; the replacement also rides
// Qai-Model-Replacement.
const modelDeprecatedBody = `{"error":{"message":"model \"claude-sonnet-4-6\" is deprecated — use \"claude-sonnet-5-5\" (see /qai/v1/models)","type":"invalid_request","code":"MODEL_DEPRECATED"}}`

func TestListModelsReadsDeprecationAndReplacement(t *testing.T) {
	c := newTestClient(t, http.StatusOK, nil, `{"models":[
		{"id":"claude-sonnet-4-6","provider":"anthropic","display_name":"Claude Sonnet 4.6","deprecated":true,"replacement":"claude-sonnet-5-5"},
		{"id":"claude-sonnet-5-5","provider":"anthropic","display_name":"Claude Sonnet 5.5"}]}`, nil)
	models, err := c.ListModels(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !models[0].Deprecated || models[0].Replacement != "claude-sonnet-5-5" {
		t.Errorf("deprecated entry = %+v", models[0])
	}
	if models[1].Deprecated || models[1].Replacement != "" {
		t.Errorf("served entry = %+v", models[1])
	}
}

func TestChatNamingADeprecatedModelCarriesTheReplacement(t *testing.T) {
	c := newTestClient(t, http.StatusBadRequest,
		map[string]string{"Qai-Model-Replacement": "claude-sonnet-5-5"}, modelDeprecatedBody, nil)
	_, err := c.Chat(context.Background(), &ChatRequest{
		Model:    "claude-sonnet-4-6",
		Messages: []ChatMessage{{Role: "user", Content: "hi"}},
	})
	if !IsModelDeprecatedError(err) {
		t.Fatalf("want MODEL_DEPRECATED, got %v", err)
	}
	apiErr := err.(*APIError)
	if apiErr.StatusCode != http.StatusBadRequest || apiErr.Replacement != "claude-sonnet-5-5" {
		t.Errorf("api error = %+v", apiErr)
	}
}

func TestChatStreamNamingADeprecatedModelIsRefusedBeforeStreaming(t *testing.T) {
	c := newTestClient(t, http.StatusBadRequest,
		map[string]string{"Qai-Model-Replacement": "claude-sonnet-5-5"}, modelDeprecatedBody, nil)
	_, err := c.ChatStream(context.Background(), &ChatRequest{
		Model:    "claude-sonnet-4-6",
		Messages: []ChatMessage{{Role: "user", Content: "hi"}},
	})
	if !IsModelDeprecatedError(err) {
		t.Fatalf("want MODEL_DEPRECATED, got %v", err)
	}
}

func TestGetPricingDecodesTheMapKeyedByModelID(t *testing.T) {
	// routes_meta.go handlePricing writes {"pricing": {<id>: entry}, "count", "margin"}.
	c := newTestClient(t, http.StatusOK, nil, `{"pricing":{
		"grok-imagine-image":{"provider":"xai","model":"grok-imagine-image","display_name":"Grok Imagine","category":"Image","per_unit_price":0.077,"price_unit":"per image"},
		"claude-sonnet-5-5":{"provider":"anthropic","model":"claude-sonnet-5-5","display_name":"Claude Sonnet 5.5","category":"Text","input_per_million":3.3,"output_per_million":16.5}},
		"count":2,"margin":0.1}`, nil)
	pricing, err := c.GetPricing(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(pricing) != 2 {
		t.Fatalf("want 2 entries, got %d", len(pricing))
	}
	if pricing[0].ID != "claude-sonnet-5-5" || pricing[0].InputPerMillion != 3.3 || pricing[0].Provider != "anthropic" {
		t.Errorf("first entry = %+v", pricing[0])
	}
	if pricing[1].ID != "grok-imagine-image" || pricing[1].DisplayName != "Grok Imagine" {
		t.Errorf("second entry = %+v", pricing[1])
	}
}
