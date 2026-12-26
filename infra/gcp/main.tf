resource "google_project_service" "apis" {
  for_each = toset([
    "pubsub.googleapis.com",
    "fcm.googleapis.com",
    "iamcredentials.googleapis.com",
    "sqladmin.googleapis.com",
    "secretmanager.googleapis.com",
    "artifactregistry.googleapis.com",
    "servicenetworking.googleapis.com"
  ])
  service            = each.value
  disable_on_destroy = false
}

resource "google_pubsub_topic" "relay_events" {
  name                       = "zyvor-revati-events"
  message_retention_duration = "604800s"
  depends_on                 = [google_project_service.apis]
}
resource "google_pubsub_topic" "revati_dlq" {
  name                       = "zyvor-revati-dlq"
  message_retention_duration = "1209600s"
  depends_on                 = [google_project_service.apis]
}

resource "google_artifact_registry_repository" "revati" {
  location      = var.region
  repository_id = "zyvor"
  format        = "DOCKER"
  depends_on    = [google_project_service.apis]
}

resource "google_compute_global_address" "private_service_range" {
  count         = var.enable_cloud_sql ? 1 : 0
  name          = "revati-sql-private-range"
  purpose       = "VPC_PEERING"
  address_type  = "INTERNAL"
  prefix_length = 16
  network       = var.vpc_network
  depends_on    = [google_project_service.apis]
}

resource "google_service_networking_connection" "private_vpc" {
  count                   = var.enable_cloud_sql ? 1 : 0
  network                 = var.vpc_network
  service                 = "servicenetworking.googleapis.com"
  reserved_peering_ranges = [google_compute_global_address.private_service_range[0].name]
  depends_on              = [google_project_service.apis]
}

resource "random_password" "db_password" {
  count   = var.enable_cloud_sql ? 1 : 0
  length  = 24
  special = false
}

resource "google_sql_database_instance" "revati" {
  count            = var.enable_cloud_sql ? 1 : 0
  name             = "zyvor-revati"
  database_version = "POSTGRES_16"
  region           = var.region
  depends_on       = [google_service_networking_connection.private_vpc]

  settings {
    tier              = var.cloud_sql_tier
    availability_type = var.cloud_sql_ha ? "REGIONAL" : "ZONAL"
    ip_configuration {
      ipv4_enabled    = false
      private_network = var.vpc_network
    }
    backup_configuration {
      enabled                        = true
      point_in_time_recovery_enabled = true
    }
  }

  deletion_protection = true
}

resource "google_sql_database" "revati" {
  count    = var.enable_cloud_sql ? 1 : 0
  name     = "revati"
  instance = google_sql_database_instance.revati[0].name
}

resource "google_sql_user" "revati" {
  count    = var.enable_cloud_sql ? 1 : 0
  name     = "revati"
  instance = google_sql_database_instance.revati[0].name
  password = random_password.db_password[0].result
}

resource "google_secret_manager_secret" "database_url" {
  count     = var.enable_cloud_sql ? 1 : 0
  secret_id = "revati-database-url"
  replication {
    auto {}
  }
  depends_on = [google_project_service.apis]
}

resource "google_secret_manager_secret_version" "database_url" {
  count       = var.enable_cloud_sql ? 1 : 0
  secret      = google_secret_manager_secret.database_url[0].id
  secret_data = "postgres://revati:${random_password.db_password[0].result}@${google_sql_database_instance.revati[0].private_ip_address}:5432/revati?sslmode=require"
}

resource "google_secret_manager_secret" "jwt_secret" {
  secret_id = "revati-jwt-secret"
  replication {
    auto {}
  }
  depends_on = [google_project_service.apis]
}

resource "google_secret_manager_secret_version" "jwt_secret" {
  secret      = google_secret_manager_secret.jwt_secret.id
  secret_data = var.jwt_secret
}

resource "google_service_account" "revati" {
  account_id   = "revati-runtime"
  display_name = "Zyvor Revati GKE runtime"
}

resource "google_project_iam_member" "pubsub_publish" {
  project = var.project_id
  role    = "roles/pubsub.publisher"
  member  = "serviceAccount:${google_service_account.revati.email}"
}
resource "google_project_iam_member" "fcm_send" {
  project = var.project_id
  role    = "roles/firebasecloudmessaging.admin"
  member  = "serviceAccount:${google_service_account.revati.email}"
}
resource "google_project_iam_member" "secret_accessor" {
  project = var.project_id
  role    = "roles/secretmanager.secretAccessor"
  member  = "serviceAccount:${google_service_account.revati.email}"
}
resource "google_project_iam_member" "artifact_reader" {
  project = var.project_id
  role    = "roles/artifactregistry.reader"
  member  = "serviceAccount:${google_service_account.revati.email}"
}

resource "google_service_account_iam_member" "gke_workload_identity" {
  service_account_id = google_service_account.revati.name
  role               = "roles/iam.workloadIdentityUser"
  member             = "serviceAccount:${var.project_id}.svc.id.goog[${var.namespace}/${var.kubernetes_service_account}]"
}
