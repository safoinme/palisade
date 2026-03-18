---
name: terraform-safety
description: Safe Terraform operations via Palisade gateway
allowed-tools: Bash, Read, Grep, Glob
---

# Rules

- Never run `terraform apply`, `terraform destroy`, or `terraform import` directly
- Always use the `palisade` CLI to run Terraform operations

# Workflow

1. **Plan** - Run `palisade plan` to generate and policy-check a Terraform plan
2. **Review** - Inspect the plan output and policy evaluation results
3. **Approve** - Run `palisade approve` to approve the plan for application
4. **Apply** - Run `palisade apply` to apply the approved plan
5. **Check audit** - Run `palisade audit` to verify the operation was recorded
