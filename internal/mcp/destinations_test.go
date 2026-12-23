package mcp

import (
	"context"
	"github.com/mark3labs/mcp-go/mcp"
	"testing"
)

func TestDestinationGuard(t *testing.T) {
	dev := NewServer(&Config{Mode: "hyperfocused"})
	qas := NewServer(&Config{Mode: "hyperfocused", ReadOnly: true})
	registerDestinations(map[string]*Server{"DEV": dev, "QAS": qas})
	handler := dev.mcpServer.ListTools()["SAP"].Handler
	for _, args := range []map[string]any{
		{"destination": nil}, {"destination": "TYPO"}, {"params": map[string]any{"destination": "QAS"}}, {"destinaton": "QAS"},
		{"destination": "QAS", "action": "edit"}, {"destination": "QAS", "action": "debug"}, {"destination": "QAS", "action": "test"},
		{"destination": "QAS", "action": "system", "params": map[string]any{"type": "release_transport"}},
		{"destination": "QAS", "action": "i18n", "params": map[string]any{"op": "texts_set"}},
		{"destination": "QAS", "action": "query", "params": map[string]any{"sql": "DELETE FROM demo"}},
	} {
		var r mcp.CallToolRequest
		r.Params.Arguments = args
		res, err := handler(context.Background(), r)
		if err != nil || res == nil || !res.IsError {
			t.Errorf("expected rejection for %v", args)
		}
	}
}
func TestDestinationReadPolicy(t *testing.T) {
	for _, a := range []string{"search", "query", "read", "info", "grep", "revisions"} {
		if !destinationRead(map[string]any{"action": a}, map[string]any{"sql": "SELECT mandt FROM t000"}) {
			t.Error(a)
		}
	}
}
