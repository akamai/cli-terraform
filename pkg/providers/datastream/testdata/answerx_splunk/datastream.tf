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
  stream_name         = "my stream"
  active              = true
  log_type            = "ANSWERX"
  contract_id         = "1-ABCDE"
  group_id            = "98765"
  service_ids         = [5, 3]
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

  splunk_connector {
    compress_logs         = true
    display_name          = "splunk"
    endpoint              = "https://splunk.example.com:8088/services/collector/raw"
    event_collector_token = var.datastream_event_collector_token
  }
}
