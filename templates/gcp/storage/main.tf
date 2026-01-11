resource "google_storage_bucket" "default" {
  name     = var.storage_name
  location = "US"
}
