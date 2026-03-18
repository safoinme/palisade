package palisade.terraform

import rego.v1

deny contains msg if {
	some rc in input.resource_changes
	rc.type == "aws_iam_policy"
	rc.change.actions[_] in ["create", "update"]
	policy_doc := rc.change.after.policy
	doc := json.unmarshal(policy_doc)
	some stmt in doc.Statement
	stmt.Action == "*"
	msg := sprintf("IAM policy '%s' contains Action: '*'; wildcard actions are blocked", [rc.address])
}

deny contains msg if {
	some rc in input.resource_changes
	rc.type == "aws_iam_policy"
	rc.change.actions[_] in ["create", "update"]
	policy_doc := rc.change.after.policy
	doc := json.unmarshal(policy_doc)
	some stmt in doc.Statement
	stmt.Principal == "*"
	msg := sprintf("IAM policy '%s' contains Principal: '*'; wildcard principals are blocked", [rc.address])
}
