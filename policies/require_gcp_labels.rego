package palisade.terraform

import rego.v1

warn contains msg if {
	some rc in input.resource_changes
	startswith(rc.type, "google_")
	rc.change.actions[_] in ["create", "update"]
	not rc.change.after.labels
	msg := sprintf("GCP resource '%s' (%s) has no labels; labels are recommended for all GCP resources", [rc.address, rc.type])
}
