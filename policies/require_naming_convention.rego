package palisade.terraform

import rego.v1

warn contains msg if {
	some rc in input.resource_changes
	rc.change.actions[_] in ["create", "update"]
	not regex.match(`^[a-z][a-z0-9_]*$`, rc.name)
	msg := sprintf("Resource '%s' name '%s' does not follow snake_case convention", [rc.address, rc.name])
}
