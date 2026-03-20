# Contributing to Palisade

Thank you for your interest in contributing to Palisade! Palisade is an infrastructure change guardian that helps AI agents safely manage infrastructure operations through policy-as-code, blast radius scoring, and approval workflows.

## Development Setup

### Prerequisites

- **Go 1.25+**
- **OPA CLI** for policy testing (`brew install opa` or [download](https://www.openpolicyagent.org/docs/latest/#running-opa))
- **Terraform** (optional, for end-to-end testing)
- **kubectl** (optional, for Kubernetes end-to-end testing)

### Clone and Build

```bash
git clone https://github.com/safoinme/palisade.git
cd palisade
make build
```

### Running Tests

```bash
# All tests
make test

# With coverage
make test-coverage

# Policy tests
make policy-test

# Lint
make lint

# Vet
make vet
```

## Project Structure

```
cmd/palisade/       CLI entry point and command definitions
internal/config/    Configuration loading, defaults, and validation
pkg/
  analyze/          Plan parsing and blast radius scoring
  audit/            Audit logging, token generation, and event store
  decide/           Decision engine (ALLOW/REVIEW/BLOCK)
  execute/          Terraform command execution and sandboxing
  intercept/        PATH shim and hook-based command interception
  mcp/              MCP server for AI agents (8 tools)
  models/           Core data types (operations, policies, approvals)
  policy/           OPA policy engine and policy loader
  signing/          Signing key resolution and generation
  tool/             Tool abstraction layer (terraform, kubectl)
policies/           Built-in Rego policies (24 policies) and test data
examples/           Example projects (terraform, kubectl, azure, gcp)
test/e2e/           End-to-end integration tests
docs/               Documentation
```

## Adding a New Tool

Palisade uses a `Tool` interface (`pkg/tool/tool.go`) for multi-tool support:

1. Create `pkg/tool/<toolname>.go` implementing `Tool` interface
2. Create `pkg/tool/<toolname>_test.go` with unit tests
3. Register in `cmd/palisade/plan.go` `buildRegistry()` and `pkg/mcp/server.go`
4. Add intercept rules in `pkg/intercept/hook.go` and `shim.go`
5. Add MCP tools in `pkg/mcp/tools.go` and handlers
6. Add config in `internal/config/config.go` and defaults
7. Write Rego policies in `policies/`

## Writing Policies

Policies use `package palisade.terraform` with Rego v1:

```rego
package palisade.terraform
import rego.v1

# deny = hard block
deny contains msg if {
    some rc in input.resource_changes
    # your condition
    msg := sprintf("reason: %s", [rc.address])
}

# approve = requires approval
approve contains msg if { ... }

# warn = informational
warn contains msg if { ... }
```

Input format:
- **Terraform**: `input.resource_changes[].type`, `.change.actions`, `.change.after`
- **Kubectl**: `input.resource_changes[].resource_type`, `.action`, `.after`
- `input.tool` identifies the tool (`"terraform"` or `"kubectl"`)

## Code Style

- Immutable data patterns (return new objects, don't mutate)
- Small files (200-400 lines typical, 800 max)
- Functions under 50 lines
- Explicit error handling at every level
- Run `go vet ./...` before submitting

## Pull Request Process

1. Fork and create a feature branch from `main`
2. Make changes with clear, focused commits
3. Test: `make test && make vet && make policy-test`
4. Push and open a PR against `main`

## Commit Messages

```
<type>: <short summary>
```

Types: `feat`, `fix`, `docs`, `test`, `refactor`, `chore`, `policy`

## License

Contributions are licensed under the [Apache License 2.0](LICENSE).
