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
