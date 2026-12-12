package server

import (
	"context"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
)

// hybridCatalogPrefix is prepended to describe_tool's description on the hybrid
// surface so an agent knows the catalog below is authoritative and that full
// schemas still come from calling describe_tool itself.
const hybridCatalogHeader = "INLINE TOOL CATALOG (server:tool (signature) first-sentence):\n"

// buildHybridCatalog renders the per-session compact catalog of every tool this
// caller can see, one line each as `<server>:<tool> (sig) first-sentence`.
//
// It reads the scope-blind directCatalog snapshot and filters per caller with
// toolVisibleToSession, so an out-of-scope or quarantined tool never appears.
// Signatures come from the shared sigCache (warm on this path), matching how the
// compact retrieve_tools entries render — the catalog cannot drift from what
// describe_tool would return for the same id.
func (p *MCPProxyServer) buildHybridCatalog(ctx context.Context) string {
	cat := p.loadDirectCatalog()
	if cat == nil {
		return ""
	}

	names := cat.DisplayNames()
	lines := make([]string, 0, len(names))
	for _, name := range names {
		entry, ok := cat.Lookup(name)
		if !ok || entry == nil {
			continue
		}
		// Per-session visibility: scope + quarantine + approval gates. A tool the
		// caller cannot see must not appear in the catalog (spec FR).
		if visible, _ := p.toolVisibleToSession(ctx, entry.ServerName, entry.ToolName); !visible {
			continue
		}

		sig := p.sigCache.Get(entry.Hash, entry.ParamsJSON, entry.Description)
		id := entry.ServerName + ":" + entry.ToolName
		line := id + " " + sig.Sig
		if sig.Desc != "" {
			line += " " + sig.Desc
		}
		lines = append(lines, line)
	}
	// DisplayNames() is already sorted; keep insertion order for determinism.
	return strings.Join(lines, "\n")
}

// hybridCatalogToolFilter rewrites describe_tool's description on the HYBRID
// server only, embedding the caller-visible catalog. It is attached solely to
// p.hybridServer in initRoutingModeServers — never to the shared opts — so the
// direct, code-execution, and retrieve_tools surfaces keep their existing static
// describe_tool descriptions byte-for-byte.
//
// mcp-go serves a filter's RETURN value on tools/list (server.filteredTools),
// so returning a copy of describe_tool with the augmented description is what
// reaches the wire. All other tools pass through untouched.
func (p *MCPProxyServer) hybridCatalogToolFilter(ctx context.Context, tools []mcp.Tool) []mcp.Tool {
	catalog := p.buildHybridCatalog(ctx)
	out := make([]mcp.Tool, 0, len(tools))
	for _, t := range tools {
		if t.Name == "describe_tool" {
			t.Description = hybridCatalogHeader + catalog
		}
		out = append(out, t)
	}
	return out
}
