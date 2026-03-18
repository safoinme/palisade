package palisade.terraform_test

import rego.v1

import data.palisade.terraform

# ============================================================
# Tests against plan_safe_create.json
# A clean plan: 2 creates, private ACL, encrypted, tagged
# ============================================================

test_safe_create_no_deny if {
	plan := data.testdata.plan_safe_create
	result := terraform.deny with input as plan
	count(result) == 0
}

test_safe_create_no_approve if {
	plan := data.testdata.plan_safe_create
	result := terraform.approve with input as plan
	count(result) == 0
}

test_safe_create_no_encryption_warn if {
	plan := data.testdata.plan_safe_create
	warns := terraform.warn with input as plan
		with data.config.required_tags as ["team", "environment"]
	# Should not have encryption warnings since both resources are encrypted
	encryption_warns := {w | some w in warns; contains(w, "encryption")}
	count(encryption_warns) == 0
}

test_safe_create_no_tag_warn if {
	plan := data.testdata.plan_safe_create
	warns := terraform.warn with input as plan
		with data.config.required_tags as ["team", "environment"]
	tag_warns := {w | some w in warns; contains(w, "missing required tag")}
	count(tag_warns) == 0
}

# ============================================================
# Tests against plan_risky_delete.json
# Deletes an RDS instance + creates 2 DB instances
# ============================================================

test_risky_delete_no_deny if {
	plan := data.testdata.plan_risky_delete
	result := terraform.deny with input as plan
	count(result) == 0
}

test_risky_delete_has_approve if {
	plan := data.testdata.plan_risky_delete
	result := terraform.approve with input as plan
	count(result) > 0
}

test_risky_delete_approves_rds_deletion if {
	plan := data.testdata.plan_risky_delete
	result := terraform.approve with input as plan
	some msg in result
	contains(msg, "legacy_db")
	contains(msg, "requires approval")
}

# ============================================================
# Tests against plan_blocked_wildcard.json
# Creates an IAM policy with Action: "*"
# ============================================================

test_blocked_wildcard_has_deny if {
	plan := data.testdata.plan_blocked_wildcard
	result := terraform.deny with input as plan
	count(result) > 0
}

test_blocked_wildcard_denies_wildcard_action if {
	plan := data.testdata.plan_blocked_wildcard
	result := terraform.deny with input as plan
	some msg in result
	contains(msg, "Action: '*'")
}

# ============================================================
# Unit tests for block_public_s3
# ============================================================

test_public_s3_denied if {
	result := terraform.deny with input as {"resource_changes": [{
		"address": "aws_s3_bucket.public",
		"type": "aws_s3_bucket",
		"name": "public",
		"change": {"actions": ["create"], "before": null, "after": {"acl": "public-read"}},
	}]}
	count(result) > 0
	some msg in result
	contains(msg, "public ACL")
}

test_private_s3_allowed if {
	result := terraform.deny with input as {"resource_changes": [{
		"address": "aws_s3_bucket.private",
		"type": "aws_s3_bucket",
		"name": "private",
		"change": {"actions": ["create"], "before": null, "after": {"acl": "private"}},
	}]}
	count(result) == 0
}

test_public_read_write_s3_denied if {
	result := terraform.deny with input as {"resource_changes": [{
		"address": "aws_s3_bucket.open",
		"type": "aws_s3_bucket",
		"name": "open",
		"change": {"actions": ["create"], "before": null, "after": {"acl": "public-read-write"}},
	}]}
	count(result) > 0
}

# ============================================================
# Unit tests for block_wildcard_iam
# ============================================================

test_wildcard_iam_action_denied if {
	result := terraform.deny with input as {"resource_changes": [{
		"address": "aws_iam_policy.bad",
		"type": "aws_iam_policy",
		"name": "bad",
		"change": {
			"actions": ["create"],
			"before": null,
			"after": {"policy": "{\"Version\":\"2012-10-17\",\"Statement\":[{\"Effect\":\"Allow\",\"Action\":\"*\",\"Resource\":\"*\"}]}"},
		},
	}]}
	count(result) > 0
}

test_specific_iam_action_allowed if {
	result := terraform.deny with input as {"resource_changes": [{
		"address": "aws_iam_policy.good",
		"type": "aws_iam_policy",
		"name": "good",
		"change": {
			"actions": ["create"],
			"before": null,
			"after": {"policy": "{\"Version\":\"2012-10-17\",\"Statement\":[{\"Effect\":\"Allow\",\"Action\":\"s3:GetObject\",\"Resource\":\"arn:aws:s3:::my-bucket/*\"}]}"},
		},
	}]}
	count(result) == 0
}

# ============================================================
# Unit tests for block_database_deletion
# ============================================================

test_rds_delete_requires_approval if {
	result := terraform.approve with input as {"resource_changes": [{
		"address": "aws_rds_instance.main",
		"type": "aws_rds_instance",
		"name": "main",
		"change": {"actions": ["delete"], "before": {"identifier": "main-db"}, "after": null},
	}]}
	count(result) > 0
}

test_dynamodb_delete_requires_approval if {
	result := terraform.approve with input as {"resource_changes": [{
		"address": "aws_dynamodb_table.users",
		"type": "aws_dynamodb_table",
		"name": "users",
		"change": {"actions": ["delete"], "before": {"name": "users-table"}, "after": null},
	}]}
	count(result) > 0
}

test_rds_create_no_approval if {
	result := terraform.approve with input as {"resource_changes": [{
		"address": "aws_rds_instance.new",
		"type": "aws_rds_instance",
		"name": "new",
		"change": {"actions": ["create"], "before": null, "after": {"identifier": "new-db", "storage_encrypted": true}},
	}]}
	# Filter to only database-related approvals
	db_approvals := {msg | some msg in result; contains(msg, "database resource")}
	count(db_approvals) == 0
}

# ============================================================
# Unit tests for block_vpc_deletion
# ============================================================

test_vpc_delete_requires_approval if {
	result := terraform.approve with input as {"resource_changes": [{
		"address": "aws_vpc.main",
		"type": "aws_vpc",
		"name": "main",
		"change": {"actions": ["delete"], "before": {"cidr_block": "10.0.0.0/16"}, "after": null},
	}]}
	count(result) > 0
}

test_subnet_delete_requires_approval if {
	result := terraform.approve with input as {"resource_changes": [{
		"address": "aws_subnet.private",
		"type": "aws_subnet",
		"name": "private",
		"change": {"actions": ["delete"], "before": {"cidr_block": "10.0.1.0/24"}, "after": null},
	}]}
	count(result) > 0
}

# ============================================================
# Unit tests for limit_change_count
# ============================================================

test_many_changes_requires_approval if {
	changes := [rc |
		some i in numbers.range(1, 21)
		rc := {
			"address": sprintf("aws_s3_bucket.bucket_%d", [i]),
			"type": "aws_s3_bucket",
			"name": sprintf("bucket_%d", [i]),
			"change": {"actions": ["create"], "before": null, "after": {"acl": "private"}},
		}
	]
	result := terraform.approve with input as {"resource_changes": changes}
	limit_msgs := {msg | some msg in result; contains(msg, "exceeding threshold")}
	count(limit_msgs) > 0
}

test_few_changes_no_approval if {
	result := terraform.approve with input as {"resource_changes": [{
		"address": "aws_s3_bucket.one",
		"type": "aws_s3_bucket",
		"name": "one",
		"change": {"actions": ["create"], "before": null, "after": {"acl": "private"}},
	}]}
	limit_msgs := {msg | some msg in result; contains(msg, "exceeding threshold")}
	count(limit_msgs) == 0
}

# ============================================================
# Unit tests for block_security_group_widen
# ============================================================

test_sg_open_ingress_requires_approval if {
	result := terraform.approve with input as {"resource_changes": [{
		"address": "aws_security_group.web",
		"type": "aws_security_group",
		"name": "web",
		"change": {
			"actions": ["create"],
			"before": null,
			"after": {
				"ingress": [{"from_port": 443, "to_port": 443, "protocol": "tcp", "cidr_blocks": ["0.0.0.0/0"]}],
			},
		},
	}]}
	sg_msgs := {msg | some msg in result; contains(msg, "0.0.0.0/0")}
	count(sg_msgs) > 0
}

test_sg_restricted_ingress_no_approval if {
	result := terraform.approve with input as {"resource_changes": [{
		"address": "aws_security_group.internal",
		"type": "aws_security_group",
		"name": "internal",
		"change": {
			"actions": ["create"],
			"before": null,
			"after": {
				"ingress": [{"from_port": 443, "to_port": 443, "protocol": "tcp", "cidr_blocks": ["10.0.0.0/8"]}],
			},
		},
	}]}
	sg_msgs := {msg | some msg in result; contains(msg, "0.0.0.0/0")}
	count(sg_msgs) == 0
}

test_sg_ipv6_open_ingress_requires_approval if {
	result := terraform.approve with input as {"resource_changes": [{
		"address": "aws_security_group.web_v6",
		"type": "aws_security_group",
		"name": "web_v6",
		"change": {
			"actions": ["create"],
			"before": null,
			"after": {
				"ingress": [{"from_port": 80, "to_port": 80, "protocol": "tcp", "ipv6_cidr_blocks": ["::/0"]}],
			},
		},
	}]}
	sg_msgs := {msg | some msg in result; contains(msg, "::/0")}
	count(sg_msgs) > 0
}

# ============================================================
# Unit tests for require_encryption
# ============================================================

test_unencrypted_s3_warns if {
	result := terraform.warn with input as {"resource_changes": [{
		"address": "aws_s3_bucket.plain",
		"type": "aws_s3_bucket",
		"name": "plain",
		"change": {"actions": ["create"], "before": null, "after": {"acl": "private"}},
	}]}
	enc_warns := {w | some w in result; contains(w, "encryption")}
	count(enc_warns) > 0
}

test_encrypted_s3_no_warn if {
	result := terraform.warn with input as {"resource_changes": [{
		"address": "aws_s3_bucket.encrypted",
		"type": "aws_s3_bucket",
		"name": "encrypted",
		"change": {
			"actions": ["create"],
			"before": null,
			"after": {
				"acl": "private",
				"server_side_encryption_configuration": [{"rule": [{"apply_server_side_encryption_by_default": [{"sse_algorithm": "AES256"}]}]}],
			},
		},
	}]}
	enc_warns := {w | some w in result; contains(w, "encryption")}
	count(enc_warns) == 0
}

test_unencrypted_rds_warns if {
	result := terraform.warn with input as {"resource_changes": [{
		"address": "aws_db_instance.plain",
		"type": "aws_db_instance",
		"name": "plain",
		"change": {
			"actions": ["create"],
			"before": null,
			"after": {"identifier": "plain-db", "storage_encrypted": false},
		},
	}]}
	enc_warns := {w | some w in result; contains(w, "encryption")}
	count(enc_warns) > 0
}

test_unencrypted_ebs_warns if {
	result := terraform.warn with input as {"resource_changes": [{
		"address": "aws_ebs_volume.plain",
		"type": "aws_ebs_volume",
		"name": "plain",
		"change": {
			"actions": ["create"],
			"before": null,
			"after": {"availability_zone": "us-east-1a", "size": 100, "encrypted": false},
		},
	}]}
	enc_warns := {w | some w in result; contains(w, "encryption")}
	count(enc_warns) > 0
}

# ============================================================
# Unit tests for require_tags
# ============================================================

test_missing_tags_warns if {
	result := terraform.warn with input as {"resource_changes": [{
		"address": "aws_s3_bucket.no_tags",
		"type": "aws_s3_bucket",
		"name": "no_tags",
		"change": {"actions": ["create"], "before": null, "after": {"acl": "private"}},
	}]}
		with data.config.required_tags as ["team", "environment"]
	tag_warns := {w | some w in result; contains(w, "missing required tag")}
	count(tag_warns) == 2
}

test_present_tags_no_warn if {
	result := terraform.warn with input as {"resource_changes": [{
		"address": "aws_s3_bucket.tagged",
		"type": "aws_s3_bucket",
		"name": "tagged",
		"change": {
			"actions": ["create"],
			"before": null,
			"after": {"acl": "private", "tags": {"team": "platform", "environment": "prod"}},
		},
	}]}
		with data.config.required_tags as ["team", "environment"]
	tag_warns := {w | some w in result; contains(w, "missing required tag")}
	count(tag_warns) == 0
}

# ============================================================
# Unit tests for require_naming_convention
# ============================================================

test_bad_name_warns if {
	result := terraform.warn with input as {"resource_changes": [{
		"address": "aws_s3_bucket.MyBucket",
		"type": "aws_s3_bucket",
		"name": "MyBucket",
		"change": {"actions": ["create"], "before": null, "after": {"acl": "private"}},
	}]}
	name_warns := {w | some w in result; contains(w, "snake_case")}
	count(name_warns) > 0
}

test_good_name_no_warn if {
	result := terraform.warn with input as {"resource_changes": [{
		"address": "aws_s3_bucket.my_bucket",
		"type": "aws_s3_bucket",
		"name": "my_bucket",
		"change": {"actions": ["create"], "before": null, "after": {"acl": "private"}},
	}]}
	name_warns := {w | some w in result; contains(w, "snake_case")}
	count(name_warns) == 0
}

# ============================================================
# Unit tests for warn_cost_spike
# ============================================================

test_many_resources_warns_cost if {
	changes := [rc |
		some i in numbers.range(1, 11)
		rc := {
			"address": sprintf("aws_instance.server_%d", [i]),
			"type": "aws_instance",
			"name": sprintf("server_%d", [i]),
			"change": {"actions": ["create"], "before": null, "after": {"instance_type": "t3.micro"}},
		}
	]
	result := terraform.warn with input as {"resource_changes": changes}
	cost_warns := {w | some w in result; contains(w, "cost impact")}
	count(cost_warns) > 0
}

test_few_resources_no_cost_warn if {
	result := terraform.warn with input as {"resource_changes": [{
		"address": "aws_instance.single",
		"type": "aws_instance",
		"name": "single",
		"change": {"actions": ["create"], "before": null, "after": {"instance_type": "t3.micro"}},
	}]}
	cost_warns := {w | some w in result; contains(w, "cost impact")}
	count(cost_warns) == 0
}
