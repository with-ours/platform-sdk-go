// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package oursprivacy

import (
	"context"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/with-ours/platform-sdk-go/v2/internal/apijson"
	"github.com/with-ours/platform-sdk-go/v2/internal/apiquery"
	"github.com/with-ours/platform-sdk-go/v2/internal/requestconfig"
	"github.com/with-ours/platform-sdk-go/v2/option"
	"github.com/with-ours/platform-sdk-go/v2/packages/param"
	"github.com/with-ours/platform-sdk-go/v2/packages/respjson"
)

// AnalyticsService contains methods and other services that help with interacting
// with the ours-privacy-platform API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewAnalyticsService] method instead.
type AnalyticsService struct {
	Options []option.RequestOption
}

// NewAnalyticsService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewAnalyticsService(opts ...option.RequestOption) (r AnalyticsService) {
	r = AnalyticsService{}
	r.Options = opts
	return
}

// Discover the filter properties, operators, and providers available to analytics
// query definitions. Requires API-key scope or current OAuth user permission:
// variables:find-default
func (r *AnalyticsService) QueryCatalog(ctx context.Context, opts ...option.RequestOption) (res *AnalyticsQueryCatalogResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "rest/v1/analytics/query-catalog"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Discover property paths recently observed in event data. Results are suggestions
// from a fixed recent 30-day sample and may be incomplete; callers can still use
// manually entered paths. Use `eventName` and `sourceId` to narrow the
// suggestions. Requires API-key scope or current OAuth user permission:
// variables:find-custom, web-analytics:view
func (r *AnalyticsService) PropertySuggestions(ctx context.Context, query AnalyticsPropertySuggestionsParams, opts ...option.RequestOption) (res *AnalyticsPropertySuggestionsResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "rest/v1/analytics/property-suggestions"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Read the time zone this organization counts analytics days in. Insight, funnel,
// journey and dashboard dates, presets and daily buckets use it, and Insight
// results echo it as `scope.timeZone`. Returns `UTC` with `isSet: false` until an
// admin sets a zone. Requires API-key scope or current OAuth user permission:
// web-analytics:view
func (r *AnalyticsService) ReportingTimeZone(ctx context.Context, opts ...option.RequestOption) (res *AnalyticsReportingTimeZoneResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "rest/v1/analytics/reporting-time-zone"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Discover the event names this account has collected in the last 30 days, for
// Insight metric `eventNames`, the `eventName` of funnel steps and journey flows,
// or the `eventName` filter of `GET /rest/v1/analytics/property-suggestions`.
// Returns `{ entities }` in alphabetical order. The list is not paginated: it
// holds up to the 500 most frequent names, and newly seen events may take a few
// minutes to appear. Names missing from the list still work when entered exactly.
// Requires API-key scope or current OAuth user permission: web-analytics:view
func (r *AnalyticsService) EventNames(ctx context.Context, opts ...option.RequestOption) (res *AnalyticsEventNamesResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "rest/v1/analytics/event-names"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Profile the properties one event carries: for each path in custom event
// properties, custom visitor properties, the consent state, and the default
// properties the SDK collects (URL, host, referrer, user agent, UTM tags), the
// observed JSON types, the share of events that carry it, an approximate distinct
// count, and the most frequent values. Use it to check whether a field a mapping
// expects ever arrives, whether a value is a string or an array, or how an event
// name is cased, without exporting raw events. Statistics come from up to the
// 1,000 most recent events in the window, fewer when payloads are large
// (`sampleSize` says how many); `eventCount` is the exact total. Values are never
// returned for paths that identify a person (email, phone, name, IP, click IDs),
// for objects and arrays, or for paths with more than 20 distinct values in the
// sample. Find names with `GET /rest/v1/analytics/event-names`. The window
// defaults to the last 30 days and spans at most 31; an unknown `sourceId`
// returns 404. Requires API-key scope or current OAuth user permission:
// variables:find-custom, web-analytics:view
func (r *AnalyticsService) EventPropertyStats(ctx context.Context, query AnalyticsEventPropertyStatsParams, opts ...option.RequestOption) (res *AnalyticsEventPropertyStatsResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "rest/v1/analytics/event-property-stats"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

type AnalyticsQueryCatalogResponse struct {
	// Fields available to analytics report filters.
	Entries []AnalyticsQueryCatalogResponseEntry `json:"entries" api:"required"`
	// Known limits of analytics filtering.
	Limitations []string `json:"limitations" api:"required"`
	// Catalog format version.
	//
	// Any of 1.
	Version float64 `json:"version" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Entries     respjson.Field
		Limitations respjson.Field
		Version     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AnalyticsQueryCatalogResponse) RawJSON() string { return r.JSON.raw }
func (r *AnalyticsQueryCatalogResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AnalyticsQueryCatalogResponseEntry struct {
	// Catalog identifier for this filterable field.
	ID string `json:"id" api:"required"`
	// Human-readable field name.
	Label string `json:"label" api:"required"`
	// How a filter treats events where the field is absent.
	MissingBehavior string `json:"missingBehavior" api:"required"`
	// Operators this field accepts in a filter condition.
	Operators []string `json:"operators" api:"required"`
	// Data source that supplies the field value.
	Provider string `json:"provider" api:"required"`
	// Whether the field belongs to the event or to its session.
	Scope string `json:"scope" api:"required"`
	// False when the field identifies a person, so reports can filter on it but not
	// break down by it.
	SupportsBreakdown bool `json:"supportsBreakdown" api:"required"`
	// Value type the filter compares against.
	Type string `json:"type" api:"required"`
	// Value types allowed for a path-based field.
	AllowedTypes []string `json:"allowedTypes" api:"nullable"`
	// True when a property path must be supplied, as for custom event properties.
	RequiresPath bool `json:"requiresPath" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                respjson.Field
		Label             respjson.Field
		MissingBehavior   respjson.Field
		Operators         respjson.Field
		Provider          respjson.Field
		Scope             respjson.Field
		SupportsBreakdown respjson.Field
		Type              respjson.Field
		AllowedTypes      respjson.Field
		RequiresPath      respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AnalyticsQueryCatalogResponseEntry) RawJSON() string { return r.JSON.raw }
func (r *AnalyticsQueryCatalogResponseEntry) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AnalyticsPropertySuggestionsResponse struct {
	// Property paths and value types observed in a sample of recent events.
	Entities []AnalyticsPropertySuggestionsResponseEntity `json:"entities" api:"required"`
	// Start of the observation window the suggestions were drawn from.
	From time.Time `json:"from" api:"required" format:"date-time"`
	// True when the suggestions come from a sample, so some paths may be missing.
	Sampled bool `json:"sampled" api:"required"`
	// End of the observation window the suggestions were drawn from.
	To time.Time `json:"to" api:"required" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Entities    respjson.Field
		From        respjson.Field
		Sampled     respjson.Field
		To          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AnalyticsPropertySuggestionsResponse) RawJSON() string { return r.JSON.raw }
func (r *AnalyticsPropertySuggestionsResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AnalyticsPropertySuggestionsResponseEntity struct {
	// Property path segments, outermost first.
	Path []string `json:"path" api:"required"`
	// Property bag the path belongs to.
	//
	// Any of "event.properties", "event.visitor_properties".
	Property string `json:"property" api:"required"`
	// False when the path identifies a person, so reports can filter on it but not
	// break down by it.
	SupportsBreakdown bool `json:"supportsBreakdown" api:"required"`
	// Value type observed at this path.
	//
	// Any of "string", "number", "boolean".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Path              respjson.Field
		Property          respjson.Field
		SupportsBreakdown respjson.Field
		Type              respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AnalyticsPropertySuggestionsResponseEntity) RawJSON() string { return r.JSON.raw }
func (r *AnalyticsPropertySuggestionsResponseEntity) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AnalyticsReportingTimeZoneResponse struct {
	// False while no admin has chosen a zone, so `timeZone` is the `UTC` default.
	IsSet bool `json:"isSet" api:"required"`
	// IANA time zone the organization counts analytics days in: date ranges, presets,
	// daily buckets and "today" on Insights, Funnels, Journeys and dashboards. `UTC`
	// until an admin sets one.
	TimeZone string `json:"timeZone" api:"required"`
	// Changes when the zone changes. `default` while no zone is set.
	Version string `json:"version" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		IsSet       respjson.Field
		TimeZone    respjson.Field
		Version     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AnalyticsReportingTimeZoneResponse) RawJSON() string { return r.JSON.raw }
func (r *AnalyticsReportingTimeZoneResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AnalyticsEventNamesResponse struct {
	// Distinct event names seen in the last 30 days, alphabetical. Not paginated: the
	// list holds up to the 500 most frequent names.
	Entities []AnalyticsEventNamesResponseEntity `json:"entities" api:"required"`
	// Start of the observation window the suggestions were drawn from.
	From time.Time `json:"from" api:"required" format:"date-time"`
	// True when rare names may be missing from the list. Missing names still work when
	// entered exactly.
	Sampled bool `json:"sampled" api:"required"`
	// End of the observation window the suggestions were drawn from.
	To time.Time `json:"to" api:"required" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Entities    respjson.Field
		From        respjson.Field
		Sampled     respjson.Field
		To          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AnalyticsEventNamesResponse) RawJSON() string { return r.JSON.raw }
func (r *AnalyticsEventNamesResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AnalyticsEventNamesResponseEntity struct {
	// Event name exactly as collected, including `$`-prefixed system events.
	Name string `json:"name" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AnalyticsEventNamesResponseEntity) RawJSON() string { return r.JSON.raw }
func (r *AnalyticsEventNamesResponseEntity) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AnalyticsEventPropertyStatsResponse struct {
	// One entry per property path, most common first.
	Entities []AnalyticsEventPropertyStatsResponseEntity `json:"entities" api:"required"`
	// Exact number of events with this name in the window, before sampling.
	EventCount int64 `json:"eventCount" api:"required"`
	// The event name that was profiled.
	EventName string `json:"eventName" api:"required"`
	// Start of the observation window the suggestions were drawn from.
	From time.Time `json:"from" api:"required" format:"date-time"`
	// Sampled events whose property payload was too large to inspect; their paths
	// count as absent, so shares are a lower bound when this is above zero.
	OversizedSampleCount int64 `json:"oversizedSampleCount" api:"required"`
	// Most recent events in the window that the property statistics were computed
	// from, at most 1000.
	SampleSize int64 `json:"sampleSize" api:"required"`
	// End of the observation window the suggestions were drawn from.
	To time.Time `json:"to" api:"required" format:"date-time"`
	// True when more than 500 paths were seen and only the most common were returned.
	Truncated bool `json:"truncated" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Entities             respjson.Field
		EventCount           respjson.Field
		EventName            respjson.Field
		From                 respjson.Field
		OversizedSampleCount respjson.Field
		SampleSize           respjson.Field
		To                   respjson.Field
		Truncated            respjson.Field
		ExtraFields          map[string]respjson.Field
		raw                  string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AnalyticsEventPropertyStatsResponse) RawJSON() string { return r.JSON.raw }
func (r *AnalyticsEventPropertyStatsResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AnalyticsEventPropertyStatsResponseEntity struct {
	// Path segments under `property`, outermost first. For `event.default_properties`
	// it is the single property key, which is also filterable as catalog field
	// `event.default_properties.<key>`.
	Path []string `json:"path" api:"required"`
	// Where the value lives: custom event properties, custom visitor properties, the
	// consent state the SDK attached, or the default properties the SDK collects (URL,
	// host, referrer, user agent, UTM tags).
	//
	// Any of "event.properties", "event.visitor_properties", "event.consent",
	// "event.default_properties".
	Property string `json:"property" api:"required"`
	// Sampled events that carry this path with a non-empty value.
	SampleCount int64 `json:"sampleCount" api:"required"`
	// Distinct scalar values seen at this path in the sample, capped at 1000; an
	// approximation of the true distinct count.
	SampleDistinctCount int64 `json:"sampleDistinctCount" api:"required"`
	// `sampleCount` divided by `sampleSize`: the share of the event that carries it.
	SampleShare float64 `json:"sampleShare" api:"required"`
	// False when the path identifies a person (an email, phone, name, IP, or click
	// ID); its values are never returned.
	SupportsBreakdown bool `json:"supportsBreakdown" api:"required"`
	// Up to 10 most frequent values seen in at least two sampled events, or null when
	// `topValuesOmittedReason` says why values are withheld.
	TopValues []AnalyticsEventPropertyStatsResponseEntityTopValue `json:"topValues" api:"required"`
	// Why `topValues` is null: the path identifies a person, holds objects or arrays,
	// has more than 20 distinct values in the sample, or holds long free-text values.
	//
	// Any of "identifies-person", "not-scalar", "high-cardinality", "long-values".
	TopValuesOmittedReason string `json:"topValuesOmittedReason" api:"required"`
	// Every JSON type seen at this path in the sample; more than one means mixed
	// types.
	//
	// Any of "string", "number", "boolean", "array", "object", "null".
	Types []string `json:"types" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Path                   respjson.Field
		Property               respjson.Field
		SampleCount            respjson.Field
		SampleDistinctCount    respjson.Field
		SampleShare            respjson.Field
		SupportsBreakdown      respjson.Field
		TopValues              respjson.Field
		TopValuesOmittedReason respjson.Field
		Types                  respjson.Field
		ExtraFields            map[string]respjson.Field
		raw                    string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AnalyticsEventPropertyStatsResponseEntity) RawJSON() string { return r.JSON.raw }
func (r *AnalyticsEventPropertyStatsResponseEntity) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AnalyticsEventPropertyStatsResponseEntityTopValue struct {
	// Sampled events that carried this value.
	Count int64 `json:"count" api:"required"`
	// JSON type of the value.
	//
	// Any of "string", "number", "boolean".
	Type string `json:"type" api:"required"`
	// The value as text; `type` says whether it was a string, number, or boolean.
	Value string `json:"value" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Count       respjson.Field
		Type        respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AnalyticsEventPropertyStatsResponseEntityTopValue) RawJSON() string { return r.JSON.raw }
func (r *AnalyticsEventPropertyStatsResponseEntityTopValue) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AnalyticsPropertySuggestionsParams struct {
	// Optional exact event name to scope the suggestions.
	EventName param.Opt[string] `query:"eventName,omitzero" json:"-"`
	// Optional exact source identifier to scope the suggestions.
	SourceID param.Opt[string] `query:"sourceId,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [AnalyticsPropertySuggestionsParams]'s query parameters as
// `url.Values`.
func (r AnalyticsPropertySuggestionsParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type AnalyticsEventPropertyStatsParams struct {
	// Exact, case-sensitive event name to profile, as listed by
	// `GET /rest/v1/analytics/event-names`.
	EventName string `query:"eventName" api:"required" json:"-"`
	// First UTC day to read (YYYY-MM-DD). Pass with `to`; omit both for the last 30
	// days. The window spans at most 31 days.
	From param.Opt[time.Time] `query:"from,omitzero" format:"date" json:"-"`
	// Optional source identifier; only events collected by this source are read.
	SourceID param.Opt[string] `query:"sourceId,omitzero" json:"-"`
	// Last UTC day to read, inclusive (YYYY-MM-DD).
	To param.Opt[time.Time] `query:"to,omitzero" format:"date" json:"-"`
	paramObj
}

// URLQuery serializes [AnalyticsEventPropertyStatsParams]'s query parameters as
// `url.Values`.
func (r AnalyticsEventPropertyStatsParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
