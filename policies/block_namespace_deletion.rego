package palisade.terraform

import rego.v1

# Require approval for namespace deletions.
# Supports both terraform-style plans and normalized (kubectl) plans.

_namespace_types_terraform := {
	"kubernetes_namespace",
	"kubernetes_namespace_v1",
}

approve contains msg if {
	some rc in input.resource_changes
	not input.tool
	rc.type in _namespace_types_terraform
	rc.change.actions[_] == "delete"
	msg := sprintf("Deletion of Namespace '%s' requires approval", [rc.address])
}

approve contains msg if {
	some rc in input.resource_changes
	input.tool
	contains(rc.type, "Namespace")
	rc.action == "delete"
	msg := sprintf("Deletion of Namespace '%s' requires approval", [rc.address])
}
