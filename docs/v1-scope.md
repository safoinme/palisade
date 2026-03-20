# V1 Scope

Palisade v1 is the narrow launch wedge for AI-driven infrastructure safety.

## Who It Is For

- Teams using AI agents to operate Terraform/OpenTofu or kubectl
- Developers who want local, deterministic gating before changes reach infrastructure
- CI pipelines that need the same decision output as the local workflow

## What V1 Supports

- Terraform and OpenTofu plans
- kubectl dry-run and apply workflows
- Local CLI usage
- PATH shim enforcement as the primary local control point
- MCP as a secondary integration surface
- GitHub Action as a secondary CI visibility and enforcement surface

## What V1 Guarantees

- Reviewed plans must match the approval token before apply
- Policy bundle drift invalidates approval
- Deterministic allow, review, and block decisions
- Local audit trails for plan, approval, and apply events

## What V1 Does Not Guarantee

- Universal enforcement across arbitrary CLI tools
- Protection when the real binaries are reachable directly outside the shim
- Agent-to-agent approval flows
- Auto-remediation or automatic mutation of infrastructure
- External plugin protocols or generic YAML adapters

## Protection States

- `protected`: PATH shim active and intercepting supported binaries
- `partially_protected`: MCP or hook routing active without shell interception
- `unprotected`: the agent can call the underlying binaries directly

The recommended default is `protected`.
