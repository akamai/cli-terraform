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

resource "akamai_datastream" "stream_200" {
  stream_name         = "cdn"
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
    upload_file_prefix = "logs"
  }

  s3_connector {
    access_key        = var.stream_200_access_key
    bucket            = "my-bucket"
    display_name      = "s3 \"logs\""
    path              = "log/edgelogs"
    region            = "us-east-1"
    secret_access_key = var.stream_200_secret_access_key
  }
}
