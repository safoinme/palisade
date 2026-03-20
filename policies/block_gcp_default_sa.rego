package palisade.terraform

import rego.v1

deny contains msg if {
	some rc in input.resource_changes
	rc.type == "google_compute_instance"
	rc.change.actions[_] in ["create", "update"]
	some sa in rc.change.after.service_account
	contains(sa.email, "compute@developer.gserviceaccount.com")
	msg := sprintf("Compute instance '%s' uses the default service account; custom service accounts are required", [rc.address])
}
