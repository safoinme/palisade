package palisade.terraform

import rego.v1

_database_types := {
	"aws_rds_instance",
	"aws_rds_cluster",
	"aws_db_instance",
	"aws_dynamodb_table",
	"aws_docdb_cluster",
}

approve contains msg if {
	some rc in input.resource_changes
	rc.type in _database_types
	rc.change.actions[_] == "delete"
	msg := sprintf("Deletion of database resource '%s' (%s) requires approval", [rc.address, rc.type])
}
