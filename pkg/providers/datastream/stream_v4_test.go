package datastream

import (
	"fmt"
	"math"
	"testing"

	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/datastream"
	v4 "github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/datastream/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestV4StreamToDetails(t *testing.T) {
	t.Run("sorts the properties and the environments, which the API returns in any order", func(t *testing.T) {
		stream := v4.Stream(*v4StreamResponse())
		stream.Objects = []v4.StreamObjectDetails{
			{PropertyID: ptr(int64(333)), Name: ptr("c")},
			{EnvironmentID: ptr(int64(9002))},
			{PropertyID: ptr(int64(111)), Name: ptr("a")},
			{EnvironmentID: ptr(int64(9001))},
			{PropertyID: ptr(int64(222)), Name: ptr("b")},
		}

		details, err := v4StreamToDetails(stream)

		require.NoError(t, err)
		assert.Equal(t, []int64{111, 222, 333}, details.propertyIDs)
		assert.Empty(t, details.Properties)
		assert.Equal(t, []int64{9001, 9002}, details.environments)
		assert.True(t, details.deliveryManager)
		assert.Equal(t, datastream.LogTypeCDN, details.logType)
	})

	t.Run("keeps the WebSocket fields apart from the general fields", func(t *testing.T) {
		stream := v4.Stream(*v4StreamResponse())
		stream.Fields = []v4.Field{
			{ID: 1000, Group: ptr("general"), Type: ptr("General")},
			{ID: 2000, Group: ptr("general"), Type: ptr("WebSocket")},
			{ID: 1000, Group: ptr("general"), Type: ptr("websocket")},
		}

		details, err := v4StreamToDetails(stream)

		require.NoError(t, err)
		assert.Equal(t, []datastream.DataSetField{{DatasetFieldID: 1000, DatasetFieldGroup: "general"}}, details.DatasetFields)
		assert.Equal(t, []int64{2000, 1000}, details.webSocketFields)
	})

	t.Run("without delivery details", func(t *testing.T) {
		stream := v4.Stream(*v4StreamResponse())
		stream.Delivery = nil

		details, err := v4StreamToDetails(stream)

		require.NoError(t, err)
		assert.Equal(t, datastream.DeliveryConfiguration{}, details.DeliveryConfiguration)
		assert.False(t, details.uploadFilePrefixSet)
		assert.False(t, details.uploadFileSuffixSet)
	})

	t.Run("without compression keeps the compression of the destination", func(t *testing.T) {
		stream := v4.Stream(*v4StreamResponse())
		stream.Delivery.Compression = nil
		stream.Destination.Details["compressLogs"] = true

		details, err := v4StreamToDetails(stream)

		require.NoError(t, err)
		assert.True(t, details.Destination.CompressLogs)
	})

	errorTests := map[string]struct {
		change    func(*v4.Stream)
		withError string
	}{
		"unsupported stream type": {
			change:    func(s *v4.Stream) { s.StreamType = "edns" },
			withError: `unsupported stream: stream type "edns" isn't supported by the akamai_datastream resource`,
		},
		"object without an ID": {
			change:    func(s *v4.Stream) { s.Objects = []v4.StreamObjectDetails{{Name: ptr("nameless")}} },
			withError: "unsupported stream: stream 12345 has an object with neither a property ID nor an environment ID",
		},
		"no destination": {
			change:    func(s *v4.Stream) { s.Destination = nil },
			withError: "unsupported stream: the stream has no destination",
		},
		"saved destination": {
			change:    func(s *v4.Stream) { s.Destination = &v4.StreamDestinationDetails{ID: ptr("saved-1")} },
			withError: `unsupported stream: the stream uses the saved destination "saved-1", which the akamai_datastream resource doesn't support`,
		},
		"destination that can't be encoded": {
			change:    func(s *v4.Stream) { s.Destination.Details["displayName"] = math.Inf(1) },
			withError: "reading stream destination: json: unsupported value: +Inf",
		},
		"destination with a value of another type": {
			change:    func(s *v4.Stream) { s.Destination.Details["displayName"] = 5 },
			withError: "reading stream destination: json: cannot unmarshal number into Go struct field Destination.displayName of type string",
		},
	}
	for name, test := range errorTests {
		t.Run("error "+name, func(t *testing.T) {
			stream := v4.Stream(*v4StreamResponse())
			test.change(&stream)

			_, err := v4StreamToDetails(stream)

			assert.EqualError(t, err, test.withError)
		})
	}

	t.Run("an empty saved destination ID is an inline destination", func(t *testing.T) {
		stream := v4.Stream(*v4StreamResponse())
		stream.Destination.ID = ptr("")

		details, err := v4StreamToDetails(stream)

		require.NoError(t, err)
		assert.Equal(t, datastream.DestinationTypeGcs, details.Destination.DestinationType)
	})
}

func TestV4StatusToStreamStatus(t *testing.T) {
	for status, expected := range map[string]datastream.StreamStatus{
		"active":       datastream.StreamStatusActivated,
		"activating":   datastream.StreamStatusActivating,
		"deactivating": datastream.StreamStatusDeactivating,
		"deactivated":  datastream.StreamStatusDeactivated,
		"inactive":     datastream.StreamStatusInactive,
		"ACTIVE":       datastream.StreamStatusActivated,
	} {
		t.Run(status, func(t *testing.T) {
			got, err := v4StatusToStreamStatus(status)
			require.NoError(t, err)
			assert.Equal(t, expected, got)
		})
	}

	// an unknown status, or none, isn't guessed, because the export sets `active` from it.
	for name, status := range map[string]string{"unknown status": "suspended", "no status": ""} {
		t.Run(name, func(t *testing.T) {
			got, err := v4StatusToStreamStatus(status)
			require.ErrorIs(t, err, ErrUnsupportedStream)
			assert.EqualError(t, err, fmt.Sprintf("unsupported stream: stream status %q, so the export can't tell whether the stream is active", status))
			assert.Empty(t, got)
		})
	}

	t.Run("stream with an unknown status", func(t *testing.T) {
		stream := v4.Stream(*v4StreamResponse())
		stream.Status = ptr("suspended")
		_, err := v4StreamToDetails(stream)
		require.ErrorIs(t, err, ErrUnsupportedStream)
		assert.EqualError(t, err, `unsupported stream: stream status "suspended", so the export can't tell whether the stream is active`)
	})
}

func TestV4CompressionOtherThanGzip(t *testing.T) {
	stream := v4.Stream(*v4StreamResponse())
	stream.Delivery.Compression = ptr("none")
	stream.Destination.Details["compressLogs"] = true

	details, err := v4StreamToDetails(stream)

	require.NoError(t, err)
	// The compression of the delivery takes precedence over the destination.
	assert.False(t, details.Destination.CompressLogs)
}

func TestV4StreamToDetailsLatencyProfile(t *testing.T) {
	tests := map[string]struct {
		faster, completeness *bool
		expected             string
	}{
		"faster latency":      {faster: ptr(true), completeness: ptr(false), expected: "FASTER_LATENCY"},
		"completeness":        {faster: ptr(false), completeness: ptr(true), expected: "COMPLETENESS"},
		"not reported":        {expected: ""},
		"reported as false":   {faster: ptr(false), completeness: ptr(false), expected: ""},
		"only faster latency": {faster: ptr(true), expected: "FASTER_LATENCY"},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			stream := v4.Stream(*v4StreamResponse())
			stream.EnableFasterLatency = test.faster
			stream.EnableCompleteness = test.completeness
			details, err := v4StreamToDetails(stream)
			require.NoError(t, err)
			assert.Equal(t, test.expected, latencyProfile(details.DetailedStreamVersion))

			tfStream, err := buildTFStream(details, "stream")
			require.NoError(t, err)
			assert.Equal(t, test.expected, tfStream.LatencyProfile)
		})
	}
}

func TestBuildTFStreamLatencyProfileOnlyForCDN(t *testing.T) {
	for logType, details := range map[datastream.LogType]func() *datastream.DetailedStreamVersion{
		datastream.LogTypeCDN: v3Stream,
		datastream.LogTypeAnswerX: func() *datastream.DetailedStreamVersion {
			stream := v3Stream()
			stream.Properties = nil
			stream.AnswerXServiceIDs = []datastream.AnswerXServiceDetail{{SSID: 5}}
			return stream
		},
	} {
		t.Run(string(logType), func(t *testing.T) {
			stream := details()
			stream.EnableCompleteness = ptr(true)
			tfStream, err := buildTFStream(&streamDetails{DetailedStreamVersion: *stream, logType: logType}, "stream")
			require.NoError(t, err)
			if logType == datastream.LogTypeCDN {
				assert.Equal(t, "COMPLETENESS", tfStream.LatencyProfile)
				return
			}
			assert.Empty(t, tfStream.LatencyProfile)
		})
	}
}

// TestV4StreamToDetailsFieldDelimiter checks that the delimiter that the V4 API returns in lower case is exported as the
// name that the provider takes.
func TestV4StreamToDetailsFieldDelimiter(t *testing.T) {
	tests := map[string]struct {
		delimiter *string
		expected  string
	}{
		"tab":          {delimiter: ptr("tab"), expected: "TAB"},
		"space":        {delimiter: ptr("space"), expected: "SPACE"},
		"TAB":          {delimiter: ptr("TAB"), expected: "TAB"},
		"no delimiter": {expected: ""},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			stream := v4.Stream(*v4StreamResponse())
			stream.Delivery.Format = ptr("structured")
			stream.Delivery.FieldDelimiter = test.delimiter
			details, err := v4StreamToDetails(stream)
			require.NoError(t, err)

			tfStream, err := buildTFStream(details, "stream")
			require.NoError(t, err)
			assert.Equal(t, test.expected, tfStream.DeliveryConfiguration.FieldDelimiter)
			assert.Equal(t, "STRUCTURED", tfStream.DeliveryConfiguration.Format)
		})
	}
}
