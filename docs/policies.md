# Policy Authoring Guide

Palisade evaluates Terraform plans against OPA/Rego policies to enforce security, compliance, and operational best practices. This guide covers the policy engine, all built-in policies, and how to write custom policies.

---

## Table of Contents

- [How the Policy Engine Works](#how-the-policy-engine-works)
- [Policy Rule Types](#policy-rule-types)
- [Built-in Policy Reference](#built-in-policy-reference)
- [Writing Custom Policies](#writing-custom-policies)
- [Using data.config for Parameterized Policies](#using-dataconfig-for-parameterized-policies)
- [Testing Policies](#testing-policies)
- [Integration with Conftest/OPA Workflows](#integration-with-conftestopa-workflows)

---

## How the Policy Engine Works

Palisade embeds the Open Policy Agent (OPA) engine and evaluates Rego policies against Terraform plan JSON (the output of `terraform show -json`).

### Evaluation Pipeline

1. **Load policies** - The engine loads `.rego` files from two directories:
   - **Builtin**: The `policies/` directory shipped with Palisade
   - **Custom**: The directory specified in `policies.custom_rego_dir`

2. **Sort and hash** - Policies are sorted by name. A SHA-256 bundle hash is computed over all policy names and content. This hash is embedded in approval tokens to detect policy drift.

3. **Prepare input** - The Terraform plan JSON is parsed and passed as `input` to each policy. Configuration data (e.g., `change_count_threshold`, `required_tags`) is loaded into `data.config`.

4. **Evaluate each policy** - For each policy module, three rule sets are evaluated in priority order:
   - `data.palisade.terraform.deny` → produces `fail` results (hard block)
   - `data.palisade.terraform.approve` → produces `approval_required` results
   - `data.palisade.terraform.warn` → produces `warn` results
   - If none fire, the result is `pass`

5. **Collect reports** - Each policy produces a `PolicyReport` with name, source (builtin/custom), result, and messages.

### Package Convention

All Palisade policies must use the package:

```rego
package palisade.terraform
```

The engine queries `data.palisade.terraform.deny`, `data.palisade.terraform.approve`, and `data.palisade.terraform.warn` from each module.

---

## Policy Rule Types

| Rule Set | Result | Effect | When to Use |
|---|---|---|---|
| `deny` | `fail` | Hard block. Plan cannot proceed. Decision: BLOCK. | Security violations that must never ship |
| `approve` | `approval_required` | Requires human approval. Decision: REVIEW. | Risky but sometimes necessary changes |
| `warn` | `warn` | Advisory warning. Does not block. Decision unaffected. | Best practice guidance |

**Priority**: `deny` > `approve` > `warn`. If a policy produces both `deny` and `warn` messages, only `deny` is reported (as `fail`).

Each rule set is a Rego set of strings. Each string is a human-readable message explaining why the rule fired.

```rego
# This is a deny rule - produces a set of error messages
deny contains msg if {
    # ... conditions ...
    msg := "Human-readable explanation of the violation"
}
```

---

## Built-in Policy Reference

### 1. block_public_s3

**File**: `policies/block_public_s3.rego`
**Rule type**: `deny` (hard block)

Blocks S3 buckets with public ACLs (`public-read`, `public-read-write`, `authenticated-read`).

```rego
deny contains msg if {
    some rc in input.resource_changes
    rc.type == "aws_s3_bucket"
    rc.change.actions[_] in ["create", "update"]
    rc.change.after.acl in ["public-read", "public-read-write", "authenticated-read"]
    msg := sprintf("S3 bucket '%s' has public ACL '%s'; public buckets are blocked",
        [rc.address, rc.change.after.acl])
}
```

### 2. block_wildcard_iam

**File**: `policies/block_wildcard_iam.rego`
**Rule type**: `deny` (hard block)

Blocks IAM policies with `Action: "*"` or `Principal: "*"` in any statement.

Fires on: `aws_iam_policy` create/update with wildcard actions or principals.

### 3. block_database_deletion

**File**: `policies/block_database_deletion.rego`
**Rule type**: `approve` (requires approval)

Requires human approval for deleting database resources:
- `aws_rds_instance`
- `aws_rds_cluster`
- `aws_db_instance`
- `aws_dynamodb_table`
- `aws_docdb_cluster`

### 4. block_vpc_deletion

**File**: `policies/block_vpc_deletion.rego`
**Rule type**: `approve` (requires approval)

Requires human approval for deleting networking resources:
- `aws_vpc`
- `aws_subnet`

### 5. block_security_group_widen

**File**: `policies/block_security_group_widen.rego`
**Rule type**: `approve` (requires approval)

Requires human approval when security groups allow ingress from `0.0.0.0/0` (IPv4) or `::/0` (IPv6). Checks both `aws_security_group` and `aws_security_group_rule` resources.

### 6. limit_change_count

**File**: `policies/limit_change_count.rego`
**Rule type**: `approve` (requires approval)

Requires approval when the number of resource changes exceeds the configured threshold. Default threshold: `20` (overridden by `data.config.change_count_threshold`).

```rego
default _change_count_threshold := 20

_change_count_threshold := data.config.change_count_threshold if {
    data.config.change_count_threshold
}

approve contains msg if {
    change_count := count(input.resource_changes)
    change_count > _change_count_threshold
    msg := sprintf("Plan contains %d resource changes, exceeding threshold of %d; requires approval",
        [change_count, _change_count_threshold])
}
```

### 7. require_encryption

**File**: `policies/require_encryption.rego`
**Rule type**: `warn` (advisory)

Warns when encryption is not configured on:
- S3 buckets (missing `server_side_encryption_configuration`)
- RDS/DB instances (missing `storage_encrypted`)
- EBS volumes (missing `encrypted`)

### 8. require_tags

**File**: `policies/require_tags.rego`
**Rule type**: `warn` (advisory)

Warns when resources being created or updated are missing required tags. Required tags are configured via `policies.required_tags` and passed through `data.config.required_tags`.

```rego
warn contains msg if {
    some required_tag in data.config.required_tags
    some rc in input.resource_changes
    rc.change.actions[_] in ["create", "update"]
    tags := object.get(rc.change.after, "tags", {})
    not tags[required_tag]
    msg := sprintf("Resource '%s' is missing required tag '%s'",
        [rc.address, required_tag])
}
```

### 9. require_naming_convention

**File**: `policies/require_naming_convention.rego`
**Rule type**: `warn` (advisory)

Warns when resource names do not follow `snake_case` convention (pattern: `^[a-z][a-z0-9_]*$`).

### 10. warn_cost_spike

**File**: `policies/warn_cost_spike.rego`
**Rule type**: `warn` (advisory)

Warns when a plan modifies more than 10 resources, suggesting a review for potential cost impact.

---

## Writing Custom Policies

### Step 1: Create the Policy File

Create a `.rego` file in your custom policies directory:

```bash
mkdir -p policies/custom
```

Set `policies.custom_rego_dir` in `.palisade.yaml`:

```yaml
policies:
  custom_rego_dir: ./policies/custom
```

### Step 2: Write the Policy

Every custom policy must use the `palisade.terraform` package and `rego.v1` import:

```rego
package palisade.terraform

import rego.v1
```

### Example: Block Untagged Production Resources

```rego
package palisade.terraform

import rego.v1

deny contains msg if {
    some rc in input.resource_changes
    rc.change.actions[_] in ["create", "update"]
    tags := object.get(rc.change.after, "tags", {})
    tags.Environment == "production"
    not tags.Owner
    msg := sprintf("Production resource '%s' must have an Owner tag", [rc.address])
}
```

### Example: Require Approval for Large Instance Types

```rego
package palisade.terraform

import rego.v1

_large_instances := {
    "db.r5.4xlarge", "db.r5.8xlarge", "db.r5.12xlarge",
    "m5.4xlarge", "m5.8xlarge", "m5.12xlarge",
}

approve contains msg if {
    some rc in input.resource_changes
    rc.type in {"aws_db_instance", "aws_instance"}
    rc.change.actions[_] in ["create", "update"]
    instance_class := object.get(rc.change.after, "instance_class",
        object.get(rc.change.after, "instance_type", ""))
    instance_class in _large_instances
    msg := sprintf("Resource '%s' uses large instance type '%s'; requires approval",
        [rc.address, instance_class])
}
```

### Example: Warn on Missing Backup Configuration

```rego
package palisade.terraform

import rego.v1

warn contains msg if {
    some rc in input.resource_changes
    rc.type == "aws_db_instance"
    rc.change.actions[_] in ["create", "update"]
    retention := object.get(rc.change.after, "backup_retention_period", 0)
    retention < 7
    msg := sprintf("RDS instance '%s' has backup retention of %d days (recommended: >= 7)",
        [rc.address, retention])
}
```

### Terraform Plan JSON Structure

The `input` object is the full Terraform plan JSON. Key fields:

```json
{
  "format_version": "1.2",
  "terraform_version": "1.9.0",
  "resource_changes": [
    {
      "address": "aws_s3_bucket.example",
      "type": "aws_s3_bucket",
      "name": "example",
      "provider_name": "registry.terraform.io/hashicorp/aws",
      "change": {
        "actions": ["create"],
        "before": null,
        "after": {
          "bucket": "my-bucket",
          "acl": "private",
          "tags": { "Environment": "dev" }
        }
      }
    }
  ]
}
```

Access patterns:
- `input.resource_changes` - Array of all resource changes
- `rc.type` - Resource type (e.g., `aws_s3_bucket`)
- `rc.address` - Full resource address (e.g., `module.foo.aws_s3_bucket.bar`)
- `rc.change.actions` - Array of actions: `["create"]`, `["update"]`, `["delete"]`, `["delete", "create"]` (replace)
- `rc.change.before` - Resource state before (null for creates)
- `rc.change.after` - Resource state after (null for deletes)

---

## Using data.config for Parameterized Policies

Palisade passes configuration data to policies via `data.config`. This allows policies to be parameterized without modifying Rego code.

Currently passed config values:

| Key | Source | Type |
|---|---|---|
| `data.config.change_count_threshold` | `policies.change_count_threshold` | `int` |
| `data.config.required_tags` | `policies.required_tags` | `[]string` |

### Using Config Data in Custom Policies

```rego
package palisade.terraform

import rego.v1

# Default if config is not provided
default _max_replicas := 10

_max_replicas := data.config.max_replicas if {
    data.config.max_replicas
}

approve contains msg if {
    some rc in input.resource_changes
    rc.type == "aws_autoscaling_group"
    rc.change.after.max_size > _max_replicas
    msg := sprintf("ASG '%s' max_size %d exceeds limit of %d",
        [rc.address, rc.change.after.max_size, _max_replicas])
}
```

---

## Testing Policies

### Using palisade policy test

Test policies against a Terraform plan JSON file without creating an operation:

```bash
# Generate a plan JSON file
terraform plan -out=tfplan
terraform show -json tfplan > plan.json

# Test policies against it
palisade policy test --plan plan.json
```

This displays the blast radius analysis and all policy results.

### Using palisade policy list

Verify which policies are active:

```bash
palisade policy list
```

### Using OPA Directly

Since Palisade policies are standard Rego, you can test them with `opa eval`:

```bash
opa eval \
  --data policies/block_public_s3.rego \
  --input plan.json \
  'data.palisade.terraform.deny'
```

### Writing Rego Unit Tests

Create test files alongside your policies:

```rego
# policies/custom/my_policy_test.rego
package palisade.terraform_test

import rego.v1
import data.palisade.terraform

test_blocks_public_bucket if {
    result := terraform.deny with input as {
        "resource_changes": [{
            "type": "aws_s3_bucket",
            "address": "aws_s3_bucket.test",
            "change": {
                "actions": ["create"],
                "after": {"acl": "public-read"}
            }
        }]
    }
    count(result) > 0
}
```

Run with:

```bash
opa test policies/ -v
```

---

## Integration with Conftest/OPA Workflows

Palisade policies are compatible with the broader OPA ecosystem:

### Using with Conftest

If you already use Conftest, your existing policies can be adapted by:

1. Changing the package to `palisade.terraform`
2. Renaming rules from `deny[msg]` (Conftest convention) to `deny contains msg if` (Rego v1)

### Sharing Policies

Since policies are plain `.rego` files, they can be:
- Stored in a shared Git repository
- Distributed via OPA bundles
- Managed by your existing policy pipeline

Point `policies.custom_rego_dir` to a checked-out policy repository:

```yaml
policies:
  custom_rego_dir: /path/to/shared-policies/terraform
```

### Bundle Hash

The policy engine computes a SHA-256 hash over all loaded policy names and content. This hash is:
- Included in approval tokens (prevents applying with stale policies)
- Displayed via `palisade policy list`
- Verified during `palisade apply` (see [Approval Workflow](approval-workflow.md))
