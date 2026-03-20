# Getting Started with Palisade

Palisade is an infrastructure change guardian for AI agents. It analyzes, gates, and audits Terraform/OpenTofu and kubectl changes using blast radius scoring and policy-as-code evaluation.

This guide walks you through installation, initial setup, and your first guarded infrastructure plan.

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
| **Terraform / OpenTofu** | 1.5+ | Or OpenTofu (set `terraform.binary_path: tofu`) |
| **kubectl** | Current | Required for Kubernetes manifests |
| **OS** | macOS, Linux | darwin/amd64, darwin/arm64, linux/amd64 |

Terraform/OpenTofu projects must be initialized (`terraform init`) in the working directory before Palisade can run plans. kubectl workflows need valid manifests in the target directory.

---

## Installation

### Homebrew (macOS / Linux)

```bash
brew install palisade-dev/tap/palisade
```

### Go Install

```bash
go install github.com/safoinme/palisade/cmd/palisade@latest
```

### Docker

```bash
docker pull ghcr.io/safoinme/palisade:latest
docker run --rm -v $(pwd):/workspace ghcr.io/safoinme/palisade plan --dir /workspace
```

### Binary Download

Download pre-built binaries from the [GitHub Releases](https://github.com/safoinme/palisade/releases) page. Extract and place `palisade` in your `$PATH`.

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
  plan        Run infrastructure plan with blast radius analysis and policy evaluation
  approve     Approve a pending operation
  apply       Apply an approved operation
  policy      Manage and test policies
  audit       Display audit log entries
  status      Show Palisade server status
  serve       Start the Palisade HTTP or MCP server
  setup       Generate integration configuration for AI agents
  init        Initialize Palisade in the current directory
```

---

## First-Time Setup

Initialize Palisade in your infrastructure repository:

```bash
cd /path/to/your/repo
palisade init
```

This creates:

```
.palisade.yaml           # Project configuration file
.palisade/               # Palisade data directory
  operations/            # Stored operation records
  snapshots/             # State snapshots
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

Run a Palisade-guarded plan:

```bash
palisade plan --dir .
```

Palisade performs these steps automatically:

1. **Plan** - Runs `terraform plan` or `kubectl apply --dry-run=server` and captures JSON output
2. **Normalize** - Converts the tool output into a tool-agnostic plan shape
3. **Analyze** - Computes a blast radius score (0-100) based on resource actions and weights
4. **Evaluate** - Runs all active OPA/Rego policies against the plan
5. **Decide** - Produces one of three decisions: `ALLOW`, `REVIEW`, or `BLOCK`

For Kubernetes manifests, select the tool explicitly:

```bash
palisade plan --tool kubectl --dir ./k8s-manifests
```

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

When a policy returns `deny` (e.g., a public S3 bucket or wildcard IAM), the decision is `BLOCK`. You must fix the infrastructure configuration and re-plan.

---

## Setting Up Agent Integration

The recommended local workflow is CLI plus PATH shim. Claude Code hooks and MCP are secondary surfaces that use the same core engine.

### Claude Code

Generate the hook configuration:

```bash
palisade setup claude-code --install
```

This writes a Claude Code `PreToolUse` command hook into `.claude/settings.local.json` by default. Claude then runs `palisade hook claude-code` before Bash tool calls and Palisade can deny or rewrite destructive `terraform`, `tofu`, and `kubectl` commands before execution.

### OpenAI Codex CLI

Generate the MCP server configuration:

```bash
palisade setup codex --install
export PATH="$(pwd)/.palisade/bin:$PATH"
```

This registers Palisade via `codex mcp add palisade -- palisade serve --mcp` and installs local PATH shims. Launch Codex with `.palisade/bin` prepended to `PATH` so direct `terraform`, `tofu`, and `kubectl` shell calls are intercepted before execution.

### MCP Server (Secondary)

Start the MCP server for any compatible AI agent:

```bash
palisade serve --mcp
```

The server exposes 8 tools via the Model Context Protocol. See [MCP Integration](mcp-integration.md) for full details.

### PATH Shim (Recommended)

Install the PATH shim with:

```bash
palisade shim install
export PATH="$(pwd)/.palisade/bin:$PATH"
```

Once the shim directory is first in `PATH`, Palisade can intercept raw `terraform`, `tofu`, and `kubectl` calls before they reach the underlying binaries.

---

## Understanding the Output

### Blast Radius Score

The blast radius score (0-100) quantifies the potential impact of an infrastructure plan:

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
