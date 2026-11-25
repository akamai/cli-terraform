variable "edgerc_path" {
  type    = string
  default = "~/.edgerc"
}

variable "config_section" {
  type    = string
  default = "default"
}

variable "stream_7_api_token" {
  description = "The API token of the Dynatrace environment."
  type        = string
  sensitive   = true
}
