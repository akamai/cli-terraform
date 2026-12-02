variable "edgerc_path" {
  type    = string
  default = "~/.edgerc"
}

variable "config_section" {
  type    = string
  default = "default"
}

variable "datastream_user_name" {
  description = "The user name of the Elasticsearch account."
  type        = string
  sensitive   = true
}

variable "datastream_password" {
  description = "The password of the Elasticsearch account."
  type        = string
  sensitive   = true
}
