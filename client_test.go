package veidamcp

import (
	"context"
	"testing"
)

func TestSelectUnlimitedTier(t *testing.T) {
	if got := SelectUnlimitedTier("gpt-image-2-6", "2K", 1).Name; got != "Basic" {
		t.Fatalf("expected Basic, got %s", got)
	}
	if got := SelectUnlimitedTier("nano-banana-3", "4K", 2).Name; got != "Plus" {
		t.Fatalf("expected Plus, got %s", got)
	}
	if got := SelectUnlimitedTier("seedream-5-5", "4K", 4).Name; got != "Pro" {
		t.Fatalf("expected Pro, got %s", got)
	}
}

func TestLiveMCPToolsDiscovery(t *testing.T) {
	c := NewClient("")
	tools, err := c.ListTools(context.Background())
	if err != nil {
		t.Fatalf("ListTools failed: %v", err)
	}
	if len(tools) < 4 {
		t.Fatalf("expected >=4 MCP tools, got %d", len(tools))
	}
}
