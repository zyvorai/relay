output "revati_service_account" { value = google_service_account.revati.email }
output "pubsub_topic" { value = google_pubsub_topic.relay_events.name }
output "artifact_registry" { value = google_artifact_registry_repository.revati.name }
output "artifact_registry_url" {
  value = "${var.region}-docker.pkg.dev/${var.project_id}/${google_artifact_registry_repository.revati.repository_id}"
}
output "cloud_sql_connection_name" {
  value = var.enable_cloud_sql ? google_sql_database_instance.revati[0].connection_name : ""
}
output "cloud_sql_private_ip" {
  value = var.enable_cloud_sql ? google_sql_database_instance.revati[0].private_ip_address : ""
}
output "database_url_secret" {
  value = var.enable_cloud_sql ? google_secret_manager_secret.database_url[0].secret_id : ""
}
output "jwt_secret_id" { value = google_secret_manager_secret.jwt_secret.secret_id }
