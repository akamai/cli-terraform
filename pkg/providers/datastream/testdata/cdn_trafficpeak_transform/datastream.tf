terraform {
  required_providers {
    akamai = {
      source  = "akamai/akamai"
      version = ">= 12.1.0"
    }
  }
  required_version = ">= 1.0"
}

provider "akamai" {
  edgerc         = var.edgerc_path
  config_section = var.config_section
}

resource "akamai_datastream" "stream_12345" {
  stream_name         = "my stream"
  active              = true
  contract_id         = "1-ABCDE"
  group_id            = "98765"
  properties          = ["222", "111"]
  dataset_fields      = [1002, 1000, 1001]
  collect_midgress    = true
  sampling_percentage = 100
  notification_emails = ["b@example.com", "a@example.com"]

  delivery_configuration {
    field_delimiter = "SPACE"
    format          = "STRUCTURED"
    frequency {
      interval_in_secs = 30
    }
  }

  trafficpeak_connector {
    authentication_type = "BASIC"
    compress_logs       = true
    content_type        = "application/json"
    display_name        = "tp"
    endpoint            = var.datastream_endpoint
    user_name           = var.datastream_user_name
    password            = var.datastream_password
  }
}
