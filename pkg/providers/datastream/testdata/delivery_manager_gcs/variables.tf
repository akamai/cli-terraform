variable "edgerc_path" {
  type    = string
  default = "~/.edgerc"
}

variable "config_section" {
  type    = string
  default = "default"
}

variable "datastream_private_key" {
  description = "The private key of the Google Cloud Storage service account."
  type        = string
  sensitive   = true
}
