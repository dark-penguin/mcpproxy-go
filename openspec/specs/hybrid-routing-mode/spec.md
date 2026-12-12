# hybrid-routing-mode Specification

## Purpose

Provides a hybrid MCP routing mode that eliminates the tool-discovery round-trip by embedding a compact catalog of all visible tools directly in `describe_tool`'s description, making every tool signature available in the system prompt from the first message while preserving schema-on-demand detail for invocation.

## Requirements

### Requirement: Hybrid routing mode is selectable

The system SHALL accept `hybrid` as a valid value for the `routing_mode` configuration field and activate hybrid-mode behavior when selected.

#### Scenario: Config set to hybrid mode
- **WHEN** the proxy configuration has `routing_mode` set to `"hybrid"`
- **THEN** the system initializes and serves the hybrid-mode tool surface instead of any other mode's surface

#### Scenario: Invalid routing mode rejected
- **WHEN** the proxy configuration has `routing_mode` set to a value not in `{retrieve_tools, direct, code_execution, hybrid}`
- **THEN** the system rejects the configuration with a validation error

### Requirement: Hybrid mode exposes describe_tool with inline catalog

In hybrid mode, the system SHALL register `describe_tool` as the sole discovery tool. Its description SHALL embed a compact catalog of every currently visible upstream tool using the existing `toolsig.Render` algorithm.

#### Scenario: Agent sees catalog in first message
- **WHEN** an agent connects to a proxy configured in hybrid mode and receives its initial tool list
- **THEN** `describe_tool`'s description contains one line per visible tool in the format `<server>:<tool> (sig) first-sentence`, with no prior discovery call required

#### Scenario: Catalog reflects current tool set
- **WHEN** an upstream server adds or removes a tool while hybrid mode is active
- **THEN** `describe_tool`'s description is regenerated to include the new tool set, and subsequent agent connections see the updated catalog

### Requirement: Hybrid mode does not register retrieve_tools

In hybrid mode, the system SHALL NOT register the `retrieve_tools` tool. Discovery is handled entirely by the inline catalog in `describe_tool`.

#### Scenario: retrieve_tools absent from hybrid surface
- **WHEN** an agent connects to a proxy configured in hybrid mode
- **THEN** the tool list does not include `retrieve_tools`

### Requirement: Hybrid mode returns describe_tool responses in full

In hybrid mode, `describe_tool` responses SHALL be returned in full without truncation. This holds inherently: no routing mode truncates `describe_tool` *responses* today (the 250-token `describeToolTokenBudget` caps only the tool *definition* size), so hybrid requires no budget carve-out.

#### Scenario: Large schema returned in full
- **WHEN** an agent calls `describe_tool` in hybrid mode for a tool with a large input schema
- **THEN** the response contains the complete schema without token-limit truncation

### Requirement: Hybrid mode preserves call-tool invocation path

In hybrid mode, the system SHALL register `call_tool_read`, `call_tool_write`, and `call_tool_destructive` for tool invocation. Approval gates, quarantine checks, and scope filters apply at call time exactly as in other modes.

#### Scenario: Call-tool works identically to retrieve_tools mode
- **WHEN** an agent calls `call_tool_read` in hybrid mode with valid parameters for a visible tool
- **THEN** the invocation succeeds with the same approval, quarantine, and scope behavior as in `retrieve_tools` mode

### Requirement: Hybrid mode respects existing scope and quarantine filters

The inline catalog in `describe_tool`'s description SHALL include only tools that pass the current user's scope filters and are not quarantined. Tools excluded by these filters MUST NOT appear in the catalog.

#### Scenario: Quarantined tool excluded from catalog
- **WHEN** a tool is quarantined while hybrid mode is active
- **THEN** that tool does not appear in `describe_tool`'s inline catalog and cannot be invoked via any call-tool variant

### Requirement: Existing routing modes are unchanged

The system SHALL NOT modify the behavior, tool surface, or configuration of `retrieve_tools`, `direct`, or `code_execution` modes when hybrid mode is added.

#### Scenario: Retrieve_tools mode unaffected by hybrid addition
- **WHEN** the proxy is configured in `retrieve_tools` mode after the hybrid mode feature is deployed
- **THEN** its tool surface, behavior, and configuration remain identical to pre-deployment state
