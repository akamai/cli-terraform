variable "edgerc_path" {
  type    = string
  default = "/non/default/path/.edgerc"
}

variable "config_section" {
  type    = string
  default = "other-section"
}

variable "datastream_access_key" {
  description = "The access key identifier of the Amazon S3 bucket."
  type        = string
  sensitive   = true
}

variable "datastream_secret_access_key" {
  description = "The secret access key of the Amazon S3 bucket."
  type        = string
  sensitive   = true
}
