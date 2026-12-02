variable "edgerc_path" {
  type    = string
  default = "~/.edgerc"
}

variable "config_section" {
  type    = string
  default = "default"
}

variable "stream_100_private_key" {
  description = "The private key of the Google Cloud Storage service account."
  type        = string
  sensitive   = true
}

variable "stream_200_private_key" {
  description = "The private key of the Google Cloud Storage service account."
  type        = string
  sensitive   = true
}

variable "stream_500_private_key" {
  description = "The private key of the Google Cloud Storage service account."
  type        = string
  sensitive   = true
}

variable "stream_900_endpoint" {
  description = "The TrafficPeak endpoint with its ingest token, in the https://tp.example.com/ingest/event?table=t&transform=default&token=<token> format."
  type        = string
  sensitive   = true
}

variable "stream_900_user_name" {
  description = "The user name for basic authentication with TrafficPeak."
  type        = string
  sensitive   = true
}

variable "stream_900_password" {
  description = "The password for basic authentication with TrafficPeak."
  type        = string
  sensitive   = true
}

variable "stream_1000_access_key" {
  description = "The access key identifier of the Amazon S3 bucket."
  type        = string
  sensitive   = true
}

variable "stream_1000_secret_access_key" {
  description = "The secret access key of the Amazon S3 bucket."
  type        = string
  sensitive   = true
}

variable "stream_300_api_token" {
  description = "The API token of the Dynatrace environment."
  type        = string
  sensitive   = true
}

variable "stream_400_access_key" {
  description = "The access key identifier of the Amazon S3 bucket."
  type        = string
  sensitive   = true
}

variable "stream_400_secret_access_key" {
  description = "The secret access key of the Amazon S3 bucket."
  type        = string
  sensitive   = true
}
