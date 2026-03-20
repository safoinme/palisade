package palisade.terraform

import rego.v1

approve contains msg if {
	some rc in input.resource_changes
	rc.type == "google_sql_database_instance"
	rc.change.actions[_] == "delete"
	msg := sprintf("Deletion of Cloud SQL instance '%s' requires approval", [rc.address])
}
