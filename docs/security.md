# Security Model

This document describes Palisade's threat model, security properties, trust boundaries, and deployment assumptions for Terraform/OpenTofu and kubectl in v1.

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
| AI agent runs destructive Terraform/OpenTofu apply without review | Plan-before-apply requirement, blast radius gating |
| AI agent runs destructive kubectl changes without review | Plan-before-apply requirement, blast radius gating |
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
│  │ Palisade      │  │ Selected    │                │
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
- The selected infrastructure binary (`terraform`, `tofu`, or `kubectl`)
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
| Unreviewed kubectl deletions or privileged changes | Kubernetes deny and approve policies |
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
| Agent bypassing Palisade entirely (running `terraform`, `tofu`, or `kubectl` directly) | Requires PATH shim or hook enforcement; determined bypass is possible with direct binary access |
| Secrets in Terraform state being exposed | State security is Terraform's responsibility |
| HMAC key compromise (local signing key) | Local-mode key is hardcoded; enterprise mode would use proper key management |
| Time-of-check-to-time-of-apply (TOCTOU) races | Plan file could theoretically be swapped between approval and apply |

---

## Deployment Tier Security Properties

| Property | Tier 1 (CLI + PATH shim) | Tier 2 (MCP) | Tier 3 (CI/CD) | Tier 4 (Enterprise) |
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
| `plan_hash` | SHA-256 of the approved plan JSON |
| `workspace` | Bound to a specific workspace or environment |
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

When `palisade apply` or the matching apply command is called, the token undergoes five verification checks:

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

When state snapshots are enabled, Palisade captures the state before each apply via the selected tool's state export path.

### Purpose

State snapshots enable rollback if an apply produces unexpected results. The snapshot is saved to `.palisade/snapshots/<op_id>.tfstate`.

### Security Considerations

- **Sensitive data**: State files may contain secrets (passwords, API keys, certificates). Snapshots inherit the same sensitivity.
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

## Protection States

Palisade reports three practical protection states:

- `protected`: the PATH shim is active, so supported binaries are intercepted before execution.
- `partially_protected`: MCP or hook-based routing is active, but the shell can still reach the underlying binaries directly.
- `unprotected`: the agent can call the real binaries without Palisade in the path.

The strongest local deployment mode in v1 is `protected`. MCP and hook-based modes are compatibility surfaces, not equivalent substitutes for the PATH shim.

---

## Deployment Assumptions

For Palisade to provide its security guarantees, the following must hold:

| Assumption | Consequence if Violated |
|---|---|
| Palisade binary is not modified | Attacker could disable all checks |
| `.palisade.yaml` is not maliciously modified | Attacker could set `auto_approve_below: 100` |
| Policy files are not maliciously modified | Attacker could remove deny rules |
| Selected infrastructure binary is legitimate | Malicious binary could bypass plan analysis |
| Filesystem is not world-writable | Attacker could modify operation records |
| Agent cannot directly call the underlying binary | Agent could bypass Palisade entirely |
| Clock is reasonably accurate | Token expiry checks could be bypassed |

### Recommendations

1. **Store configs in version control** and review changes to `.palisade.yaml` and policy files
2. **Use CI/CD pipelines** where Palisade is baked into the workflow (Tier 3+)
3. **Enable hash-chain auditing** (`audit.hash_chain: true`) and periodically verify with `Logger.Verify()`
4. **Use PATH shim** as the default enforcement mode; use hook-based or MCP integration only as compatibility surfaces
5. **Set restrictive file permissions** on `.palisade/` in shared environments
6. **Monitor the audit log** for unexpected patterns (e.g., many blocked plans, rapid approve-apply cycles)
