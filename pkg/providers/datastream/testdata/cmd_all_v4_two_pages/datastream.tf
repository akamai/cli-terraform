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

resource "akamai_datastream" "stream_777" {
  stream_name              = "page two stream"
  active                   = true
  delivery_manager_support = true
  environments             = [9002]
  dataset_fields           = [1000, 1002]
  sampling_percentage      = 100

  delivery_configuration {
    format = "JSON"
    frequency {
      interval_in_secs = 30
    }
  }

  s3_connector {
    access_key        = var.stream_777_access_key
    bucket            = "b"
    display_name      = "s3"
    path              = "p"
    region            = "us-east-1"
    secret_access_key = var.stream_777_secret_access_key
  }
}

resource "akamai_datastream" "stream_12345" {
  stream_name              = "cli stream"
  active                   = true
  delivery_manager_support = true
  properties               = ["111"]
  environments             = [9001]
  dataset_fields           = [1000, 1002]
  sampling_percentage      = 100

  delivery_configuration {
    format = "JSON"
    frequency {
      interval_in_secs = 30
    }
  }

  s3_connector {
    access_key        = var.stream_12345_access_key
    bucket            = "b"
    display_name      = "s3"
    path              = "p"
    region            = "us-east-1"
    secret_access_key = var.stream_12345_secret_access_key
  }
}
