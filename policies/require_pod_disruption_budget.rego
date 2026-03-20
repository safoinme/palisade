package palisade.terraform

import rego.v1

# Warn when creating Deployments or StatefulSets with replicas > 1 but no
# PodDisruptionBudget exists in the same plan.

_scalable_types_terraform := {
	"kubernetes_deployment",
	"kubernetes_deployment_v1",
	"kubernetes_stateful_set",
	"kubernetes_stateful_set_v1",
}

_scalable_types_normalized := {
	"Deployment",
	"StatefulSet",
}

_pdb_types_terraform := {
	"kubernetes_pod_disruption_budget",
	"kubernetes_pod_disruption_budget_v1",
}

_pdb_types_normalized := {
	"PodDisruptionBudget",
}

warn contains msg if {
	some rc in input.resource_changes
	_is_scalable(rc)
	_rpdb_actions_include_create_or_update(rc)
	after := _rpdb_after(rc)
	replicas := object.get(object.get(after, "spec", {}), "replicas", 1)
	replicas > 1
	not _plan_has_pdb
	msg := sprintf("Resource '%s' has %d replicas but no PodDisruptionBudget found in the plan", [rc.address, replicas])
}

_plan_has_pdb if {
	some rc in input.resource_changes
	_is_pdb(rc)
}

_is_scalable(rc) if {
	not input.tool
	rc.type in _scalable_types_terraform
}

_is_scalable(rc) if {
	input.tool
	rc.type in _scalable_types_normalized
}

_is_pdb(rc) if {
	not input.tool
	rc.type in _pdb_types_terraform
}

_is_pdb(rc) if {
	input.tool
	rc.type in _pdb_types_normalized
}

_rpdb_actions_include_create_or_update(rc) if {
	not input.tool
	rc.change.actions[_] in ["create", "update"]
}

_rpdb_actions_include_create_or_update(rc) if {
	input.tool
	rc.action in ["create", "update"]
}

_rpdb_after(rc) := rc.change.after if {
	not input.tool
}

_rpdb_after(rc) := rc.after if {
	input.tool
}
