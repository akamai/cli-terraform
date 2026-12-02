variable "edgerc_path" {
  type    = string
  default = "~/.edgerc"
}

variable "config_section" {
  type    = string
  default = "default"
}

variable "datastream_collector_code" {
  description = "The collector code of the Sumo Logic HTTP source."
  type        = string
  sensitive   = true
}
