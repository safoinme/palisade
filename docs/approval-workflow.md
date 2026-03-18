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
