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
  active                   = true
  delivery_manager_support = true
  environments             = [9001]
  dataset_fields           = [1000]
  websocket_dataset_fields = [3001, 1000]
  collect_midgress         = true
  sampling_percentage      = 50
  notification_emails      = ["ops@example.com"]

  delivery_configuration {
    field_delimiter = "SPACE"
    format          = "STRUCTURED"
    frequency {
      interval_in_secs = 60
    }
  }

  new_relic_connector {
    auth_token   = var.datastream_auth_token
    content_type = "application/json"
    display_name = "new relic"
    endpoint     = "https://log-api.newrelic.com/log/v1"
  }
}
