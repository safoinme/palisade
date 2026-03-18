package palisade.terraform

import rego.v1

_vpc_types := {
	"aws_vpc",
	"aws_subnet",
}

approve contains msg if {
	some rc in input.resource_changes
	rc.type in _vpc_types
	rc.change.actions[_] == "delete"
	msg := sprintf("Deletion of networking resource '%s' (%s) requires approval", [rc.address, rc.type])
}
