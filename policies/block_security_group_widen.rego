package palisade.terraform

import rego.v1

approve contains msg if {
	some rc in input.resource_changes
	rc.type == "aws_security_group"
	rc.change.actions[_] in ["create", "update"]
	some ingress in rc.change.after.ingress
	some cidr in ingress.cidr_blocks
	cidr == "0.0.0.0/0"
	msg := sprintf("Security group '%s' allows ingress from 0.0.0.0/0; requires approval", [rc.address])
}

approve contains msg if {
	some rc in input.resource_changes
	rc.type == "aws_security_group"
	rc.change.actions[_] in ["create", "update"]
	some ingress in rc.change.after.ingress
	some cidr in ingress.ipv6_cidr_blocks
	cidr == "::/0"
	msg := sprintf("Security group '%s' allows ingress from ::/0; requires approval", [rc.address])
}

approve contains msg if {
	some rc in input.resource_changes
	rc.type == "aws_security_group_rule"
	rc.change.actions[_] in ["create", "update"]
	rc.change.after.type == "ingress"
	some cidr in rc.change.after.cidr_blocks
	cidr == "0.0.0.0/0"
	msg := sprintf("Security group rule '%s' allows ingress from 0.0.0.0/0; requires approval", [rc.address])
}

approve contains msg if {
	some rc in input.resource_changes
	rc.type == "aws_security_group_rule"
	rc.change.actions[_] in ["create", "update"]
	rc.change.after.type == "ingress"
	some cidr in rc.change.after.ipv6_cidr_blocks
	cidr == "::/0"
	msg := sprintf("Security group rule '%s' allows ingress from ::/0; requires approval", [rc.address])
}
