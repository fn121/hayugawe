provider "neon" {}

resource "neon_project" "this" {
  name = var.project
}
