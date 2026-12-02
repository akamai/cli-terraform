package datastream

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"

	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/datastream"
	"github.com/akamai/cli-terraform/v3/pkg/tools"
)

type (
	// TFConnector represents the connector block of a stream, which configures its destination.
	TFConnector struct {
		// Key is the name of the connector block, for example `s3_connector`.
		Key        string
		Attributes []TFAttribute
		// Variables are the secrets of the destination, which the API doesn't return.
		Variables []TFVariable
	}

	// TFAttribute is an attribute of a connector block with its value as an HCL expression.
	TFAttribute struct {
		Name  string
		Value string
	}

	// TFVariable is a sensitive variable that holds a secret of the destination.
	TFVariable struct {
		Name        string
		Description string
		// Optional variables default to null, so the attribute isn't set unless the user sets the variable.
		Optional bool
	}
)

// variablePrefix keeps the variables of the destination of a single stream apart from the variables of other
// exports. An export of several streams prefixes the variables with the resource name of each stream instead.
const variablePrefix = "datastream_"

// connectorKeys maps the destination types to the connector blocks of the `akamai_datastream` resource.
var connectorKeys = map[datastream.DestinationType]string{
	datastream.DestinationTypeAzure:         "azure_connector",
	datastream.DestinationTypeS3:            "s3_connector",
	datastream.DestinationTypeDataDog:       "datadog_connector",
	datastream.DestinationTypeSplunk:        "splunk_connector",
	datastream.DestinationTypeGcs:           "gcs_connector",
	datastream.DestinationTypeHTTPS:         "https_connector",
	datastream.DestinationTypeSumoLogic:     "sumologic_connector",
	datastream.DestinationTypeOracle:        "oracle_connector",
	datastream.DestinationTypeLoggly:        "loggly_connector",
	datastream.DestinationTypeNewRelic:      "new_relic_connector",
	datastream.DestinationTypeElasticsearch: "elasticsearch_connector",
	datastream.DestinationTypeS3Compatible:  "s3_compatible_connector",
	datastream.DestinationTypeTrafficPeak:   "trafficpeak_connector",
	datastream.DestinationTypeDynatrace:     "dynatrace_connector",
}

// connectorsWithoutFilenameOptions are the connectors that don't accept `upload_file_prefix` and
// `upload_file_suffix`, because their destinations don't receive files.
var connectorsWithoutFilenameOptions = []string{
	"datadog_connector",
	"elasticsearch_connector",
	"https_connector",
	"loggly_connector",
	"new_relic_connector",
	"splunk_connector",
	"sumologic_connector",
	"trafficpeak_connector",
	"dynatrace_connector",
}

func connectorHasFilenameOptions(connectorKey string) bool {
	return !slices.Contains(connectorsWithoutFilenameOptions, connectorKey)
}

// connectorBuilder collects the attributes and variables of a connector block in the order they are added.
type connectorBuilder struct {
	connector      TFConnector
	variablePrefix string
}

// str sets a string attribute.
func (b *connectorBuilder) str(name, value string) {
	b.connector.Attributes = append(b.connector.Attributes, TFAttribute{Name: name, Value: quote(value)})
}

// optStr sets a string attribute that the provider doesn't require, only when it has a value.
func (b *connectorBuilder) optStr(name, value string) {
	if value != "" {
		b.str(name, value)
	}
}

func (b *connectorBuilder) boolean(name string, value bool) {
	b.connector.Attributes = append(b.connector.Attributes, TFAttribute{Name: name, Value: strconv.FormatBool(value)})
}

// secret sets an attribute that the API doesn't return to a sensitive variable.
func (b *connectorBuilder) secret(name, description string, optional bool) {
	variable := b.variablePrefix + name
	b.connector.Attributes = append(b.connector.Attributes, TFAttribute{Name: name, Value: "var." + variable})
	b.connector.Variables = append(b.connector.Variables, TFVariable{Name: variable, Description: description, Optional: optional})
}

// customHeader sets the optional custom header of HTTP-based destinations.
func (b *connectorBuilder) customHeader(d datastream.Destination) {
	b.optStr("custom_header_name", d.CustomHeaderName)
	b.optStr("custom_header_value", d.CustomHeaderValue)
}

// tls sets the TLS options of a destination. The API doesn't return the certificates, so the export adds variables
// for them only when the destination uses them. The client certificate and key are required for an mTLS destination,
// because a request without them would turn mTLS off. The CA certificate is optional, because only a destination
// with a certificate from a private certification authority needs it.
func (b *connectorBuilder) tls(d datastream.Destination) {
	b.optStr("tls_hostname", d.TLSHostname)
	// The provider reads mTLS as enabled with the same value.
	mTLS := d.MTLS == "Enabled"
	if mTLS || d.TLSHostname != "" {
		b.secret("ca_cert", "The certification authority (CA) certificate used to verify the destination's certificate.", true)
	}
	if mTLS {
		b.secret("client_cert", "The client certificate for mTLS authentication with the destination.", false)
		b.secret("client_key", "The client private key for mTLS authentication with the destination.", false)
	}
}

// buildConnector returns the connector block of the destination.
func buildConnector(d datastream.Destination, variablePrefix string) (TFConnector, error) {
	key, ok := connectorKeys[d.DestinationType]
	if !ok {
		return TFConnector{}, fmt.Errorf("%w: destination type %q", ErrUnsupportedStream, d.DestinationType)
	}
	b := &connectorBuilder{connector: TFConnector{Key: key}, variablePrefix: variablePrefix}

	switch d.DestinationType {
	case datastream.DestinationTypeS3:
		b.secret("access_key", "The access key identifier of the Amazon S3 bucket.", false)
		b.str("bucket", d.Bucket)
		b.str("display_name", d.DisplayName)
		b.str("path", d.Path)
		b.str("region", d.Region)
		b.secret("secret_access_key", "The secret access key of the Amazon S3 bucket.", false)
	case datastream.DestinationTypeAzure:
		b.secret("access_key", "The access key of the Azure Storage account.", false)
		b.str("account_name", d.AccountName)
		b.str("container_name", d.ContainerName)
		b.str("display_name", d.DisplayName)
		b.str("path", d.Path)
	case datastream.DestinationTypeDataDog:
		b.secret("auth_token", "The API key of the Datadog account.", false)
		b.boolean("compress_logs", d.CompressLogs)
		b.str("display_name", d.DisplayName)
		b.str("endpoint", d.Endpoint)
		b.optStr("service", d.Service)
		b.optStr("source", d.Source)
		b.optStr("tags", d.Tags)
	case datastream.DestinationTypeSplunk:
		b.boolean("compress_logs", d.CompressLogs)
		b.str("display_name", d.DisplayName)
		b.str("endpoint", d.Endpoint)
		b.secret("event_collector_token", "The HTTP Event Collector token of the Splunk account.", false)
		b.customHeader(d)
		b.tls(d)
	case datastream.DestinationTypeGcs:
		b.str("bucket", d.Bucket)
		b.str("display_name", d.DisplayName)
		b.optStr("path", d.Path)
		b.secret("private_key", "The private key of the Google Cloud Storage service account.", false)
		b.str("project_id", d.ProjectID)
		b.str("service_account_name", d.ServiceAccountName)
	case datastream.DestinationTypeHTTPS:
		b.str("authentication_type", string(d.AuthenticationType))
		b.boolean("compress_logs", d.CompressLogs)
		b.optStr("content_type", d.ContentType)
		b.str("display_name", d.DisplayName)
		b.str("endpoint", d.Endpoint)
		if d.AuthenticationType == datastream.AuthenticationTypeBasic {
			b.secret("user_name", "The user name for basic authentication with the HTTPS endpoint.", false)
			b.secret("password", "The password for basic authentication with the HTTPS endpoint.", false)
		}
		b.customHeader(d)
		b.tls(d)
	case datastream.DestinationTypeSumoLogic:
		b.secret("collector_code", "The collector code of the Sumo Logic HTTP source.", false)
		b.boolean("compress_logs", d.CompressLogs)
		b.optStr("content_type", d.ContentType)
		b.str("display_name", d.DisplayName)
		b.str("endpoint", d.Endpoint)
		b.customHeader(d)
	case datastream.DestinationTypeOracle:
		b.secret("access_key", "The access key identifier of the Oracle Cloud Storage bucket.", false)
		b.str("bucket", d.Bucket)
		b.str("display_name", d.DisplayName)
		b.str("namespace", d.Namespace)
		b.str("path", d.Path)
		b.str("region", d.Region)
		b.secret("secret_access_key", "The secret access key of the Oracle Cloud Storage bucket.", false)
	case datastream.DestinationTypeLoggly:
		b.secret("auth_token", "The customer token of the Loggly account.", false)
		b.optStr("content_type", d.ContentType)
		b.str("display_name", d.DisplayName)
		b.str("endpoint", d.Endpoint)
		b.optStr("tags", d.Tags)
		b.customHeader(d)
	case datastream.DestinationTypeNewRelic:
		b.secret("auth_token", "The API key of the New Relic account.", false)
		b.optStr("content_type", d.ContentType)
		b.str("display_name", d.DisplayName)
		b.str("endpoint", d.Endpoint)
		b.customHeader(d)
	case datastream.DestinationTypeElasticsearch:
		b.optStr("content_type", d.ContentType)
		b.str("display_name", d.DisplayName)
		b.str("endpoint", d.Endpoint)
		b.str("index_name", d.IndexName)
		b.secret("user_name", "The user name of the Elasticsearch account.", false)
		b.secret("password", "The password of the Elasticsearch account.", false)
		b.customHeader(d)
		b.tls(d)
	case datastream.DestinationTypeS3Compatible:
		b.secret("access_key", "The access key identifier of the S3-compatible bucket.", false)
		b.str("bucket", d.Bucket)
		b.str("display_name", d.DisplayName)
		b.str("endpoint", d.Endpoint)
		b.optStr("path", d.Path)
		b.str("region", d.Region)
		b.secret("secret_access_key", "The secret access key of the S3-compatible bucket.", false)
	case datastream.DestinationTypeTrafficPeak:
		b.str("authentication_type", string(d.AuthenticationType))
		b.boolean("compress_logs", d.CompressLogs)
		b.str("content_type", d.ContentType)
		b.str("display_name", d.DisplayName)
		// The endpoint of TrafficPeak contains the ingest token, so it's a secret too.
		b.secret("endpoint", "The TrafficPeak endpoint with its ingest token, in the "+redactToken(d.Endpoint)+" format.", false)
		b.secret("user_name", "The user name for basic authentication with TrafficPeak.", false)
		b.secret("password", "The password for basic authentication with TrafficPeak.", false)
		b.customHeader(d)
	case datastream.DestinationTypeDynatrace:
		b.secret("api_token", "The API token of the Dynatrace environment.", false)
		b.str("display_name", d.DisplayName)
		b.str("endpoint", d.Endpoint)
		b.customHeader(d)
	}
	return b.connector, nil
}

// tokenParameter matches the value of the token query parameter of an endpoint URL.
var tokenParameter = regexp.MustCompile(`([?&]token=)[^&]*`)

// redactToken returns the endpoint with the value of its token query parameter replaced with `<token>`, so that the
// description of the variable tells which endpoint to set without revealing the token.
func redactToken(endpoint string) string {
	if endpoint == "" {
		return "https://<host>/ingest/event?table=<tablename>&token=<token>"
	}
	return tokenParameter.ReplaceAllString(endpoint, "${1}<token>")
}

// quote returns the value as an HCL string literal.
func quote(value string) string {
	return `"` + tools.EscapeQuotedStringLit(value) + `"`
}
