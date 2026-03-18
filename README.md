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
