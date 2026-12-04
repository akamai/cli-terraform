# RELEASE NOTES

## X.XX.X (Month XX, XXXX)

### FEATURES/ENHANCEMENTS:
























### BUG FIXES:

* AppSec
  * Fixed `export-appsec` failing for accounts without Behavioral DDoS (BDE) access. When the BDE API returns `403 Forbidden`, BDE export is now skipped, the same as when BDE is not enabled (`404`), and the rest of the security configuration is exported.




















## 3.3.0 (Dec 2, 2026)

### FEATURES/ENHANCEMENTS:

* General
  * Updated various dependencies.
  * Migrated Terraform to version `1.16.7`.

* AppSec
  * Added Behavioral DDoS (BDE) export support to `create-appsec`. The generated Terraform configuration now includes `akamai_appsec_behavioral_ddos_profile` and `akamai_appsec_behavioral_ddos_action` resources, with full support for all profile fields including `bypass_conditions`, `exceptions`, `sensitivity_overrides`, and `suspend`.

* DataStream (Beta)
  * Added the `export-datastream` command to export the `akamai_datastream` Terraform configuration and import script of DataStream streams. See the README for details. You can:
    * Export a single stream by its ID for a supported log type and destination.
    * Export all streams into one configuration with `--all-streams`, optionally limited to a log type with `--log-type` or a group with `--group-id`.
    * Export `CDN` streams with Delivery Manager environments, managed with `delivery_manager_support`.

### BUG FIXES:

* PAPI
  * Fixed the export of properties with hostnames using legacy Cloud Certificates.

## 3.2.0 (Nov 4, 2026)

### FEATURES/ENHANCEMENTS:

* General
  * Migrated the CLI framework from `urfave/cli` v2 to v3.

* Cloud Certificates (Beta)
  * Added the `export-cloudcertificate` command to export `akamai_cloudcertificates_lineage` resources and, optionally, `akamai_cloudcertificates_upload`, and `akamai_cloudcertificates_activation` resources for a provided lineage name.

* PAPI
  * Updated CCM hostname exports to use the current `ccm_cert_id` attribute instead of the legacy RSA/ECDSA `ccm_certificates` block. Added a warning when attempting to export a property with a legacy CCM certificate.
  * Added support for the new rule format [`v2026-09-30`](https://techdocs.akamai.com/terraform/docs/rule-format-changes#v2026-09-30). Compared to the previous rule format, the `downloadNotification` behavior is no longer supported.

### BUG FIXES:

* IAM
  * Fixed `export-iam` to omit the `secondary_email` attribute from the generated `akamai_iam_user` resource when the API doesn't return a secondary email, instead of exporting an empty string ([I#699](https://github.com/akamai/terraform-provider-akamai/issues/699)).

## 3.1.0 (Sep 30, 2026)

### FEATURES/ENHANCEMENTS:

* General
  * Migrated to Go `1.26`.
  * Adopted toolchain Go `1.26.8`.
  * Updated various dependencies.

* AppSec
  * Added the `akamai_appsec_rapid_rules` resource to the `export-appsec` command.

* Cloud Certificates (Beta)
  * Removed support for the legacy Cloud Certificates API. The `export-cloudcertificate` command and related resources have been removed. Support for the current Cloud Certificates API will be added in a future release.

* PAPI
  * Removed the `zero_trust` behavior from the `v2026-06-09` and `v2026-07-21` rule formats.

## 3.0.0 (Sep 10, 2026)

### BREAKING CHANGES:

* DNS
  * Replaced error variables `ErrZoneNamesRetrievalFailed` and `ErrZoneNameTypesRetrievalFailed` with `ErrRecordSetNamesRetrievalFailed` and `ErrRecordSetTypesRetrievalFailed`.

### FEATURES/ENHANCEMENTS:

* AppSec
  * Replaced `akamai_botman_bot_analytics_cookie` with `akamai_botman_bot_analytics_settings` resource to the `export-appsec` command.

* Appsec (Beta)
  * Added the `akamai_appsec_advanced_settings_url_evasion_defense` resource to the `export-appsec` command.
  * Added the `akamai_appsec_waf_ai_rules` resource to the `appsec-export` command.

* ClientLists
  * Added export of the `version` attribute in the `akamai_clientlist_activation` resource after change in schema.

* DNS
  * Added export of the `multi_provider_dnssec` field in the `akamai_dns_zone` resource with `enabled` and `webhook` fields, matching the resource schema.

* PAPI
  * Added support for the new rule format [`v2026-07-21`](https://techdocs.akamai.com/terraform/docs/rule-format-changes#v2026-07-21).

### BUG FIXES:

* CPS
  * Updated `akamai_cps_dv_enrollment` and `akamai_cps_third_party_enrollment` exports: 
    replaced `network_configuration.clone_dns_names` with `network_configuration.enable_for_all_sans` and `network_configuration.dns_names`.

## 2.12.0 (Jul 29, 2026)

### FEATURES/ENHANCEMENTS:

* Cloud Certificates (Beta)
  * Added support for exporting the `geo_class` field in the `akamai_cloudcertificates_certificate` resource.

### BUG FIXES:

* Appsec
  * Fixed the drift issue of field `request_body_inspection_limit_override` for the `akamai_appsec_advanced_settings_request_body` resource.

* GTM
  * Fixed a typo in the `liveness_test` block for the `akamai_gtm_property` resource which was preventing export of `error_penalty` values.

* PAPI
  * Fixed issue that exporting a property which Enhanced-TLS edge hostname has missing `certificateID` field (e.g. in Secure by Default flow), would fail processing ([#107](https://github.com/akamai/cli-terraform/issues/107)).

## 2.11.0 (Jul 1, 2026)

### FEATURES/ENHANCEMENTS:

* General
  * Updated various dependencies.
  * Migrated Terraform to version `1.15.5`.

* ClientLists
  * Added support for the `REQUEST_HEADER_NAME_VALUE` client list type.

* PAPI
  * Changed the `enabled` option name to `enable` in the `optimize_text_streaming` behavior within the `v2026-01-09` and `v2026-02-16` rule formats. This is not a breaking change, since the `optimize_text_streaming` behavior was not publicly available prior to the Property Manager Catalog 26.3.
  * Added support for the new rule format [`v2026-05-05`](https://techdocs.akamai.com/terraform/docs/rule-format-changes#v2026-05-05).
  * Added support for the new rule format [`v2026-06-09`](https://techdocs.akamai.com/terraform/docs/rule-format-changes#v2026-06-09).

## 2.10.0 (May 13, 2026)

### FEATURES/ENHANCEMENTS:

* General
  * Updated various dependencies.

* Appsec 
  * WAF Ruleset (Beta)
    * Added the `akamai_appsec_waf_ruleset` resource to the `export-appsec` command.
    * Removed the `akamai_appsec_rule` resource from the `export-appsec` command.
    * Removed the `akamai_appsec_attack_group` resource from the `export-appsec` command.

* PAPI
  * Added the `product_id` to the `akamai_edge_hostname` resource if it exists ([#102](https://github.com/akamai/cli-terraform/issues/102)).

* Reporting Groups (Beta)
  * Added the `export-reportinggroup` command to export the `akamai_reportinggroups_group` Terraform configuration.

### BUG FIXES:

* Appsec
  * Fixed a bug where the penalty box action attribute value was not exported as a quoted string for the `akamai_appsec_eval_penalty_box` resource.

* DNS
  * Extended the validation and documentation for exporting a DNS zone of the `ALIAS` type, as this operation is not supported ([#94](https://github.com/akamai/cli-terraform/issues/94)).

## 2.9.0 (Apr 1, 2026)

### FEATURES/ENHANCEMENTS:

* General
  * Migrated to Go `1.25`.

* Appsec (Beta)
  * Added the `akamai_appsec_url_protection_action` resource to the `export-appsec` command.
  * Added the `akamai_appsec_url_protection_policy` resource to the `export-appsec` command.
  * Added the `akamai_appsec_security_policy_protections` resource to the `export-appsec` command, which enables or disables all security controls under one resource. Additionally, removed all individual protection resources, such as `akamai_appsec_waf_protection`, `akamai_appsec_api_constraints_protection`, `akamai_appsec_ip_geo_protection`, and others to avoid redundant API calls.

* Cloud Access Manager
  * Added support for an empty `cloud_access_key_id` field in the `akamai_cloudaccess_key` resource.

* GTM
  * Added support for the `state_change_notification_webhook` attribute object in the `akamai_gtm_property` resource.

* PAPI
  * Added support for exporting the `https_service_binding` field in the `akamai_edge_hostname` resource using the `export-property` command.
  * Added support for the new rule format `v2026-02-16`.

### BUG FIXES:

* Cloudlets
  * Resolved a bug where multiple `terraform import` commands were generated for the same `akamai_cloudlets_policy_activation` and `akamai_cloudlets_application_load_balancer_activation` resources when activations existed on both staging and production networks, causing "resource already exists" errors during state initialization.

* Cloud Certificates (Beta)
  * Fixed a bug where the `export-cloudcertificate` command used the full renewed certificate name, for example, `example.renewed.2026-03-11T16_50_39Z`, as both the `base_name` and the Terraform resource instance name. The command now correctly extracts the base name (`example`) by removing the `.renewed.<timestamp>` suffix.

## 2.8.0 (Feb 25, 2026)

### FEATURES/ENHANCEMENTS:

* ClientLists
  * Removed `version` from the `akamai_clientlist_activation` template because the `version` attribute is marked now in the schema as `Computed` instead of `Required`.

* Cloud Certificates (Beta)
  * Added the `lifecycle { create_before_destroy = true }` block to the `akamai_cloudcertificates_certificate` resource template.

* PAPI
  * Added support for the new rule format `v2026-01-09`.
  * Removed the `secret_key` and `api_key` attributes and introduced support for the `api_key_cam_guid`, `additional_headers_mode`, and `additional_headers_list` attributes 
    in the `visitor_prioritization_queue_it` behavior when working with rules in JSON or the `akamai_property_rules_builder` data source using these rule formats: `v2025-05-30`, `v2025-07-07`, `v2025-09-09`, and `v2025-10-16`.

### BUG FIXES:

* PAPI
  * Fixed a typo in the exported `ccm_certificates` block for the `akamai_property` resource: renamed `ecdasa_cert_id` to `ecdsa_cert_id` to match the provider schema.

## 2.7.0 (Jan 21, 2026)

### FEATURES/ENHANCEMENTS:

* General
  * Added support for building the `cli-terraform` for the `linux/arm64` architecture.
  * Added support for generating configs with custom `edgerc` paths to all providers.
  * Migrated to Go `1.24`.
  * Migrated to Terraform `1.13.5` version.
  * Updated various dependencies.

* PAPI
  * Added support for exporting `mtls` and `tls_configuration` attributes for hostnames with a `cert_provisioning_type` of `CCM` when running the `export-property` command.
  * Added the `--rule-format` flag to the `export-property` and `export-property-include` commands. The flag allows exporting with a rule tree in a specific format version.

* PAPI Domain Ownership Validation (Beta)
  * Added the `validation_method` to the exported fields inside the `akamai_property_domainownership_validation` resource.

## 2.6.0 (Nov 13, 2025)

#### FEATURES/ENHANCEMENTS:

* Cloud Certificates (Beta)
  * Added the `export-cloudcertificate` command that generates the configuration for the
    `akamai_cloudcertificates_certificate` and `akamai_cloudcertificates_upload_signed_certificate` resources.

* PAPI Domain Ownership Validation (Beta)
    * Added support for exporting the `akamai_property_domainownership_validation` and `akamai_property_domainownership_domains` resources
      for specified domains and optionally validation scopes using the `export-domainownership` command.
      If a domain is not validated, it is exported as commented out in the `akamai_property_domainownership_validation` resource.

* PAPI
  * Modified the `export-property` command to generate `CCM` specific information for hostnames in the `akamai_property` resource.
    Additionally, for `CCM` related hostnames, the `akamai_edge_hostname` resource is not generated.
  * Added support for the new rule format `v2025-10-16`.

#### BUG FIXES:

* AppSec
  * Fixed an export of the `akamai_appsec_ip_geo` resource for the `asn_controls`, `geo_controls`, and `ip_controls` fields, which wasn't working correctly since Akamai Terraform 9.0.0.

## 2.5.0 (Oct 15, 2025)

#### FEATURES/ENHANCEMENTS:

* PAPI
    * Added support for the new rule format `v2025-09-09`.

* AppSec
  * Fixed the `catagoryId` dependency in `modules-security-bot-directory`.

#### BUG FIXES:

* mTLS Truststore (Beta)
  * Fixed an issue with the `akamai_mtlstruststore_ca_set` resource where multiline descriptions were incorrectly exported.

## 2.4.0 (Sep 4, 2025)

### FEATURES/ENHANCEMENTS:

* API Definitions (Beta)
  * Added the new `export-apidefinitions` command to create the API Definitions resources.
  
* AppSec
  * Added support for Account Protection when exporting a security configuration.
  
* mTLS Truststore (Beta)
  * Added support for exporting the `akamai_mtlstruststore_ca_set` resource for a specified CA set's name and version.
  For each network where the CA set is active, the `akamai_mtlstruststore_ca_set_activation` resource will also be generated.

## 2.3.0 (Aug 6, 2025)

### FEATURES/ENHANCEMENTS:

* mTLS Keystore
  * Added the `export-mtls-keystore <certificate_id> [<group_id>  <contract_id>]` command that generates the configuration for the
  `akamai_mtlskeystore_client_certificate_akamai` and `akamai_mtlskeystore_client_certificate_third_party` resources.

* PAPI
  * Added support for the new rule formats `v2025-05-30` and `v2025-07-07`.

## 2.2.0 (May 28, 2025)

### FEATURES/ENHANCEMENTS:

* Appsec
  * Renamed the `clientIdentifier` field to `clientIdentifiers` and changed the field type from a string to an array of strings.
  * Added `penaltyBoxDuration` and `counterType` to exported fields inside the `akamai_appsec_rate_policy` resource.

* Identity and Access Management (IAM)
  * Added the `client` subcommand to the `export-iam` command which exports terraform configuration files for an optionally provided API client.
  * Modified the `all` subcommand for the `export-iam` command to export configuration for a self API client.

* PAPI
  * Added support for the new rule format `v2025-04-29`.
  * Added support for the additional `RDN` compliant fields in `subject_rdns` under `custom_certificate_authorities` in the rule formats.
  * Added support for the new rule format `v2025-03-24`.

### BUG FIXES:

* EdgeKV
  * Fixed the bug where the `namespace_name` field in the `akamai_edgekv_group_items` resource was generated as a plain string
    instead of a reference to the namespace name from the `akamai_edgekv` resource.

## 2.1.0 (Apr 3, 2025)

### FEATURES/ENHANCEMENTS:

* General
  * Migrated to Go `1.23.6` and adopted a semver-compliant Go directive.

* PAPI
  * Added the `use_hostname_bucket` attribute to the exported `akamai_property` and `akamai_property_bootstrap` resources.
  * Updated an export for a property configuration to include the `akamai_property_hostname_bucket` resource.
  * Added support for the new rule format `v2025-02-18`.

### BUG FIXES:

* General
  * Fixed inserting escape sequences that do not use a backslash ([#83](https://github.com/akamai/cli-terraform/issues/83)).

## 2.0.0 (Feb 5, 2025)

### BREAKING CHANGES:

* Removed deprecated commands:
  * `create-domain`
  * `create-zone`
  * `create-appsec`
  * `create-property`
  * `create-cloudlets-policy`
  * `create-edgekv`
  * `create-edgeworker`
  * `create-iam`
  * `create-imaging`
  * `create-cps`

* Removed the `include` subcommand from the `export-property` command.
* Removed the `with-includes` flag from the `export-property` command.
* Removed the `schema` flag from the `export-property`, `export-property-include` and `export-imaging` commands.

### FEATURES/ENHANCEMENTS:

* General
  * Migrated to Go `1.22`.
  * Improved code by resolving issues reported by linter.
  * Updated vulnerable dependencies.
  * Logic responsible for excluding endpoints from retries is now configurable with the `AKAMAI_RETRY_EXCLUDED_ENDPOINTS` environment variable.

* IAM
  * Added the `--only` option to the `group`, `role`, and `user` subcommands of the `export-iam` command. This option allows exporting only specific information.

* Logging
  * Changed logger from `apex` to `slog`.
    * Log output has not been changed.

* PAPI
  * Added support for the new rule format `v2025-01-13`.
  * Adjusted exported fields for current schema definition for the rule format `v2024-10-21` inside the `gov_cloud` behaviour.
  * Added a property name in the error message.
  * Introduced the `split-depth` flag for the `export-property` and `export-property-include` command. When used, each rule up to a specified nesting level will be generated in its own `.tf` file. Rules with higher nesting levels will be placed in a file of their closest ancestor. All rules will be generated in a dedicated `rules` module.

### BUG FIXES:

* General
  * Fixed a problem with invisible output in the light background by converting all colors to the monochromatic representation.

* AppSec
  *  Fixed issues with AAP/WAP terraform export.
    * Removed `hostnames` block from `variables.tf` file.
    * Modified `imports.tmpl` to import correct resources for AAP/WAP accounts.
    * Renamed all references from `akamai_appsec_configuration.config` to `data.akamai_appsec_configuration.config` for WAP/AAP accounts.

##  1.19.0 (Nov 21, 2024)

### FEATURES/ENHANCEMENTS:

* General
  * Added retryable logic for all GET requests to the API.
    This behavior can be disabled using the `AKAMAI_RETRY_DISABLED` environment variable.
    It can be fine-tuned using these environment variables:
    * `AKAMAI_RETRY_MAX` - The maximum retires number of API requests, default is 10.
    * `AKAMAI_RETRY_WAIT_MIN` - The minimum wait time in seconds between API requests retries, default is 1 sec.
    * `AKAMAI_RETRY_WAIT_MAX` - The maximum wait time in seconds between API requests retries, default is 30 sec.

* AppSec
  *  Added support to export the `akamai_botman_content_protection_rule` resource for the specified policy.
  *  Added support to export the `akamai_botman_content_protection_rule_sequence` resource for the specified policy.
  *  Added support to export the `akamai_botman_content_protection_javascript_injection_rule` resource for the specified policy.

* Cloud Access Manager
  * Added the `group_id` and `contract_id` flags for `export-cloudaccess` which allows exporting the `akamai_cloudaccess_key` resource with the specified group and contract IDs.

* DNS
  * Added the new `outbound_zone_transfer` field to the `akamai_dns_zone` resource.

* PAPI
  * Added support for the new rule format `v2024-10-21`.
  * Added the `product_id` attribute to the exported `akamai_property_include` resource.

### BUG FIXES:

* AppSec
  * Fixed improper resource generation for AAP/AAP accounts in the `export-appsec` output:
    * Removed the `akamai_appsec_configuration` resource and added the `akamai_appsec_configuration` data source.
    * Removed the `hostnames` variable from the `appsec-variables.tf` file.
    * Removed the `hostnames` field from the `security` module.


* Cloud Access Manager
  *  Marked the `cloud_secret_access_key` field as sensitive in a template for the `akamai_cloudaccess_key` resource and moved its definition to the `variables.tf` file ([I#580](https://github.com/akamai/terraform-provider-akamai/issues/580)).

* PAPI
  * Fixed a missing child file when using uppercase letters for a second rule with lowercase letters ([#78](https://github.com/akamai/cli-terraform/issues/78)).

### DEPRECATIONS:

* Excluded the deprecated `akamai_appsec_wap_selected_hostnames` resource from the `export-appsec` command. Instead, use the `akamai_appsec_aap_selected_hostnames` resource to export.

## 1.18.0 (Oct 10, 2024)

### FEATURES/ENHANCEMENTS:

* AppSec
  * The `akamai_appsec_match_target` resource is created only if a target product is not an AAP account.
  * The `akamai_appsec_wap_selected_hostnames` resource can be exported for AAP accounts.

* Identity and Access Management (IAM)
  * Added support for generating the `enable_mfa` and `user_notifications` attributes when exporting the `akamai_iam_user` configuration.
  * Added the `allowlist` subcommand to the `export-iam` command that exports terraform configuration files for an account's IP allowlist and CIDR blocks.
  * Modified the `all` subcommand for the `export-iam` command to export an account's IP allowlist and CIDR blocks details.

### BUG FIXES:

* PAPI
  * Fixed an issue with property export where the hostname `cnameTo` begins with a number or contains a space.

## 1.17.0 (Sep 04, 2024)

### FEATURES/ENHANCEMENTS:

* AppSec
  * The `request_body_inspection_limit_override` field is added to the `akamai_appsec_advanced_settings_request_body` resource.

* PAPI
  * Added support for the new rule format `v2024-08-13`.

### BUG FIXES:

* Identity and Access Management (IAM)
  * Fixed handling of a new line character in fields from the exported `akamai_iam_user` resource.

## 1.16.0 (Jul 16, 2024)

### FEATURES/ENHANCEMENTS:

* Migrated go version to 1.21.12 for builds.

* [IMPORTANT] Cloud Access Manager
  * Added the `export-cloudaccess` command which allows exporting the `akamai_cloudaccess_key` resource.

* PAPI
  * If an edge hostname uses a custom TTL, it is exported in the `akamai_edge_hostname` resource.
  * Added support for the new rule format `v2024-05-31`.

## 1.15.0 (May 28, 2024)

### FEATURES/ENHANCEMENTS:

* General
  * Updated various dependencies.

* Cloudlets
  * Added import support for the `akamai_cloudlets_application_load_balancer_activation` resource.

* PAPI
  * Added export of the `certificate` for the `akamai_edge_hostname` resource ([I#338](https://github.com/akamai/terraform-provider-akamai/issues/338)).

## 1.14.0 (Apr 23, 2024)

### FEATURES/ENHANCEMENTS:

* General
  * Updated various dependencies.

* Image and Video Manager
  * Added handling of `SmartCrop` transformation when exporting an image with the `policy-as-hcl` flag.

## 1.13.0 (Mar 26, 2024)

### FEATURES/ENHANCEMENTS:

* General
  * Updated minimal required terraform version to 1.0
  * Migrated to go 1.21
* AppSec
  *  Added support to export the `akamai_appsec_penalty_box_conditions` resource for the specified policy.
  *  Added support to export the `akamai_appsec_eval_penalty_box_conditions` resource for the specified policy.
* Cloudlets
  * Changed export for the `akamai_cloudlets_audience_segmentation_match_rule` resource to generate empty `forward_settings` when both `origin_id` and `path_and_qs` are empty and `use_incoming_query_string` is false.
* GTM
  * Added support for exporting fields:
    * `sign_and_serve`, `sign_and_serve_algorithm` for the `akamai_gtm_domain` resource.
    * `http_method`, `http_request_body`, `pre_2023_security_posture`, `alternate_ca_certificate` inside `liveness_test` in the `akamai_gtm_property` resource.
* PAPI
  * The `export-property` command with the `--rules-as-hcl` flag now supports exporting properties in frozen format `v2024-02-12`.
  * The `export-property-include` command with the `--rules-as-hcl` flag now supports exporting includes in frozen format `v2024-02-12`.

### BUG FIXES:

* PAPI
  * Fixed an issue that empty `custom_certificate_authorities` or `custom_certificates` where not generated during `export-property` with the `rules-as-hcl` flag.

### DEPRECATIONS:

* AppSec
  * Excluded the deprecated `akamai_appsec_selected_hostnames` resource from the `export-appsec` command. Instead, use the `akamai_appsec_configuration` resource to export.

## 1.12.0 (Feb 19, 2024)

### FEATURES/ENHANCEMENTS:

* Cloudlets
  * Modified export of active policies for cloudlets to generate the `akamai_cloudlets_policy_activation` resource entry in the `import.sh` script. When activating both networks, only production will be exported.
  * Added support to export shared (V3) policies.
  * Added support for exporting policies without any version.
* EdgeWorkers
  * Added support for generating the `note` field when exporting EdgeWorker configuration.
* IVM
  * Added support for generating `serve_stale_duration`, `allow_pristine_on_downsize` and `prefer_modern_formats` when exporting using the `--policy-as-hcl` flag.
* PAPI
  * Introduced two variables `activate_latest_on_staging` and `activate_latest_on_production` in exported configuration for property activation or include activation (when exporting includes alone), to drive which version to use for activation.
  * When there is no activation for given network, export activation is commented out.
  * Added a new export `export-property-include` command as a replacement for `export-property`.`include` subcommand. It'll generate `include` configuration without related properties
  * Deprecated the `include` subcommand available for `export-property`.
  * Deprecated the `--with-includes` flag available for `export-property`
  * The `export-property` and `export-property-include` commands with the `--rules-as-hcl` flag now support exporting properties in frozen format `v2024-01-09`.
  * Added support for the `export-property` command with the `--akamai-property-bootstrap` flag to export a property using the `akamai_property_bootstrap` resource. This option is false by default.

### BUG FIXES:

* AppSec
  * Fixed an issue where advanced exceptions were not generated for Rules and Risk Groups ([#61](https://github.com/akamai/cli-terraform/issues/61)).

## 1.11.0 (Dec 7, 2023)

### FEATURES/ENHANCEMENTS:

* AppSec
  * Added support for `asn_network_lists` to the `akamai_appsec_ip_geo` resource for IP/Geo Firewall.
* Deprecated the `--schema` flag and replaced with:
  * `--policy-as-hcl` (for export-imaging command)
  * `--rules-as-hcl`  (for export-property command)
* Cloudlets
  * Added the `origin_description` field export in the `akamai_cloudlets_application_load_balancer` resource.
* PAPI
  * The `export-property` command with the `--rules-as-hcl` flag now supports exporting properties in frozen format `v2023-10-30`.

### BUG FIXES:

* DNS (export-zone)
  * Fixed the `target` field string escaping in the `akamai_dns_record` resource.
  * Changed a provider version requirement from `~> 1.6.1` to `>= 1.6.1`.
* PAPI
  * Fixed an error with exporting a schema containing `serialNumber`.

## 1.10.0 (Oct 31, 2023)

### FEATURES/ENHANCEMENTS:

* [IMPORTANT] Client Lists
  * Added the `export-clientlist` command which allows exporting the `akamai_clientlist_list` and `akamai_clientlist_activation` resources.
* Cloudlets
  * Added the `matches_always` field to the `akamai_cloudlets_edge_redirector_match_rule` export template.
* PAPI
  * Added support for the new rule format `v2023-09-20`.

### BUG FIXES:

* Fixed an issue with generating a multiline text for:
  * The `description` variable in AppSec configuration
  * The `comments` and `location.comments` fields in the `akamai_cloudwrapper_configuration` resource
  * The `comment` field in the `akamai_dns_zone`
  * The `comment` field in `akamai_gtm_domain` resource
  * The `comments` field in the `akamai_gtm_property` resource
  * The `description` field in the `akamai_gtm_resource` resource
  * The `note` field in the `akamai_property_activation` and `akamai_property_include_activation` resources

## 1.9.1 (Sep 26, 2023)

### BUG FIXES:

* CPS
  * Fixed s nil pointer evaluating *cps.DNSNameSettings.CloneDNSNames ([#52](https://github.com/akamai/cli-terraform/issues/52)).

* Identity and Access Management (IAM)
  * Fixed newline escaping in the `description` field after exporting a role.

* PAPI
  * Add missing fields to `akamai_property_builder` for the `origin` and `siteShield` behaviors.

## 1.9.0 (Aug 29, 2023)

### FEATURES/ENHANCEMENTS:

* [IMPORTANT] CloudWrapper
  * Added support for the `export-cloudwrapper` command which allows exporting the `akamai_cloudwrapper_configuration` and `akamai_cloudwrapper_activation` resources.

* AppSec
  * Added import support for a custom client sequence.

### BUG FIXES:

* Image and Video Manager
  * Added the description for the `--schema` flag for the `export-imaging` command in `README.md` ([#56](https://github.com/akamai/cli-terraform/issues/56)).

* PAPI
  * Fixed the `export-property` command to export the `akamai_property_activation` resource attributes for the latest active version.
  * Fixed the `export-property` command to use `group_id` and `contract_id` as terraform variables, instead of data sources, which
  produced inconsistencies ([I#374](https://github.com/akamai/terraform-provider-akamai/issues/426)).
  * The `logStreamName` field from the `datastream` behavior has changed from a string to an array of strings for the rule format `v2023-05-30` ([#58](https://github.com/akamai/cli-terraform/issues/58)).

## 1.8.0 (Aug 1, 2023)

### FEATURES/ENHANCEMENTS:

* AppSec
  * The `export-appsec` command uses now the `challenge_injection_rules` resource instead of the deprecated `challenge_interception_rules` resource.
  * Added import support for `enable_pii_learning` in the `akamai_appsec_advanced_settings_pii_learning` resource.

### BUG FIXES:

* CPS
  * Fixed CN being added to an empty SANS list in the `akamai_cps_third_party_enrollment` resource.

* PAPI
  * Fixed exporting a property and property include version comments in a rule tree JSON.
  * Fixed exporting rule tree variables with a null value or description in the `--schema` mode.

## 1.7.0 (Jul 5, 2023)

### FEATURES/ENHANCEMENTS:

* Migrated to Terraform 1.4.6 version.

* PAPI
  * Added support for the `export-property` command with the `--schema` flag for properties in frozen formats `v2023-01-05` and `v2023-05-30`.
  * Added support for importing the `akamai_property_activation` resource.
  * Added changes in the `export-property` command:
    * Added support for the `STAGING` and `PRODUCTION` network configurations for the `akamai_property_activation` resource.
    * Removed support for the `var.env` variable.
    * Added support for the `auto_acknowledge_rule_warnings` default value in the `akamai_property_activation` resource.

* AppSec
  * Added support for `ukraine_geo_control_action` to the `modules-security-firewall.tmpl` template for IP/Geo Firewall.

## 1.6.0 (May 31, 2023)

### FEATURES/ENHANCEMENTS:

* Migrated to Terraform 1.3.7 version.
* The `schema` flag works now with `include` subcommand as well as with the `with-includes` flag.

### BUG FIXES:

* Fixed escaping of the `akamai_gtm_property` `static_rr_set.rdata` field.
* Export of some fields depends on the fact if the rule is default or not.

## 1.5.0 (Apr 27, 2023)

### FEATURES/ENHANCEMENTS:

* AppSec
  * Added import support for bot management resources.

* EdgeKV
  * Export of `export-edgekv` uses the `akamai_edgekv_group_items` resource instead of the deprecated `initial_data` within the `akamai_edgekv` resource.

### BUG FIXES:

* GTM
  * Removed the deprecated `name` field of `traffic_target` during export  ([I#374](https://github.com/akamai/terraform-provider-akamai/issues/374)).

* PAPI
  * The `is_secure` and `variable` fields can only be used in `default` data source `akamai_property_rules_builder`.
  * Added support for the `advanced_override` and `custom_override` fields in `default` data source `akamai_property_rules_builder`.
  * Fixed ending a newline character during export for heredoc in the `akamai_property_rules_builder` data source.
  * Export `akamai_property.rule_format` as a reference to the `akamai_property_rules_builder` data source.
  * Removed `certificate` and `product_id` from edge hostnames when exporting `akamai_edge_hostname` ([I#338](https://github.com/akamai/terraform-provider-akamai/issues/338)).

## 1.4.0 (Mar 30, 2023)

### FEATURES/ENHANCEMENTS:

* AppSec
  * Added support for exporting the `akamai_appsec_advanced_settings_request_body` resource.

* PAPI
  * The new `--schema` flag available with the `export-property` command to export a rule tree as the `akamai_property_rules_builder` data source (Beta).

### BUG FIXES:

* PAPI
  * Fixed property export with an empty `EdgeHostnameID` ([I#41](https://github.com/akamai/cli-terraform/issues/41)).
  * Changed the exported attribute value in configuration of the `akamai_contract` data source from the deprecated `name`
    to `group_name` when exporting a property.
  * Commented out the `akamai_property_activation` resource if there is no currently active version.

## 1.3.1 (Feb 2, 2023)

### FEATURES/ENHANCEMENTS:

* General
  * Migrate to go 1.18
  * Added badges to readme and improved code quality based on golangci-lint.
* CPS
  * Added `preferred_trust_chain` in the `csr` set attribute.

## 1.3.0 (Dec 15, 2022)

### FEATURES/ENHANCEMENTS:

* PAPI
  * Added the new `export-property include` subcommand to export the `akamai_property_include` resource with the accompanying resources and data sources:
  `akamai_property_include_activation`, `akamai_property_include_parents`, and `akamai_property_rules_template`
  * Added the new `--with-includes` flag available with the `export-property` command to export resources and data sources for the Property Manager Includes that are referenced by the Property which is being exported.

## 1.2.0 (Dec 1, 2022)

### FEATURES/ENHANCEMENTS:

* CPS
  * Added the new `export-cps` command to export a DV enrollment (`akamai_cps_dv_enrollment`) or third-party enrollment with the accompanying resources and data source: (`akamai_cps_third_party_enrollment`,`akamai_cps_csr`, and `akamai_cps_upload_certificate`).

## 1.1.1 (Oct 27, 2022)

### BUG FIXES:

* GTM
  * Fixed exporting a GTM property with a default data center ([I#31](https://github.com/akamai/cli-terraform/issues/31)).

* PAPI
  * Fixed exporting the `cert_provisioning_type` field ([I#15](https://github.com/akamai/cli-terraform/issues/15)).

## 1.1.0 (Oct 10, 2022)

### FEATURES/ENHANCEMENTS:

* AppSec
  * Added import support for `malware_policy` and `malware_policy_action`.

### BUG FIXES:

* General
  * Resolved all the tflint warnings which were introduced with the tflint version `v0.40.0`.

* AppSec
  * Fixed an incorrect policy ID for malware protection.
  * Fix a drift on match targets and malware protection resources.

* PAPI
  * Fixed ignoring a property version for property-snippets when exporting a property.

## 1.0.0 (Aug 3, 2022)

### FEATURES/ENHANCEMENTS:

* GTM
  * Improved formatting of output configurations.
* DNS
  * Added support for additional default data centers.
  * Improved formatting of output configurations.

### BUG FIXES

* General
  * Fixed the default flag values in the help output.
* Identity and Access Management (IAM)
  * Fixed IAM role export failures with a broken user.

### DEPRECATIONS:

* [IMPORTANT] General
  * The `create-*` command names are now deprecated. Use the `export-*` command instead.

## 0.9.0 (Jul 07, 2022)

### FEATURES/ENHANCEMENTS:

* Identity and Access Management  (IAM)
  * Added the new `create-iam` command to export users, roles, and/or groups.
* AppSec
  * Added the new `create-appsec` command to create the Application Security resource.

## 0.8.0 (Jun 02, 2022)

### FEATURES/ENHANCEMENTS:

* General
  * Added `arm64` support (Apple M1).
* Image and Video Manager
  * Added the new `create-imaging` command to import image and video policies.
* PAPI
  * Added the optional `version` flag to the `create-property` command ([I#8](https://github.com/akamai/cli-terraform/issues/8)).

## 0.7.1 (May 11, 2022)

### FEATURES/ENHANCEMENTS:

* General
  * Added support for the `--acountkey` flag.
  * Added logging improvements.

### BUG FIXES:

* General
  * `./cli-terraform --help` should return a zero status.

* PAPI
  * Normalized rule names in the `create-property` command.

## 0.7.0 (Mar 31, 2022)

### FEATURES/ENHANCEMENTS:

* [IMPORTANT] Image and Video Manager
  * Added support for importing the existing Video and Image Policies.
  * Added support for importing the existing Policy Set.

* Cloudlets
  * Added support for importing existing Cloudlets match rules for the Request Control with a related data source.

* General
  * Updated `urfave/cli` to v2.
    * **BREAKING CHANGE:** Now flags must come before args.
  * Updated the `README` file to reflect changes in command line flag ordering.

### BUG FIXES:

* DNS
  * Corrected handling of embedded double quotes in TXT record sets.

## 0.6.0 (Mar 3, 2022)

### FEATURES/ENHANCEMENTS:

* [IMPORTANT] EdgeWorkers and EdgeKV
  * EdgeWorkers
    * Added support for importing the existing EdgeWorker configuration with related resources.
  * EdgeKV
    * Added support for importing the existing EdgeKV configuration with a related resource.

* Cloudlets
  * Added support for importing the existing Cloudlets match rules for the Audience Segmentation with a related data source.

## 0.5.1 (Feb 10, 2022)

### FEATURES/ENHANCEMENTS:

* Cloudlets
  * Added a `default` value to the `config_section` variable in `create-cloudlets-policy` when none is specified.
  * Set the latest application load balancer version in the `akamai_cloudlets_application_load_balancer_activation` resource.

## 0.5.0 (Jan 27, 2022)

### FEATURES/ENHANCEMENTS:

* Cloudlets
  * Added support for importing the existing Cloudlets match rules for the Visitor Prioritization with a related data source.
  * Added support for importing the existing Cloudlets match rules for the Continuous Deployment/Phased Release with a related data source.
  * Added support for importing the existing Cloudlets match rules for the Forward Rewrite with a related data source.
  * Added support for importing the existing Cloudlets match rules for the API Prioritization with a related data source.

## 0.4.0 (Dec 6, 2021)

### FEATURES/ENHANCEMENTS:

* [IMPORTANT] Cloudlets
  * Added support for importing the existing Cloudlets policy and policy versions configuration with a related resource.
  * Added support for importing the existing Cloudlets application load balancer configuration with a related resource.
  * Added support for importing the existing Cloudlets match rules for an application load balancer with a related data source.
  * Added support for importing the existing Cloudlets match rules for an edge redirector with a related data source.

## 0.3.1 (Nov 9, 2021)

### BUG FIXES:

* General
  * Updated binaries URL to fix a binary installation failure ([#6](https://github.com/akamai/cli-terraform/issues/6)).
  * Updated dependencies to fix an issue under MacOS Big Sur.

* PAPI
  * Add the `is_secure` field into a rule tree structure ([#9](https://github.com/akamai/cli-terraform/issues/9)).

## 0.3.0 (Aug 4, 2021)

### FEATURES/ENHANCEMENTS:

* General
  * Added `account-key` as an alias for the `accountkey` argument.

* DNS
  * Changed the edgerc section default to `default`.
  * Updated a generated Terraform config file header.
  * Populated the `contractId` variable when generating the `dnsvars.tf` file.

* GTM
  * Changed the edgerc section default to `default`.
  * Updated a generated Terraform config file header.

* PAPI
  * Removed deprecated CPCode support.

## 0.2.0 (May 12, 2021)

### FEATURES/ENHANCEMENTS:

* PAPI
  * Updated property resources to the latest syntax.

### BUG FIXES:

* DNS
  * Corrected AKAMAICDN record resource generation.
  * Corrected SVCB/HTTPS record resource generation.

* GTM
  * Do not include a Datacenter ID when generating the Datacenter resource.
  * Do not include a Traffic Target when generating the Static property resource.

## 0.1.0 (May 15, 2020)

### FEATURES/ENHANCEMENTS:

Initial release

* DNS
  * Added support for importing the existing DNS zones and related resources.

* GTM
  * Added support for importing the existing GTM domains and related resources.

* PAPI
  * Added support for importing the existing PAPI properties and related resources.
