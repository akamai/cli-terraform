terraform {
  required_providers {
    akamai = {
      source  = "akamai/akamai"
      version = ">= 12.0.0"
    }
  }
  required_version = ">= 1.0"
}

provider "akamai" {
  edgerc         = var.edgerc_path
  config_section = var.config_section
}

resource "akamai_datastream" "stream_12345" {
  stream_name              = "dm-stream"
  active                   = false
  delivery_manager_support = true
  properties               = ["333"]
  environments             = [9001, 9002]
  dataset_fields           = [1000, 2010]
  latency_profile          = "COMPLETENESS"
  sampling_percentage      = 50
  notification_emails      = ["ops@example.com"]

  delivery_configuration {
    format = "JSON"
    frequency {
      interval_in_secs = 60
    }
    upload_file_prefix = ""
  }

  gcs_connector {
    bucket               = "gcs-bucket"
    display_name         = "gcs logs"
    private_key          = var.datastream_private_key
    project_id           = "my-project"
    service_account_name = "sa@my-project.iam.gserviceaccount.com"
  }
}
