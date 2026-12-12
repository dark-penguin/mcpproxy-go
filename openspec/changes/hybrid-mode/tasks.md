# Tasks

## 1. Config and constants

- [ ] 1.1 Add `RoutingModeHybrid = "hybrid"` constant to `internal/config/config.go`, add it to the valid-modes map, and verify existing tests still pass (`go test ./internal/config/...`)
- [ ] 1.2 Add a unit test asserting `hybrid` is accepted as a valid routing mode and that invalid modes are still rejected; run `go test ./internal/config/... -run TestRoutingMode` to confirm

## 2. Hybrid tool-set builder

- [ ] 2.1 Implement `buildHybridModeTools()` in `internal/server/mcp_routing.go`: include `describe_tool` (with unlimited budget flag), `call_tool_read`, `call_tool_write`, `call_tool_destructive`, and supporting tools; exclude `retrieve_tools`; verify with a unit test that the returned tool list matches expectations
- [ ] 2.2 Implement catalog generation logic: iterate all visible tools (respecting scope/quarantine filters), call `toolsig.Render` for each, format as `<server>:<tool> (sig) first-sentence`, and embed the result in `describe_tool`'s description; verify with a unit test that the generated description contains expected tool lines
- [ ] 2.3 Add unlimited token budget support to `internal/server/mcp_describe_tool.go`: accept a per-instance budget override (0 or sentinel = unlimited), bypass truncation when set; verify with a unit test that large schemas are returned in full under hybrid mode and capped under other modes

## 3. Server wiring and dispatch

- [ ] 3.1 Add `hybridServer` field to the proxy server struct, initialize it in `initRoutingModeServers()` using `buildHybridModeTools()`, add `case config.RoutingModeHybrid` to `GetMCPServerForMode()`; verify with a unit test that dispatch returns the hybrid server instance
- [ ] 3.2 Wire hot-reload: ensure `Refresh*` methods (if any apply) rebuild or update the hybrid server when configuration changes; verify existing refresh tests still pass

## 4. Catalog rebuild hook

- [ ] 4.1 Register a callback on upstream tool add/remove notifications that regenerates the hybrid server's `describe_tool` description from the current visible tool set; verify with a unit test that adding/removing a tool triggers catalog regeneration and the updated description reflects the change

## 5. Integration verification

- [ ] 5.1 Run full test suite (`go test ./internal/...`) and confirm no regressions in existing routing modes
- [ ] 5.2 Manual smoke test: start proxy with `routing_mode: "hybrid"`, connect an MCP client, verify `describe_tool` description contains the inline catalog, call a tool via `call_tool_read`, and confirm it works end-to-end