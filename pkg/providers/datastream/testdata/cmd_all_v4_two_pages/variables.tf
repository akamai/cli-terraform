variable "edgerc_path" {
  type    = string
  default = "~/.edgerc"
}

variable "config_section" {
  type    = string
  default = "default"
}

variable "stream_777_access_key" {
  description = "The access key identifier of the Amazon S3 bucket."
  type        = string
  sensitive   = true
}

variable "stream_777_secret_access_key" {
  description = "The secret access key of the Amazon S3 bucket."
  type        = string
  sensitive   = true
}

variable "stream_12345_access_key" {
  description = "The access key identifier of the Amazon S3 bucket."
  type        = string
  sensitive   = true
}

variable "stream_12345_secret_access_key" {
  description = "The secret access key of the Amazon S3 bucket."
  type        = string
  sensitive   = true
}
