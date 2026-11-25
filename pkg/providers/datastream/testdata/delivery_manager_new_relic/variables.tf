variable "edgerc_path" {
  type    = string
  default = "~/.edgerc"
}

variable "config_section" {
  type    = string
  default = "default"
}

variable "datastream_auth_token" {
  description = "The API key of the New Relic account."
  type        = string
  sensitive   = true
}
