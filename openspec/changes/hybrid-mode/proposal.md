# Proposal

## Why

Agents do not reliably call `retrieve_tools` or `describe_tool` before invoking upstream tools — they rush straight to API calls with guessed parameters, fail, and retry blindly. The tool catalog is hidden behind a discovery round-trip that models skip. Embedding the full compact catalog directly in `describe_tool`'s description makes it visible in the system prompt from the very first message, eliminating the discovery gap entirely.

## What Changes

- **Add** a new routing mode `hybrid` to mcpproxy's mode system (alongside existing `retrieve_tools`, `direct`, and `code_execution` modes).
- **In hybrid mode**, `describe_tool`'s description embeds the full compact catalog — every visible tool rendered as `<server>:<tool> (sig) first-sentence` using the existing `toolsig.Render` algorithm — so the agent sees all available tools and their parameter signatures for free at discovery time.
- **In hybrid mode**, `retrieve_tools` is not registered; discovery is handled entirely by the inline catalog in `describe_tool`'s description.
- **In hybrid mode**, `describe_tool`'s token budget is unlimited (the 250-token cap is lifted) since the description now carries the full catalog.
- **All visible tools** are included in the catalog, respecting existing scope and quarantine filters.
- **A rebuild hook** regenerates `describe_tool`'s description when tools are added or removed, reusing existing upstream change notifications.
- **No changes** to existing routing modes (`retrieve_tools`, `direct`, `code_execution`), the eager proxy path, persistence schema, or authentication model.

## Capabilities

### New Capabilities
- `hybrid-routing-mode`: A new MCP routing mode that exposes `describe_tool` with an inline compact catalog of all visible tools in its description, plus `call_tool_read/write/destructive` for invocation — eliminating the discovery round-trip while preserving schema-on-demand detail.

### Modified Capabilities
<!-- None. Existing routing modes are unchanged. -->

## Impact

- **Code:** `internal/config/config.go` (new `RoutingModeHybrid` constant + validation); `internal/server/mcp_routing.go` (new `buildHybridModeTools()` builder, new server field, `GetMCPServerForMode` case, `initRoutingModeServers` wiring, rebuild hook); `internal/server/mcp_describe_tool.go` (token budget carve-out for hybrid mode).
- **Behavior:** Hybrid mode becomes available as an opt-in routing mode. Existing modes and all non-hybrid endpoints are unchanged.
- **No new dependencies.** No changes to persistence schema, authentication model, or upstream proxy logic.
