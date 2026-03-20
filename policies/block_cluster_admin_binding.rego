package palisade.terraform

import rego.v1

# Deny ClusterRoleBindings that reference the "cluster-admin" ClusterRole.
# Supports both terraform-style plans and normalized (kubectl) plans.

deny contains msg if {
	some rc in input.resource_changes
	_is_cluster_role_binding(rc)
	_bcab_actions_include_create_or_update(rc)
	after := _bcab_after(rc)
	after.roleRef.name == "cluster-admin"
	msg := sprintf("ClusterRoleBinding '%s' references the cluster-admin role; this is blocked", [rc.address])
}

_is_cluster_role_binding(rc) if {
	not input.tool
	rc.type == "kubernetes_cluster_role_binding"
}

_is_cluster_role_binding(rc) if {
	not input.tool
	rc.type == "kubernetes_cluster_role_binding_v1"
}

_is_cluster_role_binding(rc) if {
	input.tool
	rc.type == "ClusterRoleBinding"
}

_bcab_actions_include_create_or_update(rc) if {
	not input.tool
	rc.change.actions[_] in ["create", "update"]
}

_bcab_actions_include_create_or_update(rc) if {
	input.tool
	rc.action in ["create", "update"]
}

_bcab_after(rc) := rc.change.after if {
	not input.tool
}

_bcab_after(rc) := rc.after if {
	input.tool
}
