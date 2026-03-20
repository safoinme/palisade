package palisade.terraform

import rego.v1

warn contains msg if {
	some rc in input.resource_changes
	rc.type == "azurerm_app_service"
	rc.change.actions[_] in ["create", "update"]
	not rc.change.after.https_only
	msg := sprintf("App Service '%s' does not have https_only enabled", [rc.address])
}

warn contains msg if {
	some rc in input.resource_changes
	rc.type == "azurerm_storage_account"
	rc.change.actions[_] in ["create", "update"]
	not rc.change.after.enable_https_traffic_only
	msg := sprintf("Storage account '%s' does not have enable_https_traffic_only enabled", [rc.address])
}

warn contains msg if {
	some rc in input.resource_changes
	rc.type == "azurerm_function_app"
	rc.change.actions[_] in ["create", "update"]
	not rc.change.after.https_only
	msg := sprintf("Function App '%s' does not have https_only enabled", [rc.address])
}
