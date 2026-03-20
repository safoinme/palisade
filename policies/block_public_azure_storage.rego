package palisade.terraform

import rego.v1

deny contains msg if {
	some rc in input.resource_changes
	rc.type == "azurerm_storage_account"
	rc.change.actions[_] in ["create", "update"]
	rc.change.after.allow_blob_public_access == true
	msg := sprintf("Storage account '%s' has allow_blob_public_access enabled; public blob access is blocked", [rc.address])
}
