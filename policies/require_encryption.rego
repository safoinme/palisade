package palisade.terraform

import rego.v1

warn contains msg if {
	some rc in input.resource_changes
	rc.type == "aws_s3_bucket"
	rc.change.actions[_] in ["create", "update"]
	not _has_s3_encryption(rc)
	msg := sprintf("S3 bucket '%s' does not have encryption configured", [rc.address])
}

_has_s3_encryption(rc) if {
	rc.change.after.server_side_encryption_configuration
	count(rc.change.after.server_side_encryption_configuration) > 0
}

warn contains msg if {
	some rc in input.resource_changes
	rc.type in {"aws_rds_instance", "aws_db_instance"}
	rc.change.actions[_] in ["create", "update"]
	not rc.change.after.storage_encrypted
	msg := sprintf("RDS instance '%s' does not have storage encryption enabled", [rc.address])
}

warn contains msg if {
	some rc in input.resource_changes
	rc.type == "aws_ebs_volume"
	rc.change.actions[_] in ["create", "update"]
	not rc.change.after.encrypted
	msg := sprintf("EBS volume '%s' does not have encryption enabled", [rc.address])
}
