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
| `--tool` | `string` | `""` | Infrastructure tool to use (`terraform`, `kubectl`; auto-detect if empty) |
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
  2. Run: palisade plan --dir <infra-dir> [--tool kubectl]
```

---

### palisade plan

Run an infrastructure plan with blast radius analysis and policy evaluation.

```
palisade plan [flags]
```

**Flags:**

| Flag | Type | Default | Description |
|---|---|---|---|
| `--dir` | `string` | `.` | Working directory |

**Behavior:**

1. Loads configuration (see [Configuration Layering](configuration.md#configuration-layering))
2. Resolves the tool via `--tool` or auto-detection
3. Runs `terraform plan -out=<op_id>.tfplan -no-color` or `kubectl apply --dry-run=server -o json` in the specified directory
4. Converts the plan or dry-run output to JSON
5. Computes SHA-256 hash of the plan JSON
6. Computes blast radius score using action weights, resource weights, and dependency bonuses
7. Evaluates all active OPA/Rego policies against the plan JSON
8. Produces a decision: `ALLOW`, `REVIEW`, or `BLOCK`
9. Saves the operation record to `.palisade/operations/<op_id>/`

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

Approve a pending operation to allow the matching apply command.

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
7. Unless `--dry-run` is set, immediately proceeds to apply (snapshots state, runs the matching apply command)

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
4. Snapshots state (if state snapshots are enabled)
5. Runs the saved apply path with the approved plan file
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

Evaluate policies against a plan JSON file.

```
palisade policy test --plan PLAN_FILE
```

**Flags:**

| Flag | Type | Required | Description |
|---|---|---|---|
| `--plan` | `string` | Yes | Path to a plan JSON file (`terraform show -json` or equivalent dry-run output) |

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

**MCP mode** (`--mcp`): Starts the MCP server exposing all 8 Palisade tools for AI agent integration. See [MCP Integration](mcp-integration.md).

The server listens on the address configured in `server.host` and `server.port` (default: `127.0.0.1:9090`).

---

### palisade setup

Generate integration configuration for AI agents.

```
palisade setup [command]
```

#### palisade setup claude-code

Print or install Claude Code hook configuration.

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
            "command": "palisade hook claude-code"
          }
        ]
      }
    ]
  }
}
```

Use `palisade setup claude-code --install` to write this hook into Claude settings. The default scope is `.claude/settings.local.json`; use `--scope project` or `--scope user` to target a different Claude settings file.

#### palisade setup codex

Print or install Codex MCP client configuration.

```bash
$ palisade setup codex
{
  "name": "palisade",
  "command": "palisade",
  "args": ["serve", "--mcp"],
  "shim_setup": {
    "bin_dir": ".palisade/bin"
  }
}
```

Use `palisade setup codex --install` to run `codex mcp add palisade -- palisade serve --mcp` and install local shims. To make direct shell calls hit Palisade first, prepend `.palisade/bin` to `PATH` before launching Codex.

#### palisade hook claude-code

Handle Claude Code `PreToolUse` hook input from stdin. Claude sends hook payload JSON on stdin and Palisade returns structured `hookSpecificOutput` only when it needs to deny or rewrite a Bash tool call.

#### palisade shim install

Install local wrapper binaries into `.palisade/bin` by default. Supported wrappers are `terraform`, `tofu`, and `kubectl`.

#### palisade shim uninstall

Remove previously installed wrapper binaries from the shim directory.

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
