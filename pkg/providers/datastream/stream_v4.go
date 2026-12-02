package datastream

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/datastream"
	v4 "github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/datastream/v4"
)

// streamDetails is a stream read from either DataStream API, in the V3 representation that the provider resource
// uses, with what the V3 representation can't hold.
type streamDetails struct {
	datastream.DetailedStreamVersion

	logType datastream.LogType
	// deliveryManager tells whether the stream was read with the DataStream V4 API, which the provider uses with
	// `delivery_manager_support = true`.
	deliveryManager bool
	// propertyIDs are the IDs of the properties of a stream read with the V4 API in ascending order. They are kept as
	// int64, because the int of the V3 representation can't hold every ID on 32-bit platforms.
	propertyIDs []int64
	// environments are the IDs of the Delivery Manager environments of the stream in ascending order.
	environments []int64
	// webSocketFields are the IDs of the WebSocket data set fields of the stream in the order of the API. The V3
	// representation can't tell them from the general fields, and a field ID can be both, so they are kept apart.
	webSocketFields []int64
	// uploadFilePrefixSet and uploadFileSuffixSet tell whether the V4 API returned the upload file prefix and suffix,
	// distinguishing an explicitly empty value from a missing one.
	uploadFilePrefixSet, uploadFileSuffixSet bool
}

// v4StreamTypes maps the stream types of the DataStream V4 API to the log types of the provider. The V4 API serves
// only CDN streams.
//
// Delivery Manager support and the DataStream V4 API are in Beta. They reach GA together with the DataStream V4 API,
// whose GA date isn't announced yet; the provider's `delivery_manager_support` argument is in Beta until then.
var v4StreamTypes = map[v4.StreamType]datastream.LogType{
	v4.StreamTypeCDN: datastream.LogTypeCDN,
}

// v4FieldTypeWebSocket is the type of a WebSocket data set field. The API compares it case-insensitively.
const v4FieldTypeWebSocket = "WebSocket"

// v4StreamToDetails converts a stream of the DataStream V4 API the same way the provider does when it reads a stream
// with `delivery_manager_support = true`.
func v4StreamToDetails(stream v4.Stream) (*streamDetails, error) {
	logType, ok := v4StreamTypes[v4.StreamType(stream.StreamType)]
	if !ok {
		return nil, fmt.Errorf("%w: stream type %q isn't supported by the akamai_datastream resource", ErrUnsupportedStream, stream.StreamType)
	}
	destination, err := v4DestinationToV3(stream.Destination)
	if err != nil {
		return nil, err
	}
	status, err := v4StatusToStreamStatus(deref(stream.Status))
	if err != nil {
		return nil, err
	}

	result := &streamDetails{
		DetailedStreamVersion: datastream.DetailedStreamVersion{
			CollectMidgress:    deref(stream.CollectMidgress),
			Destination:        destination,
			NotificationEmails: stream.NotificationEmails,
			StreamID:           stream.ID,
			StreamName:         stream.Name,
			StreamStatus:       status,
			SamplingPercentage: int(deref(stream.SamplingPercentage)),
			LogType:            logType,
		},
		logType:         logType,
		deliveryManager: true,
	}
	// The API reports the latency profile only for the accounts in the latency coexistence program.
	result.EnableFasterLatency = stream.EnableFasterLatency
	result.EnableCompleteness = stream.EnableCompleteness
	for _, field := range stream.Fields {
		// The API lists a field ID that general and WebSocket logs share once for each type, and the provider takes
		// the WebSocket fields in `websocket_dataset_fields`, so the type, not the group, decides where a field goes.
		if field.Type != nil && strings.EqualFold(*field.Type, v4FieldTypeWebSocket) {
			result.webSocketFields = append(result.webSocketFields, field.ID)
			continue
		}
		result.DatasetFields = append(result.DatasetFields, datastream.DataSetField{
			DatasetFieldID:    int(field.ID),
			DatasetFieldGroup: deref(field.Group),
		})
	}
	for _, object := range stream.Objects {
		switch {
		case object.PropertyID != nil:
			result.propertyIDs = append(result.propertyIDs, *object.PropertyID)
		case object.EnvironmentID != nil:
			result.environments = append(result.environments, *object.EnvironmentID)
		default:
			return nil, fmt.Errorf("%w: stream %d has an object with neither a property ID nor an environment ID",
				ErrUnsupportedStream, stream.ID)
		}
	}
	// The API returns the objects in any order, so they are sorted to keep the export stable.
	slices.Sort(result.propertyIDs)
	slices.Sort(result.environments)

	if delivery := stream.Delivery; delivery != nil {
		result.DeliveryConfiguration = datastream.DeliveryConfiguration{
			Format:           datastream.FormatType(strings.ToUpper(deref(delivery.Format))),
			Frequency:        datastream.Frequency{IntervalInSeconds: datastream.IntervalInSeconds(deref(delivery.UploadIntervalSeconds))},
			UploadFilePrefix: deref(delivery.UploadFilePrefix),
			UploadFileSuffix: deref(delivery.UploadFileSuffix),
		}
		result.uploadFilePrefixSet = delivery.UploadFilePrefix != nil
		result.uploadFileSuffixSet = delivery.UploadFileSuffix != nil
		if delivery.Compression != nil {
			result.Destination.CompressLogs = v4.Compression(*delivery.Compression) == v4.CompressionGzip
		}
		if delivery.FieldDelimiter != nil {
			delimiter := datastream.DelimiterType(strings.ToUpper(*delivery.FieldDelimiter))
			result.DeliveryConfiguration.Delimiter = &delimiter
		}
	}
	return result, nil
}

// v4DestinationToV3 converts the destination details of a V4 stream, which use the V3 connector field names, to the
// V3 destination. The provider supports only inline destinations.
//
// It mirrors v4DestinationToV3 of the provider's pkg/providers/datastream/stream.go, so that the exported
// configuration matches what the provider reads, and the plan after the import shows no diff. Keep the two in sync when
// either changes. Unlike the provider, the export also rejects a stream without a destination.
func v4DestinationToV3(details *v4.StreamDestinationDetails) (datastream.Destination, error) {
	var destination datastream.Destination
	if details == nil {
		return destination, fmt.Errorf("%w: the stream has no destination", ErrUnsupportedStream)
	}
	if details.ID != nil && *details.ID != "" {
		return destination, fmt.Errorf("%w: the stream uses the saved destination %q, which the akamai_datastream "+
			"resource doesn't support", ErrUnsupportedStream, *details.ID)
	}
	data, err := json.Marshal(details.Details)
	if err != nil {
		return destination, fmt.Errorf("reading stream destination: %w", err)
	}
	if err := json.Unmarshal(data, &destination); err != nil {
		return destination, fmt.Errorf("reading stream destination: %w", err)
	}
	// The V4 API doesn't use the case of the V3 destination types.
	for destinationType := range connectorKeys {
		if strings.EqualFold(string(destinationType), string(destination.DestinationType)) {
			destination.DestinationType = destinationType
			break
		}
	}
	return destination, nil
}

// v4StatusToStreamStatus maps a V4 stream status to the V3 one it pairs with: "inactive" is a stream that was never
// activated ([datastream.StreamStatusInactive]), and "deactivated" one that was activated, then deactivated
// ([datastream.StreamStatusDeactivated]). Any other status, or none, is an error: the export sets `active` from the
// status, and guessing it could deactivate an active stream, or activate an inactive one, when the export is applied.
//
// It mirrors v4StatusToStreamStatus of the provider's pkg/providers/datastream/stream.go, so that `active` matches the
// state that the provider reads. Keep the two in sync when either changes. Unlike the provider, the export rejects a
// missing status and compares the status case-insensitively.
func v4StatusToStreamStatus(status string) (datastream.StreamStatus, error) {
	switch strings.ToLower(status) {
	case "active":
		return datastream.StreamStatusActivated, nil
	case "activating":
		return datastream.StreamStatusActivating, nil
	case "deactivating":
		return datastream.StreamStatusDeactivating, nil
	case "deactivated":
		return datastream.StreamStatusDeactivated, nil
	case "inactive":
		return datastream.StreamStatusInactive, nil
	default:
		return "", fmt.Errorf("%w: stream status %q, so the export can't tell whether the stream is active", ErrUnsupportedStream, status)
	}
}

// deref returns the value that v points to, or the zero value for nil, like deref of the provider's
// pkg/providers/datastream/stream.go.
func deref[T any](v *T) T {
	var zero T
	if v == nil {
		return zero
	}
	return *v
}
