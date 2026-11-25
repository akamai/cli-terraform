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

resource "akamai_datastream" "stream_700" {
  stream_name         = "ew"
  active              = true
  log_type            = "EDGEWORKERS"
  contract_id         = "1-ABCDE"
  group_id            = "98765"
  collect_midgress    = true
  sampling_percentage = 100
  notification_emails = ["b@example.com", "a@example.com"]

  delivery_configuration {
    field_delimiter = "SPACE"
    format          = "STRUCTURED"
    frequency {
      interval_in_secs = 30
    }
    upload_file_prefix = "logs"
  }

  s3_connector {
    access_key        = var.stream_700_access_key
    bucket            = "my-bucket"
    display_name      = "s3 \"logs\""
    path              = "log/edgelogs"
    region            = "us-east-1"
    secret_access_key = var.stream_700_secret_access_key
  }
}
