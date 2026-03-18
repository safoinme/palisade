package palisade.terraform

import rego.v1

warn contains msg if {
	some required_tag in data.config.required_tags
	some rc in input.resource_changes
	rc.change.actions[_] in ["create", "update"]
	tags := object.get(rc.change.after, "tags", {})
	not tags[required_tag]
	msg := sprintf("Resource '%s' is missing required tag '%s'", [rc.address, required_tag])
}
