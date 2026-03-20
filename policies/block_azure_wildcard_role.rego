package palisade.terraform

import rego.v1

_privileged_roles := {"Owner", "Contributor"}

deny contains msg if {
	some rc in input.resource_changes
	rc.type == "azurerm_role_assignment"
	rc.change.actions[_] in ["create", "update"]
	rc.change.after.role_definition_name in _privileged_roles
	_is_subscription_scope(rc.change.after.scope)
	msg := sprintf("Role assignment '%s' grants '%s' at subscription scope; broad subscription-level privileged roles are blocked", [rc.address, rc.change.after.role_definition_name])
}

_is_subscription_scope(scope) if {
	regex.match(`^/subscriptions/[^/]+$`, scope)
}
