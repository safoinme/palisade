package palisade.terraform

import rego.v1

_azure_database_types := {
	"azurerm_mssql_database",
	"azurerm_cosmosdb_account",
	"azurerm_postgresql_flexible_server",
	"azurerm_postgresql_server",
}

approve contains msg if {
	some rc in input.resource_changes
	rc.type in _azure_database_types
	rc.change.actions[_] == "delete"
	msg := sprintf("Deletion of Azure database resource '%s' (%s) requires approval", [rc.address, rc.type])
}
