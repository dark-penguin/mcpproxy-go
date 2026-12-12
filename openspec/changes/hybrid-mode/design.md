# Design

## Context

See proposal.md — Why. mcpproxy currently supports three routing modes (`retrieve_tools`, `direct`, `code_execution`), each with its own tool-surface builder and pre-built MCP server instance dispatched via `GetMCPServerForMode`. The existing `toolsig.Render` package already produces compact signatures (~30–40 tokens/tool) with first-sentence descriptions. The `describe_tool` implementation enforces a 250-token output budget (`describeToolTokenBudget`) that works for on-demand schema retrieval but is incompatible with an inline catalog approach.

Key files:
- `internal/config/config.go` — routing mode constants and validation (lines 31–33, 3019, 3348)
- `internal/server/mcp_routing.go` — mode builders (`buildCallToolModeTools`, `buildDirectModeTools`, `buildCodeExecModeTools`), server init, dispatch
- `internal/server/mcp_describe_tool.go` — `describe_tool` builder, token budget constant
- `internal/toolsig/signature.go` — `Render()`, `FirstSentence()`

## Goals / Non-Goals

**Goals:**
- Add a fourth routing mode (`hybrid`) that embeds the full compact tool catalog in `describe_tool`'s description
- Reuse existing infrastructure: `toolsig.Render`, scope/quarantine filters, call-tool invocation path, upstream change notifications
- Keep the hybrid server as a separate pre-built instance alongside existing mode servers

**Non-Goals:**
- Changing behavior of any existing routing mode
- Modifying the eager proxy path or persistence schema
- Altering authentication, approval gates, or quarantine logic
- Building a new catalog format — reusing `toolsig.Render` output as-is

## Decisions

### 1. New builder function vs. parameterizing existing one

**Decision:** Create a new `buildHybridModeTools()` function.

**Rationale:** The hybrid mode's tool set differs from `retrieve_tools` in two ways (no `retrieve_tools`, modified `describe_tool`). Parameterizing the existing builder would add conditional complexity for a small delta. A separate builder is cleaner, easier to test, and avoids risk of regression in the default mode.

**Alternative considered:** Add a `hybridMode bool` parameter to `buildCallToolModeTools()`. Rejected because it couples two modes that share little beyond the call-tool trio.

### 2. Token budget bypass mechanism

**Decision:** Pass an unlimited-budget flag (or `0` sentinel) when constructing `describe_tool` for hybrid mode, rather than modifying the global constant.

**Rationale:** The 250-token cap is pinned by goldens and tests for other modes. A per-instance override avoids touching shared constants or breaking existing assertions. The flag is checked at response time in the describe_tool handler.

**Alternative considered:** Remove the constant entirely. Rejected — it protects other modes from unbounded responses.

### 3. Catalog rebuild hook

**Decision:** Register a callback on the existing upstream change notification path (`notifyToolAddition` / `notifyToolDeletion`) that regenerates the hybrid server's `describe_tool` description string.

**Rationale:** These notifications already fire when tools are added or removed. Reusing them avoids polling, new event channels, or coupling to the eager proxy internals. The callback rebuilds the catalog string from the current visible tool set (respecting scope/quarantine) and updates the tool definition in-place on the hybrid server.

### 4. Catalog content format

**Decision:** Use `toolsig.Render(paramsJSON, description)` for each tool, producing `<server>:<tool> (sig) first-sentence` lines.

**Rationale:** User confirmed this is the preferred format — richer than name-only, and the compact signature already encodes required/optional params, types, enums, and lossy markers. At ~30–40 tokens per tool, even 100 tools fit in a reasonable description size.

**Alternative considered:** Leaner `name: first-sentence` only (mcpjungle style). Rejected — loses parameter visibility that helps agents construct calls without an extra round-trip.

### 5. Server instance lifecycle

**Decision:** Add a new field to the proxy server struct (e.g., `hybridServer`) initialized in `initRoutingModeServers()` alongside existing mode servers, dispatched via a new `case` in `GetMCPServerForMode()`.

**Rationale:** Follows the established pattern exactly. Each mode gets its own pre-built server instance; dispatch is a simple switch. No lazy initialization or dynamic construction needed.

## Risks / Trade-offs

- **Large catalog size** → With many upstream tools (100+), the `describe_tool` description could grow large. Mitigation: the compact format keeps per-tool cost low (~30–40 tok); this is inherent to the mode's design choice and acceptable for the target use case.
- **Rebuild latency on tool changes** → Regenerating the full catalog string on every add/remove event adds brief CPU work. Mitigation: catalog generation is string concatenation over cached signature data; negligible compared to MCP round-trips.
- **Test coverage gap** → New mode requires new tests for builder, dispatch, token budget bypass, and rebuild hook. Mitigation: tasks.md includes dedicated test tasks following existing patterns.