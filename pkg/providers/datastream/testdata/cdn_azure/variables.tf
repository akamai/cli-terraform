variable "edgerc_path" {
  type    = string
  default = "~/.edgerc"
}

variable "config_section" {
  type    = string
  default = "default"
}

variable "datastream_access_key" {
  description = "The access key of the Azure Storage account."
  type        = string
  sensitive   = true
}
