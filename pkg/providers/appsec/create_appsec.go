// Package appsec contains code for exporting application security configuration
package appsec

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"

	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/appsec"
	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/botman"
	"github.com/akamai/cli-terraform/v3/pkg/edgegrid"
	"github.com/akamai/cli-terraform/v3/pkg/templates"
	"github.com/akamai/cli-terraform/v3/pkg/tools"
	"github.com/akamai/cli/v2/pkg/color"
	"github.com/akamai/cli/v2/pkg/terminal"
	"github.com/urfave/cli/v3"
)

//go:embed templates/*
var templateFiles embed.FS
var client appsec.APPSEC
var botmanClient botman.BotMan

var (
	// ErrFetchingPolicy is returned when fetching policy fails
	ErrFetchingPolicy = errors.New("unable to fetch policy with given name")
	// ErrFetchingVersion is returned when fetching policy version fails
	ErrFetchingVersion = errors.New("unable to fetch latest policy version")
	// ErrCloudletTypeNotSupported is returned when a provided cloudlet type is not yet supported
	ErrCloudletTypeNotSupported = errors.New("cloudlet type not supported")
	// ErrSavingFiles is returned when an issue with processing templates occurs
	ErrSavingFiles = errors.New("saving terraform project files")

	edgercPath string
	section    string
)

// CmdCreateAppsec is an entrypoint to create-appsec command
func CmdCreateAppsec(ctx context.Context, cmd *cli.Command) error {
	sess := edgegrid.GetSession(ctx)
	client = appsec.Client(sess)
	botmanClient = botman.Client(sess)

	// tfWorkPath is a target directory for generated terraform resources
	var tfWorkPath = "./"
	if cmd.IsSet("tfworkpath") {
		tfWorkPath = cmd.String("tfworkpath")
	}

	// Directory Paths
	modulesPath := filepath.Join(tfWorkPath, "modules")
	securityModulePath := filepath.Join(modulesPath, "security")
	activateSecurityModulePath := filepath.Join(modulesPath, "activate-security")
	paths := []string{modulesPath, securityModulePath, activateSecurityModulePath}

	for _, path := range paths {
		err := os.MkdirAll(path, 0755)
		if err != nil {
			return cli.Exit(color.RedString("%s", err.Error()), 1)
		}
	}

	// File Paths
	appsecPath := filepath.Join(tfWorkPath, "appsec.tf")

	err := tools.CheckFiles(appsecPath)
	if err != nil {
		return cli.Exit(color.RedString("%s", err.Error()), 1)
	}

	// Save our edgerc path and section for use later
	edgercPath = edgegrid.GetEdgercPath(cmd)
	section = edgegrid.GetEdgercSection(cmd)

	// Template to path mappings
	templateToFile := map[string]string{
		"appsec.tmpl":                         appsecPath,
		"imports.tmpl":                        filepath.Join(tfWorkPath, "appsec-import.sh"),
		"main.tmpl":                           filepath.Join(tfWorkPath, "appsec-main.tf"),
		"modules-activate-security-main.tmpl": filepath.Join(activateSecurityModulePath, "main.tf"),
		"modules-activate-security-variables.tmpl":       filepath.Join(activateSecurityModulePath, "variables.tf"),
		"modules-activate-security-versions.tmpl":        filepath.Join(activateSecurityModulePath, "versions.tf"),
		"modules-security-advanced.tmpl":                 filepath.Join(securityModulePath, "advanced.tf"),
		"modules-security-api.tmpl":                      filepath.Join(securityModulePath, "api.tf"),
		"modules-security-custom-deny.tmpl":              filepath.Join(securityModulePath, "custom-deny.tf"),
		"modules-security-custom-rules.tmpl":             filepath.Join(securityModulePath, "custom-rules.tf"),
		"modules-security-firewall.tmpl":                 filepath.Join(securityModulePath, "firewall.tf"),
		"modules-security-main.tmpl":                     filepath.Join(securityModulePath, "main.tf"),
		"modules-security-malware-policies.tmpl":         filepath.Join(securityModulePath, "malware-policies.tf"),
		"modules-security-malware-policy-actions.tmpl":   filepath.Join(securityModulePath, "malware-policy-actions.tf"),
		"modules-security-match-targets.tmpl":            filepath.Join(securityModulePath, "match-targets.tf"),
		"modules-security-penalty-box.tmpl":              filepath.Join(securityModulePath, "penalty-box.tf"),
		"modules-security-eval-penalty-box.tmpl":         filepath.Join(securityModulePath, "eval-penalty-box.tf"),
		"modules-security-policies.tmpl":                 filepath.Join(securityModulePath, "policies.tf"),
		"modules-security-protections.tmpl":              filepath.Join(securityModulePath, "protections.tf"),
		"modules-security-rate-policies.tmpl":            filepath.Join(securityModulePath, "rate-policies.tf"),
		"modules-security-rate-policy-actions.tmpl":      filepath.Join(securityModulePath, "rate-policy-actions.tf"),
		"modules-security-reputation-profiles.tmpl":      filepath.Join(securityModulePath, "reputation-profiles.tf"),
		"modules-security-reputation.tmpl":               filepath.Join(securityModulePath, "reputation.tf"),
		"modules-security-siem.tmpl":                     filepath.Join(securityModulePath, "siem.tf"),
		"modules-security-slow-post.tmpl":                filepath.Join(securityModulePath, "slow-post.tf"),
		"modules-security-rapid-rules.tmpl":              filepath.Join(securityModulePath, "rapid-rules.tf"),
		"modules-security-variables.tmpl":                filepath.Join(securityModulePath, "variables.tf"),
		"modules-security-versions.tmpl":                 filepath.Join(securityModulePath, "versions.tf"),
		"modules-security-waf.tmpl":                      filepath.Join(securityModulePath, "waf.tf"),
		"modules-security-waf-ruleset.tmpl":              filepath.Join(securityModulePath, "waf-ruleset.tf"),
		"modules-security-bot-directory.tmpl":            filepath.Join(securityModulePath, "bot-directory.tf"),
		"modules-security-bot-directory-actions.tmpl":    filepath.Join(securityModulePath, "bot-directory-actions.tf"),
		"modules-security-custom-client.tmpl":            filepath.Join(securityModulePath, "custom-client.tf"),
		"modules-security-response-actions.tmpl":         filepath.Join(securityModulePath, "response-actions.tf"),
		"modules-security-advanced-settings.tmpl":        filepath.Join(securityModulePath, "advanced-settings.tf"),
		"modules-security-javascript-injection.tmpl":     filepath.Join(securityModulePath, "javascript-injection.tf"),
		"modules-security-transactional-endpoints.tmpl":  filepath.Join(securityModulePath, "transactional-endpoints.tf"),
		"modules-security-apr-protected-operations.tmpl": filepath.Join(securityModulePath, "apr-protected-operations.tf"),
		"modules-security-apr-general-settings.tmpl":     filepath.Join(securityModulePath, "apr-general-settings.tf"),
		"modules-security-content-protection.tmpl":       filepath.Join(securityModulePath, "content-protection.tf"),
		"modules-security-url-protection-policy.tmpl":    filepath.Join(securityModulePath, "url-protection-policy.tf"),
		"modules-security-url-protection-action.tmpl":    filepath.Join(securityModulePath, "url-protection-action.tf"),
		"modules-security-waf-ai-rules.tmpl":             filepath.Join(securityModulePath, "waf-ai-rules.tf"),
		"modules-aap-selected-hostnames.tmpl":            filepath.Join(securityModulePath, "aap-selected-hostnames.tf"),
		"modules-security-behavioral-ddos-profiles.tmpl": filepath.Join(securityModulePath, "behavioral-ddos-profiles.tf"),
		"modules-security-behavioral-ddos-actions.tmpl":  filepath.Join(securityModulePath, "behavioral-ddos-actions.tf"),
		"variables.tmpl":                                 filepath.Join(tfWorkPath, "appsec-variables.tf"),
		"versions.tmpl":                                  filepath.Join(tfWorkPath, "appsec-versions.tf"),
	}

	// Provide custom helper functions to get data that does not exist in the security config export
	additionalFuncs := tools.DecorateWithMultilineHandlingFunctions(map[string]any{
		"exportJSON":                                 exportJSON,
		"getConfigDescription":                       getConfigDescription,
		"getCustomRuleNameByID":                      getCustomRuleNameByID,
		"getMalwareNameByID":                         getMalwareNameByID,
		"getPolicyNameByID":                          getPolicyNameByID,
		"getPrefixFromID":                            getPrefixFromID,
		"getRateNameByID":                            getRateNameByID,
		"getRepNameByID":                             getRepNameByID,
		"getRuleDescByID":                            getRuleDescByID,
		"getRuleNameByID":                            getRuleNameByID,
		"getEdgercPath":                              getEdgercPath,
		"getSection":                                 getSection,
		"getWAFMode":                                 getWAFMode,
		"isStructuredRule":                           isStructuredRule,
		"exportJSONWithoutKeys":                      exportJSONWithoutKeys,
		"exportJSONForCustomDefBotsWithoutKeys":      exportJSONForCustomDefBotsWithoutKeys,
		"getCustomBotCategoryResourceNamesByIDs":     getCustomBotCategoryResourceNamesByIDs,
		"getCustomBotCategoryNameByID":               getCustomBotCategoryNameByID,
		"getCustomClientResourceNamesByIDs":          getCustomClientResourceNamesByIDs,
		"getContentProtectionRuleResourceNamesByIDs": getContentProtectionRuleResourceNamesByIDs,
		"getProtectedHostsByID":                      getProtectedHostsByID,
		"getEvaluatedHostsByID":                      getEvaluatedHostsByID,
		"buildCategoryMap":                           buildCategoryMap,
		"getRapidRulesByPolicyID":                    getRapidRulesByPolicyID,
		"exportRapidRulesJSON":                       exportRapidRulesJSON,
		"getBDEProfiles":                             getBDEProfiles,
		"getBDEActionsByPolicyID":                    getBDEActionsByPolicyID,
	})

	// The template processor
	processor := templates.FSTemplateProcessor{
		TemplatesFS:     templateFiles,
		TemplateTargets: templateToFile,
		AdditionalFuncs: additionalFuncs,
	}

	appsecName := cmd.Args().First()
	if err = createAppsec(ctx, appsecName, client, processor); err != nil {
		return cli.Exit(color.RedString("Error exporting appsec config HCL: %s", err), 1)
	}
	return nil
}

func createAppsec(ctx context.Context, configName string, client appsec.APPSEC, templateProcessor templates.TemplateProcessor) error {

	term := terminal.Get(ctx)

	fmt.Println("Configuring Appsec")
	term.Spinner().Start("Finding appsec configuration %s", configName)

	id, version, err := findConfigurationIDByName(ctx, configName, client)
	if err != nil {
		term.Spinner().Fail()
		return fmt.Errorf("%w: %s", ErrFetchingPolicy, err)
	}

	term.Spinner().OK()

	term.Spinner().Start("Fetching appsec configuration %s", configName)

	configuration, err := exportConfiguration(ctx, id, version, client)
	if err != nil {
		term.Spinner().Fail()
		return fmt.Errorf("%w: %s", ErrFetchingPolicy, err)
	}

	if err := addBotmanCommonResources(ctx, configuration); err != nil {
		term.Spinner().Fail()
		return fmt.Errorf("error fetching botman common values: %s", err)
	}

	if err := addRapidRulesResources(ctx, configuration); err != nil {
		term.Spinner().Fail()
		return fmt.Errorf("error fetching rapid rules values: %s", err)
	}

	if err := addBDEResources(ctx, configuration); err != nil {
		term.Spinner().Fail()
		return fmt.Errorf("error fetching BDE values: %s", err)
	}

	term.Spinner().OK()

	term.Spinner().Start("Saving TF configurations")
	if err := templateProcessor.ProcessTemplates(configuration); err != nil {
		term.Spinner().Fail()
		fmt.Printf("------------------FAILED ----------------------")
		return fmt.Errorf("%w: %s", ErrSavingFiles, err)
	}
	term.Spinner().OK()
	fmt.Printf("Terraform configuration for configuration '%s' was saved successfully\n", configName)

	return nil
}

// Find the id of a security configuration if we know its name
func findConfigurationIDByName(ctx context.Context, name string, client appsec.APPSEC) (int64, int64, error) {
	getConfigurationsResponse, err := client.GetConfigurations(ctx, appsec.GetConfigurationsRequest{
		ConfigID: 0,
	})
	if err != nil {
		return 0, 0, err
	}

	for _, configuration := range getConfigurationsResponse.Configurations {
		if configuration.Name == name {
			return configuration.ID, configuration.LatestVersion, nil
		}
	}

	return 0, 0, fmt.Errorf("configuration '%s' does not exist", name)
}

// Export the security config
func exportConfiguration(ctx context.Context, configID int64, version int64, client appsec.APPSEC) (*appsec.GetExportConfigurationResponse, error) {
	getExportConfigurationResponse, err := client.GetExportConfiguration(ctx, appsec.GetExportConfigurationRequest{
		ConfigID: configID,
		Version:  version,
		Source:   "TF",
	})
	if err != nil {
		return nil, err
	}

	return getExportConfigurationResponse, nil
}

// Get the description for the given security configuration id
func getConfigDescription(configID int64) (string, error) {

	getConfigurationResponse, err := client.GetConfiguration(context.Background(), appsec.GetConfigurationRequest{
		ConfigID: configID,
	})
	if err != nil {
		return "", err
	}

	description := getConfigurationResponse.Description
	if description == "" {
		description = "Created by Terraform"
	}

	return description, nil
}

// Recursively remove ID field from structure
func removeID(dest *map[string]interface{}) {

	for _, v := range *dest {
		if reflect.ValueOf(v).Kind() == reflect.Map {
			m := v.(map[string]interface{})
			removeID(&m)
		}
	}

	fieldNames := []string{"id", "ID"}
	for _, fieldName := range fieldNames {
		delete(*dest, fieldName)
	}
}

// Export the given struct in a JSON format appropriate for Terraform
func exportJSON(source interface{}) (string, error) {

	// Marshal Edgegrid-golang object back to Json
	js, err := json.Marshal(source)
	if err != nil {
		return "", err
	}

	// Unmarshal into our anonymous struct
	dest := map[string]interface{}{}
	err = json.Unmarshal(js, &dest)
	if err != nil {
		return "", err
	}

	// Remove any ID fields
	removeID(&dest)

	// Marshal anonymous struct back into JSON
	js, err = json.MarshalIndent(dest, "", "    ")
	if err != nil {
		return "", err
	}

	return string(js), nil
}

// Get the WAF mode for the given security policy
func getWAFMode(configID int64, version int64, policyID string) (string, error) {

	getWAFModeResponse, err := client.GetWAFMode(context.Background(), appsec.GetWAFModeRequest{
		ConfigID: configID,
		PolicyID: policyID,
		Version:  version,
	})
	if err != nil {
		return "", err
	}

	return getWAFModeResponse.Mode, nil
}

// Get the prefix from the ID string
func getPrefixFromID(s string) string {
	split := strings.Split(s, "_")
	if len(split) > 0 {
		return split[0]
	}
	return ""
}

// Get our config section
func getSection() string {
	return section
}

func getEdgercPath() string {
	return edgercPath
}

// Get the reputation profile name by id
func getRepNameByID(configuration *appsec.GetExportConfigurationResponse, id int) (string, error) {
	for _, element := range configuration.ReputationProfiles {
		if element.ID == id {
			return tools.EscapeName(element.Name)
		}
	}

	return "", errors.New("can't find reputation profile name")
}

// Get the security policy name by id
func getPolicyNameByID(configuration *appsec.GetExportConfigurationResponse, id string) (string, error) {
	for _, element := range configuration.SecurityPolicies {
		if element.ID == id {
			return tools.EscapeName(element.Name)
		}
	}

	return "", errors.New("can't find security policy name")
}

// Get the rate name by id
func getRateNameByID(configuration *appsec.GetExportConfigurationResponse, id int) (string, error) {
	for _, element := range configuration.RatePolicies {
		if element.ID == id {
			return tools.EscapeName(element.Name)
		}
	}

	return "", errors.New("can't find rate control name")
}

// Get the malware policy name by id
func getMalwareNameByID(configuration *appsec.GetExportConfigurationResponse, id int) (string, error) {
	for _, element := range configuration.MalwarePolicies {
		if element.MalwarePolicyID == id {
			return tools.EscapeName(element.Name)
		}
	}

	return "", errors.New("can't find malware policy name")
}

// Get the custom rule name by id
func getCustomRuleNameByID(configuration *appsec.GetExportConfigurationResponse, id int) (string, error) {
	for _, rule := range configuration.CustomRules {
		if rule.ID == id {
			return tools.EscapeName(rule.Name)
		}
	}

	return "", errors.New("can't find custom rule name")
}

// Get the rule name by id
func getRuleNameByID(configuration *appsec.GetExportConfigurationResponse, id int) (string, error) {
	for _, element := range configuration.Rulesets {
		for _, rule := range *element.Rules {
			if rule.ID == id {
				return tools.EscapeName(rule.Tag)
			}
		}
	}

	return "", errors.New("can't find rule name")
}

// Get the rule description by id
func getRuleDescByID(configuration *appsec.GetExportConfigurationResponse, id int) (string, error) {
	for _, element := range configuration.Rulesets {
		for _, rule := range *element.Rules {
			if rule.ID == id {
				return rule.Title, nil
			}
		}
	}

	return "", errors.New("can't find rule description")
}

// Is this a structured rule?
// Note: A "structured" rule is one that the customer has created themselves via the GUI. An "unstructured" rule is one that Akamai have created using XML. Our TF provider doesn't support unstructured rules.
func isStructuredRule(configuration *appsec.GetExportConfigurationResponse, id int) bool {
	for _, rule := range configuration.CustomRules {
		if rule.ID == id {
			if len(rule.Tag) > 0 {
				return true
			}
			break
		}
	}
	return false
}

// addBotmanCommonResources makes api call to get akamaiBotCategories, botDetection and akamaiDefinedBots to fetch names to be used in terraform resource names
func addBotmanCommonResources(ctx context.Context, configuration *appsec.GetExportConfigurationResponse) error {
	hasAkamaiBotCategoryAction := false
	for _, policy := range configuration.SecurityPolicies {
		if policy.BotManagement != nil && len(policy.BotManagement.AkamaiBotCategoryActions) > 0 {
			hasAkamaiBotCategoryAction = true
			break
		}
	}
	if hasAkamaiBotCategoryAction {
		var akamaiBotCategoryList, err = botmanClient.GetAkamaiBotCategoryList(ctx, botman.GetAkamaiBotCategoryListRequest{})
		if err != nil {
			return err
		}
		akamaiBotCategoryMap := make(map[string]string)
		for _, akamaiBotCategory := range akamaiBotCategoryList.Categories {
			akamaiBotCategoryMap[akamaiBotCategory["categoryId"].(string)] = akamaiBotCategory["categoryName"].(string)
		}
		for _, policy := range configuration.SecurityPolicies {
			if policy.BotManagement == nil {
				continue
			}
			for _, akamaiBotCategoryAction := range policy.BotManagement.AkamaiBotCategoryActions {
				akamaiBotCategoryAction["categoryName"] = akamaiBotCategoryMap[akamaiBotCategoryAction["categoryId"].(string)]
			}
		}
	}

	hasBotDetectionAction := false
	for _, policy := range configuration.SecurityPolicies {
		if policy.BotManagement != nil && len(policy.BotManagement.BotDetectionActions) > 0 {
			hasBotDetectionAction = true
			break
		}
	}
	if hasBotDetectionAction {
		var botDetectionList, err = botmanClient.GetBotDetectionList(ctx, botman.GetBotDetectionListRequest{})
		if err != nil {
			return err
		}
		botDetectionMap := make(map[string]string)
		for _, botDetection := range botDetectionList.Detections {
			botDetectionMap[botDetection["detectionId"].(string)] = botDetection["detectionName"].(string)
		}
		for _, policy := range configuration.SecurityPolicies {
			if policy.BotManagement == nil {
				continue
			}
			for _, botDetectionAction := range policy.BotManagement.BotDetectionActions {
				botDetectionAction["detectionName"] = botDetectionMap[botDetectionAction["detectionId"].(string)]
			}
		}
	}
	var akamaiBotIDMap map[string]string
	for _, category := range configuration.CustomBotCategories {
		if category["metadata"] == nil {
			continue
		}
		metadata := category["metadata"].(map[string]interface{})
		if metadata["akamaiDefinedBotIds"] == nil {
			continue
		}
		akamaiDefinedBotIDs := metadata["akamaiDefinedBotIds"].([]interface{})
		if len(akamaiDefinedBotIDs) == 0 {
			continue
		}
		if akamaiBotIDMap == nil {
			akamaiDefinedBotList, err := botmanClient.GetAkamaiDefinedBotList(ctx, botman.GetAkamaiDefinedBotListRequest{})
			if err != nil {
				return err
			}
			akamaiBotIDMap = make(map[string]string)
			for _, akamaiBot := range akamaiDefinedBotList.Bots {
				akamaiBotIDMap[akamaiBot["botId"].(string)] = akamaiBot["botName"].(string)
			}
		}
		recategorizedAkamaiDefinedBot := make([]map[string]string, len(akamaiDefinedBotIDs))
		for i, botID := range akamaiDefinedBotIDs {
			akamaiBot := make(map[string]string)
			akamaiBot["botId"] = botID.(string)
			akamaiBot["botName"] = akamaiBotIDMap[botID.(string)]
			recategorizedAkamaiDefinedBot[i] = akamaiBot
		}
		metadata["akamaiDefinedBots"] = recategorizedAkamaiDefinedBot
	}

	return nil
}

// rapidRulesResourceData holds the enriched rapid rules data for a single security policy,
// built from the rapid rules and default action API calls. It is rendered by the
// modules-security-rapid-rules.tmpl template.
type rapidRulesResourceData struct {
	DefaultAction   string
	RuleDefinitions []appsec.RuleDefinition
}

// rapidRulesByPolicyID is a side map, keyed by security policy id, holding the enriched rapid
// rules data for policies that have rapid rules enabled. It is populated by addRapidRulesResources
// and consumed by the getRapidRulesByPolicyID template helper.
var rapidRulesByPolicyID map[string]*rapidRulesResourceData

// addRapidRulesResources makes api calls to get, for each security policy that has rapid rules
// enabled, the rapid rules and their default action. The security config export's per-policy
// RapidRules field is used as the detector for which policies have rapid rules enabled, mirroring
// the addBotmanCommonResources pattern of enriching data that is not present in the export config.
//
// The rule definitions are transformed into the format the akamai_appsec_rapid_rules resource
// accepts for its rule_definitions attribute, namely []appsec.RuleDefinition (id, action, lock and
// an optional conditionException). This matches the resource's own toRuleDefinitions logic; the
// resource deserializes rule_definitions with DisallowUnknownFields, so any additional fields
// (name, attack_group, attack_group_exception) would be rejected on apply.
func addRapidRulesResources(ctx context.Context, configuration *appsec.GetExportConfigurationResponse) error {
	rapidRulesByPolicyID = make(map[string]*rapidRulesResourceData)

	configID := int64(configuration.ConfigID)
	version := configuration.Version

	for _, policy := range configuration.SecurityPolicies {
		// Use the export config RapidRules field as the detector for enabled rapid rules.
		if policy.RapidRules == nil || !policy.RapidRules.Enabled {
			continue
		}
		policyID := policy.ID

		rules, err := client.GetRapidRules(ctx, appsec.GetRapidRulesRequest{
			ConfigID: configID,
			Version:  version,
			PolicyID: policyID,
		})
		if err != nil {
			return err
		}

		defaultAction, err := client.GetRapidRulesDefaultAction(ctx, appsec.GetRapidRulesDefaultActionRequest{
			ConfigID: configID,
			Version:  version,
			PolicyID: policyID,
		})
		if err != nil {
			return err
		}

		rapidRulesByPolicyID[policyID] = &rapidRulesResourceData{
			DefaultAction:   defaultAction.Action,
			RuleDefinitions: convertRapidRulesToRuleDefinitions(rules),
		}
	}

	return nil
}

// convertRapidRulesToRuleDefinitions transforms a GetRapidRulesResponse into the rule definition
// format expected by the akamai_appsec_rapid_rules resource's rule_definitions attribute. This
// mirrors toRuleDefinitions in the akamai_appsec_rapid_rules resource: only id, action, lock and a
// non-empty conditionException are emitted.
func convertRapidRulesToRuleDefinitions(input *appsec.GetRapidRulesResponse) []appsec.RuleDefinition {
	definitions := make([]appsec.RuleDefinition, 0, len(input.Rules))
	for _, rule := range input.Rules {
		id := rule.ID
		action := rule.Action
		lock := rule.Lock
		outputRule := appsec.RuleDefinition{
			ID:     &id,
			Action: &action,
			Lock:   &lock,
		}
		if rule.ConditionException != nil && (rule.ConditionException.Exception != nil || rule.ConditionException.AdvancedExceptionsList != nil) {
			outputRule.ConditionException = rule.ConditionException
		}
		definitions = append(definitions, outputRule)
	}
	return definitions
}

// getRapidRulesByPolicyID is a template helper returning the enriched rapid rules data for the
// given security policy id, or nil if the policy does not have rapid rules enabled.
func getRapidRulesByPolicyID(_ *appsec.GetExportConfigurationResponse, id string) (*rapidRulesResourceData, error) {
	return rapidRulesByPolicyID[id], nil
}

// exportRapidRulesJSON marshals the rapid rule definitions into indented JSON, preserving the id
// fields (unlike exportJSON, which strips them).
func exportRapidRulesJSON(source interface{}) (string, error) {
	js, err := json.MarshalIndent(source, "", "    ")
	if err != nil {
		return "", err
	}
	return string(js), nil
}

// bdeActionEntry holds the action assigned to a BDE profile for a security policy.
type bdeActionEntry struct {
	ProfileID   int64
	ProfileName string
	Action      string
}

// bdeProfileData wraps a BDE profile with parsed bypass conditions ready for templating.
type bdeProfileData struct {
	appsec.BehavioralDDoSProfileDetails
	ParsedBypassConditions []appsec.BDEAtomicConditionResp
}

// bdeProfiles holds BDE profiles fetched for the config.
// Populated by addBDEResources and consumed by getBDEProfiles.
var bdeProfiles []bdeProfileData

// bdeActionsByPolicyID maps security policy ID to the list of non-none BDE actions.
// Populated by addBDEResources and consumed by getBDEActionsByPolicyID.
var bdeActionsByPolicyID map[string][]bdeActionEntry

// isBDENotEnabled returns true when an API error indicates BDE is not available for the config:
// 404 when BDE is not enabled, or 403 when the contract or the API client has no access to BDE.
// BDE export is optional, so in both cases the rest of the security configuration is still exported.
func isBDENotEnabled(err error) bool {
	var apiErr *appsec.Error
	return errors.As(err, &apiErr) &&
		(apiErr.StatusCode == http.StatusNotFound || apiErr.StatusCode == http.StatusForbidden)
}

// addBDEResources fetches BDE profiles and per-policy actions for the config.
// If BDE is not available (API returns 404 or 403), the package-level vars remain empty.
// Any other API error is propagated to the caller.
func addBDEResources(ctx context.Context, configuration *appsec.GetExportConfigurationResponse) error {
	bdeProfiles = nil
	bdeActionsByPolicyID = make(map[string][]bdeActionEntry)

	configID := configuration.ConfigID
	version := configuration.Version

	profilesResp, err := client.ListBehavioralDDoSProfiles(ctx, appsec.ListBehavioralDDoSProfilesRequest{
		ConfigID: configID,
		Version:  version,
	})
	if err != nil {
		if isBDENotEnabled(err) {
			return nil
		}
		return err
	}
	if profilesResp == nil || len(profilesResp.BehavioralDdosProfiles) == 0 {
		return nil
	}

	profileNameByID := make(map[int64]string, len(profilesResp.BehavioralDdosProfiles))
	for _, p := range profilesResp.BehavioralDdosProfiles {
		profileNameByID[p.ProfileID] = p.Name

		var parsed []appsec.BDEAtomicConditionResp
		if len(p.BypassCondition) > 0 {
			var bc appsec.BDEBypassConditionResp
			if jsonErr := json.Unmarshal(p.BypassCondition, &bc); jsonErr == nil {
				parsed = bc.AtomicConditions
			}
		}
		bdeProfiles = append(bdeProfiles, bdeProfileData{
			BehavioralDDoSProfileDetails: p,
			ParsedBypassConditions:       parsed,
		})
	}

	for _, policy := range configuration.SecurityPolicies {
		actionsResp, err := client.ListBehavioralDDoSActions(ctx, appsec.ListBehavioralDDoSActionsRequest{
			ConfigID: configID,
			Version:  version,
			PolicyID: policy.ID,
		})
		if err != nil {
			if isBDENotEnabled(err) {
				continue
			}
			return err
		}
		if actionsResp == nil {
			continue
		}
		for _, a := range actionsResp.BehavioralDdosActions {
			if a.Action == "" || a.Action == "none" {
				continue
			}
			bdeActionsByPolicyID[policy.ID] = append(bdeActionsByPolicyID[policy.ID], bdeActionEntry{
				ProfileID:   a.ProfileID,
				ProfileName: profileNameByID[a.ProfileID],
				Action:      a.Action,
			})
		}
	}

	return nil
}

// getBDEProfiles is a template helper returning the list of BDE profiles for the config.
func getBDEProfiles(_ *appsec.GetExportConfigurationResponse) []bdeProfileData {
	return bdeProfiles
}

// getBDEActionsByPolicyID is a template helper returning the BDE actions for the given policy.
func getBDEActionsByPolicyID(_ *appsec.GetExportConfigurationResponse, policyID string) []bdeActionEntry {
	return bdeActionsByPolicyID[policyID]
}

// exportJSONWithoutKeys returns json string without specified keys
func exportJSONWithoutKeys(source map[string]interface{}, keys ...string) (string, error) {
	// deep copy source by converting to json
	js, err := json.Marshal(source)
	if err != nil {
		return "", err
	}
	dest := make(map[string]interface{})
	err = json.Unmarshal(js, &dest)
	if err != nil {
		return "", err
	}
	for _, key := range keys {
		delete(dest, key)
	}

	js, err = json.MarshalIndent(dest, "", "    ")
	if err != nil {
		return "", err
	}

	return string(js), nil
}

// exportJSONForCustomDefBotsWithoutKeys returns json string without specified keys and categoryId pointing to category resource category_id
func exportJSONForCustomDefBotsWithoutKeys(source map[string]interface{}, categoryData map[string]string, keys ...string) (string, error) {
	// deep copy source by converting to json
	js, err := json.Marshal(source)
	if err != nil {
		return "", err
	}
	dest := make(map[string]interface{})
	err = json.Unmarshal(js, &dest)
	if err != nil {
		return "", err
	}
	for _, key := range keys {
		delete(dest, key)
	}

	// Change the value of the categoryId key
	if _, exists := dest["categoryId"]; exists {
		categoryName, _ := tools.EscapeName(categoryData[dest["categoryId"].(string)])
		dest["categoryId"] = "${akamai_botman_custom_bot_category" + "." + categoryName + "_" + dest["categoryId"].(string) + "." + "category_id}"
	}

	js, err = json.MarshalIndent(dest, "", "    ")
	if err != nil {
		return "", err
	}

	return string(js), nil
}

func buildCategoryMap(source []map[string]interface{}) (map[string]string, error) {
	categoryMap := make(map[string]string)

	for _, category := range source {
		categoryID, ok := category["categoryId"].(string)
		if !ok {
			return nil, errors.New("missing or invalid categoryId")
		}

		categoryName, ok := category["categoryName"].(string)
		if !ok {
			return nil, errors.New("missing or invalid categoryName")
		}

		categoryMap[categoryID] = categoryName
	}

	return categoryMap, nil
}
func getCustomBotCategoryNameByID(customBotCategories []map[string]interface{}, categoryID string) (string, error) {
	for _, category := range customBotCategories {
		if category["categoryId"].(string) == categoryID {
			return tools.EscapeName(category["categoryName"].(string))
		}
	}
	return "", fmt.Errorf("cannot find custom bot category name for id %s", categoryID)
}

// getCustomBotCategoryResourceNamesByIDs returns comma separated custom bot category resource names in the same order as the provided categoryIDs
func getCustomBotCategoryResourceNamesByIDs(customBotCategories []map[string]interface{}, categoryIDs []string) (string, error) {
	customBotCategoryMap := make(map[string]string)
	for _, category := range customBotCategories {
		categoryName, ok := category["categoryName"].(string)
		if !ok {
			return "", errors.New("cannot convert categoryName to string")
		}
		name, err := tools.EscapeName(categoryName)
		if err != nil {
			return "", err
		}
		categoryID, ok := category["categoryId"].(string)
		if !ok {
			return "", errors.New("cannot convert categoryId to string")
		}
		customBotCategoryMap[categoryID] = name
	}
	categoryResourceNames := make([]string, len(categoryIDs))
	for i, categoryID := range categoryIDs {
		categoryName, ok := customBotCategoryMap[categoryID]
		if !ok {
			return "", fmt.Errorf("cannot find custom bot category name for id %s", categoryID)
		}
		categoryResourceNames[i] = fmt.Sprintf("akamai_botman_custom_bot_category.%s_%s.category_id", categoryName, categoryID)
	}
	return strings.Join(categoryResourceNames, ","), nil
}

// getCustomClientResourceNamesByIDs returns comma separated custom-client resource names in the same order as the provided customClientIDs
func getCustomClientResourceNamesByIDs(customClients []map[string]interface{}, customClientIDs []string) (string, error) {
	customClientMap := make(map[string]string)
	for _, customClient := range customClients {
		customClientName, ok := customClient["customClientName"].(string)
		if !ok {
			return "", fmt.Errorf("cannot convert custom client name %s to string", customClient["customClientName"])
		}
		name, err := tools.EscapeName(customClientName)
		if err != nil {
			return "", err
		}
		customClientID, ok := customClient["customClientId"].(string)
		if !ok {
			return "", errors.New("cannot convert customClientId to string")
		}
		customClientMap[customClientID] = name
	}
	customClientResourceNames := make([]string, len(customClientIDs))
	for i, customClientID := range customClientIDs {
		customClientName, ok := customClientMap[customClientID]
		if !ok {
			return "", fmt.Errorf("cannot find custom client name for id %s", customClientID)
		}
		customClientResourceNames[i] = fmt.Sprintf("akamai_botman_custom_client.%s_%s.custom_client_id", customClientName, customClientID)
	}
	return strings.Join(customClientResourceNames, ",\n"), nil
}

// getContentProtectionRuleResourceNamesByIDs returns comma separated content-protection-rule resource names in the same order as the provided contentProtectionRuleIDs
func getContentProtectionRuleResourceNamesByIDs(policyID string, contentProtectionRules []map[string]interface{}, contentProtectionRuleIDs []string) (string, error) {
	contentProtectionRuleMap := make(map[string]string)
	for _, contentProtectionRule := range contentProtectionRules {
		contentProtectionRuleName, ok := contentProtectionRule["contentProtectionRuleName"].(string)
		if !ok {
			return "", fmt.Errorf("cannot convert content protection rule name %s to string", contentProtectionRule["contentProtectionRuleName"])
		}
		name, err := tools.EscapeName(contentProtectionRuleName)
		if err != nil {
			return "", err
		}
		contentProtectionRuleID, ok := contentProtectionRule["contentProtectionRuleId"].(string)
		if !ok {
			return "", errors.New("cannot convert contentProtectionRuleId to string")
		}
		contentProtectionRuleMap[contentProtectionRuleID] = name
	}
	contentProtectionRuleResourceNames := make([]string, len(contentProtectionRuleIDs))
	for i, contentProtectionRuleID := range contentProtectionRuleIDs {
		contentProtectionRuleName, ok := contentProtectionRuleMap[contentProtectionRuleID]
		if !ok {
			return "", fmt.Errorf("cannot find content protection rule for id %s", contentProtectionRuleID)
		}
		contentProtectionRuleResourceNames[i] = fmt.Sprintf("akamai_botman_content_protection_rule.%s_%s_%s.content_protection_rule_id", policyID, contentProtectionRuleName, contentProtectionRuleID)
	}
	return strings.Join(contentProtectionRuleResourceNames, ",\n"), nil
}

// Get the protected hosts by policy id
func getProtectedHostsByID(configuration *appsec.GetExportConfigurationResponse, id string) ([]string, error) {
	protectedHosts := make([]string, 0)
	for _, websiteTarget := range configuration.MatchTargets.WebsiteTargets {
		if websiteTarget.SecurityPolicy.PolicyID == id {
			return websiteTarget.Hostnames, nil
		}
	}
	return protectedHosts, nil
}

// Get the protected hosts by policy id
func getEvaluatedHostsByID(configuration *appsec.GetExportConfigurationResponse, id string) ([]string, error) {
	evaluatingHostnames := make([]string, 0)
	for _, policy := range configuration.Evaluating.SecurityPolicies {
		if policy.SecurityPolicyID == id {
			return policy.Hostnames, nil
		}
	}
	return evaluatingHostnames, nil
}
