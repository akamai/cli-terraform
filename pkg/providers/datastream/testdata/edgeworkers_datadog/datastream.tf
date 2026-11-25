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
  stream_name         = "ew"
  active              = true
  log_type            = "EDGEWORKERS"
  contract_id         = "1-ABCDE"
  group_id            = "98765"
  sampling_percentage = 100
  notification_emails = ["b@example.com", "a@example.com"]

  delivery_configuration {
    field_delimiter = "SPACE"
    format          = "STRUCTURED"
    frequency {
      interval_in_secs = 30
    }
  }

  datadog_connector {
    auth_token    = var.datastream_auth_token
    compress_logs = false
    display_name  = "datadog"
    endpoint      = "https://http-intake.logs.datadoghq.com/v1/input"
    service       = "edge"
    tags          = "env:prod"
  }
}
