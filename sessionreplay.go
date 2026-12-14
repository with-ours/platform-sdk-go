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

// SessionReplayService contains methods and other services that help with
// interacting with the ours-privacy-platform API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewSessionReplayService] method instead.
type SessionReplayService struct {
	Options []option.RequestOption
}

// NewSessionReplayService generates a new service that applies the given options
// to each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewSessionReplayService(opts ...option.RequestOption) (r SessionReplayService) {
	r = SessionReplayService{}
	r.Options = opts
	return
}

// List recorded sessions for a date range. Filter by event, page, visitor, UTM
// fields, or an explicit JSON-encoded session ID list. Use `pagination.nextCursor`
// to retrieve the next page. Requires API-key scope or current OAuth user
// permission: web-analytics:view
func (r *SessionReplayService) List(ctx context.Context, query SessionReplayListParams, opts ...option.RequestOption) (res *SessionReplayListResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "rest/v1/session-replays"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Return the total number of replay-bearing sessions and a daily timeseries for
// the requested date range. Requires API-key scope or current OAuth user
// permission: web-analytics:view
func (r *SessionReplayService) Overview(ctx context.Context, query SessionReplayOverviewParams, opts ...option.RequestOption) (res *SessionReplayOverviewResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "rest/v1/session-replays/overview"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

type SessionReplayListResponse struct {
	// Recorded sessions, newest first.
	Items      []SessionReplayListResponseItem     `json:"items" api:"required"`
	Pagination SessionReplayListResponsePagination `json:"pagination" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Items       respjson.Field
		Pagination  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SessionReplayListResponse) RawJSON() string { return r.JSON.raw }
func (r *SessionReplayListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SessionReplayListResponseItem struct {
	Date       string `json:"date" api:"required"`
	Duration   int64  `json:"duration" api:"required"`
	EventCount int64  `json:"eventCount" api:"required"`
	PageCount  int64  `json:"pageCount" api:"required"`
	SessionID  string `json:"sessionId" api:"required"`
	StartTime  string `json:"startTime" api:"required"`
	VisitorID  string `json:"visitorId" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Date        respjson.Field
		Duration    respjson.Field
		EventCount  respjson.Field
		PageCount   respjson.Field
		SessionID   respjson.Field
		StartTime   respjson.Field
		VisitorID   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SessionReplayListResponseItem) RawJSON() string { return r.JSON.raw }
func (r *SessionReplayListResponseItem) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SessionReplayListResponsePagination struct {
	HasMore    bool   `json:"hasMore" api:"required"`
	NextCursor string `json:"nextCursor" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		HasMore     respjson.Field
		NextCursor  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SessionReplayListResponsePagination) RawJSON() string { return r.JSON.raw }
func (r *SessionReplayListResponsePagination) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SessionReplayOverviewResponse struct {
	// Recorded sessions per day. Days with no recordings are omitted.
	Timeseries []SessionReplayOverviewResponseTimesery `json:"timeseries" api:"required"`
	// Distinct recorded sessions in the window, summed across days.
	TotalReplays int64 `json:"totalReplays" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Timeseries   respjson.Field
		TotalReplays respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SessionReplayOverviewResponse) RawJSON() string { return r.JSON.raw }
func (r *SessionReplayOverviewResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SessionReplayOverviewResponseTimesery struct {
	Date  string `json:"date" api:"required"`
	Value int64  `json:"value" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Date        respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SessionReplayOverviewResponseTimesery) RawJSON() string { return r.JSON.raw }
func (r *SessionReplayOverviewResponseTimesery) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SessionReplayListParams struct {
	// Inclusive lower bound of the replay window as a UTC calendar day in `YYYY-MM-DD`
	// format. The window must be 60 days or fewer.
	From time.Time `query:"from" api:"required" format:"date" json:"-"`
	// Inclusive upper bound of the replay window as a UTC calendar day in `YYYY-MM-DD`
	// format. The window must be 60 days or fewer.
	To time.Time `query:"to" api:"required" format:"date" json:"-"`
	// Opaque pagination cursor from pagination.nextCursor in the previous response. Do
	// not decode or modify it. Malformed cursors return 400 Bad Request.
	Cursor param.Opt[string] `query:"cursor,omitzero" json:"-"`
	// Keep sessions in which this event fired, such as `form_submit`.
	EventName param.Opt[string] `query:"eventName,omitzero" json:"-"`
	// JSON-encoded versioned analytics filter in an HTTP query string, or an object in
	// MCP. Uses the shared analytics catalog property IDs and operators, including
	// event, session, and custom properties.
	Filter param.Opt[string] `query:"filter,omitzero" json:"-"`
	// Maximum sessions to return, from 1 to 100. Defaults to 25.
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// Keep sessions that viewed this page path, such as `/pricing`.
	Pathname param.Opt[string] `query:"pathname,omitzero" json:"-"`
	// Return only these sessions: a JSON-encoded array in an HTTP query string, or an
	// array in MCP. Maximum 100 session IDs. With this filter, `from` and `to` may be
	// up to 362 days apart instead of 60.
	SessionIDs param.Opt[string] `query:"sessionIds,omitzero" json:"-"`
	// Keep sessions whose UTM campaign matches this value exactly.
	UtmCampaign param.Opt[string] `query:"utmCampaign,omitzero" json:"-"`
	// Keep sessions whose UTM content matches this value exactly.
	UtmContent param.Opt[string] `query:"utmContent,omitzero" json:"-"`
	// Keep sessions whose UTM medium matches this value exactly.
	UtmMedium param.Opt[string] `query:"utmMedium,omitzero" json:"-"`
	// Keep sessions whose UTM name matches this value exactly.
	UtmName param.Opt[string] `query:"utmName,omitzero" json:"-"`
	// Keep sessions whose UTM source matches this value exactly.
	UtmSource param.Opt[string] `query:"utmSource,omitzero" json:"-"`
	// Keep sessions whose UTM term matches this value exactly.
	UtmTerm param.Opt[string] `query:"utmTerm,omitzero" json:"-"`
	// Keep only one visitor's sessions. Use a `visitorId` from a list row or profile.
	VisitorID param.Opt[string] `query:"visitorId,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [SessionReplayListParams]'s query parameters as
// `url.Values`.
func (r SessionReplayListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type SessionReplayOverviewParams struct {
	// Inclusive lower bound of the replay window as a UTC calendar day in `YYYY-MM-DD`
	// format. The window must be 60 days or fewer.
	From time.Time `query:"from" api:"required" format:"date" json:"-"`
	// Inclusive upper bound of the replay window as a UTC calendar day in `YYYY-MM-DD`
	// format. The window must be 60 days or fewer.
	To time.Time `query:"to" api:"required" format:"date" json:"-"`
	paramObj
}

// URLQuery serializes [SessionReplayOverviewParams]'s query parameters as
// `url.Values`.
func (r SessionReplayOverviewParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
