# Tasks

## 1. Config and constants

- [x] 1.1 Add `RoutingModeHybrid = "hybrid"` constant to `internal/config/config.go`, add it to the valid-modes map, and verify existing tests still pass (`go test ./internal/config/...`)
- [x] 1.2 Add a unit test asserting `hybrid` is accepted as a valid routing mode and that invalid modes are still rejected; run `go test ./internal/config/... -run TestRoutingMode` to confirm

## 2. Hybrid tool-set builder

- [x] 2.1 Implement `buildHybridModeTools()` in `internal/server/mcp_routing.go`: include `describe_tool`, `call_tool_read`, `call_tool_write`, `call_tool_destructive`, and supporting tools; exclude `retrieve_tools`; verify with a unit test that the returned tool list matches expectations
- [x] 2.2 Implement per-session catalog generation: a `ToolFilterFunc` attached only to the hybrid server rewrites `describe_tool`'s description at `tools/list` time, building the catalog from the direct-catalog snapshot filtered by `toolVisibleToSession` (scope/quarantine), each line `<server>:<tool> (sig) first-sentence` via the shared sigCache; verify with a unit test
- [x] 2.3 Unlimited token budget: N/A — describe_tool responses are never truncated in any mode today (`describeToolTokenBudget` caps only the tool *definition* size), so hybrid is inherently unlimited; no code change needed

## 3. Server wiring and dispatch

- [x] 3.1 Add `hybridServer` field to the proxy server struct, initialize it in `initRoutingModeServers()` using `buildHybridModeTools()`, add `case config.RoutingModeHybrid` to `GetMCPServerForMode()`; verify with a unit test that dispatch returns the hybrid server instance
- [x] 3.2 Hot-reload: no dedicated `RefreshHybridModeTools` needed — the per-session filter reads `loadDirectCatalog()` live on every `tools/list`, and the existing `RefreshDirectModeTools()` (fired on `servers.changed`) republishes that same catalog, so hybrid reflects tool add/remove automatically; verified existing Routing/Direct/Refresh/Describe tests still pass

## 4. Catalog rebuild hook

- [x] 4.1 N/A — superseded by the per-session design (2.2): the catalog is rebuilt from the live direct-catalog snapshot on every `tools/list`, so tool add/remove is reflected automatically with no static rebuild callback. No code needed.

## 5. Integration verification

- [x] 5.1 Ran `go test ./internal/...`: 94 packages ok, hybrid unit tests pass, focused Routing/Direct/Refresh/Describe suite green (96s). The 5 failing packages are all pre-existing/environmental, none from this change — verified: config `ReadOnlyDir` + runtime `SaveFailure` fail on a clean stash baseline (root bypasses chmod/write perms), logs `OSSpecificLogDirs` is OS-path-dependent, server `MCPProtocolEdgeCases`/`BinaryMetricsEndpoint` need a built binary (`MCPPROXY_BINARY_PATH`) the container lacks
- [x] 5.2 Manual smoke test passed against a live hybrid-mode proxy (server-everything upstream, 13 tools): `tools/list` shows describe_tool + call_tool_read/write/destructive and NO retrieve_tools; describe_tool's description carries the inline catalog in `<server>:<tool> (sig) first-sentence` form (e.g. `everything:echo (message*:str) Echoes back the input string`); a real `call_tool_read` of `everything:echo` returned `Echo: hybrid-smoke-hello` end-to-end