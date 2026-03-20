# Architecture Overview

This document describes Palisade's internal architecture, component design, data flow, trust boundaries, and integration mechanisms.

---

## Table of Contents

- [System Context](#system-context)
- [Component Architecture](#component-architecture)
- [Data Flow](#data-flow)
- [Blast Radius Scoring Algorithm](#blast-radius-scoring-algorithm)
- [Decision Engine](#decision-engine)
- [Integration Mechanisms](#integration-mechanisms)
- [Trust Boundaries and Protection States](#trust-boundaries-and-protection-states)
- [Storage Layout](#storage-layout)
- [Deployment Tiers](#deployment-tiers)
- [Key Design Decisions](#key-design-decisions)

---

## System Context

```
┌──────────────┐     ┌──────────────┐     ┌──────────────────────┐
│  AI Agent    │────▸│  Palisade    │────▸│  Infrastructure CLI   │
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

Palisade sits between AI agents and infrastructure tools, intercepting and analyzing changes before they reach infrastructure. In v1 the supported tools are Terraform/OpenTofu and kubectl, and the primary local path is CLI + PATH shim.

---

## Component Architecture

Palisade is organized into 10 packages:

| Package | Path | Responsibility |
|---|---|---|
| **cmd/palisade** | `cmd/palisade/` | CLI entry point (cobra commands), terminal output |
| **config** | `internal/config/` | Configuration loading, layering, validation, defaults |
| **tool** | `pkg/tool/` | Supported infrastructure tool adapters and normalized plan contract |
| **models** | `pkg/models/` | Data structures: Operation, BlastRadius, Policy, Approval, Audit, Outcome |
| **analyze** | `pkg/analyze/` | Normalized plan parsing and blast radius computation |
| **policy** | `pkg/policy/` | OPA/Rego policy engine (embedded) |
| **decide** | `pkg/decide/` | Decision engine (ALLOW/REVIEW/BLOCK) |
| **audit** | `pkg/audit/` | Approval token generation/verification, audit logging, operation store |
| **intercept** | `pkg/intercept/` | Hook and PATH shim generation plus command parsing |
| **mcp** | `pkg/mcp/` | MCP server, tool definitions, request handlers |

### Dependency Graph

```
cmd/palisade
  ├── internal/config
  ├── pkg/tool
  ├── pkg/analyze
  ├── pkg/policy
  ├── pkg/decide
  ├── pkg/audit
  └── pkg/models

pkg/mcp
  ├── internal/config
  ├── pkg/tool
  ├── pkg/analyze
  ├── pkg/policy
  ├── pkg/decide
  ├── pkg/audit
  └── pkg/models

pkg/intercept
  └── pkg/tool

pkg/decide
  ├── internal/config
  └── pkg/models

pkg/policy
  └── pkg/models

pkg/analyze
  └── pkg/models

pkg/audit
  └── pkg/models

pkg/tool
  └── pkg/models
```

`pkg/models` is the leaf dependency, containing pure data structures with no external package dependencies (other than stdlib).

---

## Data Flow

Every supported infrastructure operation follows the **Intercept → Plan/Dry-Run → Normalize → Analyze → Decide → Execute → Audit** pipeline:

```
┌─────────┐    ┌─────────┐    ┌─────────┐    ┌─────────┐    ┌─────────┐
│  PLAN   │───▸│ NORMALIZE│───▸│ ANALYZE │───▸│ DECIDE  │───▸│ EXECUTE │───▸│  AUDIT  │
│         │    │         │    │         │    │         │    │         │
│ tf plan │    │ Blast   │    │ ALLOW / │    │ Approve │    │ Log     │
│ tf show │    │ Radius  │    │ REVIEW /│    │ Apply   │    │ Entry   │
│         │    │ Policy  │    │ BLOCK   │    │ Snapshot│    │ Hash    │
│         │    │ Eval    │    │         │    │         │    │ Chain   │
└─────────┘    └─────────┘    └─────────┘    └─────────┘    └─────────┘
```

### Detailed Step-by-Step

1. **Intercept**: CLI, PATH shim, MCP, or CI entrypoint resolves the supported tool and operation.

2. **Plan/Dry-run**: Terraform/OpenTofu executes `plan -out=tfplan`, then `show -json tfplan`; kubectl executes a dry-run that produces structured output.

3. **Hash**: Compute SHA-256 of the plan JSON. This hash binds the approval token to the exact plan.

4. **Normalize**: Parse the tool output into a `NormalizedPlan` so analysis is tool-agnostic.

5. **Analyze - Blast Radius**: Compute per-resource risk scores from the normalized plan, aggregate into a 0-100 blast radius score, classify as LOW/MEDIUM/HIGH.

6. **Analyze - Policy**: Load all builtin and custom Rego policies. For each policy, evaluate `deny`, `approve`, and `warn` rule sets against the common policy envelope. Produce `PolicyReport` per policy.

7. **Decide**: The decision engine combines blast radius score, policy results, blast radius thresholds, and workspace overrides to produce one of ALLOW, REVIEW, or BLOCK.

8. **Execute (conditional)**:
   - **ALLOW**: Can proceed directly to apply
   - **REVIEW**: Must obtain approval token first
   - **BLOCK**: Cannot proceed

9. **Apply**: Snapshot state (if enabled), run the selected tool's apply path, capture outcome (success/failed/partial).

10. **Audit**: Log each event with hash-chained entries.

---

## Blast Radius Scoring Algorithm

The blast radius score quantifies the potential impact of a normalized infrastructure plan. Implementation: `pkg/analyze/blast_radius.go`.

### Action Weights

Each normalized action has a base weight reflecting its risk:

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

Resource type weights are configurable via `blast_radius.resource_weights`. Default weight for unlisted types is `1.0`. Higher weights for critical resources (databases, IAM, VPCs, cluster-scoped Kubernetes objects) amplify their contribution to the score.

### Dependency Bonus

When multiple resources of the same type are changed, a dependency bonus increases the score:

```
dependency_bonus = 0.1 * (same_type_count - 1)
```

This reflects that changing many resources of the same type (e.g., 10 security groups or multiple StatefulSets) indicates correlated risk.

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

Agents call `palisade plan`, `palisade approve`, and `palisade apply` as shell commands. This is the primary local workflow when paired with the PATH shim.

### 2. MCP Server

The MCP server (`pkg/mcp/`) exposes 8 tools via the Model Context Protocol. Agents connect via stdio or HTTP. See [MCP Integration](mcp-integration.md). This is a secondary integration surface over the same core engine.

### 3. Claude Code Hooks

Palisade can be configured as a `PreToolUse` hook for Claude Code, intercepting Bash tool calls that run Terraform/OpenTofu or kubectl. See [CLI Reference - setup claude-code](cli-reference.md#palisade-setup).

### 4. PATH Shim

When the PATH shim is enabled, Palisade can install a shim in `$PATH` that intercepts raw `terraform`, `tofu`, and `kubectl` calls from any agent, routing them through Palisade's analysis pipeline. This is the strongest local protection mode in v1.

---

## Trust Boundaries and Protection States

Palisade makes a clear distinction between interception and enforcement.

### What Palisade Can Guarantee

- A reviewed plan must match the approval token's plan hash before apply.
- A changed policy bundle invalidates approval.
- Dangerous operations routed through Palisade can be blocked, reviewed, or allowed deterministically.

### What Palisade Cannot Guarantee in V1

- Direct execution of the real `terraform`, `tofu`, or `kubectl` binary outside the shim.
- Arbitrary shell obfuscation if the environment is not locked down.
- Enforcement across unsupported tools.

### Protection States

- `protected`: the PATH shim or a managed entrypoint is active.
- `partially_protected`: MCP or hook-based routing is active without shell interception.
- `unprotected`: the agent can reach the underlying binaries directly.

The recommended launch path is `protected`; hooks and MCP are compatibility surfaces.

---

## Storage Layout

All Palisade state is stored locally under `.palisade/`:

```
.palisade/
├── audit.jsonl                    # Hash-chained audit log (JSONL)
├── operations/
│   └── op_a1B2c3D4/
│       ├── operation.json         # Operation record (status, decision, etc.)
│       ├── plan.json              # Raw plan or dry-run JSON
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
| `SavePlanJSON` / `LoadPlanJSON` | `plan.json` | Raw plan or dry-run JSON |
| `SaveApproval` / `LoadApproval` | `approval.json` | Approval token |
| `SaveOutcome` | `outcome.json` | Apply outcome |
| `SaveStateSnapshot` | `snapshots/<op_id>.tfstate` | Pre-apply state |

---

## Deployment Tiers

Palisade supports progressive deployment complexity:

### Tier 1: CLI + PATH Shim

- Single binary, no daemon
- `palisade plan` / `approve` / `apply` as shell commands
- PATH shim installed in front of Terraform/OpenTofu and kubectl
- Local file storage
- Suitable for individual developers and small teams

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

### Single Tool Seam

The only v1 extension seam is `tool.Tool`. New supported tools should implement that interface and produce a validated `NormalizedPlan`.

### Deferred Items

Generic YAML adapters, an external plugin protocol, agent-to-agent approvals, and auto-remediation are intentionally deferred until after v1.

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
