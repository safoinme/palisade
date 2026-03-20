<p align="center">
  <h1 align="center">Palisade</h1>
  <p align="center">
    <strong>Infrastructure safety guardrails for AI agents. V1 supports Terraform/OpenTofu and kubectl, with CLI + PATH shim as the primary path.</strong>
  </p>
  <p align="center">
    <a href="https://github.com/safoinme/palisade/actions"><img src="https://img.shields.io/github/actions/workflow/status/safoinme/palisade/ci.yml?branch=main&style=flat-square" alt="CI"></a>
    <a href="https://github.com/safoinme/palisade/releases"><img src="https://img.shields.io/github/v/release/safoinme/palisade?style=flat-square&color=blue" alt="Release"></a>
    <a href="https://goreportcard.com/report/github.com/safoinme/palisade"><img src="https://goreportcard.com/badge/github.com/safoinme/palisade?style=flat-square" alt="Go Report Card"></a>
    <img src="https://img.shields.io/badge/go-%3E%3D1.25-00ADD8?style=flat-square" alt="Go Version">
    <a href="LICENSE"><img src="https://img.shields.io/badge/license-Apache--2.0-brightgreen?style=flat-square" alt="License"></a>
  </p>
</p>

---

- **CLI + PATH shim first** — the recommended local enforcement path for agents
- **Terraform/OpenTofu and kubectl** — first-class v1 support through the same pipeline
- **Blast radius scoring** catches risky changes before they reach infrastructure
- **24 OPA policies** block dangerous patterns across AWS, Azure, GCP, and Kubernetes
- **Plan-hash-bound approval tokens** ensure what was reviewed is what gets applied
- **MCP + GitHub Action** are secondary surfaces over the same core engine

AI agents can write infrastructure code. Palisade makes sure destructive changes still pass through deterministic gates.

## Quick Start

```bash
# Install
go install github.com/safoinme/palisade/cmd/palisade@latest

# Initialize
cd your-project
palisade init

# Terraform / OpenTofu
palisade plan --dir ./terraform

# Kubectl
palisade plan --tool kubectl --dir ./k8s-manifests

# Set up agent integration
palisade setup claude-code
```

## V1 Scope

- Supported in v1: Terraform/OpenTofu and kubectl
- Primary launch surface: local CLI + PATH shim
- Secondary surfaces: MCP and GitHub Action
- Deferred from v1: generic CLI adapters, external plugin SDKs, agent-to-agent approvals, and auto-remediation

See [docs/v1-scope.md](docs/v1-scope.md) for the concise scope statement.

## How It Works

```
  intercept          plan              analyze           decide            execute           audit
  (hook/shim)     (tf/kubectl)      (blast radius)    (OPA policies)    (apply)          (hash-chain)

┌─────────────┐  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐
│  INTERCEPT  │─▶│    PLAN     │─▶│   ANALYZE   │─▶│   DECIDE    │─▶│   EXECUTE   │─▶│    AUDIT    │
└─────────────┘  └─────────────┘  └─────────────┘  └─────────────┘  └─────────────┘  └─────────────┘
       │                │                │                │                │                │
  Parse command    Tool-agnostic    Score 0-100       ALLOW / REVIEW   Apply with        Tamper-evident
  from agent       plan output      per resource       / BLOCK         bound token       JSONL log
```

Every supported infrastructure change flows through six stages. No exceptions.

## Agent Integration

The recommended local setup is CLI plus PATH shim. Claude Code hooks and MCP are supported compatibility surfaces, and GitHub Action provides CI visibility.

### Claude Code

```bash
palisade setup claude-code --install
```

Writes a Claude Code `PreToolUse` command hook that runs `palisade hook claude-code` before Bash tool calls, so destructive `terraform`, `tofu`, and `kubectl` commands are denied or rewritten before execution.

### OpenAI Codex CLI

```bash
palisade setup codex --install
export PATH="$(pwd)/.palisade/bin:$PATH"
```

Registers Palisade as a Codex MCP server and installs local `terraform`/`tofu`/`kubectl` shims. Launch Codex with the shim directory prepended to `PATH` so direct shell calls are intercepted.

### MCP Server (Secondary)

```bash
palisade serve --mcp
```

Starts a stdio-based MCP server with 8 tools.

### GitHub Action

```yaml
- uses: safoinme/palisade@v0.1.0
  with:
    working-dir: terraform/
```

Posts a PR comment with risk analysis, labels the PR, and fails on BLOCK decisions. See [docs/github-action.md](docs/github-action.md).

## Built-in Policies (24)

### AWS Policies
| Policy | Level | Description |
|--------|-------|-------------|
| `block_wildcard_iam` | Block | IAM policies with `Action: "*"` or `Principal: "*"` |
| `block_public_s3` | Block | S3 buckets with public ACLs |
| `require_encryption` | Warn | Unencrypted S3, RDS, EBS |
| `require_tags` | Warn | Missing required tags |
| `require_naming_convention` | Warn | Non-snake_case names |
| `warn_cost_spike` | Warn | Plans modifying 10+ resources |
| `block_database_deletion` | Approve | RDS/DynamoDB deletions |
| `block_vpc_deletion` | Approve | VPC/subnet deletions |
| `block_security_group_widen` | Approve | 0.0.0.0/0 ingress |
| `limit_change_count` | Approve | High change count |

### Azure Policies
| Policy | Level | Description |
|--------|-------|-------------|
| `block_public_azure_storage` | Block | Storage with public blob access |
| `block_azure_wildcard_role` | Block | Owner/Contributor on subscription |
| `block_azure_sql_deletion` | Approve | Azure SQL/CosmosDB/PostgreSQL deletions |
| `require_azure_https` | Warn | Resources missing HTTPS |

### GCP Policies
| Policy | Level | Description |
|--------|-------|-------------|
| `block_public_gcs_bucket` | Block | Public GCS bucket IAM |
| `block_gcp_default_sa` | Block | Compute using default service account |
| `block_gcp_cloudsql_deletion` | Approve | Cloud SQL deletions |
| `require_gcp_labels` | Warn | Missing GCP labels |

### Kubernetes Policies
| Policy | Level | Description |
|--------|-------|-------------|
| `block_cluster_admin_binding` | Block | ClusterRoleBindings to cluster-admin |
| `block_privileged_containers` | Block | Privileged containers |
| `block_namespace_deletion` | Approve | Namespace deletions |
| `block_statefulset_deletion` | Approve | StatefulSet deletions |
| `require_resource_limits` | Warn | Containers without CPU/memory limits |
| `require_pod_disruption_budget` | Warn | Deployments without PDB |

## MCP Tools (8)

| Tool | Type | Description |
|------|------|-------------|
| `terraform_plan` | read | Run Terraform plan + full analysis pipeline |
| `terraform_apply` | write | Apply approved Terraform operation |
| `kubectl_plan` | read | Run kubectl dry-run + full analysis pipeline |
| `kubectl_apply` | write | Apply approved kubectl operation |
| `blast_radius` | read | Compute blast radius from plan JSON |
| `check_policy` | read | Evaluate OPA policies against plan |
| `state_list` | read | List resources in Terraform state |
| `approve_operation` | write | Generate approval token |

## Configuration

```yaml
# .palisade.yaml
version: "1"

terraform:
  binary_path: terraform  # or "tofu" for OpenTofu
  enabled: true

kubectl:
  enabled: true
  binary_path: kubectl
  dry_run_mode: server
  resource_weights:
    Namespace: 8.0
    StatefulSet: 5.0
    Deployment: 3.0

blast_radius:
  auto_approve_below: 25
  require_review_above: 50
  resource_weights:
    aws_db_instance: 20.0
    aws_iam_policy: 5.0

policies:
  builtin:
    - no_wildcard_iam
    - require_tags
  custom_rego_dir: ./policies
  required_tags:
    - Environment
    - Team

approval:
  token_ttl: 1h
  require_for_workspaces:
    - production
```

## Custom Policies

```rego
package palisade.terraform
import rego.v1

deny contains msg if {
    some rc in input.resource_changes
    rc.type == "aws_db_instance"
    rc.change.after.publicly_accessible
    msg := sprintf("Database '%s' is publicly accessible", [rc.address])
}
```

Rule heads: `deny` (hard block), `approve` (requires approval), `warn` (informational).

## Comparison

| Feature | Palisade | OPA/Conftest | Sentinel | Spacelift |
|---------|----------|-------------|----------|-----------|
| Multi-tool (TF + kubectl) | Yes | Partial | No | No |
| Blast radius scoring | Yes | No | No | Yes |
| Agent integration (MCP) | Yes | No | No | No |
| Approval tokens | Yes | No | Yes | Yes |
| Hash-chained audit | Yes | No | No | No |
| GitHub Action | Yes | Community | No | Yes |
| Open source | Apache 2.0 | Apache 2.0 | Commercial | Commercial |

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines.

## License

Apache 2.0 -- see [LICENSE](LICENSE).
