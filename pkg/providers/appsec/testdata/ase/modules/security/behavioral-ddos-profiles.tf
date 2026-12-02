resource "akamai_appsec_behavioral_ddos_profile" "test_bde_profile" {
  config_id   = local.config_id
  name        = "test_bde_profile"
  sensitivity = "MODERATE"
  hostnames   = ["api.example.com"]
  bypass_conditions = [
    {
      type           = "NetworkListCondition"
      index          = 1
      positive_match = true
      check_ips      = "connecting"
      values         = ["146000_LIST"]
    },
    {
      type                 = "RequestHeaderCondition"
      index                = 2
      positive_match       = true
      names                = ["Accept", "Accept-Datetime"]
      name_wildcard        = true
      values               = ["/rg", "test"]
      value_case_sensitive = false
      value_wildcard       = true
    },
  ]
}
resource "akamai_appsec_behavioral_ddos_profile" "bde_advanced_profile" {
  config_id   = local.config_id
  name        = "bde_advanced_profile"
  sensitivity = "HIGH"
  description = "Advanced BDE profile"
  hostnames   = ["web.example.com", "api.example.com"]
  bypass_conditions = [
    {
      type                 = "RequestHeaderCondition"
      index                = 1
      positive_match       = false
      names                = ["Cache-Control"]
      name_wildcard        = false
      values               = ["no-cache"]
      value_case_sensitive = true
      value_wildcard       = false
    },
  ]
  exceptions = [
    {
      hosts = ["exclude.example.com"]
      paths = ["/health", "/status"]
    },
  ]
  sensitivity_overrides = [
    {
      host        = "legacy.example.com"
      path        = "/old-api"
      sensitivity = "LOW"
    },
  ]
  suspend = {
    from_date = "2026-12-01T00:00:00Z"
    to_date   = "2026-12-02T00:00:00Z"
    hostnames = ["web.example.com"]
  }
}
