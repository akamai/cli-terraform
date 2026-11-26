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

resource "akamai_datastream" "stream_100" {
  stream_name              = "dm stream"
  active                   = false
  delivery_manager_support = true
  properties               = ["333"]
  environments             = [9001, 9002]
  dataset_fields           = [1000, 2010]
  sampling_percentage      = 50
  notification_emails      = ["ops@example.com"]

  delivery_configuration {
    format = "JSON"
    frequency {
      interval_in_secs = 60
    }
    upload_file_prefix = ""
  }

  gcs_connector {
    bucket               = "gcs-bucket"
    display_name         = "gcs logs"
    private_key          = var.stream_100_private_key
    project_id           = "my-project"
    service_account_name = "sa@my-project.iam.gserviceaccount.com"
  }
}

resource "akamai_datastream" "stream_200" {
  stream_name              = "cdn: one"
  active                   = false
  delivery_manager_support = true
  properties               = ["333"]
  environments             = [9001, 9002]
  dataset_fields           = [1000, 2010]
  sampling_percentage      = 50
  notification_emails      = ["ops@example.com"]

  delivery_configuration {
    format = "JSON"
    frequency {
      interval_in_secs = 60
    }
    upload_file_prefix = ""
  }

  gcs_connector {
    bucket               = "gcs-bucket"
    display_name         = "gcs logs"
    private_key          = var.stream_200_private_key
    project_id           = "my-project"
    service_account_name = "sa@my-project.iam.gserviceaccount.com"
  }
}

resource "akamai_datastream" "stream_500" {
  stream_name              = "v4 only"
  active                   = false
  delivery_manager_support = true
  properties               = ["333"]
  environments             = [9001, 9002]
  dataset_fields           = [1000, 2010]
  sampling_percentage      = 50
  notification_emails      = ["ops@example.com"]

  delivery_configuration {
    format = "JSON"
    frequency {
      interval_in_secs = 60
    }
    upload_file_prefix = ""
  }

  gcs_connector {
    bucket               = "gcs-bucket"
    display_name         = "gcs logs"
    private_key          = var.stream_500_private_key
    project_id           = "my-project"
    service_account_name = "sa@my-project.iam.gserviceaccount.com"
  }
}

resource "akamai_datastream" "stream_900" {
  stream_name              = "trafficpeak"
  active                   = false
  delivery_manager_support = true
  properties               = ["333"]
  environments             = [9001, 9002]
  dataset_fields           = [1000, 2010]
  sampling_percentage      = 50
  notification_emails      = ["ops@example.com"]

  delivery_configuration {
    format = "JSON"
    frequency {
      interval_in_secs = 60
    }
  }

  trafficpeak_connector {
    authentication_type = "BASIC"
    compress_logs       = true
    content_type        = "application/json"
    display_name        = "tp"
    endpoint            = var.stream_900_endpoint
    user_name           = var.stream_900_user_name
    password            = var.stream_900_password
  }
}

resource "akamai_datastream" "stream_1000" {
  stream_name         = "v3 only"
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
    access_key        = var.stream_1000_access_key
    bucket            = "my-bucket"
    display_name      = "s3 \"logs\""
    path              = "log/edgelogs"
    region            = "us-east-1"
    secret_access_key = var.stream_1000_secret_access_key
  }
}

resource "akamai_datastream" "stream_300" {
  stream_name         = "appsec"
  active              = true
  log_type            = "APPSEC"
  contract_id         = "1-ABCDE"
  group_id            = "98765"
  app_sec_configs     = [7]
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

  dynatrace_connector {
    api_token    = var.stream_300_api_token
    display_name = "dt"
    endpoint     = "https://dt.example.com/api/v2/logs/ingest"
  }
}

resource "akamai_datastream" "stream_400" {
  stream_name         = "cdn: one"
  active              = true
  log_type            = "GTM"
  contract_id         = "1-ABCDE"
  group_id            = "98765"
  gtm_properties      = ["www"]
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
    access_key        = var.stream_400_access_key
    bucket            = "my-bucket"
    display_name      = "s3 \"logs\""
    path              = "log/edgelogs"
    region            = "us-east-1"
    secret_access_key = var.stream_400_secret_access_key
  }
}
