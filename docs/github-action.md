# GitHub Action

Palisade provides a GitHub Action for secondary CI visibility and enforcement in pull requests. It uses the same core engine as the CLI and MCP surfaces, but it is not the primary v1 launch path.

## Quick Start

```yaml
name: Infrastructure Review
on:
  pull_request:
    paths:
      - "terraform/**"
      - "k8s/**"

jobs:
  palisade:
    runs-on: ubuntu-latest
    permissions:
      pull-requests: write
      contents: read
    steps:
      - uses: actions/checkout@v4
      - uses: safoinme/palisade@v0.1.0
        with:
          working-dir: terraform/
```

## Inputs

| Input | Required | Default | Description |
|-------|----------|---------|-------------|
| `version` | No | `latest` | Palisade version to install |
| `working-dir` | No | `.` | Directory with infrastructure code |
| `tool` | No | auto-detect | Tool to use (`terraform`, `kubectl`) |
| `config` | No | | Path to `.palisade.yaml` |
| `policy-dir` | No | | Path to custom Rego policies |
| `comment` | No | `true` | Post PR comment with analysis |

## Outputs

| Output | Description |
|--------|-------------|
| `decision` | `ALLOW`, `REVIEW`, or `BLOCK` |
| `blast-radius-score` | Score from 0-100 |
| `operation-id` | Operation ID for approval |

## Behavior

1. Installs the Palisade binary
2. Runs `palisade plan --json` in the working directory
3. Posts a PR comment with risk analysis (score, policies, decision)
4. Sets outputs for downstream steps
5. **Fails the check** if decision is `BLOCK`
6. Labels the PR (`low-risk`, `needs-review`, `blocked`)

The action is best used to surface the same local decision in review, not as a replacement for local CLI + PATH shim enforcement.

## Examples

### Multi-Directory

```yaml
strategy:
  matrix:
    dir: [terraform/staging, terraform/production, k8s/manifests]
steps:
  - uses: safoinme/palisade@v0.1.0
    with:
      working-dir: ${{ matrix.dir }}
```

### Require Approval for Production

```yaml
- uses: safoinme/palisade@v0.1.0
  id: review
  with:
    working-dir: terraform/production
- name: Block if not approved
  if: steps.review.outputs.decision == 'REVIEW'
  run: |
    echo "::warning::Production changes require manual approval"
    echo "Operation ID: ${{ steps.review.outputs.operation-id }}"
```
