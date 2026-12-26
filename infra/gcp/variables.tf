variable "project_id" { type = string }
variable "region" { type = string; default = "asia-south1" }
variable "namespace" { type = string; default = "zyvor-revati" }
variable "kubernetes_service_account" { type = string; default = "revati" }
variable "vpc_network" {
  type        = string
  description = "VPC self link or name for Cloud SQL private IP"
  default     = "default"
}
variable "enable_cloud_sql" {
  type    = bool
  default = true
}
variable "cloud_sql_tier" {
  type    = string
  default = "db-custom-2-7680"
}
variable "cloud_sql_ha" {
  type    = bool
  default = true
}
variable "jwt_secret" {
  type      = string
  sensitive = true
  description = "Revati session signing secret stored in Secret Manager"
}
