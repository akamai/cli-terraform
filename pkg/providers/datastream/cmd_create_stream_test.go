package datastream_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/edgegrid"
	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/session"
	"github.com/akamai/cli-terraform/v3/pkg/commands"
	cliedgegrid "github.com/akamai/cli-terraform/v3/pkg/edgegrid"
	"github.com/akamai/cli/v2/pkg/terminal"
	"github.com/hashicorp/go-retryablehttp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/urfave/cli/v3"
)

// apiResponse is the response of the fake DataStream API for a request path and query.
type apiResponse struct {
	status int
	body   string
}

const (
	cdnStreamJSON = `{"streamId": 12345, "streamName": "cli stream", "streamStatus": "ACTIVATED", "contractId": "1-ABCDE",
		"groupId": 98765, "datasetFields": [{"datasetFieldId": 1000}, {"datasetFieldId": 1002}],
		"deliveryConfiguration": {"format": "JSON", "frequency": {"intervalInSeconds": 30}},
		"destination": {"destinationType": "S3", "displayName": "s3", "bucket": "b", "path": "p", "region": "us-east-1"},
		"properties": [{"propertyId": 111}], "notificationEmails": ["a@example.com"], "samplingPercentage": 100}`

	gtmStreamJSON = `{"streamId": 7, "streamName": "gtm stream", "streamStatus": "DEACTIVATED", "contractId": "1-ABCDE",
		"groupId": 98765, "datasetFields": [{"datasetFieldId": 3000}],
		"deliveryConfiguration": {"format": "JSON", "frequency": {"intervalInSeconds": 60}},
		"destination": {"destinationType": "DYNATRACE", "displayName": "dt", "endpoint": "https://dt.example.com/api/v2/logs/ingest"},
		"properties": [{"propertyName": "www"}]}`

	savedDestinationStreamJSON = `{"id": 12345, "name": "dm stream", "streamType": "cdn", "status": "active",
		"destination": {"id": "saved-1"}, "delivery": {"format": "json", "uploadIntervalSeconds": 30}}`

	v4StreamJSON = `{"id": 12345, "name": "cli stream", "streamType": "cdn", "status": "active", "samplingPercentage": 100,
		"fields": [{"id": 1000}, {"id": 1002}], "objects": [{"propertyId": 111}, {"environmentId": 9001}],
		"destination": {"destinationType": "S3", "displayName": "s3", "bucket": "b", "path": "p", "region": "us-east-1"},
		"delivery": {"format": "json", "uploadIntervalSeconds": 30}}`

	v4UnavailableJSON = `{"type": "service-unavailable", "title": "Service Unavailable", "status": 503,
		"detail": "Non-CDN stream types are not available via the V4 API yet."}`

	notFoundJSON = `{"type": "not-found", "title": "Not Found", "detail": "Stream does not exist", "statusCode": 404}`

	// deliveryManagerRejectionJSON is the response of the V3 API for a stream that monitors only Delivery Manager
	// environments, as the API returns it: the reason is in the nested errors, and the top-level detail is empty.
	deliveryManagerRejectionJSON = `{"type": "bad-request", "title": "Bad Request", "detail": "", "instance": "i-1", "statusCode": 400,
		"errors": [{"type": "bad-request", "title": "Bad Request",
		"detail": "The selected stream contains delivery manager configurations. Please use the V4 API to manage your streams."}]}`
)

// fakeAPI returns a TLS server that serves the given responses, by path and raw query, and a function that returns a
// copy of the requests it received so far. The handler runs in the goroutines of the server, so the requests are read
// under the same lock that the handler writes them with: receiving a response doesn't synchronize with the handler.
func fakeAPI(t *testing.T, responses map[string]apiResponse) (*httptest.Server, func() []string) {
	t.Helper()
	var mu sync.Mutex
	var requests []string
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := r.URL.Path
		if r.URL.RawQuery != "" {
			key += "?" + r.URL.RawQuery
		}
		mu.Lock()
		requests = append(requests, r.Method+" "+key)
		mu.Unlock()
		response, ok := responses[key]
		if !ok {
			response = apiResponse{status: http.StatusNotFound, body: notFoundJSON}
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(response.status)
		_, err := w.Write([]byte(response.body))
		assert.NoError(t, err)
	}))
	t.Cleanup(srv.Close)
	return srv, func() []string {
		mu.Lock()
		defer mu.Unlock()
		return slices.Clone(requests)
	}
}

// exportTimeout is the time that an export against the local server may take.
const exportTimeout = 30 * time.Second

// runExport runs the export-datastream command, as registered in the CLI, against the server.
func runExport(t *testing.T, srv *httptest.Server, args ...string) error {
	t.Helper()
	return runExportWithSession(t, newTestSession(t, srv, session.WithClient(srv.Client())), args...)
}

// newTestSession returns a session that signs the requests for the server, with the given client options.
func newTestSession(t *testing.T, srv *httptest.Server, opts ...session.Option) session.Session {
	t.Helper()
	serverURL, err := url.Parse(srv.URL)
	require.NoError(t, err)
	sess, err := session.New(append([]session.Option{
		session.WithSigner(&edgegrid.Config{
			Host: serverURL.Host, ClientToken: "akab-client-token", ClientSecret: "client-secret",
			AccessToken: "akab-access-token", MaxBody: 131072,
		}),
	}, opts...)...)
	require.NoError(t, err)
	return sess
}

// runExportWithSession runs the export-datastream command, as registered in the CLI, with the session.
func runExportWithSession(t *testing.T, sess session.Session, args ...string) error {
	t.Helper()

	var exportCmd *cli.Command
	for _, cmd := range commands.CommandLocator() {
		if cmd.Name == "export-datastream" {
			exportCmd = cmd
		}
	}
	require.NotNil(t, exportCmd)
	root := &cli.Command{
		Name:           "akamai-terraform",
		Commands:       []*cli.Command{exportCmd},
		ExitErrHandler: func(context.Context, *cli.Command, error) {},
	}

	// The deadline bounds every request of the export, so that a stalled request or a request loop fails the test
	// instead of blocking the suite until its global timeout.
	ctx, cancel := context.WithTimeout(context.Background(), exportTimeout)
	defer cancel()
	ctx = cliedgegrid.WithSession(ctx, sess)
	ctx = terminal.Context(ctx, terminal.New(terminal.DiscardWriter(), nil, terminal.DiscardWriter()))
	return root.Run(ctx, append([]string{"akamai-terraform", "export-datastream"}, args...))
}

func exitCode(t *testing.T, err error) int {
	t.Helper()
	var exitErr cli.ExitCoder
	require.True(t, errors.As(err, &exitErr), "expected an exit error, got %v", err)
	return exitErr.ExitCode()
}

// assertExportedFiles compares the files that the export wrote to dir with the expected files in testdata/fixture.
func assertExportedFiles(t *testing.T, dir, fixture string) {
	t.Helper()
	for _, f := range []string{"datastream.tf", "variables.tf", "import.sh"} {
		assert.Equal(t, readFile(t, filepath.Join("testdata", fixture, f)), readFile(t, filepath.Join(dir, f)), "file %s does not match", f)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	content, err := os.ReadFile(path)
	require.NoError(t, err)
	return string(content)
}

func TestCmdCreateStream(t *testing.T) {
	t.Run("exports a CDN stream with the V4 API", func(t *testing.T) {
		srv, requests := fakeAPI(t, map[string]apiResponse{
			"/datastream-config-api/v3/log/cdn/streams/12345": {status: http.StatusOK, body: cdnStreamJSON},
			"/datastream-config-api/v4/streams/12345":         {status: http.StatusOK, body: v4StreamJSON},
		})
		dir := t.TempDir()

		require.NoError(t, runExport(t, srv, "--tfworkpath", dir, "12345"))

		// The V3 API tells that the stream is a CDN stream, which the V4 API then reads.
		assert.Equal(t, []string{
			"GET /datastream-config-api/v3/log/cdn/streams/12345",
			"GET /datastream-config-api/v4/streams/12345",
		}, requests())
		// The whole flow, from the JSON response of the V4 API to the files, exports the stream with Delivery Manager
		// support: delivery_manager_support = true, the environments, no contract or group, and the import ID suffix.
		for _, f := range []string{"datastream.tf", "variables.tf", "import.sh"} {
			assert.Equal(t, readFile(t, filepath.Join("testdata", "cmd_delivery_manager_s3", f)), readFile(t, filepath.Join(dir, f)), "file %s does not match", f)
		}
	})

	t.Run("exports a stream that the V3 API rejects for its Delivery Manager configurations with the V4 API", func(t *testing.T) {
		srv, requests := fakeAPI(t, map[string]apiResponse{
			"/datastream-config-api/v3/log/cdn/streams/12345": {status: http.StatusBadRequest, body: deliveryManagerRejectionJSON},
			"/datastream-config-api/v4/streams/12345":         {status: http.StatusOK, body: v4StreamJSON},
		})
		dir := t.TempDir()

		require.NoError(t, runExport(t, srv, "--tfworkpath", dir, "12345"))

		// The SDK decodes the nested V3 rejection, so the V4 API reads the stream, and only then.
		assert.Equal(t, []string{
			"GET /datastream-config-api/v3/log/cdn/streams/12345",
			"GET /datastream-config-api/v4/streams/12345",
		}, requests())
		for _, f := range []string{"datastream.tf", "variables.tf", "import.sh"} {
			assert.Equal(t, readFile(t, filepath.Join("testdata", "cmd_delivery_manager_s3", f)), readFile(t, filepath.Join(dir, f)), "file %s does not match", f)
		}
	})

	t.Run("exports a stream that the V3 API returns without its environments with the V4 API", func(t *testing.T) {
		mixed := strings.Replace(cdnStreamJSON, `"samplingPercentage": 100}`, `"samplingPercentage": 100, "environmentConfigsPresent": true, "integrationType": "HYBRID"}`, 1)
		require.NotEqual(t, cdnStreamJSON, mixed)
		srv, requests := fakeAPI(t, map[string]apiResponse{
			"/datastream-config-api/v3/log/cdn/streams/12345": {status: http.StatusOK, body: mixed},
			"/datastream-config-api/v4/streams/12345":         {status: http.StatusOK, body: v4StreamJSON},
		})
		dir := t.TempDir()

		require.NoError(t, runExport(t, srv, "--tfworkpath", dir, "12345"))

		assert.Equal(t, []string{
			"GET /datastream-config-api/v3/log/cdn/streams/12345",
			"GET /datastream-config-api/v4/streams/12345",
		}, requests())
		for _, f := range []string{"datastream.tf", "variables.tf", "import.sh"} {
			assert.Equal(t, readFile(t, filepath.Join("testdata", "cmd_delivery_manager_s3", f)), readFile(t, filepath.Join(dir, f)), "file %s does not match", f)
		}
	})

	t.Run("doesn't export a stream without its environments when the V4 API isn't available", func(t *testing.T) {
		mixed := strings.Replace(cdnStreamJSON, `"samplingPercentage": 100}`, `"samplingPercentage": 100, "environmentConfigsPresent": true}`, 1)
		srv, _ := fakeAPI(t, map[string]apiResponse{
			"/datastream-config-api/v3/log/cdn/streams/12345": {status: http.StatusOK, body: mixed},
			"/datastream-config-api/v4/streams/12345":         {status: http.StatusServiceUnavailable, body: v4UnavailableJSON},
		})
		dir := t.TempDir()

		err := runExport(t, srv, "--tfworkpath", dir, "12345")

		assert.Equal(t, 1, exitCode(t, err))
		require.Error(t, err)
		assert.Contains(t, err.Error(), "Error exporting stream: error fetching stream 12345: stream requires the DataStream V4 API: "+
			"the stream also monitors Delivery Manager environments, which only the DataStream V4 API serves, and the DataStream V4 API can't read it")
		assert.NoFileExists(t, filepath.Join(dir, "datastream.tf"))
	})

	t.Run("exports a stream with the V3 API when the V4 API isn't available", func(t *testing.T) {
		srv, requests := fakeAPI(t, map[string]apiResponse{
			"/datastream-config-api/v4/streams/12345":         {status: http.StatusServiceUnavailable, body: v4UnavailableJSON},
			"/datastream-config-api/v3/log/cdn/streams/12345": {status: http.StatusOK, body: cdnStreamJSON},
		})
		dir := t.TempDir()

		require.NoError(t, runExport(t, srv, "--tfworkpath", dir, "12345"))

		assert.Equal(t, []string{
			"GET /datastream-config-api/v3/log/cdn/streams/12345",
			"GET /datastream-config-api/v4/streams/12345",
		}, requests())
		stream := readFile(t, filepath.Join(dir, "datastream.tf"))
		assert.Contains(t, stream, `resource "akamai_datastream" "stream_12345" {`)
		assert.Contains(t, stream, `dataset_fields      = [1000, 1002]`)
		assert.Contains(t, stream, `access_key        = var.datastream_access_key`)
		assert.Contains(t, readFile(t, filepath.Join(dir, "variables.tf")), `variable "datastream_secret_access_key" {`)
		assert.Equal(t, "terraform init\nterraform import akamai_datastream.stream_12345 12345\n", readFile(t, filepath.Join(dir, "import.sh")))
	})

	t.Run("exports a stream with the V3 API when the V4 API stays unavailable after the retries", func(t *testing.T) {
		srv, requests := fakeAPI(t, map[string]apiResponse{
			"/datastream-config-api/v4/streams/12345":         {status: http.StatusServiceUnavailable, body: v4UnavailableJSON},
			"/datastream-config-api/v3/log/cdn/streams/12345": {status: http.StatusOK, body: cdnStreamJSON},
		})
		// The session retries like the CLI's, with a small limit and short waits.
		sess := newTestSession(t, srv, session.WithRetries(session.RetryConfig{RetryMax: 2, RetryWaitMin: time.Millisecond, RetryWaitMax: time.Millisecond}))
		retries, ok := sess.Client().Transport.(*retryablehttp.RoundTripper)
		require.True(t, ok, "the session retries the requests")
		retries.Client.HTTPClient = srv.Client()
		dir := t.TempDir()

		require.NoError(t, runExportWithSession(t, sess, "--tfworkpath", dir, "12345"))

		// The V4 API is called once and retried twice before the export falls back to the V3 stream.
		assert.Equal(t, []string{
			"GET /datastream-config-api/v3/log/cdn/streams/12345",
			"GET /datastream-config-api/v4/streams/12345",
			"GET /datastream-config-api/v4/streams/12345",
			"GET /datastream-config-api/v4/streams/12345",
		}, requests())
		assert.Contains(t, readFile(t, filepath.Join(dir, "datastream.tf")), `resource "akamai_datastream" "stream_12345" {`)
		assert.Equal(t, "terraform init\nterraform import akamai_datastream.stream_12345 12345\n", readFile(t, filepath.Join(dir, "import.sh")))
	})

	t.Run("doesn't export a stream without its environments when the retries of the V4 API run out", func(t *testing.T) {
		mixed := strings.Replace(cdnStreamJSON, `"samplingPercentage": 100}`, `"samplingPercentage": 100, "environmentConfigsPresent": true}`, 1)
		require.NotEqual(t, cdnStreamJSON, mixed)
		srv, requests := fakeAPI(t, map[string]apiResponse{
			"/datastream-config-api/v3/log/cdn/streams/12345": {status: http.StatusOK, body: mixed},
			"/datastream-config-api/v4/streams/12345":         {status: http.StatusServiceUnavailable, body: v4UnavailableJSON},
		})
		sess := newTestSession(t, srv, session.WithRetries(session.RetryConfig{RetryMax: 2, RetryWaitMin: time.Millisecond, RetryWaitMax: time.Millisecond}))
		retries, ok := sess.Client().Transport.(*retryablehttp.RoundTripper)
		require.True(t, ok, "the session retries the requests")
		retries.Client.HTTPClient = srv.Client()
		dir := t.TempDir()

		err := runExportWithSession(t, sess, "--tfworkpath", dir, "12345")

		assert.Equal(t, 1, exitCode(t, err))
		require.Error(t, err)
		assert.Contains(t, err.Error(), "Error exporting stream: error fetching stream 12345: stream requires the DataStream V4 API: "+
			"the stream also monitors Delivery Manager environments, which only the DataStream V4 API serves, and the DataStream V4 API can't read it")
		assert.Equal(t, []string{
			"GET /datastream-config-api/v3/log/cdn/streams/12345",
			"GET /datastream-config-api/v4/streams/12345",
			"GET /datastream-config-api/v4/streams/12345",
			"GET /datastream-config-api/v4/streams/12345",
		}, requests())
		entries, err := os.ReadDir(dir)
		require.NoError(t, err)
		assert.Empty(t, entries, "nothing is exported")
	})

	t.Run("exports all streams of a log type and group through the API", func(t *testing.T) {
		srv, requests := fakeAPI(t, map[string]apiResponse{
			"/datastream-config-api/v3/log/gtm/streams?groupId=98765": {status: http.StatusOK, body: `[{"streamId": 7}]`},
			"/datastream-config-api/v3/log/gtm/streams/7":             {status: http.StatusOK, body: gtmStreamJSON},
		})
		dir := t.TempDir()

		require.NoError(t, runExport(t, srv, "--tfworkpath", dir, "--all-streams", "--log-type", "GTM", "--group-id", "grp_98765"))

		assert.Equal(t, []string{
			"GET /datastream-config-api/v3/log/gtm/streams?groupId=98765",
			"GET /datastream-config-api/v3/log/gtm/streams/7",
		}, requests())
		// The resource, the variable of its API token, and its import, named after the stream ID.
		assertExportedFiles(t, dir, "cmd_all_gtm_group")
	})

	t.Run("reads a CDN stream of a group with the V4 API without listing the V4 streams", func(t *testing.T) {
		srv, requests := fakeAPI(t, map[string]apiResponse{
			"/datastream-config-api/v3/log/cdn/streams?groupId=98765": {status: http.StatusOK, body: `[{"streamId": 12345}]`},
			"/datastream-config-api/v4/streams/12345":                 {status: http.StatusOK, body: v4StreamJSON},
		})
		dir := t.TempDir()

		require.NoError(t, runExport(t, srv, "--tfworkpath", dir, "--all-streams", "--log-type", "CDN", "--group-id", "98765"))

		// With --group-id, the V4 API doesn't list the streams, but it still reads the CDN stream that the V3 API listed,
		// so that the export keeps the environment that the V3 API leaves out.
		assert.Equal(t, []string{
			"GET /datastream-config-api/v3/log/cdn/streams?groupId=98765",
			"GET /datastream-config-api/v4/streams/12345",
		}, requests())
		// delivery_manager_support = true, the environment 9001, and the import ID with the Delivery Manager suffix.
		assertExportedFiles(t, dir, "cmd_all_cdn_group")
	})

	t.Run("exports a stream that only the second page of the V4 listing returns", func(t *testing.T) {
		srv, requests := fakeAPI(t, map[string]apiResponse{
			"/datastream-config-api/v4/streams?streamType=cdn": {status: http.StatusOK,
				body: `{"data": [{"id": 12345}], "pagination": {"nextCursor": "page-2"}}`},
			"/datastream-config-api/v4/streams?cursor=page-2&streamType=cdn": {status: http.StatusOK,
				body: `{"data": [{"id": 777}], "pagination": {"nextCursor": null}}`},
			"/datastream-config-api/v3/log/cdn/streams": {status: http.StatusOK, body: `[{"streamId": 12345}]`},
			"/datastream-config-api/v4/streams/12345":   {status: http.StatusOK, body: v4StreamJSON},
			"/datastream-config-api/v4/streams/777": {status: http.StatusOK, body: strings.NewReplacer(
				`"id": 12345`, `"id": 777`, `"name": "cli stream"`, `"name": "page two stream"`,
				`[{"propertyId": 111}, {"environmentId": 9001}]`, `[{"environmentId": 9002}]`).Replace(v4StreamJSON)},
		})
		dir := t.TempDir()

		require.NoError(t, runExport(t, srv, "--tfworkpath", dir, "--all-streams", "--log-type", "CDN"))

		// The second page is requested with the cursor of the first, and only the V4 API lists the stream 777.
		assert.Equal(t, []string{
			"GET /datastream-config-api/v4/streams?streamType=cdn",
			"GET /datastream-config-api/v4/streams?cursor=page-2&streamType=cdn",
			"GET /datastream-config-api/v3/log/cdn/streams",
			"GET /datastream-config-api/v4/streams/777",
			"GET /datastream-config-api/v4/streams/12345",
		}, requests())
		// Both streams, with the environment 9002 of the stream 777 that only the second page lists, and both imports.
		assertExportedFiles(t, dir, "cmd_all_v4_two_pages")
	})

	t.Run("exits with code 2 for a stream that the resource can't represent", func(t *testing.T) {
		srv, _ := fakeAPI(t, map[string]apiResponse{
			"/datastream-config-api/v3/log/cdn/streams/12345": {status: http.StatusOK, body: cdnStreamJSON},
			"/datastream-config-api/v4/streams/12345":         {status: http.StatusOK, body: savedDestinationStreamJSON},
		})
		dir := t.TempDir()

		err := runExport(t, srv, "--tfworkpath", dir, "12345")

		assert.Equal(t, 2, exitCode(t, err))
		assert.EqualError(t, err, `Error exporting stream: unsupported stream: the stream uses the saved destination "saved-1", which the akamai_datastream resource doesn't support`)
		assert.NoFileExists(t, filepath.Join(dir, "datastream.tf"))
	})

	t.Run("exits with code 1 for a stream that doesn't exist with the log type", func(t *testing.T) {
		srv, requests := fakeAPI(t, map[string]apiResponse{})

		err := runExport(t, srv, "--tfworkpath", t.TempDir(), "--log-type", "CDN", "12345")

		assert.Equal(t, 1, exitCode(t, err))
		assert.EqualError(t, err, "Error exporting stream: stream not found: no CDN stream 12345; omit --log-type to detect the log type of the stream")
		// A CDN stream is read with the V4 API first, and with the V3 API when the V4 API doesn't know it.
		assert.Equal(t, []string{
			"GET /datastream-config-api/v4/streams/12345",
			"GET /datastream-config-api/v3/log/cdn/streams/12345",
		}, requests())
	})

	t.Run("exits with code 2 when no listed stream can be exported", func(t *testing.T) {
		srv, _ := fakeAPI(t, map[string]apiResponse{
			"/datastream-config-api/v3/log/gtm/streams":   {status: http.StatusOK, body: `[{"streamId": 7}]`},
			"/datastream-config-api/v3/log/gtm/streams/7": {status: http.StatusOK, body: strings.Replace(gtmStreamJSON, `"DYNATRACE"`, `"UNKNOWN"`, 1)},
		})

		err := runExport(t, srv, "--tfworkpath", t.TempDir(), "--all-streams", "--log-type", "GTM")

		assert.Equal(t, 2, exitCode(t, err))
		assert.EqualError(t, err, `Error exporting streams: unsupported stream: none of the 1 streams can be exported: skipped the stream 7: unsupported stream: destination type "UNKNOWN"`)
	})

	for _, file := range []string{"datastream.tf", "variables.tf", "import.sh"} {
		t.Run("doesn't overwrite existing "+file, func(t *testing.T) {
			srv, requests := fakeAPI(t, map[string]apiResponse{})
			dir := t.TempDir()
			path := filepath.Join(dir, file)
			require.NoError(t, os.WriteFile(path, []byte("existing"), 0600))

			err := runExport(t, srv, "--tfworkpath", dir, "12345")

			assert.Equal(t, 1, exitCode(t, err))
			assert.EqualError(t, err, "file "+path+" already exists")
			assert.Empty(t, requests())
			assert.Equal(t, "existing", readFile(t, path))
		})
	}

	invalid := map[string]struct {
		args      []string
		withError string
	}{
		"no stream ID": {
			withError: "Error exporting DataStream configuration: invalid argument: pass the ID of the stream to export, or --all-streams to export all streams",
		},
		"stream ID that isn't a number": {
			args:      []string{"abc"},
			withError: `Error exporting stream: invalid argument: the stream ID must be a positive integer: "abc"`,
		},
		"stream ID that isn't positive": {
			args:      []string{"0"},
			withError: `Error exporting stream: invalid argument: the stream ID must be a positive integer: "0"`,
		},
		"stream ID with all": {
			args:      []string{"--all-streams", "12345"},
			withError: "Error exporting DataStream configuration: invalid argument: --all-streams doesn't take a stream ID",
		},
		"group ID without all": {
			args:      []string{"--group-id", "1", "12345"},
			withError: "Error exporting DataStream configuration: invalid argument: --group-id requires --all-streams",
		},
		"invalid group ID": {
			args:      []string{"--all-streams", "--group-id", "abc"},
			withError: `Error exporting streams: invalid argument: the group ID must be a positive integer, optionally with the grp_ prefix: "abc"`,
		},
	}
	for name, test := range invalid {
		t.Run("exits with code 1 for "+name, func(t *testing.T) {
			srv, requests := fakeAPI(t, map[string]apiResponse{})

			err := runExport(t, srv, append([]string{"--tfworkpath", t.TempDir()}, test.args...)...)

			assert.Equal(t, 1, exitCode(t, err))
			assert.EqualError(t, err, test.withError)
			assert.Empty(t, requests(), "an invalid command must not call the API")
		})
	}
}

func TestCmdCreateStreamOtherLogTypeDoesNotCallV4(t *testing.T) {
	srv, requests := fakeAPI(t, map[string]apiResponse{
		"/datastream-config-api/v3/log/appsec/streams/12345": {status: http.StatusOK, body: strings.Replace(
			strings.Replace(gtmStreamJSON, `"streamId": 7`, `"streamId": 12345`, 1), `"properties": [{"propertyName": "www"}]`, `"appSecConfigs": [{"appSecId": 77}]`, 1)},
	})

	require.NoError(t, runExport(t, srv, "--tfworkpath", t.TempDir(), "12345"))

	// The V4 API answers 503 for other log types, which the session would retry for minutes, so it isn't called.
	assert.Equal(t, []string{
		"GET /datastream-config-api/v3/log/cdn/streams/12345",
		"GET /datastream-config-api/v3/log/appsec/streams/12345",
	}, requests())
}
