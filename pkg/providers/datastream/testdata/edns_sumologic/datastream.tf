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
  stream_name         = "edns"
  active              = true
  log_type            = "EDNS"
  contract_id         = "1-ABCDE"
  group_id            = "98765"
  zones               = ["example.com", "example.net"]
  dataset_fields      = [1002, 1000, 1001]
  sampling_percentage = 100
  notification_emails = ["b@example.com", "a@example.com"]

  delivery_configuration {
    field_delimiter = "SPACE"
    format          = "STRUCTURED"
    frequency {
      interval_in_secs = 30
    }
  }

  sumologic_connector {
    collector_code = var.datastream_collector_code
    compress_logs  = true
    content_type   = "application/json"
    display_name   = "sumo"
    endpoint       = "https://endpoint.collection.sumologic.com/receiver/v1/http"
  }
}
