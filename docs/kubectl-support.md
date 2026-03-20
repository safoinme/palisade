# kubectl Support

Palisade v0.1.0 adds kubectl as a first-class supported tool alongside Terraform/OpenTofu.

## How It Works

1. **Detection**: Palisade auto-detects kubectl projects by looking for YAML files with `apiVersion:` and `kind:` fields, or `kustomization.yaml`.

2. **Dry-Run Plan**: `palisade plan --tool kubectl --dir ./manifests` runs `kubectl apply --dry-run=server -o json` to produce a plan without modifying the cluster.

3. **Blast Radius**: Resources are scored using Kubernetes-specific weights (e.g., Namespace: 8.0, StatefulSet: 5.0, Deployment: 3.0).

4. **Policy Evaluation**: All 24 built-in policies evaluate the plan. Kubernetes-specific policies check for privileged containers, cluster-admin bindings, namespace deletions, etc.

5. **Decision**: Same ALLOW/REVIEW/BLOCK logic as Terraform.

## Configuration

```yaml
kubectl:
  enabled: true
  binary_path: kubectl
  context: ""        # K8s context (default: current)
  namespace: default
  dry_run_mode: server  # "server" or "client"
  resource_weights:
    Namespace: 8.0
    StatefulSet: 5.0
    PersistentVolumeClaim: 5.0
    Deployment: 3.0
    Service: 3.0
    ClusterRole: 4.0
    ClusterRoleBinding: 4.0
```

## CLI Usage

```bash
# Auto-detect tool
palisade plan --dir ./k8s-manifests

# Explicit tool selection
palisade plan --tool kubectl --dir ./k8s-manifests

# JSON output
palisade plan --tool kubectl --dir ./k8s-manifests --json
```

## MCP Tools

- `kubectl_plan` — Run dry-run and analyze (read-only)
- `kubectl_apply` — Apply approved changes (destructive)

## Kubernetes Policies

| Policy | Type | Description |
|--------|------|-------------|
| `block_cluster_admin_binding` | deny | Blocks ClusterRoleBindings referencing cluster-admin |
| `block_privileged_containers` | deny | Blocks privileged containers |
| `block_namespace_deletion` | approve | Requires approval for namespace deletions |
| `block_statefulset_deletion` | approve | Requires approval for StatefulSet deletions |
| `require_resource_limits` | warn | Warns on containers without CPU/memory limits |
| `require_pod_disruption_budget` | warn | Warns on Deployments/StatefulSets without PDB |

## Agent Integration

Works with all agent hook modes (Claude Code, Codex, PATH shims):

```bash
# Claude Code hook intercepts:
kubectl apply → denied, redirects to palisade
kubectl delete → denied, redirects to palisade
kubectl get → allowed (read-only)
```
