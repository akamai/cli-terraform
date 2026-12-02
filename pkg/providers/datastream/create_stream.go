// Package datastream contains code for exporting DataStream streams.
package datastream

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/datastream"
	v4 "github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/datastream/v4"
	"github.com/akamai/cli-terraform/v3/pkg/edgegrid"
	"github.com/akamai/cli-terraform/v3/pkg/templates"
	"github.com/akamai/cli-terraform/v3/pkg/tools"
	"github.com/akamai/cli/v2/pkg/color"
	"github.com/akamai/cli/v2/pkg/terminal"
	"github.com/urfave/cli/v3"
)

type (
	// TFData represents the data used in DataStream templates.
	TFData struct {
		Streams    []TFStream
		EdgercPath string
		Section    string
	}

	// TFStream represents the data used for exporting an `akamai_datastream` resource.
	TFStream struct {
		ResourceName           string
		StreamID               int64
		StreamName             string
		Active                 bool
		LogType                string
		DeliveryManagerSupport bool
		ContractID             string
		GroupID                string
		CollectMidgress        bool
		// LatencyProfile is the `latency_profile` of a CDN stream, or empty when the API doesn't report it.
		LatencyProfile         string
		SamplingPercentage     int
		DatasetFields          []int
		WebSocketDatasetFields []int64
		NotificationEmails     []string
		Properties             []string
		Environments           []int64
		AppSecConfigs          []int
		ServiceIDs             []int64
		Zones                  []string
		GTMProperties          []string
		DeliveryConfiguration  TFDeliveryConfiguration
		Connector              TFConnector
	}

	// TFDeliveryConfiguration represents the `delivery_configuration` block of a stream.
	TFDeliveryConfiguration struct {
		Format         string
		FieldDelimiter string
		IntervalInSecs int
		// UploadFilePrefix and UploadFileSuffix are nil when the configuration doesn't set them, so that the
		// provider uses its defaults.
		UploadFilePrefix *string
		UploadFileSuffix *string
	}
)

const (
	// midgressDatasetField is the data set field that the API adds to a stream that collects midgress traffic. The
	// provider controls it with `collect_midgress`, so it never appears in `dataset_fields`.
	midgressDatasetField = 2051

	defaultUploadFilePrefix = "ak"
	defaultUploadFileSuffix = "ds"
)

var (
	//go:embed templates/*
	templateFiles embed.FS

	// ErrInvalidArgument is returned when an argument of the command is invalid.
	ErrInvalidArgument = errors.New("invalid argument")
	// ErrFetchingStream is returned when the stream can't be fetched.
	ErrFetchingStream = errors.New("error fetching stream")
	// ErrStreamNotFound is returned when no DataStream API serves the stream.
	ErrStreamNotFound = errors.New("stream not found")
	// ErrUnsupportedStream is returned when the stream uses a configuration that the provider can't represent.
	ErrUnsupportedStream = errors.New("unsupported stream")
	// ErrSavingFiles is returned when an issue with processing templates occurs.
	ErrSavingFiles = errors.New("error saving terraform project files")

	// probeLogTypes are the log types tried, in this order, when the log type of the stream isn't given. The API
	// path of a stream contains its log type, and the response doesn't.
	probeLogTypes = []datastream.LogType{
		datastream.LogTypeCDN,
		datastream.LogTypeAppSec,
		datastream.LogTypeAnswerX,
		datastream.LogTypeEdgeWorkers,
		datastream.LogTypeEDNS,
		datastream.LogTypeGTM,
	}
)

// CmdCreateStream is an entrypoint to the export-datastream command.
func CmdCreateStream(ctx context.Context, cmd *cli.Command) error {
	if err := validateArguments(cmd.Bool("all-streams"), cmd.IsSet("group-id"), cmd.NArg()); err != nil {
		return cli.Exit(color.RedString("Error exporting DataStream configuration: %s", err), 1)
	}

	// tfWorkPath is a target directory for generated terraform resources.
	var tfWorkPath = "./"
	if cmd.IsSet("tfworkpath") {
		tfWorkPath = cmd.String("tfworkpath")
	}
	streamPath := filepath.Join(tfWorkPath, "datastream.tf")
	variablesPath := filepath.Join(tfWorkPath, "variables.tf")
	importPath := filepath.Join(tfWorkPath, "import.sh")
	if err := tools.CheckFiles(streamPath, variablesPath, importPath); err != nil {
		return cli.Exit(color.RedString("%s", err.Error()), 1)
	}

	sess := edgegrid.GetSession(ctx)
	templateProcessor := templates.FSTemplateProcessor{
		TemplatesFS: templateFiles,
		TemplateTargets: map[string]string{
			"datastream.tmpl": streamPath,
			"variables.tmpl":  variablesPath,
			"imports.tmpl":    importPath,
		},
	}

	if cmd.Bool("all-streams") {
		params := createStreamsParams{
			logType:           cmd.String("log-type"),
			edgercPath:        edgegrid.GetEdgercPath(cmd),
			configSection:     edgegrid.GetEdgercSection(cmd),
			client:            datastream.Client(sess),
			clientV4:          v4.Client(sess),
			templateProcessor: templateProcessor,
		}
		if cmd.IsSet("group-id") {
			groupID, err := parseGroupID(cmd.String("group-id"))
			if err != nil {
				return cli.Exit(color.RedString("Error exporting streams: %s", err), 1)
			}
			params.groupID = &groupID
		}
		if err := createStreams(ctx, params); err != nil {
			return cli.Exit(color.RedString("Error exporting streams: %s", err), exitCode(err))
		}
		return nil
	}

	streamID, err := strconv.ParseInt(cmd.Args().Get(0), 10, 64)
	if err != nil || streamID <= 0 {
		return cli.Exit(color.RedString("Error exporting stream: %s: the stream ID must be a positive integer: %q",
			ErrInvalidArgument, cmd.Args().Get(0)), 1)
	}

	params := createStreamParams{
		streamID:          streamID,
		logType:           cmd.String("log-type"),
		edgercPath:        edgegrid.GetEdgercPath(cmd),
		configSection:     edgegrid.GetEdgercSection(cmd),
		client:            datastream.Client(sess),
		clientV4:          v4.Client(sess),
		templateProcessor: templateProcessor,
	}

	if err = createStream(ctx, params); err != nil {
		return cli.Exit(color.RedString("Error exporting stream: %s", err), exitCode(err))
	}
	return nil
}

// exitCode returns the exit code for an error of the export: 2 for a stream that the export doesn't support, and 1
// for any other error.
func exitCode(err error) int {
	if errors.Is(err, ErrUnsupportedStream) {
		return 2
	}
	return 1
}

// validateArguments checks the combination of the stream ID argument and the flags: either one stream ID, or `--all-streams`
// with the flags that only apply to it.
func validateArguments(all, groupIDSet bool, argCount int) error {
	if all {
		if argCount > 0 {
			return fmt.Errorf("%w: --all-streams doesn't take a stream ID", ErrInvalidArgument)
		}
		return nil
	}
	if groupIDSet {
		return fmt.Errorf("%w: --group-id requires --all-streams", ErrInvalidArgument)
	}
	if argCount != 1 {
		return fmt.Errorf("%w: pass the ID of the stream to export, or --all-streams to export all streams", ErrInvalidArgument)
	}
	return nil
}

// parseGroupID parses a group ID with or without the `grp_` prefix.
func parseGroupID(value string) (int, error) {
	groupID, err := strconv.Atoi(strings.TrimPrefix(value, "grp_"))
	if err != nil || groupID <= 0 {
		return 0, fmt.Errorf("%w: the group ID must be a positive integer, optionally with the grp_ prefix: %q", ErrInvalidArgument, value)
	}
	return groupID, nil
}

type createStreamParams struct {
	streamID int64
	// logType is the log type given with `--log-type`. It's empty when the log type has to be discovered.
	logType           string
	edgercPath        string
	configSection     string
	client            datastream.DS
	clientV4          v4.DS
	templateProcessor templates.TemplateProcessor
}

func createStream(ctx context.Context, params createStreamParams) (e error) {
	term := terminal.Get(ctx)
	term.Spinner().Start("Fetching stream %d", params.streamID)
	defer func() {
		if e != nil {
			term.Spinner().Fail()
		}
	}()

	stream, err := fetchStream(ctx, params)
	if err != nil {
		return err
	}
	term.Spinner().OK()

	term.Spinner().Start("Extracting data")
	tfStream, err := buildTFStream(stream, variablePrefix)
	if err != nil {
		return err
	}
	tfData := buildTFData(params.edgercPath, params.configSection, []TFStream{tfStream})
	term.Spinner().OK()

	term.Spinner().Start("Saving TF configurations")
	if err = params.templateProcessor.ProcessTemplates(tfData); err != nil {
		return fmt.Errorf("%w: %w", ErrSavingFiles, err)
	}
	term.Spinner().OK()

	term.Printf("Terraform configuration for stream '%s' (%d) was saved successfully\n", tfStream.StreamName, params.streamID)
	printSecretsNote(term, tfData)
	return nil
}

// fetchStream reads the stream with the API that serves it. A CDN stream is read with the DataStream V4 API, and
// with the V3 API only when the V4 API can't serve it. The V4 API serves only CDN streams and answers 503 for the other
// log types, which the session retries for minutes. So without a log type, the V3 API first tells whether the stream
// is a CDN stream, and the other log types are read with the V3 API only.
func fetchStream(ctx context.Context, params createStreamParams) (*streamDetails, error) {
	if params.logType == "" {
		return probeStream(ctx, params)
	}
	logType, err := parseLogType(params.logType)
	if err != nil {
		return nil, err
	}
	var stream *streamDetails
	if logType == datastream.LogTypeCDN {
		stream, err = fetchCDNStream(ctx, params.client, params.clientV4, params.streamID)
	} else {
		stream, err = fetchStreamV3(ctx, params.client, params.streamID, logType)
	}
	// The stream can exist with another log type, which the API path of the stream contains. The API answers a
	// request with another log type with 404 or with 403, like a request that the client isn't allowed to make,
	// so both get the hint.
	switch {
	case errors.Is(err, ErrStreamNotFound):
		return nil, fmt.Errorf("%w: no %s stream %d; omit --log-type to detect the log type of the stream",
			ErrStreamNotFound, logType, params.streamID)
	case err != nil && !errors.Is(err, ErrUnsupportedStream) && !errors.Is(err, datastream.ErrServerError) &&
		!errors.Is(err, datastream.ErrDeliveryManagerStream):
		return nil, fmt.Errorf("%w; if the stream has another log type than %s, omit --log-type to detect it", err, logType)
	}
	return stream, err
}

// fetchCDNStream reads a CDN stream with the DataStream V4 API, or with the V3 API when the V4 API can't serve it,
// unless the V3 API returns the stream without its Delivery Manager environments.
func fetchCDNStream(ctx context.Context, client datastream.DS, clientV4 v4.DS, streamID int64) (*streamDetails, error) {
	stream, err := fetchStreamV4(ctx, clientV4, streamID)
	if !fallsBackToV3(err) {
		return stream, err
	}
	v3Stream, v3Err := fetchStreamV3(ctx, client, streamID, datastream.LogTypeCDN)
	if v3Err != nil {
		return nil, v3Err
	}
	if envErr := requireV4ForEnvironments(streamID, v3Stream, err); envErr != nil {
		return nil, envErr
	}
	return v3Stream, nil
}

// requireV4ForEnvironments rejects a CDN stream that the DataStream V3 API flags with `environmentConfigsPresent`.
// The V3 API returns a stream that monitors both properties and Delivery Manager environments without its
// environments, so exporting it would silently drop them; only the V4 API, which failed with v4Err, serves them. The
// error matches [datastream.ErrDeliveryManagerStream], like the V3 API's rejection of a stream that monitors only
// environments.
func requireV4ForEnvironments(streamID int64, v3Stream *streamDetails, v4Err error) error {
	if !deref(v3Stream.EnvironmentConfigsPresent) {
		return nil
	}
	return fmt.Errorf("%w %d: %w: the stream also monitors Delivery Manager environments, which only the DataStream "+
		"V4 API serves, and the DataStream V4 API can't read it: %w", ErrFetchingStream, streamID, datastream.ErrDeliveryManagerStream, v4Err)
}

// fallsBackToV3 tells whether the DataStream V4 API failed to read a stream in a way that the V3 API can still serve:
// the V4 API isn't enabled on the host or answers 503 for a stream that isn't a CDN stream, the client has no access
// to it, or it doesn't know the stream. Any other error, such as a server error or a stream that the resource can't
// represent, isn't retried with another API, so that the export never silently changes.
func fallsBackToV3(err error) bool {
	return err != nil && (errors.Is(err, v4.ErrServiceUnavailable) || errors.Is(err, v4.ErrForbidden) ||
		errors.Is(err, ErrStreamNotFound) || v4RetriesExhausted(err))
}

// v4RetriesExhausted tells whether the retries of the session for a V4 read of a stream ran out. The session retries a
// 503 and then returns its own error without the response, so the status of an unavailable V4 API is lost. The
// retries give up the same way after other server errors and rate limits, which then fall back to V3 as well.
func v4RetriesExhausted(err error) bool {
	return errors.Is(err, v4.ErrGetStream) && strings.Contains(err.Error(), " giving up after ")
}

// fetchStreamV3 reads a stream of a known log type with the DataStream V3 API.
func fetchStreamV3(ctx context.Context, client datastream.DS, streamID int64, logType datastream.LogType) (*streamDetails, error) {
	details, err := client.GetStream(ctx, datastream.GetStreamRequest{StreamID: streamID, LogType: logType})
	if err != nil {
		return nil, wrapV3FetchError(streamID, err)
	}
	return &streamDetails{DetailedStreamVersion: *details, logType: logType}, nil
}

// wrapV3FetchError wraps an error of the DataStream V3 API. The V3 API rejects a stream with Delivery Manager
// configurations, which only the V4 API serves, and the V4 API already failed to read it.
func wrapV3FetchError(streamID int64, err error) error {
	if errors.Is(err, datastream.ErrDeliveryManagerStream) {
		return fmt.Errorf("%w %d: the stream has Delivery Manager configurations, which only the DataStream V4 API "+
			"serves, and the DataStream V4 API can't read it: %w", ErrFetchingStream, streamID, err)
	}
	return wrapFetchError(streamID, err)
}

// probeStream reads the stream with the DataStream V3 API for every log type until the API serves it, like the
// provider does on import. A CDN stream is then read with the V4 API, which serves its Delivery Manager configuration.
func probeStream(ctx context.Context, params createStreamParams) (*streamDetails, error) {
	var otherErr error
	for _, logType := range probeLogTypes {
		details, err := params.client.GetStream(ctx, datastream.GetStreamRequest{StreamID: params.streamID, LogType: logType})
		if err == nil {
			stream := &streamDetails{DetailedStreamVersion: *details, logType: logType}
			if logType == datastream.LogTypeCDN {
				return preferV4(ctx, params.clientV4, params.streamID, stream)
			}
			return stream, nil
		}
		if logType == datastream.LogTypeCDN && errors.Is(err, datastream.ErrDeliveryManagerStream) {
			// Only the V4 API serves a stream with Delivery Manager configurations.
			stream, v4Err := fetchStreamV4(ctx, params.clientV4, params.streamID)
			if fallsBackToV3(v4Err) {
				return nil, wrapV3FetchError(params.streamID, err)
			}
			return stream, v4Err
		}
		if errors.Is(err, datastream.ErrServerError) {
			return nil, fmt.Errorf("%w %d with the log type %s: %w", ErrFetchingStream, params.streamID, logType, err)
		}
		if !errors.Is(err, datastream.ErrNotFound) && otherErr == nil {
			otherErr = err
		}
	}
	// A stream that doesn't exist for one log type must not hide an unrelated failure for another one.
	if otherErr != nil {
		return nil, fmt.Errorf("%w %d: %w", ErrFetchingStream, params.streamID, otherErr)
	}
	return nil, fmt.Errorf("%w: no stream %d for any of the log types %s; pass --log-type to read it with a specific log type",
		ErrStreamNotFound, params.streamID, joinLogTypes(probeLogTypes))
}

// preferV4 reads a CDN stream that the DataStream V3 API served with the V4 API, and keeps the V3 stream when the V4
// API can't serve it, unless the V3 stream misses Delivery Manager environments.
func preferV4(ctx context.Context, clientV4 v4.DS, streamID int64, v3Stream *streamDetails) (*streamDetails, error) {
	stream, err := fetchStreamV4(ctx, clientV4, streamID)
	if fallsBackToV3(err) {
		if envErr := requireV4ForEnvironments(streamID, v3Stream, err); envErr != nil {
			return nil, envErr
		}
		return v3Stream, nil
	}
	return stream, err
}

func fetchStreamV4(ctx context.Context, client v4.DS, streamID int64) (*streamDetails, error) {
	stream, err := client.GetStream(ctx, v4.GetStreamRequest{StreamID: streamID})
	if err != nil {
		return nil, wrapFetchError(streamID, err)
	}
	if stream == nil {
		return nil, fmt.Errorf("%w %d: the API returned no stream", ErrFetchingStream, streamID)
	}
	return v4StreamToDetails(v4.Stream(*stream))
}

func wrapFetchError(streamID int64, err error) error {
	if errors.Is(err, datastream.ErrNotFound) || errors.Is(err, v4.ErrNotFound) {
		return fmt.Errorf("%w: the stream %d doesn't exist", ErrStreamNotFound, streamID)
	}
	return fmt.Errorf("%w %d: %w", ErrFetchingStream, streamID, err)
}

func parseLogType(value string) (datastream.LogType, error) {
	for _, logType := range probeLogTypes {
		if strings.EqualFold(value, string(logType)) {
			return logType, nil
		}
	}
	return "", fmt.Errorf("%w: unsupported log type %q, expected one of %s", ErrInvalidArgument, value, joinLogTypes(probeLogTypes))
}

func joinLogTypes(logTypes []datastream.LogType) string {
	names := make([]string, 0, len(logTypes))
	for _, logType := range logTypes {
		names = append(names, string(logType))
	}
	return strings.Join(names, ", ")
}

// printSecretsNote tells the user to set the secrets of the destinations, which the API doesn't return.
func printSecretsNote(term terminal.Terminal, tfData TFData) {
	for _, stream := range tfData.Streams {
		if len(stream.Connector.Variables) > 0 {
			term.Printf("The API doesn't return the secrets of the destinations. Set them in the variables of variables.tf before running import.sh\n")
			return
		}
	}
}

// buildTFData returns the data of the templates for the streams.
func buildTFData(edgercPath, configSection string, streams []TFStream) TFData {
	return TFData{
		Streams:    streams,
		EdgercPath: edgercPath,
		Section:    configSection,
	}
}

// buildTFStream returns the `akamai_datastream` resource of the stream. The variables of the secrets of its
// destination have the given prefix.
func buildTFStream(stream *streamDetails, variablePrefix string) (TFStream, error) {
	connector, err := buildConnector(stream.Destination, variablePrefix)
	if err != nil {
		return TFStream{}, err
	}

	tfStream := TFStream{
		ResourceName:           resourceName(stream.StreamID),
		StreamID:               stream.StreamID,
		StreamName:             stream.StreamName,
		Active:                 isActive(stream.StreamStatus),
		DeliveryManagerSupport: stream.deliveryManager,
		CollectMidgress:        stream.CollectMidgress,
		SamplingPercentage:     stream.SamplingPercentage,
		NotificationEmails:     stream.NotificationEmails,
		Connector:              connector,
		DeliveryConfiguration:  buildDeliveryConfiguration(stream, connector.Key),
	}
	if stream.logType != datastream.LogTypeCDN {
		tfStream.LogType = string(stream.logType)
	}
	// Delivery Manager streams are account-wide, so the provider doesn't allow a contract and a group for them.
	if !stream.deliveryManager {
		tfStream.ContractID = strings.TrimPrefix(stream.ContractID, "ctr_")
		if stream.GroupID > 0 {
			tfStream.GroupID = strconv.Itoa(stream.GroupID)
		}
	}

	switch stream.logType {
	case datastream.LogTypeCDN:
		tfStream.LatencyProfile = latencyProfile(stream.DetailedStreamVersion)
		tfStream.DatasetFields = datasetFields(stream.DatasetFields)
		if stream.deliveryManager {
			for _, id := range stream.propertyIDs {
				tfStream.Properties = append(tfStream.Properties, strconv.FormatInt(id, 10))
			}
		} else {
			for _, property := range stream.Properties {
				tfStream.Properties = append(tfStream.Properties, strconv.Itoa(property.PropertyID))
			}
		}
		tfStream.Environments = stream.environments
		tfStream.WebSocketDatasetFields = stream.webSocketFields
	case datastream.LogTypeAppSec:
		for _, config := range stream.AppSecConfigs {
			tfStream.AppSecConfigs = append(tfStream.AppSecConfigs, config.AppSecID)
		}
	case datastream.LogTypeAnswerX:
		tfStream.DatasetFields = datasetFields(stream.DatasetFields)
		for _, service := range stream.AnswerXServiceIDs {
			tfStream.ServiceIDs = append(tfStream.ServiceIDs, service.SSID)
		}
	case datastream.LogTypeEdgeWorkers:
		// The API selects all data set fields of an EdgeWorkers stream, and the provider doesn't accept them.
	case datastream.LogTypeEDNS:
		tfStream.DatasetFields = datasetFields(stream.DatasetFields)
		for _, zone := range stream.Zones {
			tfStream.Zones = append(tfStream.Zones, zone.ZoneName)
		}
	case datastream.LogTypeGTM:
		tfStream.DatasetFields = datasetFields(stream.DatasetFields)
		// The API returns the GTM properties of a GTM stream as its properties, and the provider takes their names.
		for _, property := range stream.Properties {
			tfStream.GTMProperties = append(tfStream.GTMProperties, property.PropertyName)
		}
	default:
		return TFStream{}, fmt.Errorf("%w: log type %q", ErrUnsupportedStream, stream.logType)
	}
	// The provider requires data set fields for these log types and doesn't accept the midgress field, so it can't
	// represent a stream without fields, or whose only field is the midgress field. The WebSocket fields go in
	// `websocket_dataset_fields`, so they don't satisfy the requirement either.
	if requiresDatasetFields(stream.logType) && len(tfStream.DatasetFields) == 0 {
		reason := "has no data set fields"
		switch {
		case len(stream.DatasetFields) == 0 && len(stream.webSocketFields) > 0:
			reason = "has only WebSocket data set fields, which the resource sets with websocket_dataset_fields"
		case len(stream.DatasetFields) > 0:
			reason = fmt.Sprintf("has none other than the midgress field %d, which the resource sets with collect_midgress",
				midgressDatasetField)
		}
		return TFStream{}, fmt.Errorf("%w: the akamai_datastream resource requires at least one data set field for the %s "+
			"log type, and the stream %s", ErrUnsupportedStream, stream.logType, reason)
	}
	return tfStream, nil
}

// requiresDatasetFields tells whether the provider requires `dataset_fields` for the log type.
func requiresDatasetFields(logType datastream.LogType) bool {
	switch logType {
	case datastream.LogTypeCDN, datastream.LogTypeAnswerX, datastream.LogTypeEDNS, datastream.LogTypeGTM:
		return true
	}
	return false
}

// resourceName returns the resource name of the stream, `stream_<stream ID>`. The stream name is in the `stream_name`
// argument. The name comes from the stream ID only, so that a stream keeps its resource address in every export, with
// or without `--all-streams`: a name taken from the stream name would change when the stream is renamed, so that
// Terraform would plan to destroy the stream and create it again.
func resourceName(streamID int64) string {
	return "stream_" + strconv.FormatInt(streamID, 10)
}

// isActive tells whether the stream is active, or is being activated, so that the export doesn't deactivate it.
func isActive(status datastream.StreamStatus) bool {
	return status == datastream.StreamStatusActivated || status == datastream.StreamStatusActivating
}

// datasetFields returns the IDs of the data set fields in the order of the API, which is the order of the fields in
// log lines, without the midgress field.
func datasetFields(fields []datastream.DataSetField) []int {
	var ids []int
	for _, field := range fields {
		if field.DatasetFieldID == midgressDatasetField {
			continue
		}
		ids = append(ids, field.DatasetFieldID)
	}
	return ids
}

func buildDeliveryConfiguration(stream *streamDetails, connectorKey string) TFDeliveryConfiguration {
	cfg := stream.DeliveryConfiguration
	result := TFDeliveryConfiguration{
		Format:         string(cfg.Format),
		IntervalInSecs: int(cfg.Frequency.IntervalInSeconds),
	}
	if cfg.Delimiter != nil {
		result.FieldDelimiter = string(*cfg.Delimiter)
	}
	if !connectorHasFilenameOptions(connectorKey) {
		// The provider rejects the file name options for destinations that don't receive files.
		return result
	}
	result.UploadFilePrefix = uploadFilePart(cfg.UploadFilePrefix, defaultUploadFilePrefix, stream.uploadFilePrefixSet)
	result.UploadFileSuffix = uploadFilePart(cfg.UploadFileSuffix, defaultUploadFileSuffix, stream.uploadFileSuffixSet)
	return result
}

// uploadFilePart returns the value to configure for an upload file prefix or suffix, or nil to keep the default of
// the provider. The provider reads an empty value as its default, except for an explicitly empty value from the V4
// API, which it keeps.
func uploadFilePart(value, defaultValue string, explicitlySet bool) *string {
	if strings.TrimSpace(value) == "" && !explicitlySet {
		return nil
	}
	if value == defaultValue {
		return nil
	}
	return &value
}

// latencyProfile returns the `latency_profile` of a stream, or an empty string when the API doesn't report it. The
// API reports it only for the CDN streams of the accounts in the latency coexistence program.
func latencyProfile(stream datastream.DetailedStreamVersion) string {
	switch {
	case deref(stream.EnableFasterLatency):
		return "FASTER_LATENCY"
	case deref(stream.EnableCompleteness):
		return "COMPLETENESS"
	default:
		return ""
	}
}
