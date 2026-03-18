package palisade.terraform

import rego.v1

warn contains msg if {
	change_count := count(input.resource_changes)
	change_count > 10
	msg := sprintf("Plan modifies %d resources; review for potential cost impact", [change_count])
}
