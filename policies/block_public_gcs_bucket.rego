package palisade.terraform

import rego.v1

_public_members := {"allUsers", "allAuthenticatedUsers"}

deny contains msg if {
	some rc in input.resource_changes
	rc.type == "google_storage_bucket_iam_member"
	rc.change.actions[_] in ["create", "update"]
	rc.change.after.member in _public_members
	msg := sprintf("GCS bucket IAM member '%s' grants access to '%s'; public GCS access is blocked", [rc.address, rc.change.after.member])
}

deny contains msg if {
	some rc in input.resource_changes
	rc.type == "google_storage_bucket_iam_binding"
	rc.change.actions[_] in ["create", "update"]
	some member in rc.change.after.members
	member in _public_members
	msg := sprintf("GCS bucket IAM binding '%s' grants access to '%s'; public GCS access is blocked", [rc.address, member])
}
