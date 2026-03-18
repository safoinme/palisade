package palisade.terraform

import rego.v1

deny contains msg if {
	some rc in input.resource_changes
	rc.type == "aws_s3_bucket"
	rc.change.actions[_] in ["create", "update"]
	rc.change.after.acl in ["public-read", "public-read-write", "authenticated-read"]
	msg := sprintf("S3 bucket '%s' has public ACL '%s'; public buckets are blocked", [rc.address, rc.change.after.acl])
}
