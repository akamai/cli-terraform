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

resource "akamai_datastream" "stream_7" {
  stream_name    = "gtm stream"
  active         = false
  log_type       = "GTM"
  contract_id    = "1-ABCDE"
  group_id       = "98765"
  gtm_properties = ["www"]
  dataset_fields = [3000]

  delivery_configuration {
    format = "JSON"
    frequency {
      interval_in_secs = 60
    }
  }

  dynatrace_connector {
    api_token    = var.stream_7_api_token
    display_name = "dt"
    endpoint     = "https://dt.example.com/api/v2/logs/ingest"
  }
}
