variable "edgerc_path" {
  type    = string
  default = "~/.edgerc"
}

variable "config_section" {
  type    = string
  default = "default"
}

variable "datastream_event_collector_token" {
  description = "The HTTP Event Collector token of the Splunk account."
  type        = string
  sensitive   = true
}
