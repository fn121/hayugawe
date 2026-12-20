locals {
  frontend_name = "frontend"
}

resource "google_cloud_run_v2_service" "task" {
  name = "${var.service_name}-service"
  location = var.region
  ingress = "INGRESS_TRAFFIC_ALL"

  scaling {
    min_instance_count = 0
  }

  template {
    scaling {
      max_instance_count = 1
    }
    containers {
      image = "us-docker.pkg.dev/cloudrun/container/hello"

      resources {
        limits = {
          cpu    = "1"
          memory = "512Mi"
        }
      }
    }
  }

  # PENTING: Abaikan perubahan image agar tidak bentrok dengan deploy manual / CI/CD
  # important! ignore changes so hello run only once in first init
  lifecycle {
    ignore_changes = [
      template[0].containers[0].image,
      template[0].containers[0].env,
      client,
      client_version,
    ]
  }

  depends_on = [ google_project_service.task_api_run ]
}

resource "google_cloud_run_v2_service_iam_binding" "task" {
  name = google_cloud_run_v2_service.task.name
  location = google_cloud_run_v2_service.task.location
  role = "roles/run.invoker"
  members = [ "allUsers" ]
}

resource "google_cloud_run_v2_service" "auth" {
  name = "auth-service"
  location = var.region
  ingress = "INGRESS_TRAFFIC_ALL"

  scaling {
    min_instance_count = 0
  }

  template {
    scaling {
      max_instance_count = 1
    }
    containers {
      image = "us-docker.pkg.dev/cloudrun/container/hello"

      resources {
        limits = {
          cpu    = "1"
          memory = "512Mi"
        }
      }
    }
  }

  # PENTING: Abaikan perubahan image agar tidak bentrok dengan deploy manual / CI/CD
  # important! ignore changes so hello run only once in first init
  lifecycle {
    ignore_changes = [
      template[0].containers[0].image,
      template[0].containers[0].env,
      client,
      client_version,
    ]
  }

  # @TODO rename the api run to general
  depends_on = [ google_project_service.task_api_run ]
}

resource "google_cloud_run_v2_service_iam_binding" "auth" {
  name = google_cloud_run_v2_service.auth.name
  location = google_cloud_run_v2_service.auth.location
  role = "roles/run.invoker"
  members = [ "allUsers" ]
}

# frontend
resource "google_cloud_run_v2_service" "frontend" {
  name = "${local.frontend_name}-service"
  location = var.region
  ingress = "INGRESS_TRAFFIC_ALL"

  scaling {
    min_instance_count = 0
  }

  template {
    scaling {
      max_instance_count = 1
    }
    containers {
      image = "us-docker.pkg.dev/cloudrun/container/hello"

      # Set env API_URL to connect to backend
      env {
        name = "API_URL"
        value = google_cloud_run_v2_service.task.uri
      }

      env {
        name = "AUTH_API_URL"
        value = google_cloud_run_v2_service.auth.uri
      }

      resources {
        limits = {
          cpu    = "1"
          memory = "512Mi"
        }
      }
    }
  }

  # PENTING: Abaikan perubahan image agar tidak bentrok dengan deploy manual / CI/CD
  # important! ignore changes so hello run only once in first init
  lifecycle {
    ignore_changes = [
      template[0].containers[0].image,
      template[0].containers[0].env,
      client,
      client_version,
    ]
  }

  depends_on = [ google_project_service.task_api_run ]
}

resource "google_cloud_run_v2_service_iam_binding" "frontend" {
  name = google_cloud_run_v2_service.frontend.name
  location = google_cloud_run_v2_service.frontend.location
  role = "roles/run.invoker"
  members = [ "allUsers" ]
}