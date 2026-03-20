terraform {
  required_providers {
    google = {
      source  = "hashicorp/google"
      version = "~> 5.0"
    }
  }
}

provider "google" {
  project = "my-project-id"
  region  = "us-central1"
}

resource "google_compute_instance" "example" {
  name         = "palisade-example-vm"
  machine_type = "e2-medium"
  zone         = "us-central1-a"

  boot_disk {
    initialize_params {
      image = "debian-cloud/debian-12"
    }
  }

  network_interface {
    network = "default"
  }

  service_account {
    email  = "custom-sa@my-project-id.iam.gserviceaccount.com"
    scopes = ["cloud-platform"]
  }

  labels = {
    environment = "demo"
    team        = "platform"
  }
}

resource "google_storage_bucket" "example" {
  name     = "palisade-example-bucket"
  location = "US"

  uniform_bucket_level_access = true

  labels = {
    environment = "demo"
    team        = "platform"
  }
}

resource "google_sql_database_instance" "example" {
  name             = "palisade-example-sql"
  database_version = "POSTGRES_15"
  region           = "us-central1"

  settings {
    tier = "db-f1-micro"

    user_labels = {
      environment = "demo"
      team        = "platform"
    }
  }
}
