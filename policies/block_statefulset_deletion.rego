package palisade.terraform

import rego.v1

# Require approval for StatefulSet deletions.
# Supports both terraform-style plans and normalized (kubectl) plans.

_statefulset_types_terraform := {
	"kubernetes_stateful_set",
	"kubernetes_stateful_set_v1",
}

approve contains msg if {
	some rc in input.resource_changes
	not input.tool
	rc.type in _statefulset_types_terraform
	rc.change.actions[_] == "delete"
	msg := sprintf("Deletion of StatefulSet '%s' requires approval", [rc.address])
}

approve contains msg if {
	some rc in input.resource_changes
	input.tool
	contains(rc.type, "StatefulSet")
	rc.action == "delete"
	msg := sprintf("Deletion of StatefulSet '%s' requires approval", [rc.address])
}
