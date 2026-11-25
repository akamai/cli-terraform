variable "edgerc_path" {
  type    = string
  default = "~/.edgerc"
}

variable "config_section" {
  type    = string
  default = "default"
}

variable "stream_700_access_key" {
  description = "The access key identifier of the Amazon S3 bucket."
  type        = string
  sensitive   = true
}

variable "stream_700_secret_access_key" {
  description = "The secret access key of the Amazon S3 bucket."
  type        = string
  sensitive   = true
}
