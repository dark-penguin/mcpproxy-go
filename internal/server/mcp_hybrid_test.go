package server

import (
	"context"
	"strings"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
	mcpserver "github.com/mark3labs/mcp-go/server"
	"github.com/smart-mcp-proxy/mcpproxy-go/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// TestBuildHybridModeTools_ToolSet verifies the hybrid builder exposes
// describe_tool + the three call-tool variants and does NOT expose
// retrieve_tools (spec: hybrid mode omits retrieve_tools).
func TestBuildHybridModeTools_ToolSet(t *testing.T) {
	proxy := &MCPProxyServer{
		logger: zap.NewNop(),
		config: &config.Config{EnableCodeExecution: true},
	}
	tools := proxy.buildHybridModeTools()

	names := make(map[string]bool, len(tools))
	for _, st := range tools {
		names[st.Tool.Name] = true
	}

	assert.True(t, names["describe_tool"], "hybrid mode must expose describe_tool")
	assert.True(t, names["call_tool_read"], "hybrid mode must expose call_tool_read")
	assert.True(t, names["call_tool_write"], "hybrid mode must expose call_tool_write")
	assert.True(t, names["call_tool_destructive"], "hybrid mode must expose call_tool_destructive")
	assert.False(t, names["retrieve_tools"], "hybrid mode must NOT expose retrieve_tools")
}

// TestGetMCPServerForMode_Hybrid verifies dispatch returns the hybrid server
// instance for the hybrid routing mode.
func TestGetMCPServerForMode_Hybrid(t *testing.T) {
	mainServer := mcpserver.NewMCPServer("main", "1.0.0", mcpserver.WithToolCapabilities(true))
	hybridServer := mcpserver.NewMCPServer("hybrid", "1.0.0", mcpserver.WithToolCapabilities(true))

	proxy := &MCPProxyServer{
		server:        mainServer,
		hybridServer:   hybridServer,
		callToolServer: mcpserver.NewMCPServer("call_tool", "1.0.0", mcpserver.WithToolCapabilities(true)),
	}

	assert.Same(t, hybridServer, proxy.GetMCPServerForMode(config.RoutingModeHybrid))
	// Unknown mode still falls back to the main server.
	assert.Same(t, mainServer, proxy.GetMCPServerForMode("nope"))
}

// TestGetMCPServerForMode_HybridNilFallback verifies that when the hybrid
// server is nil, dispatch falls back to the main server rather than returning
// a nil instance.
func TestGetMCPServerForMode_HybridNilFallback(t *testing.T) {
	mainServer := mcpserver.NewMCPServer("main", "1.0.0", mcpserver.WithToolCapabilities(true))
	proxy := &MCPProxyServer{server: mainServer}
	assert.Same(t, mainServer, proxy.GetMCPServerForMode(config.RoutingModeHybrid))
}

// TestHybridCatalogToolFilter_RewritesDescribeOnly verifies the filter rewrites
// describe_tool's description and leaves every other tool untouched. With no
// catalog published, describe_tool gets just the header (empty catalog).
func TestHybridCatalogToolFilter_RewritesDescribeOnly(t *testing.T) {
	proxy := &MCPProxyServer{}

	in := []mcp.Tool{
		{Name: "describe_tool", Description: "original"},
		{Name: "call_tool_read", Description: "read-desc"},
	}
	out := proxy.hybridCatalogToolFilter(context.Background(), in)
	require.Len(t, out, 2)

	byName := map[string]mcp.Tool{}
	for _, tool := range out {
		byName[tool.Name] = tool
	}

	assert.True(t, strings.HasPrefix(byName["describe_tool"].Description, hybridCatalogHeader),
		"describe_tool description must carry the catalog header")
	assert.Equal(t, "read-desc", byName["call_tool_read"].Description,
		"other tools must be untouched by the filter")
}
