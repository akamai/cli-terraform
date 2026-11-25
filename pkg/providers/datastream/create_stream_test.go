package datastream

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/datastream"
	v4 "github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/datastream/v4"
	"github.com/akamai/cli-terraform/v3/pkg/templates"
	"github.com/akamai/cli/v2/pkg/terminal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

const testStreamID = int64(12345)

// The errors of the SDK methods that the tests mock: the sentinel error of the method, from EdgeGrid, wrapping the
// EdgeGrid sentinel error of the failure, the way the SDK reports a failed request. The export tells the failures
// apart only with errors.Is and these sentinels, so the tests don't build API error responses, except for a failure
// that EdgeGrid has no sentinel for, such as a V4 server error.
var (
	errNotFoundV3  = fmt.Errorf("%w: %w", datastream.ErrGetStream, datastream.ErrNotFound)
	errForbidden   = fmt.Errorf("%w: %w", datastream.ErrGetStream, datastream.ErrForbidden)
	errUnavailable = fmt.Errorf("%w: %w", datastream.ErrGetStream, datastream.ErrServerError)
	errV4Rejection = fmt.Errorf("%w: %w", datastream.ErrGetStream, datastream.ErrDeliveryManagerStream)

	errV4NotFound    = fmt.Errorf("%w: %w", v4.ErrGetStream, v4.ErrNotFound)
	errV4Forbidden   = fmt.Errorf("%w: %w", v4.ErrGetStream, v4.ErrForbidden)
	errV4ServerError = fmt.Errorf("%w: %w", v4.ErrGetStream, &v4.Error{Status: 500, Title: "Internal Server Error"})
	errV4Unavailable = fmt.Errorf("%w: %w", v4.ErrGetStream, v4.ErrServiceUnavailable)
)

func ptr[T any](v T) *T { return &v }

func delimiter(d datastream.DelimiterType) *datastream.DelimiterType { return &d }

// v3Stream returns a CDN stream with an S3 destination, which the test cases change.

func v3Stream() *datastream.DetailedStreamVersion {
	return &datastream.DetailedStreamVersion{
		StreamID:        testStreamID,
		StreamName:      "my stream",
		StreamVersion:   3,
		StreamStatus:    datastream.StreamStatusActivated,
		ContractID:      "1-ABCDE",
		GroupID:         98765,
		CollectMidgress: true,
		DatasetFields: []datastream.DataSetField{
			{DatasetFieldID: 1002}, {DatasetFieldID: 1000}, {DatasetFieldID: midgressDatasetField}, {DatasetFieldID: 1001},
		},
		DeliveryConfiguration: datastream.DeliveryConfiguration{
			Delimiter:        delimiter(datastream.DelimiterTypeSpace),
			Format:           datastream.FormatTypeStructured,
			Frequency:        datastream.Frequency{IntervalInSeconds: 30},
			UploadFilePrefix: "logs",
			UploadFileSuffix: "ds",
		},
		Destination: datastream.Destination{
			DestinationType: datastream.DestinationTypeS3,
			DisplayName:     "s3 \"logs\"",
			Bucket:          "my-bucket",
			Path:            "log/edgelogs",
			Region:          "us-east-1",
			CompressLogs:    true,
		},
		NotificationEmails: []string{"b@example.com", "a@example.com"},
		Properties:         []datastream.Property{{PropertyID: 222}, {PropertyID: 111}},
		SamplingPercentage: 100,
	}
}

func expectV3(m *datastream.Mock, logType datastream.LogType, stream *datastream.DetailedStreamVersion, err error) {
	m.On("GetStream", mock.Anything, datastream.GetStreamRequest{StreamID: testStreamID, LogType: logType}).
		Return(stream, err).Once()
}

func expectV4(m4 *v4.Mock, stream *v4.GetStreamResponse, err error) {
	m4.On("GetStream", mock.Anything, v4.GetStreamRequest{StreamID: testStreamID}).Return(stream, err).Once()
}

func expectNotFound(m *datastream.Mock, logTypes ...datastream.LogType) {
	for _, logType := range logTypes {
		expectV3(m, logType, nil, errNotFoundV3)
	}
}

func v4StreamResponse() *v4.GetStreamResponse {
	return &v4.GetStreamResponse{
		ID:                 testStreamID,
		Name:               "dm-stream",
		StreamType:         "cdn",
		Status:             ptr("inactive"),
		SamplingPercentage: ptr(int64(50)),
		NotificationEmails: []string{"ops@example.com"},
		Fields:             []v4.Field{{ID: 1000}, {ID: 2010}},
		Destination: &v4.StreamDestinationDetails{Details: map[string]any{
			"destinationType":    "gcs",
			"displayName":        "gcs logs",
			"bucket":             "gcs-bucket",
			"projectId":          "my-project",
			"serviceAccountName": "sa@my-project.iam.gserviceaccount.com",
		}},
		Delivery: &v4.DeliveryDetails{
			Format:                ptr("json"),
			Compression:           ptr("gzip"),
			UploadIntervalSeconds: ptr(int64(60)),
			UploadFilePrefix:      ptr(""),
			UploadFileSuffix:      ptr("ds"),
		},
		Objects: []v4.StreamObjectDetails{
			{EnvironmentID: ptr(int64(9002))},
			{PropertyID: ptr(int64(333))},
			{EnvironmentID: ptr(int64(9001))},
		},
	}
}

func TestCreateStream(t *testing.T) {
	tests := map[string]struct {
		dir                    string
		logType                string
		init                   func(*datastream.Mock, *v4.Mock)
		edgercPath             string
		configSection          string
		withError              string
		buildTemplateProcessor func(t *testing.T) templates.TemplateProcessor
	}{
		"cdn stream with s3 destination": {
			dir: "cdn_s3",
			init: func(m *datastream.Mock, m4 *v4.Mock) {
				expectV4(m4, nil, errV4Unavailable)
				expectV3(m, datastream.LogTypeCDN, v3Stream(), nil)
			},
		},
		"cdn stream with a tab delimiter": {
			dir: "cdn_s3_tab_delimiter",
			init: func(m *datastream.Mock, m4 *v4.Mock) {
				stream := v3Stream()
				stream.DeliveryConfiguration.Delimiter = datastream.DelimiterTypePtr(datastream.DelimiterTypeTab)
				expectV4(m4, nil, errV4Unavailable)
				expectV3(m, datastream.LogTypeCDN, stream, nil)
			},
		},
		"cdn stream with the faster latency profile": {
			dir: "cdn_s3_faster_latency",
			init: func(m *datastream.Mock, m4 *v4.Mock) {
				stream := v3Stream()
				stream.EnableFasterLatency = ptr(true)
				expectV4(m4, nil, errV4Unavailable)
				expectV3(m, datastream.LogTypeCDN, stream, nil)
			},
		},
		"delivery manager stream with the completeness latency profile": {
			dir:     "delivery_manager_gcs_completeness",
			logType: "CDN",
			init: func(_ *datastream.Mock, m4 *v4.Mock) {
				stream := v4StreamResponse()
				stream.EnableFasterLatency = ptr(false)
				stream.EnableCompleteness = ptr(true)
				expectV4(m4, stream, nil)
			},
		},
		"non-default edgerc path and section": {
			dir: "non_default_edgerc",
			init: func(m *datastream.Mock, m4 *v4.Mock) {
				expectV4(m4, nil, errV4Unavailable)
				expectV3(m, datastream.LogTypeCDN, v3Stream(), nil)
			},
			edgercPath:    "/non/default/path/.edgerc",
			configSection: "other-section",
		},
		"windows edgerc path and section with special characters": {
			dir: "windows_edgerc",
			init: func(m *datastream.Mock, m4 *v4.Mock) {
				expectV3(m, datastream.LogTypeCDN, v3Stream(), nil)
				expectV4(m4, nil, errV4Unavailable)
			},
			// The backslashes and the quote must be escaped, or Terraform reads them as escape sequences.
			edgercPath:    `C:\Users\alice\.edgerc`,
			configSection: `team "a"`,
		},
		"appsec stream with https destination, basic authentication and mtls": {
			dir: "appsec_https",
			init: func(m *datastream.Mock, _ *v4.Mock) {
				stream := v3Stream()
				stream.StreamName = "1-appsec"
				stream.StreamStatus = datastream.StreamStatusDeactivated
				stream.CollectMidgress = false
				stream.DatasetFields = nil
				stream.Properties = nil
				stream.SamplingPercentage = 0
				stream.NotificationEmails = nil
				stream.AppSecConfigs = []datastream.AppSecConfig{{AppSecID: 77}, {AppSecID: 66}}
				stream.DeliveryConfiguration = datastream.DeliveryConfiguration{
					Format: datastream.FormatTypeJson, Frequency: datastream.Frequency{IntervalInSeconds: 60},
					UploadFilePrefix: "ak", UploadFileSuffix: "ds",
				}
				stream.Destination = datastream.Destination{
					DestinationType:    datastream.DestinationTypeHTTPS,
					AuthenticationType: datastream.AuthenticationTypeBasic,
					DisplayName:        "https",
					Endpoint:           "https://logs.example.com/ingest",
					ContentType:        "application/json",
					CustomHeaderName:   "X-Source",
					CustomHeaderValue:  "akamai",
					TLSHostname:        "logs.example.com",
					MTLS:               "Enabled",
				}
				expectNotFound(m, datastream.LogTypeCDN)
				expectV3(m, datastream.LogTypeAppSec, stream, nil)
			},
		},
		"answerx stream with splunk destination and log type flag": {
			dir:     "answerx_splunk",
			logType: "answerx",
			init: func(m *datastream.Mock, _ *v4.Mock) {
				stream := v3Stream()
				stream.CollectMidgress = false
				stream.Properties = nil
				stream.AnswerXServiceIDs = []datastream.AnswerXServiceDetail{{SSID: 5}, {SSID: 3}}
				stream.Destination = datastream.Destination{
					DestinationType: datastream.DestinationTypeSplunk,
					DisplayName:     "splunk",
					Endpoint:        "https://splunk.example.com:8088/services/collector/raw",
					CompressLogs:    true,
				}
				expectV3(m, datastream.LogTypeAnswerX, stream, nil)
			},
		},
		"edgeworkers stream with datadog destination": {
			dir: "edgeworkers_datadog",
			init: func(m *datastream.Mock, _ *v4.Mock) {
				stream := v3Stream()
				stream.StreamName = "ew"
				stream.CollectMidgress = false
				stream.Properties = nil
				stream.Destination = datastream.Destination{
					DestinationType: datastream.DestinationTypeDataDog,
					DisplayName:     "datadog",
					Endpoint:        "https://http-intake.logs.datadoghq.com/v1/input",
					Service:         "edge",
					Tags:            "env:prod",
				}
				expectNotFound(m, datastream.LogTypeCDN, datastream.LogTypeAppSec, datastream.LogTypeAnswerX)
				expectV3(m, datastream.LogTypeEdgeWorkers, stream, nil)
			},
		},
		"edns stream with sumo logic destination": {
			dir:     "edns_sumologic",
			logType: "EDNS",
			init: func(m *datastream.Mock, _ *v4.Mock) {
				stream := v3Stream()
				stream.StreamName = "edns"
				stream.CollectMidgress = false
				stream.Properties = nil
				stream.Zones = []datastream.Zone{{ZoneID: 1, ZoneName: "example.com"}, {ZoneID: 2, ZoneName: "example.net"}}
				stream.Destination = datastream.Destination{
					DestinationType: datastream.DestinationTypeSumoLogic,
					DisplayName:     "sumo",
					Endpoint:        "https://endpoint.collection.sumologic.com/receiver/v1/http",
					ContentType:     "application/json",
					CompressLogs:    true,
				}
				expectV3(m, datastream.LogTypeEDNS, stream, nil)
			},
		},
		"gtm stream with elasticsearch destination": {
			dir:     "gtm_elasticsearch",
			logType: "GTM",
			init: func(m *datastream.Mock, _ *v4.Mock) {
				stream := v3Stream()
				stream.StreamName = "gtm"
				stream.CollectMidgress = false
				stream.Properties = []datastream.Property{{PropertyName: "www"}, {PropertyName: "api"}}
				stream.Destination = datastream.Destination{
					DestinationType: datastream.DestinationTypeElasticsearch,
					DisplayName:     "elastic",
					Endpoint:        "https://elastic.example.com/_bulk",
					IndexName:       "akamai",
				}
				expectV3(m, datastream.LogTypeGTM, stream, nil)
			},
		},
		"cdn stream read with the v4 api": {
			dir: "delivery_manager_gcs",
			init: func(m *datastream.Mock, m4 *v4.Mock) {
				// The V3 API tells that the stream is a CDN stream, which the V4 API then reads.
				expectV3(m, datastream.LogTypeCDN, v3Stream(), nil)
				expectV4(m4, v4StreamResponse(), nil)
			},
		},
		"cdn log type flag reads the stream with the v4 api": {
			dir:     "delivery_manager_gcs",
			logType: "CDN",
			init: func(_ *datastream.Mock, m4 *v4.Mock) {
				expectV4(m4, v4StreamResponse(), nil)
			},
		},
		"cdn log type flag falls back to the v3 api when the v4 api isn't available": {
			dir:     "cdn_s3",
			logType: "cdn",
			init: func(m *datastream.Mock, m4 *v4.Mock) {
				expectV4(m4, nil, errV4Unavailable)
				expectV3(m, datastream.LogTypeCDN, v3Stream(), nil)
			},
		},
		"falls back to the v3 api when the client can't access the v4 api": {
			dir: "cdn_s3",
			init: func(m *datastream.Mock, m4 *v4.Mock) {
				expectV4(m4, nil, errV4Forbidden)
				expectV3(m, datastream.LogTypeCDN, v3Stream(), nil)
			},
		},
		"reads a stream of another log type with the v3 api only": {
			dir: "appsec_v3_only",
			init: func(m *datastream.Mock, _ *v4.Mock) {
				// The V4 API serves only CDN streams, so it isn't called for another log type.
				expectNotFound(m, datastream.LogTypeCDN)
				stream := v3Stream()
				stream.StreamName = "1-appsec"
				stream.DatasetFields = nil
				stream.Properties = nil
				stream.AppSecConfigs = []datastream.AppSecConfig{{AppSecID: 77}}
				expectV3(m, datastream.LogTypeAppSec, stream, nil)
			},
		},
		"delivery manager stream with environments and midgress": {
			dir: "delivery_manager_new_relic",
			init: func(m *datastream.Mock, m4 *v4.Mock) {
				// The V3 API rejects the stream, which has Delivery Manager configurations, so the V4 API reads it.
				expectV3(m, datastream.LogTypeCDN, nil, errV4Rejection)
				stream := v4StreamResponse()
				stream.Status = ptr("active")
				stream.CollectMidgress = ptr(true)
				// field 1000 is shared by general and WebSocket logs, and field 3001 is a WebSocket field only.
				stream.Fields = []v4.Field{{ID: 1000}, {ID: midgressDatasetField}, {ID: 3001, Type: ptr("WebSocket")}, {ID: 1000, Type: ptr("websocket")}}
				stream.Objects = []v4.StreamObjectDetails{{EnvironmentID: ptr(int64(9001))}}
				stream.Delivery.FieldDelimiter = ptr("space")
				stream.Delivery.Format = ptr("structured")
				stream.Destination = &v4.StreamDestinationDetails{Details: map[string]any{
					"destinationType": "NEWRELIC",
					"displayName":     "new relic",
					"endpoint":        "https://log-api.newrelic.com/log/v1",
					"contentType":     "application/json",
				}}
				expectV4(m4, stream, nil)
			},
		},
		"trafficpeak endpoint that released provider versions reject": {
			dir: "cdn_trafficpeak_transform",
			init: func(m *datastream.Mock, m4 *v4.Mock) {
				expectV4(m4, nil, errV4Unavailable)
				stream := v3Stream()
				stream.Destination = datastream.Destination{
					DestinationType:    datastream.DestinationTypeTrafficPeak,
					AuthenticationType: datastream.AuthenticationTypeBasic,
					DisplayName:        "tp",
					ContentType:        "application/json",
					CompressLogs:       true,
					Endpoint:           "https://tp.example.com/ingest/event?table=logs&transform=default&token=s3cr3t",
				}
				expectV3(m, datastream.LogTypeCDN, stream, nil)
			},
		},
		"cdn stream with azure destination": {
			dir: "cdn_azure",
			init: func(m *datastream.Mock, m4 *v4.Mock) {
				expectV4(m4, nil, errV4Unavailable)
				stream := v3Stream()
				stream.Destination = datastream.Destination{
					DestinationType: datastream.DestinationTypeAzure,
					DisplayName:     "azure",
					AccountName:     "storageaccount",
					ContainerName:   "logs",
					Path:            "edge/logs",
					CompressLogs:    true,
				}
				expectV3(m, datastream.LogTypeCDN, stream, nil)
			},
		},
		"cdn stream with loggly destination": {
			dir: "cdn_loggly",
			init: func(m *datastream.Mock, m4 *v4.Mock) {
				expectV4(m4, nil, errV4Unavailable)
				stream := v3Stream()
				stream.Destination = datastream.Destination{
					DestinationType:   datastream.DestinationTypeLoggly,
					DisplayName:       "loggly",
					Endpoint:          "https://logs-01.loggly.com/inputs",
					Tags:              "edge,cdn",
					ContentType:       "application/json",
					CustomHeaderName:  "X-Origin",
					CustomHeaderValue: "akamai",
				}
				expectV3(m, datastream.LogTypeCDN, stream, nil)
			},
		},
		"cdn stream with oracle destination": {
			dir: "cdn_oracle",
			init: func(m *datastream.Mock, m4 *v4.Mock) {
				expectV4(m4, nil, errV4Unavailable)
				stream := v3Stream()
				stream.Destination = datastream.Destination{
					DestinationType: datastream.DestinationTypeOracle,
					DisplayName:     "oracle",
					Bucket:          "oci-bucket",
					Namespace:       "tenancy-namespace",
					Path:            "edge/logs",
					Region:          "us-ashburn-1",
					CompressLogs:    true,
				}
				expectV3(m, datastream.LogTypeCDN, stream, nil)
			},
		},
		"cdn stream with s3 compatible destination": {
			dir: "cdn_s3_compatible",
			init: func(m *datastream.Mock, m4 *v4.Mock) {
				expectV4(m4, nil, errV4Unavailable)
				stream := v3Stream()
				stream.Destination = datastream.Destination{
					DestinationType: datastream.DestinationTypeS3Compatible,
					DisplayName:     "linode",
					Bucket:          "compatible-bucket",
					Endpoint:        "us-east-1.linodeobjects.com",
					Path:            "edge/logs",
					Region:          "us-east-1",
					CompressLogs:    true,
				}
				expectV3(m, datastream.LogTypeCDN, stream, nil)
			},
		},
		"mixed stream detected with the v3 api is read with the v4 api": {
			dir: "delivery_manager_gcs",
			init: func(m *datastream.Mock, m4 *v4.Mock) {
				stream := v3Stream()
				stream.EnvironmentConfigsPresent = ptr(true)
				expectV3(m, datastream.LogTypeCDN, stream, nil)
				expectV4(m4, v4StreamResponse(), nil)
			},
		},
		"stream without environments falls back to the v3 api": {
			dir:     "cdn_s3",
			logType: "CDN",
			init: func(m *datastream.Mock, m4 *v4.Mock) {
				stream := v3Stream()
				stream.EnvironmentConfigsPresent = ptr(false)
				expectV4(m4, nil, errV4Unavailable)
				expectV3(m, datastream.LogTypeCDN, stream, nil)
			},
		},
		"error mixed stream with the cdn log type flag when the v4 api is unavailable": {
			logType: "CDN",
			init: func(m *datastream.Mock, m4 *v4.Mock) {
				stream := v3Stream()
				stream.EnvironmentConfigsPresent = ptr(true)
				expectV4(m4, nil, errV4Unavailable)
				expectV3(m, datastream.LogTypeCDN, stream, nil)
			},
			withError: "error fetching stream 12345: stream requires the DataStream V4 API: the stream also monitors Delivery Manager environments, which only the DataStream V4 API serves, and the DataStream V4 API can't read it: error fetching stream 12345: " + errV4Unavailable.Error(),
		},
		"error mixed stream detected with the v3 api when the v4 api is forbidden": {
			init: func(m *datastream.Mock, m4 *v4.Mock) {
				stream := v3Stream()
				stream.EnvironmentConfigsPresent = ptr(true)
				expectV3(m, datastream.LogTypeCDN, stream, nil)
				expectV4(m4, nil, errV4Forbidden)
			},
			withError: "error fetching stream 12345: stream requires the DataStream V4 API: the stream also monitors Delivery Manager environments, which only the DataStream V4 API serves, and the DataStream V4 API can't read it: error fetching stream 12345: " + errV4Forbidden.Error(),
		},
		"error invalid log type flag": {
			logType:   "FOO",
			init:      func(_ *datastream.Mock, _ *v4.Mock) {},
			withError: `invalid argument: unsupported log type "FOO", expected one of CDN, APPSEC, ANSWERX, EDGEWORKERS, EDNS, GTM`,
		},
		"error stream not found for any log type": {
			init: func(m *datastream.Mock, _ *v4.Mock) {
				expectNotFound(m, probeLogTypes...)
			},
			withError: "stream not found: no stream 12345 for any of the log types CDN, APPSEC, ANSWERX, EDGEWORKERS, EDNS, GTM; pass --log-type to read it with a specific log type",
		},
		"error stream not found for the log type flag": {
			logType: "APPSEC",
			init: func(m *datastream.Mock, _ *v4.Mock) {
				expectNotFound(m, datastream.LogTypeAppSec)
			},
			withError: "stream not found: no APPSEC stream 12345; omit --log-type to detect the log type of the stream",
		},
		"error the log type flag of another log type is forbidden": {
			logType: "GTM",
			init: func(m *datastream.Mock, _ *v4.Mock) {
				// The API answers 403 for a stream of another log type.
				expectV3(m, datastream.LogTypeGTM, nil, errForbidden)
			},
			withError: "error fetching stream 12345: " + errForbidden.Error() + "; if the stream has another log type than GTM, omit --log-type to detect it",
		},
		"error the log type flag with a server error has no hint": {
			logType: "GTM",
			init: func(m *datastream.Mock, _ *v4.Mock) {
				expectV3(m, datastream.LogTypeGTM, nil, errUnavailable)
			},
			withError: "error fetching stream 12345: " + errUnavailable.Error(),
		},
		"error the log type flag with an unsupported stream has no hint": {
			logType: "GTM",
			init: func(m *datastream.Mock, _ *v4.Mock) {
				stream := v3Stream()
				stream.Destination.DestinationType = "UNKNOWN"
				expectV3(m, datastream.LogTypeGTM, stream, nil)
			},
			withError: `unsupported stream: destination type "UNKNOWN"`,
		},
		"error other failure is not hidden by not found": {
			init: func(m *datastream.Mock, _ *v4.Mock) {
				expectNotFound(m, datastream.LogTypeCDN)
				expectV3(m, datastream.LogTypeAppSec, nil, errForbidden)
				expectNotFound(m, datastream.LogTypeAnswerX, datastream.LogTypeEdgeWorkers, datastream.LogTypeEDNS, datastream.LogTypeGTM)
			},
			withError: "error fetching stream 12345: " + errForbidden.Error(),
		},
		"error server error stops probing": {
			init: func(m *datastream.Mock, _ *v4.Mock) {
				expectV3(m, datastream.LogTypeCDN, nil, errUnavailable)
			},
			withError: "error fetching stream 12345 with the log type CDN: " + errUnavailable.Error(),
		},
		"error v4 stream with a saved destination doesn't fall back to the v3 api": {
			init: func(m *datastream.Mock, m4 *v4.Mock) {
				// The V3 API tells that the stream is a CDN stream, which the V4 API then reads.
				expectV3(m, datastream.LogTypeCDN, v3Stream(), nil)
				stream := v4StreamResponse()
				stream.Destination = &v4.StreamDestinationDetails{ID: ptr("dest-1")}
				expectV4(m4, stream, nil)
			},
			withError: `unsupported stream: the stream uses the saved destination "dest-1", which the akamai_datastream resource doesn't support`,
		},
		"error v4 server error doesn't fall back to the v3 api": {
			init: func(m *datastream.Mock, m4 *v4.Mock) {
				// The V3 API tells that the stream is a CDN stream, which the V4 API then reads.
				expectV3(m, datastream.LogTypeCDN, v3Stream(), nil)
				expectV4(m4, nil, errV4ServerError)
			},
			withError: "error fetching stream 12345: " + errV4ServerError.Error(),
		},
		"error v3 rejects a delivery manager stream after the v4 api failed": {
			init: func(m *datastream.Mock, m4 *v4.Mock) {
				expectV4(m4, nil, errV4Unavailable)
				expectV3(m, datastream.LogTypeCDN, nil, errV4Rejection)
			},
			withError: "error fetching stream 12345: the stream has Delivery Manager configurations, which only the DataStream V4 API serves, " +
				"and the DataStream V4 API can't read it: " + errV4Rejection.Error(),
		},
		"error v3 rejects a delivery manager stream after the v4 api failed with the cdn log type flag": {
			logType: "CDN",
			init: func(m *datastream.Mock, m4 *v4.Mock) {
				expectV4(m4, nil, errV4Forbidden)
				expectV3(m, datastream.LogTypeCDN, nil, errV4Rejection)
			},
			withError: "error fetching stream 12345: the stream has Delivery Manager configurations, which only the DataStream V4 API serves, " +
				"and the DataStream V4 API can't read it: " + errV4Rejection.Error(),
		},
		"error unsupported destination type": {
			init: func(m *datastream.Mock, m4 *v4.Mock) {
				expectV4(m4, nil, errV4Unavailable)
				stream := v3Stream()
				stream.Destination.DestinationType = "UNKNOWN"
				expectV3(m, datastream.LogTypeCDN, stream, nil)
			},
			withError: `unsupported stream: destination type "UNKNOWN"`,
		},
		"error cdn stream with only the midgress field": {
			init: func(m *datastream.Mock, m4 *v4.Mock) {
				expectV4(m4, nil, errV4Unavailable)
				stream := v3Stream()
				stream.DatasetFields = []datastream.DataSetField{{DatasetFieldID: midgressDatasetField}}
				expectV3(m, datastream.LogTypeCDN, stream, nil)
			},
			withError: "unsupported stream: the akamai_datastream resource requires at least one data set field for the CDN log type, " +
				"and the stream has none other than the midgress field 2051, which the resource sets with collect_midgress",
		},
		"templating error": {
			init: func(m *datastream.Mock, m4 *v4.Mock) {
				expectV4(m4, nil, errV4Unavailable)
				expectV3(m, datastream.LogTypeCDN, v3Stream(), nil)
			},
			buildTemplateProcessor: func(t *testing.T) templates.TemplateProcessor {
				return templates.FSTemplateProcessor{
					TemplatesFS: templateFiles,
					TemplateTargets: map[string]string{
						"nosuchtemplate.tmpl": filepath.Join(t.TempDir(), "nosuchtemplate.tf"),
					},
				}
			},
			withError: "error saving terraform project files: no template file: nosuchtemplate.tmpl",
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			m := &datastream.Mock{}
			m4 := &v4.Mock{}
			test.init(m, m4)

			if test.configSection == "" {
				test.configSection = "default"
			}
			if test.edgercPath == "" {
				test.edgercPath = "~/.edgerc"
			}

			params := createStreamParams{
				streamID:      testStreamID,
				logType:       test.logType,
				edgercPath:    test.edgercPath,
				configSection: test.configSection,
				client:        m,
				clientV4:      m4,
			}

			tempDir := t.TempDir()
			if test.buildTemplateProcessor != nil {
				params.templateProcessor = test.buildTemplateProcessor(t)
			} else {
				params.templateProcessor = templates.FSTemplateProcessor{
					TemplatesFS: templateFiles,
					TemplateTargets: map[string]string{
						"datastream.tmpl": filepath.Join(tempDir, "datastream.tf"),
						"variables.tmpl":  filepath.Join(tempDir, "variables.tf"),
						"imports.tmpl":    filepath.Join(tempDir, "import.sh"),
					},
				}
			}

			ctx := terminal.Context(context.Background(), terminal.New(terminal.DiscardWriter(), nil, terminal.DiscardWriter()))
			err := createStream(ctx, params)

			m.AssertExpectations(t)
			m4.AssertExpectations(t)

			if test.withError != "" {
				assert.EqualError(t, err, test.withError)
				return
			}
			require.NoError(t, err)

			for _, f := range []string{"datastream.tf", "variables.tf", "import.sh"} {
				expected, err := os.ReadFile(filepath.Join("testdata", test.dir, f))
				require.NoError(t, err)
				result, err := os.ReadFile(filepath.Join(tempDir, f))
				require.NoError(t, err)
				assert.Equal(t, string(expected), string(result), "file %s does not match", f)
			}
		})
	}
}

func TestBuildDeliveryConfigurationUploadFileParts(t *testing.T) {
	tests := map[string]struct {
		prefix, suffix       string
		prefixSet, suffixSet bool
		connectorKey         string
		expectPrefix         *string
		expectSuffix         *string
	}{
		"defaults are omitted":                {prefix: "ak", suffix: "ds", connectorKey: "s3_connector"},
		"empty v3 values use the defaults":    {connectorKey: "s3_connector"},
		"custom values are kept":              {prefix: "p", suffix: "s", connectorKey: "s3_connector", expectPrefix: ptr("p"), expectSuffix: ptr("s")},
		"explicitly empty v4 values are kept": {prefixSet: true, suffixSet: true, connectorKey: "gcs_connector", expectPrefix: ptr(""), expectSuffix: ptr("")},
		"connector without file name options": {prefix: "p", suffix: "s", connectorKey: "splunk_connector"},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			stream := &streamDetails{uploadFilePrefixSet: test.prefixSet, uploadFileSuffixSet: test.suffixSet}
			stream.DeliveryConfiguration = datastream.DeliveryConfiguration{UploadFilePrefix: test.prefix, UploadFileSuffix: test.suffix}
			cfg := buildDeliveryConfiguration(stream, test.connectorKey)
			assert.Equal(t, test.expectPrefix, cfg.UploadFilePrefix)
			assert.Equal(t, test.expectSuffix, cfg.UploadFileSuffix)
		})
	}
}

func TestResourceName(t *testing.T) {
	assert.Equal(t, "stream_42", resourceName(42))
}

func TestExitCode(t *testing.T) {
	assert.Equal(t, 2, exitCode(fmt.Errorf("%w: destination type %q", ErrUnsupportedStream, "UNKNOWN")))
	assert.Equal(t, 1, exitCode(fmt.Errorf("%w: the stream 1 doesn't exist", ErrStreamNotFound)))
	assert.Equal(t, 1, exitCode(fmt.Errorf("%w 1: %w", ErrFetchingStream, errUnavailable)))
	assert.Equal(t, 1, exitCode(ErrInvalidArgument))
}

func TestValidateArguments(t *testing.T) {
	tests := map[string]struct {
		all, groupIDSet bool
		argCount        int
		withError       string
	}{
		"stream ID":            {argCount: 1},
		"all":                  {all: true},
		"all with group ID":    {all: true, groupIDSet: true},
		"no stream ID":         {withError: "invalid argument: pass the ID of the stream to export, or --all-streams to export all streams"},
		"all with stream ID":   {all: true, argCount: 1, withError: "invalid argument: --all-streams doesn't take a stream ID"},
		"group ID without all": {groupIDSet: true, argCount: 1, withError: "invalid argument: --group-id requires --all-streams"},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			err := validateArguments(test.all, test.groupIDSet, test.argCount)
			if test.withError != "" {
				assert.EqualError(t, err, test.withError)
				return
			}
			assert.NoError(t, err)
		})
	}
}

func TestParseGroupID(t *testing.T) {
	for value, expected := range map[string]int{"12345": 12345, "grp_12345": 12345} {
		groupID, err := parseGroupID(value)
		require.NoError(t, err)
		assert.Equal(t, expected, groupID)
	}
	for _, value := range []string{"", "abc", "grp_", "0", "-1", "ctr_1"} {
		_, err := parseGroupID(value)
		assert.EqualError(t, err, fmt.Sprintf("invalid argument: the group ID must be a positive integer, optionally with the grp_ prefix: %q", value))
	}
}

func TestIsActive(t *testing.T) {
	for status, expected := range map[datastream.StreamStatus]bool{
		datastream.StreamStatusActivated:    true,
		datastream.StreamStatusActivating:   true,
		datastream.StreamStatusDeactivated:  false,
		datastream.StreamStatusDeactivating: false,
		datastream.StreamStatusInactive:     false,
	} {
		t.Run(string(status), func(t *testing.T) {
			assert.Equal(t, expected, isActive(status))
		})
	}
}

func TestFetchStreamCDNLogTypeIsCaseInsensitive(t *testing.T) {
	m4 := &v4.Mock{}
	expectV4(m4, v4StreamResponse(), nil)

	stream, err := fetchStream(context.Background(), createStreamParams{
		streamID: testStreamID, logType: "cdn", client: &datastream.Mock{}, clientV4: m4,
	})

	require.NoError(t, err)
	assert.True(t, stream.deliveryManager)
	m4.AssertExpectations(t)
}

func TestBuildTFStreamRequiresDatasetFields(t *testing.T) {
	midgressOnly := []datastream.DataSetField{{DatasetFieldID: midgressDatasetField}}
	tests := map[string]struct {
		logType         datastream.LogType
		fields          []datastream.DataSetField
		webSocketFields []int64
		withError       string
	}{
		"CDN without fields": {
			logType:   datastream.LogTypeCDN,
			withError: "unsupported stream: the akamai_datastream resource requires at least one data set field for the CDN log type, and the stream has no data set fields",
		},
		"CDN with only the midgress field": {
			logType: datastream.LogTypeCDN, fields: midgressOnly,
			withError: "unsupported stream: the akamai_datastream resource requires at least one data set field for the CDN log type, " +
				"and the stream has none other than the midgress field 2051, which the resource sets with collect_midgress",
		},
		"ANSWERX with only the midgress field": {
			logType: datastream.LogTypeAnswerX, fields: midgressOnly,
			withError: "unsupported stream: the akamai_datastream resource requires at least one data set field for the ANSWERX log type, " +
				"and the stream has none other than the midgress field 2051, which the resource sets with collect_midgress",
		},
		"EDNS without fields": {
			logType:   datastream.LogTypeEDNS,
			withError: "unsupported stream: the akamai_datastream resource requires at least one data set field for the EDNS log type, and the stream has no data set fields",
		},
		"GTM without fields": {
			logType:   datastream.LogTypeGTM,
			withError: "unsupported stream: the akamai_datastream resource requires at least one data set field for the GTM log type, and the stream has no data set fields",
		},
		"APPSEC without fields":      {logType: datastream.LogTypeAppSec},
		"EDGEWORKERS without fields": {logType: datastream.LogTypeEdgeWorkers},
		"CDN with only WebSocket fields": {
			logType: datastream.LogTypeCDN, webSocketFields: []int64{2000},
			withError: "unsupported stream: the akamai_datastream resource requires at least one data set field for the CDN log type, " +
				"and the stream has only WebSocket data set fields, which the resource sets with websocket_dataset_fields",
		},
		"CDN with a field": {logType: datastream.LogTypeCDN, fields: []datastream.DataSetField{{DatasetFieldID: 1000}}},
		"CDN with a general and a WebSocket field": {
			logType: datastream.LogTypeCDN, fields: []datastream.DataSetField{{DatasetFieldID: 1000}}, webSocketFields: []int64{2000},
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			details := v3Stream()
			details.DatasetFields = test.fields
			_, err := buildTFStream(&streamDetails{DetailedStreamVersion: *details, logType: test.logType, webSocketFields: test.webSocketFields}, variablePrefix)
			if test.withError != "" {
				assert.EqualError(t, err, test.withError)
				return
			}
			assert.NoError(t, err)
		})
	}
}

func TestUploadFilePartWhitespace(t *testing.T) {
	assert.Nil(t, uploadFilePart("  ", defaultUploadFilePrefix, false))
	assert.Equal(t, ptr("  "), uploadFilePart("  ", defaultUploadFilePrefix, true))
}

func TestFetchStreamV4NoStream(t *testing.T) {
	m4 := &v4.Mock{}
	m4.On("GetStream", mock.Anything, v4.GetStreamRequest{StreamID: testStreamID}).Return(nil, nil).Once()

	_, err := fetchStreamV4(context.Background(), m4, testStreamID)

	assert.EqualError(t, err, "error fetching stream 12345: the API returned no stream")
	m4.AssertExpectations(t)
}

func TestBuildTFStreamUnknownLogType(t *testing.T) {
	stream := &streamDetails{DetailedStreamVersion: *v3Stream(), logType: "SIEM"}

	_, err := buildTFStream(stream, variablePrefix)

	assert.EqualError(t, err, `unsupported stream: log type "SIEM"`)
}
