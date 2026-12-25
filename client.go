// Package veidamcp provides a zero-dependency Go client for Veida AI's hosted
// Streamable HTTP MCP endpoint (https://veida.ai/api/mcp) and OpenAI-compatible
// REST API (https://veida.ai/api/v1).
package veidamcp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	DefaultBaseURL = "https://veida.ai"
	DefaultMCPPath = "/api/mcp"
)

// UnlimitedTier describes a Veida AI flat-rate unlimited subscription tier.
type UnlimitedTier struct {
	Name            string
	MonthlyUSD      float64
	MaxResolution   string
	ConcurrentSlots int
	ModelsScope     string
}

// SelectUnlimitedTier returns the matching paid unlimited tier for a model, resolution, and concurrency.
func SelectUnlimitedTier(model, resolution string, concurrency int) UnlimitedTier {
	res := strings.ToUpper(strings.TrimSpace(resolution))
	if (model == "gpt-image-2-5" || model == "gpt-image-2-6") && res != "4K" && concurrency <= 1 {
		return UnlimitedTier{Name: "Basic", MonthlyUSD: 14.99, MaxResolution: "2K", ConcurrentSlots: 1, ModelsScope: "GPT Image 2.5 & 2.6"}
	}
	if concurrency <= 2 {
		return UnlimitedTier{Name: "Plus", MonthlyUSD: 24.99, MaxResolution: "4K", ConcurrentSlots: 2, ModelsScope: "All 14 models"}
	}
	if concurrency <= 4 {
		return UnlimitedTier{Name: "Pro", MonthlyUSD: 89.99, MaxResolution: "4K", ConcurrentSlots: 4, ModelsScope: "All 14 models"}
	}
	return UnlimitedTier{Name: "Max", MonthlyUSD: 149.99, MaxResolution: "4K", ConcurrentSlots: 8, ModelsScope: "All 14 models"}
}

// Client calls Veida AI's Streamable HTTP MCP and OpenAI-compatible /api/v1 endpoints.
type Client struct {
	BaseURL    string
	APIKey     string
	HTTPClient *http.Client
}

// NewClient creates a Veida MCP client. Leave apiKey empty for public tool discovery.
func NewClient(apiKey string) *Client {
	return &Client{
		BaseURL:    DefaultBaseURL,
		APIKey:     apiKey,
		HTTPClient: &http.Client{Timeout: 35 * time.Second},
	}
}

type rpcRequest struct {
	JSONRPC string      `json:"jsonrpc"`
	ID      int64       `json:"id"`
	Method  string      `json:"method"`
	Params  interface{} `json:"params"`
}

// Tool describes an exposed MCP tool returned by tools/list.
type Tool struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// ListTools queries https://veida.ai/api/mcp with JSON-RPC tools/list over Streamable HTTP.
func (c *Client) ListTools(ctx context.Context) ([]Tool, error) {
	body, err := json.Marshal(rpcRequest{JSONRPC: "2.0", ID: 1, Method: "tools/list", Params: map[string]any{}})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(c.BaseURL, "/")+DefaultMCPPath, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	req.Header.Set("User-Agent", "veida-mcp-go/0.1.0")
	if c.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.APIKey)
	}
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("veida mcp HTTP %d: %s", resp.StatusCode, string(raw))
	}
	payload := string(raw)
	for _, line := range strings.Split(payload, "\n") {
		if strings.HasPrefix(line, "data: ") {
			payload = strings.TrimPrefix(line, "data: ")
			break
		}
	}
	var out struct {
		Result struct {
			Tools []Tool `json:"tools"`
		} `json:"result"`
	}
	if err := json.Unmarshal([]byte(payload), &out); err != nil {
		return nil, err
	}
	return out.Result.Tools, nil
}
