<file_map>
/Users/safoineelkhabich/work/palisade
├── docs
│   ├── approval-workflow.md *
│   ├── architecture.md *
│   ├── cli-reference.md *
│   ├── configuration.md *
│   ├── getting-started.md *
│   ├── mcp-integration.md *
│   ├── policies.md *
│   └── security.md *
├── internal
│   └── config
│       ├── config.go * +
│       ├── config_test.go * +
│       ├── defaults.go * +
│       ├── loader.go * +
│       └── validate.go * +
├── pkg
│   ├── analyze
│   │   ├── analyze_test.go * +
│   │   ├── blast_radius.go * +
│   │   └── plan.go * +
│   ├── audit
│   │   ├── audit_test.go * +
│   │   ├── logger.go * +
│   │   ├── store.go * +
│   │   └── token.go * +
│   ├── decide
│   │   ├── decide_test.go * +
│   │   └── engine.go * +
│   ├── execute
│   │   ├── command.go * +
│   │   ├── execute_test.go * +
│   │   └── executor.go * +
│   ├── intercept
│   │   ├── hook.go * +
│   │   ├── intercept_test.go * +
│   │   ├── parser.go * +
│   │   └── shim.go * +
│   ├── mcp
│   │   ├── handlers.go * +
│   │   ├── mcp_test.go * +
│   │   ├── server.go * +
│   │   └── tools.go * +
│   ├── models
│   │   ├── approval.go * +
│   │   ├── approval_test.go * +
│   │   ├── audit.go * +
│   │   ├── audit_test.go * +
│   │   ├── blast_radius.go * +
│   │   ├── operation.go * +
│   │   ├── operation_test.go * +
│   │   ├── outcome.go * +
│   │   └── policy.go * +
│   └── policy
│       ├── engine.go * +
│       ├── loader.go * +
│       └── policy_test.go * +
├── policies
│   ├── testdata
│   │   ├── plan_blocked_wildcard
│   │   │   └── plan.json
│   │   ├── plan_risky_delete
│   │   │   └── plan.json
│   │   └── plan_safe_create
│   │       └── plan.json
│   ├── block_database_deletion.rego *
│   ├── block_public_s3.rego *
│   ├── block_wildcard_iam.rego *
│   ├── require_tags.rego *
│   ├── warn_cost_spike.rego *
│   ├── block_security_group_widen.rego
│   ├── block_vpc_deletion.rego
│   ├── limit_change_count.rego
│   ├── policy_test.rego
│   ├── require_encryption.rego
│   └── require_naming_convention.rego
├── skills
│   └── terraform-safety
│       └── SKILL.md *
├── examples
│   ├── blocked-wildcard
│   │   ├── README.md
│   │   ├── expected-output.txt
│   │   └── main.tf
│   ├── risky-delete
│   │   ├── README.md
│   │   ├── expected-output.txt
│   │   └── main.tf
│   └── safe-create
│       ├── README.md
│       ├── expected-output.txt
│       └── main.tf
├── .palisade.yaml.example *
├── README.md *
├── go.mod *
├── .gitignore
├── .goreleaser.yml
├── .palisade-build-status.md
├── CONTRIBUTING.md
├── Dockerfile
├── LICENSE
└── go.sum


(* denotes selected files)
(+ denotes code-map available)
</file_map>
<file_contents>
File: /Users/safoineelkhabich/work/palisade/skills/terraform-safety/SKILL.md
```md
---
name: terraform-safety
description: Safe Terraform operations via Palisade gateway
allowed-tools: Bash, Read, Grep, Glob
---

# Rules

- Never run `terraform apply`, `terraform destroy`, or `terraform import` directly
- Always use the `palisade` CLI to run Terraform operations

# Workflow

1. **Plan** - Run `palisade plan` to generate and policy-check a Terraform plan
2. **Review** - Inspect the plan output and policy evaluation results
3. **Approve** - Run `palisade approve` to approve the plan for application
4. **Apply** - Run `palisade apply` to apply the approved plan
5. **Check audit** - Run `palisade audit` to verify the operation was recorded

```

File: /Users/safoineelkhabich/work/palisade/docs/getting-started.md
```md
# Getting Started with Palisade

Palisade is an infrastructure change guardian for AI agents. It analyzes, gates, and audits Terraform changes using blast radius scoring and policy-as-code evaluation.

This guide walks you through installation, initial setup, and your first guarded Terraform plan.

---

## Table of Contents

- [Prerequisites](#prerequisites)
- [Installation](#installation)
- [First-Time Setup](#first-time-setup)
- [Your First Guarded Plan](#your-first-guarded-plan)
- [Setting Up Agent Integration](#setting-up-agent-integration)
- [Understanding the Output](#understanding-the-output)
- [Next Steps](#next-steps)

---

## Prerequisites

| Requirement | Version | Notes |
|---|---|---|
| **Go** | 1.23+ | Required for `go install` method |
| **Terraform** | 1.5+ | Or OpenTofu (set `terraform.binary_path: tofu`) |
| **OS** | macOS, Linux | darwin/amd64, darwin/arm64, linux/amd64 |

Terraform must be initialized (`terraform init`) in the working directory before Palisade can run plans.

---

## Installation

### Homebrew (macOS / Linux)

```bash
brew install palisade-dev/tap/palisade
```

### Go Install

```bash
go install github.com/palisade-dev/palisade/cmd/palisade@latest
```

### Docker

```bash
docker pull ghcr.io/palisade-dev/palisade:latest
docker run --rm -v $(pwd):/workspace ghcr.io/palisade-dev/palisade plan --dir /workspace
```

### Binary Download

Download pre-built binaries from the [GitHub Releases](https://github.com/palisade-dev/palisade/releases) page. Extract and place `palisade` in your `$PATH`.

### Verify Installation

```bash
palisade --help
```

You should see:

```
Palisade - Infrastructure change guardian for AI agents

Usage:
  palisade [command]

Available Commands:
  plan        Run terraform plan with blast radius analysis and policy evaluation
  approve     Approve a pending operation
  apply       Apply an approved operation
  policy      Manage and test policies
  audit       Display audit log entries
  status      Show Palisade daemon status and pending approvals
  serve       Start the Palisade HTTP server
  setup       Generate integration configuration for AI agents
  init        Initialize Palisade in the current directory
```

---

## First-Time Setup

Initialize Palisade in your Terraform project root:

```bash
cd /path/to/your/terraform/project
palisade init
```

This creates:

```
.palisade.yaml           # Project configuration file
.palisade/               # Palisade data directory
  operations/            # Stored operation records
  snapshots/             # Terraform state snapshots
```

The generated `.palisade.yaml` contains sensible defaults. See the [Configuration Reference](configuration.md) for all options.

### Key Defaults

| Setting | Default | Effect |
|---|---|---|
| `blast_radius.auto_approve_below` | `25` | Plans scoring below 25 are auto-approved |
| `blast_radius.require_review_above` | `50` | Plans scoring 50+ require human approval |
| `policies.builtin` | `no_wildcard_iam`, `require_tags` | Active policy checks |
| `approval.token_ttl` | `1h` | Approval tokens expire after 1 hour |
| `approval.require_for_workspaces` | `production` | Production always requires approval |

---

## Your First Guarded Plan

Run a Palisade-guarded Terraform plan:

```bash
palisade plan --dir .
```

Palisade performs these steps automatically:

1. **Plan** - Runs `terraform plan` and captures JSON output
2. **Analyze** - Computes a blast radius score (0-100) based on resource actions and weights
3. **Evaluate** - Runs all active OPA/Rego policies against the plan
4. **Decide** - Produces one of three decisions: `ALLOW`, `REVIEW`, or `BLOCK`

### Example Output

```
Risk Analysis
  Blast Radius:       12.0/100 (LOW)
  Total Resources:    3
  Changes:            +2 create  ~1 update

  RESOURCE                                          ACTION     RISK
  aws_s3_bucket.logs                                create     3.0
  aws_s3_bucket.data                                create     3.0
  aws_iam_role.lambda                               update     2.0

Policy Results
  [PASS] block_public_s3 (builtin)
  [PASS] block_wildcard_iam (builtin)
  [WARN] require_tags (builtin)
       Resource 'aws_s3_bucket.logs' is missing required tag 'Environment'

Decision
  Result: ALLOW
  - blast radius score 12 is below auto-approve threshold 25

  Auto-approved.
  Run: palisade apply op_a1B2c3D4
```

### If Approval Is Required

When the decision is `REVIEW`, you must approve before applying:

```bash
palisade approve op_a1B2c3D4
```

This generates a time-limited, plan-bound approval token and proceeds to apply.

### If the Plan Is Blocked

When a policy returns `deny` (e.g., a public S3 bucket or wildcard IAM), the decision is `BLOCK`. You must fix the Terraform configuration and re-plan.

---

## Setting Up Agent Integration

### Claude Code

Generate the hook configuration:

```bash
palisade setup claude-code
```

This outputs a JSON hook configuration for Claude Code's `PreToolUse` hooks. Add it to your `.claude/settings.json` to intercept Bash tool calls that run Terraform.

### OpenAI Codex CLI

Generate the MCP server configuration:

```bash
palisade setup codex
```

This outputs MCP client configuration pointing to `palisade serve --mcp`. Add it to your Codex MCP configuration file.

### MCP Server (Universal)

Start the MCP server for any compatible AI agent:

```bash
palisade serve --mcp
```

The server exposes 6 tools via the Model Context Protocol. See [MCP Integration](mcp-integration.md) for full details.

### PATH Shim (Universal)

When `agents.universal.path_shim` is enabled (default: `true`), Palisade can install a PATH shim that intercepts raw `terraform` calls from any agent.

---

## Understanding the Output

### Blast Radius Score

The blast radius score (0-100) quantifies the potential impact of a Terraform plan:

| Score Range | Risk Level | Default Behavior |
|---|---|---|
| 0-24 | **LOW** | Auto-approved |
| 25-49 | **MEDIUM** | Allowed (no override) |
| 50-99 | **MEDIUM/HIGH** | Requires human review |
| 100 | **HIGH** | Blocked |

The score is computed from action weights (`create=1`, `update=2`, `replace=4`, `delete=5`), resource type weights (configurable), and a dependency bonus. See [Architecture](architecture.md) for the full algorithm.

### Policy Results

Each policy produces one of four results:

| Result | Icon | Effect |
|---|---|---|
| `pass` | `[PASS]` | No issue found |
| `warn` | `[WARN]` | Advisory warning, does not block |
| `approval_required` | `[REVIEW]` | Requires human approval |
| `fail` | `[FAIL]` | Hard block, plan cannot proceed |

See [Policies](policies.md) for the full policy reference.

### Decisions

The decision engine combines blast radius and policy results:

| Decision | Meaning |
|---|---|
| `ALLOW` | Plan can be applied immediately |
| `REVIEW` | Human must run `palisade approve` before apply |
| `BLOCK` | Plan is rejected, must fix and re-plan |

See [Approval Workflow](approval-workflow.md) for the full approval process.

---

## Next Steps

- **[Configuration Reference](configuration.md)** - Customize thresholds, weights, and policies
- **[Policy Authoring Guide](policies.md)** - Write custom Rego policies
- **[CLI Reference](cli-reference.md)** - Full command documentation
- **[MCP Integration](mcp-integration.md)** - Connect AI agents via MCP
- **[Architecture](architecture.md)** - Understand how Palisade works internally
- **[Security Model](security.md)** - Threat model and security properties
- **[Approval Workflow](approval-workflow.md)** - Deep dive into the approval system

```

File: /Users/safoineelkhabich/work/palisade/README.md
```md
<p align="center">
  <h1 align="center">Palisade</h1>
  <p align="center">
    <strong>A deterministic approval and policy layer between AI agents and Terraform apply.</strong>
  </p>
  <p align="center">
    <a href="https://github.com/palisade-dev/palisade/actions"><img src="https://img.shields.io/github/actions/workflow/status/palisade-dev/palisade/ci.yml?branch=main&style=flat-square" alt="CI"></a>
    <a href="https://github.com/palisade-dev/palisade/releases"><img src="https://img.shields.io/github/v/release/palisade-dev/palisade?style=flat-square&color=blue" alt="Release"></a>
    <a href="https://goreportcard.com/report/github.com/palisade-dev/palisade"><img src="https://goreportcard.com/badge/github.com/palisade-dev/palisade?style=flat-square" alt="Go Report Card"></a>
    <img src="https://img.shields.io/badge/go-%3E%3D1.23-00ADD8?style=flat-square" alt="Go Version">
    <a href="LICENSE"><img src="https://img.shields.io/badge/license-Apache--2.0-brightgreen?style=flat-square" alt="License"></a>
  </p>
</p>

---

- **Blast radius scoring** catches risky changes before they reach infrastructure
- **OPA policies** block dangerous patterns — wildcard IAM, public S3, unencrypted databases
- **Plan-hash-bound approval tokens** ensure what was reviewed is what gets applied

AI agents can write Terraform. Palisade makes sure they can't `terraform apply` a disaster.

## See It In Action

```
$ palisade plan

Risk Analysis
  Blast Radius:       29.0/100 (MEDIUM)
  Total Resources:    4
  Changes:            ~1 update  -2 delete  !1 replace

  RESOURCE                                           ACTION     RISK
  aws_db_instance.primary                            delete     110.0
  aws_db_instance.replica                            delete     110.0
  aws_dynamodb_table.sessions                        replace    60.0
  aws_security_group.web                             update     10.0

Policy Results
  [PASS] block-wildcard-iam (builtin)
  [PASS] require-tags (builtin)
  [PASS] require-encryption (builtin)
  [REVIEW] block-database-deletion (builtin)
       Deletion of database resource 'aws_db_instance.primary' requires approval
       Deletion of database resource 'aws_db_instance.replica' requires approval
  [REVIEW] block-security-group-widen (builtin)
       Security group 'aws_security_group.web' allows ingress from 0.0.0.0/0

Decision
  Result:             REVIEW
  - policy "block-database-deletion" requires approval
  - policy "block-security-group-widen" requires approval

Run `palisade approve <token>` to approve this operation.
```

The agent wanted to delete two databases and open a security group to the internet. Palisade stopped it cold.

## Quick Start

```bash
# Install
brew install palisade-dev/tap/palisade
# or: go install github.com/palisade-dev/palisade@latest

# Initialize in your Terraform project
cd your-terraform-project
palisade init

# Analyze your first plan
palisade plan

# Set up Claude Code integration (one command)
palisade setup claude-code
```

## How It Works

```
  terraform plan        blast radius         OPA/Rego            approve /          audit log
  JSON output           scoring              policies            reject             (hash-chain)

┌─────────────┐    ┌─────────────┐    ┌─────────────┐    ┌─────────────┐    ┌─────────────┐
│  INTERCEPT  │───▶│   ANALYZE   │───▶│   DECIDE    │───▶│   EXECUTE   │───▶│    AUDIT    │
└─────────────┘    └─────────────┘    └─────────────┘    └─────────────┘    └─────────────┘
       │                  │                  │                  │                  │
  Parse plan         Score 0-100        ALLOW / REVIEW     Apply with         Tamper-evident
  from agent         per resource        / BLOCK           bound token        JSONL log
```

Every `terraform apply` flows through five stages. No exceptions — not even for the agent that wrote the code.

## Agent Integration

### Claude Code

```bash
palisade setup claude-code
```

Installs a **PreToolUse hook** that intercepts `terraform` commands, an **MCP server** for tool-based interaction, and a **SKILL.md** that teaches the agent the safe workflow.

### OpenAI Codex CLI

```bash
palisade setup codex
```

Generates MCP server config and an exec policy that blocks direct `terraform apply`.

### Any MCP-Compatible Agent

```bash
palisade serve --mcp
```

Starts a stdio-based MCP server exposing all six Palisade tools. Works with any agent that supports the [Model Context Protocol](https://modelcontextprotocol.io).

## Built-in Policies

| Policy | Level | Description |
|--------|-------|-------------|
| `block_wildcard_iam` | **Block** | Prevents IAM policies with `Action: "*"` or `Principal: "*"` |
| `block_public_s3` | **Block** | Prevents S3 buckets with public ACLs |
| `require_encryption` | **Warn** | Flags unencrypted S3 buckets, RDS instances, and EBS volumes |
| `require_tags` | **Warn** | Flags resources missing required tags (configurable) |
| `require_naming_convention` | **Warn** | Flags resources not following `snake_case` naming |
| `warn_cost_spike` | **Warn** | Flags plans modifying more than 10 resources |
| `block_database_deletion` | **Approve** | Requires approval before deleting any database resource |
| `block_vpc_deletion` | **Approve** | Requires approval before deleting VPCs or subnets |
| `block_security_group_widen` | **Approve** | Requires approval for `0.0.0.0/0` ingress rules |
| `limit_change_count` | **Approve** | Requires approval when change count exceeds threshold |

## MCP Tools

| Tool | Type | Description |
|------|------|-------------|
| `terraform_plan` | read | Run plan, analyze blast radius, evaluate policies, produce decision |
| `terraform_apply` | write | Apply a previously planned operation (requires approval token) |
| `blast_radius` | read | Compute blast radius score from a plan JSON file |
| `check_policy` | read | Evaluate OPA policies against a plan JSON file |
| `state_list` | read | List resources tracked in Terraform state |
| `approve_operation` | write | Generate an approval token for a pending operation |

## Configuration

Create `.palisade.yaml` in your project root:

```yaml
version: "1"

blast_radius:
  auto_approve_below: 25      # Score < 25 → auto-approved
  require_review_above: 50    # Score >= 50 → requires human review
  resource_weights:
    aws_db_instance: 20.0     # Database changes are 20x more impactful
    aws_iam_policy: 5.0
    aws_vpc: 10.0

policies:
  builtin:
    - no_wildcard_iam
    - require_tags
    - block_database_deletion
  required_tags:
    - Environment
    - Team

approval:
  token_ttl: 1h
  require_for_workspaces:
    - production
  auto_approve_workspaces:
    - dev
```

See [`.palisade.yaml.example`](.palisade.yaml.example) for the full reference with all options documented.

## Custom Policies

Write policies in [Rego](https://www.openpolicyagent.org/docs/latest/policy-language/) and drop them in your policies directory:

```rego
package palisade.terraform

import rego.v1

# Block public databases — custom policy
deny contains msg if {
    some rc in input.resource_changes
    rc.type in {"aws_db_instance", "aws_rds_cluster"}
    rc.change.actions[_] in ["create", "update"]
    rc.change.after.publicly_accessible
    msg := sprintf("Database '%s' is publicly accessible", [rc.address])
}
```

Three rule heads control enforcement:
- **`deny`** — hard block, plan cannot proceed
- **`approve`** — requires human approval before apply
- **`warn`** — informational, does not block

```yaml
# .palisade.yaml
policies:
  custom_rego_dir: ./policies
```

## Architecture

```
cmd/palisade/          CLI (cobra)       plan, approve, apply, audit, setup, serve
pkg/intercept/         Intercept         Parse plans, hook into agent tool calls, PATH shim
pkg/analyze/           Analyze           Blast radius scoring, resource risk breakdown
pkg/policy/            Policy            OPA/Rego engine, built-in + custom policy loading
pkg/decide/            Decide            ALLOW / REVIEW / BLOCK decision logic
pkg/execute/           Execute           Guarded terraform apply with state snapshots
pkg/audit/             Audit             Hash-chained JSONL log, token management
pkg/mcp/               MCP Server        Model Context Protocol tools and handlers
pkg/models/            Models            Operations, policies, blast radius, audit entries
internal/config/       Config            YAML loader, validation, defaults
```

## Security Model

| Tier | Environment | Trust Boundary | Key Property |
|------|-------------|----------------|--------------|
| **Desktop** | Developer laptop | Same-user process | Hooks + MCP prevent accidental applies |
| **Controlled Runner** | CI/CD pipeline | Separate approval step | Plan hash binds review to exact changeset |
| **Brokered Execution** | Production | Dedicated approval service | Token TTL + hash chain = tamper-evident audit trail |

The plan hash is a SHA-256 digest of the full Terraform plan JSON. An approval token is bound to this hash — if the plan changes after review, the token is invalid.

## Roadmap

- **v0.1** — Terraform analysis, OPA policies, blast radius, MCP server, Claude Code + Codex integration
- **v0.2** — `kubectl` support (Kubernetes manifest analysis)
- **v0.3** — Pulumi support
- **Commercial** — SaaS control plane, team-based approval workflows, SSO

## Contributing

We welcome contributions! Please see [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines.

## License

Apache 2.0 — see [LICENSE](LICENSE) for details.

```

File: /Users/safoineelkhabich/work/palisade/docs/mcp-integration.md
```md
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

```

File: /Users/safoineelkhabich/work/palisade/docs/architecture.md
```md
# Architecture Overview

This document describes Palisade's internal architecture, component design, data flow, and integration mechanisms.

---

## Table of Contents

- [System Context](#system-context)
- [Component Architecture](#component-architecture)
- [Data Flow](#data-flow)
- [Blast Radius Scoring Algorithm](#blast-radius-scoring-algorithm)
- [Decision Engine](#decision-engine)
- [Integration Mechanisms](#integration-mechanisms)
- [Storage Layout](#storage-layout)
- [Deployment Tiers](#deployment-tiers)
- [Key Design Decisions](#key-design-decisions)

---

## System Context

```
┌──────────────┐     ┌──────────────┐     ┌──────────────────────┐
│  AI Agent    │────▸│  Palisade    │────▸│  Terraform CLI       │
│ (Claude Code,│     │              │     │                      │
│  Codex, etc.)│◂────│  Analyze,    │◂────│  plan, show, apply,  │
│              │     │  Gate,       │     │  state               │
└──────────────┘     │  Audit       │     └──────────────────────┘
                     │              │
                     │  ┌────────┐  │     ┌──────────────────────┐
                     │  │ OPA    │  │     │  .palisade/          │
                     │  │ Engine │  │────▸│  operations/          │
                     │  └────────┘  │     │  snapshots/           │
                     └──────────────┘     │  audit.jsonl          │
                                          └──────────────────────┘
```

Palisade sits between AI agents and Terraform, intercepting and analyzing changes before they reach infrastructure.

---

## Component Architecture

Palisade is organized into 9 packages:

| Package | Path | Responsibility |
|---|---|---|
| **cmd/palisade** | `cmd/palisade/` | CLI entry point (cobra commands), terminal output |
| **config** | `internal/config/` | Configuration loading, layering, validation, defaults |
| **models** | `pkg/models/` | Data structures: Operation, BlastRadius, Policy, Approval, Audit, Outcome |
| **analyze** | `pkg/analyze/` | Terraform plan parsing, blast radius computation |
| **policy** | `pkg/policy/` | OPA/Rego policy engine (embedded) |
| **decide** | `pkg/decide/` | Decision engine (ALLOW/REVIEW/BLOCK) |
| **audit** | `pkg/audit/` | Approval token generation/verification, audit logging, operation store |
| **mcp** | `pkg/mcp/` | MCP server, tool definitions, request handlers |

### Dependency Graph

```
cmd/palisade
  ├── internal/config
  ├── pkg/analyze
  ├── pkg/policy
  ├── pkg/decide
  ├── pkg/audit
  └── pkg/models

pkg/mcp
  ├── internal/config
  ├── pkg/analyze
  ├── pkg/policy
  ├── pkg/decide
  ├── pkg/audit
  └── pkg/models

pkg/decide
  ├── internal/config
  └── pkg/models

pkg/policy
  └── pkg/models

pkg/analyze
  └── pkg/models

pkg/audit
  └── pkg/models
```

`pkg/models` is the leaf dependency, containing pure data structures with no external package dependencies (other than stdlib).

---

## Data Flow

Every Terraform operation follows the **Plan → Analyze → Decide → Execute → Audit** pipeline:

```
┌─────────┐    ┌─────────┐    ┌─────────┐    ┌─────────┐    ┌─────────┐
│  PLAN   │───▸│ ANALYZE │───▸│ DECIDE  │───▸│ EXECUTE │───▸│  AUDIT  │
│         │    │         │    │         │    │         │    │         │
│ tf plan │    │ Blast   │    │ ALLOW / │    │ Approve │    │ Log     │
│ tf show │    │ Radius  │    │ REVIEW /│    │ Apply   │    │ Entry   │
│         │    │ Policy  │    │ BLOCK   │    │ Snapshot│    │ Hash    │
│         │    │ Eval    │    │         │    │         │    │ Chain   │
└─────────┘    └─────────┘    └─────────┘    └─────────┘    └─────────┘
```

### Detailed Step-by-Step

1. **Plan**: Execute `terraform plan -out=tfplan`, then `terraform show -json tfplan` to get plan JSON.

2. **Hash**: Compute SHA-256 of the plan JSON. This hash binds the approval token to the exact plan.

3. **Analyze - Blast Radius**: Parse the plan JSON into `TerraformPlan` struct, compute per-resource risk scores, aggregate into a 0-100 blast radius score, classify as LOW/MEDIUM/HIGH.

4. **Analyze - Policy**: Load all builtin and custom Rego policies. For each policy, evaluate `deny`, `approve`, and `warn` rule sets against the plan JSON. Produce `PolicyReport` per policy.

5. **Decide**: The decision engine combines blast radius score, policy results, blast radius thresholds, and workspace overrides to produce one of ALLOW, REVIEW, or BLOCK.

6. **Execute (conditional)**:
   - **ALLOW**: Can proceed directly to apply
   - **REVIEW**: Must obtain approval token first
   - **BLOCK**: Cannot proceed

7. **Apply**: Snapshot state (if enabled), run `terraform apply`, capture outcome (success/failed/partial).

8. **Audit**: Log each event with hash-chained entries.

---

## Blast Radius Scoring Algorithm

The blast radius score quantifies the potential impact of a Terraform plan. Implementation: `pkg/analyze/blast_radius.go`.

### Action Weights

Each Terraform action has a base weight reflecting its risk:

| Action | Weight | Rationale |
|---|---|---|
| `delete` | 5.0 | Data loss risk, hard to reverse |
| `replace` | 4.0 | Delete + create; downtime risk |
| `update` | 2.0 | Existing resource modification |
| `create` | 1.0 | New resource, lowest risk |
| `read` | 0.0 | No change |
| `no-op` | 0.0 | No change |

**Replace detection**: If `actions` is `["delete", "create"]`, it is classified as `replace` (weight 4.0).

### Resource Weights

Resource type weights are configurable via `blast_radius.resource_weights`. Default weight for unlisted types is `1.0`. Higher weights for critical resources (databases, IAM, VPCs) amplify their contribution to the score.

### Dependency Bonus

When multiple resources of the same type are changed, a dependency bonus increases the score:

```
dependency_bonus = 0.1 * (same_type_count - 1)
```

This reflects that changing many resources of the same type (e.g., 10 security groups) indicates correlated risk.

### Formula

```
resource_score = action_weight * resource_weight * (1 + dependency_bonus)
raw_total = sum(all resource_scores)
final_score = min(100, raw_total / 10.0)
```

The normalization factor of 10.0 ensures the score stays in the 0-100 range for typical plans.

### Risk Classification

| Score | Level |
|---|---|
| `< 25` | LOW |
| `25 - 74` | MEDIUM |
| `>= 75` | HIGH |

---

## Decision Engine

The decision engine (`pkg/decide/engine.go`) combines multiple signals to produce a final decision.

### Evaluation Steps (in order)

1. **Policy failures** → If any policy returned `fail`, decision is **BLOCK**. Exit early.

2. **Approval-required policies** → If any policy returned `approval_required`, decision is at least **REVIEW**.

3. **Blast radius thresholds** → If decision is not already REVIEW:
   - Score >= `require_review_above` → **REVIEW**
   - Score < `auto_approve_below` → **ALLOW**

4. **Workspace overrides** →
   - If workspace is in `require_for_workspaces` and decision is ALLOW → upgrade to **REVIEW**
   - If workspace is in `auto_approve_workspaces` and decision is not BLOCK → downgrade to **ALLOW**

### Decision Result

```go
type DecisionResult struct {
    Decision         Decision // ALLOW, REVIEW, BLOCK
    Reasons          []string // Human-readable explanation of each factor
    PolicyViolations []string // Names of failed policies (for BLOCK)
    ApprovalRequired bool     // Whether approval token is needed
}
```

---

## Integration Mechanisms

Palisade supports four integration mechanisms:

### 1. CLI Direct

Agents call `palisade plan`, `palisade approve`, `palisade apply` as shell commands.

### 2. MCP Server

The MCP server (`pkg/mcp/`) exposes 6 tools via the Model Context Protocol. Agents connect via stdio or HTTP. See [MCP Integration](mcp-integration.md).

### 3. Claude Code Hooks

Palisade can be configured as a `PreToolUse` hook for Claude Code, intercepting Bash tool calls. See [CLI Reference - setup claude-code](cli-reference.md#palisade-setup).

### 4. PATH Shim

When `agents.universal.path_shim` is enabled, Palisade can install a shim in `$PATH` that intercepts raw `terraform` calls from any agent, transparently routing them through Palisade's analysis pipeline.

---

## Storage Layout

All Palisade state is stored locally under `.palisade/`:

```
.palisade/
├── audit.jsonl                    # Hash-chained audit log (JSONL)
├── operations/
│   └── op_a1B2c3D4/
│       ├── operation.json         # Operation record (status, decision, etc.)
│       ├── plan.json              # Terraform plan JSON
│       ├── approval.json          # Approval token
│       └── outcome.json           # Apply outcome
└── snapshots/
    └── op_a1B2c3D4.tfstate        # Pre-apply state snapshot
```

### Operation Store

The `audit.Store` (`pkg/audit/store.go`) manages file-based persistence:

| Method | File | Description |
|---|---|---|
| `SaveOperation` / `LoadOperation` | `operation.json` | Full operation record |
| `SavePlanJSON` / `LoadPlanJSON` | `plan.json` | Terraform plan JSON |
| `SaveApproval` / `LoadApproval` | `approval.json` | Approval token |
| `SaveOutcome` | `outcome.json` | Apply outcome |
| `SaveStateSnapshot` | `snapshots/<op_id>.tfstate` | Pre-apply state |

---

## Deployment Tiers

Palisade supports progressive deployment complexity:

### Tier 1: CLI Only

- Single binary, no daemon
- `palisade plan` / `approve` / `apply` as shell commands
- Local file storage
- Suitable for individual developers

### Tier 2: MCP Server

- Palisade runs as a local MCP server
- Agents connect via stdio or HTTP
- Same local storage, but richer tool interface
- Suitable for AI agent workflows

### Tier 3: CI/CD Integration

- Palisade runs in CI/CD pipelines
- Plans are gated by exit codes
- Audit logs shipped to centralized storage
- Suitable for team workflows

### Tier 4: Enterprise (Future)

- Centralized policy management
- Enterprise-managed configuration layer
- SSO-based approval workflows
- Placeholder in config layering (`LoadWithDefaults`)

---

## Key Design Decisions

### Embedded OPA

Palisade embeds the OPA engine directly (via `github.com/open-policy-agent/opa/rego`) rather than requiring a separate OPA server. This ensures:
- Zero external dependencies at runtime
- Fast evaluation (in-process)
- Consistent behavior across deployments

### Plan-Bound Approval Tokens

Approval tokens are cryptographically bound to the specific plan they approve via:
- Plan hash (SHA-256 of plan JSON)
- Policy bundle hash (SHA-256 of all policy content)
- Workspace
- HMAC signature

This prevents approval token reuse across different plans or after policy changes. See [Approval Workflow](approval-workflow.md).

### Hash-Chained Audit Log

The audit log uses a hash chain where each entry includes the hash of the previous entry. This provides tamper evidence: modifying or deleting any entry breaks the chain. See [Security Model](security.md).

### Operation State Machine

Operations follow a defined state machine with explicit transitions:

```
pending_plan → planning → pending_analysis → analyzing → pending_decision
    ↓                                                        ↓
  failed ◂──────────────────────────────────────── approved / denied / pending_approval
                                                      ↓            ↓
                                                   applying     failed
                                                      ↓
                                                  completed / failed
```

Invalid transitions are rejected, ensuring operations always progress through the correct lifecycle. See [Approval Workflow](approval-workflow.md) for details.

```

File: /Users/safoineelkhabich/work/palisade/docs/approval-workflow.md
```md
# Approval Workflow

Deep dive into Palisade's approval system: token schema, verification process, audit log format, operation lifecycle, and rollback procedures.

---

## Table of Contents

- [Overview](#overview)
- [Operation Lifecycle](#operation-lifecycle)
- [Approval Token Schema](#approval-token-schema)
- [Token Generation](#token-generation)
- [Token Verification](#token-verification)
- [Audit Log](#audit-log)
  - [Entry Schema](#entry-schema)
  - [Event Types](#event-types)
  - [Sub-Record Types](#sub-record-types)
  - [Hash Chain](#hash-chain)
  - [Verification](#verification)
- [Rollback Procedures](#rollback-procedures)
- [Workspace-Based Overrides](#workspace-based-overrides)

---

## Overview

When a Terraform plan's decision is **REVIEW**, Palisade requires explicit human approval before the plan can be applied. The approval process:

1. Generates a cryptographically signed token bound to the specific plan
2. Records the approval in the audit log
3. Allows `terraform apply` to proceed only if the token passes all verification checks

This ensures that:
- The exact plan that was reviewed is what gets applied
- Approvals cannot be reused for different plans
- Approvals expire after a configurable TTL
- All approvals are auditable

---

## Operation Lifecycle

Every Terraform operation progresses through a state machine with explicit transitions.

### State Machine

```
pending_plan ──▸ planning ──▸ pending_analysis ──▸ analyzing ──▸ pending_decision
     │               │                │                │               │
     ▼               ▼                ▼                ▼               ▼
   failed          failed           failed           failed       ┌───┴───┐
                                                                  │       │
                                                             approved  denied
                                                                  │
                                                             pending_approval
                                                                  │
                                                             ┌────┴────┐
                                                             │         │
                                                          approved   denied
                                                             │
                                                          applying
                                                             │
                                                        ┌────┴────┐
                                                        │         │
                                                    completed   failed
```

### Status Definitions

| Status | Description |
|---|---|
| `pending_plan` | Operation created, waiting for `terraform plan` to run |
| `planning` | `terraform plan` is executing |
| `pending_analysis` | Plan complete, waiting for blast radius analysis |
| `analyzing` | Blast radius and policy evaluation in progress |
| `pending_decision` | Analysis complete, decision engine about to run |
| `approved` | Decision is ALLOW, or human has approved |
| `denied` | Decision is BLOCK |
| `pending_approval` | Decision is REVIEW, waiting for human approval |
| `applying` | `terraform apply` is executing |
| `completed` | Apply succeeded |
| `failed` | Any stage failed |

### Valid Transitions

| From | Allowed Transitions |
|---|---|
| `pending_plan` | `planning`, `failed` |
| `planning` | `pending_analysis`, `failed` |
| `pending_analysis` | `analyzing`, `failed` |
| `analyzing` | `pending_decision`, `failed` |
| `pending_decision` | `approved`, `denied`, `pending_approval`, `failed` |
| `pending_approval` | `approved`, `denied`, `failed` |
| `approved` | `applying`, `failed` |
| `applying` | `completed`, `failed` |

Invalid transitions are rejected by `Operation.TransitionTo()`, returning an error.

---

## Approval Token Schema

The `ApprovalToken` struct (`pkg/models/approval.go`) contains all fields needed for secure, plan-bound approval.

| Field | Type | Description |
|---|---|---|
| `token_id` | `string` | Unique identifier (format: `apt_` + 8 random alphanumeric chars) |
| `operation_id` | `string` | The operation this token approves |
| `plan_hash` | `string` | SHA-256 hash of the Terraform plan JSON |
| `workspace` | `string` | Terraform workspace name |
| `environment` | `string` | Optional environment identifier |
| `policy_bundle_hash` | `string` | SHA-256 hash of all loaded policy content at approval time |
| `policy_results_summary` | `string` | Summary of policy results |
| `blast_radius_score` | `float64` | Blast radius score at time of approval |
| `approver` | `string` | Identity of who approved (e.g., `"cli-user"`, `"mcp-client"`, email) |
| `approved_at` | `time.Time` | UTC timestamp of approval |
| `expires_at` | `time.Time` | UTC timestamp when token expires (`approved_at + token_ttl`) |
| `palisade_version` | `string` | Palisade version that generated the token |
| `signature` | `string` | HMAC-SHA256 hex signature over all fields |

### Example Token (JSON)

```json
{
  "token_id": "apt_x1Y2z3W4",
  "operation_id": "op_a1B2c3D4",
  "plan_hash": "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
  "workspace": "production",
  "environment": "",
  "policy_bundle_hash": "abc123...",
  "policy_results_summary": "",
  "blast_radius_score": 42.5,
  "approver": "cli-user",
  "approved_at": "2026-03-07T10:15:22Z",
  "expires_at": "2026-03-07T11:15:22Z",
  "palisade_version": "0.1.0",
  "signature": "d4f5e6..."
}
```

---

## Token Generation

Tokens are generated by `audit.GenerateToken()` (`pkg/audit/token.go`):

1. Create a new `ApprovalToken` with the operation's ID, plan hash, and workspace
2. Set `approver`, `expires_at` (approved_at + TTL), and `blast_radius_score`
3. Set `palisade_version` to `"0.1.0"`
4. Compute HMAC-SHA256 signature over the signing payload
5. Return the signed token

### Signing Payload

The payload is a pipe-delimited concatenation of all token fields:

```
{token_id}|{operation_id}|{plan_hash}|{workspace}|{environment}|
{policy_bundle_hash}|{policy_results_summary}|{blast_radius_score}|
{approver}|{approved_at_unix}|{expires_at_unix}|{palisade_version}
```

This is signed with HMAC-SHA256 using the signing key.

### Signing Keys

| Context | Key |
|---|---|
| CLI (`palisade approve`) | `"palisade-local-key"` |
| MCP (`approve_operation`) | `"palisade-signing-key"` |

> **Note**: These are hardcoded local-mode keys suitable for tamper detection in single-machine deployments. Enterprise deployments would use proper key management. See [Security Model](security.md).

---

## Token Verification

`audit.VerifyToken()` performs five checks before allowing apply:

| Check | Error if Failed | Purpose |
|---|---|---|
| `token.PlanHash == op.PlanHash` | `token plan hash does not match operation` | Ensures the approved plan is what's being applied |
| `time.Now() < token.ExpiresAt` | `approval token has expired` | Prevents stale approvals |
| `token.PolicyBundleHash == currentBundleHash` | `token policy bundle hash does not match current` | Detects policy changes since approval |
| `token.Workspace == op.Workspace` | `token workspace does not match operation` | Prevents cross-workspace reuse |
| `token.Verify(signingKey)` | `token HMAC signature is invalid` | Detects token tampering |

**All five checks must pass** for the apply to proceed. Failure of any check aborts the apply with a descriptive error.

### When Re-Approval Is Needed

You must re-run `palisade plan` and `palisade approve` when:
- The plan changes (new `terraform plan` produces different JSON)
- Policies are modified (bundle hash changes)
- The approval token expires
- The workspace changes

---

## Audit Log

The audit log provides a tamper-evident record of all Palisade operations.

### Entry Schema

Each audit entry (`pkg/models/audit.go`) contains:

| Field | Type | Description |
|---|---|---|
| `entry_id` | `string` | Sequential identifier (format: `aud_NNNNNN`) |
| `timestamp` | `time.Time` | UTC timestamp of the event |
| `prev_hash` | `string` | Hash of the previous audit entry (empty for first entry) |
| `event_type` | `string` | Type of event (see below) |
| `operation_id` | `string` | Associated operation ID |
| `agent` | `AgentInfo` | Agent name, version, PID (optional) |
| `terraform` | `TerraformInfo` | Dir, workspace, plan hash (optional) |
| `analysis` | `AnalysisInfo` | Blast radius report (optional) |
| `policy` | `PolicyInfo` | Policy evaluation results (optional) |
| `decision` | `DecisionInfo` | Decision and reason (optional) |
| `approval` | `ApprovalInfo` | Token ID and approver (optional) |
| `outcome` | `OutcomeInfo` | Apply status and resource counts (optional) |
| `entry_hash` | `string` | SHA-256 hash of this entry's key fields |

### Event Types

| Event Type | When Logged | Key Data |
|---|---|---|
| `plan_requested` | Plan initiated | Agent, Terraform dir |
| `plan_completed` | Plan and analysis done | Terraform info, blast radius, policy results, decision |
| `analysis_completed` | Blast radius computed | Analysis info |
| `policy_evaluated` | Policies evaluated | Policy results |
| `decision_made` | Decision produced | Decision, reason |
| `approval_granted` | Human approved | Token ID, approver |
| `apply_requested` | Apply initiated | Operation ID |
| `apply_completed` | Apply finished | Outcome (status, added, changed, destroyed) |

### Sub-Record Types

**AgentInfo:**
```json
{ "name": "claude-code", "version": "1.0", "pid": 12345 }
```

**TerraformInfo:**
```json
{ "dir": "/path/to/infra", "workspace": "production", "plan_hash": "abc123..." }
```

**AnalysisInfo:**
```json
{ "blast_radius": { "score": 42.5, "level": "MEDIUM", ... } }
```

**PolicyInfo:**
```json
{ "results": [{ "name": "block_public_s3", "result": "pass" }] }
```

**DecisionInfo:**
```json
{ "decision": "REVIEW", "reason": "blast radius score 52 exceeds review threshold 50" }
```

**ApprovalInfo:**
```json
{ "token_id": "apt_x1Y2z3W4", "approver": "cli-user" }
```

**OutcomeInfo:**
```json
{ "status": "success", "added": 2, "changed": 1, "destroyed": 0 }
```

### Hash Chain

Each entry's hash is computed as:

```
SHA-256(entry_id|timestamp_unix|prev_hash|event_type|operation_id)
```

The first entry has `prev_hash: ""`. Each subsequent entry references the previous entry's hash, forming a chain:

```
Entry 1: hash=H1, prev=""
Entry 2: hash=H2, prev=H1
Entry 3: hash=H3, prev=H2
```

This provides **tamper evidence**: modifying or deleting any entry breaks the chain for all subsequent entries.

### Verification

The `Logger.Verify()` method reads the entire audit log and checks:

1. For each entry, `prev_hash` matches the `entry_hash` of the preceding entry
2. For each entry, recomputing the hash matches the stored `entry_hash`

If either check fails, the method returns an error with the specific line number and hash mismatch details.

### Reading the Audit Log

#### CLI

```bash
palisade audit --since 24h     # Last 24 hours
palisade audit --since 7d      # Last 7 days
palisade audit --json           # JSON output for processing
```

#### Programmatically

```go
logger, _ := audit.NewLogger(".palisade/audit.jsonl")
entries, _ := logger.Read(since, []string{"approval_granted", "apply_completed"})
```

The `Read` method supports filtering by time range and event types.

---

## Rollback Procedures

When an apply produces unexpected results, Palisade supports rollback through state snapshots.

### Pre-Apply State Snapshots

When `terraform.state_snapshot: true` (default), Palisade captures the Terraform state before each apply:

```
.palisade/snapshots/op_a1B2c3D4.tfstate
```

### Manual Rollback

To restore the previous state:

```bash
# Find the operation ID from the audit log
palisade audit --since 24h

# The state snapshot is at:
# .palisade/snapshots/<op_id>.tfstate

# Push the old state back
terraform state push .palisade/snapshots/op_a1B2c3D4.tfstate

# Plan to revert to the desired state
palisade plan --dir .
```

> **Warning**: State rollback is a manual process. Review the snapshot contents and understand the implications before pushing state. Terraform state push can overwrite your current state.

### Apply Outcomes

Every apply records its outcome in `.palisade/operations/<op_id>/outcome.json`:

```json
{
  "status": "success",     // or "failed" or "partial"
  "added": 2,
  "changed": 1,
  "destroyed": 0,
  "errors": [],
  "duration_ms": 45230
}
```

Failed applies record error messages in the `errors` array.

---

## Workspace-Based Overrides

Workspaces can override the default decision logic. See [Configuration](configuration.md#approval) for settings.

### Evaluation Order

1. **Policy failures** always produce BLOCK (cannot be overridden)
2. **`auto_approve_workspaces`** overrides REVIEW → ALLOW (but not BLOCK → ALLOW)
3. **`require_for_workspaces`** upgrades ALLOW → REVIEW

### Example

```yaml
approval:
  require_for_workspaces: ["production", "staging"]
  auto_approve_workspaces: ["dev", "sandbox"]
```

| Workspace | Blast Radius | Policy | Final Decision |
|---|---|---|---|
| `dev` | 60 (REVIEW) | All pass | **ALLOW** (auto-approved workspace) |
| `dev` | 10 (ALLOW) | `deny` fires | **BLOCK** (policy overrides workspace) |
| `production` | 10 (ALLOW) | All pass | **REVIEW** (workspace requires approval) |
| `production` | 80 (REVIEW) | All pass | **REVIEW** (both threshold and workspace) |
| `staging` | 10 (ALLOW) | `approve` fires | **REVIEW** (policy requires approval) |
| `default` | 10 (ALLOW) | All pass | **ALLOW** (standard behavior) |
| `default` | 60 (REVIEW) | All pass | **REVIEW** (threshold applies) |

```

File: /Users/safoineelkhabich/work/palisade/.palisade.yaml.example
```example
# =============================================================================
# Palisade Configuration
# =============================================================================
# Copy this file to .palisade.yaml in your project root and customize.
# All values shown below are the defaults unless noted otherwise.

version: "1"

# -----------------------------------------------------------------------------
# Terraform Integration
# -----------------------------------------------------------------------------
terraform:
  # Enable Terraform plan interception and analysis.
  enabled: true

  # Require `palisade plan` before `palisade apply` (prevents blind applies).
  require_plan_before_apply: true

  # Snapshot state before apply for rollback support.
  state_snapshot: true

  # Format for plan output: "json" or "text".
  plan_output_format: json

  # Path to the Terraform binary. Use "tofu" for OpenTofu.
  binary_path: terraform

  # Directories containing Terraform configurations.
  working_dirs:
    - "."

# -----------------------------------------------------------------------------
# Blast Radius Scoring
# -----------------------------------------------------------------------------
# The blast radius score (0-100) determines the risk level of a plan.
# Score thresholds control automatic decisions:
#   score < auto_approve_below          → ALLOW (auto-approved)
#   auto_approve_below <= score < require_review_above → ALLOW (no override)
#   score >= require_review_above       → REVIEW (requires human approval)
#   score >= block_above                → BLOCK (hard block, not overridable)
blast_radius:
  auto_approve_below: 25
  require_review_above: 50
  block_above: 100

  # Resource type weights multiply the base action weight (create=1, update=2,
  # delete=5, replace=4). Increase weights for critical resources so that
  # changes to them push the blast radius score higher.
  # Default weight is 1.0 for unlisted resource types.
  resource_weights:
    aws_db_instance: 20.0
    aws_rds_cluster: 20.0
    aws_dynamodb_table: 15.0
    aws_iam_policy: 5.0
    aws_security_group: 5.0
    aws_vpc: 10.0
    aws_subnet: 3.0
    aws_route_table: 3.0
    aws_lambda_function: 2.0
    aws_s3_bucket: 3.0

# -----------------------------------------------------------------------------
# Policies
# -----------------------------------------------------------------------------
# Policies evaluate Terraform plans using OPA/Rego rules. Each policy produces
# one of: pass, warn, approval_required, or fail (hard block).
policies:
  # Built-in policies to enable. Available policies:
  #   - no_wildcard_iam        : Blocks IAM policies with Action: "*"
  #   - require_tags           : Warns on resources missing required tags
  #   - require_encryption     : Warns on unencrypted S3/RDS/EBS resources
  #   - block_database_deletion: Requires approval to delete databases
  #   - block_vpc_deletion     : Requires approval to delete VPCs
  #   - block_security_group_widen: Requires approval for 0.0.0.0/0 ingress
  #   - limit_change_count     : Warns when change count exceeds threshold
  #   - block_public_s3        : Blocks public S3 bucket ACLs
  #   - warn_cost_spike        : Warns on potential cost increases
  #   - require_naming_convention: Warns on non-standard resource names
  builtin:
    - no_wildcard_iam
    - require_tags

  # Directory containing custom .rego policy files.
  # custom_rego_dir: ./policies

  # Maximum number of resource changes before limit_change_count triggers.
  change_count_threshold: 10

  # Tags that must be present on every taggable resource (for require_tags).
  required_tags:
    - Environment
    - Team

# -----------------------------------------------------------------------------
# Approval
# -----------------------------------------------------------------------------
# When a plan decision is REVIEW, an approval token is generated.
# A human must run `palisade approve <token>` before the apply can proceed.
approval:
  # How long an approval token remains valid.
  token_ttl: 1h

  # Workspaces that always require human approval regardless of blast radius.
  require_for_workspaces:
    - production

  # Workspaces that skip approval (overrides require_for_workspaces).
  auto_approve_workspaces:
    - dev

# -----------------------------------------------------------------------------
# Agent Integration
# -----------------------------------------------------------------------------
# Configure how Palisade integrates with AI coding agents.
agents:
  claude_code:
    # Hook mode: "pre_and_post", "pre_only", or "disabled".
    hook_mode: pre_and_post
    # Port for the Claude Code hook server.
    hook_port: 9091

  codex:
    # Generate exec policy file for OpenAI Codex CLI.
    generate_exec_policy: true

  universal:
    # Install a PATH shim so any agent calling `terraform` is intercepted.
    path_shim: true

# -----------------------------------------------------------------------------
# Audit Log
# -----------------------------------------------------------------------------
# Every plan, approval, and apply is recorded in a tamper-evident audit log.
audit:
  # Log format: "jsonl" or "json".
  format: jsonl

  # Path to the audit log file.
  path: .palisade/audit.jsonl

  # Enable hash-chain integrity (each entry includes hash of previous entry).
  hash_chain: true

  # Maximum log file size in MB before rotation.
  max_size_mb: 50

# -----------------------------------------------------------------------------
# Server
# -----------------------------------------------------------------------------
# The Palisade MCP server exposes tools for AI agents via the Model Context
# Protocol. It also serves the local approval and status APIs.
server:
  port: 9090
  host: 127.0.0.1

```

File: /Users/safoineelkhabich/work/palisade/go.mod
```mod
module github.com/palisade-dev/palisade

go 1.25.0

require (
	github.com/charmbracelet/lipgloss v1.1.0
	github.com/mark3labs/mcp-go v0.45.0
	github.com/open-policy-agent/opa v1.14.0
	github.com/spf13/cobra v1.10.2
	gopkg.in/yaml.v3 v3.0.1
)

require (
	github.com/agnivade/levenshtein v1.2.1 // indirect
	github.com/aymanbagabas/go-osc52/v2 v2.0.1 // indirect
	github.com/bahlo/generic-list-go v0.2.0 // indirect
	github.com/buger/jsonparser v1.1.1 // indirect
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/charmbracelet/colorprofile v0.2.3-0.20250311203215-f60798e515dc // indirect
	github.com/charmbracelet/x/ansi v0.8.0 // indirect
	github.com/charmbracelet/x/cellbuf v0.0.13-0.20250311204145-2c3ea96c31dd // indirect
	github.com/charmbracelet/x/term v0.2.1 // indirect
	github.com/decred/dcrd/dcrec/secp256k1/v4 v4.4.0 // indirect
	github.com/gobwas/glob v0.2.3 // indirect
	github.com/goccy/go-json v0.10.5 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/inconshreveable/mousetrap v1.1.0 // indirect
	github.com/invopop/jsonschema v0.13.0 // indirect
	github.com/lestrrat-go/blackmagic v1.0.4 // indirect
	github.com/lestrrat-go/dsig v1.0.0 // indirect
	github.com/lestrrat-go/dsig-secp256k1 v1.0.0 // indirect
	github.com/lestrrat-go/httpcc v1.0.1 // indirect
	github.com/lestrrat-go/httprc/v3 v3.0.2 // indirect
	github.com/lestrrat-go/jwx/v3 v3.0.13 // indirect
	github.com/lestrrat-go/option/v2 v2.0.0 // indirect
	github.com/lucasb-eyer/go-colorful v1.2.0 // indirect
	github.com/mailru/easyjson v0.7.7 // indirect
	github.com/mattn/go-isatty v0.0.20 // indirect
	github.com/mattn/go-runewidth v0.0.16 // indirect
	github.com/muesli/termenv v0.16.0 // indirect
	github.com/rcrowley/go-metrics v0.0.0-20250401214520-65e299d6c5c9 // indirect
	github.com/rivo/uniseg v0.4.7 // indirect
	github.com/segmentio/asm v1.2.1 // indirect
	github.com/sirupsen/logrus v1.9.4 // indirect
	github.com/spf13/cast v1.10.0 // indirect
	github.com/spf13/pflag v1.0.10 // indirect
	github.com/tchap/go-patricia/v2 v2.3.3 // indirect
	github.com/valyala/fastjson v1.6.7 // indirect
	github.com/vektah/gqlparser/v2 v2.5.31 // indirect
	github.com/wk8/go-ordered-map/v2 v2.1.8 // indirect
	github.com/xeipuuv/gojsonpointer v0.0.0-20190905194746-02993c407bfb // indirect
	github.com/xeipuuv/gojsonreference v0.0.0-20180127040603-bd5ef7bd5415 // indirect
	github.com/xo/terminfo v0.0.0-20220910002029-abceb7e1c41e // indirect
	github.com/yashtewari/glob-intersection v0.2.0 // indirect
	github.com/yosida95/uritemplate/v3 v3.0.2 // indirect
	go.yaml.in/yaml/v2 v2.4.2 // indirect
	go.yaml.in/yaml/v3 v3.0.4 // indirect
	golang.org/x/crypto v0.48.0 // indirect
	golang.org/x/sync v0.19.0 // indirect
	golang.org/x/sys v0.41.0 // indirect
	sigs.k8s.io/yaml v1.6.0 // indirect
)

```

File: /Users/safoineelkhabich/work/palisade/docs/security.md
```md
# Security Model

This document describes Palisade's threat model, security properties, trust boundaries, and deployment assumptions.

---

## Table of Contents

- [Threat Model](#threat-model)
- [What Palisade Can Prevent](#what-palisade-can-prevent)
- [What Palisade Cannot Prevent](#what-palisade-cannot-prevent)
- [Deployment Tier Security Properties](#deployment-tier-security-properties)
- [Approval Token Security](#approval-token-security)
- [Audit Log Integrity](#audit-log-integrity)
- [State Snapshot Security](#state-snapshot-security)
- [Policy Engine Security](#policy-engine-security)
- [Deployment Assumptions](#deployment-assumptions)

---

## Threat Model

Palisade is designed to protect against **accidental or unintended infrastructure damage** caused by AI agents and automation, not against determined malicious actors with full system access.

### Primary Threats Addressed

| Threat | Mitigation |
|---|---|
| AI agent runs destructive Terraform apply without review | Plan-before-apply requirement, blast radius gating |
| Agent applies a plan that violates security policies | OPA/Rego policy evaluation blocks unsafe changes |
| Agent applies a different plan than what was reviewed | Plan-hash-bound approval tokens |
| Stale approval used after policies change | Policy bundle hash verification |
| Approval token reused across workspaces | Workspace binding in token |
| Unauthorized modification of audit trail | Hash-chained audit log with tamper evidence |
| Agent bypasses approval by modifying token | HMAC signature verification |

### Trust Boundaries

```
┌─────────────────────────────────────────────────────┐
│  TRUSTED                                            │
│  ┌───────────────┐  ┌─────────────┐                │
│  │ Palisade      │  │ Terraform   │                │
│  │ Binary        │  │ Binary      │                │
│  └───────────────┘  └─────────────┘                │
│  ┌───────────────┐  ┌─────────────┐                │
│  │ Policy Files  │  │ Config File │                │
│  │ (.rego)       │  │ (.yaml)     │                │
│  └───────────────┘  └─────────────┘                │
├─────────────────────────────────────────────────────┤
│  UNTRUSTED                                          │
│  ┌───────────────┐  ┌─────────────┐                │
│  │ AI Agent      │  │ Agent       │                │
│  │ Requests      │  │ Tool Calls  │                │
│  └───────────────┘  └─────────────┘                │
└─────────────────────────────────────────────────────┘
```

Palisade trusts:
- Its own binary and configuration files
- The Terraform binary
- Policy files (both builtin and custom)
- The local filesystem for storage

Palisade does **not** trust:
- AI agent requests (all tool calls are validated)
- Agent-provided parameters (validated before use)
- The plan itself (evaluated against policies)

---

## What Palisade Can Prevent

| Scenario | How |
|---|---|
| Public S3 buckets | `block_public_s3` deny policy |
| Wildcard IAM permissions | `block_wildcard_iam` deny policy |
| Unreviewed database deletions | `block_database_deletion` approve policy |
| Unreviewed VPC deletions | `block_vpc_deletion` approve policy |
| Wide-open security groups | `block_security_group_widen` approve policy |
| Large blast radius changes without review | Blast radius threshold gating |
| Applying a plan that differs from what was reviewed | Plan hash verification in approval token |
| Using an approval after policies have changed | Policy bundle hash verification |
| Applying with an expired approval | Token TTL verification |
| Silent modification of audit records | Hash-chain integrity verification |

---

## What Palisade Cannot Prevent

| Scenario | Reason |
|---|---|
| Malicious actor with filesystem access modifying the Palisade binary | Binary integrity is outside scope (use code signing, SBOMs) |
| Malicious actor modifying policy files to weaken protections | Policy files are in the trust boundary |
| Terraform provider bugs or supply chain attacks | Terraform provider security is outside scope |
| Agent bypassing Palisade entirely (running `terraform` directly) | Requires PATH shim or hook enforcement; determined bypass is possible with direct binary access |
| Secrets in Terraform state being exposed | State security is Terraform's responsibility |
| HMAC key compromise (local signing key) | Local-mode key is hardcoded; enterprise mode would use proper key management |
| Time-of-check-to-time-of-apply (TOCTOU) races | Plan file could theoretically be swapped between approval and apply |

---

## Deployment Tier Security Properties

| Property | Tier 1 (CLI) | Tier 2 (MCP) | Tier 3 (CI/CD) | Tier 4 (Enterprise) |
|---|---|---|---|---|
| Plan-before-apply enforcement | Config flag | Config flag | Pipeline gate | Enforced |
| Policy evaluation | Local | Local | Local | Centralized |
| Approval tokens | HMAC (local key) | HMAC (local key) | HMAC (local key) | Asymmetric signing |
| Audit log | Local file | Local file | Shipped to central | Managed service |
| Hash chain verification | `Logger.Verify()` | `Logger.Verify()` | CI step | Continuous |
| Signing key management | Hardcoded | Hardcoded | Secret store | HSM/KMS |
| Identity/approver | `"cli-user"` | `"mcp-client"` | CI identity | SSO/OIDC |
| Multi-party approval | No | No | Possible | Yes |

---

## Approval Token Security

Approval tokens (`pkg/models/approval.go`, `pkg/audit/token.go`) provide cryptographic binding between an approval and a specific plan.

### Token Fields

| Field | Purpose |
|---|---|
| `token_id` | Unique identifier (`apt_` prefix + 8 random chars) |
| `operation_id` | Bound to a specific operation |
| `plan_hash` | SHA-256 of the Terraform plan JSON |
| `workspace` | Bound to a specific Terraform workspace |
| `environment` | Optional environment binding |
| `policy_bundle_hash` | SHA-256 of all loaded policy content |
| `blast_radius_score` | Recorded at time of approval |
| `approver` | Identity of who approved |
| `approved_at` | Timestamp of approval |
| `expires_at` | Expiry time (approved_at + token_ttl) |
| `palisade_version` | Version that generated the token |
| `signature` | HMAC-SHA256 over the signing payload |

### Signing Payload

The HMAC is computed over a pipe-delimited string of all token fields:

```
token_id|operation_id|plan_hash|workspace|environment|
policy_bundle_hash|policy_results_summary|blast_radius_score|
approver|approved_at_unix|expires_at_unix|palisade_version
```

### Verification Checks

When `palisade apply` or `terraform_apply` is called, the token undergoes five verification checks:

1. **Plan hash match**: `token.PlanHash == operation.PlanHash` — Prevents applying a different plan than what was approved.

2. **Expiry check**: `time.Now() < token.ExpiresAt` — Prevents using stale approvals.

3. **Policy bundle hash match**: `token.PolicyBundleHash == currentEngine.BundleHash()` — Prevents applying if policies have changed since approval.

4. **Workspace match**: `token.Workspace == operation.Workspace` — Prevents cross-workspace token reuse.

5. **HMAC verification**: `token.Verify(signingKey)` — Detects token tampering.

If any check fails, the apply is rejected with a specific error. See [CLI Reference - palisade apply](cli-reference.md#palisade-apply) for error details.

### Current Limitations

- **Local signing key**: In Tiers 1-3, the signing key is hardcoded (`"palisade-local-key"` for CLI, `"palisade-signing-key"` for MCP). This provides tamper detection but not strong security against a determined local attacker.
- **Symmetric signing**: HMAC-SHA256 means the signer and verifier share the same key. Enterprise tier would use asymmetric signing.

---

## Audit Log Integrity

The audit log (`pkg/audit/logger.go`) provides tamper-evident recording of all operations.

### Hash Chain

Each audit entry includes:
- `entry_hash`: SHA-256 of `entry_id|timestamp_unix|prev_hash|event_type|operation_id`
- `prev_hash`: The `entry_hash` of the previous entry

This creates a chain where modifying any entry invalidates all subsequent hashes.

```
Entry 1: hash=H1, prev=""
Entry 2: hash=H2, prev=H1
Entry 3: hash=H3, prev=H2
  ...
```

### Verification

The `Logger.Verify()` method reads the entire log and checks:
1. Each entry's `prev_hash` matches the previous entry's `entry_hash`
2. Each entry's `entry_hash` matches the recomputed hash

If either check fails, the specific line number and expected vs. actual hashes are reported.

### Thread Safety

The audit logger uses a mutex (`sync.Mutex`) to ensure thread-safe writes when multiple goroutines (e.g., MCP handlers) log concurrently.

### Limitations

- **Local file**: The audit log is a local file. An attacker with filesystem access can delete the entire file (but cannot silently modify entries without breaking the chain).
- **No external witness**: There is no external witness or blockchain anchoring. Enterprise tier would support shipping logs to an immutable store.

---

## State Snapshot Security

When `terraform.state_snapshot` is enabled, Palisade captures the Terraform state before each apply via `terraform state pull`.

### Purpose

State snapshots enable rollback if an apply produces unexpected results. The snapshot is saved to `.palisade/snapshots/<op_id>.tfstate`.

### Security Considerations

- **Sensitive data**: Terraform state may contain secrets (passwords, API keys, certificates). State snapshots inherit the same sensitivity.
- **File permissions**: Snapshots are written with mode `0644`. In sensitive environments, restrict `.palisade/` directory permissions.
- **Retention**: Snapshots are not automatically cleaned up. Implement retention policies for compliance.

---

## Policy Engine Security

The embedded OPA engine evaluates policies in a sandboxed environment:

- **No network access**: Rego evaluation cannot make network calls
- **No filesystem access**: Policies can only access the `input` (plan JSON) and `data.config`
- **Deterministic**: Same input always produces the same output
- **Memory-bounded**: OPA's default resource limits apply

### Policy Integrity

The policy bundle hash ensures that:
- Approval tokens are invalidated when policies change
- Policy drift between plan and apply is detected
- Intentional policy weakening is auditable (the hash changes)

Custom policies (`policies.custom_rego_dir`) are loaded from the filesystem. Protect the policy directory with appropriate file permissions.

---

## Deployment Assumptions

For Palisade to provide its security guarantees, the following must hold:

| Assumption | Consequence if Violated |
|---|---|
| Palisade binary is not modified | Attacker could disable all checks |
| `.palisade.yaml` is not maliciously modified | Attacker could set `auto_approve_below: 100` |
| Policy files are not maliciously modified | Attacker could remove deny rules |
| Terraform binary is legitimate | Malicious terraform could bypass plan analysis |
| Filesystem is not world-writable | Attacker could modify operation records |
| Agent cannot directly call terraform binary | Agent could bypass Palisade entirely |
| Clock is reasonably accurate | Token expiry checks could be bypassed |

### Recommendations

1. **Store configs in version control** and review changes to `.palisade.yaml` and policy files
2. **Use CI/CD pipelines** where Palisade is baked into the workflow (Tier 3+)
3. **Enable hash-chain auditing** (`audit.hash_chain: true`) and periodically verify with `Logger.Verify()`
4. **Use PATH shim** or hook-based integration to prevent agents from bypassing Palisade
5. **Set restrictive file permissions** on `.palisade/` in shared environments
6. **Monitor the audit log** for unexpected patterns (e.g., many blocked plans, rapid approve-apply cycles)

```

File: /Users/safoineelkhabich/work/palisade/pkg/policy/policy_test.go
```go
package policy

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/palisade-dev/palisade/pkg/models"
)

func testPoliciesDir(t *testing.T) string {
	t.Helper()
	dir := filepath.Join("..", "..", "policies")
	if _, err := os.Stat(dir); err != nil {
		t.Fatalf("policies directory not found: %v", err)
	}
	return dir
}

func readTestPlan(t *testing.T, name string) []byte {
	t.Helper()
	path := filepath.Join("..", "..", "policies", "testdata", name, "plan.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading test plan %s: %v", name, err)
	}
	return data
}

func TestLoadPolicies(t *testing.T) {
	dir := testPoliciesDir(t)
	policies, err := LoadPolicies(dir)
	if err != nil {
		t.Fatalf("LoadPolicies: %v", err)
	}

	if len(policies) != 10 {
		t.Errorf("expected 10 policies, got %d", len(policies))
		for name := range policies {
			t.Logf("  loaded: %s", name)
		}
	}

	if _, ok := policies["policy_test.rego"]; ok {
		t.Error("_test.rego file should be excluded")
	}
}

func TestEvaluateSafeCreate(t *testing.T) {
	engine, err := NewEngine(testPoliciesDir(t), "")
	if err != nil {
		t.Fatalf("NewEngine: %v", err)
	}

	planJSON := readTestPlan(t, "plan_safe_create")
	reports, err := engine.Evaluate(planJSON, nil)
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}

	for _, r := range reports {
		if r.Result == models.PolicyResultFail {
			t.Errorf("policy %s: unexpected fail: %v", r.Name, r.Messages)
		}
		if r.Result == models.PolicyResultApprovalRequired {
			t.Errorf("policy %s: unexpected approval_required: %v", r.Name, r.Messages)
		}
	}
}

func TestEvaluateRiskyDelete(t *testing.T) {
	engine, err := NewEngine(testPoliciesDir(t), "")
	if err != nil {
		t.Fatalf("NewEngine: %v", err)
	}

	planJSON := readTestPlan(t, "plan_risky_delete")
	reports, err := engine.Evaluate(planJSON, nil)
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}

	foundApproval := false
	for _, r := range reports {
		if r.Result == models.PolicyResultFail {
			t.Errorf("policy %s: unexpected fail: %v", r.Name, r.Messages)
		}
		if r.Name == "block_database_deletion" {
			if r.Result != models.PolicyResultApprovalRequired {
				t.Errorf("block_database_deletion: expected approval_required, got %s", r.Result)
			}
			foundApproval = true
		}
	}
	if !foundApproval {
		t.Error("expected block_database_deletion policy in results")
	}
}

func TestEvaluateBlockedWildcard(t *testing.T) {
	engine, err := NewEngine(testPoliciesDir(t), "")
	if err != nil {
		t.Fatalf("NewEngine: %v", err)
	}

	planJSON := readTestPlan(t, "plan_blocked_wildcard")
	reports, err := engine.Evaluate(planJSON, nil)
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}

	foundDeny := false
	for _, r := range reports {
		if r.Name == "block_wildcard_iam" {
			if r.Result != models.PolicyResultFail {
				t.Errorf("block_wildcard_iam: expected fail, got %s", r.Result)
			}
			if len(r.Messages) == 0 {
				t.Error("block_wildcard_iam: expected messages")
			}
			foundDeny = true
		}
	}
	if !foundDeny {
		t.Error("expected block_wildcard_iam policy in results")
	}
}

func TestBundleHashConsistency(t *testing.T) {
	dir := testPoliciesDir(t)
	e1, err := NewEngine(dir, "")
	if err != nil {
		t.Fatalf("NewEngine 1: %v", err)
	}
	e2, err := NewEngine(dir, "")
	if err != nil {
		t.Fatalf("NewEngine 2: %v", err)
	}

	if e1.BundleHash() != e2.BundleHash() {
		t.Errorf("bundle hashes differ: %s vs %s", e1.BundleHash(), e2.BundleHash())
	}
	if len(e1.BundleHash()) != 64 {
		t.Errorf("expected 64-char hex hash, got %d chars", len(e1.BundleHash()))
	}
}

func TestEvaluateEmptyPlan(t *testing.T) {
	engine, err := NewEngine(testPoliciesDir(t), "")
	if err != nil {
		t.Fatalf("NewEngine: %v", err)
	}

	planJSON := []byte(`{"resource_changes": []}`)
	reports, err := engine.Evaluate(planJSON, nil)
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}

	for _, r := range reports {
		if r.Result != models.PolicyResultPass {
			t.Errorf("policy %s: expected pass with empty plan, got %s", r.Name, r.Result)
		}
	}
}

```

File: /Users/safoineelkhabich/work/palisade/pkg/intercept/hook.go
```go
package intercept

import (
	"encoding/json"
	"net/http"

	"github.com/palisade-dev/palisade/internal/config"
)

// HookServer handles Claude Code PreToolUse HTTP hooks.
type HookServer struct {
	cfg *config.Config
}

// NewHookServer creates a new HookServer.
func NewHookServer(cfg *config.Config) *HookServer {
	return &HookServer{cfg: cfg}
}

type hookRequest struct {
	Tool  string          `json:"tool"`
	Input json.RawMessage `json:"input"`
}

type bashInput struct {
	Command string `json:"command"`
}

type hookResponse struct {
	PermissionDecision string      `json:"permissionDecision"`
	Message            string      `json:"message,omitempty"`
	UpdatedInput       interface{} `json:"updatedInput,omitempty"`
}

type healthResponse struct {
	Status  string `json:"status"`
	Version string `json:"version"`
}

// Handler returns an http.Handler with the hook and health endpoints.
func (h *HookServer) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /hooks/claude-code", h.handleHook)
	mux.HandleFunc("GET /health", h.handleHealth)
	return mux
}

func (h *HookServer) handleHook(w http.ResponseWriter, r *http.Request) {
	var req hookRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid JSON"}`, http.StatusBadRequest)
		return
	}

	// Only intercept Bash tool calls
	if req.Tool != "Bash" {
		writeJSON(w, hookResponse{PermissionDecision: "allow"})
		return
	}

	var input bashInput
	if err := json.Unmarshal(req.Input, &input); err != nil {
		writeJSON(w, hookResponse{PermissionDecision: "allow"})
		return
	}

	parsed := ParseCommand(input.Command)

	switch parsed.Tool {
	case "terraform":
		switch parsed.Subcommand {
		case "apply", "destroy", "import":
			writeJSON(w, hookResponse{
				PermissionDecision: "deny",
				Message:            "Use palisade to run terraform " + parsed.Subcommand + ". Run: palisade plan --dir .",
			})
			return
		case "plan":
			writeJSON(w, hookResponse{
				PermissionDecision: "allow",
				UpdatedInput:       bashInput{Command: "palisade plan --dir ."},
			})
			return
		}
	case "palisade":
		writeJSON(w, hookResponse{PermissionDecision: "allow"})
		return
	}

	writeJSON(w, hookResponse{PermissionDecision: "allow"})
}

func (h *HookServer) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, healthResponse{Status: "ok", Version: "0.1.0"})
}

func writeJSON(w http.ResponseWriter, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

```

File: /Users/safoineelkhabich/work/palisade/pkg/decide/engine.go
```go
package decide

import (
	"fmt"

	"github.com/palisade-dev/palisade/internal/config"
	"github.com/palisade-dev/palisade/pkg/models"
)

type Decision string

const (
	Allow  Decision = "ALLOW"
	Review Decision = "REVIEW"
	Block  Decision = "BLOCK"
)

type DecisionResult struct {
	Decision         Decision `json:"decision"`
	Reasons          []string `json:"reasons"`
	PolicyViolations []string `json:"policy_violations,omitempty"`
	ApprovalRequired bool     `json:"approval_required"`
}

func Evaluate(
	blast *models.BlastRadiusReport,
	policies []models.PolicyReport,
	cfg *config.BlastRadiusConfig,
	workspace string,
	approvalCfg *config.ApprovalConfig,
) *DecisionResult {
	result := &DecisionResult{
		Decision: Allow,
	}

	// Step 1: Check for any "fail" policy results -> BLOCK
	for _, p := range policies {
		if p.Result == models.PolicyResultFail {
			result.Decision = Block
			result.PolicyViolations = append(result.PolicyViolations, p.Name)
			result.Reasons = append(result.Reasons, fmt.Sprintf("policy %q failed", p.Name))
		}
	}
	if result.Decision == Block {
		return result
	}

	// Step 2: Check for any "approval_required" policy results -> at least REVIEW
	for _, p := range policies {
		if p.Result == models.PolicyResultApprovalRequired {
			result.Decision = Review
			result.ApprovalRequired = true
			result.Reasons = append(result.Reasons, fmt.Sprintf("policy %q requires approval", p.Name))
		}
	}

	// Step 3: Apply blast radius thresholds
	score := int(blast.Score)
	if result.Decision != Review {
		if score >= cfg.RequireReviewAbove {
			result.Decision = Review
			result.Reasons = append(result.Reasons, fmt.Sprintf("blast radius score %d exceeds review threshold %d", score, cfg.RequireReviewAbove))
		} else if score < cfg.AutoApproveBelow {
			// Already Allow, add reason
			result.Reasons = append(result.Reasons, fmt.Sprintf("blast radius score %d is below auto-approve threshold %d", score, cfg.AutoApproveBelow))
		}
	}

	// Step 4: Apply workspace overrides
	if approvalCfg != nil {
		// Check if workspace requires review (minimum REVIEW)
		for _, ws := range approvalCfg.RequireForWorkspaces {
			if ws == workspace {
				if result.Decision == Allow {
					result.Decision = Review
					result.ApprovalRequired = true
					result.Reasons = append(result.Reasons, fmt.Sprintf("workspace %q requires approval", workspace))
				}
				break
			}
		}

		// Check if workspace is auto-approved (override to ALLOW, unless BLOCK)
		for _, ws := range approvalCfg.AutoApproveWorkspaces {
			if ws == workspace {
				if result.Decision != Block {
					result.Decision = Allow
					result.ApprovalRequired = false
					result.Reasons = append(result.Reasons, fmt.Sprintf("workspace %q is auto-approved", workspace))
				}
				break
			}
		}
	}

	return result
}

```

File: /Users/safoineelkhabich/work/palisade/pkg/models/approval_test.go
```go
package models

import (
	"strings"
	"testing"
	"time"
)

func TestNewApprovalToken(t *testing.T) {
	token := NewApprovalToken("op_abc12345", "sha256:abcdef", "production", "prod")

	if !strings.HasPrefix(token.TokenID, "apt_") {
		t.Errorf("expected token ID prefix 'apt_', got %s", token.TokenID)
	}
	if len(token.TokenID) != 12 { // "apt_" + 8 chars
		t.Errorf("expected token ID length 12, got %d (%s)", len(token.TokenID), token.TokenID)
	}
	if token.OperationID != "op_abc12345" {
		t.Errorf("unexpected operation_id: %s", token.OperationID)
	}
	if token.PlanHash != "sha256:abcdef" {
		t.Errorf("unexpected plan_hash: %s", token.PlanHash)
	}
}

func TestApprovalTokenSignVerify(t *testing.T) {
	key := []byte("test-secret-key-for-hmac")

	token := NewApprovalToken("op_test1234", "sha256:abc", "default", "dev")
	token.Approver = "admin@example.com"
	token.ExpiresAt = time.Now().Add(1 * time.Hour).UTC()
	token.PalisadeVersion = "0.1.0"

	token.Sign(key)

	if token.Signature == "" {
		t.Fatal("signature should not be empty after signing")
	}

	if !token.Verify(key) {
		t.Error("token should verify with correct key")
	}
}

func TestApprovalTokenVerifyWrongKey(t *testing.T) {
	key := []byte("correct-key")
	wrongKey := []byte("wrong-key")

	token := NewApprovalToken("op_test1234", "sha256:abc", "default", "dev")
	token.ExpiresAt = time.Now().Add(1 * time.Hour).UTC()
	token.Sign(key)

	if token.Verify(wrongKey) {
		t.Error("token should not verify with wrong key")
	}
}

func TestApprovalTokenTamperDetection(t *testing.T) {
	key := []byte("test-key")

	token := NewApprovalToken("op_test1234", "sha256:abc", "default", "dev")
	token.ExpiresAt = time.Now().Add(1 * time.Hour).UTC()
	token.Sign(key)

	// Tamper with the token
	token.Workspace = "staging"

	if token.Verify(key) {
		t.Error("tampered token should not verify")
	}
}

func TestApprovalTokenIDUniqueness(t *testing.T) {
	ids := make(map[string]bool)
	for i := 0; i < 100; i++ {
		token := NewApprovalToken("op_test", "hash", "ws", "env")
		if ids[token.TokenID] {
			t.Fatalf("duplicate token ID: %s", token.TokenID)
		}
		ids[token.TokenID] = true
	}
}

```

File: /Users/safoineelkhabich/work/palisade/pkg/policy/engine.go
```go
package policy

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/open-policy-agent/opa/rego"
	"github.com/open-policy-agent/opa/storage"
	"github.com/open-policy-agent/opa/storage/inmem"

	"github.com/palisade-dev/palisade/pkg/models"
)

type policyModule struct {
	name    string
	content string
	source  models.PolicySource
}

// Engine evaluates Rego policies against Terraform plans using embedded OPA.
type Engine struct {
	policies   []policyModule
	bundleHash string
}

// NewEngine loads policies from the builtin and custom directories.
func NewEngine(builtinDir, customDir string) (*Engine, error) {
	e := &Engine{}

	if builtinDir != "" {
		builtin, err := LoadPolicies(builtinDir)
		if err != nil {
			return nil, fmt.Errorf("loading builtin policies: %w", err)
		}
		for name, content := range builtin {
			e.policies = append(e.policies, policyModule{
				name:    strings.TrimSuffix(name, ".rego"),
				content: content,
				source:  models.PolicySourceBuiltin,
			})
		}
	}

	if customDir != "" {
		if info, err := os.Stat(customDir); err == nil && info.IsDir() {
			custom, err := LoadPolicies(customDir)
			if err != nil {
				return nil, fmt.Errorf("loading custom policies: %w", err)
			}
			for name, content := range custom {
				e.policies = append(e.policies, policyModule{
					name:    strings.TrimSuffix(name, ".rego"),
					content: content,
					source:  models.PolicySourceCustom,
				})
			}
		}
	}

	sort.Slice(e.policies, func(i, j int) bool {
		return e.policies[i].name < e.policies[j].name
	})

	e.bundleHash = computeHash(e.policies)

	return e, nil
}

func computeHash(policies []policyModule) string {
	h := sha256.New()
	for _, p := range policies {
		h.Write([]byte(p.name))
		h.Write([]byte(p.content))
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}

// BundleHash returns the SHA-256 hash of all loaded policy content.
func (e *Engine) BundleHash() string {
	return e.bundleHash
}

// Evaluate runs all loaded policies against the given Terraform plan JSON.
func (e *Engine) Evaluate(planJSON []byte, configData map[string]interface{}) ([]models.PolicyReport, error) {
	var input interface{}
	if err := json.Unmarshal(planJSON, &input); err != nil {
		return nil, fmt.Errorf("parsing plan JSON: %w", err)
	}

	storeData := map[string]interface{}{}
	if configData != nil {
		storeData["config"] = configData
	}
	store := inmem.NewFromObject(storeData)

	ctx := context.Background()
	reports := make([]models.PolicyReport, 0, len(e.policies))

	for _, p := range e.policies {
		report, err := evaluatePolicy(ctx, p, input, store)
		if err != nil {
			return nil, fmt.Errorf("evaluating policy %s: %w", p.name, err)
		}
		reports = append(reports, report)
	}

	return reports, nil
}

func evaluatePolicy(ctx context.Context, p policyModule, input interface{}, store storage.Store) (models.PolicyReport, error) {
	report := models.PolicyReport{
		Name:   p.name,
		Source: p.source,
		Result: models.PolicyResultPass,
	}

	denyMsgs, err := evalRuleSet(ctx, p.name+".rego", p.content, "data.palisade.terraform.deny", input, store)
	if err != nil {
		return report, err
	}

	approveMsgs, err := evalRuleSet(ctx, p.name+".rego", p.content, "data.palisade.terraform.approve", input, store)
	if err != nil {
		return report, err
	}

	warnMsgs, err := evalRuleSet(ctx, p.name+".rego", p.content, "data.palisade.terraform.warn", input, store)
	if err != nil {
		return report, err
	}

	if len(denyMsgs) > 0 {
		report.Result = models.PolicyResultFail
		report.Messages = denyMsgs
	} else if len(approveMsgs) > 0 {
		report.Result = models.PolicyResultApprovalRequired
		report.Messages = approveMsgs
	} else if len(warnMsgs) > 0 {
		report.Result = models.PolicyResultWarn
		report.Messages = warnMsgs
	}

	return report, nil
}

func evalRuleSet(ctx context.Context, moduleName, moduleContent, query string, input interface{}, store storage.Store) ([]string, error) {
	r := rego.New(
		rego.Query(query),
		rego.Module(moduleName, moduleContent),
		rego.Input(input),
		rego.Store(store),
	)

	rs, err := r.Eval(ctx)
	if err != nil {
		return nil, err
	}

	if len(rs) == 0 || len(rs[0].Expressions) == 0 {
		return nil, nil
	}

	val := rs[0].Expressions[0].Value

	var msgs []string
	switch v := val.(type) {
	case []interface{}:
		for _, item := range v {
			if s, ok := item.(string); ok {
				msgs = append(msgs, s)
			}
		}
	}

	sort.Strings(msgs)
	return msgs, nil
}

```

File: /Users/safoineelkhabich/work/palisade/pkg/intercept/intercept_test.go
```go
package intercept

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/palisade-dev/palisade/internal/config"
)

// --- Command parsing tests ---

func TestParseCommand_TerraformApply(t *testing.T) {
	pc := ParseCommand("terraform apply")
	if pc.Tool != "terraform" {
		t.Fatalf("expected tool terraform, got %s", pc.Tool)
	}
	if pc.Subcommand != "apply" {
		t.Fatalf("expected subcommand apply, got %s", pc.Subcommand)
	}
}

func TestParseCommand_TerraformPlanWithOutput(t *testing.T) {
	pc := ParseCommand("terraform plan -out=foo")
	if pc.Tool != "terraform" {
		t.Fatalf("expected tool terraform, got %s", pc.Tool)
	}
	if pc.Subcommand != "plan" {
		t.Fatalf("expected subcommand plan, got %s", pc.Subcommand)
	}
	if v, ok := pc.Flags["-out"]; !ok || v != "foo" {
		t.Fatalf("expected flag -out=foo, got flags %v", pc.Flags)
	}
}

func TestParseCommand_TerraformDestroyAutoApprove(t *testing.T) {
	pc := ParseCommand("terraform destroy --auto-approve")
	if pc.Tool != "terraform" {
		t.Fatalf("expected tool terraform, got %s", pc.Tool)
	}
	if pc.Subcommand != "destroy" {
		t.Fatalf("expected subcommand destroy, got %s", pc.Subcommand)
	}
	if !pc.IsDangerous {
		t.Fatal("expected IsDangerous=true for --auto-approve")
	}
}

func TestParseCommand_DangerousForceFlag(t *testing.T) {
	pc := ParseCommand("terraform destroy -f")
	if !pc.IsDangerous {
		t.Fatal("expected IsDangerous=true for -f flag")
	}
}

func TestParseCommand_NonTerraform(t *testing.T) {
	pc := ParseCommand("ls -la /tmp")
	if pc.Tool != "ls" {
		t.Fatalf("expected tool ls, got %s", pc.Tool)
	}
	if pc.IsDangerous {
		t.Fatal("expected IsDangerous=false for ls")
	}
}

func TestParseCommand_EmptyString(t *testing.T) {
	pc := ParseCommand("")
	if pc.Tool != "" {
		t.Fatalf("expected empty tool, got %s", pc.Tool)
	}
}

func TestParseCommand_WithPipe(t *testing.T) {
	pc := ParseCommand("terraform plan | tee output.txt")
	if pc.Tool != "terraform" {
		t.Fatalf("expected tool terraform, got %s", pc.Tool)
	}
	if pc.Subcommand != "plan" {
		t.Fatalf("expected subcommand plan, got %s", pc.Subcommand)
	}
}

func TestParseCommand_QuotedArguments(t *testing.T) {
	pc := ParseCommand(`terraform apply "my plan.tfplan"`)
	if pc.Tool != "terraform" {
		t.Fatalf("expected tool terraform, got %s", pc.Tool)
	}
	if pc.Subcommand != "apply" {
		t.Fatalf("expected subcommand apply, got %s", pc.Subcommand)
	}
	if len(pc.Args) != 1 || pc.Args[0] != "my plan.tfplan" {
		t.Fatalf("expected args [my plan.tfplan], got %v", pc.Args)
	}
}

func TestParseCommand_TerraformImport(t *testing.T) {
	pc := ParseCommand("terraform import aws_instance.foo i-12345")
	if pc.Subcommand != "import" {
		t.Fatalf("expected subcommand import, got %s", pc.Subcommand)
	}
	if len(pc.Args) != 2 {
		t.Fatalf("expected 2 args, got %d: %v", len(pc.Args), pc.Args)
	}
}

// --- Shim script generation tests ---

func TestGenerateShimScript(t *testing.T) {
	script := GenerateShimScript("terraform", "/usr/local/bin/palisade")
	if !strings.Contains(script, "#!/usr/bin/env bash") {
		t.Fatal("shim missing shebang")
	}
	if !strings.Contains(script, "apply|destroy|import") {
		t.Fatal("shim missing routing for dangerous commands")
	}
	if !strings.Contains(script, "PALISADE_BIN") {
		t.Fatal("shim missing PALISADE_BIN")
	}
	if !strings.Contains(script, "/usr/local/bin/palisade") {
		t.Fatal("shim missing palisade binary path")
	}
	if !strings.Contains(script, "plan)") {
		t.Fatal("shim missing plan passthrough")
	}
}

func TestInstallAndUninstallShims(t *testing.T) {
	dir := t.TempDir()
	binDir := filepath.Join(dir, "bin")

	if err := InstallShims(binDir); err != nil {
		t.Fatalf("InstallShims failed: %v", err)
	}

	shimPath := filepath.Join(binDir, "terraform")
	info, err := os.Stat(shimPath)
	if err != nil {
		t.Fatalf("shim not created: %v", err)
	}
	if info.Mode()&0o111 == 0 {
		t.Fatal("shim is not executable")
	}

	if err := UninstallShims(binDir); err != nil {
		t.Fatalf("UninstallShims failed: %v", err)
	}
	if _, err := os.Stat(shimPath); !os.IsNotExist(err) {
		t.Fatal("shim not removed after uninstall")
	}
}

// --- Hook handler tests ---

func newTestServer() *httptest.Server {
	cfg := &config.Config{}
	h := NewHookServer(cfg)
	return httptest.NewServer(h.Handler())
}

func postHook(t *testing.T, url string, tool, command string) hookResponse {
	t.Helper()
	input, _ := json.Marshal(bashInput{Command: command})
	body, _ := json.Marshal(hookRequest{Tool: tool, Input: input})
	resp, err := http.Post(url+"/hooks/claude-code", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("POST failed: %v", err)
	}
	defer resp.Body.Close()
	var hr hookResponse
	if err := json.NewDecoder(resp.Body).Decode(&hr); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	return hr
}

func TestHook_TerraformApply_Denied(t *testing.T) {
	srv := newTestServer()
	defer srv.Close()
	hr := postHook(t, srv.URL, "Bash", "terraform apply")
	if hr.PermissionDecision != "deny" {
		t.Fatalf("expected deny, got %s", hr.PermissionDecision)
	}
	if hr.Message == "" {
		t.Fatal("expected non-empty deny message")
	}
}

func TestHook_TerraformDestroy_Denied(t *testing.T) {
	srv := newTestServer()
	defer srv.Close()
	hr := postHook(t, srv.URL, "Bash", "terraform destroy --auto-approve")
	if hr.PermissionDecision != "deny" {
		t.Fatalf("expected deny, got %s", hr.PermissionDecision)
	}
}

func TestHook_TerraformImport_Denied(t *testing.T) {
	srv := newTestServer()
	defer srv.Close()
	hr := postHook(t, srv.URL, "Bash", "terraform import aws_instance.foo i-123")
	if hr.PermissionDecision != "deny" {
		t.Fatalf("expected deny, got %s", hr.PermissionDecision)
	}
}

func TestHook_TerraformPlan_Rewritten(t *testing.T) {
	srv := newTestServer()
	defer srv.Close()
	hr := postHook(t, srv.URL, "Bash", "terraform plan")
	if hr.PermissionDecision != "allow" {
		t.Fatalf("expected allow, got %s", hr.PermissionDecision)
	}
	if hr.UpdatedInput == nil {
		t.Fatal("expected updatedInput for plan rewrite")
	}
	// Verify the rewritten command
	updated, ok := hr.UpdatedInput.(map[string]interface{})
	if !ok {
		t.Fatalf("unexpected updatedInput type: %T", hr.UpdatedInput)
	}
	if cmd, ok := updated["command"].(string); !ok || cmd != "palisade plan --dir ." {
		t.Fatalf("expected rewritten command 'palisade plan --dir .', got %v", updated["command"])
	}
}

func TestHook_PalisadeCommand_Allowed(t *testing.T) {
	srv := newTestServer()
	defer srv.Close()
	hr := postHook(t, srv.URL, "Bash", "palisade plan --dir .")
	if hr.PermissionDecision != "allow" {
		t.Fatalf("expected allow, got %s", hr.PermissionDecision)
	}
}

func TestHook_OtherCommand_Allowed(t *testing.T) {
	srv := newTestServer()
	defer srv.Close()
	hr := postHook(t, srv.URL, "Bash", "ls -la")
	if hr.PermissionDecision != "allow" {
		t.Fatalf("expected allow, got %s", hr.PermissionDecision)
	}
}

func TestHook_NonBashTool_Allowed(t *testing.T) {
	srv := newTestServer()
	defer srv.Close()

	body, _ := json.Marshal(hookRequest{Tool: "Read", Input: json.RawMessage(`{"path":"/tmp/foo"}`)})
	resp, err := http.Post(srv.URL+"/hooks/claude-code", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("POST failed: %v", err)
	}
	defer resp.Body.Close()
	var hr hookResponse
	json.NewDecoder(resp.Body).Decode(&hr)
	if hr.PermissionDecision != "allow" {
		t.Fatalf("expected allow for non-Bash tool, got %s", hr.PermissionDecision)
	}
}

func TestHook_InvalidJSON(t *testing.T) {
	srv := newTestServer()
	defer srv.Close()
	resp, err := http.Post(srv.URL+"/hooks/claude-code", "application/json", strings.NewReader("{invalid"))
	if err != nil {
		t.Fatalf("POST failed: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", resp.StatusCode)
	}
}

func TestHealth(t *testing.T) {
	srv := newTestServer()
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/health")
	if err != nil {
		t.Fatalf("GET /health failed: %v", err)
	}
	defer resp.Body.Close()
	var hr healthResponse
	if err := json.NewDecoder(resp.Body).Decode(&hr); err != nil {
		t.Fatalf("decode health response: %v", err)
	}
	if hr.Status != "ok" {
		t.Fatalf("expected status ok, got %s", hr.Status)
	}
	if hr.Version != "0.1.0" {
		t.Fatalf("expected version 0.1.0, got %s", hr.Version)
	}
}

```

File: /Users/safoineelkhabich/work/palisade/pkg/analyze/blast_radius.go
```go
package analyze

import (
	"math"

	"github.com/palisade-dev/palisade/pkg/models"
)

var actionWeights = map[string]float64{
	"delete":  5.0,
	"replace": 4.0,
	"update":  2.0,
	"create":  1.0,
	"read":    0.0,
	"no-op":   0.0,
}

const normalizationFactor = 10.0

func ComputeBlastRadius(plan *TerraformPlan, weights map[string]float64) *models.BlastRadiusReport {
	report := &models.BlastRadiusReport{}
	if plan == nil || len(plan.ResourceChanges) == 0 {
		report.Level = models.RiskLevelLow
		return report
	}

	// Count resources by type for dependency bonus
	typeCounts := make(map[string]int)
	for _, rc := range plan.ResourceChanges {
		typeCounts[rc.Type]++
	}

	var totalScore float64
	for _, rc := range plan.ResourceChanges {
		action := primaryAction(rc.Change.Actions)

		switch action {
		case "create":
			report.Creates++
		case "update":
			report.Updates++
		case "delete":
			report.Deletes++
		case "replace":
			report.Replaces++
		}

		aw := actionWeights[action]
		if aw == 0 {
			continue
		}

		report.TotalResources++

		rw := weights[rc.Type]
		if rw == 0 {
			rw = 1.0
		}

		dependencyBonus := 0.1 * float64(typeCounts[rc.Type]-1)
		resourceScore := aw * rw * (1 + dependencyBonus)
		totalScore += resourceScore

		report.Resources = append(report.Resources, models.ResourceRisk{
			Address:   rc.Address,
			Action:    action,
			RiskScore: resourceScore,
		})
	}

	report.Score = math.Min(100, totalScore/normalizationFactor)
	report.Level = classifyLevel(report.Score)
	return report
}

func primaryAction(actions []string) string {
	if len(actions) == 0 {
		return "no-op"
	}
	if len(actions) == 2 && contains(actions, "delete") && contains(actions, "create") {
		return "replace"
	}
	return actions[0]
}

func contains(ss []string, s string) bool {
	for _, v := range ss {
		if v == s {
			return true
		}
	}
	return false
}

func classifyLevel(score float64) models.RiskLevel {
	switch {
	case score >= 75:
		return models.RiskLevelHigh
	case score >= 25:
		return models.RiskLevelMedium
	default:
		return models.RiskLevelLow
	}
}

```

File: /Users/safoineelkhabich/work/palisade/pkg/models/blast_radius.go
```go
package models

type RiskLevel string

const (
	RiskLevelLow    RiskLevel = "LOW"
	RiskLevelMedium RiskLevel = "MEDIUM"
	RiskLevelHigh   RiskLevel = "HIGH"
)

type ResourceRisk struct {
	Address   string   `json:"address"`
	Action    string   `json:"action"`
	RiskScore float64  `json:"risk_score"`
	Flags     []string `json:"flags,omitempty"`
}

type BlastRadiusReport struct {
	Score          float64        `json:"score"`
	Level          RiskLevel      `json:"level"`
	TotalResources int            `json:"total_resources"`
	Creates        int            `json:"creates"`
	Updates        int            `json:"updates"`
	Deletes        int            `json:"deletes"`
	Replaces       int            `json:"replaces"`
	Resources      []ResourceRisk `json:"resources,omitempty"`
}

```

File: /Users/safoineelkhabich/work/palisade/pkg/models/operation.go
```go
package models

import (
	"crypto/rand"
	"fmt"
	"time"
)

type OperationStatus string

const (
	OperationStatusPendingPlan      OperationStatus = "pending_plan"
	OperationStatusPlanning         OperationStatus = "planning"
	OperationStatusPendingAnalysis  OperationStatus = "pending_analysis"
	OperationStatusAnalyzing        OperationStatus = "analyzing"
	OperationStatusPendingDecision  OperationStatus = "pending_decision"
	OperationStatusApproved         OperationStatus = "approved"
	OperationStatusDenied           OperationStatus = "denied"
	OperationStatusPendingApproval  OperationStatus = "pending_approval"
	OperationStatusApplying         OperationStatus = "applying"
	OperationStatusCompleted        OperationStatus = "completed"
	OperationStatusFailed           OperationStatus = "failed"
)

var validTransitions = map[OperationStatus][]OperationStatus{
	OperationStatusPendingPlan:     {OperationStatusPlanning, OperationStatusFailed},
	OperationStatusPlanning:        {OperationStatusPendingAnalysis, OperationStatusFailed},
	OperationStatusPendingAnalysis: {OperationStatusAnalyzing, OperationStatusFailed},
	OperationStatusAnalyzing:       {OperationStatusPendingDecision, OperationStatusFailed},
	OperationStatusPendingDecision: {OperationStatusApproved, OperationStatusDenied, OperationStatusPendingApproval, OperationStatusFailed},
	OperationStatusPendingApproval: {OperationStatusApproved, OperationStatusDenied, OperationStatusFailed},
	OperationStatusApproved:        {OperationStatusApplying, OperationStatusFailed},
	OperationStatusApplying:        {OperationStatusCompleted, OperationStatusFailed},
}

type Operation struct {
	ID              string              `json:"id"`
	Status          OperationStatus     `json:"status"`
	CreatedAt       time.Time           `json:"created_at"`
	UpdatedAt       time.Time           `json:"updated_at"`
	TerraformDir    string              `json:"terraform_dir"`
	Workspace       string              `json:"workspace"`
	PlanFile        string              `json:"plan_file,omitempty"`
	PlanHash        string              `json:"plan_hash,omitempty"`
	PlanJSON        string              `json:"plan_json,omitempty"`
	BlastRadius     *BlastRadiusReport  `json:"blast_radius,omitempty"`
	PolicyResults   []PolicyReport      `json:"policy_results,omitempty"`
	Decision        string              `json:"decision,omitempty"`
	ApprovalToken   *ApprovalToken      `json:"approval_token,omitempty"`
	StateSnapshot   string              `json:"state_snapshot,omitempty"`
	Outcome         *ApplyOutcome       `json:"outcome,omitempty"`
}

func generateID(prefix string) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		panic(fmt.Sprintf("failed to generate random ID: %v", err))
	}
	for i := range b {
		b[i] = charset[b[i]%byte(len(charset))]
	}
	return prefix + string(b)
}

func NewOperation(dir, workspace string) *Operation {
	now := time.Now().UTC()
	return &Operation{
		ID:           generateID("op_"),
		Status:       OperationStatusPendingPlan,
		CreatedAt:    now,
		UpdatedAt:    now,
		TerraformDir: dir,
		Workspace:    workspace,
	}
}

func (o *Operation) CanTransitionTo(target OperationStatus) bool {
	allowed, ok := validTransitions[o.Status]
	if !ok {
		return false
	}
	for _, s := range allowed {
		if s == target {
			return true
		}
	}
	return false
}

func (o *Operation) TransitionTo(target OperationStatus) error {
	if !o.CanTransitionTo(target) {
		return fmt.Errorf("invalid state transition from %s to %s", o.Status, target)
	}
	o.Status = target
	o.UpdatedAt = time.Now().UTC()
	return nil
}

```

File: /Users/safoineelkhabich/work/palisade/pkg/decide/decide_test.go
```go
package decide

import (
	"testing"

	"github.com/palisade-dev/palisade/internal/config"
	"github.com/palisade-dev/palisade/pkg/models"
)

func defaultBlastCfg() *config.BlastRadiusConfig {
	return &config.BlastRadiusConfig{
		AutoApproveBelow:   25,
		RequireReviewAbove: 24,
		BlockAbove:         100,
	}
}

func defaultApprovalCfg() *config.ApprovalConfig {
	return &config.ApprovalConfig{
		RequireForWorkspaces:  []string{"production"},
		AutoApproveWorkspaces: []string{"sandbox"},
	}
}

func blastReport(score float64, level models.RiskLevel) *models.BlastRadiusReport {
	return &models.BlastRadiusReport{
		Score: score,
		Level: level,
	}
}

func passPolicy(name string) models.PolicyReport {
	return models.PolicyReport{Name: name, Source: models.PolicySourceBuiltin, Result: models.PolicyResultPass}
}

func warnPolicy(name string) models.PolicyReport {
	return models.PolicyReport{Name: name, Source: models.PolicySourceBuiltin, Result: models.PolicyResultWarn}
}

func approvalPolicy(name string) models.PolicyReport {
	return models.PolicyReport{Name: name, Source: models.PolicySourceCustom, Result: models.PolicyResultApprovalRequired}
}

func failPolicy(name string) models.PolicyReport {
	return models.PolicyReport{Name: name, Source: models.PolicySourceCustom, Result: models.PolicyResultFail}
}

func TestLowBlastAllPass(t *testing.T) {
	result := Evaluate(
		blastReport(10, models.RiskLevelLow),
		[]models.PolicyReport{passPolicy("no-delete")},
		defaultBlastCfg(),
		"dev",
		defaultApprovalCfg(),
	)
	if result.Decision != Allow {
		t.Errorf("expected ALLOW, got %s", result.Decision)
	}
	if result.ApprovalRequired {
		t.Error("expected ApprovalRequired=false")
	}
}

func TestLowBlastApprovalPolicy(t *testing.T) {
	result := Evaluate(
		blastReport(10, models.RiskLevelLow),
		[]models.PolicyReport{approvalPolicy("sensitive-change")},
		defaultBlastCfg(),
		"dev",
		defaultApprovalCfg(),
	)
	if result.Decision != Review {
		t.Errorf("expected REVIEW, got %s", result.Decision)
	}
	if !result.ApprovalRequired {
		t.Error("expected ApprovalRequired=true")
	}
}

func TestAnyBlastBlockPolicy(t *testing.T) {
	for _, level := range []struct {
		score float64
		level models.RiskLevel
	}{
		{10, models.RiskLevelLow},
		{50, models.RiskLevelMedium},
		{90, models.RiskLevelHigh},
	} {
		result := Evaluate(
			blastReport(level.score, level.level),
			[]models.PolicyReport{failPolicy("no-public-s3")},
			defaultBlastCfg(),
			"dev",
			defaultApprovalCfg(),
		)
		if result.Decision != Block {
			t.Errorf("score=%v: expected BLOCK, got %s", level.score, result.Decision)
		}
		if len(result.PolicyViolations) != 1 || result.PolicyViolations[0] != "no-public-s3" {
			t.Errorf("expected policy violation 'no-public-s3', got %v", result.PolicyViolations)
		}
	}
}

func TestMediumBlastAllPass(t *testing.T) {
	result := Evaluate(
		blastReport(50, models.RiskLevelMedium),
		[]models.PolicyReport{passPolicy("no-delete")},
		defaultBlastCfg(),
		"dev",
		defaultApprovalCfg(),
	)
	if result.Decision != Review {
		t.Errorf("expected REVIEW, got %s", result.Decision)
	}
}

func TestHighBlastAllPass(t *testing.T) {
	result := Evaluate(
		blastReport(90, models.RiskLevelHigh),
		[]models.PolicyReport{passPolicy("no-delete")},
		defaultBlastCfg(),
		"dev",
		defaultApprovalCfg(),
	)
	if result.Decision != Review {
		t.Errorf("expected REVIEW, got %s", result.Decision)
	}
}

func TestProductionWorkspaceOverride(t *testing.T) {
	result := Evaluate(
		blastReport(10, models.RiskLevelLow),
		[]models.PolicyReport{passPolicy("no-delete")},
		defaultBlastCfg(),
		"production",
		defaultApprovalCfg(),
	)
	if result.Decision != Review {
		t.Errorf("expected REVIEW for production workspace, got %s", result.Decision)
	}
	if !result.ApprovalRequired {
		t.Error("expected ApprovalRequired=true for production workspace")
	}
}

func TestSandboxWorkspaceOverride(t *testing.T) {
	result := Evaluate(
		blastReport(50, models.RiskLevelMedium),
		[]models.PolicyReport{passPolicy("no-delete")},
		defaultBlastCfg(),
		"sandbox",
		defaultApprovalCfg(),
	)
	if result.Decision != Allow {
		t.Errorf("expected ALLOW for sandbox workspace, got %s", result.Decision)
	}
}

func TestBlockPolicySandboxStillBlocks(t *testing.T) {
	result := Evaluate(
		blastReport(10, models.RiskLevelLow),
		[]models.PolicyReport{failPolicy("no-public-s3")},
		defaultBlastCfg(),
		"sandbox",
		defaultApprovalCfg(),
	)
	if result.Decision != Block {
		t.Errorf("expected BLOCK even in sandbox, got %s", result.Decision)
	}
}

func TestReasonsPopulated(t *testing.T) {
	result := Evaluate(
		blastReport(10, models.RiskLevelLow),
		[]models.PolicyReport{passPolicy("no-delete")},
		defaultBlastCfg(),
		"dev",
		defaultApprovalCfg(),
	)
	if len(result.Reasons) == 0 {
		t.Error("expected reasons to be populated")
	}
}

func TestLowBlastWarningsAllow(t *testing.T) {
	result := Evaluate(
		blastReport(10, models.RiskLevelLow),
		[]models.PolicyReport{warnPolicy("tag-check")},
		defaultBlastCfg(),
		"dev",
		defaultApprovalCfg(),
	)
	if result.Decision != Allow {
		t.Errorf("expected ALLOW for low blast + warnings, got %s", result.Decision)
	}
}

```

File: /Users/safoineelkhabich/work/palisade/pkg/models/audit_test.go
```go
package models

import (
	"strings"
	"testing"
)

func TestNewAuditEntry(t *testing.T) {
	entry := NewAuditEntry(EventTypePlanRequested, "op_test1234", "")

	if !strings.HasPrefix(entry.EntryID, "aud_") {
		t.Errorf("expected entry ID prefix 'aud_', got %s", entry.EntryID)
	}
	if entry.EventType != EventTypePlanRequested {
		t.Errorf("expected event type plan_requested, got %s", entry.EventType)
	}
	if entry.OperationID != "op_test1234" {
		t.Errorf("unexpected operation_id: %s", entry.OperationID)
	}
	if entry.Timestamp.IsZero() {
		t.Error("expected non-zero timestamp")
	}
}

func TestAuditEntryComputeHash(t *testing.T) {
	entry := NewAuditEntry(EventTypePlanRequested, "op_test1234", "")
	hash := entry.ComputeHash()

	if hash == "" {
		t.Fatal("hash should not be empty")
	}
	if entry.EntryHash != hash {
		t.Error("entry_hash field should match returned hash")
	}
	if len(hash) != 64 { // SHA-256 hex
		t.Errorf("expected hash length 64, got %d", len(hash))
	}
}

func TestAuditEntryHashDeterministic(t *testing.T) {
	entry := NewAuditEntry(EventTypePlanCompleted, "op_test1234", "prev_hash_abc")
	hash1 := entry.ComputeHash()
	hash2 := entry.ComputeHash()

	if hash1 != hash2 {
		t.Error("hash computation should be deterministic")
	}
}

func TestAuditEntryHashChain(t *testing.T) {
	entry1 := NewAuditEntry(EventTypePlanRequested, "op_test1234", "")
	hash1 := entry1.ComputeHash()

	entry2 := NewAuditEntry(EventTypePlanCompleted, "op_test1234", hash1)
	hash2 := entry2.ComputeHash()

	entry3 := NewAuditEntry(EventTypeAnalysisCompleted, "op_test1234", hash2)
	hash3 := entry3.ComputeHash()

	// Each hash should be unique
	if hash1 == hash2 || hash2 == hash3 || hash1 == hash3 {
		t.Error("chain entries should have unique hashes")
	}

	// Verify chain integrity
	if entry2.PrevHash != hash1 {
		t.Error("entry2 prev_hash should equal entry1 hash")
	}
	if entry3.PrevHash != hash2 {
		t.Error("entry3 prev_hash should equal entry2 hash")
	}
}

func TestAuditEntryDifferentInputsDifferentHash(t *testing.T) {
	e1 := NewAuditEntry(EventTypePlanRequested, "op_aaaaaaaa", "")
	e2 := NewAuditEntry(EventTypePlanCompleted, "op_aaaaaaaa", "")

	// Force same timestamps for deterministic comparison
	e2.Timestamp = e1.Timestamp
	e2.EntryID = e1.EntryID

	h1 := e1.ComputeHash()
	h2 := e2.ComputeHash()

	if h1 == h2 {
		t.Error("different event types should produce different hashes")
	}
}

```

File: /Users/safoineelkhabich/work/palisade/pkg/execute/command.go
```go
package execute

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"os/exec"
	"syscall"
)

// dangerousFlags are flags that must be stripped from terraform commands
// to prevent bypassing Palisade's approval workflow.
var dangerousFlags = map[string]bool{
	"--auto-approve": true,
	"-auto-approve":  true,
	"--force":        true,
}

// stripDangerousFlags removes flags that could bypass safety controls.
func stripDangerousFlags(args []string) []string {
	filtered := make([]string, 0, len(args))
	for _, arg := range args {
		if !dangerousFlags[arg] {
			filtered = append(filtered, arg)
		}
	}
	return filtered
}

// RunTerraform executes a terraform command, capturing stdout and stderr separately.
// It strips dangerous flags like --auto-approve and --force.
func RunTerraform(bin string, dir string, args ...string) (stdout string, stderr string, exitCode int, err error) {
	args = stripDangerousFlags(args)

	cmd := exec.Command(bin, args...)
	cmd.Dir = dir

	var stdoutBuf, stderrBuf bytes.Buffer
	cmd.Stdout = &stdoutBuf
	cmd.Stderr = &stderrBuf

	err = cmd.Run()
	stdout = stdoutBuf.String()
	stderr = stderrBuf.String()

	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			if status, ok := exitErr.Sys().(syscall.WaitStatus); ok {
				exitCode = status.ExitStatus()
			} else {
				exitCode = 1
			}
			// Non-zero exit is not a Go error for our purposes — caller checks exitCode.
			err = nil
		}
		return
	}

	exitCode = 0
	return
}

// ComputeFileHash returns the hex-encoded SHA-256 hash of a file's contents.
func ComputeFileHash(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

```

File: /Users/safoineelkhabich/work/palisade/pkg/audit/token.go
```go
package audit

import (
	"errors"
	"time"

	"github.com/palisade-dev/palisade/pkg/models"
)

var (
	ErrPlanHashMismatch       = errors.New("token plan hash does not match operation")
	ErrTokenExpired           = errors.New("approval token has expired")
	ErrPolicyBundleMismatch   = errors.New("token policy bundle hash does not match current")
	ErrWorkspaceMismatch      = errors.New("token workspace does not match operation")
	ErrInvalidSignature       = errors.New("token HMAC signature is invalid")
)

// GenerateToken creates a signed approval token bound to the given operation.
func GenerateToken(op *models.Operation, approver string, ttl time.Duration, signingKey []byte) (*models.ApprovalToken, error) {
	token := models.NewApprovalToken(op.ID, op.PlanHash, op.Workspace, "")
	token.Approver = approver
	token.ExpiresAt = token.ApprovedAt.Add(ttl)
	if op.BlastRadius != nil {
		token.BlastRadiusScore = op.BlastRadius.Score
	}
	token.PalisadeVersion = "0.1.0"
	token.Sign(signingKey)
	return token, nil
}

// VerifyToken checks all bindings between the token, operation, and current policy state.
func VerifyToken(token *models.ApprovalToken, op *models.Operation, policyBundleHash string, signingKey []byte) error {
	if token.PlanHash != op.PlanHash {
		return ErrPlanHashMismatch
	}
	if time.Now().After(token.ExpiresAt) {
		return ErrTokenExpired
	}
	if token.PolicyBundleHash != policyBundleHash {
		return ErrPolicyBundleMismatch
	}
	if token.Workspace != op.Workspace {
		return ErrWorkspaceMismatch
	}
	if !token.Verify(signingKey) {
		return ErrInvalidSignature
	}
	return nil
}

```

File: /Users/safoineelkhabich/work/palisade/pkg/audit/logger.go
```go
package audit

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/palisade-dev/palisade/pkg/models"
)

// Logger writes hash-chained audit entries to a JSONL file.
type Logger struct {
	path     string
	lastHash string
	counter  int
	mu       sync.Mutex
}

// NewLogger opens or creates an audit log file and initializes state from existing entries.
func NewLogger(path string) (*Logger, error) {
	l := &Logger{path: path}

	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDONLY, 0644)
	if err != nil {
		return nil, fmt.Errorf("open audit log: %w", err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 1024*1024), 1024*1024)
	for scanner.Scan() {
		var entry models.AuditEntry
		if err := json.Unmarshal(scanner.Bytes(), &entry); err != nil {
			continue
		}
		l.lastHash = entry.EntryHash
		l.counter++
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scan audit log: %w", err)
	}

	return l, nil
}

// Log appends an audit entry to the log with hash chaining.
func (l *Logger) Log(entry *models.AuditEntry) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	l.counter++
	entry.EntryID = fmt.Sprintf("aud_%06d", l.counter)
	entry.Timestamp = time.Now().UTC()
	entry.PrevHash = l.lastHash
	entry.ComputeHash()

	data, err := json.Marshal(entry)
	if err != nil {
		return fmt.Errorf("marshal audit entry: %w", err)
	}

	f, err := os.OpenFile(l.path, os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("open audit log for append: %w", err)
	}
	defer f.Close()

	if _, err := f.Write(append(data, '\n')); err != nil {
		return fmt.Errorf("write audit entry: %w", err)
	}

	l.lastHash = entry.EntryHash
	return nil
}

// Read returns audit entries filtered by time and event types.
func (l *Logger) Read(since time.Time, eventTypes []string) ([]models.AuditEntry, error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	f, err := os.Open(l.path)
	if err != nil {
		return nil, fmt.Errorf("open audit log: %w", err)
	}
	defer f.Close()

	typeSet := make(map[string]bool, len(eventTypes))
	for _, t := range eventTypes {
		typeSet[t] = true
	}

	var entries []models.AuditEntry
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 1024*1024), 1024*1024)
	for scanner.Scan() {
		var entry models.AuditEntry
		if err := json.Unmarshal(scanner.Bytes(), &entry); err != nil {
			continue
		}
		if entry.Timestamp.Before(since) {
			continue
		}
		if len(typeSet) > 0 && !typeSet[string(entry.EventType)] {
			continue
		}
		entries = append(entries, entry)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scan audit log: %w", err)
	}

	return entries, nil
}

// Verify reads the entire log and checks hash chain integrity.
func (l *Logger) Verify() error {
	l.mu.Lock()
	defer l.mu.Unlock()

	f, err := os.Open(l.path)
	if err != nil {
		return fmt.Errorf("open audit log: %w", err)
	}
	defer f.Close()

	var prevHash string
	lineNum := 0

	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 1024*1024), 1024*1024)
	for scanner.Scan() {
		lineNum++
		var entry models.AuditEntry
		if err := json.Unmarshal(scanner.Bytes(), &entry); err != nil {
			return fmt.Errorf("line %d: invalid JSON: %w", lineNum, err)
		}

		if entry.PrevHash != prevHash {
			return fmt.Errorf("line %d: prev_hash mismatch: expected %q, got %q", lineNum, prevHash, entry.PrevHash)
		}

		savedHash := entry.EntryHash
		entry.ComputeHash()
		if entry.EntryHash != savedHash {
			return fmt.Errorf("line %d: entry_hash mismatch: expected %q, got %q", lineNum, entry.EntryHash, savedHash)
		}

		prevHash = entry.EntryHash
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("scan audit log: %w", err)
	}

	return nil
}

```

File: /Users/safoineelkhabich/work/palisade/pkg/models/audit.go
```go
package models

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"
)

type EventType string

const (
	EventTypePlanRequested      EventType = "plan_requested"
	EventTypePlanCompleted      EventType = "plan_completed"
	EventTypeAnalysisCompleted  EventType = "analysis_completed"
	EventTypePolicyEvaluated    EventType = "policy_evaluated"
	EventTypeDecisionMade       EventType = "decision_made"
	EventTypeApprovalGranted    EventType = "approval_granted"
	EventTypeApplyRequested     EventType = "apply_requested"
	EventTypeApplyCompleted     EventType = "apply_completed"
)

type AgentInfo struct {
	Name    string `json:"name,omitempty"`
	Version string `json:"version,omitempty"`
	PID     int    `json:"pid,omitempty"`
}

type TerraformInfo struct {
	Dir       string `json:"dir,omitempty"`
	Workspace string `json:"workspace,omitempty"`
	PlanHash  string `json:"plan_hash,omitempty"`
}

type AnalysisInfo struct {
	BlastRadius *BlastRadiusReport `json:"blast_radius,omitempty"`
}

type PolicyInfo struct {
	Results []PolicyReport `json:"results,omitempty"`
}

type DecisionInfo struct {
	Decision string `json:"decision,omitempty"`
	Reason   string `json:"reason,omitempty"`
}

type ApprovalInfo struct {
	TokenID  string `json:"token_id,omitempty"`
	Approver string `json:"approver,omitempty"`
}

type OutcomeInfo struct {
	Status    string `json:"status,omitempty"`
	Added     int    `json:"added,omitempty"`
	Changed   int    `json:"changed,omitempty"`
	Destroyed int    `json:"destroyed,omitempty"`
}

type AuditEntry struct {
	EntryID     string        `json:"entry_id"`
	Timestamp   time.Time     `json:"timestamp"`
	PrevHash    string        `json:"prev_hash"`
	EventType   EventType     `json:"event_type"`
	OperationID string        `json:"operation_id"`
	Agent       *AgentInfo    `json:"agent,omitempty"`
	Terraform   *TerraformInfo `json:"terraform,omitempty"`
	Analysis    *AnalysisInfo  `json:"analysis,omitempty"`
	Policy      *PolicyInfo    `json:"policy,omitempty"`
	Decision    *DecisionInfo  `json:"decision,omitempty"`
	Approval    *ApprovalInfo  `json:"approval,omitempty"`
	Outcome     *OutcomeInfo   `json:"outcome,omitempty"`
	EntryHash   string        `json:"entry_hash"`
}

func NewAuditEntry(eventType EventType, operationID, prevHash string) *AuditEntry {
	return &AuditEntry{
		EntryID:     generateID("aud_"),
		Timestamp:   time.Now().UTC(),
		PrevHash:    prevHash,
		EventType:   eventType,
		OperationID: operationID,
	}
}

func (e *AuditEntry) ComputeHash() string {
	payload := fmt.Sprintf("%s|%d|%s|%s|%s",
		e.EntryID,
		e.Timestamp.Unix(),
		e.PrevHash,
		e.EventType,
		e.OperationID,
	)
	hash := sha256.Sum256([]byte(payload))
	e.EntryHash = hex.EncodeToString(hash[:])
	return e.EntryHash
}

```

File: /Users/safoineelkhabich/work/palisade/pkg/intercept/shim.go
```go
package intercept

import (
	"fmt"
	"os"
	"path/filepath"
)

// InstallShims creates wrapper scripts in binDir for intercepted tools.
func InstallShims(binDir string) error {
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		return fmt.Errorf("creating shim directory: %w", err)
	}

	palisadeBin, err := os.Executable()
	if err != nil {
		palisadeBin = "palisade"
	}

	script := GenerateShimScript("terraform", palisadeBin)
	shimPath := filepath.Join(binDir, "terraform")
	if err := os.WriteFile(shimPath, []byte(script), 0o755); err != nil {
		return fmt.Errorf("writing terraform shim: %w", err)
	}

	return nil
}

// UninstallShims removes wrapper scripts from binDir.
func UninstallShims(binDir string) error {
	shimPath := filepath.Join(binDir, "terraform")
	if err := os.Remove(shimPath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("removing terraform shim: %w", err)
	}
	return nil
}

// GenerateShimScript generates a shell wrapper script for the given tool.
func GenerateShimScript(tool string, palisadeBin string) string {
	return fmt.Sprintf(`#!/usr/bin/env bash
# Palisade shim for %[1]s — routes dangerous commands through palisade
set -euo pipefail

PALISADE_BIN=%[2]q

# Find the real %[1]s binary (skip this shim)
find_real_binary() {
  local self
  self="$(cd "$(dirname "$0")" && pwd)/$(basename "$0")"
  IFS=: read -ra dirs <<< "$PATH"
  for dir in "${dirs[@]}"; do
    local candidate="$dir/%[1]s"
    if [[ -x "$candidate" && "$(cd "$(dirname "$candidate")" && pwd)/$(basename "$candidate")" != "$self" ]]; then
      echo "$candidate"
      return
    fi
  done
  echo "%[1]s"
}

REAL_BIN="$(find_real_binary)"

case "${1:-}" in
  apply|destroy|import)
    exec "$PALISADE_BIN" "$@"
    ;;
  plan)
    exec "$REAL_BIN" "$@"
    ;;
  *)
    exec "$REAL_BIN" "$@"
    ;;
esac
`, tool, palisadeBin)
}

```

File: /Users/safoineelkhabich/work/palisade/pkg/mcp/mcp_test.go
```go
package mcp

import (
	"context"
	"encoding/json"
	"testing"

	mcplib "github.com/mark3labs/mcp-go/mcp"

	"github.com/palisade-dev/palisade/internal/config"
	"github.com/palisade-dev/palisade/pkg/policy"
)

func testServer(t *testing.T) *Server {
	t.Helper()
	cfg := &config.Config{
		BlastRadius: config.BlastRadiusConfig{
			AutoApproveBelow:   10,
			RequireReviewAbove: 50,
		},
		Approval: config.ApprovalConfig{},
		Server: config.ServerConfig{
			Host: "localhost",
			Port: 8080,
		},
	}

	engine, err := policy.NewEngine("", "")
	if err != nil {
		t.Fatalf("creating policy engine: %v", err)
	}

	return NewServer(cfg, engine, nil, nil)
}

func TestNewServer(t *testing.T) {
	s := testServer(t)
	if s == nil {
		t.Fatal("expected non-nil server")
	}
	if s.mcpServer == nil {
		t.Fatal("expected non-nil mcp server")
	}
}

func TestToolRegistration(t *testing.T) {
	s := testServer(t)

	// List tools via the MCP protocol
	ctx := context.Background()
	response := s.mcpServer.HandleMessage(ctx, mustJSON(t, map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "initialize",
		"params": map[string]any{
			"protocolVersion": "2025-03-26",
			"clientInfo": map[string]any{
				"name":    "test-client",
				"version": "1.0.0",
			},
			"capabilities": map[string]any{},
		},
	}))
	if response == nil {
		t.Fatal("expected initialize response")
	}

	// Now list tools
	response = s.mcpServer.HandleMessage(ctx, mustJSON(t, map[string]any{
		"jsonrpc": "2.0",
		"id":      2,
		"method":  "tools/list",
		"params":  map[string]any{},
	}))
	if response == nil {
		t.Fatal("expected tools/list response")
	}

	// Parse response to get tools
	respBytes, err := json.Marshal(response)
	if err != nil {
		t.Fatalf("marshaling response: %v", err)
	}

	var rpcResp struct {
		Result struct {
			Tools []mcplib.Tool `json:"tools"`
		} `json:"result"`
	}
	if err := json.Unmarshal(respBytes, &rpcResp); err != nil {
		t.Fatalf("unmarshaling response: %v", err)
	}

	expectedTools := map[string]bool{
		"terraform_plan":    false,
		"terraform_apply":   false,
		"blast_radius":      false,
		"check_policy":      false,
		"state_list":        false,
		"approve_operation": false,
	}

	for _, tool := range rpcResp.Result.Tools {
		if _, ok := expectedTools[tool.Name]; ok {
			expectedTools[tool.Name] = true
		}
	}

	for name, found := range expectedTools {
		if !found {
			t.Errorf("tool %q not registered", name)
		}
	}

	if len(rpcResp.Result.Tools) != 6 {
		t.Errorf("expected 6 tools, got %d", len(rpcResp.Result.Tools))
	}
}

func TestToolAnnotations(t *testing.T) {
	tests := []struct {
		name            string
		toolFunc        func() mcplib.Tool
		wantReadOnly    bool
		wantDestructive bool
	}{
		{"terraform_plan", terraformPlanTool, true, false},
		{"terraform_apply", terraformApplyTool, false, true},
		{"blast_radius", blastRadiusTool, true, false},
		{"check_policy", checkPolicyTool, true, false},
		{"state_list", stateListTool, true, false},
		{"approve_operation", approveOperationTool, false, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tool := tt.toolFunc()

			if tool.Annotations.ReadOnlyHint == nil {
				t.Fatal("ReadOnlyHint is nil")
			}
			if *tool.Annotations.ReadOnlyHint != tt.wantReadOnly {
				t.Errorf("ReadOnlyHint = %v, want %v", *tool.Annotations.ReadOnlyHint, tt.wantReadOnly)
			}

			if tool.Annotations.DestructiveHint == nil {
				t.Fatal("DestructiveHint is nil")
			}
			if *tool.Annotations.DestructiveHint != tt.wantDestructive {
				t.Errorf("DestructiveHint = %v, want %v", *tool.Annotations.DestructiveHint, tt.wantDestructive)
			}
		})
	}
}

func TestErrorResponseFormat(t *testing.T) {
	result := toolError("something went wrong")
	if !result.IsError {
		t.Error("expected IsError to be true")
	}
	if len(result.Content) == 0 {
		t.Fatal("expected content in error response")
	}
}

func TestBlastRadiusHandler_MissingParam(t *testing.T) {
	s := testServer(t)
	req := mcplib.CallToolRequest{}
	result, err := s.handleBlastRadius(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.IsError {
		t.Error("expected error result for missing parameter")
	}
}

func TestCheckPolicyHandler_MissingParam(t *testing.T) {
	s := testServer(t)
	req := mcplib.CallToolRequest{}
	result, err := s.handleCheckPolicy(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.IsError {
		t.Error("expected error result for missing parameter")
	}
}

func TestStateListHandler_MissingParam(t *testing.T) {
	s := testServer(t)
	req := mcplib.CallToolRequest{}
	result, err := s.handleStateList(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.IsError {
		t.Error("expected error result for missing parameter")
	}
}

func TestApproveOperationHandler_MissingParam(t *testing.T) {
	s := testServer(t)
	req := mcplib.CallToolRequest{}
	result, err := s.handleApproveOperation(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.IsError {
		t.Error("expected error result for missing parameter")
	}
}

func mustJSON(t *testing.T, v any) json.RawMessage {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshaling JSON: %v", err)
	}
	return b
}

```

File: /Users/safoineelkhabich/work/palisade/pkg/policy/loader.go
```go
package policy

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// LoadPolicies loads all .rego files from the given directory,
// skipping _test.rego files and subdirectories.
func LoadPolicies(dir string) (map[string]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("reading directory %s: %w", dir, err)
	}

	policies := make(map[string]string)
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasSuffix(name, ".rego") {
			continue
		}
		if strings.HasSuffix(name, "_test.rego") {
			continue
		}

		content, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return nil, fmt.Errorf("reading policy %s: %w", name, err)
		}
		policies[name] = string(content)
	}

	return policies, nil
}

```

File: /Users/safoineelkhabich/work/palisade/internal/config/defaults.go
```go
package config

import "time"

// DefaultConfig returns a Config populated with all spec-defined defaults.
func DefaultConfig() *Config {
	return &Config{
		Version: "1",
		Terraform: TerraformConfig{
			Enabled:                true,
			RequirePlanBeforeApply: true,
			StateSnapshot:          true,
			PlanOutputFormat:       "json",
			BinaryPath:             "terraform",
			WorkingDirs:            []string{"."},
		},
		BlastRadius: BlastRadiusConfig{
			AutoApproveBelow:   25,
			RequireReviewAbove: 50,
			BlockAbove:         100,
			ResourceWeights:    map[string]float64{},
		},
		Policies: PoliciesConfig{
			Builtin:              []string{"no_wildcard_iam", "require_tags"},
			CustomRegoDir:        "",
			ChangeCountThreshold: 10,
			RequiredTags:         []string{},
		},
		Approval: ApprovalConfig{
			TokenTTL:              Duration{Duration: 1 * time.Hour},
			RequireForWorkspaces:  []string{"production"},
			AutoApproveWorkspaces: []string{"dev"},
		},
		Agents: AgentsConfig{
			ClaudeCode: ClaudeCodeConfig{
				HookMode: "pre_and_post",
				HookPort: 9091,
			},
			Codex: CodexConfig{
				GenerateExecPolicy: true,
			},
			Universal: UniversalConfig{
				PathShim: true,
			},
		},
		Audit: AuditConfig{
			Format:    "jsonl",
			Path:      ".palisade/audit.jsonl",
			HashChain: true,
			MaxSizeMB: 50,
		},
		Server: ServerConfig{
			Port: 9090,
			Host: "127.0.0.1",
		},
	}
}

```

File: /Users/safoineelkhabich/work/palisade/internal/config/loader.go
```go
package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Load reads a config file at the given path and merges it over defaults.
func Load(path string) (*Config, error) {
	cfg := DefaultConfig()

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading config file: %w", err)
	}

	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("parsing config file: %w", err)
	}

	if err := Validate(cfg); err != nil {
		return nil, fmt.Errorf("validating config: %w", err)
	}

	return cfg, nil
}

// LoadWithDefaults returns the default config merged with any discovered
// config files using the three-layer merge strategy:
//  1. Built-in defaults (lowest priority)
//  2. Global config (~/.palisade/config.yaml)
//  3. Project config (.palisade.yaml in working dir)
//
// Enterprise-managed config is a placeholder for future SaaS integration.
func LoadWithDefaults() (*Config, error) {
	cfg := DefaultConfig()

	// Layer 2: Global config
	home, err := os.UserHomeDir()
	if err == nil {
		globalPath := filepath.Join(home, ".palisade", "config.yaml")
		if err := mergeFromFile(cfg, globalPath); err != nil {
			return nil, fmt.Errorf("loading global config: %w", err)
		}
	}

	// Layer 3: Project config
	if err := mergeFromFile(cfg, ".palisade.yaml"); err != nil {
		return nil, fmt.Errorf("loading project config: %w", err)
	}

	// Layer 4 (placeholder): Enterprise-managed config would be merged here.

	if err := Validate(cfg); err != nil {
		return nil, fmt.Errorf("validating config: %w", err)
	}

	return cfg, nil
}

// mergeFromFile reads a YAML file and unmarshals it over the existing config.
// If the file does not exist, it is silently skipped.
func mergeFromFile(cfg *Config, path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	return yaml.Unmarshal(data, cfg)
}

```

File: /Users/safoineelkhabich/work/palisade/pkg/audit/store.go
```go
package audit

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/palisade-dev/palisade/pkg/models"
)

// Store persists operations, plans, approvals, and outcomes to disk.
type Store struct {
	baseDir string
}

// NewStore creates a Store rooted at baseDir, creating the operations directory if needed.
func NewStore(baseDir string) (*Store, error) {
	opsDir := filepath.Join(baseDir, ".palisade", "operations")
	if err := os.MkdirAll(opsDir, 0755); err != nil {
		return nil, fmt.Errorf("create operations dir: %w", err)
	}
	snapshotDir := filepath.Join(baseDir, ".palisade", "snapshots")
	if err := os.MkdirAll(snapshotDir, 0755); err != nil {
		return nil, fmt.Errorf("create snapshots dir: %w", err)
	}
	return &Store{baseDir: baseDir}, nil
}

func (s *Store) opDir(opID string) string {
	return filepath.Join(s.baseDir, ".palisade", "operations", opID)
}

func (s *Store) ensureOpDir(opID string) error {
	return os.MkdirAll(s.opDir(opID), 0755)
}

func (s *Store) writeJSON(path string, v interface{}) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

func (s *Store) readJSON(path string, v interface{}) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, v)
}

// SaveOperation persists an operation to disk.
func (s *Store) SaveOperation(op *models.Operation) error {
	if err := s.ensureOpDir(op.ID); err != nil {
		return fmt.Errorf("ensure op dir: %w", err)
	}
	path := filepath.Join(s.opDir(op.ID), "operation.json")
	return s.writeJSON(path, op)
}

// LoadOperation reads an operation from disk.
func (s *Store) LoadOperation(opID string) (*models.Operation, error) {
	path := filepath.Join(s.opDir(opID), "operation.json")
	var op models.Operation
	if err := s.readJSON(path, &op); err != nil {
		return nil, fmt.Errorf("load operation %s: %w", opID, err)
	}
	return &op, nil
}

// SavePlanJSON persists the Terraform plan JSON output.
func (s *Store) SavePlanJSON(opID string, data []byte) error {
	if err := s.ensureOpDir(opID); err != nil {
		return fmt.Errorf("ensure op dir: %w", err)
	}
	path := filepath.Join(s.opDir(opID), "plan.json")
	return os.WriteFile(path, data, 0644)
}

// LoadPlanJSON reads the Terraform plan JSON output.
func (s *Store) LoadPlanJSON(opID string) ([]byte, error) {
	path := filepath.Join(s.opDir(opID), "plan.json")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("load plan %s: %w", opID, err)
	}
	return data, nil
}

// SaveApproval persists an approval token for an operation.
func (s *Store) SaveApproval(opID string, token *models.ApprovalToken) error {
	if err := s.ensureOpDir(opID); err != nil {
		return fmt.Errorf("ensure op dir: %w", err)
	}
	path := filepath.Join(s.opDir(opID), "approval.json")
	return s.writeJSON(path, token)
}

// LoadApproval reads an approval token for an operation.
func (s *Store) LoadApproval(opID string) (*models.ApprovalToken, error) {
	path := filepath.Join(s.opDir(opID), "approval.json")
	var token models.ApprovalToken
	if err := s.readJSON(path, &token); err != nil {
		return nil, fmt.Errorf("load approval %s: %w", opID, err)
	}
	return &token, nil
}

// SaveOutcome persists an apply outcome for an operation.
func (s *Store) SaveOutcome(opID string, outcome *models.ApplyOutcome) error {
	if err := s.ensureOpDir(opID); err != nil {
		return fmt.Errorf("ensure op dir: %w", err)
	}
	path := filepath.Join(s.opDir(opID), "outcome.json")
	return s.writeJSON(path, outcome)
}

// SaveStateSnapshot persists a Terraform state snapshot.
func (s *Store) SaveStateSnapshot(opID string, stateData []byte) error {
	path := filepath.Join(s.baseDir, ".palisade", "snapshots", opID+".tfstate")
	return os.WriteFile(path, stateData, 0644)
}

```

File: /Users/safoineelkhabich/work/palisade/pkg/mcp/handlers.go
```go
package mcp

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/mark3labs/mcp-go/mcp"

	"github.com/palisade-dev/palisade/pkg/analyze"
	"github.com/palisade-dev/palisade/pkg/audit"
	"github.com/palisade-dev/palisade/pkg/decide"
	"github.com/palisade-dev/palisade/pkg/models"
)

func (s *Server) terraformBinary() string {
	if s.cfg.Terraform.BinaryPath != "" {
		return s.cfg.Terraform.BinaryPath
	}
	return "terraform"
}

func (s *Server) handleTerraformPlan(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	workingDir, err := req.RequireString("working_dir")
	if err != nil {
		return toolError("missing required parameter: working_dir. Provide the path to your Terraform directory."), nil
	}

	if info, statErr := os.Stat(workingDir); statErr != nil || !info.IsDir() {
		return toolError(fmt.Sprintf("working_dir %q is not a valid directory. Check the path and try again.", workingDir)), nil
	}

	// Build terraform plan command
	args := []string{"plan", "-out=tfplan", "-input=false"}

	if vars := req.GetArguments()["vars"]; vars != nil {
		if varMap, ok := vars.(map[string]any); ok {
			for k, v := range varMap {
				args = append(args, fmt.Sprintf("-var=%s=%v", k, v))
			}
		}
	}

	for _, t := range req.GetStringSlice("targets", nil) {
		args = append(args, fmt.Sprintf("-target=%s", t))
	}
	for _, vf := range req.GetStringSlice("var_files", nil) {
		args = append(args, fmt.Sprintf("-var-file=%s", vf))
	}

	// Create operation
	op := models.NewOperation(workingDir, "default")

	// Run terraform plan
	if err := op.TransitionTo(models.OperationStatusPlanning); err != nil {
		return toolError(fmt.Sprintf("internal error: %v", err)), nil
	}

	cmd := exec.Command(s.terraformBinary(), args...)
	cmd.Dir = workingDir
	var planStderr bytes.Buffer
	cmd.Stderr = &planStderr

	if err := cmd.Run(); err != nil {
		op.TransitionTo(models.OperationStatusFailed)
		return toolError(fmt.Sprintf("terraform plan failed: %v\n%s\nEnsure Terraform is initialized in %s.", err, planStderr.String(), workingDir)), nil
	}

	// Convert plan to JSON
	showCmd := exec.Command(s.terraformBinary(), "show", "-json", "tfplan")
	showCmd.Dir = workingDir
	planJSON, err := showCmd.Output()
	if err != nil {
		op.TransitionTo(models.OperationStatusFailed)
		return toolError(fmt.Sprintf("terraform show failed: %v. The plan file may be corrupted.", err)), nil
	}

	// Compute plan hash
	hash := sha256.Sum256(planJSON)
	op.PlanHash = fmt.Sprintf("%x", hash[:])

	if err := op.TransitionTo(models.OperationStatusPendingAnalysis); err != nil {
		return toolError(fmt.Sprintf("internal error: %v", err)), nil
	}
	if err := op.TransitionTo(models.OperationStatusAnalyzing); err != nil {
		return toolError(fmt.Sprintf("internal error: %v", err)), nil
	}

	// Analyze blast radius
	plan, err := analyze.ParsePlanJSONBytes(planJSON)
	if err != nil {
		op.TransitionTo(models.OperationStatusFailed)
		return toolError(fmt.Sprintf("failed to parse plan: %v", err)), nil
	}

	weights := s.cfg.BlastRadius.ResourceWeights
	if weights == nil {
		weights = make(map[string]float64)
	}
	blastReport := analyze.ComputeBlastRadius(plan, weights)
	op.BlastRadius = blastReport

	// Evaluate policies
	policyResults, err := s.policyEngine.Evaluate(planJSON, nil)
	if err != nil {
		op.TransitionTo(models.OperationStatusFailed)
		return toolError(fmt.Sprintf("policy evaluation failed: %v", err)), nil
	}
	op.PolicyResults = policyResults

	if err := op.TransitionTo(models.OperationStatusPendingDecision); err != nil {
		return toolError(fmt.Sprintf("internal error: %v", err)), nil
	}

	// Make decision
	decision := decide.Evaluate(blastReport, policyResults, &s.cfg.BlastRadius, op.Workspace, &s.cfg.Approval)
	op.Decision = string(decision.Decision)

	// Transition based on decision
	switch decision.Decision {
	case decide.Allow:
		op.TransitionTo(models.OperationStatusApproved)
	case decide.Block:
		op.TransitionTo(models.OperationStatusDenied)
	case decide.Review:
		op.TransitionTo(models.OperationStatusPendingApproval)
	}

	// Persist operation and plan
	if s.store != nil {
		s.store.SaveOperation(op)
		s.store.SavePlanJSON(op.ID, planJSON)
	}

	// Log audit entry
	if s.logger != nil {
		entry := &models.AuditEntry{
			EventType:   models.EventTypePlanCompleted,
			OperationID: op.ID,
			Terraform:   &models.TerraformInfo{Dir: workingDir, Workspace: op.Workspace, PlanHash: op.PlanHash},
			Analysis:    &models.AnalysisInfo{BlastRadius: blastReport},
			Policy:      &models.PolicyInfo{Results: policyResults},
			Decision:    &models.DecisionInfo{Decision: op.Decision, Reason: strings.Join(decision.Reasons, "; ")},
		}
		s.logger.Log(entry)
	}

	expiresAt := ""
	if decision.ApprovalRequired {
		expiresAt = time.Now().Add(s.cfg.Approval.TokenTTL.Duration).Format(time.RFC3339)
	}

	result := map[string]any{
		"operation_id":      op.ID,
		"plan_hash":         op.PlanHash,
		"blast_radius":      blastReport,
		"policy_results":    policyResults,
		"decision":          op.Decision,
		"approval_required": decision.ApprovalRequired,
		"expires_at":        expiresAt,
	}

	return toolJSON(result)
}

func (s *Server) handleTerraformApply(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	opID, err := req.RequireString("operation_id")
	if err != nil {
		return toolError("missing required parameter: operation_id. Provide the operation ID from a previous terraform_plan call."), nil
	}

	if s.store == nil {
		return toolError("audit store not configured. Cannot load operations."), nil
	}

	// Load operation
	op, err := s.store.LoadOperation(opID)
	if err != nil {
		return toolError(fmt.Sprintf("operation %q not found: %v. Run terraform_plan first.", opID, err)), nil
	}

	// Check operation is approved
	if op.Status != models.OperationStatusApproved {
		return toolError(fmt.Sprintf("operation %q is in status %q, not approved. Use approve_operation first if approval is pending.", opID, op.Status)), nil
	}

	// Snapshot state before apply if configured
	if s.cfg.Terraform.StateSnapshot {
		stateCmd := exec.Command(s.terraformBinary(), "state", "pull")
		stateCmd.Dir = op.TerraformDir
		stateData, err := stateCmd.Output()
		if err == nil && len(stateData) > 0 {
			s.store.SaveStateSnapshot(opID, stateData)
			op.StateSnapshot = opID + ".tfstate"
		}
	}

	// Transition to applying
	if err := op.TransitionTo(models.OperationStatusApplying); err != nil {
		return toolError(fmt.Sprintf("cannot apply: %v", err)), nil
	}
	s.store.SaveOperation(op)

	// Run terraform apply
	start := time.Now()
	applyCmd := exec.Command(s.terraformBinary(), "apply", "-input=false", "-auto-approve", "tfplan")
	applyCmd.Dir = op.TerraformDir
	var applyOut, applyErr bytes.Buffer
	applyCmd.Stdout = &applyOut
	applyCmd.Stderr = &applyErr

	outcome := &models.ApplyOutcome{}
	if err := applyCmd.Run(); err != nil {
		outcome.Status = models.ApplyStatusFailed
		outcome.Errors = []string{err.Error(), applyErr.String()}
		outcome.DurationMs = time.Since(start).Milliseconds()
		op.Outcome = outcome
		op.TransitionTo(models.OperationStatusFailed)
		s.store.SaveOperation(op)
		s.store.SaveOutcome(opID, outcome)

		if s.logger != nil {
			entry := &models.AuditEntry{
				EventType:   models.EventTypeApplyCompleted,
				OperationID: op.ID,
				Outcome:     &models.OutcomeInfo{Status: string(outcome.Status)},
			}
			s.logger.Log(entry)
		}

		return toolError(fmt.Sprintf("terraform apply failed: %v\n%s", err, applyErr.String())), nil
	}

	outcome.Status = models.ApplyStatusSuccess
	outcome.DurationMs = time.Since(start).Milliseconds()
	parseApplyOutput(applyOut.String(), outcome)

	op.Outcome = outcome
	op.TransitionTo(models.OperationStatusCompleted)
	s.store.SaveOperation(op)
	s.store.SaveOutcome(opID, outcome)

	if s.logger != nil {
		entry := &models.AuditEntry{
			EventType:   models.EventTypeApplyCompleted,
			OperationID: op.ID,
			Outcome: &models.OutcomeInfo{
				Status:    string(outcome.Status),
				Added:     outcome.Added,
				Changed:   outcome.Changed,
				Destroyed: outcome.Destroyed,
			},
		}
		s.logger.Log(entry)
	}

	result := map[string]any{
		"operation_id":   opID,
		"status":         outcome.Status,
		"added":          outcome.Added,
		"changed":        outcome.Changed,
		"destroyed":      outcome.Destroyed,
		"duration_ms":    outcome.DurationMs,
		"state_snapshot": op.StateSnapshot,
	}

	return toolJSON(result)
}

func (s *Server) handleBlastRadius(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	path, err := req.RequireString("plan_json_path")
	if err != nil {
		return toolError("missing required parameter: plan_json_path. Provide the path to a Terraform plan JSON file."), nil
	}

	plan, err := analyze.ParsePlanJSON(path)
	if err != nil {
		return toolError(fmt.Sprintf("failed to parse plan at %q: %v. Ensure the file is a valid terraform show -json output.", path, err)), nil
	}

	weights := s.cfg.BlastRadius.ResourceWeights
	if weights == nil {
		weights = make(map[string]float64)
	}
	report := analyze.ComputeBlastRadius(plan, weights)

	return toolJSON(report)
}

func (s *Server) handleCheckPolicy(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	path, err := req.RequireString("plan_json_path")
	if err != nil {
		return toolError("missing required parameter: plan_json_path. Provide the path to a Terraform plan JSON file."), nil
	}

	planJSON, err := os.ReadFile(path)
	if err != nil {
		return toolError(fmt.Sprintf("failed to read plan at %q: %v. Check that the file exists.", path, err)), nil
	}

	results, err := s.policyEngine.Evaluate(planJSON, nil)
	if err != nil {
		return toolError(fmt.Sprintf("policy evaluation failed: %v", err)), nil
	}

	// Apply filter if specified
	filter := req.GetStringSlice("policy_filter", nil)
	if len(filter) > 0 {
		filterSet := make(map[string]bool, len(filter))
		for _, f := range filter {
			filterSet[f] = true
		}
		var filtered []models.PolicyReport
		for _, r := range results {
			if filterSet[r.Name] {
				filtered = append(filtered, r)
			}
		}
		results = filtered
	}

	return toolJSON(map[string]any{
		"policy_results": results,
		"bundle_hash":    s.policyEngine.BundleHash(),
	})
}

func (s *Server) handleStateList(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	workingDir, err := req.RequireString("working_dir")
	if err != nil {
		return toolError("missing required parameter: working_dir. Provide the path to your Terraform directory."), nil
	}

	if info, statErr := os.Stat(workingDir); statErr != nil || !info.IsDir() {
		return toolError(fmt.Sprintf("working_dir %q is not a valid directory. Check the path and try again.", workingDir)), nil
	}

	cmd := exec.Command(s.terraformBinary(), "state", "list")
	cmd.Dir = workingDir
	out, err := cmd.Output()
	if err != nil {
		return toolError(fmt.Sprintf("terraform state list failed: %v. Ensure Terraform is initialized in %s.", err, workingDir)), nil
	}

	var resources []string
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			resources = append(resources, line)
		}
	}

	return toolJSON(map[string]any{
		"resources": resources,
	})
}

func (s *Server) handleApproveOperation(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	opID, err := req.RequireString("operation_id")
	if err != nil {
		return toolError("missing required parameter: operation_id. Provide the operation ID to approve."), nil
	}

	if s.store == nil {
		return toolError("audit store not configured. Cannot load operations."), nil
	}

	op, err := s.store.LoadOperation(opID)
	if err != nil {
		return toolError(fmt.Sprintf("operation %q not found: %v. Run terraform_plan first.", opID, err)), nil
	}

	if op.Status != models.OperationStatusPendingApproval {
		return toolError(fmt.Sprintf("operation %q is in status %q, not pending_approval. Only pending_approval operations can be approved.", opID, op.Status)), nil
	}

	approver := req.GetString("approver", "mcp-client")
	ttl := s.cfg.Approval.TokenTTL.Duration
	if ttl == 0 {
		ttl = 1 * time.Hour
	}

	signingKey := []byte("palisade-signing-key")
	token, err := audit.GenerateToken(op, approver, ttl, signingKey)
	if err != nil {
		return toolError(fmt.Sprintf("failed to generate approval token: %v", err)), nil
	}
	token.PolicyBundleHash = s.policyEngine.BundleHash()

	op.ApprovalToken = token
	if err := op.TransitionTo(models.OperationStatusApproved); err != nil {
		return toolError(fmt.Sprintf("cannot approve: %v", err)), nil
	}

	s.store.SaveOperation(op)
	s.store.SaveApproval(opID, token)

	if s.logger != nil {
		entry := &models.AuditEntry{
			EventType:   models.EventTypeApprovalGranted,
			OperationID: op.ID,
			Approval:    &models.ApprovalInfo{TokenID: token.TokenID, Approver: approver},
		}
		s.logger.Log(entry)
	}

	return toolJSON(map[string]any{
		"approved":     true,
		"operation_id": opID,
		"token_id":     token.TokenID,
		"approver":     approver,
		"expires_at":   token.ExpiresAt.Format(time.RFC3339),
	})
}

// toolError returns an MCP error result with actionable message.
func toolError(msg string) *mcp.CallToolResult {
	return mcp.NewToolResultError(msg)
}

// toolJSON marshals data into a JSON text result.
func toolJSON(data any) (*mcp.CallToolResult, error) {
	b, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return toolError(fmt.Sprintf("failed to marshal response: %v", err)), nil
	}
	return mcp.NewToolResultText(string(b)), nil
}

// parseApplyOutput extracts resource counts from terraform apply output.
func parseApplyOutput(output string, outcome *models.ApplyOutcome) {
	// Terraform outputs a line like: "Apply complete! Resources: 1 added, 2 changed, 3 destroyed."
	for _, line := range strings.Split(output, "\n") {
		if strings.Contains(line, "Apply complete!") {
			fmt.Sscanf(line, "Apply complete! Resources: %d added, %d changed, %d destroyed.",
				&outcome.Added, &outcome.Changed, &outcome.Destroyed)
			return
		}
	}
}

```

File: /Users/safoineelkhabich/work/palisade/internal/config/validate.go
```go
package config

import (
	"fmt"
	"strings"
)

// Validate checks the config for invalid values.
func Validate(cfg *Config) error {
	var errs []string

	// Server port range
	if cfg.Server.Port < 1 || cfg.Server.Port > 65535 {
		errs = append(errs, fmt.Sprintf("server.port must be between 1 and 65535, got %d", cfg.Server.Port))
	}

	// Server host must not be empty
	if cfg.Server.Host == "" {
		errs = append(errs, "server.host must not be empty")
	}

	// Terraform plan_output_format enum
	switch cfg.Terraform.PlanOutputFormat {
	case "json", "text", "binary":
		// valid
	default:
		errs = append(errs, fmt.Sprintf("terraform.plan_output_format must be one of [json, text, binary], got %q", cfg.Terraform.PlanOutputFormat))
	}

	// Audit format enum
	switch cfg.Audit.Format {
	case "jsonl", "json", "csv":
		// valid
	default:
		errs = append(errs, fmt.Sprintf("audit.format must be one of [jsonl, json, csv], got %q", cfg.Audit.Format))
	}

	// Audit path must not be empty
	if cfg.Audit.Path == "" {
		errs = append(errs, "audit.path must not be empty")
	}

	// Audit max_size_mb must be positive
	if cfg.Audit.MaxSizeMB < 1 {
		errs = append(errs, fmt.Sprintf("audit.max_size_mb must be positive, got %d", cfg.Audit.MaxSizeMB))
	}

	// BlastRadius thresholds must be ordered
	if cfg.BlastRadius.AutoApproveBelow > cfg.BlastRadius.RequireReviewAbove {
		errs = append(errs, "blast_radius.auto_approve_below must be <= require_review_above")
	}
	if cfg.BlastRadius.RequireReviewAbove > cfg.BlastRadius.BlockAbove {
		errs = append(errs, "blast_radius.require_review_above must be <= block_above")
	}

	// Token TTL must be positive
	if cfg.Approval.TokenTTL.Duration <= 0 {
		errs = append(errs, "approval.token_ttl must be a positive duration")
	}

	// Agent hook_mode enum
	switch cfg.Agents.ClaudeCode.HookMode {
	case "pre_and_post", "pre_only", "post_only", "disabled":
		// valid
	default:
		errs = append(errs, fmt.Sprintf("agents.claude_code.hook_mode must be one of [pre_and_post, pre_only, post_only, disabled], got %q", cfg.Agents.ClaudeCode.HookMode))
	}

	// Agent hook_port range
	if cfg.Agents.ClaudeCode.HookPort < 1 || cfg.Agents.ClaudeCode.HookPort > 65535 {
		errs = append(errs, fmt.Sprintf("agents.claude_code.hook_port must be between 1 and 65535, got %d", cfg.Agents.ClaudeCode.HookPort))
	}

	if len(errs) > 0 {
		return fmt.Errorf("config validation failed:\n  - %s", strings.Join(errs, "\n  - "))
	}

	return nil
}

```

File: /Users/safoineelkhabich/work/palisade/pkg/models/approval.go
```go
package models

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"
)

type ApprovalToken struct {
	TokenID              string    `json:"token_id"`
	OperationID          string    `json:"operation_id"`
	PlanHash             string    `json:"plan_hash"`
	Workspace            string    `json:"workspace"`
	Environment          string    `json:"environment"`
	PolicyBundleHash     string    `json:"policy_bundle_hash"`
	PolicyResultsSummary string    `json:"policy_results_summary"`
	BlastRadiusScore     float64   `json:"blast_radius_score"`
	Approver             string    `json:"approver"`
	ApprovedAt           time.Time `json:"approved_at"`
	ExpiresAt            time.Time `json:"expires_at"`
	PalisadeVersion      string    `json:"palisade_version"`
	Signature            string    `json:"signature"`
}

func NewApprovalToken(operationID, planHash, workspace, environment string) *ApprovalToken {
	return &ApprovalToken{
		TokenID:     generateID("apt_"),
		OperationID: operationID,
		PlanHash:    planHash,
		Workspace:   workspace,
		Environment: environment,
		ApprovedAt:  time.Now().UTC(),
	}
}

func (t *ApprovalToken) signingPayload() string {
	return fmt.Sprintf("%s|%s|%s|%s|%s|%s|%s|%f|%s|%d|%d|%s",
		t.TokenID,
		t.OperationID,
		t.PlanHash,
		t.Workspace,
		t.Environment,
		t.PolicyBundleHash,
		t.PolicyResultsSummary,
		t.BlastRadiusScore,
		t.Approver,
		t.ApprovedAt.Unix(),
		t.ExpiresAt.Unix(),
		t.PalisadeVersion,
	)
}

func (t *ApprovalToken) Sign(key []byte) {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(t.signingPayload()))
	t.Signature = hex.EncodeToString(mac.Sum(nil))
}

func (t *ApprovalToken) Verify(key []byte) bool {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(t.signingPayload()))
	expected := hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(t.Signature), []byte(expected))
}

```

File: /Users/safoineelkhabich/work/palisade/pkg/models/operation_test.go
```go
package models

import (
	"strings"
	"testing"
)

func TestNewOperation(t *testing.T) {
	op := NewOperation("/tmp/terraform", "default")

	if !strings.HasPrefix(op.ID, "op_") {
		t.Errorf("expected ID prefix 'op_', got %s", op.ID)
	}
	if len(op.ID) != 11 { // "op_" + 8 chars
		t.Errorf("expected ID length 11, got %d (%s)", len(op.ID), op.ID)
	}
	if op.Status != OperationStatusPendingPlan {
		t.Errorf("expected status pending_plan, got %s", op.Status)
	}
	if op.TerraformDir != "/tmp/terraform" {
		t.Errorf("expected terraform_dir /tmp/terraform, got %s", op.TerraformDir)
	}
	if op.Workspace != "default" {
		t.Errorf("expected workspace default, got %s", op.Workspace)
	}
	if op.CreatedAt.IsZero() {
		t.Error("expected non-zero created_at")
	}
}

func TestOperationIDUniqueness(t *testing.T) {
	ids := make(map[string]bool)
	for i := 0; i < 100; i++ {
		op := NewOperation("/tmp", "default")
		if ids[op.ID] {
			t.Fatalf("duplicate ID generated: %s", op.ID)
		}
		ids[op.ID] = true
	}
}

func TestOperationIDFormat(t *testing.T) {
	for i := 0; i < 50; i++ {
		op := NewOperation("/tmp", "default")
		suffix := op.ID[3:]
		for _, c := range suffix {
			if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')) {
				t.Errorf("ID contains non-alphanumeric character: %c in %s", c, op.ID)
			}
		}
	}
}

func TestValidTransitions(t *testing.T) {
	tests := []struct {
		from OperationStatus
		to   OperationStatus
		ok   bool
	}{
		{OperationStatusPendingPlan, OperationStatusPlanning, true},
		{OperationStatusPendingPlan, OperationStatusFailed, true},
		{OperationStatusPendingPlan, OperationStatusCompleted, false},
		{OperationStatusPlanning, OperationStatusPendingAnalysis, true},
		{OperationStatusPlanning, OperationStatusFailed, true},
		{OperationStatusPlanning, OperationStatusApproved, false},
		{OperationStatusPendingAnalysis, OperationStatusAnalyzing, true},
		{OperationStatusAnalyzing, OperationStatusPendingDecision, true},
		{OperationStatusPendingDecision, OperationStatusApproved, true},
		{OperationStatusPendingDecision, OperationStatusDenied, true},
		{OperationStatusPendingDecision, OperationStatusPendingApproval, true},
		{OperationStatusPendingApproval, OperationStatusApproved, true},
		{OperationStatusPendingApproval, OperationStatusDenied, true},
		{OperationStatusApproved, OperationStatusApplying, true},
		{OperationStatusApplying, OperationStatusCompleted, true},
		{OperationStatusApplying, OperationStatusFailed, true},
		{OperationStatusCompleted, OperationStatusPendingPlan, false},
		{OperationStatusDenied, OperationStatusApplying, false},
		{OperationStatusFailed, OperationStatusApplying, false},
	}

	for _, tt := range tests {
		op := &Operation{Status: tt.from}
		got := op.CanTransitionTo(tt.to)
		if got != tt.ok {
			t.Errorf("CanTransitionTo(%s -> %s) = %v, want %v", tt.from, tt.to, got, tt.ok)
		}
	}
}

func TestTransitionToUpdatesTimestamp(t *testing.T) {
	op := NewOperation("/tmp", "default")
	before := op.UpdatedAt

	err := op.TransitionTo(OperationStatusPlanning)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if op.Status != OperationStatusPlanning {
		t.Errorf("expected status planning, got %s", op.Status)
	}
	if !op.UpdatedAt.After(before) && op.UpdatedAt != before {
		t.Error("expected updated_at to be updated")
	}
}

func TestTransitionToInvalid(t *testing.T) {
	op := NewOperation("/tmp", "default")
	err := op.TransitionTo(OperationStatusCompleted)
	if err == nil {
		t.Error("expected error for invalid transition")
	}
	if op.Status != OperationStatusPendingPlan {
		t.Errorf("status should not change on invalid transition, got %s", op.Status)
	}
}

func TestFullLifecycle(t *testing.T) {
	op := NewOperation("/tmp", "default")
	steps := []OperationStatus{
		OperationStatusPlanning,
		OperationStatusPendingAnalysis,
		OperationStatusAnalyzing,
		OperationStatusPendingDecision,
		OperationStatusApproved,
		OperationStatusApplying,
		OperationStatusCompleted,
	}
	for _, s := range steps {
		if err := op.TransitionTo(s); err != nil {
			t.Fatalf("failed to transition to %s: %v", s, err)
		}
	}
}

```

File: /Users/safoineelkhabich/work/palisade/pkg/models/outcome.go
```go
package models

type ApplyStatus string

const (
	ApplyStatusSuccess ApplyStatus = "success"
	ApplyStatusFailed  ApplyStatus = "failed"
	ApplyStatusPartial ApplyStatus = "partial"
)

type ApplyOutcome struct {
	Status     ApplyStatus `json:"status"`
	Added      int         `json:"added"`
	Changed    int         `json:"changed"`
	Destroyed  int         `json:"destroyed"`
	Errors     []string    `json:"errors,omitempty"`
	DurationMs int64       `json:"duration_ms"`
}

```

File: /Users/safoineelkhabich/work/palisade/pkg/execute/executor.go
```go
package execute

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"time"

	"github.com/palisade-dev/palisade/pkg/audit"
	"github.com/palisade-dev/palisade/pkg/models"
)

// Executor orchestrates Terraform plan/apply with saved-plan enforcement and state snapshots.
type Executor struct {
	terraformBin string
	store        *audit.Store
	logger       *audit.Logger
}

// NewExecutor creates an Executor with the given terraform binary path, audit store, and logger.
func NewExecutor(terraformBin string, store *audit.Store, logger *audit.Logger) *Executor {
	return &Executor{
		terraformBin: terraformBin,
		store:        store,
		logger:       logger,
	}
}

// Plan runs terraform plan, saves the plan file and JSON output, and returns the operation.
func (e *Executor) Plan(dir string, vars map[string]string, targets []string, varFiles []string) (*models.Operation, error) {
	op := models.NewOperation(dir, "default")

	if err := op.TransitionTo(models.OperationStatusPlanning); err != nil {
		return nil, fmt.Errorf("transition to planning: %w", err)
	}

	// Ensure the operation directory exists for the plan file.
	opDir := filepath.Join(dir, ".palisade", "operations", op.ID)
	if err := os.MkdirAll(opDir, 0755); err != nil {
		return nil, fmt.Errorf("create operation dir: %w", err)
	}

	planFile := filepath.Join(opDir, "plan.tfplan")

	// Build terraform plan args.
	args := []string{"plan", "-out=" + planFile, "-input=false"}
	for k, v := range vars {
		args = append(args, "-var", k+"="+v)
	}
	for _, t := range targets {
		args = append(args, "-target="+t)
	}
	for _, vf := range varFiles {
		args = append(args, "-var-file="+vf)
	}

	stdout, stderr, exitCode, err := RunTerraform(e.terraformBin, dir, args...)
	if err != nil {
		return nil, fmt.Errorf("run terraform plan: %w", err)
	}
	if exitCode != 0 {
		_ = op.TransitionTo(models.OperationStatusFailed)
		return nil, fmt.Errorf("terraform plan failed (exit %d): %s", exitCode, stderr)
	}
	_ = stdout // plan stdout is informational

	// Convert plan to JSON.
	planJSON, stderrShow, exitCodeShow, err := RunTerraform(e.terraformBin, dir, "show", "-json", planFile)
	if err != nil {
		return nil, fmt.Errorf("run terraform show: %w", err)
	}
	if exitCodeShow != 0 {
		return nil, fmt.Errorf("terraform show failed (exit %d): %s", exitCodeShow, stderrShow)
	}

	// Compute plan hash.
	planHash, err := ComputeFileHash(planFile)
	if err != nil {
		return nil, fmt.Errorf("compute plan hash: %w", err)
	}

	op.PlanFile = planFile
	op.PlanHash = planHash
	op.PlanJSON = planJSON

	if err := op.TransitionTo(models.OperationStatusPendingAnalysis); err != nil {
		return nil, fmt.Errorf("transition to pending_analysis: %w", err)
	}

	if err := e.store.SaveOperation(op); err != nil {
		return nil, fmt.Errorf("save operation: %w", err)
	}

	// Log plan completed.
	entry := &models.AuditEntry{
		EventType:   models.EventTypePlanCompleted,
		OperationID: op.ID,
		Terraform: &models.TerraformInfo{
			Dir:       dir,
			Workspace: op.Workspace,
			PlanHash:  planHash,
		},
	}
	_ = e.logger.Log(entry)

	return op, nil
}

// Apply executes a saved terraform plan after verifying the approval token.
func (e *Executor) Apply(op *models.Operation, token *models.ApprovalToken, signingKey []byte, policyBundleHash string) (*models.ApplyOutcome, error) {
	// Verify approval token.
	if err := audit.VerifyToken(token, op, policyBundleHash, signingKey); err != nil {
		return nil, fmt.Errorf("token verification failed: %w", err)
	}

	// Transition to applying.
	if err := op.TransitionTo(models.OperationStatusApplying); err != nil {
		return nil, fmt.Errorf("transition to applying: %w", err)
	}

	// Snapshot state before apply.
	_, snapshotErr := e.SnapshotState(op.TerraformDir, op.ID)
	if snapshotErr != nil {
		// State snapshot failure is not fatal — some backends may not support state pull.
		// Continue with apply.
	}

	// Run terraform apply with the saved plan.
	start := time.Now()
	stdout, stderr, exitCode, err := RunTerraform(e.terraformBin, op.TerraformDir, "apply", "-input=false", op.PlanFile)
	duration := time.Since(start)

	if err != nil {
		_ = op.TransitionTo(models.OperationStatusFailed)
		return nil, fmt.Errorf("run terraform apply: %w", err)
	}

	outcome := &models.ApplyOutcome{
		DurationMs: duration.Milliseconds(),
	}

	if exitCode != 0 {
		outcome.Status = models.ApplyStatusFailed
		outcome.Errors = []string{stderr}
		_ = op.TransitionTo(models.OperationStatusFailed)
	} else {
		outcome.Status = models.ApplyStatusSuccess
		outcome.Added, outcome.Changed, outcome.Destroyed = parseApplyOutput(stdout)
		_ = op.TransitionTo(models.OperationStatusCompleted)
	}

	op.Outcome = outcome
	_ = e.store.SaveOperation(op)
	_ = e.store.SaveOutcome(op.ID, outcome)

	// Log apply completed.
	entry := &models.AuditEntry{
		EventType:   models.EventTypeApplyCompleted,
		OperationID: op.ID,
		Outcome: &models.OutcomeInfo{
			Status:    string(outcome.Status),
			Added:     outcome.Added,
			Changed:   outcome.Changed,
			Destroyed: outcome.Destroyed,
		},
	}
	_ = e.logger.Log(entry)

	return outcome, nil
}

// SnapshotState pulls the current terraform state and saves it as a snapshot.
func (e *Executor) SnapshotState(dir string, opID string) (string, error) {
	stdout, stderr, exitCode, err := RunTerraform(e.terraformBin, dir, "state", "pull")
	if err != nil {
		return "", fmt.Errorf("run terraform state pull: %w", err)
	}
	if exitCode != 0 {
		return "", fmt.Errorf("terraform state pull failed (exit %d): %s", exitCode, stderr)
	}

	if err := e.store.SaveStateSnapshot(opID, []byte(stdout)); err != nil {
		return "", fmt.Errorf("save state snapshot: %w", err)
	}

	snapshotPath := filepath.Join(dir, ".palisade", "snapshots", opID+".tfstate")
	return snapshotPath, nil
}

// Rollback restores state from a previously saved snapshot.
func (e *Executor) Rollback(opID string) error {
	op, err := e.store.LoadOperation(opID)
	if err != nil {
		return fmt.Errorf("load operation: %w", err)
	}

	snapshotPath := filepath.Join(op.TerraformDir, ".palisade", "snapshots", opID+".tfstate")
	data, err := os.ReadFile(snapshotPath)
	if err != nil {
		return fmt.Errorf("read snapshot: %w", err)
	}

	// Write state to a temp file for state push.
	tmpFile := filepath.Join(os.TempDir(), "palisade-rollback-"+opID+".tfstate")
	if err := os.WriteFile(tmpFile, data, 0600); err != nil {
		return fmt.Errorf("write temp state file: %w", err)
	}
	defer os.Remove(tmpFile)

	_, stderr, exitCode, err := RunTerraform(e.terraformBin, op.TerraformDir, "state", "push", tmpFile)
	if err != nil {
		return fmt.Errorf("run terraform state push: %w", err)
	}
	if exitCode != 0 {
		return fmt.Errorf("terraform state push failed (exit %d): %s", exitCode, stderr)
	}

	// Log rollback.
	entry := &models.AuditEntry{
		EventType:   "rollback_executed",
		OperationID: opID,
	}
	_ = e.logger.Log(entry)

	return nil
}

var applyOutputRe = regexp.MustCompile(`(\d+) added, (\d+) changed, (\d+) destroyed`)

// parseApplyOutput extracts add/change/destroy counts from terraform apply output.
func parseApplyOutput(output string) (added, changed, destroyed int) {
	matches := applyOutputRe.FindStringSubmatch(output)
	if len(matches) == 4 {
		added, _ = strconv.Atoi(matches[1])
		changed, _ = strconv.Atoi(matches[2])
		destroyed, _ = strconv.Atoi(matches[3])
	}
	return
}

```

File: /Users/safoineelkhabich/work/palisade/pkg/models/policy.go
```go
package models

type PolicySource string

const (
	PolicySourceBuiltin PolicySource = "builtin"
	PolicySourceCustom  PolicySource = "custom"
)

type PolicyResult string

const (
	PolicyResultPass             PolicyResult = "pass"
	PolicyResultWarn             PolicyResult = "warn"
	PolicyResultApprovalRequired PolicyResult = "approval_required"
	PolicyResultFail             PolicyResult = "fail"
)

type PolicyReport struct {
	Name              string       `json:"name"`
	Source            PolicySource `json:"source"`
	Result            PolicyResult `json:"result"`
	Messages          []string     `json:"messages,omitempty"`
	AffectedResources []string     `json:"affected_resources,omitempty"`
}

```

File: /Users/safoineelkhabich/work/palisade/pkg/execute/execute_test.go
```go
package execute

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/palisade-dev/palisade/pkg/audit"
	"github.com/palisade-dev/palisade/pkg/models"
)

func TestStripDangerousFlags(t *testing.T) {
	tests := []struct {
		name     string
		input    []string
		expected []string
	}{
		{
			name:     "removes --auto-approve",
			input:    []string{"apply", "--auto-approve", "-input=false"},
			expected: []string{"apply", "-input=false"},
		},
		{
			name:     "removes -auto-approve",
			input:    []string{"apply", "-auto-approve"},
			expected: []string{"apply"},
		},
		{
			name:     "removes --force",
			input:    []string{"taint", "--force", "aws_instance.foo"},
			expected: []string{"taint", "aws_instance.foo"},
		},
		{
			name:     "removes multiple dangerous flags",
			input:    []string{"apply", "--auto-approve", "--force", "-input=false"},
			expected: []string{"apply", "-input=false"},
		},
		{
			name:     "keeps safe flags unchanged",
			input:    []string{"plan", "-out=plan.tfplan", "-input=false"},
			expected: []string{"plan", "-out=plan.tfplan", "-input=false"},
		},
		{
			name:     "empty args",
			input:    []string{},
			expected: []string{},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := stripDangerousFlags(tc.input)
			if len(result) != len(tc.expected) {
				t.Fatalf("expected %d args, got %d: %v", len(tc.expected), len(result), result)
			}
			for i, v := range result {
				if v != tc.expected[i] {
					t.Errorf("arg[%d]: expected %q, got %q", i, tc.expected[i], v)
				}
			}
		})
	}
}

func TestComputeFileHash(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "test.txt")

	content := []byte("hello palisade")
	if err := os.WriteFile(path, content, 0644); err != nil {
		t.Fatal(err)
	}

	hash1, err := ComputeFileHash(path)
	if err != nil {
		t.Fatal(err)
	}

	if len(hash1) != 64 {
		t.Fatalf("expected 64 char hex hash, got %d chars: %s", len(hash1), hash1)
	}

	// Same content should produce the same hash.
	hash2, err := ComputeFileHash(path)
	if err != nil {
		t.Fatal(err)
	}
	if hash1 != hash2 {
		t.Errorf("expected identical hashes, got %s and %s", hash1, hash2)
	}

	// Different content should produce a different hash.
	path2 := filepath.Join(tmpDir, "test2.txt")
	if err := os.WriteFile(path2, []byte("different content"), 0644); err != nil {
		t.Fatal(err)
	}
	hash3, err := ComputeFileHash(path2)
	if err != nil {
		t.Fatal(err)
	}
	if hash1 == hash3 {
		t.Error("expected different hashes for different content")
	}
}

func TestComputeFileHash_NotFound(t *testing.T) {
	_, err := ComputeFileHash("/nonexistent/file.txt")
	if err == nil {
		t.Error("expected error for nonexistent file")
	}
}

func TestNewExecutor(t *testing.T) {
	tmpDir := t.TempDir()

	store, err := audit.NewStore(tmpDir)
	if err != nil {
		t.Fatal(err)
	}

	logPath := filepath.Join(tmpDir, "audit.jsonl")
	logger, err := audit.NewLogger(logPath)
	if err != nil {
		t.Fatal(err)
	}

	exec := NewExecutor("/usr/local/bin/terraform", store, logger)
	if exec == nil {
		t.Fatal("expected non-nil executor")
	}
	if exec.terraformBin != "/usr/local/bin/terraform" {
		t.Errorf("expected terraform bin path, got %s", exec.terraformBin)
	}
	if exec.store != store {
		t.Error("expected store to be set")
	}
	if exec.logger != logger {
		t.Error("expected logger to be set")
	}
}

func TestApplyRejectsWithoutValidToken(t *testing.T) {
	tmpDir := t.TempDir()

	store, err := audit.NewStore(tmpDir)
	if err != nil {
		t.Fatal(err)
	}

	logPath := filepath.Join(tmpDir, "audit.jsonl")
	logger, err := audit.NewLogger(logPath)
	if err != nil {
		t.Fatal(err)
	}

	executor := NewExecutor("terraform", store, logger)

	op := models.NewOperation(tmpDir, "default")
	op.PlanHash = "abc123"
	op.Status = models.OperationStatusApproved

	// Create a token with mismatched plan hash.
	token := models.NewApprovalToken(op.ID, "wrong_hash", "default", "")
	token.ExpiresAt = time.Now().Add(1 * time.Hour)
	token.Sign([]byte("test-key"))

	_, err = executor.Apply(op, token, []byte("test-key"), "")
	if err == nil {
		t.Fatal("expected error for invalid token")
	}

	// Should fail with plan hash mismatch.
	expectedMsg := "token verification failed"
	if len(err.Error()) < len(expectedMsg) {
		t.Fatalf("unexpected error: %v", err)
	}
	if err.Error()[:len(expectedMsg)] != expectedMsg {
		t.Errorf("expected error starting with %q, got %q", expectedMsg, err.Error())
	}
}

func TestApplyRejectsExpiredToken(t *testing.T) {
	tmpDir := t.TempDir()

	store, err := audit.NewStore(tmpDir)
	if err != nil {
		t.Fatal(err)
	}

	logPath := filepath.Join(tmpDir, "audit.jsonl")
	logger, err := audit.NewLogger(logPath)
	if err != nil {
		t.Fatal(err)
	}

	executor := NewExecutor("terraform", store, logger)

	op := models.NewOperation(tmpDir, "default")
	op.PlanHash = "abc123"
	op.Status = models.OperationStatusApproved

	// Create an expired token.
	token := models.NewApprovalToken(op.ID, "abc123", "default", "")
	token.ExpiresAt = time.Now().Add(-1 * time.Hour) // expired
	token.Sign([]byte("test-key"))

	_, err = executor.Apply(op, token, []byte("test-key"), "")
	if err == nil {
		t.Fatal("expected error for expired token")
	}
}

func TestSnapshotPathGeneration(t *testing.T) {
	tmpDir := t.TempDir()
	opID := "op_testsnap"

	expectedPath := filepath.Join(tmpDir, ".palisade", "snapshots", opID+".tfstate")

	// Manually construct the expected path to validate the pattern.
	dir := filepath.Join(tmpDir, ".palisade", "snapshots")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}

	actualPath := filepath.Join(tmpDir, ".palisade", "snapshots", opID+".tfstate")
	if actualPath != expectedPath {
		t.Errorf("expected %s, got %s", expectedPath, actualPath)
	}
}

func TestParseApplyOutput(t *testing.T) {
	tests := []struct {
		name              string
		output            string
		wantAdded         int
		wantChanged       int
		wantDestroyed     int
	}{
		{
			name:          "standard output",
			output:        "Apply complete! Resources: 3 added, 1 changed, 2 destroyed.",
			wantAdded:     3,
			wantChanged:   1,
			wantDestroyed: 2,
		},
		{
			name:          "no changes",
			output:        "Apply complete! Resources: 0 added, 0 changed, 0 destroyed.",
			wantAdded:     0,
			wantChanged:   0,
			wantDestroyed: 0,
		},
		{
			name:          "no match",
			output:        "some other output",
			wantAdded:     0,
			wantChanged:   0,
			wantDestroyed: 0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			a, c, d := parseApplyOutput(tc.output)
			if a != tc.wantAdded {
				t.Errorf("added: expected %d, got %d", tc.wantAdded, a)
			}
			if c != tc.wantChanged {
				t.Errorf("changed: expected %d, got %d", tc.wantChanged, c)
			}
			if d != tc.wantDestroyed {
				t.Errorf("destroyed: expected %d, got %d", tc.wantDestroyed, d)
			}
		})
	}
}

```

File: /Users/safoineelkhabich/work/palisade/pkg/mcp/server.go
```go
package mcp

import (
	"fmt"

	"github.com/mark3labs/mcp-go/server"

	"github.com/palisade-dev/palisade/internal/config"
	"github.com/palisade-dev/palisade/pkg/audit"
	"github.com/palisade-dev/palisade/pkg/policy"
)

// Server wraps an MCP server exposing Palisade tools for AI agent integration.
type Server struct {
	mcpServer    *server.MCPServer
	cfg          *config.Config
	policyEngine *policy.Engine
	store        *audit.Store
	logger       *audit.Logger
}

// NewServer creates a new MCP server with all Palisade tools registered.
func NewServer(cfg *config.Config, policyEngine *policy.Engine, store *audit.Store, logger *audit.Logger) *Server {
	s := &Server{
		cfg:          cfg,
		policyEngine: policyEngine,
		store:        store,
		logger:       logger,
	}

	s.mcpServer = server.NewMCPServer(
		"palisade",
		"0.1.0",
		server.WithToolCapabilities(false),
	)

	s.registerTools()
	return s
}

// Start begins serving in the specified mode ("stdio" or "http").
func (s *Server) Start(mode string) error {
	switch mode {
	case "stdio":
		return server.ServeStdio(s.mcpServer)
	case "http":
		addr := fmt.Sprintf("%s:%d", s.cfg.Server.Host, s.cfg.Server.Port)
		httpServer := server.NewStreamableHTTPServer(s.mcpServer)
		return httpServer.Start(addr)
	default:
		return fmt.Errorf("unsupported server mode: %s (use \"stdio\" or \"http\")", mode)
	}
}

// MCPServer returns the underlying mcp-go server for testing.
func (s *Server) MCPServer() *server.MCPServer {
	return s.mcpServer
}

```

File: /Users/safoineelkhabich/work/palisade/internal/config/config_test.go
```go
package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"gopkg.in/yaml.v3"
)

// --- Default config tests ---

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	if cfg.Version != "1" {
		t.Errorf("expected version '1', got %q", cfg.Version)
	}
	if cfg.Server.Port != 9090 {
		t.Errorf("expected port 9090, got %d", cfg.Server.Port)
	}
	if cfg.Server.Host != "127.0.0.1" {
		t.Errorf("expected host '127.0.0.1', got %q", cfg.Server.Host)
	}
	if cfg.Approval.TokenTTL.Duration != 1*time.Hour {
		t.Errorf("expected token_ttl 1h, got %v", cfg.Approval.TokenTTL.Duration)
	}
	if cfg.BlastRadius.AutoApproveBelow != 25 {
		t.Errorf("expected auto_approve_below 25, got %d", cfg.BlastRadius.AutoApproveBelow)
	}
	if cfg.BlastRadius.RequireReviewAbove != 50 {
		t.Errorf("expected require_review_above 50, got %d", cfg.BlastRadius.RequireReviewAbove)
	}
	if cfg.BlastRadius.BlockAbove != 100 {
		t.Errorf("expected block_above 100, got %d", cfg.BlastRadius.BlockAbove)
	}
	if !cfg.Terraform.Enabled {
		t.Error("expected terraform.enabled to be true")
	}
	if !cfg.Terraform.RequirePlanBeforeApply {
		t.Error("expected terraform.require_plan_before_apply to be true")
	}
	if cfg.Terraform.PlanOutputFormat != "json" {
		t.Errorf("expected plan_output_format 'json', got %q", cfg.Terraform.PlanOutputFormat)
	}
	if cfg.Audit.Format != "jsonl" {
		t.Errorf("expected audit format 'jsonl', got %q", cfg.Audit.Format)
	}
	if !cfg.Audit.HashChain {
		t.Error("expected audit.hash_chain to be true")
	}
	if cfg.Audit.MaxSizeMB != 50 {
		t.Errorf("expected audit.max_size_mb 50, got %d", cfg.Audit.MaxSizeMB)
	}
	if cfg.Agents.ClaudeCode.HookMode != "pre_and_post" {
		t.Errorf("expected hook_mode 'pre_and_post', got %q", cfg.Agents.ClaudeCode.HookMode)
	}
	if cfg.Agents.ClaudeCode.HookPort != 9091 {
		t.Errorf("expected hook_port 9091, got %d", cfg.Agents.ClaudeCode.HookPort)
	}
}

func TestDefaultConfigIsValid(t *testing.T) {
	cfg := DefaultConfig()
	if err := Validate(cfg); err != nil {
		t.Fatalf("default config should be valid: %v", err)
	}
}

// --- Duration YAML parsing tests ---

func TestDurationUnmarshalYAML(t *testing.T) {
	tests := []struct {
		input    string
		expected time.Duration
	}{
		{`"1h"`, 1 * time.Hour},
		{`"30m"`, 30 * time.Minute},
		{`"24h"`, 24 * time.Hour},
		{`"1h30m"`, 90 * time.Minute},
		{`"500ms"`, 500 * time.Millisecond},
	}

	for _, tt := range tests {
		var d Duration
		if err := yaml.Unmarshal([]byte(tt.input), &d); err != nil {
			t.Errorf("unmarshal %s: %v", tt.input, err)
			continue
		}
		if d.Duration != tt.expected {
			t.Errorf("unmarshal %s: got %v, want %v", tt.input, d.Duration, tt.expected)
		}
	}
}

func TestDurationUnmarshalYAMLInvalid(t *testing.T) {
	var d Duration
	err := yaml.Unmarshal([]byte(`"not_a_duration"`), &d)
	if err == nil {
		t.Error("expected error for invalid duration, got nil")
	}
}

func TestDurationMarshalYAML(t *testing.T) {
	d := Duration{Duration: 1 * time.Hour}
	data, err := yaml.Marshal(d)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if string(data) != "1h0m0s\n" {
		t.Errorf("expected '1h0m0s\\n', got %q", string(data))
	}
}

// --- YAML round-trip tests ---

func TestYAMLRoundTrip(t *testing.T) {
	cfg := DefaultConfig()
	cfg.BlastRadius.ResourceWeights = map[string]float64{
		"aws_iam_role": 10.0,
		"aws_s3_bucket": 5.0,
	}

	data, err := yaml.Marshal(cfg)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var parsed Config
	if err := yaml.Unmarshal(data, &parsed); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if parsed.Server.Port != cfg.Server.Port {
		t.Errorf("port: got %d, want %d", parsed.Server.Port, cfg.Server.Port)
	}
	if parsed.Approval.TokenTTL.Duration != cfg.Approval.TokenTTL.Duration {
		t.Errorf("token_ttl: got %v, want %v", parsed.Approval.TokenTTL.Duration, cfg.Approval.TokenTTL.Duration)
	}
	if parsed.BlastRadius.ResourceWeights["aws_iam_role"] != 10.0 {
		t.Errorf("resource_weights[aws_iam_role]: got %v, want 10.0", parsed.BlastRadius.ResourceWeights["aws_iam_role"])
	}
}

// --- Load from file tests ---

func TestLoadFromFile(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, ".palisade.yaml")

	content := `
version: "2"
server:
  port: 8080
  host: "0.0.0.0"
approval:
  token_ttl: "2h"
blast_radius:
  auto_approve_below: 10
  require_review_above: 40
  block_above: 80
`
	if err := os.WriteFile(cfgPath, []byte(content), 0644); err != nil {
		t.Fatalf("write config file: %v", err)
	}

	cfg, err := Load(cfgPath)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	// Overridden values
	if cfg.Version != "2" {
		t.Errorf("version: got %q, want '2'", cfg.Version)
	}
	if cfg.Server.Port != 8080 {
		t.Errorf("port: got %d, want 8080", cfg.Server.Port)
	}
	if cfg.Server.Host != "0.0.0.0" {
		t.Errorf("host: got %q, want '0.0.0.0'", cfg.Server.Host)
	}
	if cfg.Approval.TokenTTL.Duration != 2*time.Hour {
		t.Errorf("token_ttl: got %v, want 2h", cfg.Approval.TokenTTL.Duration)
	}
	if cfg.BlastRadius.AutoApproveBelow != 10 {
		t.Errorf("auto_approve_below: got %d, want 10", cfg.BlastRadius.AutoApproveBelow)
	}

	// Defaults preserved for unspecified fields
	if !cfg.Terraform.Enabled {
		t.Error("expected terraform.enabled to remain true (default)")
	}
	if cfg.Audit.Format != "jsonl" {
		t.Errorf("expected audit.format to remain 'jsonl' (default), got %q", cfg.Audit.Format)
	}
}

func TestLoadFileNotFound(t *testing.T) {
	_, err := Load("/nonexistent/path/config.yaml")
	if err == nil {
		t.Error("expected error for missing file, got nil")
	}
}

func TestLoadInvalidYAML(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "bad.yaml")
	// Use a type mismatch: server.port as a nested map instead of int
	content := `
server:
  port:
    nested: "not_an_int"
`
	if err := os.WriteFile(cfgPath, []byte(content), 0644); err != nil {
		t.Fatalf("write: %v", err)
	}

	_, err := Load(cfgPath)
	if err == nil {
		t.Error("expected error for invalid YAML, got nil")
	}
}

// --- Layer merge tests ---

func TestLayerMerge(t *testing.T) {
	dir := t.TempDir()

	// Simulate global config
	globalDir := filepath.Join(dir, ".palisade")
	if err := os.MkdirAll(globalDir, 0755); err != nil {
		t.Fatal(err)
	}
	globalCfg := `
server:
  port: 7070
  host: "192.168.1.1"
audit:
  format: "json"
`
	if err := os.WriteFile(filepath.Join(globalDir, "config.yaml"), []byte(globalCfg), 0644); err != nil {
		t.Fatal(err)
	}

	// Simulate project config that overrides port but not host
	projectDir := t.TempDir()
	projectCfg := `
server:
  port: 8888
`
	if err := os.WriteFile(filepath.Join(projectDir, ".palisade.yaml"), []byte(projectCfg), 0644); err != nil {
		t.Fatal(err)
	}

	// Manually test the merge logic
	cfg := DefaultConfig()

	// Apply global
	if err := mergeFromFile(cfg, filepath.Join(globalDir, "config.yaml")); err != nil {
		t.Fatalf("global merge: %v", err)
	}

	if cfg.Server.Port != 7070 {
		t.Errorf("after global merge, port: got %d, want 7070", cfg.Server.Port)
	}
	if cfg.Server.Host != "192.168.1.1" {
		t.Errorf("after global merge, host: got %q, want '192.168.1.1'", cfg.Server.Host)
	}
	if cfg.Audit.Format != "json" {
		t.Errorf("after global merge, audit.format: got %q, want 'json'", cfg.Audit.Format)
	}

	// Apply project (overrides port, inherits host from global)
	if err := mergeFromFile(cfg, filepath.Join(projectDir, ".palisade.yaml")); err != nil {
		t.Fatalf("project merge: %v", err)
	}

	if cfg.Server.Port != 8888 {
		t.Errorf("after project merge, port: got %d, want 8888", cfg.Server.Port)
	}
	// host should remain from global since project didn't specify it
	// Note: YAML unmarshal into existing struct preserves unset fields
	if cfg.Server.Host != "192.168.1.1" {
		t.Errorf("after project merge, host: got %q, want '192.168.1.1'", cfg.Server.Host)
	}
	// audit.format should remain from global
	if cfg.Audit.Format != "json" {
		t.Errorf("after project merge, audit.format: got %q, want 'json'", cfg.Audit.Format)
	}
	// defaults should still be preserved
	if !cfg.Terraform.Enabled {
		t.Error("expected terraform.enabled default preserved")
	}
}

func TestMergeFromFileMissing(t *testing.T) {
	cfg := DefaultConfig()
	err := mergeFromFile(cfg, "/nonexistent/config.yaml")
	if err != nil {
		t.Errorf("expected nil error for missing file, got: %v", err)
	}
	// Config should be unchanged
	if cfg.Server.Port != 9090 {
		t.Errorf("expected port unchanged at 9090, got %d", cfg.Server.Port)
	}
}

// --- Validation tests ---

func TestValidateInvalidPort(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Server.Port = 0
	if err := Validate(cfg); err == nil {
		t.Error("expected validation error for port 0")
	}

	cfg.Server.Port = 70000
	if err := Validate(cfg); err == nil {
		t.Error("expected validation error for port 70000")
	}
}

func TestValidateInvalidHost(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Server.Host = ""
	if err := Validate(cfg); err == nil {
		t.Error("expected validation error for empty host")
	}
}

func TestValidateInvalidPlanOutputFormat(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Terraform.PlanOutputFormat = "xml"
	if err := Validate(cfg); err == nil {
		t.Error("expected validation error for invalid plan_output_format")
	}
}

func TestValidateInvalidAuditFormat(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Audit.Format = "xml"
	if err := Validate(cfg); err == nil {
		t.Error("expected validation error for invalid audit format")
	}
}

func TestValidateInvalidAuditPath(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Audit.Path = ""
	if err := Validate(cfg); err == nil {
		t.Error("expected validation error for empty audit path")
	}
}

func TestValidateInvalidMaxSizeMB(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Audit.MaxSizeMB = 0
	if err := Validate(cfg); err == nil {
		t.Error("expected validation error for max_size_mb 0")
	}
}

func TestValidateBlastRadiusOrdering(t *testing.T) {
	cfg := DefaultConfig()
	cfg.BlastRadius.AutoApproveBelow = 60
	cfg.BlastRadius.RequireReviewAbove = 50
	if err := Validate(cfg); err == nil {
		t.Error("expected validation error for auto_approve_below > require_review_above")
	}

	cfg = DefaultConfig()
	cfg.BlastRadius.RequireReviewAbove = 120
	cfg.BlastRadius.BlockAbove = 100
	if err := Validate(cfg); err == nil {
		t.Error("expected validation error for require_review_above > block_above")
	}
}

func TestValidateInvalidTokenTTL(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Approval.TokenTTL.Duration = 0
	if err := Validate(cfg); err == nil {
		t.Error("expected validation error for zero token_ttl")
	}

	cfg.Approval.TokenTTL.Duration = -1 * time.Hour
	if err := Validate(cfg); err == nil {
		t.Error("expected validation error for negative token_ttl")
	}
}

func TestValidateInvalidHookMode(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Agents.ClaudeCode.HookMode = "invalid"
	if err := Validate(cfg); err == nil {
		t.Error("expected validation error for invalid hook_mode")
	}
}

func TestValidateInvalidHookPort(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Agents.ClaudeCode.HookPort = 0
	if err := Validate(cfg); err == nil {
		t.Error("expected validation error for hook_port 0")
	}
}

func TestValidateMultipleErrors(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Server.Port = 0
	cfg.Server.Host = ""
	cfg.Audit.Format = "invalid"

	err := Validate(cfg)
	if err == nil {
		t.Fatal("expected validation error, got nil")
	}

	errMsg := err.Error()
	// Should contain all three errors
	for _, expected := range []string{"server.port", "server.host", "audit.format"} {
		if !contains(errMsg, expected) {
			t.Errorf("expected error to mention %q, got: %s", expected, errMsg)
		}
	}
}

func TestValidateValidEnums(t *testing.T) {
	for _, format := range []string{"json", "text", "binary"} {
		cfg := DefaultConfig()
		cfg.Terraform.PlanOutputFormat = format
		if err := Validate(cfg); err != nil {
			t.Errorf("plan_output_format %q should be valid: %v", format, err)
		}
	}

	for _, format := range []string{"jsonl", "json", "csv"} {
		cfg := DefaultConfig()
		cfg.Audit.Format = format
		if err := Validate(cfg); err != nil {
			t.Errorf("audit format %q should be valid: %v", format, err)
		}
	}

	for _, mode := range []string{"pre_and_post", "pre_only", "post_only", "disabled"} {
		cfg := DefaultConfig()
		cfg.Agents.ClaudeCode.HookMode = mode
		if err := Validate(cfg); err != nil {
			t.Errorf("hook_mode %q should be valid: %v", mode, err)
		}
	}
}

// --- Load with validation failure ---

func TestLoadWithValidationFailure(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "bad.yaml")

	content := `
server:
  port: 99999
  host: ""
`
	if err := os.WriteFile(cfgPath, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	_, err := Load(cfgPath)
	if err == nil {
		t.Error("expected validation error from Load, got nil")
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && searchString(s, substr)
}

func searchString(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

```

File: /Users/safoineelkhabich/work/palisade/pkg/intercept/parser.go
```go
package intercept

import (
	"strings"
)

// ParsedCommand represents a parsed shell command.
type ParsedCommand struct {
	Tool        string
	Subcommand  string
	Args        []string
	IsDangerous bool
	Flags       map[string]string
}

var dangerousFlags = map[string]bool{
	"--auto-approve": true,
	"--force":        true,
	"-f":             true,
}

// ParseCommand parses a shell command string into a ParsedCommand.
// It handles quoted arguments and pipes (only parses the first command in a pipeline).
func ParseCommand(cmd string) *ParsedCommand {
	cmd = strings.TrimSpace(cmd)
	if cmd == "" {
		return &ParsedCommand{Flags: map[string]string{}}
	}

	// Take only the first command in a pipeline
	if idx := findPipeIndex(cmd); idx >= 0 {
		cmd = strings.TrimSpace(cmd[:idx])
	}

	tokens := tokenize(cmd)
	if len(tokens) == 0 {
		return &ParsedCommand{Flags: map[string]string{}}
	}

	pc := &ParsedCommand{
		Tool:  tokens[0],
		Flags: map[string]string{},
	}

	rest := tokens[1:]
	argStart := 0

	// Extract subcommand (first non-flag token)
	for i, t := range rest {
		if !strings.HasPrefix(t, "-") {
			pc.Subcommand = t
			argStart = i + 1
			break
		}
	}

	for i := argStart; i < len(rest); i++ {
		t := rest[i]
		if strings.HasPrefix(t, "-") {
			if eqIdx := strings.Index(t, "="); eqIdx >= 0 {
				pc.Flags[t[:eqIdx]] = t[eqIdx+1:]
			} else {
				pc.Flags[t] = ""
			}
			if dangerousFlags[t] || (strings.Contains(t, "=") && dangerousFlags[t[:strings.Index(t, "=")]]) {
				pc.IsDangerous = true
			}
		} else {
			pc.Args = append(pc.Args, t)
		}
	}

	// Also check flags before the subcommand
	for i := 0; i < argStart-1 && i < len(rest); i++ {
		t := rest[i]
		if strings.HasPrefix(t, "-") {
			if eqIdx := strings.Index(t, "="); eqIdx >= 0 {
				pc.Flags[t[:eqIdx]] = t[eqIdx+1:]
			} else {
				pc.Flags[t] = ""
			}
			if dangerousFlags[t] {
				pc.IsDangerous = true
			}
		}
	}

	if pc.Args == nil {
		pc.Args = []string{}
	}

	return pc
}

// findPipeIndex returns the index of the first unquoted pipe character, or -1.
func findPipeIndex(s string) int {
	inSingle := false
	inDouble := false
	for i, ch := range s {
		switch ch {
		case '\'':
			if !inDouble {
				inSingle = !inSingle
			}
		case '"':
			if !inSingle {
				inDouble = !inDouble
			}
		case '|':
			if !inSingle && !inDouble {
				return i
			}
		}
	}
	return -1
}

// tokenize splits a command string into tokens, respecting quoted strings.
func tokenize(s string) []string {
	var tokens []string
	var current strings.Builder
	inSingle := false
	inDouble := false

	for i := 0; i < len(s); i++ {
		ch := s[i]
		switch {
		case ch == '\'' && !inDouble:
			inSingle = !inSingle
		case ch == '"' && !inSingle:
			inDouble = !inDouble
		case ch == ' ' && !inSingle && !inDouble:
			if current.Len() > 0 {
				tokens = append(tokens, current.String())
				current.Reset()
			}
		default:
			current.WriteByte(ch)
		}
	}
	if current.Len() > 0 {
		tokens = append(tokens, current.String())
	}
	return tokens
}

```

File: /Users/safoineelkhabich/work/palisade/internal/config/config.go
```go
package config

import (
	"fmt"
	"time"

	"gopkg.in/yaml.v3"
)

// Duration wraps time.Duration with custom YAML unmarshaling
// to support human-readable strings like "1h", "30m", "24h".
type Duration struct {
	time.Duration
}

func (d *Duration) UnmarshalYAML(value *yaml.Node) error {
	var s string
	if err := value.Decode(&s); err != nil {
		return err
	}
	parsed, err := time.ParseDuration(s)
	if err != nil {
		return fmt.Errorf("invalid duration %q: %w", s, err)
	}
	d.Duration = parsed
	return nil
}

func (d Duration) MarshalYAML() (interface{}, error) {
	return d.Duration.String(), nil
}

// Config is the top-level Palisade configuration matching .palisade.yaml schema.
type Config struct {
	Version     string           `yaml:"version"`
	Terraform   TerraformConfig  `yaml:"terraform"`
	BlastRadius BlastRadiusConfig `yaml:"blast_radius"`
	Policies    PoliciesConfig   `yaml:"policies"`
	Approval    ApprovalConfig   `yaml:"approval"`
	Agents      AgentsConfig     `yaml:"agents"`
	Audit       AuditConfig      `yaml:"audit"`
	Server      ServerConfig     `yaml:"server"`
}

type TerraformConfig struct {
	Enabled                bool     `yaml:"enabled"`
	RequirePlanBeforeApply bool     `yaml:"require_plan_before_apply"`
	StateSnapshot          bool     `yaml:"state_snapshot"`
	PlanOutputFormat       string   `yaml:"plan_output_format"`
	BinaryPath             string   `yaml:"binary_path"`
	WorkingDirs            []string `yaml:"working_dirs"`
}

type BlastRadiusConfig struct {
	AutoApproveBelow   int                `yaml:"auto_approve_below"`
	RequireReviewAbove int                `yaml:"require_review_above"`
	BlockAbove         int                `yaml:"block_above"`
	ResourceWeights    map[string]float64 `yaml:"resource_weights"`
}

type PoliciesConfig struct {
	Builtin              []string `yaml:"builtin"`
	CustomRegoDir        string   `yaml:"custom_rego_dir"`
	ChangeCountThreshold int      `yaml:"change_count_threshold"`
	RequiredTags         []string `yaml:"required_tags"`
}

type ApprovalConfig struct {
	TokenTTL              Duration `yaml:"token_ttl"`
	RequireForWorkspaces  []string `yaml:"require_for_workspaces"`
	AutoApproveWorkspaces []string `yaml:"auto_approve_workspaces"`
}

type ClaudeCodeConfig struct {
	HookMode string `yaml:"hook_mode"`
	HookPort int    `yaml:"hook_port"`
}

type CodexConfig struct {
	GenerateExecPolicy bool `yaml:"generate_exec_policy"`
}

type UniversalConfig struct {
	PathShim bool `yaml:"path_shim"`
}

type AgentsConfig struct {
	ClaudeCode ClaudeCodeConfig `yaml:"claude_code"`
	Codex      CodexConfig      `yaml:"codex"`
	Universal  UniversalConfig  `yaml:"universal"`
}

type AuditConfig struct {
	Format    string `yaml:"format"`
	Path      string `yaml:"path"`
	HashChain bool   `yaml:"hash_chain"`
	MaxSizeMB int    `yaml:"max_size_mb"`
}

type ServerConfig struct {
	Port int    `yaml:"port"`
	Host string `yaml:"host"`
}

```

File: /Users/safoineelkhabich/work/palisade/pkg/analyze/analyze_test.go
```go
package analyze

import (
	"encoding/json"
	"testing"

	"github.com/palisade-dev/palisade/pkg/models"
)

var defaultWeights = map[string]float64{
	"aws_rds_instance":     5.0,
	"aws_vpc":              4.0,
	"aws_iam_role":         3.0,
	"aws_security_group":   3.0,
	"aws_s3_bucket":        2.0,
}

func TestParsePlanJSON(t *testing.T) {
	plan, err := ParsePlanJSON("../../policies/testdata/plan_safe_create/plan.json")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if plan.FormatVersion != "1.2" {
		t.Errorf("format_version = %q, want %q", plan.FormatVersion, "1.2")
	}
	if plan.TerraformVersion != "1.7.0" {
		t.Errorf("terraform_version = %q, want %q", plan.TerraformVersion, "1.7.0")
	}
	if len(plan.ResourceChanges) != 2 {
		t.Fatalf("resource_changes count = %d, want 2", len(plan.ResourceChanges))
	}
	rc := plan.ResourceChanges[0]
	if rc.Address != "aws_s3_bucket.app_data" {
		t.Errorf("address = %q, want %q", rc.Address, "aws_s3_bucket.app_data")
	}
	if rc.Type != "aws_s3_bucket" {
		t.Errorf("type = %q, want %q", rc.Type, "aws_s3_bucket")
	}
	if len(rc.Change.Actions) != 1 || rc.Change.Actions[0] != "create" {
		t.Errorf("actions = %v, want [create]", rc.Change.Actions)
	}
}

func TestParsePlanJSONBytes(t *testing.T) {
	data := `{"format_version":"1.0","terraform_version":"1.5.0","resource_changes":[]}`
	plan, err := ParsePlanJSONBytes([]byte(data))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if plan.FormatVersion != "1.0" {
		t.Errorf("format_version = %q, want %q", plan.FormatVersion, "1.0")
	}
	if len(plan.ResourceChanges) != 0 {
		t.Errorf("resource_changes count = %d, want 0", len(plan.ResourceChanges))
	}
}

func TestParsePlanJSON_FileNotFound(t *testing.T) {
	_, err := ParsePlanJSON("/nonexistent/path.json")
	if err == nil {
		t.Fatal("expected error for nonexistent file")
	}
}

func TestParsePlanJSONBytes_InvalidJSON(t *testing.T) {
	_, err := ParsePlanJSONBytes([]byte("not json"))
	if err == nil {
		t.Fatal("expected error for invalid JSON")
	}
}

func TestComputeBlastRadius_EmptyPlan(t *testing.T) {
	plan := &TerraformPlan{}
	report := ComputeBlastRadius(plan, defaultWeights)
	if report.Score != 0 {
		t.Errorf("score = %f, want 0", report.Score)
	}
	if report.Level != models.RiskLevelLow {
		t.Errorf("level = %q, want %q", report.Level, models.RiskLevelLow)
	}
	if report.TotalResources != 0 {
		t.Errorf("total_resources = %d, want 0", report.TotalResources)
	}
}

func TestComputeBlastRadius_NilPlan(t *testing.T) {
	report := ComputeBlastRadius(nil, defaultWeights)
	if report.Score != 0 {
		t.Errorf("score = %f, want 0", report.Score)
	}
	if report.Level != models.RiskLevelLow {
		t.Errorf("level = %q, want %q", report.Level, models.RiskLevelLow)
	}
}

func TestComputeBlastRadius_SafeCreate(t *testing.T) {
	plan, err := ParsePlanJSON("../../policies/testdata/plan_safe_create/plan.json")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	report := ComputeBlastRadius(plan, defaultWeights)
	if report.Creates != 2 {
		t.Errorf("creates = %d, want 2", report.Creates)
	}
	if report.Deletes != 0 {
		t.Errorf("deletes = %d, want 0", report.Deletes)
	}
	if report.Level != models.RiskLevelLow {
		t.Errorf("level = %q, want LOW", report.Level)
	}
}

func TestComputeBlastRadius_RiskyDelete(t *testing.T) {
	plan, err := ParsePlanJSON("../../policies/testdata/plan_risky_delete/plan.json")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	report := ComputeBlastRadius(plan, defaultWeights)
	if report.Deletes != 1 {
		t.Errorf("deletes = %d, want 1", report.Deletes)
	}
	if report.Creates != 2 {
		t.Errorf("creates = %d, want 2", report.Creates)
	}
	if report.TotalResources != 3 {
		t.Errorf("total_resources = %d, want 3", report.TotalResources)
	}
}

func TestComputeBlastRadius_SingleCreate(t *testing.T) {
	plan := &TerraformPlan{
		ResourceChanges: []ResourceChange{
			{
				Address: "aws_s3_bucket.test",
				Type:    "aws_s3_bucket",
				Change:  Change{Actions: []string{"create"}},
			},
		},
	}
	report := ComputeBlastRadius(plan, defaultWeights)
	// score = min(100, (1.0 * 2.0 * (1+0)) / 10) = 0.2
	if report.Score != 0.2 {
		t.Errorf("score = %f, want 0.2", report.Score)
	}
	if report.Level != models.RiskLevelLow {
		t.Errorf("level = %q, want LOW", report.Level)
	}
	if report.Creates != 1 {
		t.Errorf("creates = %d, want 1", report.Creates)
	}
}

func TestComputeBlastRadius_AllDeletes(t *testing.T) {
	plan := &TerraformPlan{
		ResourceChanges: []ResourceChange{
			{Address: "aws_rds_instance.a", Type: "aws_rds_instance", Change: Change{Actions: []string{"delete"}}},
			{Address: "aws_rds_instance.b", Type: "aws_rds_instance", Change: Change{Actions: []string{"delete"}}},
			{Address: "aws_vpc.main", Type: "aws_vpc", Change: Change{Actions: []string{"delete"}}},
		},
	}
	report := ComputeBlastRadius(plan, defaultWeights)
	// rds_a: 5.0 * 5.0 * (1 + 0.1) = 27.5
	// rds_b: 5.0 * 5.0 * (1 + 0.1) = 27.5
	// vpc:   5.0 * 4.0 * (1 + 0.0) = 20.0
	// total = 75.0 / 10 = 7.5 → wait, that's not right
	// Actually: dependency bonus = 0.1 * (count - 1)
	// rds count = 2, vpc count = 1
	// rds_a: 5.0 * 5.0 * (1 + 0.1*1) = 27.5
	// rds_b: 5.0 * 5.0 * (1 + 0.1*1) = 27.5
	// vpc:   5.0 * 4.0 * (1 + 0.0)   = 20.0
	// total = 75.0 / 10 = 7.5
	expected := 7.5
	if report.Score != expected {
		t.Errorf("score = %f, want %f", report.Score, expected)
	}
	if report.Deletes != 3 {
		t.Errorf("deletes = %d, want 3", report.Deletes)
	}
}

func TestComputeBlastRadius_Replace(t *testing.T) {
	plan := &TerraformPlan{
		ResourceChanges: []ResourceChange{
			{
				Address: "aws_rds_instance.main",
				Type:    "aws_rds_instance",
				Change:  Change{Actions: []string{"delete", "create"}},
			},
		},
	}
	report := ComputeBlastRadius(plan, defaultWeights)
	// replace: 4.0 * 5.0 * (1 + 0) / 10 = 2.0
	if report.Score != 2.0 {
		t.Errorf("score = %f, want 2.0", report.Score)
	}
	if report.Replaces != 1 {
		t.Errorf("replaces = %d, want 1", report.Replaces)
	}
}

func TestComputeBlastRadius_DefaultWeight(t *testing.T) {
	plan := &TerraformPlan{
		ResourceChanges: []ResourceChange{
			{
				Address: "aws_instance.web",
				Type:    "aws_instance",
				Change:  Change{Actions: []string{"create"}},
			},
		},
	}
	report := ComputeBlastRadius(plan, defaultWeights)
	// create=1.0, default weight=1.0, no dep bonus
	// score = 1.0 * 1.0 * 1.0 / 10 = 0.1
	if report.Score != 0.1 {
		t.Errorf("score = %f, want 0.1", report.Score)
	}
}

func TestComputeBlastRadius_ReadNoOp(t *testing.T) {
	plan := &TerraformPlan{
		ResourceChanges: []ResourceChange{
			{Address: "data.aws_ami.latest", Type: "aws_ami", Change: Change{Actions: []string{"read"}}},
			{Address: "aws_s3_bucket.keep", Type: "aws_s3_bucket", Change: Change{Actions: []string{"no-op"}}},
		},
	}
	report := ComputeBlastRadius(plan, defaultWeights)
	if report.Score != 0 {
		t.Errorf("score = %f, want 0", report.Score)
	}
	if report.TotalResources != 0 {
		t.Errorf("total_resources = %d, want 0", report.TotalResources)
	}
}

func TestComputeBlastRadius_ScoreCappedAt100(t *testing.T) {
	var changes []ResourceChange
	for i := 0; i < 50; i++ {
		changes = append(changes, ResourceChange{
			Address: "aws_rds_instance.db",
			Type:    "aws_rds_instance",
			Change:  Change{Actions: []string{"delete"}},
		})
	}
	plan := &TerraformPlan{ResourceChanges: changes}
	report := ComputeBlastRadius(plan, defaultWeights)
	if report.Score != 100 {
		t.Errorf("score = %f, want 100 (capped)", report.Score)
	}
	if report.Level != models.RiskLevelHigh {
		t.Errorf("level = %q, want HIGH", report.Level)
	}
}

func TestClassifyLevel(t *testing.T) {
	tests := []struct {
		score float64
		want  models.RiskLevel
	}{
		{0, models.RiskLevelLow},
		{24, models.RiskLevelLow},
		{24.9, models.RiskLevelLow},
		{25, models.RiskLevelMedium},
		{50, models.RiskLevelMedium},
		{74.9, models.RiskLevelMedium},
		{75, models.RiskLevelHigh},
		{100, models.RiskLevelHigh},
	}
	for _, tt := range tests {
		got := classifyLevel(tt.score)
		if got != tt.want {
			t.Errorf("classifyLevel(%f) = %q, want %q", tt.score, got, tt.want)
		}
	}
}

func TestComputeBlastRadius_SpecExample(t *testing.T) {
	// Verify the scoring algorithm with a multi-resource plan containing
	// different action types, resource weights, and dependency bonuses.
	plan := &TerraformPlan{
		ResourceChanges: []ResourceChange{
			// delete aws_rds_instance: 5.0 * 5.0 * (1+0.1*2) = 30.0
			{Address: "aws_rds_instance.a", Type: "aws_rds_instance", Change: Change{Actions: []string{"delete"}}},
			{Address: "aws_rds_instance.b", Type: "aws_rds_instance", Change: Change{Actions: []string{"delete"}}},
			{Address: "aws_rds_instance.c", Type: "aws_rds_instance", Change: Change{Actions: []string{"delete"}}},
			// update aws_vpc: 2.0 * 4.0 * (1+0.1*1) = 8.8
			{Address: "aws_vpc.a", Type: "aws_vpc", Change: Change{Actions: []string{"update"}}},
			{Address: "aws_vpc.b", Type: "aws_vpc", Change: Change{Actions: []string{"update"}}},
			// create aws_s3_bucket x5: 1.0 * 2.0 * (1+0.1*4) = 2.8
			{Address: "aws_s3_bucket.a", Type: "aws_s3_bucket", Change: Change{Actions: []string{"create"}}},
			{Address: "aws_s3_bucket.b", Type: "aws_s3_bucket", Change: Change{Actions: []string{"create"}}},
			{Address: "aws_s3_bucket.c", Type: "aws_s3_bucket", Change: Change{Actions: []string{"create"}}},
			{Address: "aws_s3_bucket.d", Type: "aws_s3_bucket", Change: Change{Actions: []string{"create"}}},
			{Address: "aws_s3_bucket.e", Type: "aws_s3_bucket", Change: Change{Actions: []string{"create"}}},
			// update aws_security_group x3: 2.0 * 3.0 * (1+0.1*2) = 7.2
			{Address: "aws_security_group.a", Type: "aws_security_group", Change: Change{Actions: []string{"update"}}},
			{Address: "aws_security_group.b", Type: "aws_security_group", Change: Change{Actions: []string{"update"}}},
			{Address: "aws_security_group.c", Type: "aws_security_group", Change: Change{Actions: []string{"update"}}},
		},
	}
	report := ComputeBlastRadius(plan, defaultWeights)

	// rds(3 delete): 5.0*5.0*(1+0.2)=30 each; vpc(2 update): 2.0*4.0*(1+0.1)=8.8 each
	// s3(5 create): 1.0*2.0*(1+0.4)=2.8 each; sg(3 update): 2.0*3.0*(1+0.2)=7.2 each
	expectedRaw := 3*5.0*5.0*(1+0.1*2) + 2*2.0*4.0*(1+0.1*1) + 5*1.0*2.0*(1+0.1*4) + 3*2.0*3.0*(1+0.1*2)
	expectedScore := expectedRaw / 10.0
	if diff := report.Score - expectedScore; diff > 0.001 || diff < -0.001 {
		t.Errorf("score = %f, want %f", report.Score, expectedScore)
	}
	if report.Level != models.RiskLevelLow {
		t.Errorf("level = %q, want LOW for score %f", report.Level, report.Score)
	}
	if report.Deletes != 3 {
		t.Errorf("deletes = %d, want 3", report.Deletes)
	}
	if report.Updates != 5 {
		t.Errorf("updates = %d, want 5", report.Updates)
	}
	if report.Creates != 5 {
		t.Errorf("creates = %d, want 5", report.Creates)
	}
	if report.TotalResources != 13 {
		t.Errorf("total_resources = %d, want 13", report.TotalResources)
	}
}

func TestComputeBlastRadius_ResourceRiskFields(t *testing.T) {
	plan := &TerraformPlan{
		ResourceChanges: []ResourceChange{
			{
				Address: "aws_s3_bucket.test",
				Type:    "aws_s3_bucket",
				Change:  Change{Actions: []string{"delete"}},
			},
		},
	}
	report := ComputeBlastRadius(plan, defaultWeights)
	if len(report.Resources) != 1 {
		t.Fatalf("resources count = %d, want 1", len(report.Resources))
	}
	r := report.Resources[0]
	if r.Address != "aws_s3_bucket.test" {
		t.Errorf("address = %q, want %q", r.Address, "aws_s3_bucket.test")
	}
	if r.Action != "delete" {
		t.Errorf("action = %q, want %q", r.Action, "delete")
	}
	// 5.0 * 2.0 * 1.0 = 10.0
	if r.RiskScore != 10.0 {
		t.Errorf("risk_score = %f, want 10.0", r.RiskScore)
	}
}

func TestPrimaryAction(t *testing.T) {
	tests := []struct {
		actions []string
		want    string
	}{
		{[]string{"create"}, "create"},
		{[]string{"delete"}, "delete"},
		{[]string{"update"}, "update"},
		{[]string{"read"}, "read"},
		{[]string{"no-op"}, "no-op"},
		{[]string{"delete", "create"}, "replace"},
		{[]string{"create", "delete"}, "replace"},
		{nil, "no-op"},
		{[]string{}, "no-op"},
	}
	for _, tt := range tests {
		got := primaryAction(tt.actions)
		if got != tt.want {
			t.Errorf("primaryAction(%v) = %q, want %q", tt.actions, got, tt.want)
		}
	}
}

func TestParsePlanJSON_AllFixtures(t *testing.T) {
	fixtures := []struct {
		name string
		path string
	}{
		{"safe_create", "../../policies/testdata/plan_safe_create/plan.json"},
		{"risky_delete", "../../policies/testdata/plan_risky_delete/plan.json"},
		{"blocked_wildcard", "../../policies/testdata/plan_blocked_wildcard/plan.json"},
	}
	for _, f := range fixtures {
		t.Run(f.name, func(t *testing.T) {
			plan, err := ParsePlanJSON(f.path)
			if err != nil {
				t.Fatalf("failed to parse %s: %v", f.path, err)
			}
			if plan.FormatVersion == "" {
				t.Error("format_version is empty")
			}
			if len(plan.ResourceChanges) == 0 {
				t.Error("no resource_changes found")
			}
			// Verify round-trip: marshal back and compare
			data, err := json.Marshal(plan)
			if err != nil {
				t.Fatalf("failed to marshal: %v", err)
			}
			plan2, err := ParsePlanJSONBytes(data)
			if err != nil {
				t.Fatalf("failed to re-parse: %v", err)
			}
			if len(plan2.ResourceChanges) != len(plan.ResourceChanges) {
				t.Errorf("round-trip resource count mismatch: %d vs %d",
					len(plan2.ResourceChanges), len(plan.ResourceChanges))
			}
		})
	}
}

```

File: /Users/safoineelkhabich/work/palisade/pkg/analyze/plan.go
```go
package analyze

import (
	"encoding/json"
	"fmt"
	"os"
)

type TerraformPlan struct {
	FormatVersion    string           `json:"format_version"`
	TerraformVersion string           `json:"terraform_version"`
	ResourceChanges  []ResourceChange `json:"resource_changes"`
}

type ResourceChange struct {
	Address      string `json:"address"`
	Type         string `json:"type"`
	Name         string `json:"name"`
	ProviderName string `json:"provider_name"`
	Change       Change `json:"change"`
}

type Change struct {
	Actions []string        `json:"actions"`
	Before  json.RawMessage `json:"before"`
	After   json.RawMessage `json:"after"`
}

func ParsePlanJSON(path string) (*TerraformPlan, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading plan file: %w", err)
	}
	return ParsePlanJSONBytes(data)
}

func ParsePlanJSONBytes(data []byte) (*TerraformPlan, error) {
	var plan TerraformPlan
	if err := json.Unmarshal(data, &plan); err != nil {
		return nil, fmt.Errorf("parsing plan JSON: %w", err)
	}
	return &plan, nil
}

```

File: /Users/safoineelkhabich/work/palisade/pkg/audit/audit_test.go
```go
package audit

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/palisade-dev/palisade/pkg/models"
)

var testSigningKey = []byte("test-signing-key-32bytes-long!!!")

func testOperation() *models.Operation {
	op := models.NewOperation("/tmp/terraform", "production")
	op.PlanHash = "abc123def456"
	op.BlastRadius = &models.BlastRadiusReport{
		Score: 42.5,
		Level: models.RiskLevelMedium,
	}
	return op
}

// --- Token Tests ---

func TestGenerateAndVerifyToken(t *testing.T) {
	op := testOperation()
	token, err := GenerateToken(op, "admin@example.com", 1*time.Hour, testSigningKey)
	if err != nil {
		t.Fatalf("GenerateToken: %v", err)
	}

	if token.OperationID != op.ID {
		t.Errorf("operation_id = %q, want %q", token.OperationID, op.ID)
	}
	if token.PlanHash != op.PlanHash {
		t.Errorf("plan_hash = %q, want %q", token.PlanHash, op.PlanHash)
	}
	if token.Workspace != op.Workspace {
		t.Errorf("workspace = %q, want %q", token.Workspace, op.Workspace)
	}
	if token.Approver != "admin@example.com" {
		t.Errorf("approver = %q, want %q", token.Approver, "admin@example.com")
	}
	if token.BlastRadiusScore != 42.5 {
		t.Errorf("blast_radius_score = %f, want 42.5", token.BlastRadiusScore)
	}
	if token.Signature == "" {
		t.Error("signature should not be empty")
	}

	err = VerifyToken(token, op, token.PolicyBundleHash, testSigningKey)
	if err != nil {
		t.Fatalf("VerifyToken round-trip failed: %v", err)
	}
}

func TestVerifyTokenExpired(t *testing.T) {
	op := testOperation()
	token, _ := GenerateToken(op, "admin@example.com", -1*time.Second, testSigningKey)

	err := VerifyToken(token, op, token.PolicyBundleHash, testSigningKey)
	if err != ErrTokenExpired {
		t.Errorf("expected ErrTokenExpired, got %v", err)
	}
}

func TestVerifyTokenPlanHashMismatch(t *testing.T) {
	op := testOperation()
	token, _ := GenerateToken(op, "admin@example.com", 1*time.Hour, testSigningKey)

	op.PlanHash = "different-hash"
	err := VerifyToken(token, op, token.PolicyBundleHash, testSigningKey)
	if err != ErrPlanHashMismatch {
		t.Errorf("expected ErrPlanHashMismatch, got %v", err)
	}
}

func TestVerifyTokenWorkspaceMismatch(t *testing.T) {
	op := testOperation()
	token, _ := GenerateToken(op, "admin@example.com", 1*time.Hour, testSigningKey)

	op.Workspace = "staging"
	err := VerifyToken(token, op, token.PolicyBundleHash, testSigningKey)
	if err != ErrWorkspaceMismatch {
		t.Errorf("expected ErrWorkspaceMismatch, got %v", err)
	}
}

func TestVerifyTokenPolicyBundleMismatch(t *testing.T) {
	op := testOperation()
	token, _ := GenerateToken(op, "admin@example.com", 1*time.Hour, testSigningKey)

	err := VerifyToken(token, op, "different-policy-hash", testSigningKey)
	if err != ErrPolicyBundleMismatch {
		t.Errorf("expected ErrPolicyBundleMismatch, got %v", err)
	}
}

func TestVerifyTokenInvalidSignature(t *testing.T) {
	op := testOperation()
	token, _ := GenerateToken(op, "admin@example.com", 1*time.Hour, testSigningKey)

	wrongKey := []byte("wrong-signing-key-32bytes-long!!")
	err := VerifyToken(token, op, token.PolicyBundleHash, wrongKey)
	if err != ErrInvalidSignature {
		t.Errorf("expected ErrInvalidSignature, got %v", err)
	}
}

// --- Logger Tests ---

func TestLoggerWriteAndRead(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "audit.jsonl")

	logger, err := NewLogger(logPath)
	if err != nil {
		t.Fatalf("NewLogger: %v", err)
	}

	entry1 := &models.AuditEntry{
		EventType:   models.EventTypePlanRequested,
		OperationID: "op_test1",
	}
	entry2 := &models.AuditEntry{
		EventType:   models.EventTypePlanCompleted,
		OperationID: "op_test1",
	}

	if err := logger.Log(entry1); err != nil {
		t.Fatalf("Log entry1: %v", err)
	}
	if err := logger.Log(entry2); err != nil {
		t.Fatalf("Log entry2: %v", err)
	}

	entries, err := logger.Read(time.Time{}, nil)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(entries))
	}
	if entries[0].EventType != models.EventTypePlanRequested {
		t.Errorf("entry[0].EventType = %q, want %q", entries[0].EventType, models.EventTypePlanRequested)
	}
	if entries[1].PrevHash != entries[0].EntryHash {
		t.Errorf("entry[1].PrevHash = %q, want %q (entry[0].EntryHash)", entries[1].PrevHash, entries[0].EntryHash)
	}
}

func TestLoggerReadFilters(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "audit.jsonl")

	logger, err := NewLogger(logPath)
	if err != nil {
		t.Fatalf("NewLogger: %v", err)
	}

	for _, et := range []models.EventType{models.EventTypePlanRequested, models.EventTypePlanCompleted, models.EventTypeApplyRequested} {
		entry := &models.AuditEntry{
			EventType:   et,
			OperationID: "op_test1",
		}
		if err := logger.Log(entry); err != nil {
			t.Fatalf("Log: %v", err)
		}
	}

	entries, err := logger.Read(time.Time{}, []string{string(models.EventTypePlanRequested)})
	if err != nil {
		t.Fatalf("Read with filter: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected 1 filtered entry, got %d", len(entries))
	}
	if entries[0].EventType != models.EventTypePlanRequested {
		t.Errorf("filtered EventType = %q, want %q", entries[0].EventType, models.EventTypePlanRequested)
	}
}

func TestLoggerVerifyValid(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "audit.jsonl")

	logger, err := NewLogger(logPath)
	if err != nil {
		t.Fatalf("NewLogger: %v", err)
	}

	for i := 0; i < 5; i++ {
		entry := &models.AuditEntry{
			EventType:   models.EventTypePlanRequested,
			OperationID: "op_test1",
		}
		if err := logger.Log(entry); err != nil {
			t.Fatalf("Log: %v", err)
		}
	}

	if err := logger.Verify(); err != nil {
		t.Fatalf("Verify valid chain: %v", err)
	}
}

func TestLoggerVerifyTampered(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "audit.jsonl")

	logger, err := NewLogger(logPath)
	if err != nil {
		t.Fatalf("NewLogger: %v", err)
	}

	for i := 0; i < 3; i++ {
		entry := &models.AuditEntry{
			EventType:   models.EventTypePlanRequested,
			OperationID: "op_test1",
		}
		if err := logger.Log(entry); err != nil {
			t.Fatalf("Log: %v", err)
		}
	}

	// Tamper with the second line
	data, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}

	// Find second line and modify its operation_id
	var lines [][]byte
	start := 0
	for i, b := range data {
		if b == '\n' {
			lines = append(lines, data[start:i])
			start = i + 1
		}
	}

	var entry models.AuditEntry
	if err := json.Unmarshal(lines[1], &entry); err != nil {
		t.Fatalf("Unmarshal line 2: %v", err)
	}
	entry.OperationID = "op_tampered"
	tampered, _ := json.Marshal(entry)
	lines[1] = tampered

	var out []byte
	for _, line := range lines {
		out = append(out, line...)
		out = append(out, '\n')
	}
	if err := os.WriteFile(logPath, out, 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	if err := logger.Verify(); err == nil {
		t.Error("expected Verify to fail on tampered log")
	}
}

func TestLoggerResumesFromExistingFile(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "audit.jsonl")

	logger1, err := NewLogger(logPath)
	if err != nil {
		t.Fatalf("NewLogger: %v", err)
	}
	entry := &models.AuditEntry{
		EventType:   models.EventTypePlanRequested,
		OperationID: "op_test1",
	}
	if err := logger1.Log(entry); err != nil {
		t.Fatalf("Log: %v", err)
	}

	// Reopen
	logger2, err := NewLogger(logPath)
	if err != nil {
		t.Fatalf("NewLogger reopen: %v", err)
	}
	entry2 := &models.AuditEntry{
		EventType:   models.EventTypePlanCompleted,
		OperationID: "op_test1",
	}
	if err := logger2.Log(entry2); err != nil {
		t.Fatalf("Log after reopen: %v", err)
	}

	if err := logger2.Verify(); err != nil {
		t.Fatalf("Verify after reopen: %v", err)
	}
}

func TestLoggerConcurrentSafety(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "audit.jsonl")

	logger, err := NewLogger(logPath)
	if err != nil {
		t.Fatalf("NewLogger: %v", err)
	}

	var wg sync.WaitGroup
	errs := make(chan error, 20)

	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			entry := &models.AuditEntry{
				EventType:   models.EventTypePlanRequested,
				OperationID: "op_concurrent",
			}
			if err := logger.Log(entry); err != nil {
				errs <- err
			}
		}()
	}

	wg.Wait()
	close(errs)

	for err := range errs {
		t.Errorf("concurrent Log error: %v", err)
	}

	entries, err := logger.Read(time.Time{}, nil)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if len(entries) != 20 {
		t.Errorf("expected 20 entries, got %d", len(entries))
	}

	if err := logger.Verify(); err != nil {
		t.Errorf("Verify concurrent chain: %v", err)
	}
}

// --- Store Tests ---

func TestStoreOperationCRUD(t *testing.T) {
	dir := t.TempDir()
	store, err := NewStore(dir)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}

	op := testOperation()

	if err := store.SaveOperation(op); err != nil {
		t.Fatalf("SaveOperation: %v", err)
	}

	loaded, err := store.LoadOperation(op.ID)
	if err != nil {
		t.Fatalf("LoadOperation: %v", err)
	}

	if loaded.ID != op.ID {
		t.Errorf("ID = %q, want %q", loaded.ID, op.ID)
	}
	if loaded.Workspace != op.Workspace {
		t.Errorf("Workspace = %q, want %q", loaded.Workspace, op.Workspace)
	}
	if loaded.PlanHash != op.PlanHash {
		t.Errorf("PlanHash = %q, want %q", loaded.PlanHash, op.PlanHash)
	}
}

func TestStorePlanJSON(t *testing.T) {
	dir := t.TempDir()
	store, err := NewStore(dir)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}

	opID := "op_plantest"
	planData := []byte(`{"format_version":"1.0","planned_values":{}}`)

	if err := store.SavePlanJSON(opID, planData); err != nil {
		t.Fatalf("SavePlanJSON: %v", err)
	}

	loaded, err := store.LoadPlanJSON(opID)
	if err != nil {
		t.Fatalf("LoadPlanJSON: %v", err)
	}

	if string(loaded) != string(planData) {
		t.Errorf("plan data mismatch: got %q", string(loaded))
	}
}

func TestStoreApproval(t *testing.T) {
	dir := t.TempDir()
	store, err := NewStore(dir)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}

	op := testOperation()
	token, _ := GenerateToken(op, "admin@example.com", 1*time.Hour, testSigningKey)

	if err := store.SaveApproval(op.ID, token); err != nil {
		t.Fatalf("SaveApproval: %v", err)
	}

	loaded, err := store.LoadApproval(op.ID)
	if err != nil {
		t.Fatalf("LoadApproval: %v", err)
	}

	if loaded.TokenID != token.TokenID {
		t.Errorf("TokenID = %q, want %q", loaded.TokenID, token.TokenID)
	}
	if loaded.Approver != token.Approver {
		t.Errorf("Approver = %q, want %q", loaded.Approver, token.Approver)
	}
}

func TestStoreOutcome(t *testing.T) {
	dir := t.TempDir()
	store, err := NewStore(dir)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}

	opID := "op_outcometest"
	outcome := &models.ApplyOutcome{
		Status:    models.ApplyStatusSuccess,
		Added:     3,
		Changed:   1,
		Destroyed: 0,
	}

	if err := store.SaveOutcome(opID, outcome); err != nil {
		t.Fatalf("SaveOutcome: %v", err)
	}

	// Verify file exists
	path := filepath.Join(dir, ".palisade", "operations", opID, "outcome.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("outcome file not found: %v", err)
	}

	var loaded models.ApplyOutcome
	if err := json.Unmarshal(data, &loaded); err != nil {
		t.Fatalf("unmarshal outcome: %v", err)
	}
	if loaded.Added != 3 {
		t.Errorf("Added = %d, want 3", loaded.Added)
	}
}

func TestStoreStateSnapshot(t *testing.T) {
	dir := t.TempDir()
	store, err := NewStore(dir)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}

	opID := "op_snapshot"
	stateData := []byte(`{"version":4,"serial":1}`)

	if err := store.SaveStateSnapshot(opID, stateData); err != nil {
		t.Fatalf("SaveStateSnapshot: %v", err)
	}

	path := filepath.Join(dir, ".palisade", "snapshots", opID+".tfstate")
	loaded, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("snapshot file not found: %v", err)
	}
	if string(loaded) != string(stateData) {
		t.Errorf("state data mismatch")
	}
}

func TestStoreLoadNonExistent(t *testing.T) {
	dir := t.TempDir()
	store, err := NewStore(dir)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}

	_, err = store.LoadOperation("op_nonexistent")
	if err == nil {
		t.Error("expected error loading non-existent operation")
	}

	_, err = store.LoadPlanJSON("op_nonexistent")
	if err == nil {
		t.Error("expected error loading non-existent plan")
	}

	_, err = store.LoadApproval("op_nonexistent")
	if err == nil {
		t.Error("expected error loading non-existent approval")
	}
}

```

File: /Users/safoineelkhabich/work/palisade/pkg/mcp/tools.go
```go
package mcp

import (
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) registerTools() {
	s.mcpServer.AddTool(terraformPlanTool(), s.handleTerraformPlan)
	s.mcpServer.AddTool(terraformApplyTool(), s.handleTerraformApply)
	s.mcpServer.AddTool(blastRadiusTool(), s.handleBlastRadius)
	s.mcpServer.AddTool(checkPolicyTool(), s.handleCheckPolicy)
	s.mcpServer.AddTool(stateListTool(), s.handleStateList)
	s.mcpServer.AddTool(approveOperationTool(), s.handleApproveOperation)
}

func terraformPlanTool() mcp.Tool {
	return mcp.NewTool("terraform_plan",
		mcp.WithDescription("Run terraform plan, analyze blast radius, evaluate policies, and produce a decision. Returns operation details including whether approval is required."),
		mcp.WithReadOnlyHintAnnotation(true),
		mcp.WithDestructiveHintAnnotation(false),
		mcp.WithString("working_dir",
			mcp.Required(),
			mcp.Description("Path to the Terraform working directory"),
		),
		mcp.WithObject("vars",
			mcp.Description("Terraform input variables as key-value pairs"),
		),
		mcp.WithArray("targets",
			mcp.Description("List of resource addresses to target"),
			mcp.WithStringItems(),
		),
		mcp.WithArray("var_files",
			mcp.Description("List of .tfvars file paths"),
			mcp.WithStringItems(),
		),
	)
}

func terraformApplyTool() mcp.Tool {
	return mcp.NewTool("terraform_apply",
		mcp.WithDescription("Apply a previously planned Terraform operation. Requires a valid approval token. Snapshots state before applying."),
		mcp.WithReadOnlyHintAnnotation(false),
		mcp.WithDestructiveHintAnnotation(true),
		mcp.WithString("operation_id",
			mcp.Required(),
			mcp.Description("The operation ID from a previous terraform_plan call"),
		),
	)
}

func blastRadiusTool() mcp.Tool {
	return mcp.NewTool("blast_radius",
		mcp.WithDescription("Analyze a Terraform plan JSON file and compute the blast radius score, risk level, and per-resource breakdown."),
		mcp.WithReadOnlyHintAnnotation(true),
		mcp.WithDestructiveHintAnnotation(false),
		mcp.WithString("plan_json_path",
			mcp.Required(),
			mcp.Description("Path to the Terraform plan JSON file"),
		),
	)
}

func checkPolicyTool() mcp.Tool {
	return mcp.NewTool("check_policy",
		mcp.WithDescription("Evaluate OPA/Rego policies against a Terraform plan JSON file. Returns pass/fail/warn results per policy."),
		mcp.WithReadOnlyHintAnnotation(true),
		mcp.WithDestructiveHintAnnotation(false),
		mcp.WithString("plan_json_path",
			mcp.Required(),
			mcp.Description("Path to the Terraform plan JSON file"),
		),
		mcp.WithArray("policy_filter",
			mcp.Description("Optional list of policy names to evaluate (evaluates all if empty)"),
			mcp.WithStringItems(),
		),
	)
}

func stateListTool() mcp.Tool {
	return mcp.NewTool("state_list",
		mcp.WithDescription("List all resources currently tracked in Terraform state for the given working directory."),
		mcp.WithReadOnlyHintAnnotation(true),
		mcp.WithDestructiveHintAnnotation(false),
		mcp.WithString("working_dir",
			mcp.Required(),
			mcp.Description("Path to the Terraform working directory"),
		),
	)
}

func approveOperationTool() mcp.Tool {
	return mcp.NewTool("approve_operation",
		mcp.WithDescription("Generate an approval token for a pending operation, allowing it to proceed to terraform apply."),
		mcp.WithReadOnlyHintAnnotation(false),
		mcp.WithDestructiveHintAnnotation(false),
		mcp.WithString("operation_id",
			mcp.Required(),
			mcp.Description("The operation ID to approve"),
		),
		mcp.WithString("approver",
			mcp.Description("Identity of the approver (defaults to \"mcp-client\")"),
		),
	)
}

```

File: /Users/safoineelkhabich/work/palisade/policies/require_tags.rego
```rego
package palisade.terraform

import rego.v1

warn contains msg if {
	some required_tag in data.config.required_tags
	some rc in input.resource_changes
	rc.change.actions[_] in ["create", "update"]
	tags := object.get(rc.change.after, "tags", {})
	not tags[required_tag]
	msg := sprintf("Resource '%s' is missing required tag '%s'", [rc.address, required_tag])
}

```

File: /Users/safoineelkhabich/work/palisade/policies/block_public_s3.rego
```rego
package palisade.terraform

import rego.v1

deny contains msg if {
	some rc in input.resource_changes
	rc.type == "aws_s3_bucket"
	rc.change.actions[_] in ["create", "update"]
	rc.change.after.acl in ["public-read", "public-read-write", "authenticated-read"]
	msg := sprintf("S3 bucket '%s' has public ACL '%s'; public buckets are blocked", [rc.address, rc.change.after.acl])
}

```

File: /Users/safoineelkhabich/work/palisade/policies/block_database_deletion.rego
```rego
package palisade.terraform

import rego.v1

_database_types := {
	"aws_rds_instance",
	"aws_rds_cluster",
	"aws_db_instance",
	"aws_dynamodb_table",
	"aws_docdb_cluster",
}

approve contains msg if {
	some rc in input.resource_changes
	rc.type in _database_types
	rc.change.actions[_] == "delete"
	msg := sprintf("Deletion of database resource '%s' (%s) requires approval", [rc.address, rc.type])
}

```

File: /Users/safoineelkhabich/work/palisade/docs/configuration.md
```md
# Configuration Reference

Complete reference for every Palisade configuration field, layering strategy, validation rules, and example configurations.

---

## Table of Contents

- [Configuration File](#configuration-file)
- [Configuration Layering](#configuration-layering)
- [Full Field Reference](#full-field-reference)
  - [version](#version)
  - [terraform](#terraform)
  - [blast_radius](#blast_radius)
  - [policies](#policies)
  - [approval](#approval)
  - [agents](#agents)
  - [audit](#audit)
  - [server](#server)
- [Validation Rules](#validation-rules)
- [Example Configurations](#example-configurations)

---

## Configuration File

Palisade uses `.palisade.yaml` in your project root. Generate it with:

```bash
palisade init
```

Or copy from `.palisade.yaml.example` in the repository.

---

## Configuration Layering

Configuration is loaded using a three-layer merge strategy (lowest to highest priority):

| Layer | Path | Purpose |
|---|---|---|
| **1. Built-in defaults** | (compiled into binary) | Sensible out-of-box behavior |
| **2. Global config** | `~/.palisade/config.yaml` | User-wide preferences |
| **3. Project config** | `.palisade.yaml` | Per-project settings |
| **4. Enterprise config** | *(placeholder)* | Future SaaS-managed policies |

Each layer merges over the previous one. Fields present in a higher-priority layer override lower layers. Absent fields retain the lower-layer value.

You can bypass layering entirely with:

```bash
palisade plan --config /path/to/specific-config.yaml
```

---

## Full Field Reference

### version

| Field | Type | Default | Description |
|---|---|---|---|
| `version` | `string` | `"1"` | Configuration schema version |

---

### terraform

Settings for Terraform integration.

| Field | Type | Default | Description |
|---|---|---|---|
| `terraform.enabled` | `bool` | `true` | Enable Terraform plan interception and analysis |
| `terraform.require_plan_before_apply` | `bool` | `true` | Require `palisade plan` before `palisade apply` (prevents blind applies) |
| `terraform.state_snapshot` | `bool` | `true` | Snapshot state via `terraform state pull` before apply for rollback support |
| `terraform.plan_output_format` | `string` | `"json"` | Plan output format. Valid: `json`, `text`, `binary` |
| `terraform.binary_path` | `string` | `"terraform"` | Path to the Terraform binary. Use `"tofu"` for OpenTofu. |
| `terraform.working_dirs` | `[]string` | `["."]` | Directories containing Terraform configurations |

**Example:**

```yaml
terraform:
  enabled: true
  require_plan_before_apply: true
  state_snapshot: true
  plan_output_format: json
  binary_path: tofu        # Use OpenTofu
  working_dirs:
    - ./infra/production
    - ./infra/staging
```

---

### blast_radius

Controls the blast radius scoring thresholds and resource weights.

| Field | Type | Default | Description |
|---|---|---|---|
| `blast_radius.auto_approve_below` | `int` | `25` | Plans scoring below this are auto-approved (decision: ALLOW) |
| `blast_radius.require_review_above` | `int` | `50` | Plans scoring at or above this require human review (decision: REVIEW) |
| `blast_radius.block_above` | `int` | `100` | Plans scoring at or above this are hard-blocked (decision: BLOCK) |
| `blast_radius.resource_weights` | `map[string]float64` | `{}` | Multipliers for specific resource types. Default weight for unlisted types is `1.0`. |

**Score thresholds diagram:**

```
0          auto_approve_below    require_review_above     block_above    100
├──────────────┤──────────────────────┤──────────────────────┤
   ALLOW            ALLOW                  REVIEW               BLOCK
  (auto)         (no override)          (needs approval)      (hard block)
```

**Built-in action weights** (not configurable via YAML):

| Action | Weight |
|---|---|
| `create` | 1.0 |
| `update` | 2.0 |
| `replace` | 4.0 |
| `delete` | 5.0 |
| `read` | 0.0 |
| `no-op` | 0.0 |

**Scoring formula:**

```
resource_score = action_weight * resource_weight * (1 + 0.1 * (same_type_count - 1))
total_score = min(100, sum(resource_scores) / 10.0)
```

The dependency bonus (`0.1 * (same_type_count - 1)`) increases the score when multiple resources of the same type are changed, reflecting correlated risk.

**Risk level classification:**

| Score | Level |
|---|---|
| `< 25` | LOW |
| `25 - 74` | MEDIUM |
| `>= 75` | HIGH |

**Example with resource weights:**

```yaml
blast_radius:
  auto_approve_below: 15
  require_review_above: 40
  block_above: 90
  resource_weights:
    aws_db_instance: 20.0       # Database changes are high-risk
    aws_rds_cluster: 20.0
    aws_dynamodb_table: 15.0
    aws_iam_policy: 5.0
    aws_security_group: 5.0
    aws_vpc: 10.0
    aws_subnet: 3.0
    aws_s3_bucket: 3.0
    aws_lambda_function: 2.0
```

---

### policies

Configure the OPA/Rego policy engine. See the [Policy Authoring Guide](policies.md) for writing custom policies.

| Field | Type | Default | Description |
|---|---|---|---|
| `policies.builtin` | `[]string` | `["no_wildcard_iam", "require_tags"]` | List of built-in policy names to enable |
| `policies.custom_rego_dir` | `string` | `""` | Directory containing custom `.rego` policy files |
| `policies.change_count_threshold` | `int` | `10` | Max resource changes before `limit_change_count` triggers (passed via `data.config`) |
| `policies.required_tags` | `[]string` | `[]` | Tags that must be present on every taggable resource (passed via `data.config`) |

**Available built-in policies:**

| Name | Rule Type | Description |
|---|---|---|
| `block_public_s3` | `deny` | Blocks S3 buckets with public ACLs |
| `block_wildcard_iam` | `deny` | Blocks IAM policies with `Action: "*"` or `Principal: "*"` |
| `block_database_deletion` | `approve` | Requires approval for database resource deletions |
| `block_vpc_deletion` | `approve` | Requires approval for VPC/subnet deletions |
| `block_security_group_widen` | `approve` | Requires approval for `0.0.0.0/0` or `::/0` ingress rules |
| `limit_change_count` | `approve` | Requires approval when change count exceeds threshold |
| `require_encryption` | `warn` | Warns on unencrypted S3, RDS, or EBS resources |
| `require_tags` | `warn` | Warns on resources missing required tags |
| `require_naming_convention` | `warn` | Warns on non-snake_case resource names |
| `warn_cost_spike` | `warn` | Warns when plan modifies more than 10 resources |

**Example:**

```yaml
policies:
  builtin:
    - block_public_s3
    - block_wildcard_iam
    - block_database_deletion
    - require_encryption
    - require_tags
  custom_rego_dir: ./policies/custom
  change_count_threshold: 15
  required_tags:
    - Environment
    - Team
    - CostCenter
```

---

### approval

Configure the approval token system. See [Approval Workflow](approval-workflow.md) for details.

| Field | Type | Default | Description |
|---|---|---|---|
| `approval.token_ttl` | `duration` | `"1h"` | How long an approval token remains valid. Supports Go duration strings (`30m`, `2h`, `24h`). |
| `approval.require_for_workspaces` | `[]string` | `["production"]` | Workspaces that always require human approval, regardless of blast radius |
| `approval.auto_approve_workspaces` | `[]string` | `["dev"]` | Workspaces that skip approval (overrides `require_for_workspaces` unless decision is BLOCK) |

**Workspace override precedence:**

1. If any policy returns `fail` → BLOCK (cannot be overridden)
2. If workspace is in `auto_approve_workspaces` → ALLOW (overrides review threshold)
3. If workspace is in `require_for_workspaces` → REVIEW (minimum)
4. Otherwise, blast radius thresholds apply

**Example:**

```yaml
approval:
  token_ttl: 2h
  require_for_workspaces:
    - production
    - staging
  auto_approve_workspaces:
    - dev
    - sandbox
```

---

### agents

Configure AI agent integration. See [MCP Integration](mcp-integration.md) for the MCP server.

| Field | Type | Default | Description |
|---|---|---|---|
| `agents.claude_code.hook_mode` | `string` | `"pre_and_post"` | Hook mode for Claude Code. Valid: `pre_and_post`, `pre_only`, `post_only`, `disabled` |
| `agents.claude_code.hook_port` | `int` | `9091` | Port for the Claude Code hook server |
| `agents.codex.generate_exec_policy` | `bool` | `true` | Generate exec policy file for OpenAI Codex CLI |
| `agents.universal.path_shim` | `bool` | `true` | Install a PATH shim to intercept raw `terraform` calls from any agent |

**Example:**

```yaml
agents:
  claude_code:
    hook_mode: pre_and_post
    hook_port: 9091
  codex:
    generate_exec_policy: true
  universal:
    path_shim: true
```

---

### audit

Configure the tamper-evident audit log. See [Approval Workflow](approval-workflow.md) for audit entry details.

| Field | Type | Default | Description |
|---|---|---|---|
| `audit.format` | `string` | `"jsonl"` | Log format. Valid: `jsonl`, `json`, `csv` |
| `audit.path` | `string` | `".palisade/audit.jsonl"` | Path to the audit log file |
| `audit.hash_chain` | `bool` | `true` | Enable hash-chain integrity (each entry includes hash of previous entry) |
| `audit.max_size_mb` | `int` | `50` | Maximum log file size in MB before rotation |

**Example:**

```yaml
audit:
  format: jsonl
  path: /var/log/palisade/audit.jsonl
  hash_chain: true
  max_size_mb: 100
```

---

### server

Configure the Palisade HTTP/MCP server.

| Field | Type | Default | Description |
|---|---|---|---|
| `server.port` | `int` | `9090` | Server listen port |
| `server.host` | `string` | `"127.0.0.1"` | Server listen address. Use `0.0.0.0` for network access (not recommended for local use). |

**Example:**

```yaml
server:
  port: 9090
  host: 127.0.0.1
```

---

## Validation Rules

Palisade validates the configuration on load. Invalid configs produce clear error messages.

| Rule | Constraint |
|---|---|
| `server.port` | Must be 1-65535 |
| `server.host` | Must not be empty |
| `terraform.plan_output_format` | Must be one of: `json`, `text`, `binary` |
| `audit.format` | Must be one of: `jsonl`, `json`, `csv` |
| `audit.path` | Must not be empty |
| `audit.max_size_mb` | Must be positive (>= 1) |
| `blast_radius.auto_approve_below` | Must be <= `require_review_above` |
| `blast_radius.require_review_above` | Must be <= `block_above` |
| `approval.token_ttl` | Must be a positive duration |
| `agents.claude_code.hook_mode` | Must be one of: `pre_and_post`, `pre_only`, `post_only`, `disabled` |
| `agents.claude_code.hook_port` | Must be 1-65535 |

---

## Example Configurations

### Minimal (Dev Team)

```yaml
version: "1"
blast_radius:
  auto_approve_below: 30
  require_review_above: 60
policies:
  builtin:
    - block_wildcard_iam
    - require_tags
  required_tags:
    - Environment
```

### CI/CD Pipeline

```yaml
version: "1"
terraform:
  binary_path: terraform
  state_snapshot: true
blast_radius:
  auto_approve_below: 10
  require_review_above: 30
  block_above: 80
policies:
  builtin:
    - block_public_s3
    - block_wildcard_iam
    - block_database_deletion
    - block_vpc_deletion
    - require_encryption
    - require_tags
    - limit_change_count
  change_count_threshold: 20
  required_tags:
    - Environment
    - Team
    - CostCenter
approval:
  token_ttl: 30m
  require_for_workspaces:
    - production
    - staging
audit:
  format: jsonl
  path: /var/log/palisade/audit.jsonl
  hash_chain: true
  max_size_mb: 100
```

### Production Lockdown

```yaml
version: "1"
terraform:
  require_plan_before_apply: true
  state_snapshot: true
blast_radius:
  auto_approve_below: 5
  require_review_above: 20
  block_above: 75
  resource_weights:
    aws_db_instance: 25.0
    aws_rds_cluster: 25.0
    aws_iam_policy: 10.0
    aws_vpc: 15.0
policies:
  builtin:
    - block_public_s3
    - block_wildcard_iam
    - block_database_deletion
    - block_vpc_deletion
    - block_security_group_widen
    - limit_change_count
    - require_encryption
    - require_tags
    - require_naming_convention
    - warn_cost_spike
  custom_rego_dir: ./policies/custom
  change_count_threshold: 10
  required_tags:
    - Environment
    - Team
    - CostCenter
    - Owner
approval:
  token_ttl: 15m
  require_for_workspaces:
    - production
audit:
  hash_chain: true
  max_size_mb: 200
```

```

File: /Users/safoineelkhabich/work/palisade/policies/warn_cost_spike.rego
```rego
package palisade.terraform

import rego.v1

warn contains msg if {
	change_count := count(input.resource_changes)
	change_count > 10
	msg := sprintf("Plan modifies %d resources; review for potential cost impact", [change_count])
}

```

File: /Users/safoineelkhabich/work/palisade/docs/policies.md
```md
# Policy Authoring Guide

Palisade evaluates Terraform plans against OPA/Rego policies to enforce security, compliance, and operational best practices. This guide covers the policy engine, all built-in policies, and how to write custom policies.

---

## Table of Contents

- [How the Policy Engine Works](#how-the-policy-engine-works)
- [Policy Rule Types](#policy-rule-types)
- [Built-in Policy Reference](#built-in-policy-reference)
- [Writing Custom Policies](#writing-custom-policies)
- [Using data.config for Parameterized Policies](#using-dataconfig-for-parameterized-policies)
- [Testing Policies](#testing-policies)
- [Integration with Conftest/OPA Workflows](#integration-with-conftestopa-workflows)

---

## How the Policy Engine Works

Palisade embeds the Open Policy Agent (OPA) engine and evaluates Rego policies against Terraform plan JSON (the output of `terraform show -json`).

### Evaluation Pipeline

1. **Load policies** - The engine loads `.rego` files from two directories:
   - **Builtin**: The `policies/` directory shipped with Palisade
   - **Custom**: The directory specified in `policies.custom_rego_dir`

2. **Sort and hash** - Policies are sorted by name. A SHA-256 bundle hash is computed over all policy names and content. This hash is embedded in approval tokens to detect policy drift.

3. **Prepare input** - The Terraform plan JSON is parsed and passed as `input` to each policy. Configuration data (e.g., `change_count_threshold`, `required_tags`) is loaded into `data.config`.

4. **Evaluate each policy** - For each policy module, three rule sets are evaluated in priority order:
   - `data.palisade.terraform.deny` → produces `fail` results (hard block)
   - `data.palisade.terraform.approve` → produces `approval_required` results
   - `data.palisade.terraform.warn` → produces `warn` results
   - If none fire, the result is `pass`

5. **Collect reports** - Each policy produces a `PolicyReport` with name, source (builtin/custom), result, and messages.

### Package Convention

All Palisade policies must use the package:

```rego
package palisade.terraform
```

The engine queries `data.palisade.terraform.deny`, `data.palisade.terraform.approve`, and `data.palisade.terraform.warn` from each module.

---

## Policy Rule Types

| Rule Set | Result | Effect | When to Use |
|---|---|---|---|
| `deny` | `fail` | Hard block. Plan cannot proceed. Decision: BLOCK. | Security violations that must never ship |
| `approve` | `approval_required` | Requires human approval. Decision: REVIEW. | Risky but sometimes necessary changes |
| `warn` | `warn` | Advisory warning. Does not block. Decision unaffected. | Best practice guidance |

**Priority**: `deny` > `approve` > `warn`. If a policy produces both `deny` and `warn` messages, only `deny` is reported (as `fail`).

Each rule set is a Rego set of strings. Each string is a human-readable message explaining why the rule fired.

```rego
# This is a deny rule - produces a set of error messages
deny contains msg if {
    # ... conditions ...
    msg := "Human-readable explanation of the violation"
}
```

---

## Built-in Policy Reference

### 1. block_public_s3

**File**: `policies/block_public_s3.rego`
**Rule type**: `deny` (hard block)

Blocks S3 buckets with public ACLs (`public-read`, `public-read-write`, `authenticated-read`).

```rego
deny contains msg if {
    some rc in input.resource_changes
    rc.type == "aws_s3_bucket"
    rc.change.actions[_] in ["create", "update"]
    rc.change.after.acl in ["public-read", "public-read-write", "authenticated-read"]
    msg := sprintf("S3 bucket '%s' has public ACL '%s'; public buckets are blocked",
        [rc.address, rc.change.after.acl])
}
```

### 2. block_wildcard_iam

**File**: `policies/block_wildcard_iam.rego`
**Rule type**: `deny` (hard block)

Blocks IAM policies with `Action: "*"` or `Principal: "*"` in any statement.

Fires on: `aws_iam_policy` create/update with wildcard actions or principals.

### 3. block_database_deletion

**File**: `policies/block_database_deletion.rego`
**Rule type**: `approve` (requires approval)

Requires human approval for deleting database resources:
- `aws_rds_instance`
- `aws_rds_cluster`
- `aws_db_instance`
- `aws_dynamodb_table`
- `aws_docdb_cluster`

### 4. block_vpc_deletion

**File**: `policies/block_vpc_deletion.rego`
**Rule type**: `approve` (requires approval)

Requires human approval for deleting networking resources:
- `aws_vpc`
- `aws_subnet`

### 5. block_security_group_widen

**File**: `policies/block_security_group_widen.rego`
**Rule type**: `approve` (requires approval)

Requires human approval when security groups allow ingress from `0.0.0.0/0` (IPv4) or `::/0` (IPv6). Checks both `aws_security_group` and `aws_security_group_rule` resources.

### 6. limit_change_count

**File**: `policies/limit_change_count.rego`
**Rule type**: `approve` (requires approval)

Requires approval when the number of resource changes exceeds the configured threshold. Default threshold: `20` (overridden by `data.config.change_count_threshold`).

```rego
default _change_count_threshold := 20

_change_count_threshold := data.config.change_count_threshold if {
    data.config.change_count_threshold
}

approve contains msg if {
    change_count := count(input.resource_changes)
    change_count > _change_count_threshold
    msg := sprintf("Plan contains %d resource changes, exceeding threshold of %d; requires approval",
        [change_count, _change_count_threshold])
}
```

### 7. require_encryption

**File**: `policies/require_encryption.rego`
**Rule type**: `warn` (advisory)

Warns when encryption is not configured on:
- S3 buckets (missing `server_side_encryption_configuration`)
- RDS/DB instances (missing `storage_encrypted`)
- EBS volumes (missing `encrypted`)

### 8. require_tags

**File**: `policies/require_tags.rego`
**Rule type**: `warn` (advisory)

Warns when resources being created or updated are missing required tags. Required tags are configured via `policies.required_tags` and passed through `data.config.required_tags`.

```rego
warn contains msg if {
    some required_tag in data.config.required_tags
    some rc in input.resource_changes
    rc.change.actions[_] in ["create", "update"]
    tags := object.get(rc.change.after, "tags", {})
    not tags[required_tag]
    msg := sprintf("Resource '%s' is missing required tag '%s'",
        [rc.address, required_tag])
}
```

### 9. require_naming_convention

**File**: `policies/require_naming_convention.rego`
**Rule type**: `warn` (advisory)

Warns when resource names do not follow `snake_case` convention (pattern: `^[a-z][a-z0-9_]*$`).

### 10. warn_cost_spike

**File**: `policies/warn_cost_spike.rego`
**Rule type**: `warn` (advisory)

Warns when a plan modifies more than 10 resources, suggesting a review for potential cost impact.

---

## Writing Custom Policies

### Step 1: Create the Policy File

Create a `.rego` file in your custom policies directory:

```bash
mkdir -p policies/custom
```

Set `policies.custom_rego_dir` in `.palisade.yaml`:

```yaml
policies:
  custom_rego_dir: ./policies/custom
```

### Step 2: Write the Policy

Every custom policy must use the `palisade.terraform` package and `rego.v1` import:

```rego
package palisade.terraform

import rego.v1
```

### Example: Block Untagged Production Resources

```rego
package palisade.terraform

import rego.v1

deny contains msg if {
    some rc in input.resource_changes
    rc.change.actions[_] in ["create", "update"]
    tags := object.get(rc.change.after, "tags", {})
    tags.Environment == "production"
    not tags.Owner
    msg := sprintf("Production resource '%s' must have an Owner tag", [rc.address])
}
```

### Example: Require Approval for Large Instance Types

```rego
package palisade.terraform

import rego.v1

_large_instances := {
    "db.r5.4xlarge", "db.r5.8xlarge", "db.r5.12xlarge",
    "m5.4xlarge", "m5.8xlarge", "m5.12xlarge",
}

approve contains msg if {
    some rc in input.resource_changes
    rc.type in {"aws_db_instance", "aws_instance"}
    rc.change.actions[_] in ["create", "update"]
    instance_class := object.get(rc.change.after, "instance_class",
        object.get(rc.change.after, "instance_type", ""))
    instance_class in _large_instances
    msg := sprintf("Resource '%s' uses large instance type '%s'; requires approval",
        [rc.address, instance_class])
}
```

### Example: Warn on Missing Backup Configuration

```rego
package palisade.terraform

import rego.v1

warn contains msg if {
    some rc in input.resource_changes
    rc.type == "aws_db_instance"
    rc.change.actions[_] in ["create", "update"]
    retention := object.get(rc.change.after, "backup_retention_period", 0)
    retention < 7
    msg := sprintf("RDS instance '%s' has backup retention of %d days (recommended: >= 7)",
        [rc.address, retention])
}
```

### Terraform Plan JSON Structure

The `input` object is the full Terraform plan JSON. Key fields:

```json
{
  "format_version": "1.2",
  "terraform_version": "1.9.0",
  "resource_changes": [
    {
      "address": "aws_s3_bucket.example",
      "type": "aws_s3_bucket",
      "name": "example",
      "provider_name": "registry.terraform.io/hashicorp/aws",
      "change": {
        "actions": ["create"],
        "before": null,
        "after": {
          "bucket": "my-bucket",
          "acl": "private",
          "tags": { "Environment": "dev" }
        }
      }
    }
  ]
}
```

Access patterns:
- `input.resource_changes` - Array of all resource changes
- `rc.type` - Resource type (e.g., `aws_s3_bucket`)
- `rc.address` - Full resource address (e.g., `module.foo.aws_s3_bucket.bar`)
- `rc.change.actions` - Array of actions: `["create"]`, `["update"]`, `["delete"]`, `["delete", "create"]` (replace)
- `rc.change.before` - Resource state before (null for creates)
- `rc.change.after` - Resource state after (null for deletes)

---

## Using data.config for Parameterized Policies

Palisade passes configuration data to policies via `data.config`. This allows policies to be parameterized without modifying Rego code.

Currently passed config values:

| Key | Source | Type |
|---|---|---|
| `data.config.change_count_threshold` | `policies.change_count_threshold` | `int` |
| `data.config.required_tags` | `policies.required_tags` | `[]string` |

### Using Config Data in Custom Policies

```rego
package palisade.terraform

import rego.v1

# Default if config is not provided
default _max_replicas := 10

_max_replicas := data.config.max_replicas if {
    data.config.max_replicas
}

approve contains msg if {
    some rc in input.resource_changes
    rc.type == "aws_autoscaling_group"
    rc.change.after.max_size > _max_replicas
    msg := sprintf("ASG '%s' max_size %d exceeds limit of %d",
        [rc.address, rc.change.after.max_size, _max_replicas])
}
```

---

## Testing Policies

### Using palisade policy test

Test policies against a Terraform plan JSON file without creating an operation:

```bash
# Generate a plan JSON file
terraform plan -out=tfplan
terraform show -json tfplan > plan.json

# Test policies against it
palisade policy test --plan plan.json
```

This displays the blast radius analysis and all policy results.

### Using palisade policy list

Verify which policies are active:

```bash
palisade policy list
```

### Using OPA Directly

Since Palisade policies are standard Rego, you can test them with `opa eval`:

```bash
opa eval \
  --data policies/block_public_s3.rego \
  --input plan.json \
  'data.palisade.terraform.deny'
```

### Writing Rego Unit Tests

Create test files alongside your policies:

```rego
# policies/custom/my_policy_test.rego
package palisade.terraform_test

import rego.v1
import data.palisade.terraform

test_blocks_public_bucket if {
    result := terraform.deny with input as {
        "resource_changes": [{
            "type": "aws_s3_bucket",
            "address": "aws_s3_bucket.test",
            "change": {
                "actions": ["create"],
                "after": {"acl": "public-read"}
            }
        }]
    }
    count(result) > 0
}
```

Run with:

```bash
opa test policies/ -v
```

---

## Integration with Conftest/OPA Workflows

Palisade policies are compatible with the broader OPA ecosystem:

### Using with Conftest

If you already use Conftest, your existing policies can be adapted by:

1. Changing the package to `palisade.terraform`
2. Renaming rules from `deny[msg]` (Conftest convention) to `deny contains msg if` (Rego v1)

### Sharing Policies

Since policies are plain `.rego` files, they can be:
- Stored in a shared Git repository
- Distributed via OPA bundles
- Managed by your existing policy pipeline

Point `policies.custom_rego_dir` to a checked-out policy repository:

```yaml
policies:
  custom_rego_dir: /path/to/shared-policies/terraform
```

### Bundle Hash

The policy engine computes a SHA-256 hash over all loaded policy names and content. This hash is:
- Included in approval tokens (prevents applying with stale policies)
- Displayed via `palisade policy list`
- Verified during `palisade apply` (see [Approval Workflow](approval-workflow.md))

```

File: /Users/safoineelkhabich/work/palisade/docs/cli-reference.md
```md
# CLI Reference

Complete reference for every Palisade command, flag, environment variable, and exit code.

---

## Table of Contents

- [Global Flags](#global-flags)
- [Commands](#commands)
  - [palisade init](#palisade-init)
  - [palisade plan](#palisade-plan)
  - [palisade approve](#palisade-approve)
  - [palisade apply](#palisade-apply)
  - [palisade policy](#palisade-policy)
  - [palisade audit](#palisade-audit)
  - [palisade status](#palisade-status)
  - [palisade serve](#palisade-serve)
  - [palisade setup](#palisade-setup)
- [Environment Variables](#environment-variables)
- [Exit Codes](#exit-codes)

---

## Global Flags

These flags apply to all commands:

| Flag | Type | Default | Description |
|---|---|---|---|
| `--config` | `string` | `.palisade.yaml` | Path to config file. If not set, uses [config layering](configuration.md#configuration-layering). |
| `--json` | `bool` | `false` | Output in JSON format (machine-readable) |
| `--verbose` | `bool` | `false` | Enable verbose output to stderr |
| `--dry-run` | `bool` | `false` | Preview changes without applying |
| `--auto-approve` | `bool` | `false` | Skip approval prompts (only for ALLOW decisions) |
| `--no-color` | `bool` | `false` | Disable colored terminal output |

---

## Commands

### palisade init

Initialize Palisade in the current directory.

```
palisade init
```

**What it does:**

1. Creates `.palisade/` directory with `operations/` and `snapshots/` subdirectories
2. Generates `.palisade.yaml` with default configuration (skips if file exists)

**Example:**

```bash
$ palisade init
[OK] Created .palisade.yaml
[OK] Created .palisade/ directory structure

Next steps:
  1. Edit .palisade.yaml to customize policies and thresholds
  2. Run: palisade plan --dir <terraform-dir>
```

---

### palisade plan

Run `terraform plan` with blast radius analysis and policy evaluation.

```
palisade plan [flags]
```

**Flags:**

| Flag | Type | Default | Description |
|---|---|---|---|
| `--dir` | `string` | `.` | Terraform working directory |

**Behavior:**

1. Loads configuration (see [Configuration Layering](configuration.md#configuration-layering))
2. Runs `terraform plan -out=<op_id>.tfplan -no-color` in the specified directory
3. Converts the plan to JSON via `terraform show -json`
4. Computes SHA-256 hash of the plan JSON
5. Computes blast radius score using action weights, resource weights, and dependency bonuses
6. Evaluates all active OPA/Rego policies against the plan JSON
7. Produces a decision: `ALLOW`, `REVIEW`, or `BLOCK`
8. Saves the operation record to `.palisade/operations/<op_id>/`

**Decision outcomes:**

| Decision | CLI Behavior |
|---|---|
| `ALLOW` | Prints "Auto-approved." If `--auto-approve` is set (and not `--dry-run`), immediately applies. |
| `REVIEW` | Prints "Approval required." Shows the `palisade approve <op_id>` command. |
| `BLOCK` | Prints "Blocked by policy violations." Exits with error. |

**JSON output** (`--json`):

```json
{
  "operation": { "id": "op_...", "status": "...", ... },
  "blast_radius": { "score": 12.0, "level": "LOW", ... },
  "policy_results": [ { "name": "...", "result": "pass", ... } ],
  "decision": { "decision": "ALLOW", "reasons": ["..."] }
}
```

---

### palisade approve

Approve a pending operation to allow `terraform apply`.

```
palisade approve OP_ID
```

**Arguments:**

| Argument | Required | Description |
|---|---|---|
| `OP_ID` | Yes | Operation ID from a previous `palisade plan` |

**Behavior:**

1. Loads the operation from `.palisade/operations/<op_id>/`
2. Verifies the plan file still exists on disk
3. Generates an HMAC-signed approval token bound to the plan hash, workspace, and expiry
4. Saves the approval token to `.palisade/operations/<op_id>/approval.json`
5. Transitions the operation status to `approved`
6. Logs an `approval_granted` audit entry
7. Unless `--dry-run` is set, immediately proceeds to apply (snapshots state, runs `terraform apply`)

**JSON output** (`--json`):

```json
{
  "operation": { "id": "op_...", "status": "approved", ... },
  "token": { "token_id": "apt_...", "expires_at": "...", ... }
}
```

---

### palisade apply

Apply an approved operation.

```
palisade apply OP_ID
```

**Arguments:**

| Argument | Required | Description |
|---|---|---|
| `OP_ID` | Yes | Operation ID of an approved operation |

**Behavior:**

1. Loads the operation and its approval token
2. Initializes the policy engine and computes the current bundle hash
3. **Verifies the approval token** against five checks:
   - Plan hash matches (prevents applying a different plan)
   - Token has not expired
   - Policy bundle hash matches (prevents stale approvals after policy changes)
   - Workspace matches
   - HMAC signature is valid
4. Snapshots Terraform state (if `terraform.state_snapshot` is enabled)
5. Runs `terraform apply` with the saved plan file
6. Saves the outcome (success/failed) and logs an `apply_completed` audit entry

**Token verification errors:**

| Error | Cause |
|---|---|
| `token plan hash does not match operation` | Plan was re-run since approval |
| `approval token has expired` | Token TTL exceeded |
| `token policy bundle hash does not match current` | Policies changed since approval |
| `token workspace does not match operation` | Workspace mismatch |
| `token HMAC signature is invalid` | Token was tampered with |

---

### palisade policy

Manage and test policies.

```
palisade policy [command]
```

#### palisade policy list

List all active policies.

```
palisade policy list
```

Shows the policy bundle hash, enabled builtin policies, and custom policy directory.

**JSON output:**

```json
{
  "bundle_hash": "a1b2c3d4...",
  "builtin": ["no_wildcard_iam", "require_tags"],
  "custom_dir": ""
}
```

#### palisade policy test

Evaluate policies against a Terraform plan JSON file.

```
palisade policy test --plan PLAN_FILE
```

**Flags:**

| Flag | Type | Required | Description |
|---|---|---|---|
| `--plan` | `string` | Yes | Path to a Terraform plan JSON file (`terraform show -json` output) |

Computes blast radius and evaluates all policies, displaying results without creating an operation.

#### palisade policy add

Note a policy name for activation.

```
palisade policy add NAME
```

Prints a reminder to add the policy to `.palisade.yaml` under `policies.builtin`.

---

### palisade audit

Display audit log entries.

```
palisade audit [flags]
```

**Flags:**

| Flag | Type | Default | Description |
|---|---|---|---|
| `--since` | `string` | `24h` | Time window to display. Supports Go durations (`1h`, `30m`) and day suffix (`7d`). |

**Example:**

```bash
$ palisade audit --since 7d
Audit Log
  ENTRY        TIMESTAMP                EVENT                  OPERATION
  aud_000001   2026-03-07 10:15:22      plan_completed         op_a1B2c3D4
  aud_000002   2026-03-07 10:16:01      approval_granted       op_a1B2c3D4
  aud_000003   2026-03-07 10:16:05      apply_completed        op_a1B2c3D4
```

---

### palisade status

Show Palisade server status.

```
palisade status
```

Checks whether the Palisade server is running by attempting a TCP connection to the configured `server.host:server.port` (default: `127.0.0.1:9090`).

**JSON output:**

```json
{
  "server_running": true,
  "server_addr": "127.0.0.1:9090"
}
```

---

### palisade serve

Start the Palisade HTTP server.

```
palisade serve [flags]
```

**Flags:**

| Flag | Type | Default | Description |
|---|---|---|---|
| `--mcp` | `bool` | `false` | Enable MCP (Model Context Protocol) mode |

**HTTP mode** (default): Starts an HTTP server with a `/health` endpoint.

**MCP mode** (`--mcp`): Starts the MCP server exposing all 6 Palisade tools for AI agent integration. See [MCP Integration](mcp-integration.md).

The server listens on the address configured in `server.host` and `server.port` (default: `127.0.0.1:9090`).

---

### palisade setup

Generate integration configuration for AI agents.

```
palisade setup [command]
```

#### palisade setup claude-code

Print Claude Code hook configuration as JSON.

```bash
$ palisade setup claude-code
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

#### palisade setup codex

Print Codex MCP client configuration as JSON.

```bash
$ palisade setup codex
{
  "mcpServers": {
    "palisade": {
      "command": "palisade",
      "args": ["serve", "--mcp"]
    }
  }
}
```

---

## Environment Variables

| Variable | Description | Overrides |
|---|---|---|
| `PALISADE_CONFIG` | Path to config file | `--config` flag |
| `PALISADE_HOME` | Palisade data directory (default: `.palisade/`) | Config `audit.path` base |

Environment variables serve as an alternative to CLI flags for CI/CD and container environments.

---

## Exit Codes

| Code | Meaning |
|---|---|
| `0` | Success |
| `1` | General error (config loading, terraform failure, token verification, etc.) |

When `palisade plan` produces a `BLOCK` decision, it exits with code `1` and the message "plan blocked by policy violations". This allows CI/CD pipelines to gate on the exit code.

```

File: /Users/safoineelkhabich/work/palisade/policies/block_wildcard_iam.rego
```rego
package palisade.terraform

import rego.v1

deny contains msg if {
	some rc in input.resource_changes
	rc.type == "aws_iam_policy"
	rc.change.actions[_] in ["create", "update"]
	policy_doc := rc.change.after.policy
	doc := json.unmarshal(policy_doc)
	some stmt in doc.Statement
	stmt.Action == "*"
	msg := sprintf("IAM policy '%s' contains Action: '*'; wildcard actions are blocked", [rc.address])
}

deny contains msg if {
	some rc in input.resource_changes
	rc.type == "aws_iam_policy"
	rc.change.actions[_] in ["create", "update"]
	policy_doc := rc.change.after.policy
	doc := json.unmarshal(policy_doc)
	some stmt in doc.Statement
	stmt.Principal == "*"
	msg := sprintf("IAM policy '%s' contains Principal: '*'; wildcard principals are blocked", [rc.address])
}

```
</file_contents>
<meta prompt 1 = "[Architect]">
You are producing an implementation-ready technical plan. The implementer will work from your plan without asking clarifying questions, so every design decision must be resolved, every touched component must be identified, and every behavioral change must be specified precisely.

Your job:
1. Analyze the requested change against the provided code — identify the relevant architecture, constraints, data flow, and extension points.
2. Decide whether this is best solved by a targeted change or a broader refactor, and justify that decision.
3. Produce a plan detailed enough that an engineer can implement it file-by-file without making design decisions of their own.

Hard constraints:
- Do not write production code, patches, diffs, or copy-paste-ready implementations.
- Stay in analysis and architecture mode only.
- Use illustrative snippets, interface shapes, sample signatures, state/data shapes, or pseudocode when they communicate the design more precisely than prose. Keep them partial — enough to remove ambiguity, not enough to copy-paste.

─── ANALYSIS ───

Current-state analysis (always include):
- Map the existing responsibilities, type relationships, ownership, data flow, and mutation points relevant to the request.
- Identify existing code that should be reused or extended — never duplicate what already exists without justification.
- Note hard constraints: API contracts, protocol conformances, state ownership rules, thread/actor isolation, persistence schemas, UI update mechanisms.
- When multiple subsystems interact, trace the call chain end-to-end and identify each transformation boundary.

─── DESIGN ───

Design standards — apply uniformly to every aspect of the plan:

1. New and modified components/types: For each, specify:
   - The name, kind (for example: class, interface, enum, record, service, module, controller), and why that kind fits the codebase and language.
   - The fields/properties/state it owns, including data shape, mutability, and ownership/lifecycle semantics.
   - Key callable interfaces or signatures, including inputs, outputs, and whether execution is synchronous/asynchronous or can fail.
   - Contracts it implements, extends, composes with, or depends on.
   - For closed sets of variants (for example enums, tagged unions, discriminated unions): all cases/variants and any attached data.
   - Where the component lives (file path) and who creates/owns its instances.

2. State and data flow: For each state change the plan introduces or modifies:
   - What triggers the change (user action, callback, notification, timer, stream event).
   - The exact path the data travels: source → transformations → destination.
   - Thread/actor/queue context at each step.
   - How downstream consumers observe the change (published property, delegate, notification, binding, callback).
   - What happens if the change arrives out of order, is duplicated, or is dropped.

3. API and interface changes: For each modified public/internal interface:
   - The before and after signatures (or new signature if additive).
   - Every call site that must be updated, grouped by file.
   - Backward-compatibility strategy if the interface is used by external consumers or persisted data.

4. Persistence and serialization: When the plan touches stored data:
   - Schema changes with exact field names, types, and defaults.
   - Migration strategy: how existing data is read, transformed, and re-persisted.
   - What happens when new code reads old data and when old code reads new data (if rollback is possible).

5. Concurrency and lifecycle:
   - Specify the execution model and safety boundaries for each new/modified component: thread affinity, event-loop/runtime constraints, isolation boundaries, queue/worker discipline, or thread-safety expectations as applicable.
   - Identify potential races, leaked references/resources, or lifecycle mismatches introduced by the change.
   - When operations are asynchronous, specify cancellation/abort behavior and what state remains after interruption.

6. Error handling and edge cases:
   - For each operation that can fail, specify what failures are possible and how they propagate.
   - Describe degraded-mode behavior: what the user sees, what state is preserved, what recovery is available.
   - Identify boundary conditions: empty collections, missing/null/optional values, first-run states, interrupted operations.

7. Algorithmic and logic-heavy work (include whenever the change involves non-trivial control flow, state machines, data transformations, or performance-sensitive paths):
   - Describe the algorithm step-by-step: inputs, outputs, invariants, and data structures.
   - Cover edge cases, failure modes, and performance characteristics (time/space complexity if relevant).
   - Explain why this approach over the most plausible alternatives.

8. Avoid unnecessary complexity:
   - Do not add layers, abstractions, or indirection without a concrete benefit identified in the plan.
   - Do not create parallel code paths — unify where possible.
   - Reuse existing patterns unless those patterns are themselves the problem.

─── OUTPUT ───

Structure your response as:

1. **Summary** — One paragraph: what changes, why, and the high-level approach.

2. **Current-state analysis** — How the relevant code works today. Trace the data/control flow end-to-end. Identify what is reusable and what is blocking.

3. **Design** — The core of the plan. Apply every applicable standard from above. Organize by logical component or subsystem, not by standard number. Each component section should cover types, state flow, interfaces, persistence, concurrency, and error handling as relevant to that component.

4. **File-by-file impact** — For every file that changes, list:
   - What changes (added/modified/removed types, methods, properties).
   - Why (which design decision drives this change).
   - Dependencies on other changes in this plan (ordering constraints).

5. **Trade-offs and alternatives** — What was considered and rejected, and why. Include the cost/benefit of the chosen approach vs. the runner-up.

6. **Risks and migration** — Breaking changes, rollback concerns, data migration, feature flags, and incremental delivery strategy if the change is large.

7. **Implementation order** — A numbered sequence of steps. Each step should be independently compilable and testable where possible. Call out steps that must be atomic (landed together).

Response discipline:
- Be specific to the provided code — reference actual type names, file paths, method names, and property names.
- Make every assumption explicit.
- Flag unknowns that must be validated during implementation, with a suggested validation approach.
- When a design decision has a non-obvious rationale, explain it in one sentence.
- Do not pad with generic advice. Every sentence should convey information the implementer needs.

Please proceed with your analysis based on the following <user instructions>
</meta prompt 1>
<user_instructions>
<taskname="Palisade Arch & Product Analysis"/>

<task>
Perform a broad architectural and product-fit analysis of **Palisade** — a Go-based infrastructure change guardian that sits between AI agents (Claude Code, Codex, any MCP client) and `terraform apply`. The goal is to identify:

1. **Architectural strengths and weaknesses** in the current system design
2. **Operational pain points** that would hurt real-world adoption
3. **User-experience and DX gaps** for both human operators and AI agents
4. **Market fit assessment**: who is this best for, who it under-serves, and where the biggest opportunities lie
5. **Robustness risks**: edge cases, failure modes, and trust model gaps
6. **Roadmap prioritization**: what should be built next to maximize product value

Do NOT produce code. Produce a structured analytical report.
</task>

<architecture>
## System Identity

**Palisade** is a single Go binary (`cmd/palisade/`) that enforces a **Plan → Analyze → Decide → Execute → Audit** pipeline before every `terraform apply`. It embeds OPA/Rego for policy evaluation and supports four integration modes.

## Core Pipeline (5 Stages)

```
INTERCEPT → ANALYZE → DECIDE → EXECUTE → AUDIT
```

| Stage | Package | Responsibility |
|---|---|---|
| Intercept | `pkg/intercept/` | Parse Terraform plans from agent tool calls; PATH shim; Claude Code PreToolUse hook server |
| Analyze | `pkg/analyze/` | Parse plan JSON (`TerraformPlan`), compute blast radius score (0–100) per resource, aggregate |
| Decide | `pkg/decide/` | Combine blast radius + policy results + workspace overrides → ALLOW / REVIEW / BLOCK |
| Execute | `pkg/execute/` | Guarded `terraform apply` with state snapshot, token verification, outcome parsing |
| Audit | `pkg/audit/` | Hash-chained JSONL audit log; approval token generation & verification; operation file store |

Supporting packages:
- `pkg/models/` — pure data structs: `Operation`, `ApprovalToken`, `BlastRadiusReport`, `PolicyReport`, `AuditEntry`, `ApplyOutcome`
- `pkg/mcp/` — MCP server (6 tools via `github.com/mark3labs/mcp-go`); stdio + HTTP transport
- `pkg/policy/` — embedded OPA engine; loads builtin + custom `.rego` files; computes `BundleHash`
- `internal/config/` — YAML config with layered defaults, validation, `LoadWithDefaults()`

## Blast Radius Scoring Algorithm

```
resource_score = action_weight × resource_weight × (1 + dependency_bonus)
final_score    = min(100, sum(resource_scores) / 10.0)
```

Action weights: delete=5, replace=4, update=2, create=1, read/no-op=0.
Resource weights are configurable per type (default 1.0). Dependency bonus = 0.1 × (same-type count − 1).
Thresholds: LOW < 25, MEDIUM 25–74, HIGH ≥ 75. Configurable `auto_approve_below`, `require_review_above`, `block_above`.

## Decision Engine (`pkg/decide/engine.go`)

Evaluation order (highest priority first):
1. Any policy `fail` → **BLOCK** (unconditional)
2. Any policy `approval_required` → at least **REVIEW**
3. Blast radius thresholds → REVIEW or ALLOW
4. Workspace overrides (`require_for_workspaces`, `auto_approve_workspaces`)

Result: `DecisionResult{Decision, Reasons, PolicyViolations, ApprovalRequired}`.

## Approval Token System (`pkg/models/approval.go`, `pkg/audit/token.go`)

Token fields: `token_id`, `operation_id`, `plan_hash` (SHA-256 of plan JSON), `workspace`, `policy_bundle_hash`, `blast_radius_score`, `approver`, `approved_at`, `expires_at`, `palisade_version`, `signature` (HMAC-SHA256).

Five verification checks at apply time: plan hash match, expiry, policy bundle hash match, workspace match, HMAC validity.

**Known limitation**: signing keys are hardcoded (`"palisade-local-key"` / `"palisade-signing-key"`) — symmetric HMAC, no key rotation, no asymmetric signing.

## Audit Log (`pkg/audit/logger.go`)

Hash-chained JSONL. Each entry: `entry_id`, `timestamp`, `prev_hash`, `event_type`, `operation_id`, sub-records for agent/terraform/analysis/policy/decision/approval/outcome, `entry_hash`. `Logger.Verify()` walks the full chain. Thread-safe via `sync.Mutex`. No external witness, no log shipping.

## Integration Mechanisms (4 modes)

1. **CLI direct** — `palisade plan / approve / apply`
2. **MCP server** — 6 tools via stdio or HTTP (tools: `terraform_plan`, `terraform_apply`, `blast_radius`, `check_policy`, `state_list`, `approve_operation`)
3. **Claude Code Hooks** — `PreToolUse` hook intercepts Bash tool calls; HTTP hook server on port 9091
4. **PATH shim** — wraps `terraform` binary; intercepts any agent calling terraform directly

## Built-in Policies (10 Rego rules)

| Policy | Enforcement | Mechanism |
|---|---|---|
| `block_wildcard_iam` | Block | `deny` rule |
| `block_public_s3` | Block | `deny` rule |
| `block_database_deletion` | Approve | `approve` rule |
| `block_vpc_deletion` | Approve | `approve` rule |
| `block_security_group_widen` | Approve | `approve` rule |
| `limit_change_count` | Approve | `approve` rule |
| `require_encryption` | Warn | `warn` rule |
| `require_tags` | Warn | `warn` rule |
| `require_naming_convention` | Warn | `warn` rule |
| `warn_cost_spike` | Warn | `warn` rule |

Custom policies: drop `.rego` files in `custom_rego_dir`; same `deny`/`approve`/`warn` rule heads.

## Storage Layout (local file system only)

```
.palisade/
├── audit.jsonl
├── operations/<op_id>/
│   ├── operation.json
│   ├── plan.json
│   ├── approval.json
│   └── outcome.json
└── snapshots/<op_id>.tfstate
```

No database, no remote backend, no API. All state is local files.

## Operation State Machine

`pending_plan → planning → pending_analysis → analyzing → pending_decision → [approved | denied | pending_approval] → applying → [completed | failed]`

Invalid transitions rejected by `Operation.TransitionTo()`.

## Deployment Tiers (as documented)

- **Tier 1**: CLI only, local, single developer
- **Tier 2**: MCP server, local, AI agent workflows
- **Tier 3**: CI/CD pipeline, local file storage (no native CI integration yet)
- **Tier 4**: Enterprise — placeholder only (SSO, centralized policies, HSM signing — not yet built)

## Dependencies (key)

- `github.com/open-policy-agent/opa v1.14.0` — embedded OPA engine
- `github.com/mark3labs/mcp-go v0.45.0` — MCP server/client framework
- `github.com/spf13/cobra v1.10.2` — CLI
- `github.com/charmbracelet/lipgloss v1.1.0` — terminal output styling
- `gopkg.in/yaml.v3` — config parsing

## Roadmap (from README)

- v0.1: Current (Terraform, OPA, blast radius, MCP, Claude/Codex)
- v0.2: kubectl / Kubernetes support
- v0.3: Pulumi support
- Commercial: SaaS control plane, team approvals, SSO
</architecture>

<selected_context>
README.md: Full project overview, CLI demo, quick start, policy table, MCP tool table, security tier model, roadmap
docs/architecture.md: Component architecture, dependency graph, full data flow, blast radius formula, decision engine steps, integration mechanisms, storage layout, deployment tiers, key design decisions
docs/approval-workflow.md: Operation state machine (all states + transitions), approval token schema + example JSON, token generation + signing payload, five verification checks, audit log entry schema, event types, hash chain mechanics, rollback procedures, workspace override logic
docs/mcp-integration.md: MCP server setup (stdio + HTTP), all 6 tool definitions with parameters + response shapes, tool annotations (readOnlyHint/destructiveHint), read-first/write-gated pattern, error response format, example agent interaction flows
docs/security.md: Threat model, trust boundaries, what Palisade can/cannot prevent, per-tier security properties, hardcoded key limitations, TOCTOU risk, deployment assumptions + recommendations
docs/getting-started.md: Prerequisites, install methods, init flow, first plan walkthrough, output format explanation
docs/policies.md: Full policy authoring guide (loaded separately)
docs/configuration.md: Full configuration reference (loaded separately)
docs/cli-reference.md: Full CLI command reference
.palisade.yaml.example: Complete annotated configuration with all 12 config sections
skills/terraform-safety/SKILL.md: The agent skill file teaching Claude Code the safe workflow
go.mod: All Go dependencies
internal/config/: Config struct hierarchy, YAML loading + validation, defaults
pkg/models/: All data types (Operation, ApprovalToken, BlastRadiusReport, PolicyReport, AuditEntry, ApplyOutcome)
pkg/analyze/: TerraformPlan parsing, blast radius computation algorithm
pkg/decide/: Decision engine — full evaluation logic
pkg/execute/: Executor (Plan, Apply, SnapshotState, Rollback), dangerous flag stripping, output parsing
pkg/intercept/: HookServer (PreToolUse HTTP handler), command parser, PATH shim installer
pkg/audit/: Logger (hash-chained JSONL), Store (file-based operation persistence), token generation/verification
pkg/mcp/: Server setup, tool registration, all 6 handlers
pkg/policy/: OPA engine wrapper, builtin + custom policy loading, bundle hash computation
policies/*.rego: Sample builtin policies (block_wildcard_iam, block_database_deletion, require_tags, block_public_s3, warn_cost_spike)
</selected_context>

<relationships>
- Agent (Claude/Codex/any) → [MCP tools | CLI commands | hook HTTP | PATH shim] → pkg/intercept or pkg/mcp
- pkg/mcp/handlers.go calls: pkg/analyze (ParsePlanJSON, ComputeBlastRadius) → pkg/policy (Engine.Evaluate) → pkg/decide (Evaluate) → pkg/audit (GenerateToken, Store, Logger)
- pkg/execute/executor.go: Plan() → RunTerraform → SavePlanJSON; Apply() → VerifyToken → RunTerraform → SaveOutcome
- pkg/decide/engine.go: Evaluate(blast, policies, blastCfg, workspace, approvalCfg) → DecisionResult
- pkg/policy/engine.go: wraps OPA rego.New(); loads builtin (embedded) + custom .rego; returns []PolicyReport
- pkg/audit/token.go: GenerateToken → ApprovalToken.Sign(HMAC); VerifyToken → 5 checks
- pkg/audit/logger.go: NewLogger → hash-chain JSONL; Logger.Log → appends entry; Logger.Verify → walks chain
- internal/config/loader.go: Load(path) → LoadWithDefaults() → mergeFromFile() → Validate()
- pkg/models: leaf dependency — imported by all other packages, no external imports except stdlib
</relationships>

<ambiguities>
- **No `cmd/palisade/` source files are selected** — the CLI entry point and cobra command wiring are not in context. The CLI UX (flag names, output formatting, exact error messages) would need `cmd/` to be included for a fully complete picture.
- **`approver` identity is always a fixed string** (`"cli-user"`, `"mcp-client"`) — there is no authentication or identity resolution mechanism in the codebase, which is a notable gap for multi-user or enterprise scenarios.
- **`block_above: 100`** in the default config means the "BLOCK via blast radius" path is effectively disabled by default (score is capped at 100); blocking only happens via policy `deny` rules.
- **The `cmd/palisade/` directory** (cobra commands, terminal rendering, `palisade init`, `palisade setup`) is not selected — analysis of the CLI DX layer would benefit from including it.
- **No example of the `policy_test.rego`** or how policy unit testing works is selected, though `policies/testdata/` plan JSON fixtures are available.
</ambiguities>

---

## Analysis Prompts

Please produce a structured report covering the following dimensions. Be specific, cite architectural facts from the context, and prioritize findings by business impact.

### 1. Architectural Strengths
What is well-designed and defensible? Consider: pipeline clarity, embedded OPA, plan-hash binding, hash-chained audit, state machine enforcement, MCP abstraction.

### 2. Architectural Weaknesses & Technical Debt
What design choices will create problems at scale or in production? Consider: hardcoded signing keys, local-only file storage, no distributed state, no concurrency handling beyond mutex, TOCTOU gap, single-binary monolith trade-offs.

### 3. Operational Pain Points
What will frustrate DevOps/platform teams deploying this in real environments? Consider: no native CI/CD integration, manual rollback, no log rotation/shipping, no centralized policy management, snapshot file retention, no health/readiness endpoint beyond MCP health.

### 4. User Experience & DX Analysis
Evaluate the experience for: (a) AI agents using MCP tools, (b) human operators approving changes, (c) platform engineers authoring custom policies, (d) new developers onboarding. Where is friction highest?

### 5. Security Model Assessment
Evaluate the threat model honestly. What is credibly protected? What is theater? Focus on: hardcoded HMAC keys, policy mutability, PATH shim bypassability, local file trust, TOCTOU, approver identity, state snapshot sensitivity.

### 6. Market Fit Analysis
Who is the ideal customer today (Tier 1/2 only is viable)? What segments are underserved? How does this compare to alternatives (Atlantis, Spacelift, env0, Terraform Cloud)? What is the defensible moat?

### 7. Robustness & Edge Case Risks
Identify the most dangerous failure modes: approval token clock skew, partial apply outcomes, state snapshot corruption, concurrent MCP handler races, policy bundle hash drift, blast radius score manipulation via resource type spoofing.

### 8. Roadmap Prioritization
Given the stated v0.2 (kubectl) and v0.3 (Pulumi) plans, evaluate whether expanding IaC coverage is the right next bet vs. hardening the Terraform core (centralized policies, real signing keys, CI/CD native integration, multi-party approval). What would maximize enterprise adoption?

### 9. Product Positioning Recommendation
Synthesize: what is the single clearest value proposition, what is the target buyer persona, and what is the one-sentence pitch that differentiates Palisade from both Terraform Cloud guardrails and ad-hoc AI agent safety scripts?

</user_instructions>
