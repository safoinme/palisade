terraform {
  required_providers {
    azurerm = {
      source  = "hashicorp/azurerm"
      version = "~> 3.0"
    }
  }
}

provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "example" {
  name     = "palisade-example-rg"
  location = "East US"

  tags = {
    environment = "demo"
    team        = "platform"
  }
}

resource "azurerm_storage_account" "example" {
  name                     = "palisadeexamplestorage"
  resource_group_name      = azurerm_resource_group.example.name
  location                 = azurerm_resource_group.example.location
  account_tier             = "Standard"
  account_replication_type = "LRS"

  allow_blob_public_access  = false
  enable_https_traffic_only = true

  tags = {
    environment = "demo"
    team        = "platform"
  }
}

resource "azurerm_mssql_database" "example" {
  name      = "palisade-example-db"
  server_id = "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/palisade-example-rg/providers/Microsoft.Sql/servers/example"
  sku_name  = "S0"

  tags = {
    environment = "demo"
    team        = "platform"
  }
}
