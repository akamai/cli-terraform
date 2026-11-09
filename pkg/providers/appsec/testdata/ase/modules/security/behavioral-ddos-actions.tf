// Behavioral DDoS Actions - default_policy
resource "akamai_appsec_behavioral_ddos_action" "default_policy_test_bde_profile" {
  config_id                  = local.config_id
  security_policy_id         = akamai_appsec_security_policy.default_policy.security_policy_id
  behavioral_ddos_profile_id = akamai_appsec_behavioral_ddos_profile.test_bde_profile.behavioral_ddos_profile_id
  action                     = "alert"
}
resource "akamai_appsec_behavioral_ddos_action" "default_policy_bde_advanced_profile" {
  config_id                  = local.config_id
  security_policy_id         = akamai_appsec_security_policy.default_policy.security_policy_id
  behavioral_ddos_profile_id = akamai_appsec_behavioral_ddos_profile.bde_advanced_profile.behavioral_ddos_profile_id
  action                     = "deny"
}
