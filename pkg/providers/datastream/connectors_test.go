package datastream

import (
	"strings"
	"testing"

	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/datastream"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBuildConnector(t *testing.T) {
	// full sets every destination field to a distinct value, so that an attribute that reads another field fails.
	full := func(destinationType datastream.DestinationType) datastream.Destination {
		return datastream.Destination{
			DestinationType:    destinationType,
			AuthenticationType: datastream.AuthenticationTypeBasic,
			CompressLogs:       true,
			DisplayName:        "the display name",
			Path:               "the/path",
			Endpoint:           "https://the-endpoint.example.com",
			IndexName:          "the-index",
			ServiceAccountName: "the-service-account",
			ProjectID:          "the-project",
			Service:            "the-service",
			Bucket:             "the-bucket",
			Tags:               "the-tags",
			Region:             "the-region",
			AccountName:        "the-account",
			Namespace:          "the-namespace",
			ContainerName:      "the-container",
			Source:             "the-source",
			ContentType:        "the/content-type",
			CustomHeaderName:   "X-The-Header",
			CustomHeaderValue:  "the-header-value",
			TLSHostname:        "the-tls-host.example.com",
			MTLS:               "Enabled",
		}
	}
	str := func(name, value string) TFAttribute { return TFAttribute{Name: name, Value: `"` + value + `"`} }
	boolean := func(name string, value bool) TFAttribute {
		if value {
			return TFAttribute{Name: name, Value: "true"}
		}
		return TFAttribute{Name: name, Value: "false"}
	}
	secret := func(name string) TFAttribute { return TFAttribute{Name: name, Value: "var.datastream_" + name} }
	header := []TFAttribute{str("custom_header_name", "X-The-Header"), str("custom_header_value", "the-header-value")}
	tls := []TFAttribute{str("tls_hostname", "the-tls-host.example.com"), secret("ca_cert"), secret("client_cert"), secret("client_key")}
	join := func(parts ...[]TFAttribute) []TFAttribute {
		var all []TFAttribute
		for _, part := range parts {
			all = append(all, part...)
		}
		return all
	}

	tests := map[string]struct {
		destination datastream.Destination
		key         string
		attributes  []TFAttribute
	}{
		"s3": {
			destination: full(datastream.DestinationTypeS3),
			key:         "s3_connector",
			attributes: []TFAttribute{secret("access_key"), str("bucket", "the-bucket"), str("display_name", "the display name"),
				str("path", "the/path"), str("region", "the-region"), secret("secret_access_key")},
		},
		"s3 without values": {
			destination: datastream.Destination{DestinationType: datastream.DestinationTypeS3},
			key:         "s3_connector",
			attributes: []TFAttribute{secret("access_key"), str("bucket", ""), str("display_name", ""), str("path", ""),
				str("region", ""), secret("secret_access_key")},
		},
		"azure": {
			destination: full(datastream.DestinationTypeAzure),
			key:         "azure_connector",
			attributes: []TFAttribute{secret("access_key"), str("account_name", "the-account"), str("container_name", "the-container"),
				str("display_name", "the display name"), str("path", "the/path")},
		},
		"azure without values": {
			destination: datastream.Destination{DestinationType: datastream.DestinationTypeAzure},
			key:         "azure_connector",
			attributes: []TFAttribute{secret("access_key"), str("account_name", ""), str("container_name", ""),
				str("display_name", ""), str("path", "")},
		},
		"datadog": {
			destination: full(datastream.DestinationTypeDataDog),
			key:         "datadog_connector",
			attributes: []TFAttribute{secret("auth_token"), boolean("compress_logs", true), str("display_name", "the display name"),
				str("endpoint", "https://the-endpoint.example.com"), str("service", "the-service"), str("source", "the-source"),
				str("tags", "the-tags")},
		},
		"datadog without optional values": {
			destination: datastream.Destination{DestinationType: datastream.DestinationTypeDataDog},
			key:         "datadog_connector",
			attributes:  []TFAttribute{secret("auth_token"), boolean("compress_logs", false), str("display_name", ""), str("endpoint", "")},
		},
		"splunk": {
			destination: full(datastream.DestinationTypeSplunk),
			key:         "splunk_connector",
			attributes: join([]TFAttribute{boolean("compress_logs", true), str("display_name", "the display name"),
				str("endpoint", "https://the-endpoint.example.com"), secret("event_collector_token")}, header, tls),
		},
		"splunk without optional values": {
			destination: datastream.Destination{DestinationType: datastream.DestinationTypeSplunk},
			key:         "splunk_connector",
			attributes: []TFAttribute{boolean("compress_logs", false), str("display_name", ""), str("endpoint", ""),
				secret("event_collector_token")},
		},
		"splunk with a TLS hostname without mTLS": {
			destination: datastream.Destination{DestinationType: datastream.DestinationTypeSplunk, TLSHostname: "the-tls-host.example.com"},
			key:         "splunk_connector",
			attributes: []TFAttribute{boolean("compress_logs", false), str("display_name", ""), str("endpoint", ""),
				secret("event_collector_token"), str("tls_hostname", "the-tls-host.example.com"), secret("ca_cert")},
		},
		"gcs": {
			destination: full(datastream.DestinationTypeGcs),
			key:         "gcs_connector",
			attributes: []TFAttribute{str("bucket", "the-bucket"), str("display_name", "the display name"), str("path", "the/path"),
				secret("private_key"), str("project_id", "the-project"), str("service_account_name", "the-service-account")},
		},
		"gcs without optional values": {
			destination: datastream.Destination{DestinationType: datastream.DestinationTypeGcs},
			key:         "gcs_connector",
			attributes: []TFAttribute{str("bucket", ""), str("display_name", ""), secret("private_key"), str("project_id", ""),
				str("service_account_name", "")},
		},
		"https with basic authentication and mtls": {
			destination: full(datastream.DestinationTypeHTTPS),
			key:         "https_connector",
			attributes: join([]TFAttribute{str("authentication_type", "BASIC"), boolean("compress_logs", true),
				str("content_type", "the/content-type"), str("display_name", "the display name"),
				str("endpoint", "https://the-endpoint.example.com"), secret("user_name"), secret("password")}, header, tls),
		},
		"https without authentication and optional values": {
			destination: datastream.Destination{DestinationType: datastream.DestinationTypeHTTPS, AuthenticationType: datastream.AuthenticationTypeNone},
			key:         "https_connector",
			attributes: []TFAttribute{str("authentication_type", "NONE"), boolean("compress_logs", false), str("display_name", ""),
				str("endpoint", "")},
		},
		"sumologic": {
			destination: full(datastream.DestinationTypeSumoLogic),
			key:         "sumologic_connector",
			attributes: join([]TFAttribute{secret("collector_code"), boolean("compress_logs", true), str("content_type", "the/content-type"),
				str("display_name", "the display name"), str("endpoint", "https://the-endpoint.example.com")}, header),
		},
		"sumologic without optional values": {
			destination: datastream.Destination{DestinationType: datastream.DestinationTypeSumoLogic},
			key:         "sumologic_connector",
			attributes: []TFAttribute{secret("collector_code"), boolean("compress_logs", false), str("display_name", ""),
				str("endpoint", "")},
		},
		"oracle": {
			destination: full(datastream.DestinationTypeOracle),
			key:         "oracle_connector",
			attributes: []TFAttribute{secret("access_key"), str("bucket", "the-bucket"), str("display_name", "the display name"),
				str("namespace", "the-namespace"), str("path", "the/path"), str("region", "the-region"), secret("secret_access_key")},
		},
		"oracle without values": {
			destination: datastream.Destination{DestinationType: datastream.DestinationTypeOracle},
			key:         "oracle_connector",
			attributes: []TFAttribute{secret("access_key"), str("bucket", ""), str("display_name", ""), str("namespace", ""),
				str("path", ""), str("region", ""), secret("secret_access_key")},
		},
		"loggly": {
			destination: full(datastream.DestinationTypeLoggly),
			key:         "loggly_connector",
			attributes: join([]TFAttribute{secret("auth_token"), str("content_type", "the/content-type"),
				str("display_name", "the display name"), str("endpoint", "https://the-endpoint.example.com"), str("tags", "the-tags")}, header),
		},
		"loggly without optional values": {
			destination: datastream.Destination{DestinationType: datastream.DestinationTypeLoggly},
			key:         "loggly_connector",
			attributes:  []TFAttribute{secret("auth_token"), str("display_name", ""), str("endpoint", "")},
		},
		"new relic": {
			destination: full(datastream.DestinationTypeNewRelic),
			key:         "new_relic_connector",
			attributes: join([]TFAttribute{secret("auth_token"), str("content_type", "the/content-type"),
				str("display_name", "the display name"), str("endpoint", "https://the-endpoint.example.com")}, header),
		},
		"new relic without optional values": {
			destination: datastream.Destination{DestinationType: datastream.DestinationTypeNewRelic},
			key:         "new_relic_connector",
			attributes:  []TFAttribute{secret("auth_token"), str("display_name", ""), str("endpoint", "")},
		},
		"elasticsearch": {
			destination: full(datastream.DestinationTypeElasticsearch),
			key:         "elasticsearch_connector",
			attributes: join([]TFAttribute{str("content_type", "the/content-type"), str("display_name", "the display name"),
				str("endpoint", "https://the-endpoint.example.com"), str("index_name", "the-index"), secret("user_name"),
				secret("password")}, header, tls),
		},
		"elasticsearch without optional values": {
			destination: datastream.Destination{DestinationType: datastream.DestinationTypeElasticsearch},
			key:         "elasticsearch_connector",
			attributes: []TFAttribute{str("display_name", ""), str("endpoint", ""), str("index_name", ""), secret("user_name"),
				secret("password")},
		},
		"s3 compatible": {
			destination: full(datastream.DestinationTypeS3Compatible),
			key:         "s3_compatible_connector",
			attributes: []TFAttribute{secret("access_key"), str("bucket", "the-bucket"), str("display_name", "the display name"),
				str("endpoint", "https://the-endpoint.example.com"), str("path", "the/path"), str("region", "the-region"),
				secret("secret_access_key")},
		},
		"s3 compatible without optional values": {
			destination: datastream.Destination{DestinationType: datastream.DestinationTypeS3Compatible},
			key:         "s3_compatible_connector",
			attributes: []TFAttribute{secret("access_key"), str("bucket", ""), str("display_name", ""), str("endpoint", ""),
				str("region", ""), secret("secret_access_key")},
		},
		"trafficpeak": {
			destination: full(datastream.DestinationTypeTrafficPeak),
			key:         "trafficpeak_connector",
			attributes: join([]TFAttribute{str("authentication_type", "BASIC"), boolean("compress_logs", true),
				str("content_type", "the/content-type"), str("display_name", "the display name"), secret("endpoint"),
				secret("user_name"), secret("password")}, header),
		},
		"trafficpeak without optional values": {
			destination: datastream.Destination{DestinationType: datastream.DestinationTypeTrafficPeak},
			key:         "trafficpeak_connector",
			attributes: []TFAttribute{str("authentication_type", ""), boolean("compress_logs", false), str("content_type", ""),
				str("display_name", ""), secret("endpoint"), secret("user_name"), secret("password")},
		},
		"dynatrace": {
			destination: full(datastream.DestinationTypeDynatrace),
			key:         "dynatrace_connector",
			attributes: join([]TFAttribute{secret("api_token"), str("display_name", "the display name"),
				str("endpoint", "https://the-endpoint.example.com")}, header),
		},
		"dynatrace without optional values": {
			destination: datastream.Destination{DestinationType: datastream.DestinationTypeDynatrace},
			key:         "dynatrace_connector",
			attributes:  []TFAttribute{secret("api_token"), str("display_name", ""), str("endpoint", "")},
		},
	}

	tested := map[string]bool{}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			connector, err := buildConnector(test.destination, variablePrefix)
			require.NoError(t, err)
			assert.Equal(t, test.key, connector.Key)
			assert.Equal(t, test.attributes, connector.Attributes)

			// Every secret attribute has a sensitive variable. Only the CA certificate is optional, because only a
			// destination with a certificate from a private certification authority needs it.
			var expectedVariables, variables []string
			for _, attribute := range test.attributes {
				if strings.HasPrefix(attribute.Value, "var.") {
					expectedVariables = append(expectedVariables, strings.TrimPrefix(attribute.Value, "var."))
				}
			}
			for _, variable := range connector.Variables {
				variables = append(variables, variable.Name)
				assert.Equal(t, variable.Name == "datastream_ca_cert", variable.Optional, "optional %s", variable.Name)
				assert.NotEmpty(t, variable.Description)
			}
			assert.Equal(t, expectedVariables, variables)
		})
		tested[test.key] = true
	}
	assert.Len(t, tested, len(connectorKeys), "every destination type of the SDK needs a test case")
}

func TestTrafficPeakEndpointIsSecret(t *testing.T) {
	connector, err := buildConnector(datastream.Destination{
		DestinationType: datastream.DestinationTypeTrafficPeak,
		Endpoint:        "https://demo.trafficpeak.live/ingest/event?table=cloud.logs&transform=default&token=s3cr3t",
	}, variablePrefix)
	require.NoError(t, err)

	assert.Contains(t, connector.Attributes, TFAttribute{Name: "endpoint", Value: "var.datastream_endpoint"})
	require.Equal(t, "datastream_endpoint", connector.Variables[0].Name)
	assert.Equal(t, "The TrafficPeak endpoint with its ingest token, in the "+
		"https://demo.trafficpeak.live/ingest/event?table=cloud.logs&transform=default&token=<token> format.",
		connector.Variables[0].Description)
	for _, attribute := range connector.Attributes {
		assert.NotContains(t, attribute.Value, "s3cr3t")
	}
	for _, variable := range connector.Variables {
		assert.NotContains(t, variable.Description, "s3cr3t")
	}
}

func TestRedactToken(t *testing.T) {
	tests := map[string]string{
		"https://h/ingest/event?table=t&token=abc":           "https://h/ingest/event?table=t&token=<token>",
		"https://h/ingest/event?token=abc&table=t":           "https://h/ingest/event?token=<token>&table=t",
		"https://h/ingest/event?table=t&mytoken=x&token=abc": "https://h/ingest/event?table=t&mytoken=x&token=<token>",
		"https://h/ingest/event?table=t":                     "https://h/ingest/event?table=t",
		"":                                                   "https://<host>/ingest/event?table=<tablename>&token=<token>",
	}
	for endpoint, expected := range tests {
		t.Run(endpoint, func(t *testing.T) {
			assert.Equal(t, expected, redactToken(endpoint))
		})
	}
}
