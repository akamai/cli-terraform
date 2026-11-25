package datastream

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/datastream"
	v4 "github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/datastream/v4"
	"github.com/akamai/cli-terraform/v3/pkg/templates"
	"github.com/akamai/cli/v2/pkg/terminal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// The errors of the SDK listing methods that the tests mock, built like the errors of create_stream_test.go from the
// EdgeGrid sentinel errors. EdgeGrid has no sentinel for a rate limit or a V3 bad request, so these wrap the API error,
// and errConnectionReset wraps the transport error, the way the SDK reports a request without an answer.
var (
	errConnectionReset = fmt.Errorf("%w: request failed: %w", datastream.ErrListStreams, syscall.ECONNRESET)
	errListForbidden   = fmt.Errorf("%w: %w", datastream.ErrListStreams, datastream.ErrForbidden)
	errListUnavailable = fmt.Errorf("%w: %w", datastream.ErrListStreams, datastream.ErrServerError)
	errRateLimited     = fmt.Errorf("%w: %w", datastream.ErrListStreams, &datastream.Error{StatusCode: 429, Title: "Too Many Requests"})
	errBadRequest      = fmt.Errorf("%w: %w", datastream.ErrListStreams,
		&datastream.Error{StatusCode: 400, Type: "bad-request", Title: "Bad Request"})

	errV4ListForbidden   = fmt.Errorf("%w: %w", v4.ErrListStreams, v4.ErrForbidden)
	errV4ListUnavailable = fmt.Errorf("%w: %w", v4.ErrListStreams, v4.ErrServiceUnavailable)
	errV4BadRequest      = fmt.Errorf("%w: %w", v4.ErrListStreams, v4.ErrBadRequest)
)

func expectList(m *datastream.Mock, logType datastream.LogType, groupID *int, ids []int64, err error) {
	var streams []datastream.StreamDetails
	for _, id := range ids {
		streams = append(streams, datastream.StreamDetails{StreamID: id})
	}
	if err != nil {
		m.On("ListStreams", mock.Anything, datastream.ListStreamsRequest{LogType: logType, GroupID: groupID}).Return(nil, err).Once()
		return
	}
	m.On("ListStreams", mock.Anything, datastream.ListStreamsRequest{LogType: logType, GroupID: groupID}).Return(streams, nil).Once()
}

func expectListV4(m4 *v4.Mock, cursor string, ids []int64, next *string) {
	var streams []v4.Stream
	for _, id := range ids {
		streams = append(streams, v4.Stream{ID: id})
	}
	m4.On("ListStreams", mock.Anything, v4.ListStreamsRequest{StreamType: v4.StreamTypeCDN, Cursor: cursor}).
		Return(&v4.ListStreamsResponse{Streams: streams, Pagination: &v4.Pagination{NextCursor: next}}, nil).Once()
}

func expectGet(m *datastream.Mock, id int64, logType datastream.LogType, stream *datastream.DetailedStreamVersion, err error) {
	m.On("GetStream", mock.Anything, datastream.GetStreamRequest{StreamID: id, LogType: logType}).Return(stream, err).Once()
}

func expectGetV4(m4 *v4.Mock, id int64, stream *v4.GetStreamResponse) {
	m4.On("GetStream", mock.Anything, v4.GetStreamRequest{StreamID: id}).Return(stream, nil).Once()
}

func namedStream(id int64, name string) *datastream.DetailedStreamVersion {
	stream := v3Stream()
	stream.StreamID = id
	stream.StreamName = name
	return stream
}

func namedStreamV4(id int64, name string) *v4.GetStreamResponse {
	stream := v4StreamResponse()
	stream.ID = id
	stream.Name = name
	return stream
}

func TestCreateStreams(t *testing.T) {
	groupID := 98765
	tests := map[string]struct {
		dir       string
		logType   string
		groupID   *int
		init      func(*datastream.Mock, *v4.Mock)
		withError string
		// warnings are the warnings that a successful export writes, which tell why it can be incomplete.
		warnings []string
		// templateTargets replace the targets of the templates, relative to a temporary directory.
		templateTargets map[string]string
	}{
		"all streams of the account": {
			dir: "all",
			init: func(m *datastream.Mock, m4 *v4.Mock) {
				// The V4 API lists the CDN streams first, and the V3 API lists the streams of every log type.
				// The second page repeats the stream 200 of the first one, which is still read once and imported once.
				expectListV4(m4, "", []int64{100, 200}, ptr("c1"))
				expectListV4(m4, "c1", []int64{200, 500, 600, 800, 900}, nil)
				expectList(m, datastream.LogTypeCDN, nil, []int64{200, 100, 600, 800, 900, 1000}, nil)
				expectList(m, datastream.LogTypeAppSec, nil, []int64{300}, nil)
				expectList(m, datastream.LogTypeAnswerX, nil, nil, errListForbidden)
				expectList(m, datastream.LogTypeEDNS, nil, nil, nil)
				expectList(m, datastream.LogTypeGTM, nil, []int64{400}, nil)

				// The V4 API reads the CDN streams.
				expectGetV4(m4, 100, namedStreamV4(100, "dm stream"))
				expectGetV4(m4, 200, namedStreamV4(200, "cdn: one"))
				expectGetV4(m4, 500, namedStreamV4(500, "v4 only"))
				// The stream 600 uses a destination type that the provider doesn't support.
				unsupported := namedStreamV4(600, "unsupported")
				unsupported.Destination.Details["destinationType"] = "UNKNOWN"
				expectGetV4(m4, 600, unsupported)
				// The stream 800 has only the midgress field, which the provider can't represent.
				midgressOnly := namedStreamV4(800, "midgress only")
				midgressOnly.Fields = []v4.Field{{ID: midgressDatasetField}}
				expectGetV4(m4, 800, midgressOnly)
				// The stream 900 has a TrafficPeak endpoint with a parameter between the table and the token.
				trafficPeak := namedStreamV4(900, "trafficpeak")
				trafficPeak.Destination = &v4.StreamDestinationDetails{Details: map[string]any{
					"destinationType": "TRAFFICPEAK", "displayName": "tp", "authenticationType": "BASIC", "contentType": "application/json",
					"endpoint": "https://tp.example.com/ingest/event?table=t&transform=default&token=x",
				}}
				expectGetV4(m4, 900, trafficPeak)
				// Only the V3 API lists the stream 1000, which the V4 API doesn't know, so the V3 API reads it.
				m4.On("GetStream", mock.Anything, v4.GetStreamRequest{StreamID: 1000}).Return(nil, errV4NotFound).Once()
				expectGet(m, 1000, datastream.LogTypeCDN, namedStream(1000, "v3 only"), nil)

				// The V3 API reads the streams of the other log types.
				appsec := namedStream(300, "appsec")
				appsec.AppSecConfigs = []datastream.AppSecConfig{{AppSecID: 7}}
				appsec.Destination = datastream.Destination{
					DestinationType: datastream.DestinationTypeDynatrace, DisplayName: "dt", Endpoint: "https://dt.example.com/api/v2/logs/ingest",
				}
				expectGet(m, 300, datastream.LogTypeAppSec, appsec, nil)
				// The GTM stream has the same resource name as the stream 200.
				gtm := namedStream(400, "cdn: one")
				gtm.Properties = []datastream.Property{{PropertyName: "www"}}
				expectGet(m, 400, datastream.LogTypeGTM, gtm, nil)
			},
			// The export is complete only with these warnings, which name every skipped log type and stream.
			warnings: []string{
				"skipped the ANSWERX streams, because the API rejected listing them: " + errListForbidden.Error(),
				"skipped the EDGEWORKERS streams: the API lists them only for a group, so pass --group-id to export them",
				`skipped the stream 600: unsupported stream: destination type "UNKNOWN"`,
				"skipped the stream 800: unsupported stream: the akamai_datastream resource requires at least one data set field " +
					"for the CDN log type, and the stream has none other than the midgress field 2051, which the resource sets with collect_midgress",
			},
		},
		"a stream listed by both apis falls back to the v3 api when the v4 api can't read it": {
			dir:     "all_v4_forbidden",
			logType: "CDN",
			init: func(m *datastream.Mock, m4 *v4.Mock) {
				expectListV4(m4, "", []int64{200}, nil)
				expectList(m, datastream.LogTypeCDN, nil, []int64{200}, nil)
				// The V3 API also lists the stream, so it can read it.
				m4.On("GetStream", mock.Anything, v4.GetStreamRequest{StreamID: 200}).Return(nil, errV4Unavailable).Once()
				expectGet(m, 200, datastream.LogTypeCDN, namedStream(200, "cdn"), nil)
			},
		},
		"error a stream listed only by the v4 api is unavailable": {
			logType: "CDN",
			init: func(m *datastream.Mock, m4 *v4.Mock) {
				expectListV4(m4, "", []int64{7}, nil)
				expectList(m, datastream.LogTypeCDN, nil, nil, nil)
				// Only the V4 API can read the stream, so a V3 404 must not make the export skip it as deleted.
				m4.On("GetStream", mock.Anything, v4.GetStreamRequest{StreamID: 7}).Return(nil, errV4Unavailable).Once()
			},
			withError: "error fetching stream 7: " + errV4Unavailable.Error(),
		},
		"edgeworkers streams of a group": {
			dir:     "all_edgeworkers_group",
			logType: "EDGEWORKERS",
			groupID: &groupID,
			init: func(m *datastream.Mock, _ *v4.Mock) {
				expectList(m, datastream.LogTypeEdgeWorkers, &groupID, []int64{700}, nil)
				ew := namedStream(700, "ew")
				ew.Properties = nil
				expectGet(m, 700, datastream.LogTypeEdgeWorkers, ew, nil)
			},
		},
		"the client can't access the v4 api": {
			dir:     "all_v4_forbidden",
			logType: "CDN",
			init: func(m *datastream.Mock, m4 *v4.Mock) {
				m4.On("ListStreams", mock.Anything, v4.ListStreamsRequest{StreamType: v4.StreamTypeCDN}).Return(nil, errV4ListForbidden).Once()
				// The V3 API lists and reads the CDN streams, without trying the V4 API for each stream.
				expectList(m, datastream.LogTypeCDN, nil, []int64{200}, nil)
				expectGet(m, 200, datastream.LogTypeCDN, namedStream(200, "cdn"), nil)
			},
			warnings: []string{"the client can't access the DataStream V4 API, so the DataStream V3 API listed and read the CDN streams: " + errV4ListForbidden.Error()},
		},
		"a stream with environments is skipped when the client can't access the v4 api": {
			dir:     "all_v4_forbidden",
			logType: "CDN",
			init: func(m *datastream.Mock, m4 *v4.Mock) {
				m4.On("ListStreams", mock.Anything, v4.ListStreamsRequest{StreamType: v4.StreamTypeCDN}).Return(nil, errV4ListForbidden).Once()
				expectList(m, datastream.LogTypeCDN, nil, []int64{200, 300}, nil)
				expectGet(m, 200, datastream.LogTypeCDN, namedStream(200, "cdn"), nil)
				// The V3 API returns the stream 300 without its environments, which only the V4 API serves.
				mixed := namedStream(300, "mixed")
				mixed.EnvironmentConfigsPresent = ptr(true)
				expectGet(m, 300, datastream.LogTypeCDN, mixed, nil)
			},
			warnings: []string{
				"the client can't access the DataStream V4 API, so the DataStream V3 API listed and read the CDN streams: " + errV4ListForbidden.Error(),
				"skipped the stream 300: error fetching stream 300: stream requires the DataStream V4 API: the stream also monitors Delivery Manager " +
					"environments, which only the DataStream V4 API serves, and the DataStream V4 API can't read it: the client can't access the DataStream V4 API",
			},
		},
		"error a stream with environments when the v4 api fails to read it": {
			logType: "CDN",
			init: func(m *datastream.Mock, m4 *v4.Mock) {
				expectListV4(m4, "", []int64{300}, nil)
				expectList(m, datastream.LogTypeCDN, nil, []int64{300}, nil)
				// The V4 API is available, so its 503 for this stream can be temporary: the export stops instead of
				// skipping the stream, which the V3 API returns without its environments.
				m4.On("GetStream", mock.Anything, v4.GetStreamRequest{StreamID: 300}).Return(nil, errV4Unavailable).Once()
				mixed := namedStream(300, "mixed")
				mixed.EnvironmentConfigsPresent = ptr(true)
				expectGet(m, 300, datastream.LogTypeCDN, mixed, nil)
			},
			withError: "error fetching stream 300: stream requires the DataStream V4 API: the stream also monitors Delivery Manager environments, " +
				"which only the DataStream V4 API serves, and the DataStream V4 API can't read it: error fetching stream 300: " + errV4Unavailable.Error(),
		},
		"error a stream with environments when the v4 api rejects reading it": {
			logType: "CDN",
			init: func(m *datastream.Mock, m4 *v4.Mock) {
				expectListV4(m4, "", []int64{300}, nil)
				expectList(m, datastream.LogTypeCDN, nil, []int64{300}, nil)
				// The V4 API listed the streams, so its 403 for this stream doesn't tell that the client can't access
				// the V4 API at all: the export stops instead of skipping the stream.
				m4.On("GetStream", mock.Anything, v4.GetStreamRequest{StreamID: 300}).Return(nil, errV4Forbidden).Once()
				mixed := namedStream(300, "mixed")
				mixed.EnvironmentConfigsPresent = ptr(true)
				expectGet(m, 300, datastream.LogTypeCDN, mixed, nil)
			},
			withError: "error fetching stream 300: stream requires the DataStream V4 API: the stream also monitors Delivery Manager environments, " +
				"which only the DataStream V4 API serves, and the DataStream V4 API can't read it: error fetching stream 300: " + errV4Forbidden.Error(),
		},
		"a stream with environments is skipped when the v4 api doesn't know it": {
			logType: "CDN",
			init: func(m *datastream.Mock, m4 *v4.Mock) {
				expectListV4(m4, "", nil, nil)
				expectList(m, datastream.LogTypeCDN, nil, []int64{300}, nil)
				// A 404 of the V4 API skips the stream like a stream deleted after it was listed, instead of exporting
				// it without the environments that the V3 API leaves out.
				m4.On("GetStream", mock.Anything, v4.GetStreamRequest{StreamID: 300}).Return(nil, errV4NotFound).Once()
				mixed := namedStream(300, "mixed")
				mixed.EnvironmentConfigsPresent = ptr(true)
				expectGet(m, 300, datastream.LogTypeCDN, mixed, nil)
			},
			withError: "stream not found: none of the 1 streams can be exported: skipped the stream 300: error fetching stream 300: " +
				"stream requires the DataStream V4 API: the stream also monitors Delivery Manager environments, which only the DataStream V4 API " +
				"serves, and the DataStream V4 API can't read it: stream not found: the stream 300 doesn't exist",
		},
		"error the v4 api is unavailable while listing": {
			logType: "CDN",
			init: func(_ *datastream.Mock, m4 *v4.Mock) {
				// A 503 doesn't tell that the V4 API is disabled, so the export doesn't fall back to the V3 API, which could
				// miss the streams with Delivery Manager configurations.
				m4.On("ListStreams", mock.Anything, v4.ListStreamsRequest{StreamType: v4.StreamTypeCDN}).Return(nil, errV4ListUnavailable).Once()
			},
			withError: "error listing streams: DataStream V4 API: " + errV4ListUnavailable.Error(),
		},
		"error the v4 api is unavailable after the first page": {
			logType: "CDN",
			init: func(_ *datastream.Mock, m4 *v4.Mock) {
				expectListV4(m4, "", []int64{100, 200}, ptr("c1"))
				m4.On("ListStreams", mock.Anything, v4.ListStreamsRequest{StreamType: v4.StreamTypeCDN, Cursor: "c1"}).Return(nil, errV4ListUnavailable).Once()
			},
			withError: "error listing streams: DataStream V4 API: the DataStream V4 API failed after it listed a page of streams: " + errV4ListUnavailable.Error(),
		},
		"error the v4 api repeats a cursor": {
			logType: "CDN",
			init: func(_ *datastream.Mock, m4 *v4.Mock) {
				// Broken pagination must not export the listed pages as if they were all the streams.
				expectListV4(m4, "", []int64{100}, ptr("c1"))
				expectListV4(m4, "c1", []int64{200}, ptr("c1"))
			},
			withError: `error listing streams: DataStream V4 API: invalid DataStream V4 pagination: next cursor "c1" repeats a requested cursor`,
		},
		"error the v4 api is forbidden after the first page": {
			logType: "CDN",
			init: func(_ *datastream.Mock, m4 *v4.Mock) {
				// Access denied after a listed page doesn't tell that the client can't use the V4 API, so it doesn't fall back.
				expectListV4(m4, "", []int64{100}, ptr("c1"))
				m4.On("ListStreams", mock.Anything, v4.ListStreamsRequest{StreamType: v4.StreamTypeCDN, Cursor: "c1"}).Return(nil, errV4ListForbidden).Once()
			},
			withError: "error listing streams: DataStream V4 API: the DataStream V4 API failed after it listed a page of streams: " + errV4ListForbidden.Error(),
		},
		"error the v4 api fails while listing": {
			logType: "CDN",
			init: func(_ *datastream.Mock, m4 *v4.Mock) {
				m4.On("ListStreams", mock.Anything, v4.ListStreamsRequest{StreamType: v4.StreamTypeCDN}).Return(nil, errV4BadRequest).Once()
			},
			withError: "error listing streams: DataStream V4 API: " + errV4BadRequest.Error(),
		},
		"error saving the files": {
			logType: "GTM",
			init: func(m *datastream.Mock, _ *v4.Mock) {
				expectList(m, datastream.LogTypeGTM, nil, []int64{400}, nil)
				gtm := namedStream(400, "gtm")
				gtm.Properties = []datastream.Property{{PropertyName: "www"}}
				expectGet(m, 400, datastream.LogTypeGTM, gtm, nil)
			},
			templateTargets: map[string]string{"nosuchtemplate.tmpl": "nosuchtemplate.tf"},
			withError:       "error saving terraform project files: no template file: nosuchtemplate.tmpl",
		},
		"error edgeworkers log type without a group": {
			logType:   "EDGEWORKERS",
			init:      func(_ *datastream.Mock, _ *v4.Mock) {},
			withError: "invalid argument: the API lists EDGEWORKERS streams only for a group, so --group-id is required",
		},
		"error invalid log type": {
			logType:   "FOO",
			init:      func(_ *datastream.Mock, _ *v4.Mock) {},
			withError: `invalid argument: unsupported log type "FOO", expected one of CDN, APPSEC, ANSWERX, EDGEWORKERS, EDNS, GTM`,
		},
		"error every listing fails": {
			logType: "APPSEC",
			init: func(m *datastream.Mock, _ *v4.Mock) {
				expectList(m, datastream.LogTypeAppSec, nil, nil, errListForbidden)
			},
			withError: "error listing streams: skipped the APPSEC streams, because the API rejected listing them: " + errListForbidden.Error(),
		},
		"error no streams": {
			logType: "GTM",
			groupID: &groupID,
			init: func(m *datastream.Mock, _ *v4.Mock) {
				expectList(m, datastream.LogTypeGTM, &groupID, nil, nil)
			},
			withError: "stream not found: no streams found",
		},
		"error no streams found tells the listing warnings": {
			init: func(m *datastream.Mock, m4 *v4.Mock) {
				// The accessible log types have no streams, but the search is incomplete.
				expectListV4(m4, "", nil, nil)
				expectList(m, datastream.LogTypeCDN, nil, nil, nil)
				expectList(m, datastream.LogTypeAppSec, nil, nil, errListForbidden)
				expectList(m, datastream.LogTypeAnswerX, nil, nil, nil)
				expectList(m, datastream.LogTypeEDNS, nil, nil, nil)
				expectList(m, datastream.LogTypeGTM, nil, nil, nil)
			},
			withError: "stream not found: no streams found; listing warnings: skipped the APPSEC streams, because the API rejected listing them: " +
				errListForbidden.Error() + "; skipped the EDGEWORKERS streams: the API lists them only for a group, so pass --group-id to export them",
		},
		"error every listed stream was deleted": {
			logType: "GTM",
			init: func(m *datastream.Mock, _ *v4.Mock) {
				expectList(m, datastream.LogTypeGTM, nil, []int64{1}, nil)
				expectGet(m, 1, datastream.LogTypeGTM, nil, errNotFoundV3)
			},
			withError: "stream not found: none of the 1 streams can be exported: skipped the stream 1: stream not found: the stream 1 doesn't exist",
		},
		"error no listed stream is supported": {
			logType: "GTM",
			init: func(m *datastream.Mock, _ *v4.Mock) {
				expectList(m, datastream.LogTypeGTM, nil, []int64{1, 2}, nil)
				expectGet(m, 1, datastream.LogTypeGTM, nil, errNotFoundV3)
				unsupported := namedStream(2, "gtm")
				unsupported.Destination.DestinationType = "UNKNOWN"
				expectGet(m, 2, datastream.LogTypeGTM, unsupported, nil)
			},
			withError: "unsupported stream: none of the 2 streams can be exported: skipped the stream 1: stream not found: the stream 1 doesn't exist; " +
				`skipped the stream 2: unsupported stream: destination type "UNKNOWN"`,
		},
		"error server error while fetching a later stream stops the export without files": {
			logType: "GTM",
			init: func(m *datastream.Mock, _ *v4.Mock) {
				// The first stream is read, so the export would have files to write if it wrote them stream by stream.
				expectList(m, datastream.LogTypeGTM, nil, []int64{1, 2}, nil)
				expectGet(m, 1, datastream.LogTypeGTM, namedStream(1, "gtm"), nil)
				expectGet(m, 2, datastream.LogTypeGTM, nil, errUnavailable)
			},
			withError: "error fetching stream 2: " + errUnavailable.Error(),
		},
		"error rate limit while listing stops the export": {
			init: func(m *datastream.Mock, m4 *v4.Mock) {
				// The CDN streams can be listed, but a rate limit doesn't tell that the account can't access APPSEC.
				expectListV4(m4, "", nil, nil)
				expectList(m, datastream.LogTypeCDN, nil, nil, nil)
				expectList(m, datastream.LogTypeAppSec, nil, nil, errRateLimited)
			},
			withError: "error listing streams: APPSEC: " + errRateLimited.Error(),
		},
		"error other rejection while listing stops the export": {
			logType: "ANSWERX",
			init: func(m *datastream.Mock, _ *v4.Mock) {
				expectList(m, datastream.LogTypeAnswerX, nil, nil, errBadRequest)
			},
			withError: "error listing streams: ANSWERX: " + errBadRequest.Error(),
		},
		"error listing request without an answer stops the export": {
			logType: "GTM",
			init: func(m *datastream.Mock, _ *v4.Mock) {
				expectList(m, datastream.LogTypeGTM, nil, nil, errConnectionReset)
			},
			withError: "error listing streams: GTM: " + errConnectionReset.Error(),
		},
		"error server error while listing stops the export": {
			init: func(m *datastream.Mock, m4 *v4.Mock) {
				expectListV4(m4, "", nil, nil)
				expectList(m, datastream.LogTypeCDN, nil, nil, errListUnavailable)
			},
			withError: "error listing streams: CDN: " + errListUnavailable.Error(),
		},
		"error the v4 api fails while reading a cdn stream": {
			logType: "CDN",
			init: func(m *datastream.Mock, m4 *v4.Mock) {
				expectList(m, datastream.LogTypeCDN, nil, nil, nil)
				expectListV4(m4, "", []int64{7}, nil)
				m4.On("GetStream", mock.Anything, v4.GetStreamRequest{StreamID: 7}).Return(nil, errV4ServerError).Once()
			},
			withError: "error fetching stream 7: " + errV4ServerError.Error(),
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			m := &datastream.Mock{}
			m4 := &v4.Mock{}
			test.init(m, m4)

			tempDir := t.TempDir()
			targets := map[string]string{
				"datastream.tmpl": filepath.Join(tempDir, "datastream.tf"),
				"variables.tmpl":  filepath.Join(tempDir, "variables.tf"),
				"imports.tmpl":    filepath.Join(tempDir, "import.sh"),
			}
			if test.templateTargets != nil {
				targets = map[string]string{}
				for template, target := range test.templateTargets {
					targets[template] = filepath.Join(tempDir, target)
				}
			}
			params := createStreamsParams{
				logType:       test.logType,
				groupID:       test.groupID,
				edgercPath:    "~/.edgerc",
				configSection: "default",
				client:        m,
				clientV4:      m4,
				templateProcessor: templates.FSTemplateProcessor{
					TemplatesFS:     templateFiles,
					TemplateTargets: targets,
				},
			}

			var stderr bytes.Buffer
			ctx := terminal.Context(context.Background(), terminal.New(terminal.DiscardWriter(), nil, &stderr))
			err := createStreams(ctx, params)

			m.AssertExpectations(t)
			m4.AssertExpectations(t)

			if test.withError != "" {
				assert.EqualError(t, err, test.withError)
				// A failed export writes no files, so that it never leaves a partial export that looks complete.
				entries, err := os.ReadDir(tempDir)
				require.NoError(t, err)
				assert.Empty(t, entries, "a failed export wrote files")
				return
			}
			require.NoError(t, err)

			var expectedWarnings strings.Builder
			for _, warning := range test.warnings {
				expectedWarnings.WriteString("Warning: " + warning + "\n")
			}
			assert.Equal(t, expectedWarnings.String(), stderr.String(), "warnings")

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

func TestBuildListedTFStreamNames(t *testing.T) {
	type named struct {
		id   int64
		name string
	}
	tests := map[string]struct {
		streams   []named
		resources []string
		variables []string
	}{
		"names come from the stream ID only": {
			streams:   []named{{1, "fs-gtm-stream"}, {2, "fs_gtm_stream"}, {3, "other"}, {4, " "}},
			resources: []string{"stream_1", "stream_2", "stream_3", "stream_4"},
			variables: []string{"stream_1_access_key", "stream_2_access_key", "stream_3_access_key", "stream_4_access_key"},
		},
		"names that sanitize to the same name keep their stream": {
			streams:   []named{{10, "logs/edge"}, {11, "logs:edge"}},
			resources: []string{"stream_10", "stream_11"},
			variables: []string{"stream_10_access_key", "stream_11_access_key"},
		},
		"a renamed stream keeps its name": {
			// The same stream as above, renamed and exported again without the other stream.
			streams:   []named{{11, "edge logs"}},
			resources: []string{"stream_11"},
			variables: []string{"stream_11_access_key"},
		},
		"a name that is already used gets a counter": {
			// The listing exports a stream once, so only the same stream could reuse a name.
			streams:   []named{{1, "a"}, {1, "a"}, {1, "a"}},
			resources: []string{"stream_1", "stream_1_2", "stream_1_3"},
			variables: []string{"stream_1_access_key", "stream_1_2_access_key", "stream_1_3_access_key"},
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			used := map[string]bool{}
			var resources, variables []string
			allVariables := map[string]bool{}
			for _, s := range test.streams {
				stream := &streamDetails{DetailedStreamVersion: *namedStream(s.id, s.name), logType: datastream.LogTypeCDN}
				tfStream, err := buildListedTFStream(stream, used)
				require.NoError(t, err)
				resources = append(resources, tfStream.ResourceName)
				variables = append(variables, tfStream.Connector.Variables[0].Name)
				for _, variable := range tfStream.Connector.Variables {
					assert.False(t, allVariables[variable.Name], "duplicate variable %s", variable.Name)
					allVariables[variable.Name] = true
				}
			}
			assert.Equal(t, test.resources, resources)
			assert.Equal(t, test.variables, variables)
		})
	}
}

func TestListStreamsV4Pagination(t *testing.T) {
	tests := map[string]struct {
		init     func(*v4.Mock)
		expected []int64
	}{
		"stops without pagination": {
			init: func(m4 *v4.Mock) {
				m4.On("ListStreams", mock.Anything, v4.ListStreamsRequest{StreamType: v4.StreamTypeCDN}).
					Return(&v4.ListStreamsResponse{Streams: []v4.Stream{{ID: 1}}}, nil).Once()
			},
			expected: []int64{1},
		},
		"stops at an empty cursor": {
			init: func(m4 *v4.Mock) {
				expectListV4(m4, "", []int64{1}, ptr(""))
			},
			expected: []int64{1},
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			m4 := &v4.Mock{}
			test.init(m4)

			ids, err := listStreamsV4(context.Background(), m4)

			require.NoError(t, err)
			assert.Equal(t, test.expected, ids)
			m4.AssertExpectations(t)
		})
	}

	t.Run("error at a repeated cursor instead of a truncated list", func(t *testing.T) {
		m4 := &v4.Mock{}
		expectListV4(m4, "", []int64{1}, ptr("c1"))
		expectListV4(m4, "c1", []int64{2}, ptr("c1"))

		ids, err := listStreamsV4(context.Background(), m4)

		assert.EqualError(t, err, `invalid DataStream V4 pagination: next cursor "c1" repeats a requested cursor`)
		assert.Nil(t, ids)
		m4.AssertExpectations(t)
	})

	t.Run("error at a cycle of cursors before requesting a cursor again", func(t *testing.T) {
		m4 := &v4.Mock{}
		// Every page is expected once, so requesting c1 again would fail the test with an unexpected call.
		expectListV4(m4, "", []int64{1}, ptr("c1"))
		expectListV4(m4, "c1", []int64{2}, ptr("c2"))
		expectListV4(m4, "c2", []int64{3}, ptr("c1"))

		ids, err := listStreamsV4(context.Background(), m4)

		assert.EqualError(t, err, `invalid DataStream V4 pagination: next cursor "c1" repeats a requested cursor`)
		assert.Nil(t, ids)
		m4.AssertExpectations(t)
	})

	t.Run("error on a later page", func(t *testing.T) {
		m4 := &v4.Mock{}
		expectListV4(m4, "", []int64{1}, ptr("c1"))
		m4.On("ListStreams", mock.Anything, v4.ListStreamsRequest{StreamType: v4.StreamTypeCDN, Cursor: "c1"}).Return(nil, errV4BadRequest).Once()

		_, err := listStreamsV4(context.Background(), m4)

		assert.EqualError(t, err, "the DataStream V4 API failed after it listed a page of streams: "+errV4BadRequest.Error())
		assert.ErrorIs(t, err, errV4ListStarted)
		m4.AssertExpectations(t)
	})
}
