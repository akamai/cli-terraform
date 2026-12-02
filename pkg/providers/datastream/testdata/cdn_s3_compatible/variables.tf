variable "edgerc_path" {
  type    = string
  default = "~/.edgerc"
}

variable "config_section" {
  type    = string
  default = "default"
}

variable "datastream_access_key" {
  description = "The access key identifier of the S3-compatible bucket."
  type        = string
  sensitive   = true
}

variable "datastream_secret_access_key" {
  description = "The secret access key of the S3-compatible bucket."
  type        = string
  sensitive   = true
}
