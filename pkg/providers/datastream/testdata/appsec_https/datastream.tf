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
  stream_name     = "1-appsec"
  active          = false
  log_type        = "APPSEC"
  contract_id     = "1-ABCDE"
  group_id        = "98765"
  app_sec_configs = [77, 66]

  delivery_configuration {
    format = "JSON"
    frequency {
      interval_in_secs = 60
    }
  }

  https_connector {
    authentication_type = "BASIC"
    compress_logs       = false
    content_type        = "application/json"
    display_name        = "https"
    endpoint            = "https://logs.example.com/ingest"
    user_name           = var.datastream_user_name
    password            = var.datastream_password
    custom_header_name  = "X-Source"
    custom_header_value = "akamai"
    tls_hostname        = "logs.example.com"
    ca_cert             = var.datastream_ca_cert
    client_cert         = var.datastream_client_cert
    client_key          = var.datastream_client_key
  }
}
