package datastream

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/datastream"
	v4 "github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/datastream/v4"
	"github.com/akamai/cli-terraform/v3/pkg/templates"
	"github.com/akamai/cli/v2/pkg/terminal"
)

var (
	// ErrListingStreams is returned when the streams can't be listed completely: the V3 API fails with a server error
	// or gives no answer, the V4 API fails, or the API rejects listing every log type.
	ErrListingStreams = errors.New("error listing streams")

	// errV4ListStarted marks a failure of the DataStream V4 API after it listed a page of streams, which never falls
	// back to the V3 API, because the V4 API serves the streams.
	errV4ListStarted = errors.New("the DataStream V4 API failed after it listed a page of streams")
)

type createStreamsParams struct {
	// logType limits the export to the streams of a log type. It's empty to export the streams of every log type.
	logType string
	// groupID limits the export to the streams of a group. It's nil to export the streams of every group, which
	// excludes EDGEWORKERS streams, because the API lists them only for a group.
	groupID           *int
	edgercPath        string
	configSection     string
	client            datastream.DS
	clientV4          v4.DS
	templateProcessor templates.TemplateProcessor
}

// streamRef is a stream found in a list of streams.
type streamRef struct {
	id      int64
	logType datastream.LogType
	// onlyV4 tells that only the DataStream V4 API listed the stream, such as a stream with Delivery Manager
	// configurations, which only the V4 API can read.
	onlyV4 bool
}

// createStreams exports all the streams of the account, or of a group, into one configuration. Streams that the
// provider can't represent are skipped with a warning.
func createStreams(ctx context.Context, params createStreamsParams) (e error) {
	term := terminal.Get(ctx)
	term.Spinner().Start("Listing streams")
	defer func() {
		if e != nil {
			term.Spinner().Fail()
		}
	}()

	refs, warnings, v4Available, err := listStreams(ctx, params)
	if err != nil {
		return err
	}
	term.Spinner().OK()

	term.Spinner().Start("Fetching %d streams", len(refs))
	var streams []TFStream
	// used holds the resource names and the variable names that the export already uses.
	used := make(map[string]bool, len(refs))
	var skipped []string
	unsupported := false
	for _, ref := range refs {
		tfStream, err := exportListedStream(ctx, params, ref, v4Available, used)
		if err != nil {
			// A stream that the provider can't represent, or that was deleted after it was listed, is
			// skipped. Any other error stops the export, so that a failure of the API never produces a partial export
			// that looks complete.
			// A stream that only the V4 API serves in full is skipped as well when the client can't access the V4 API at
			// all, so that its Delivery Manager environments aren't silently dropped from the export. A failure of the
			// V4 API that can be temporary, such as a 503, still stops the export.
			if !errors.Is(err, ErrUnsupportedStream) && !errors.Is(err, ErrStreamNotFound) && !errors.Is(err, errV4NotAccessible) {
				return err
			}
			skipped = append(skipped, fmt.Sprintf("skipped the stream %d: %s", ref.id, err))
			unsupported = unsupported || errors.Is(err, ErrUnsupportedStream)
			continue
		}
		streams = append(streams, tfStream)
	}
	warnings = append(warnings, skipped...)
	if len(streams) == 0 {
		if len(refs) == 0 {
			if len(warnings) > 0 {
				return fmt.Errorf("%w: no streams found; listing warnings: %s", ErrStreamNotFound, strings.Join(warnings, "; "))
			}
			return fmt.Errorf("%w: no streams found", ErrStreamNotFound)
		}
		reason := ErrStreamNotFound
		if unsupported {
			reason = ErrUnsupportedStream
		}
		return fmt.Errorf("%w: none of the %d streams can be exported: %s", reason, len(refs), strings.Join(skipped, "; "))
	}
	term.Spinner().OK()

	term.Spinner().Start("Saving TF configurations")
	tfData := buildTFData(params.edgercPath, params.configSection, streams)
	if err = params.templateProcessor.ProcessTemplates(tfData); err != nil {
		return fmt.Errorf("%w: %w", ErrSavingFiles, err)
	}
	term.Spinner().OK()

	for _, warning := range warnings {
		term.WriteErrorf("Warning: %s\n", warning)
	}
	term.Printf("Terraform configuration for %d of %d streams was saved successfully\n", len(streams), len(refs))
	printSecretsNote(term, tfData)
	return nil
}

// listStreams lists the streams to export. The DataStream V4 API lists the CDN streams account-wide, including the
// streams with Delivery Manager configurations, so the command queries it first when the export isn't limited to a
// group. The V3
// API then lists the streams of every log type, which for CDN adds only the streams that the V4 API didn't list. It
// also tells whether the V4 API is available, so that the CDN streams are read with it.
func listStreams(ctx context.Context, params createStreamsParams) ([]streamRef, []string, bool, error) {
	logTypes := probeLogTypes
	if params.logType != "" {
		logType, err := parseLogType(params.logType)
		if err != nil {
			return nil, nil, false, err
		}
		logTypes = []datastream.LogType{logType}
	}

	var refs []streamRef
	var warnings []string
	// seen holds the index of every listed stream in refs.
	seen := make(map[int64]int)
	add := func(ids []int64, logType datastream.LogType, onlyV4 bool) {
		start := len(refs)
		for _, id := range ids {
			if i, ok := seen[id]; ok {
				// The V3 API also lists a stream that the V4 API listed, or a listing returns a stream twice, for
				// example on two pages.
				refs[i].onlyV4 = refs[i].onlyV4 && onlyV4
				continue
			}
			// The ID is recorded when it's added, so that a stream that the same listing returns again isn't added
			// twice. The sort below moves the streams, so their indices are refreshed after it.
			seen[id] = len(refs)
			refs = append(refs, streamRef{id: id, logType: logType, onlyV4: onlyV4})
		}
		sortRefs(refs[start:])
		for i := start; i < len(refs); i++ {
			seen[refs[i].id] = i
		}
	}
	listed := 0
	v4Available := true

	if params.groupID == nil && slices.Contains(logTypes, datastream.LogTypeCDN) {
		ids, err := listStreamsV4(ctx, params.clientV4)
		switch {
		case errors.Is(err, v4.ErrForbidden) && !errors.Is(err, errV4ListStarted):
			// The client can't access the DataStream V4 API at all, so it can't manage streams with Delivery Manager
			// configurations either. The V3 API lists and reads the CDN streams then.
			v4Available = false
			warnings = append(warnings, fmt.Sprintf("the client can't access the DataStream V4 API, so the DataStream V3 API listed and read the CDN streams: %s", err))
		case err != nil:
			// Only the V4 API lists the streams with Delivery Manager configurations, so falling back to the V3 API
			// could miss them. A 503 doesn't tell that the V4 API is disabled, and it can be temporary.
			return nil, nil, false, fmt.Errorf("%w: DataStream V4 API: %w", ErrListingStreams, err)
		default:
			listed++
			add(ids, datastream.LogTypeCDN, true)
		}
	}

	for _, logType := range logTypes {
		if logType == datastream.LogTypeEdgeWorkers && params.groupID == nil {
			if params.logType != "" {
				return nil, nil, false, fmt.Errorf("%w: the API lists %s streams only for a group, so --group-id is required",
					ErrInvalidArgument, logType)
			}
			warnings = append(warnings, fmt.Sprintf("skipped the %s streams: the API lists them only for a group, so pass --group-id to export them", logType))
			continue
		}
		streams, err := params.client.ListStreams(ctx, datastream.ListStreamsRequest{LogType: logType, GroupID: params.groupID})
		if err != nil {
			// The API rejects with a 403 the listing of a log type that the account or the client can't access, which
			// doesn't prevent exporting the other log types. The export then misses the streams of that log type, so
			// the warning tells it. Any other error, such as a rate limit, another rejection, a server error, or a
			// request that got no answer, doesn't tell that the account can't access the log type and can hide its
			// streams, so it stops the export.
			if !errors.Is(err, datastream.ErrForbidden) {
				return nil, nil, false, fmt.Errorf("%w: %s: %w", ErrListingStreams, logType, err)
			}
			warnings = append(warnings, fmt.Sprintf("skipped the %s streams, because the API rejected listing them: %s", logType, err))
			continue
		}
		listed++
		ids := make([]int64, 0, len(streams))
		for _, stream := range streams {
			ids = append(ids, stream.StreamID)
		}
		add(ids, logType, false)
	}

	if listed == 0 {
		return nil, nil, false, fmt.Errorf("%w: %s", ErrListingStreams, strings.Join(warnings, "; "))
	}
	return refs, warnings, v4Available, nil
}

// listStreamsV4 returns the IDs of the CDN streams of every page of the DataStream V4 API. A failure after the first
// page matches errV4ListStarted, so that the caller never falls back to the V3 API for a partial list.
func listStreamsV4(ctx context.Context, client v4.DS) ([]int64, error) {
	var ids []int64
	cursor := ""
	// visited holds the cursors of the requested pages, so that a cycle of cursors, such as c1, c2, c1, fails instead
	// of requesting the same pages again and again.
	visited := map[string]bool{}
	for {
		visited[cursor] = true
		resp, err := client.ListStreams(ctx, v4.ListStreamsRequest{StreamType: v4.StreamTypeCDN, Cursor: cursor})
		if err != nil {
			if cursor != "" {
				return nil, fmt.Errorf("%w: %w", errV4ListStarted, err)
			}
			return nil, err
		}
		for _, stream := range resp.Streams {
			ids = append(ids, stream.ID)
		}
		if resp.Pagination == nil || resp.Pagination.NextCursor == nil || *resp.Pagination.NextCursor == "" {
			return ids, nil
		}
		next := *resp.Pagination.NextCursor
		if visited[next] {
			return nil, fmt.Errorf("invalid DataStream V4 pagination: next cursor %q repeats a requested cursor", next)
		}
		cursor = next
	}
}

// exportListedStream returns the resource of a listed stream. The error matches ErrUnsupportedStream for a stream that
// the provider can't represent, and ErrStreamNotFound for a stream that was deleted after it was listed.
func exportListedStream(ctx context.Context, params createStreamsParams, ref streamRef, v4Available bool, used map[string]bool) (TFStream, error) {
	stream, err := fetchListedStream(ctx, params, ref, v4Available)
	if err != nil {
		return TFStream{}, err
	}
	return buildListedTFStream(stream, used)
}

// fetchListedStream reads a listed stream. A CDN stream is read with the DataStream V4 API first, unless the V4 API
// isn't available, in which case a stream that the V3 API returns without its Delivery Manager environments fails. A
// stream that only the V4 API listed is read with the V4 API only: the V3 API can't read it, so its answer, such as a
// 404, would make the export skip the stream as deleted.
func fetchListedStream(ctx context.Context, params createStreamsParams, ref streamRef, v4Available bool) (*streamDetails, error) {
	if ref.onlyV4 {
		return fetchStreamV4(ctx, params.clientV4, ref.id)
	}
	if ref.logType != datastream.LogTypeCDN {
		return fetchStreamV3(ctx, params.client, ref.id, ref.logType)
	}
	if !v4Available {
		stream, err := fetchStreamV3(ctx, params.client, ref.id, ref.logType)
		if err != nil {
			return nil, err
		}
		if err := requireV4ForEnvironments(ref.id, stream, errV4NotAccessible); err != nil {
			return nil, err
		}
		return stream, nil
	}
	return fetchCDNStream(ctx, params.client, params.clientV4, ref.id)
}

// errV4NotAccessible tells that the DataStream V4 API rejected listing the streams, so the CDN streams are read with
// the V3 API only.
var errV4NotAccessible = errors.New("the client can't access the DataStream V4 API")

// buildListedTFStream returns the resource of a stream of a multi-stream export. Its resource name is
// `stream_<stream ID>`, as in a single-stream export (see [resourceName]), and the variables of its secrets are
// prefixed with the resource name. When a name is still used, which only the same stream listed twice could cause, the
// names get a counter until they are unique.
func buildListedTFStream(stream *streamDetails, used map[string]bool) (TFStream, error) {
	base := resourceName(stream.StreamID)
	for attempt := 0; ; attempt++ {
		name := base
		if attempt > 0 {
			name += "_" + strconv.Itoa(attempt+1)
		}
		tfStream, err := buildTFStream(stream, name+"_")
		if err != nil {
			return TFStream{}, err
		}
		keys := []string{"resource:" + name}
		for _, variable := range tfStream.Connector.Variables {
			keys = append(keys, "variable:"+variable.Name)
		}
		if slices.ContainsFunc(keys, func(key string) bool { return used[key] }) {
			continue
		}
		for _, key := range keys {
			used[key] = true
		}
		tfStream.ResourceName = name
		return tfStream, nil
	}
}

func sortRefs(refs []streamRef) {
	slices.SortFunc(refs, func(a, b streamRef) int { return cmp.Compare(a.id, b.id) })
}
