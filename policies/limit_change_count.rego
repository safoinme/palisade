package palisade.terraform

import rego.v1

default _change_count_threshold := 20

_change_count_threshold := data.config.change_count_threshold if {
	data.config.change_count_threshold
}

approve contains msg if {
	change_count := count(input.resource_changes)
	change_count > _change_count_threshold
	msg := sprintf("Plan contains %d resource changes, exceeding threshold of %d; requires approval", [change_count, _change_count_threshold])
}
