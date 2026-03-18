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
