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
  stream_name         = "gtm"
  active              = true
  log_type            = "GTM"
  contract_id         = "1-ABCDE"
  group_id            = "98765"
  gtm_properties      = ["www", "api"]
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

  elasticsearch_connector {
    display_name = "elastic"
    endpoint     = "https://elastic.example.com/_bulk"
    index_name   = "akamai"
    user_name    = var.datastream_user_name
    password     = var.datastream_password
  }
}
