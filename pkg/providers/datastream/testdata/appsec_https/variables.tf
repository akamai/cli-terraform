variable "edgerc_path" {
  type    = string
  default = "~/.edgerc"
}

variable "config_section" {
  type    = string
  default = "default"
}

variable "datastream_user_name" {
  description = "The user name for basic authentication with the HTTPS endpoint."
  type        = string
  sensitive   = true
}

variable "datastream_password" {
  description = "The password for basic authentication with the HTTPS endpoint."
  type        = string
  sensitive   = true
}

variable "datastream_ca_cert" {
  description = "The certification authority (CA) certificate used to verify the destination's certificate."
  type        = string
  sensitive   = true
  default     = null
}

variable "datastream_client_cert" {
  description = "The client certificate for mTLS authentication with the destination."
  type        = string
  sensitive   = true
}

variable "datastream_client_key" {
  description = "The client private key for mTLS authentication with the destination."
  type        = string
  sensitive   = true
}
