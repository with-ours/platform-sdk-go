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

// QueryDispatchService contains methods and other services that help with
// interacting with the ours-privacy-platform API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewQueryDispatchService] method instead.
type QueryDispatchService struct {
	Options []option.RequestOption
}

// NewQueryDispatchService generates a new service that applies the given options
// to each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewQueryDispatchService(opts ...option.RequestOption) (r QueryDispatchService) {
	r = QueryDispatchService{}
	r.Options = opts
	return
}

// Return the Query Dispatches query version, date-range limits, and breakdown
// limits. Requires the API-key scope `report:view-dispatch`. Requires API-key
// scope or current OAuth user permission: report:view-dispatch
func (r *QueryDispatchService) Capabilities(ctx context.Context, opts ...option.RequestOption) (res *QueryDispatchCapabilitiesResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "rest/v1/query-dispatches/capabilities"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Count dispatches to destinations, grouped by up to two of destination,
// destination type, status, reason, event name, source, or identifier, optionally
// per hour or day. Use it for dispatch health over a window (filter
// `destinationIds`, group by `STATUS` and `REASON`), dispatches per event and day
// (filter `eventNames`, `timeGrain: DAY`), or identifier coverage per destination.
// To diagnose delivery problems, group by `STATUS` and `REASON` rather than
// filtering to `FAILED`, since `NOT_SENT` also covers destination settings to fix.
// JSON-encode `input` and `breakdown` in the query string. Returns counts only,
// never dispatch payloads or visitor identifiers. A destination or source ID this
// account does not own returns 404. Requires the API-key scope
// `report:view-dispatch`. Requires API-key scope or current OAuth user permission:
// report:view-dispatch
func (r *QueryDispatchService) Breakdown(ctx context.Context, query QueryDispatchBreakdownParams, opts ...option.RequestOption) (res *QueryDispatchBreakdownResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "rest/v1/query-dispatches/breakdown"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// List the values seen for one dispatch dimension in a date range, with dispatch
// counts, such as the failure reasons or event names to filter a breakdown by.
// Counts include test events; set `includeTestEvents` on the breakdown to match
// them. JSON-encode `input` in the query string. A destination ID this account
// does not own returns 404. Requires the API-key scope `report:view-dispatch`.
// Requires API-key scope or current OAuth user permission: report:view-dispatch
func (r *QueryDispatchService) FacetValues(ctx context.Context, query QueryDispatchFacetValuesParams, opts ...option.RequestOption) (res *QueryDispatchFacetValuesResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "rest/v1/query-dispatches/facet-values"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Suggest the payload field paths and value types sent to destinations, from a
// sample of recent dispatches, to check which mapped fields a destination
// receives. Returns paths and types only, never values. JSON-encode the optional
// `input` in the query string. A destination ID this account does not own
// returns 404. Requires the API-key scope `report:view-dispatch`. Requires API-key
// scope or current OAuth user permission: report:view-dispatch
func (r *QueryDispatchService) PropertySuggestions(ctx context.Context, query QueryDispatchPropertySuggestionsParams, opts ...option.RequestOption) (res *QueryDispatchPropertySuggestionsResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "rest/v1/query-dispatches/property-suggestions"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

type QueryDispatchCapabilitiesResponse struct {
	// Days covered when property suggestions omit from.
	DefaultDateRangeDays int64 `json:"defaultDateRangeDays" api:"required"`
	// Most dimensions in one breakdown.
	MaxBreakdownDimensions int64 `json:"maxBreakdownDimensions" api:"required"`
	// Most groups returned before the rest fold into otherDispatches.
	MaxBreakdownGroups int64 `json:"maxBreakdownGroups" api:"required"`
	// Longest from-to range, in days.
	MaxDateRangeDays int64 `json:"maxDateRangeDays" api:"required"`
	// Longest range, in days, for an HOUR time grain.
	MaxHourlyDateRangeDays int64 `json:"maxHourlyDateRangeDays" api:"required"`
	// Query format version to send as input.version.
	Version int64 `json:"version" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DefaultDateRangeDays   respjson.Field
		MaxBreakdownDimensions respjson.Field
		MaxBreakdownGroups     respjson.Field
		MaxDateRangeDays       respjson.Field
		MaxHourlyDateRangeDays respjson.Field
		Version                respjson.Field
		ExtraFields            map[string]respjson.Field
		raw                    string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r QueryDispatchCapabilitiesResponse) RawJSON() string { return r.JSON.raw }
func (r *QueryDispatchCapabilitiesResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type QueryDispatchBreakdownResponse struct {
	// Dispatches in groups past the limit. Zero when grouped by IDENTIFIER, since a
	// dispatch can count in several groups.
	OtherDispatches float64 `json:"otherDispatches" api:"required"`
	// Largest groups first, up to the group limit in capabilities.
	Rows []QueryDispatchBreakdownResponseRow `json:"rows" api:"required"`
	// All dispatches matching input.
	TotalDispatches float64 `json:"totalDispatches" api:"required"`
	// True when groups beyond the group limit were folded into otherDispatches.
	Truncated bool `json:"truncated" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		OtherDispatches respjson.Field
		Rows            respjson.Field
		TotalDispatches respjson.Field
		Truncated       respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r QueryDispatchBreakdownResponse) RawJSON() string { return r.JSON.raw }
func (r *QueryDispatchBreakdownResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type QueryDispatchBreakdownResponseRow struct {
	// Dispatches matching the keys other than IDENTIFIER: the denominator for
	// identifier coverage.
	BaseDispatches float64 `json:"baseDispatches" api:"required"`
	// Start of the time bucket; null without a time grain.
	Bucket time.Time `json:"bucket" api:"required" format:"date-time"`
	// Dispatches in this group. Under an IDENTIFIER key, those carrying it.
	Dispatches float64 `json:"dispatches" api:"required"`
	// Per-identifier counts when breakdown.identifiers was set.
	IdentifierCounts []QueryDispatchBreakdownResponseRowIdentifierCount `json:"identifierCounts" api:"required"`
	// One key per requested dimension, in request order.
	Keys []QueryDispatchBreakdownResponseRowKey `json:"keys" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		BaseDispatches   respjson.Field
		Bucket           respjson.Field
		Dispatches       respjson.Field
		IdentifierCounts respjson.Field
		Keys             respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r QueryDispatchBreakdownResponseRow) RawJSON() string { return r.JSON.raw }
func (r *QueryDispatchBreakdownResponseRow) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type QueryDispatchBreakdownResponseRowIdentifierCount struct {
	// Dispatches in the row to destination types that use the identifier: the
	// denominator for its coverage.
	ApplicableDispatches float64 `json:"applicableDispatches" api:"required"`
	// Dispatches in the row that carried the identifier.
	Count float64 `json:"count" api:"required"`
	// Identifier a destination can match on. CLICK_ID is the destination platform's
	// own click ID, such as ttclid or msclkid.
	//
	// Any of "EMAIL", "PHONE", "EXTERNAL_ID", "FBC", "FBP", "GCLID", "GBRAID",
	// "WBRAID", "CLICK_ID", "IP_ADDRESS", "USER_AGENT".
	Identifier string `json:"identifier" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ApplicableDispatches respjson.Field
		Count                respjson.Field
		Identifier           respjson.Field
		ExtraFields          map[string]respjson.Field
		raw                  string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r QueryDispatchBreakdownResponseRowIdentifierCount) RawJSON() string { return r.JSON.raw }
func (r *QueryDispatchBreakdownResponseRowIdentifierCount) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type QueryDispatchBreakdownResponseRowKey struct {
	// Dimension to group by. IDENTIFIER makes one group per identifier a dispatch
	// carried, so a dispatch counts once in each. SENT_AS is the event name the
	// destination received after renames; null for failed dispatches and for
	// destination types Ours does not read it from.
	//
	// Any of "DESTINATION", "DESTINATION_TYPE", "STATUS", "REASON", "EVENT_NAME",
	// "SOURCE", "IDENTIFIER", "SENT_AS".
	Dimension string `json:"dimension" api:"required"`
	// Display name for the value, such as the destination name, when one exists.
	Label string `json:"label" api:"required"`
	// Group value, such as a destination ID or event name; null when absent.
	Value string `json:"value" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Dimension   respjson.Field
		Label       respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r QueryDispatchBreakdownResponseRowKey) RawJSON() string { return r.JSON.raw }
func (r *QueryDispatchBreakdownResponseRowKey) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type QueryDispatchFacetValuesResponse struct {
	// Start of the counted range.
	From time.Time `json:"from" api:"required" format:"date-time"`
	// Exclusive end of the counted range.
	To time.Time `json:"to" api:"required" format:"date-time"`
	// Most frequent values first, up to 100.
	Values []QueryDispatchFacetValuesResponseValue `json:"values" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		From        respjson.Field
		To          respjson.Field
		Values      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r QueryDispatchFacetValuesResponse) RawJSON() string { return r.JSON.raw }
func (r *QueryDispatchFacetValuesResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type QueryDispatchFacetValuesResponseValue struct {
	// Dispatches with this value in the range, test events included.
	Count float64 `json:"count" api:"required"`
	// Display name for the value, when one exists.
	Label string `json:"label" api:"required"`
	// Value to use in a breakdown filter.
	Value string `json:"value" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Count       respjson.Field
		Label       respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r QueryDispatchFacetValuesResponseValue) RawJSON() string { return r.JSON.raw }
func (r *QueryDispatchFacetValuesResponseValue) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type QueryDispatchPropertySuggestionsResponse struct {
	// Payload field paths and types seen in a sample of recent dispatches; no values.
	Entities []QueryDispatchPropertySuggestionsResponseEntity `json:"entities" api:"required"`
	// Start of the sampled range.
	From time.Time `json:"from" api:"required" format:"date-time"`
	// True when the paths come from a sample, so rare paths may be missing.
	Sampled bool `json:"sampled" api:"required"`
	// Exclusive end of the sampled range.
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
func (r QueryDispatchPropertySuggestionsResponse) RawJSON() string { return r.JSON.raw }
func (r *QueryDispatchPropertySuggestionsResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type QueryDispatchPropertySuggestionsResponseEntity struct {
	// Payload path segments, outermost first. A `0` segment is the first array item.
	Path []string `json:"path" api:"required"`
	// Always `dispatch.payload`: the payload sent to the destination.
	Property string `json:"property" api:"required"`
	// False when the path identifies a person, such as an email field.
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
func (r QueryDispatchPropertySuggestionsResponseEntity) RawJSON() string { return r.JSON.raw }
func (r *QueryDispatchPropertySuggestionsResponseEntity) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type QueryDispatchBreakdownParams struct {
	// How to group the counts. JSON-encode breakdown in the REST query string.
	Breakdown string `query:"breakdown" api:"required" json:"-"`
	// Which dispatches to count. JSON-encode input in the REST query string.
	Input string `query:"input" api:"required" json:"-"`
	paramObj
}

// URLQuery serializes [QueryDispatchBreakdownParams]'s query parameters as
// `url.Values`.
func (r QueryDispatchBreakdownParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type QueryDispatchFacetValuesParams struct {
	// Which values to list. JSON-encode input in the REST query string.
	Input string `query:"input" api:"required" json:"-"`
	paramObj
}

// URLQuery serializes [QueryDispatchFacetValuesParams]'s query parameters as
// `url.Values`.
func (r QueryDispatchFacetValuesParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type QueryDispatchPropertySuggestionsParams struct {
	// Which dispatches to sample. JSON-encode input in the REST query string.
	Input param.Opt[string] `query:"input,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [QueryDispatchPropertySuggestionsParams]'s query parameters
// as `url.Values`.
func (r QueryDispatchPropertySuggestionsParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
