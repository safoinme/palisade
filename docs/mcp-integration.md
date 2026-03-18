# MCP Integration

Palisade exposes infrastructure safety tools to AI agents via the [Model Context Protocol (MCP)](https://modelcontextprotocol.io). This document covers registration, tool definitions, annotations, interaction patterns, and error handling.

---

## Table of Contents

- [What is MCP and Why It Matters](#what-is-mcp-and-why-it-matters)
- [Starting the MCP Server](#starting-the-mcp-server)
- [Agent Registration](#agent-registration)
  - [Claude Code](#claude-code)
  - [OpenAI Codex CLI](#openai-codex-cli)
  - [Cursor](#cursor)
  - [Generic MCP Clients](#generic-mcp-clients)
- [Tool Definitions](#tool-definitions)
  - [terraform_plan](#terraform_plan)
  - [terraform_apply](#terraform_apply)
  - [blast_radius](#blast_radius)
  - [check_policy](#check_policy)
  - [state_list](#state_list)
  - [approve_operation](#approve_operation)
- [Tool Annotations](#tool-annotations)
- [Read-First, Write-Gated Pattern](#read-first-write-gated-pattern)
- [Error Response Format](#error-response-format)
- [Example Agent Interaction Flow](#example-agent-interaction-flow)

---

## What is MCP and Why It Matters

The Model Context Protocol (MCP) is a standard for connecting AI systems with external tools and data sources. By exposing Palisade as an MCP server, any MCP-compatible AI agent can:

- Run guarded Terraform plans with automatic risk analysis
- Check policies before making infrastructure changes
- Request and receive approval through a controlled workflow
- Apply changes only after proper authorization

This ensures that AI agents operating on infrastructure are subject to the same safety guardrails as human operators, without requiring custom integration code for each agent.

---

## Starting the MCP Server

### Stdio Mode (recommended for local agents)

```bash
palisade serve --mcp
```

The MCP server communicates over stdin/stdout using the MCP protocol. This is the standard mode for agents that launch the server as a subprocess.

### HTTP Mode

The server supports HTTP transport via Streamable HTTP at `http://{host}:{port}` (default: `127.0.0.1:9090`).

### Server Identity

The MCP server identifies itself as:
- **Name**: `palisade`
- **Version**: `0.1.0`

---

## Agent Registration

### Claude Code

Generate the hook configuration:

```bash
palisade setup claude-code
```

This outputs a `PreToolUse` hook configuration that intercepts Bash tool calls. Add it to `.claude/settings.json`:

```json
{
  "hooks": {
    "PreToolUse": [
      {
        "matcher": "Bash",
        "hooks": [
          {
            "type": "command",
            "command": "palisade plan --json --dir ."
          }
        ]
      }
    ]
  }
}
```

Alternatively, register Palisade as an MCP server for direct tool access. Claude Code supports MCP servers natively.

### OpenAI Codex CLI

Generate the MCP configuration:

```bash
palisade setup codex
```

Add the output to your Codex MCP configuration:

```json
{
  "mcpServers": {
    "palisade": {
      "command": "palisade",
      "args": ["serve", "--mcp"]
    }
  }
}
```

### Cursor

Add Palisade as an MCP server in Cursor's settings:

```json
{
  "mcpServers": {
    "palisade": {
      "command": "palisade",
      "args": ["serve", "--mcp"]
    }
  }
}
```

### Generic MCP Clients

Any MCP-compatible client can connect to Palisade by launching it as a subprocess in stdio mode:

```
command: palisade
args: ["serve", "--mcp"]
```

---

## Tool Definitions

The MCP server registers 6 tools. Each tool has typed parameters, descriptions, and annotation hints.

### terraform_plan

Run `terraform plan`, analyze blast radius, evaluate policies, and produce a decision.

**Annotations**: `readOnlyHint: true`, `destructiveHint: false`

**Parameters:**

| Name | Type | Required | Description |
|---|---|---|---|
| `working_dir` | `string` | Yes | Path to the Terraform working directory |
| `vars` | `object` | No | Terraform input variables as key-value pairs |
| `targets` | `string[]` | No | List of resource addresses to target |
| `var_files` | `string[]` | No | List of `.tfvars` file paths |

**Response:**

```json
{
  "operation_id": "op_a1B2c3D4",
  "plan_hash": "abc123...",
  "blast_radius": {
    "score": 12.0,
    "level": "LOW",
    "total_resources": 3,
    "creates": 2,
    "updates": 1,
    "deletes": 0,
    "replaces": 0,
    "resources": [
      { "address": "aws_s3_bucket.logs", "action": "create", "risk_score": 3.0 }
    ]
  },
  "policy_results": [
    { "name": "block_public_s3", "source": "builtin", "result": "pass" }
  ],
  "decision": "ALLOW",
  "approval_required": false,
  "expires_at": ""
}
```

When `approval_required` is `true`, the agent must call `approve_operation` before `terraform_apply`.

---

### terraform_apply

Apply a previously planned Terraform operation. Requires a valid approval token.

**Annotations**: `readOnlyHint: false`, `destructiveHint: true`

**Parameters:**

| Name | Type | Required | Description |
|---|---|---|---|
| `operation_id` | `string` | Yes | The operation ID from a previous `terraform_plan` call |

**Pre-conditions:**
- Operation must be in `approved` status
- If `terraform.state_snapshot` is enabled, state is snapshotted before apply

**Response:**

```json
{
  "operation_id": "op_a1B2c3D4",
  "status": "success",
  "added": 2,
  "changed": 1,
  "destroyed": 0,
  "duration_ms": 45230,
  "state_snapshot": "op_a1B2c3D4.tfstate"
}
```

---

### blast_radius

Analyze a Terraform plan JSON file and compute the blast radius score.

**Annotations**: `readOnlyHint: true`, `destructiveHint: false`

**Parameters:**

| Name | Type | Required | Description |
|---|---|---|---|
| `plan_json_path` | `string` | Yes | Path to the Terraform plan JSON file |

**Response:**

```json
{
  "score": 45.0,
  "level": "MEDIUM",
  "total_resources": 8,
  "creates": 3,
  "updates": 2,
  "deletes": 1,
  "replaces": 2,
  "resources": [
    { "address": "aws_db_instance.main", "action": "delete", "risk_score": 100.0 }
  ]
}
```

---

### check_policy

Evaluate OPA/Rego policies against a Terraform plan JSON file.

**Annotations**: `readOnlyHint: true`, `destructiveHint: false`

**Parameters:**

| Name | Type | Required | Description |
|---|---|---|---|
| `plan_json_path` | `string` | Yes | Path to the Terraform plan JSON file |
| `policy_filter` | `string[]` | No | List of policy names to evaluate (evaluates all if empty) |

**Response:**

```json
{
  "policy_results": [
    {
      "name": "block_public_s3",
      "source": "builtin",
      "result": "pass",
      "messages": []
    },
    {
      "name": "require_tags",
      "source": "builtin",
      "result": "warn",
      "messages": ["Resource 'aws_s3_bucket.data' is missing required tag 'Environment'"]
    }
  ],
  "bundle_hash": "a1b2c3d4..."
}
```

---

### state_list

List all resources currently tracked in Terraform state.

**Annotations**: `readOnlyHint: true`, `destructiveHint: false`

**Parameters:**

| Name | Type | Required | Description |
|---|---|---|---|
| `working_dir` | `string` | Yes | Path to the Terraform working directory |

**Response:**

```json
{
  "resources": [
    "aws_s3_bucket.logs",
    "aws_s3_bucket.data",
    "aws_iam_role.lambda"
  ]
}
```

---

### approve_operation

Generate an approval token for a pending operation, allowing it to proceed to `terraform_apply`.

**Annotations**: `readOnlyHint: false`, `destructiveHint: false`

**Parameters:**

| Name | Type | Required | Description |
|---|---|---|---|
| `operation_id` | `string` | Yes | The operation ID to approve |
| `approver` | `string` | No | Identity of the approver (defaults to `"mcp-client"`) |

**Pre-conditions:**
- Operation must be in `pending_approval` status

**Response:**

```json
{
  "approved": true,
  "operation_id": "op_a1B2c3D4",
  "token_id": "apt_x1Y2z3W4",
  "approver": "mcp-client",
  "expires_at": "2026-03-07T11:15:22Z"
}
```

---

## Tool Annotations

MCP tool annotations help agents understand the safety characteristics of each tool:

| Tool | `readOnlyHint` | `destructiveHint` | Safety Profile |
|---|---|---|---|
| `terraform_plan` | `true` | `false` | Safe to call freely; only reads/analyzes |
| `terraform_apply` | `false` | `true` | Destructive; modifies infrastructure |
| `blast_radius` | `true` | `false` | Pure analysis, no side effects |
| `check_policy` | `true` | `false` | Pure evaluation, no side effects |
| `state_list` | `true` | `false` | Read-only state query |
| `approve_operation` | `false` | `false` | Writes approval token; not destructive to infrastructure |

Agents should use these annotations to:
- Freely call read-only tools for information gathering
- Require confirmation or additional checks before calling destructive tools
- Understand the blast radius of each tool invocation

---

## Read-First, Write-Gated Pattern

Palisade enforces a **read-first, write-gated** interaction pattern:

```
┌─────────────────────────────────────────────────────────────┐
│                    Agent Workflow                            │
│                                                             │
│  1. terraform_plan (read-only)                              │
│     ↓                                                       │
│  2. Review blast_radius + policy results                    │
│     ↓                                                       │
│  3. If ALLOW: terraform_apply directly                      │
│     If REVIEW: approve_operation → terraform_apply          │
│     If BLOCK: Stop, fix issues                              │
│                                                             │
└─────────────────────────────────────────────────────────────┘
```

Key safety properties:
- **No blind applies**: `terraform_apply` requires a prior `terraform_plan` that produced an operation ID
- **Approval gating**: Operations requiring review must be approved before apply
- **Plan binding**: The approval token is bound to the specific plan hash; re-planning invalidates the approval
- **Time-limited**: Approval tokens expire based on `approval.token_ttl`

---

## Error Response Format

All errors are returned as MCP tool errors with actionable messages:

```json
{
  "isError": true,
  "content": [
    {
      "type": "text",
      "text": "missing required parameter: working_dir. Provide the path to your Terraform directory."
    }
  ]
}
```

Common error patterns:

| Error | Cause | Resolution |
|---|---|---|
| `missing required parameter: X` | Required parameter not provided | Include the parameter |
| `working_dir "X" is not a valid directory` | Directory doesn't exist | Check path |
| `terraform plan failed: ...` | Terraform error | Ensure `terraform init` has been run |
| `operation "X" not found` | Invalid operation ID | Run `terraform_plan` first |
| `operation "X" is in status "Y", not approved` | Apply without approval | Call `approve_operation` first |
| `operation "X" is in status "Y", not pending_approval` | Approve non-pending op | Only pending_approval ops can be approved |

---

## Example Agent Interaction Flow

A complete agent interaction for deploying infrastructure changes:

```
Agent → terraform_plan(working_dir: "./infra/prod")
  ← {operation_id: "op_abc", decision: "REVIEW", approval_required: true, ...}

Agent → [Presents blast radius and policy results to user]

Agent → approve_operation(operation_id: "op_abc", approver: "user@example.com")
  ← {approved: true, token_id: "apt_xyz", expires_at: "2026-03-07T12:00:00Z"}

Agent → terraform_apply(operation_id: "op_abc")
  ← {status: "success", added: 2, changed: 0, destroyed: 0, duration_ms: 30150}
```

For low-risk changes:

```
Agent → terraform_plan(working_dir: "./infra/dev")
  ← {operation_id: "op_def", decision: "ALLOW", approval_required: false, ...}

Agent → terraform_apply(operation_id: "op_def")
  ← {status: "success", added: 1, changed: 0, destroyed: 0, duration_ms: 12500}
```

For blocked changes:

```
Agent → terraform_plan(working_dir: "./infra/prod")
  ← {operation_id: "op_ghi", decision: "BLOCK", ...
     policy_results: [{name: "block_public_s3", result: "fail",
       messages: ["S3 bucket 'aws_s3_bucket.data' has public ACL 'public-read'"]}]}

Agent → [Reports policy violation to user, suggests fix]
```
