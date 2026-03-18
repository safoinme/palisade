# Contributing to Palisade

Thank you for your interest in contributing to Palisade! Palisade is an infrastructure change guardian that helps AI agents safely manage Terraform operations through policy-as-code, blast radius scoring, and approval workflows.

We welcome contributions of all kinds: bug fixes, new policies, new features, documentation improvements, and more.

## Development Setup

### Prerequisites

- **Go 1.23+** (the module requires Go 1.25, but 1.23+ will work for most development)
- **OPA CLI** for policy testing (`brew install opa` or [download](https://www.openpolicyagent.org/docs/latest/#running-opa))
- **Terraform** (optional, for end-to-end testing)
- **Git**

### Clone and Build

```bash
git clone https://github.com/palisade-dev/palisade.git
cd palisade
go build ./cmd/palisade/
```

### Running Tests

```bash
# Run all Go tests
go test ./...

# Run OPA policy tests
opa test policies/ -v

# Run a specific package's tests
go test ./pkg/policy/...
```

## Project Structure

```
cmd/palisade/       CLI entry point and command definitions
internal/config/    Configuration loading, defaults, and validation
pkg/
  analyze/          Terraform plan parsing and blast radius scoring
  audit/            Audit logging, token generation, and event store
  decide/           Decision engine (approve/deny/escalate)
  execute/          Terraform command execution and sandboxing
  intercept/        PATH shim and hook-based command interception
  mcp/              MCP (Model Context Protocol) server for AI agents
  models/           Core data types (operations, policies, approvals, etc.)
  policy/           OPA policy engine and policy loader
policies/           Built-in Rego policies and test data
skills/             Claude Code / Codex skill definitions
```

## How to Add a New Built-in Policy

1. Create a new `.rego` file in `policies/`:
   ```bash
   touch policies/my_new_policy.rego
   ```

2. Define your policy using the `palisade.deny` or `palisade.warn` rule set:
   ```rego
   package palisade

   deny[msg] {
       # your policy logic here
       msg := "descriptive denial message"
   }
   ```

3. Add test data under `policies/testdata/` with a realistic `plan.json`.

4. Add test cases in `policies/policy_test.rego`:
   ```rego
   test_my_new_policy {
       # test that your policy fires correctly
   }
   ```

5. Run the policy tests:
   ```bash
   opa test policies/ -v
   ```

## How to Add a New CLI Command

1. Create a new file in `cmd/palisade/` (e.g., `mycommand.go`).

2. Define a constructor function following the existing pattern:
   ```go
   func newMyCommandCmd() *cobra.Command {
       cmd := &cobra.Command{
           Use:   "mycommand",
           Short: "One-line description",
           RunE: func(cmd *cobra.Command, args []string) error {
               // implementation
               return nil
           },
       }
       return cmd
   }
   ```

3. Register the command in `cmd/palisade/main.go` by adding it to the `rootCmd.AddCommand(...)` call.

4. Add tests in `cmd/palisade/main_test.go` or a dedicated test file.

## Code Style

- Run `gofmt` on all code (or use `goimports`)
- Run `go vet ./...` before submitting
- Follow standard [Go conventions](https://go.dev/doc/effective_go)
- Keep functions focused and reasonably sized
- Use meaningful variable and function names
- Handle errors explicitly; do not discard them

## Pull Request Process

1. **Fork** the repository and create a feature branch from `main`:
   ```bash
   git checkout -b feature/my-change
   ```

2. **Make your changes** with clear, focused commits.

3. **Test** your changes:
   ```bash
   go test ./...
   go vet ./...
   opa test policies/ -v
   ```

4. **Push** your branch and open a Pull Request against `main`.

5. Fill out the PR template with a description, type of change, and testing done.

6. A maintainer will review your PR. Address any feedback and keep your branch up to date with `main`.

## Issue Reporting

- Use the [bug report template](.github/ISSUE_TEMPLATE/bug_report.md) for bugs
- Use the [feature request template](.github/ISSUE_TEMPLATE/feature_request.md) for new ideas
- Search existing issues before creating a new one
- Include Palisade version, OS, and relevant configuration details

## Commit Message Conventions

Use clear, descriptive commit messages:

```
<type>: <short summary>

<optional body>
```

Types: `feat`, `fix`, `docs`, `test`, `refactor`, `chore`, `policy`

Examples:
```
feat: add require_encryption policy for EBS volumes
fix: handle empty plan JSON without panic
docs: update README with MCP server setup
policy: tighten block_wildcard_iam to check conditions
```

## License

By contributing to Palisade, you agree that your contributions will be licensed under the [Apache License 2.0](LICENSE).
