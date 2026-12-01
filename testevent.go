// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package oursprivacy

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"

	"github.com/with-ours/platform-sdk-go/v2/internal/apijson"
	"github.com/with-ours/platform-sdk-go/v2/internal/apiquery"
	"github.com/with-ours/platform-sdk-go/v2/internal/requestconfig"
	"github.com/with-ours/platform-sdk-go/v2/option"
	"github.com/with-ours/platform-sdk-go/v2/packages/pagination"
	"github.com/with-ours/platform-sdk-go/v2/packages/param"
	"github.com/with-ours/platform-sdk-go/v2/packages/respjson"
)

// TestEventService contains methods and other services that help with interacting
// with the ours-privacy-platform API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewTestEventService] method instead.
type TestEventService struct {
	Options []option.RequestOption
}

// NewTestEventService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewTestEventService(opts ...option.RequestOption) (r TestEventService) {
	r = TestEventService{}
	r.Options = opts
	return
}

// List browser, server, and synthetic events captured with debug mode during the
// last 48 hours, newest received first. Includes live-token and test-token events;
// `isTestEvent` indicates whether a test token was used. Returns full event
// properties. Pass an entity id unchanged to the detail or dispatch endpoint. Use
// `limit` (default 25, maximum 100) and `cursor` to page through results. Requires
// API-key scope or current OAuth user permission: report:list-events
func (r *TestEventService) List(ctx context.Context, query TestEventListParams, opts ...option.RequestOption) (res *pagination.Cursor[TestEventListResponse], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "rest/v1/test-events"
	cfg, err := requestconfig.NewRequestConfig(ctx, http.MethodGet, path, query, &res, opts...)
	if err != nil {
		return nil, err
	}
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

// List browser, server, and synthetic events captured with debug mode during the
// last 48 hours, newest received first. Includes live-token and test-token events;
// `isTestEvent` indicates whether a test token was used. Returns full event
// properties. Pass an entity id unchanged to the detail or dispatch endpoint. Use
// `limit` (default 25, maximum 100) and `cursor` to page through results. Requires
// API-key scope or current OAuth user permission: report:list-events
func (r *TestEventService) ListAutoPaging(ctx context.Context, query TestEventListParams, opts ...option.RequestOption) *pagination.CursorAutoPager[TestEventListResponse] {
	return pagination.NewCursorAutoPager(r.List(ctx, query, opts...))
}

// Send a test event through the same processing your production events go through,
// using the source’s live token with debug capture enabled. This can deliver real
// data to configured destinations. The response acknowledges acceptance for
// processing; it does not contain processing results. The event is captured in
// Recent Events. Use the returned `id` with
// `GET /rest/v1/test-events/{id}/dispatches` to retrieve recorded dispatches.
// Supply `visitorId` and `distinctId` to choose the identity yourself; otherwise
// they are generated and returned. Requires API-key scope or current OAuth user
// permission: test-event:create
func (r *TestEventService) New(ctx context.Context, body TestEventNewParams, opts ...option.RequestOption) (res *TestEventNewResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "rest/v1/test-events"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Retrieve one browser, server, or synthetic event captured in debug mode within
// the last 48 hours. Use an id returned by the create or list endpoint. Events
// that have not arrived, expired events, and events outside your account
// return 404. Requires API-key scope or current OAuth user permission:
// report:view-event
func (r *TestEventService) Get(ctx context.Context, id string, opts ...option.RequestOption) (res *TestEventGetResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/test-events/%s", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Retrieve dispatches recorded for a debug-captured browser, server, or synthetic
// event. Use an id returned by the create or list endpoint. The entities array
// contains mapped payloads and recorded success or failure details. It is empty
// until dispatch records arrive, and may remain empty when no dispatch occurs.
// Results can grow as processing continues; this endpoint does not predict
// destinations or signal completion. Requires the report:view-dispatch scope.
// Requires API-key scope or current OAuth user permission: report:view-dispatch
func (r *TestEventService) Dispatches(ctx context.Context, id string, opts ...option.RequestOption) (res *TestEventDispatchesResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/test-events/%s/dispatches", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

type TestEventListResponse struct {
	ID         string `json:"id" api:"required"`
	DistinctID string `json:"distinctId" api:"required"`
	EventName  string `json:"eventName" api:"required"`
	// Whether the event used a test token. Debug-captured live-token events have false
	// here.
	IsTestEvent       bool                                                 `json:"isTestEvent" api:"required"`
	Time              string                                               `json:"time" api:"required"`
	VisitorID         string                                               `json:"visitorId" api:"required"`
	DefaultProperties map[string]TestEventListResponseDefaultPropertyUnion `json:"defaultProperties" api:"nullable"`
	EventProperties   map[string]TestEventListResponseEventPropertyUnion   `json:"eventProperties" api:"nullable"`
	RawData           string                                               `json:"rawData" api:"nullable"`
	RequestContext    map[string]TestEventListResponseRequestContextUnion  `json:"requestContext" api:"nullable"`
	SourceID          string                                               `json:"sourceId" api:"nullable"`
	SourceName        string                                               `json:"sourceName" api:"nullable"`
	SourceType        string                                               `json:"sourceType" api:"nullable"`
	UserProperties    map[string]TestEventListResponseUserPropertyUnion    `json:"userProperties" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                respjson.Field
		DistinctID        respjson.Field
		EventName         respjson.Field
		IsTestEvent       respjson.Field
		Time              respjson.Field
		VisitorID         respjson.Field
		DefaultProperties respjson.Field
		EventProperties   respjson.Field
		RawData           respjson.Field
		RequestContext    respjson.Field
		SourceID          respjson.Field
		SourceName        respjson.Field
		SourceType        respjson.Field
		UserProperties    respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TestEventListResponse) RawJSON() string { return r.JSON.raw }
func (r *TestEventListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TestEventListResponseDefaultPropertyUnion contains all possible properties and
// values from [string], [float64], [bool], [[]any], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfTestEventListResponseDefaultPropertyMapItem]
type TestEventListResponseDefaultPropertyUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfTestEventListResponseDefaultPropertyMapItem any `json:",inline"`
	JSON                                          struct {
		OfString                                      respjson.Field
		OfFloat                                       respjson.Field
		OfBool                                        respjson.Field
		OfAnyArray                                    respjson.Field
		OfTestEventListResponseDefaultPropertyMapItem respjson.Field
		raw                                           string
	} `json:"-"`
}

func (u TestEventListResponseDefaultPropertyUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TestEventListResponseDefaultPropertyUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TestEventListResponseDefaultPropertyUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TestEventListResponseDefaultPropertyUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TestEventListResponseDefaultPropertyUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TestEventListResponseDefaultPropertyUnion) RawJSON() string { return u.JSON.raw }

func (r *TestEventListResponseDefaultPropertyUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TestEventListResponseEventPropertyUnion contains all possible properties and
// values from [string], [float64], [bool], [[]any], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfTestEventListResponseEventPropertyMapItem]
type TestEventListResponseEventPropertyUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfTestEventListResponseEventPropertyMapItem any `json:",inline"`
	JSON                                        struct {
		OfString                                    respjson.Field
		OfFloat                                     respjson.Field
		OfBool                                      respjson.Field
		OfAnyArray                                  respjson.Field
		OfTestEventListResponseEventPropertyMapItem respjson.Field
		raw                                         string
	} `json:"-"`
}

func (u TestEventListResponseEventPropertyUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TestEventListResponseEventPropertyUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TestEventListResponseEventPropertyUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TestEventListResponseEventPropertyUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TestEventListResponseEventPropertyUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TestEventListResponseEventPropertyUnion) RawJSON() string { return u.JSON.raw }

func (r *TestEventListResponseEventPropertyUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TestEventListResponseRequestContextUnion contains all possible properties and
// values from [string], [float64], [bool], [[]any], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfTestEventListResponseRequestContextMapItem]
type TestEventListResponseRequestContextUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfTestEventListResponseRequestContextMapItem any `json:",inline"`
	JSON                                         struct {
		OfString                                     respjson.Field
		OfFloat                                      respjson.Field
		OfBool                                       respjson.Field
		OfAnyArray                                   respjson.Field
		OfTestEventListResponseRequestContextMapItem respjson.Field
		raw                                          string
	} `json:"-"`
}

func (u TestEventListResponseRequestContextUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TestEventListResponseRequestContextUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TestEventListResponseRequestContextUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TestEventListResponseRequestContextUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TestEventListResponseRequestContextUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TestEventListResponseRequestContextUnion) RawJSON() string { return u.JSON.raw }

func (r *TestEventListResponseRequestContextUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TestEventListResponseUserPropertyUnion contains all possible properties and
// values from [string], [float64], [bool], [[]any], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfTestEventListResponseUserPropertyMapItem]
type TestEventListResponseUserPropertyUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfTestEventListResponseUserPropertyMapItem any `json:",inline"`
	JSON                                       struct {
		OfString                                   respjson.Field
		OfFloat                                    respjson.Field
		OfBool                                     respjson.Field
		OfAnyArray                                 respjson.Field
		OfTestEventListResponseUserPropertyMapItem respjson.Field
		raw                                        string
	} `json:"-"`
}

func (u TestEventListResponseUserPropertyUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TestEventListResponseUserPropertyUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TestEventListResponseUserPropertyUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TestEventListResponseUserPropertyUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TestEventListResponseUserPropertyUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TestEventListResponseUserPropertyUnion) RawJSON() string { return u.JSON.raw }

func (r *TestEventListResponseUserPropertyUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TestEventNewResponse struct {
	// Identifier to pass to the event detail or dispatch endpoint.
	ID string `json:"id" api:"required"`
	// When the event was accepted for processing, as an ISO 8601 timestamp.
	AcceptedAt string `json:"acceptedAt" api:"required"`
	DistinctID string `json:"distinctId" api:"required"`
	EventName  string `json:"eventName" api:"required"`
	SourceID   string `json:"sourceId" api:"required"`
	VisitorID  string `json:"visitorId" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		AcceptedAt  respjson.Field
		DistinctID  respjson.Field
		EventName   respjson.Field
		SourceID    respjson.Field
		VisitorID   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TestEventNewResponse) RawJSON() string { return r.JSON.raw }
func (r *TestEventNewResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TestEventGetResponse struct {
	ID         string `json:"id" api:"required"`
	DistinctID string `json:"distinctId" api:"required"`
	EventName  string `json:"eventName" api:"required"`
	// Whether the event used a test token. Debug-captured live-token events have false
	// here.
	IsTestEvent       bool                                                `json:"isTestEvent" api:"required"`
	Time              string                                              `json:"time" api:"required"`
	VisitorID         string                                              `json:"visitorId" api:"required"`
	DefaultProperties map[string]TestEventGetResponseDefaultPropertyUnion `json:"defaultProperties" api:"nullable"`
	EventProperties   map[string]TestEventGetResponseEventPropertyUnion   `json:"eventProperties" api:"nullable"`
	RawData           string                                              `json:"rawData" api:"nullable"`
	RequestContext    map[string]TestEventGetResponseRequestContextUnion  `json:"requestContext" api:"nullable"`
	SourceID          string                                              `json:"sourceId" api:"nullable"`
	SourceName        string                                              `json:"sourceName" api:"nullable"`
	SourceType        string                                              `json:"sourceType" api:"nullable"`
	UserProperties    map[string]TestEventGetResponseUserPropertyUnion    `json:"userProperties" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                respjson.Field
		DistinctID        respjson.Field
		EventName         respjson.Field
		IsTestEvent       respjson.Field
		Time              respjson.Field
		VisitorID         respjson.Field
		DefaultProperties respjson.Field
		EventProperties   respjson.Field
		RawData           respjson.Field
		RequestContext    respjson.Field
		SourceID          respjson.Field
		SourceName        respjson.Field
		SourceType        respjson.Field
		UserProperties    respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TestEventGetResponse) RawJSON() string { return r.JSON.raw }
func (r *TestEventGetResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TestEventGetResponseDefaultPropertyUnion contains all possible properties and
// values from [string], [float64], [bool], [[]any], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfTestEventGetResponseDefaultPropertyMapItem]
type TestEventGetResponseDefaultPropertyUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfTestEventGetResponseDefaultPropertyMapItem any `json:",inline"`
	JSON                                         struct {
		OfString                                     respjson.Field
		OfFloat                                      respjson.Field
		OfBool                                       respjson.Field
		OfAnyArray                                   respjson.Field
		OfTestEventGetResponseDefaultPropertyMapItem respjson.Field
		raw                                          string
	} `json:"-"`
}

func (u TestEventGetResponseDefaultPropertyUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TestEventGetResponseDefaultPropertyUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TestEventGetResponseDefaultPropertyUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TestEventGetResponseDefaultPropertyUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TestEventGetResponseDefaultPropertyUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TestEventGetResponseDefaultPropertyUnion) RawJSON() string { return u.JSON.raw }

func (r *TestEventGetResponseDefaultPropertyUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TestEventGetResponseEventPropertyUnion contains all possible properties and
// values from [string], [float64], [bool], [[]any], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfTestEventGetResponseEventPropertyMapItem]
type TestEventGetResponseEventPropertyUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfTestEventGetResponseEventPropertyMapItem any `json:",inline"`
	JSON                                       struct {
		OfString                                   respjson.Field
		OfFloat                                    respjson.Field
		OfBool                                     respjson.Field
		OfAnyArray                                 respjson.Field
		OfTestEventGetResponseEventPropertyMapItem respjson.Field
		raw                                        string
	} `json:"-"`
}

func (u TestEventGetResponseEventPropertyUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TestEventGetResponseEventPropertyUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TestEventGetResponseEventPropertyUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TestEventGetResponseEventPropertyUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TestEventGetResponseEventPropertyUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TestEventGetResponseEventPropertyUnion) RawJSON() string { return u.JSON.raw }

func (r *TestEventGetResponseEventPropertyUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TestEventGetResponseRequestContextUnion contains all possible properties and
// values from [string], [float64], [bool], [[]any], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfTestEventGetResponseRequestContextMapItem]
type TestEventGetResponseRequestContextUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfTestEventGetResponseRequestContextMapItem any `json:",inline"`
	JSON                                        struct {
		OfString                                    respjson.Field
		OfFloat                                     respjson.Field
		OfBool                                      respjson.Field
		OfAnyArray                                  respjson.Field
		OfTestEventGetResponseRequestContextMapItem respjson.Field
		raw                                         string
	} `json:"-"`
}

func (u TestEventGetResponseRequestContextUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TestEventGetResponseRequestContextUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TestEventGetResponseRequestContextUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TestEventGetResponseRequestContextUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TestEventGetResponseRequestContextUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TestEventGetResponseRequestContextUnion) RawJSON() string { return u.JSON.raw }

func (r *TestEventGetResponseRequestContextUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TestEventGetResponseUserPropertyUnion contains all possible properties and
// values from [string], [float64], [bool], [[]any], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfTestEventGetResponseUserPropertyMapItem]
type TestEventGetResponseUserPropertyUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfTestEventGetResponseUserPropertyMapItem any `json:",inline"`
	JSON                                      struct {
		OfString                                  respjson.Field
		OfFloat                                   respjson.Field
		OfBool                                    respjson.Field
		OfAnyArray                                respjson.Field
		OfTestEventGetResponseUserPropertyMapItem respjson.Field
		raw                                       string
	} `json:"-"`
}

func (u TestEventGetResponseUserPropertyUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TestEventGetResponseUserPropertyUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TestEventGetResponseUserPropertyUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TestEventGetResponseUserPropertyUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TestEventGetResponseUserPropertyUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TestEventGetResponseUserPropertyUnion) RawJSON() string { return u.JSON.raw }

func (r *TestEventGetResponseUserPropertyUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TestEventDispatchesResponse struct {
	ID string `json:"id" api:"required"`
	// Dispatches recorded so far. Empty until dispatches arrive; no predicted
	// destinations or completion signal. Events created through this API can be
	// delivered to live destinations.
	Entities []TestEventDispatchesResponseEntity `json:"entities" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Entities    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TestEventDispatchesResponse) RawJSON() string { return r.JSON.raw }
func (r *TestEventDispatchesResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TestEventDispatchesResponseEntity struct {
	DestinationID    string `json:"destinationId" api:"required"`
	AllowedEventID   string `json:"allowedEventId" api:"nullable"`
	AllowedEventName string `json:"allowedEventName" api:"nullable"`
	DestinationName  string `json:"destinationName" api:"nullable"`
	DestinationType  string `json:"destinationType" api:"nullable"`
	// When the send was attempted, as an ISO 8601 timestamp.
	DispatchedAt string `json:"dispatchedAt" api:"nullable"`
	// When the destination accepted the send, as an ISO 8601 timestamp.
	DispatchedSuccessAt string `json:"dispatchedSuccessAt" api:"nullable"`
	// Failure detail when `success` is false.
	Message string `json:"message" api:"nullable"`
	// The mapped payload recorded for this dispatch.
	Payload map[string]TestEventDispatchesResponseEntityPayloadUnion `json:"payload" api:"nullable"`
	// Whether this send succeeded. Null while the attempt is still in flight.
	Success bool `json:"success" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DestinationID       respjson.Field
		AllowedEventID      respjson.Field
		AllowedEventName    respjson.Field
		DestinationName     respjson.Field
		DestinationType     respjson.Field
		DispatchedAt        respjson.Field
		DispatchedSuccessAt respjson.Field
		Message             respjson.Field
		Payload             respjson.Field
		Success             respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TestEventDispatchesResponseEntity) RawJSON() string { return r.JSON.raw }
func (r *TestEventDispatchesResponseEntity) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TestEventDispatchesResponseEntityPayloadUnion contains all possible properties
// and values from [string], [float64], [bool], [[]any], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfTestEventDispatchesResponseEntityPayloadMapItem]
type TestEventDispatchesResponseEntityPayloadUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfTestEventDispatchesResponseEntityPayloadMapItem any `json:",inline"`
	JSON                                              struct {
		OfString                                          respjson.Field
		OfFloat                                           respjson.Field
		OfBool                                            respjson.Field
		OfAnyArray                                        respjson.Field
		OfTestEventDispatchesResponseEntityPayloadMapItem respjson.Field
		raw                                               string
	} `json:"-"`
}

func (u TestEventDispatchesResponseEntityPayloadUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TestEventDispatchesResponseEntityPayloadUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TestEventDispatchesResponseEntityPayloadUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TestEventDispatchesResponseEntityPayloadUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TestEventDispatchesResponseEntityPayloadUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TestEventDispatchesResponseEntityPayloadUnion) RawJSON() string { return u.JSON.raw }

func (r *TestEventDispatchesResponseEntityPayloadUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TestEventListParams struct {
	// Maximum number of items to return. Defaults to 25; values below 1 are clamped to
	// 1 and values above 100 are clamped to 100.
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// Opaque pagination cursor from pagination.nextCursor in the previous response. Do
	// not decode or modify it. Malformed cursors return 400 Bad Request.
	Cursor param.Opt[string] `query:"cursor,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [TestEventListParams]'s query parameters as `url.Values`.
func (r TestEventListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type TestEventNewParams struct {
	// Name of the event to send, matching an event name configured on this account.
	EventName string `json:"eventName" api:"required"`
	// Event identity for this specific event. Generated when omitted. Letters,
	// numbers, hyphens, and underscores only.
	DistinctID param.Opt[string] `json:"distinctId,omitzero"`
	// Source to attribute the event to. Defaults to the account's first enabled source
	// that accepts events over the API.
	SourceID param.Opt[string] `json:"sourceId,omitzero" format:"uuid"`
	// Visitor identity to send the event as. Generated when omitted. Letters, numbers,
	// hyphens, and underscores only.
	VisitorID param.Opt[string] `json:"visitorId,omitzero"`
	// Known context properties used by ingest and destination mappings. Use
	// current_url for the page URL. Unknown properties are ignored.
	DefaultProperties TestEventNewParamsDefaultProperties `json:"defaultProperties,omitzero"`
	// Event-level properties available to destination mappings.
	EventProperties map[string]TestEventNewParamsEventPropertyUnion `json:"eventProperties,omitzero"`
	// Person-level properties available to destination mappings.
	UserProperties map[string]TestEventNewParamsUserPropertyUnion `json:"userProperties,omitzero"`
	paramObj
}

func (r TestEventNewParams) MarshalJSON() (data []byte, err error) {
	type shadow TestEventNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TestEventNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Known context properties used by ingest and destination mappings. Use
// current_url for the page URL. Unknown properties are ignored.
type TestEventNewParamsDefaultProperties struct {
	// The Everflow affiliate Click (Transaction) ID, captured from the
	// `_ef_transaction_id` URL parameter. Ex: ef_click_abc123
	EfTransactionID param.Opt[string] `json:"_ef_transaction_id,omitzero"`
	// The total time in milliseconds this tab has been visible since the page loaded
	ActiveDuration param.Opt[float64] `json:"activeDuration,omitzero"`
	// The ad id detected in the session. This is set by the web sdk automatically.
	AdID param.Opt[string] `json:"ad_id,omitzero"`
	// The platform ad id resolved by the Ours server for this event. Ex: 120212
	AdTouchAdID param.Opt[string] `json:"ad_touch_ad_id,omitzero"`
	// The platform ad set or ad group id resolved by the Ours server for this event.
	// Ex: 120211
	AdTouchAdsetID param.Opt[string] `json:"ad_touch_adset_id,omitzero"`
	// The platform campaign id resolved by the Ours server for this event. Ex: 120210
	AdTouchCampaignID param.Opt[string] `json:"ad_touch_campaign_id,omitzero"`
	// The ad platform resolved by the Ours server from the ad tag, ad ids, and click
	// ids on this event. Ex: meta, google
	AdTouchPlatform param.Opt[string] `json:"ad_touch_platform,omitzero"`
	// Which signal the Ours server used to resolve the ad touch: ours_ad, url_ids,
	// gad_campaignid, utm_id, or click_id.
	AdTouchSource param.Opt[string] `json:"ad_touch_source,omitzero"`
	// The AdRoll Click ID (adct) from the landing URL. Ex: adct123
	Adct param.Opt[string] `json:"adct,omitzero"`
	// The Admitad (Mitgo) affiliate Click ID. Ex: admitad_uid_abc123
	AdmitadUid param.Opt[string] `json:"admitad_uid,omitzero"`
	// The adset id detected in the session. This is set by the web sdk automatically.
	AdsetID param.Opt[string] `json:"adset_id,omitzero"`
	// The raw Affiliatly tracking cookie value (affiliatly_v3), set by the Affiliatly
	// script when a visitor lands from an affiliate link. Web-only. Ex:
	// id_hash=abc&id_user=123&aff_uid=45
	AffiliatlyV3 param.Opt[string] `json:"affiliatly_v3,omitzero"`
	// The AppLovin alart query parameter. Ex: alart123
	Alart param.Opt[string] `json:"alart,omitzero"`
	// The AppLovin aleid query parameter. Ex: aleid123
	Aleid param.Opt[string] `json:"aleid,omitzero"`
	// The AppLovin pixel cookie value (\_axwrt). Web-only.
	Axwrt param.Opt[string] `json:"axwrt,omitzero"`
	// The Basis DSP Click ID. Ex: basis_cid123
	BasisCid param.Opt[string] `json:"basis_cid,omitzero"`
	// The Beeswax (FreeWheel Buyer Cloud) auction ID, captured from the
	// `{{AUCTION_ID}}` macro on creative click URLs. Ex: bx-auc-abc123
	BeeswaxAuctionID param.Opt[string] `json:"beeswax_auction_id,omitzero"`
	// The language of the browser, lowercased. Ex: en-us
	BrowserLanguage param.Opt[string] `json:"browser_language,omitzero"`
	// The name of the browser. Ex: Chrome
	BrowserName param.Opt[string] `json:"browser_name,omitzero"`
	// The version of the browser. Ex: 114.0
	BrowserVersion param.Opt[string] `json:"browser_version,omitzero"`
	// The campaign id detected in the session. This is set by the web sdk
	// automatically.
	CampaignID param.Opt[string] `json:"campaign_id,omitzero"`
	// The Click ID. Ex: clickid123
	Clickid param.Opt[string] `json:"clickid,omitzero"`
	// The Generic Click ID. Ex: clid123
	Clid param.Opt[string] `json:"clid,omitzero"`
	// The architecture of the CPU. Ex: amd64
	CPUArchitecture param.Opt[string] `json:"cpu_architecture,omitzero"`
	// The full url (including query params) of the current page
	CurrentURL param.Opt[string] `json:"current_url,omitzero"`
	// The DoubleClick Click ID. Ex: dclid123
	Dclid param.Opt[string] `json:"dclid,omitzero"`
	// The model of the device. Ex: iPhone
	DeviceModel param.Opt[string] `json:"device_model,omitzero"`
	// The type of device the user is using. Ex: mobile
	DeviceType param.Opt[string] `json:"device_type,omitzero"`
	// The vendor of the device. Ex: Apple
	DeviceVendor param.Opt[string] `json:"device_vendor,omitzero"`
	// The time in milliseconds since the previous event on this page, or since the web
	// SDK loaded for the first event. Restarts when a hidden tab becomes visible
	// again.
	Duration param.Opt[float64] `json:"duration,omitzero"`
	// The browser's encoding. Ex: UTF-8
	Encoding param.Opt[string] `json:"encoding,omitzero"`
	// The name of the browser engine. Ex: Blink
	EngineName param.Opt[string] `json:"engine_name,omitzero"`
	// The version of the browser engine. Ex: 114.0
	EngineVersion param.Opt[string] `json:"engine_version,omitzero"`
	// The Pinterest Click ID. Ex: epik456
	Epik param.Opt[string] `json:"epik,omitzero"`
	// Facebook Click ID with prefix format for Conversions API tracking. Ex:
	// fb.1.1554763741205.AbCdEfGhIjKlMnOpQrStUvWxYz1234567890
	Fbc param.Opt[string] `json:"fbc,omitzero"`
	// Raw Facebook Click ID query parameter without prefix from ad clicks. Ex:
	// AbCdEfGhIjKlMnOpQrStUvWxYz1234567890
	Fbclid param.Opt[string] `json:"fbclid,omitzero"`
	// Facebook Browser ID parameter for identifying browsers and attributing events.
	// Ex: fb.1.1554763741205.1098115397
	Fbp param.Opt[string] `json:"fbp,omitzero"`
	// Deprecated
	Fv param.Opt[bool] `json:"fv,omitzero"`
	// The Google Ads campaign id that Google auto-tagging appends to ad clicks. Ex:
	// 21780011223
	GadCampaignid param.Opt[string] `json:"gad_campaignid,omitzero"`
	// The Google Ad Source. Ex: google
	GadSource param.Opt[string] `json:"gad_source,omitzero"`
	// The Google Braid ID. Ex: gbraid123
	Gbraid param.Opt[string] `json:"gbraid,omitzero"`
	// The Growth Channel tracking ID, captured from the `gc_ref_id` URL parameter.
	// Advertisers add `?gc_ref_id={TRACKING_ID}` to their Growth Channel landing URLs.
	// Sent as `ref_id` on Growth Channel postbacks. Ex: gc_ref_abc123
	GcRefID param.Opt[string] `json:"gc_ref_id,omitzero"`
	// The Google Click ID. Ex: gclid123
	Gclid param.Opt[string] `json:"gclid,omitzero"`
	// The Gravity attribution ID, captured from the `graid` URL parameter on the
	// landing page. Gravity resolves it to the campaign, publisher, and ad IDs
	// server-side. Ex: graid-abc123
	Graid param.Opt[string] `json:"graid,omitzero"`
	// The Gravity click ID, captured from the `grclid` URL parameter that Gravity
	// (trygravity.com) appends to ad click-through URLs on the landing page. Ex:
	// grclid-abc123
	Grclid param.Opt[string] `json:"grclid,omitzero"`
	// The host of the current page. Ex: example.com
	Host param.Opt[string] `json:"host,omitzero"`
	// Whether the user is in an iframe. Ex: true
	Iframe param.Opt[bool] `json:"iframe,omitzero"`
	// The Impact Click ID reference. Ex: im_ref123
	ImRef param.Opt[string] `json:"im_ref,omitzero"`
	// The IP address of the user. Ex: 127.0.0.1
	IP param.Opt[string] `json:"ip,omitzero"`
	// The Impact Click ID. Ex: irclickid123
	Irclickid param.Opt[string] `json:"irclickid,omitzero"`
	// Whether we have detected that the user is a bot. This is set automatically by
	// the Ours server primarily for events tracked through the web SDK.
	IsBot param.Opt[bool] `json:"is_bot,omitzero"`
	// The Katalys offer ID. The Web SDK stores the `offer_id` landing-page parameter
	// under this name only when the link also carries `publisher_id`. Ex: 1001
	KatalysOfferID param.Opt[string] `json:"katalys_offer_id,omitzero"`
	// The Katalys publisher (affiliate) ID, captured from the `publisher_id`
	// landing-page parameter on Katalys links. Sent to Katalys as `aff_id`. Ex: 2002
	KatalysPublisherID param.Opt[string] `json:"katalys_publisher_id,omitzero"`
	// The Katalys click (transaction) ID. The Web SDK stores the `transaction_id`
	// landing-page parameter under this name only when the link also carries
	// `publisher_id`, so another network's `transaction_id` is not captured. Ex:
	// ka_tx_abc123
	KatalysTransactionID param.Opt[string] `json:"katalys_transaction_id,omitzero"`
	// The LinkedIn Click ID. Ex: li_fat_id123
	LiFatID param.Opt[string] `json:"li_fat_id,omitzero"`
	// The Microsoft Click ID. Ex: msclkid123
	Msclkid param.Opt[string] `json:"msclkid,omitzero"`
	// The NextDoor Click ID. Ex: ndclid123
	Ndclid param.Opt[string] `json:"ndclid,omitzero"`
	// Deprecated
	NewS param.Opt[bool] `json:"new_s,omitzero"`
	// The Outbrain click ID, captured from the `ob_click_id` URL parameter (Outbrain
	// `{{ob_click_id}}` macro) on the landing page. Ex: ob_click_abc123
	ObClickID param.Opt[string] `json:"ob_click_id,omitzero"`
	// The OpenAI Ads privacy-preserving reference, captured from the `oppref` URL
	// parameter on landing pages (the OpenAI Pixel also stores it in a `__oppref`
	// cookie). Sent to OpenAI Ads on Conversions API events for attribution. Ex:
	// oppref_abc
	Oppref param.Opt[string] `json:"oppref,omitzero"`
	// The name of the operating system. Ex: Windows
	OsName param.Opt[string] `json:"os_name,omitzero"`
	// The version of the operating system. Ex: 10.0
	OsVersion param.Opt[string] `json:"os_version,omitzero"`
	// The Ours ad tag from the ours_ad query parameter, as platform.campaign.adset.ad.
	// Ex: meta.120210.120211.120212
	OursAd param.Opt[string] `json:"ours_ad,omitzero"`
	// A random set of numbers for the page load
	PageHash param.Opt[float64] `json:"page_hash,omitzero"`
	// The pathname of the current page. Ex: /home
	Pathname param.Opt[string] `json:"pathname,omitzero"`
	// The Quora Click ID. Ex: qclid123
	Qclid param.Opt[string] `json:"qclid,omitzero"`
	// The Reddit Click ID. Ex: rdt_cid123
	RdtCid param.Opt[string] `json:"rdt_cid,omitzero"`
	// The time an Ours server received the event, in ISO 8601 UTC
	ReceivedAt param.Opt[string] `json:"received_at,omitzero"`
	// The referrer URL of the current page
	Referrer param.Opt[string] `json:"referrer,omitzero"`
	// The referring domain of the current page
	ReferringDomain param.Opt[string] `json:"referring_domain,omitzero"`
	// The Renshu click ID. The Web SDK stores the `uid` landing-page parameter under
	// this name. Sent as `uid` on Renshu postbacks. Ex: rs_click_abc123
	RenshuUid param.Opt[string] `json:"renshu_uid,omitzero"`
	// The StackAdapt Tracking ID. Ex: sacid123
	Sacid param.Opt[string] `json:"sacid,omitzero"`
	// The Snapchat Click ID. Ex: sccid123
	Sccid param.Opt[string] `json:"sccid,omitzero"`
	// The height of the screen. Ex: 1080
	ScreenHeight param.Opt[float64] `json:"screen_height,omitzero"`
	// The width of the screen. Ex: 1920
	ScreenWidth param.Opt[float64] `json:"screen_width,omitzero"`
	// The number of sessions the user has had. Ex: 3
	SessionCount param.Opt[float64] `json:"sessionCount,omitzero"`
	// The session ID as assigned automatically by the web SDK. This is required for
	// session replay
	Sid param.Opt[string] `json:"sid,omitzero"`
	// The screen resolution as width x height in pixels. Ex: 1920x1080
	Sr param.Opt[string] `json:"sr,omitzero"`
	// The title of the current page
	Title param.Opt[string] `json:"title,omitzero"`
	// The TikTok Click ID. Ex: ttclid123
	Ttclid param.Opt[string] `json:"ttclid,omitzero"`
	// The Trade Desk impression ID, captured from a configured ttd_impression_id URL
	// parameter using the %%TTD_IMPRESSIONID%% creative macro. Sent as imp on
	// conversions.
	TtdImpressionID param.Opt[string] `json:"ttd_impression_id,omitzero"`
	// The Twitter Click ID. Ex: twclid123
	Twclid param.Opt[string] `json:"twclid,omitzero"`
	// The browser brands and full versions from User-Agent Client Hints, as
	// brand;version pairs separated by |.
	Uafvl param.Opt[string] `json:"uafvl,omitzero"`
	// The user agent of the browser
	UserAgent param.Opt[string] `json:"user_agent,omitzero"`
	// The UTM Campaign. The web SDK automatically captures this from the query params.
	UtmCampaign param.Opt[string] `json:"utm_campaign,omitzero"`
	// The UTM Content. The web SDK automatically captures this from the query params.
	UtmContent param.Opt[string] `json:"utm_content,omitzero"`
	// The UTM ID. The web SDK automatically captures this from the query params.
	UtmID param.Opt[string] `json:"utm_id,omitzero"`
	// The UTM Medium. The web SDK automatically captures this from the query params.
	UtmMedium param.Opt[string] `json:"utm_medium,omitzero"`
	// The UTM Name. The web SDK automatically captures this from the query params.
	UtmName param.Opt[string] `json:"utm_name,omitzero"`
	// The UTM Source. The web SDK automatically captures this from the query params.
	UtmSource param.Opt[string] `json:"utm_source,omitzero"`
	// The UTM Term. The web SDK automatically captures this from the query params.
	UtmTerm param.Opt[string] `json:"utm_term,omitzero"`
	// The SDK version (e.g., web SDK or ingest-sdk-\* via generated SDK headers)
	Version param.Opt[string] `json:"version,omitzero"`
	// The Viant (Adelphic) Click ID, captured from the `viant_click_id` URL parameter
	// (Viant `${ADELPHIC_CLICKID}` macro). Sent as `xid` on Viant postbacks. Ex:
	// viant_click_abc123
	ViantClickID param.Opt[string] `json:"viant_click_id,omitzero"`
	// The Viant (Adelphic) Impression ID, captured from the `viant_impression_id` URL
	// parameter (Viant `${ADELPHIC_IMPRESSIONID}` macro). Sent as `imp_id` on Viant
	// postbacks for post-view attribution. Ex: viant_imp_abc123
	ViantImpressionID param.Opt[string] `json:"viant_impression_id,omitzero"`
	// The WBRAID Identifier. The web SDK automatically captures this from the query
	// params.
	Wbraid param.Opt[string] `json:"wbraid,omitzero"`
	// Whether the user is in a webview. Ex: true
	Webview param.Opt[bool] `json:"webview,omitzero"`
	// The Yelp Click ID from the landing URL, sent unchanged and unhashed.
	Ylpcid param.Opt[string] `json:"ylpcid,omitzero"`
	paramObj
}

func (r TestEventNewParamsDefaultProperties) MarshalJSON() (data []byte, err error) {
	type shadow TestEventNewParamsDefaultProperties
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TestEventNewParamsDefaultProperties) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type TestEventNewParamsEventPropertyUnion struct {
	OfString   param.Opt[string]  `json:",omitzero,inline"`
	OfFloat    param.Opt[float64] `json:",omitzero,inline"`
	OfBool     param.Opt[bool]    `json:",omitzero,inline"`
	OfAnyArray []any              `json:",omitzero,inline"`
	OfAnyMap   map[string]any     `json:",omitzero,inline"`
	paramUnion
}

func (u TestEventNewParamsEventPropertyUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfString,
		u.OfFloat,
		u.OfBool,
		u.OfAnyArray,
		u.OfAnyMap)
}
func (u *TestEventNewParamsEventPropertyUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type TestEventNewParamsUserPropertyUnion struct {
	OfString   param.Opt[string]  `json:",omitzero,inline"`
	OfFloat    param.Opt[float64] `json:",omitzero,inline"`
	OfBool     param.Opt[bool]    `json:",omitzero,inline"`
	OfAnyArray []any              `json:",omitzero,inline"`
	OfAnyMap   map[string]any     `json:",omitzero,inline"`
	paramUnion
}

func (u TestEventNewParamsUserPropertyUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfString,
		u.OfFloat,
		u.OfBool,
		u.OfAnyArray,
		u.OfAnyMap)
}
func (u *TestEventNewParamsUserPropertyUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}
