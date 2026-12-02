variable "edgerc_path" {
  type    = string
  default = "~/.edgerc"
}

variable "config_section" {
  type    = string
  default = "default"
}

variable "datastream_endpoint" {
  description = "The TrafficPeak endpoint with its ingest token, in the https://tp.example.com/ingest/event?table=logs&transform=default&token=<token> format."
  type        = string
  sensitive   = true
}

variable "datastream_user_name" {
  description = "The user name for basic authentication with TrafficPeak."
  type        = string
  sensitive   = true
}

variable "datastream_password" {
  description = "The password for basic authentication with TrafficPeak."
  type        = string
  sensitive   = true
}
