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

// AudienceService contains methods and other services that help with interacting
// with the ours-privacy-platform API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewAudienceService] method instead.
type AudienceService struct {
	Options []option.RequestOption
}

// NewAudienceService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewAudienceService(opts ...option.RequestOption) (r AudienceService) {
	r = AudienceService{}
	r.Options = opts
	return
}

// List audiences, newest first, with their rules and sync destinations. Supports
// cursor pagination and a case-insensitive `search` on the name. Responses
// describe who an audience selects; they never contain the people in it. Requires
// API-key scope or current OAuth user permission: audienceBuilder:list
func (r *AudienceService) List(ctx context.Context, query AudienceListParams, opts ...option.RequestOption) (res *pagination.Cursor[AudienceListResponse], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "rest/v1/audiences"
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

// List audiences, newest first, with their rules and sync destinations. Supports
// cursor pagination and a case-insensitive `search` on the name. Responses
// describe who an audience selects; they never contain the people in it. Requires
// API-key scope or current OAuth user permission: audienceBuilder:list
func (r *AudienceService) ListAutoPaging(ctx context.Context, query AudienceListParams, opts ...option.RequestOption) *pagination.CursorAutoPager[AudienceListResponse] {
	return pagination.NewCursorAutoPager(r.List(ctx, query, opts...))
}

// Create an audience from visitor conditions, event conditions, or both.
// Membership is computed from your collected data whenever the audience is used.
// Creating one sends nothing to any platform; choose sync destinations afterwards
// with `PATCH /rest/v1/audiences/{id}`. Event names come from
// `GET /rest/v1/allowed-events`. Retrying creates a second audience. Requires
// API-key scope or current OAuth user permission: audienceBuilder:create
func (r *AudienceService) New(ctx context.Context, body AudienceNewParams, opts ...option.RequestOption) (res *AudienceNewResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "rest/v1/audiences"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Fetch one audience with its `visitorLogic`, `eventPerformedLogic`, and
// `syncDestinationIds`. Returns 404 when no audience matches the id. Requires
// API-key scope or current OAuth user permission: audienceBuilder:find
func (r *AudienceService) Get(ctx context.Context, id string, opts ...option.RequestOption) (res *AudienceGetResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/audiences/%s", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Update an audience name, rules, or sync destinations. `visitorLogic`,
// `eventPerformedLogic`, and `syncDestinationIds` are each replaced whole when
// sent. On an audience that already syncs, rule changes apply to its next daily
// sync.
//
// `syncDestinationIds` chooses which advertising and messaging platforms receive
// the identifiers of the people in this audience once a day. Adding a destination
// also needs the `audienceBuilder:sync` permission, and a person must first have
// accepted the data-sharing terms for this audience in the dashboard; the API
// cannot accept them. Send an empty list to stop syncing, which also clears that
// acceptance. Requires API-key scope or current OAuth user permission:
// audienceBuilder:update
func (r *AudienceService) Update(ctx context.Context, id string, body AudienceUpdateParams, opts ...option.RequestOption) (res *AudienceUpdateResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/audiences/%s", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, body, &res, opts...)
	return res, err
}

// Permanently delete an audience and stop its daily syncs. People already sent to
// a platform stay there until you remove them on that platform. To pause syncing
// instead, send an empty `syncDestinationIds` with
// `PATCH /rest/v1/audiences/{id}`. Requires API-key scope or current OAuth user
// permission: audienceBuilder:delete
func (r *AudienceService) Delete(ctx context.Context, id string, opts ...option.RequestOption) (res *AudienceDeleteResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/audiences/%s", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &res, opts...)
	return res, err
}

// Copy an audience and its rules. The copy gets a new neutral `exportName` and no
// sync destinations, so it sends nothing until you choose some. Requires API-key
// scope or current OAuth user permission: audienceBuilder:create,
// audienceBuilder:find
func (r *AudienceService) Duplicate(ctx context.Context, id string, opts ...option.RequestOption) (res *AudienceDuplicateResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/audiences/%s/duplicate", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

type AudienceListResponse struct {
	ID        string `json:"id" api:"required"`
	CreatedAt string `json:"createdAt" api:"required"`
	// Internal name. Never sent to a destination.
	Name string `json:"name" api:"required"`
	// Conditions on events the visitor performed. A node holds an
	// `eventPerformedCondition` or combines other nodes with `AND`, `OR`, or `NOT`.
	// Example, purchased at least twice in 30 days:
	// `{ "eventPerformedCondition": { "eventName": "purchase", "countOperator": "GreaterThanOrEqual", "count": 2, "inLastDays": 30 } }`.
	// At most 3 levels deep.
	EventPerformedLogic AudienceListResponseEventPerformedLogic `json:"eventPerformedLogic" api:"nullable"`
	// The only name ad platforms and CSV files see. Must be unique among your
	// audiences after formatting for destinations. Names are lowercased, spaces become
	// hyphens, and underscores are preserved. Sync requires Latin letters or digits.
	// The formatted name can be up to 255 characters. Avoid names that reveal who is
	// in the audience.
	ExportName string `json:"exportName" api:"nullable"`
	// Acceptance of the data-sharing terms in the dashboard. Null until a person
	// accepts them, and again after the last destination is removed.
	SyncAcknowledgement AudienceListResponseSyncAcknowledgement `json:"syncAcknowledgement" api:"nullable"`
	// Audience destinations that receive this audience once a day.
	SyncDestinationIDs []string `json:"syncDestinationIds" api:"nullable"`
	UpdatedAt          string   `json:"updatedAt" api:"nullable"`
	// Conditions on the visitor. A node holds a `condition` or combines other nodes
	// with `AND`, `OR`, or `NOT`. Example:
	// `{ "AND": [{ "condition": { "property": "$visitor.state", "operator": "Is", "value": "CA" } }, { "condition": { "property": "$visitor.email", "operator": "IsNotNull", "value": "" } }] }`.
	// `property` is a `$visitor.*` path; a custom visitor property is
	// `$visitor.custom_properties.<name>`. `IsIn` and `IsNotIn` take a comma-separated
	// `value`; `IsBetween` takes two dates separated by `|`. At most 4 levels deep.
	VisitorLogic AudienceListResponseVisitorLogic `json:"visitorLogic" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                  respjson.Field
		CreatedAt           respjson.Field
		Name                respjson.Field
		EventPerformedLogic respjson.Field
		ExportName          respjson.Field
		SyncAcknowledgement respjson.Field
		SyncDestinationIDs  respjson.Field
		UpdatedAt           respjson.Field
		VisitorLogic        respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AudienceListResponse) RawJSON() string { return r.JSON.raw }
func (r *AudienceListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Conditions on events the visitor performed. A node holds an
// `eventPerformedCondition` or combines other nodes with `AND`, `OR`, or `NOT`.
// Example, purchased at least twice in 30 days:
// `{ "eventPerformedCondition": { "eventName": "purchase", "countOperator": "GreaterThanOrEqual", "count": 2, "inLastDays": 30 } }`.
// At most 3 levels deep.
type AudienceListResponseEventPerformedLogic struct {
	// All child nodes must match.
	And                     []map[string]AudienceListResponseEventPerformedLogicAndUnion   `json:"AND" api:"nullable"`
	EventPerformedCondition AudienceListResponseEventPerformedLogicEventPerformedCondition `json:"eventPerformedCondition" api:"nullable"`
	// Negates a single child node.
	Not map[string]AudienceListResponseEventPerformedLogicNotUnion `json:"NOT" api:"nullable"`
	// Any child node must match.
	Or []map[string]AudienceListResponseEventPerformedLogicOrUnion `json:"OR" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		And                     respjson.Field
		EventPerformedCondition respjson.Field
		Not                     respjson.Field
		Or                      respjson.Field
		ExtraFields             map[string]respjson.Field
		raw                     string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AudienceListResponseEventPerformedLogic) RawJSON() string { return r.JSON.raw }
func (r *AudienceListResponseEventPerformedLogic) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// AudienceListResponseEventPerformedLogicAndUnion contains all possible properties
// and values from [string], [float64], [bool], [[]any], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfAudienceListResponseEventPerformedLogicAndMapItem]
type AudienceListResponseEventPerformedLogicAndUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfAudienceListResponseEventPerformedLogicAndMapItem any `json:",inline"`
	JSON                                                struct {
		OfString                                            respjson.Field
		OfFloat                                             respjson.Field
		OfBool                                              respjson.Field
		OfAnyArray                                          respjson.Field
		OfAudienceListResponseEventPerformedLogicAndMapItem respjson.Field
		raw                                                 string
	} `json:"-"`
}

func (u AudienceListResponseEventPerformedLogicAndUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceListResponseEventPerformedLogicAndUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceListResponseEventPerformedLogicAndUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceListResponseEventPerformedLogicAndUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceListResponseEventPerformedLogicAndUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u AudienceListResponseEventPerformedLogicAndUnion) RawJSON() string { return u.JSON.raw }

func (r *AudienceListResponseEventPerformedLogicAndUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AudienceListResponseEventPerformedLogicEventPerformedCondition struct {
	// Number of matching events to compare against.
	Count int64 `json:"count" api:"required"`
	// How the number of matching events is compared.
	//
	// Any of "Is", "IsNot", "GreaterThan", "GreaterThanOrEqual", "LessThan",
	// "LessThanOrEqual".
	CountOperator string `json:"countOperator" api:"required"`
	// Event name to count, as listed by `GET /rest/v1/allowed-events`.
	EventName string `json:"eventName" api:"required"`
	// Conditions an event must meet to be counted, in the same shape as `visitorLogic`
	// but with `$event.*` properties, such as `$event.event_properties.value`.
	Conditions AudienceListResponseEventPerformedLogicEventPerformedConditionConditions `json:"conditions" api:"nullable"`
	// Count only events from the last N days. Null or omitted counts all events.
	InLastDays int64 `json:"inLastDays" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Count         respjson.Field
		CountOperator respjson.Field
		EventName     respjson.Field
		Conditions    respjson.Field
		InLastDays    respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AudienceListResponseEventPerformedLogicEventPerformedCondition) RawJSON() string {
	return r.JSON.raw
}
func (r *AudienceListResponseEventPerformedLogicEventPerformedCondition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Conditions an event must meet to be counted, in the same shape as `visitorLogic`
// but with `$event.*` properties, such as `$event.event_properties.value`.
type AudienceListResponseEventPerformedLogicEventPerformedConditionConditions struct {
	// All child nodes must match. Each child is itself a logic node (leaf `condition`
	// or combinator).
	And       []map[string]AudienceListResponseEventPerformedLogicEventPerformedConditionConditionsAndUnion `json:"AND" api:"nullable"`
	Condition AudienceListResponseEventPerformedLogicEventPerformedConditionConditionsCondition             `json:"condition" api:"nullable"`
	// Negates a single child logic node.
	Not map[string]AudienceListResponseEventPerformedLogicEventPerformedConditionConditionsNotUnion `json:"NOT" api:"nullable"`
	// Any child node must match. Each child is itself a logic node (leaf `condition`
	// or combinator).
	Or []map[string]AudienceListResponseEventPerformedLogicEventPerformedConditionConditionsOrUnion `json:"OR" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		And         respjson.Field
		Condition   respjson.Field
		Not         respjson.Field
		Or          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AudienceListResponseEventPerformedLogicEventPerformedConditionConditions) RawJSON() string {
	return r.JSON.raw
}
func (r *AudienceListResponseEventPerformedLogicEventPerformedConditionConditions) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// AudienceListResponseEventPerformedLogicEventPerformedConditionConditionsAndUnion
// contains all possible properties and values from [string], [float64], [bool],
// [[]any], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfAudienceListResponseEventPerformedLogicEventPerformedConditionConditionsAndMapItem]
type AudienceListResponseEventPerformedLogicEventPerformedConditionConditionsAndUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfAudienceListResponseEventPerformedLogicEventPerformedConditionConditionsAndMapItem any `json:",inline"`
	JSON                                                                                 struct {
		OfString                                                                             respjson.Field
		OfFloat                                                                              respjson.Field
		OfBool                                                                               respjson.Field
		OfAnyArray                                                                           respjson.Field
		OfAudienceListResponseEventPerformedLogicEventPerformedConditionConditionsAndMapItem respjson.Field
		raw                                                                                  string
	} `json:"-"`
}

func (u AudienceListResponseEventPerformedLogicEventPerformedConditionConditionsAndUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceListResponseEventPerformedLogicEventPerformedConditionConditionsAndUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceListResponseEventPerformedLogicEventPerformedConditionConditionsAndUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceListResponseEventPerformedLogicEventPerformedConditionConditionsAndUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceListResponseEventPerformedLogicEventPerformedConditionConditionsAndUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u AudienceListResponseEventPerformedLogicEventPerformedConditionConditionsAndUnion) RawJSON() string {
	return u.JSON.raw
}

func (r *AudienceListResponseEventPerformedLogicEventPerformedConditionConditionsAndUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AudienceListResponseEventPerformedLogicEventPerformedConditionConditionsCondition struct {
	// Comparison verb in PascalCase. Equality/text: `Is`, `IsNot`, `Contains`,
	// `DoesNotContain`, `StartsWith`, `EndsWith`. Truthiness/nullability: `IsFalsy`,
	// `IsTruthy`, `IsNull`, `IsNotNull`, `IsUndefined`, `IsNotUndefined`, `IsTrue`,
	// `IsFalse`. Numeric: `IsGreaterThan`, `IsGreaterThanOrEqual`, `IsLessThan`,
	// `IsLessThanOrEqual`. Set membership: `IsIn`, `IsNotIn`, `IsFoundIn`,
	// `IsNotFoundIn`. Date: `IsBefore`, `IsAfter`, `IsBetween`, `IsOnOrBefore`,
	// `IsOnOrAfter`. Regex: `MatchesRegex`, `MatchesRegexIgnoreCase`,
	// `DoesNotMatchRegex`, `DoesNotMatchRegexIgnoreCase`.
	//
	// Any of "Is", "IsNot", "Contains", "DoesNotContain", "StartsWith", "EndsWith",
	// "IsFalsy", "IsTruthy", "IsNull", "IsNotNull", "IsUndefined", "IsNotUndefined",
	// "IsGreaterThan", "IsGreaterThanOrEqual", "IsLessThan", "IsLessThanOrEqual",
	// "IsIn", "IsNotIn", "IsFoundIn", "IsNotFoundIn", "IsTrue", "IsFalse", "IsBefore",
	// "IsAfter", "IsBetween", "IsOnOrBefore", "IsOnOrAfter", "MatchesRegex",
	// "MatchesRegexIgnoreCase", "DoesNotMatchRegex", "DoesNotMatchRegexIgnoreCase".
	Operator string `json:"operator" api:"required"`
	// Use a path starting with `$visitor.` for visitors or `$event.` for event
	// conditions. The leading `$` is required.
	Property string `json:"property" api:"required"`
	// String compared against the resolved property. Operators that take no value
	// (`IsFalsy`, `IsTruthy`, `IsNull`, `IsNotNull`, `IsUndefined`, `IsNotUndefined`,
	// `IsTrue`, `IsFalse`) ignore this field — send `""`.
	Value string `json:"value" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Operator    respjson.Field
		Property    respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AudienceListResponseEventPerformedLogicEventPerformedConditionConditionsCondition) RawJSON() string {
	return r.JSON.raw
}
func (r *AudienceListResponseEventPerformedLogicEventPerformedConditionConditionsCondition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// AudienceListResponseEventPerformedLogicEventPerformedConditionConditionsNotUnion
// contains all possible properties and values from [string], [float64], [bool],
// [[]any], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfAudienceListResponseEventPerformedLogicEventPerformedConditionConditionsNotMapItem]
type AudienceListResponseEventPerformedLogicEventPerformedConditionConditionsNotUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfAudienceListResponseEventPerformedLogicEventPerformedConditionConditionsNotMapItem any `json:",inline"`
	JSON                                                                                 struct {
		OfString                                                                             respjson.Field
		OfFloat                                                                              respjson.Field
		OfBool                                                                               respjson.Field
		OfAnyArray                                                                           respjson.Field
		OfAudienceListResponseEventPerformedLogicEventPerformedConditionConditionsNotMapItem respjson.Field
		raw                                                                                  string
	} `json:"-"`
}

func (u AudienceListResponseEventPerformedLogicEventPerformedConditionConditionsNotUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceListResponseEventPerformedLogicEventPerformedConditionConditionsNotUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceListResponseEventPerformedLogicEventPerformedConditionConditionsNotUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceListResponseEventPerformedLogicEventPerformedConditionConditionsNotUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceListResponseEventPerformedLogicEventPerformedConditionConditionsNotUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u AudienceListResponseEventPerformedLogicEventPerformedConditionConditionsNotUnion) RawJSON() string {
	return u.JSON.raw
}

func (r *AudienceListResponseEventPerformedLogicEventPerformedConditionConditionsNotUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// AudienceListResponseEventPerformedLogicEventPerformedConditionConditionsOrUnion
// contains all possible properties and values from [string], [float64], [bool],
// [[]any], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfAudienceListResponseEventPerformedLogicEventPerformedConditionConditionsOrMapItem]
type AudienceListResponseEventPerformedLogicEventPerformedConditionConditionsOrUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfAudienceListResponseEventPerformedLogicEventPerformedConditionConditionsOrMapItem any `json:",inline"`
	JSON                                                                                struct {
		OfString                                                                            respjson.Field
		OfFloat                                                                             respjson.Field
		OfBool                                                                              respjson.Field
		OfAnyArray                                                                          respjson.Field
		OfAudienceListResponseEventPerformedLogicEventPerformedConditionConditionsOrMapItem respjson.Field
		raw                                                                                 string
	} `json:"-"`
}

func (u AudienceListResponseEventPerformedLogicEventPerformedConditionConditionsOrUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceListResponseEventPerformedLogicEventPerformedConditionConditionsOrUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceListResponseEventPerformedLogicEventPerformedConditionConditionsOrUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceListResponseEventPerformedLogicEventPerformedConditionConditionsOrUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceListResponseEventPerformedLogicEventPerformedConditionConditionsOrUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u AudienceListResponseEventPerformedLogicEventPerformedConditionConditionsOrUnion) RawJSON() string {
	return u.JSON.raw
}

func (r *AudienceListResponseEventPerformedLogicEventPerformedConditionConditionsOrUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// AudienceListResponseEventPerformedLogicNotUnion contains all possible properties
// and values from [string], [float64], [bool], [[]any], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfAudienceListResponseEventPerformedLogicNotMapItem]
type AudienceListResponseEventPerformedLogicNotUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfAudienceListResponseEventPerformedLogicNotMapItem any `json:",inline"`
	JSON                                                struct {
		OfString                                            respjson.Field
		OfFloat                                             respjson.Field
		OfBool                                              respjson.Field
		OfAnyArray                                          respjson.Field
		OfAudienceListResponseEventPerformedLogicNotMapItem respjson.Field
		raw                                                 string
	} `json:"-"`
}

func (u AudienceListResponseEventPerformedLogicNotUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceListResponseEventPerformedLogicNotUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceListResponseEventPerformedLogicNotUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceListResponseEventPerformedLogicNotUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceListResponseEventPerformedLogicNotUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u AudienceListResponseEventPerformedLogicNotUnion) RawJSON() string { return u.JSON.raw }

func (r *AudienceListResponseEventPerformedLogicNotUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// AudienceListResponseEventPerformedLogicOrUnion contains all possible properties
// and values from [string], [float64], [bool], [[]any], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfAudienceListResponseEventPerformedLogicOrMapItem]
type AudienceListResponseEventPerformedLogicOrUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfAudienceListResponseEventPerformedLogicOrMapItem any `json:",inline"`
	JSON                                               struct {
		OfString                                           respjson.Field
		OfFloat                                            respjson.Field
		OfBool                                             respjson.Field
		OfAnyArray                                         respjson.Field
		OfAudienceListResponseEventPerformedLogicOrMapItem respjson.Field
		raw                                                string
	} `json:"-"`
}

func (u AudienceListResponseEventPerformedLogicOrUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceListResponseEventPerformedLogicOrUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceListResponseEventPerformedLogicOrUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceListResponseEventPerformedLogicOrUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceListResponseEventPerformedLogicOrUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u AudienceListResponseEventPerformedLogicOrUnion) RawJSON() string { return u.JSON.raw }

func (r *AudienceListResponseEventPerformedLogicOrUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Acceptance of the data-sharing terms in the dashboard. Null until a person
// accepts them, and again after the last destination is removed.
type AudienceListResponseSyncAcknowledgement struct {
	AcknowledgedAt string `json:"acknowledgedAt" api:"required"`
	// Version of the terms that was accepted.
	CopyVersion string `json:"copyVersion" api:"required"`
	// Destinations selected when the terms were accepted.
	DestinationIDs []string `json:"destinationIds" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AcknowledgedAt respjson.Field
		CopyVersion    respjson.Field
		DestinationIDs respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AudienceListResponseSyncAcknowledgement) RawJSON() string { return r.JSON.raw }
func (r *AudienceListResponseSyncAcknowledgement) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Conditions on the visitor. A node holds a `condition` or combines other nodes
// with `AND`, `OR`, or `NOT`. Example:
// `{ "AND": [{ "condition": { "property": "$visitor.state", "operator": "Is", "value": "CA" } }, { "condition": { "property": "$visitor.email", "operator": "IsNotNull", "value": "" } }] }`.
// `property` is a `$visitor.*` path; a custom visitor property is
// `$visitor.custom_properties.<name>`. `IsIn` and `IsNotIn` take a comma-separated
// `value`; `IsBetween` takes two dates separated by `|`. At most 4 levels deep.
type AudienceListResponseVisitorLogic struct {
	// All child nodes must match. Each child is itself a logic node (leaf `condition`
	// or combinator).
	And       []map[string]AudienceListResponseVisitorLogicAndUnion `json:"AND" api:"nullable"`
	Condition AudienceListResponseVisitorLogicCondition             `json:"condition" api:"nullable"`
	// Negates a single child logic node.
	Not map[string]AudienceListResponseVisitorLogicNotUnion `json:"NOT" api:"nullable"`
	// Any child node must match. Each child is itself a logic node (leaf `condition`
	// or combinator).
	Or []map[string]AudienceListResponseVisitorLogicOrUnion `json:"OR" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		And         respjson.Field
		Condition   respjson.Field
		Not         respjson.Field
		Or          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AudienceListResponseVisitorLogic) RawJSON() string { return r.JSON.raw }
func (r *AudienceListResponseVisitorLogic) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// AudienceListResponseVisitorLogicAndUnion contains all possible properties and
// values from [string], [float64], [bool], [[]any], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfAudienceListResponseVisitorLogicAndMapItem]
type AudienceListResponseVisitorLogicAndUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfAudienceListResponseVisitorLogicAndMapItem any `json:",inline"`
	JSON                                         struct {
		OfString                                     respjson.Field
		OfFloat                                      respjson.Field
		OfBool                                       respjson.Field
		OfAnyArray                                   respjson.Field
		OfAudienceListResponseVisitorLogicAndMapItem respjson.Field
		raw                                          string
	} `json:"-"`
}

func (u AudienceListResponseVisitorLogicAndUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceListResponseVisitorLogicAndUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceListResponseVisitorLogicAndUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceListResponseVisitorLogicAndUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceListResponseVisitorLogicAndUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u AudienceListResponseVisitorLogicAndUnion) RawJSON() string { return u.JSON.raw }

func (r *AudienceListResponseVisitorLogicAndUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AudienceListResponseVisitorLogicCondition struct {
	// Comparison verb in PascalCase. Equality/text: `Is`, `IsNot`, `Contains`,
	// `DoesNotContain`, `StartsWith`, `EndsWith`. Truthiness/nullability: `IsFalsy`,
	// `IsTruthy`, `IsNull`, `IsNotNull`, `IsUndefined`, `IsNotUndefined`, `IsTrue`,
	// `IsFalse`. Numeric: `IsGreaterThan`, `IsGreaterThanOrEqual`, `IsLessThan`,
	// `IsLessThanOrEqual`. Set membership: `IsIn`, `IsNotIn`, `IsFoundIn`,
	// `IsNotFoundIn`. Date: `IsBefore`, `IsAfter`, `IsBetween`, `IsOnOrBefore`,
	// `IsOnOrAfter`. Regex: `MatchesRegex`, `MatchesRegexIgnoreCase`,
	// `DoesNotMatchRegex`, `DoesNotMatchRegexIgnoreCase`.
	//
	// Any of "Is", "IsNot", "Contains", "DoesNotContain", "StartsWith", "EndsWith",
	// "IsFalsy", "IsTruthy", "IsNull", "IsNotNull", "IsUndefined", "IsNotUndefined",
	// "IsGreaterThan", "IsGreaterThanOrEqual", "IsLessThan", "IsLessThanOrEqual",
	// "IsIn", "IsNotIn", "IsFoundIn", "IsNotFoundIn", "IsTrue", "IsFalse", "IsBefore",
	// "IsAfter", "IsBetween", "IsOnOrBefore", "IsOnOrAfter", "MatchesRegex",
	// "MatchesRegexIgnoreCase", "DoesNotMatchRegex", "DoesNotMatchRegexIgnoreCase".
	Operator string `json:"operator" api:"required"`
	// Use a path starting with `$visitor.` for visitors or `$event.` for event
	// conditions. The leading `$` is required.
	Property string `json:"property" api:"required"`
	// String compared against the resolved property. Operators that take no value
	// (`IsFalsy`, `IsTruthy`, `IsNull`, `IsNotNull`, `IsUndefined`, `IsNotUndefined`,
	// `IsTrue`, `IsFalse`) ignore this field — send `""`.
	Value string `json:"value" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Operator    respjson.Field
		Property    respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AudienceListResponseVisitorLogicCondition) RawJSON() string { return r.JSON.raw }
func (r *AudienceListResponseVisitorLogicCondition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// AudienceListResponseVisitorLogicNotUnion contains all possible properties and
// values from [string], [float64], [bool], [[]any], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfAudienceListResponseVisitorLogicNotMapItem]
type AudienceListResponseVisitorLogicNotUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfAudienceListResponseVisitorLogicNotMapItem any `json:",inline"`
	JSON                                         struct {
		OfString                                     respjson.Field
		OfFloat                                      respjson.Field
		OfBool                                       respjson.Field
		OfAnyArray                                   respjson.Field
		OfAudienceListResponseVisitorLogicNotMapItem respjson.Field
		raw                                          string
	} `json:"-"`
}

func (u AudienceListResponseVisitorLogicNotUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceListResponseVisitorLogicNotUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceListResponseVisitorLogicNotUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceListResponseVisitorLogicNotUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceListResponseVisitorLogicNotUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u AudienceListResponseVisitorLogicNotUnion) RawJSON() string { return u.JSON.raw }

func (r *AudienceListResponseVisitorLogicNotUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// AudienceListResponseVisitorLogicOrUnion contains all possible properties and
// values from [string], [float64], [bool], [[]any], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfAudienceListResponseVisitorLogicOrMapItem]
type AudienceListResponseVisitorLogicOrUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfAudienceListResponseVisitorLogicOrMapItem any `json:",inline"`
	JSON                                        struct {
		OfString                                    respjson.Field
		OfFloat                                     respjson.Field
		OfBool                                      respjson.Field
		OfAnyArray                                  respjson.Field
		OfAudienceListResponseVisitorLogicOrMapItem respjson.Field
		raw                                         string
	} `json:"-"`
}

func (u AudienceListResponseVisitorLogicOrUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceListResponseVisitorLogicOrUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceListResponseVisitorLogicOrUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceListResponseVisitorLogicOrUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceListResponseVisitorLogicOrUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u AudienceListResponseVisitorLogicOrUnion) RawJSON() string { return u.JSON.raw }

func (r *AudienceListResponseVisitorLogicOrUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AudienceNewResponse struct {
	ID        string `json:"id" api:"required"`
	CreatedAt string `json:"createdAt" api:"required"`
	// Internal name. Never sent to a destination.
	Name string `json:"name" api:"required"`
	// Conditions on events the visitor performed. A node holds an
	// `eventPerformedCondition` or combines other nodes with `AND`, `OR`, or `NOT`.
	// Example, purchased at least twice in 30 days:
	// `{ "eventPerformedCondition": { "eventName": "purchase", "countOperator": "GreaterThanOrEqual", "count": 2, "inLastDays": 30 } }`.
	// At most 3 levels deep.
	EventPerformedLogic AudienceNewResponseEventPerformedLogic `json:"eventPerformedLogic" api:"nullable"`
	// The only name ad platforms and CSV files see. Must be unique among your
	// audiences after formatting for destinations. Names are lowercased, spaces become
	// hyphens, and underscores are preserved. Sync requires Latin letters or digits.
	// The formatted name can be up to 255 characters. Avoid names that reveal who is
	// in the audience.
	ExportName string `json:"exportName" api:"nullable"`
	// Acceptance of the data-sharing terms in the dashboard. Null until a person
	// accepts them, and again after the last destination is removed.
	SyncAcknowledgement AudienceNewResponseSyncAcknowledgement `json:"syncAcknowledgement" api:"nullable"`
	// Audience destinations that receive this audience once a day.
	SyncDestinationIDs []string `json:"syncDestinationIds" api:"nullable"`
	UpdatedAt          string   `json:"updatedAt" api:"nullable"`
	// Conditions on the visitor. A node holds a `condition` or combines other nodes
	// with `AND`, `OR`, or `NOT`. Example:
	// `{ "AND": [{ "condition": { "property": "$visitor.state", "operator": "Is", "value": "CA" } }, { "condition": { "property": "$visitor.email", "operator": "IsNotNull", "value": "" } }] }`.
	// `property` is a `$visitor.*` path; a custom visitor property is
	// `$visitor.custom_properties.<name>`. `IsIn` and `IsNotIn` take a comma-separated
	// `value`; `IsBetween` takes two dates separated by `|`. At most 4 levels deep.
	VisitorLogic AudienceNewResponseVisitorLogic `json:"visitorLogic" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                  respjson.Field
		CreatedAt           respjson.Field
		Name                respjson.Field
		EventPerformedLogic respjson.Field
		ExportName          respjson.Field
		SyncAcknowledgement respjson.Field
		SyncDestinationIDs  respjson.Field
		UpdatedAt           respjson.Field
		VisitorLogic        respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AudienceNewResponse) RawJSON() string { return r.JSON.raw }
func (r *AudienceNewResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Conditions on events the visitor performed. A node holds an
// `eventPerformedCondition` or combines other nodes with `AND`, `OR`, or `NOT`.
// Example, purchased at least twice in 30 days:
// `{ "eventPerformedCondition": { "eventName": "purchase", "countOperator": "GreaterThanOrEqual", "count": 2, "inLastDays": 30 } }`.
// At most 3 levels deep.
type AudienceNewResponseEventPerformedLogic struct {
	// All child nodes must match.
	And                     []map[string]AudienceNewResponseEventPerformedLogicAndUnion   `json:"AND" api:"nullable"`
	EventPerformedCondition AudienceNewResponseEventPerformedLogicEventPerformedCondition `json:"eventPerformedCondition" api:"nullable"`
	// Negates a single child node.
	Not map[string]AudienceNewResponseEventPerformedLogicNotUnion `json:"NOT" api:"nullable"`
	// Any child node must match.
	Or []map[string]AudienceNewResponseEventPerformedLogicOrUnion `json:"OR" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		And                     respjson.Field
		EventPerformedCondition respjson.Field
		Not                     respjson.Field
		Or                      respjson.Field
		ExtraFields             map[string]respjson.Field
		raw                     string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AudienceNewResponseEventPerformedLogic) RawJSON() string { return r.JSON.raw }
func (r *AudienceNewResponseEventPerformedLogic) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// AudienceNewResponseEventPerformedLogicAndUnion contains all possible properties
// and values from [string], [float64], [bool], [[]any], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfAudienceNewResponseEventPerformedLogicAndMapItem]
type AudienceNewResponseEventPerformedLogicAndUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfAudienceNewResponseEventPerformedLogicAndMapItem any `json:",inline"`
	JSON                                               struct {
		OfString                                           respjson.Field
		OfFloat                                            respjson.Field
		OfBool                                             respjson.Field
		OfAnyArray                                         respjson.Field
		OfAudienceNewResponseEventPerformedLogicAndMapItem respjson.Field
		raw                                                string
	} `json:"-"`
}

func (u AudienceNewResponseEventPerformedLogicAndUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceNewResponseEventPerformedLogicAndUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceNewResponseEventPerformedLogicAndUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceNewResponseEventPerformedLogicAndUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceNewResponseEventPerformedLogicAndUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u AudienceNewResponseEventPerformedLogicAndUnion) RawJSON() string { return u.JSON.raw }

func (r *AudienceNewResponseEventPerformedLogicAndUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AudienceNewResponseEventPerformedLogicEventPerformedCondition struct {
	// Number of matching events to compare against.
	Count int64 `json:"count" api:"required"`
	// How the number of matching events is compared.
	//
	// Any of "Is", "IsNot", "GreaterThan", "GreaterThanOrEqual", "LessThan",
	// "LessThanOrEqual".
	CountOperator string `json:"countOperator" api:"required"`
	// Event name to count, as listed by `GET /rest/v1/allowed-events`.
	EventName string `json:"eventName" api:"required"`
	// Conditions an event must meet to be counted, in the same shape as `visitorLogic`
	// but with `$event.*` properties, such as `$event.event_properties.value`.
	Conditions AudienceNewResponseEventPerformedLogicEventPerformedConditionConditions `json:"conditions" api:"nullable"`
	// Count only events from the last N days. Null or omitted counts all events.
	InLastDays int64 `json:"inLastDays" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Count         respjson.Field
		CountOperator respjson.Field
		EventName     respjson.Field
		Conditions    respjson.Field
		InLastDays    respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AudienceNewResponseEventPerformedLogicEventPerformedCondition) RawJSON() string {
	return r.JSON.raw
}
func (r *AudienceNewResponseEventPerformedLogicEventPerformedCondition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Conditions an event must meet to be counted, in the same shape as `visitorLogic`
// but with `$event.*` properties, such as `$event.event_properties.value`.
type AudienceNewResponseEventPerformedLogicEventPerformedConditionConditions struct {
	// All child nodes must match. Each child is itself a logic node (leaf `condition`
	// or combinator).
	And       []map[string]AudienceNewResponseEventPerformedLogicEventPerformedConditionConditionsAndUnion `json:"AND" api:"nullable"`
	Condition AudienceNewResponseEventPerformedLogicEventPerformedConditionConditionsCondition             `json:"condition" api:"nullable"`
	// Negates a single child logic node.
	Not map[string]AudienceNewResponseEventPerformedLogicEventPerformedConditionConditionsNotUnion `json:"NOT" api:"nullable"`
	// Any child node must match. Each child is itself a logic node (leaf `condition`
	// or combinator).
	Or []map[string]AudienceNewResponseEventPerformedLogicEventPerformedConditionConditionsOrUnion `json:"OR" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		And         respjson.Field
		Condition   respjson.Field
		Not         respjson.Field
		Or          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AudienceNewResponseEventPerformedLogicEventPerformedConditionConditions) RawJSON() string {
	return r.JSON.raw
}
func (r *AudienceNewResponseEventPerformedLogicEventPerformedConditionConditions) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// AudienceNewResponseEventPerformedLogicEventPerformedConditionConditionsAndUnion
// contains all possible properties and values from [string], [float64], [bool],
// [[]any], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfAudienceNewResponseEventPerformedLogicEventPerformedConditionConditionsAndMapItem]
type AudienceNewResponseEventPerformedLogicEventPerformedConditionConditionsAndUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfAudienceNewResponseEventPerformedLogicEventPerformedConditionConditionsAndMapItem any `json:",inline"`
	JSON                                                                                struct {
		OfString                                                                            respjson.Field
		OfFloat                                                                             respjson.Field
		OfBool                                                                              respjson.Field
		OfAnyArray                                                                          respjson.Field
		OfAudienceNewResponseEventPerformedLogicEventPerformedConditionConditionsAndMapItem respjson.Field
		raw                                                                                 string
	} `json:"-"`
}

func (u AudienceNewResponseEventPerformedLogicEventPerformedConditionConditionsAndUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceNewResponseEventPerformedLogicEventPerformedConditionConditionsAndUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceNewResponseEventPerformedLogicEventPerformedConditionConditionsAndUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceNewResponseEventPerformedLogicEventPerformedConditionConditionsAndUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceNewResponseEventPerformedLogicEventPerformedConditionConditionsAndUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u AudienceNewResponseEventPerformedLogicEventPerformedConditionConditionsAndUnion) RawJSON() string {
	return u.JSON.raw
}

func (r *AudienceNewResponseEventPerformedLogicEventPerformedConditionConditionsAndUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AudienceNewResponseEventPerformedLogicEventPerformedConditionConditionsCondition struct {
	// Comparison verb in PascalCase. Equality/text: `Is`, `IsNot`, `Contains`,
	// `DoesNotContain`, `StartsWith`, `EndsWith`. Truthiness/nullability: `IsFalsy`,
	// `IsTruthy`, `IsNull`, `IsNotNull`, `IsUndefined`, `IsNotUndefined`, `IsTrue`,
	// `IsFalse`. Numeric: `IsGreaterThan`, `IsGreaterThanOrEqual`, `IsLessThan`,
	// `IsLessThanOrEqual`. Set membership: `IsIn`, `IsNotIn`, `IsFoundIn`,
	// `IsNotFoundIn`. Date: `IsBefore`, `IsAfter`, `IsBetween`, `IsOnOrBefore`,
	// `IsOnOrAfter`. Regex: `MatchesRegex`, `MatchesRegexIgnoreCase`,
	// `DoesNotMatchRegex`, `DoesNotMatchRegexIgnoreCase`.
	//
	// Any of "Is", "IsNot", "Contains", "DoesNotContain", "StartsWith", "EndsWith",
	// "IsFalsy", "IsTruthy", "IsNull", "IsNotNull", "IsUndefined", "IsNotUndefined",
	// "IsGreaterThan", "IsGreaterThanOrEqual", "IsLessThan", "IsLessThanOrEqual",
	// "IsIn", "IsNotIn", "IsFoundIn", "IsNotFoundIn", "IsTrue", "IsFalse", "IsBefore",
	// "IsAfter", "IsBetween", "IsOnOrBefore", "IsOnOrAfter", "MatchesRegex",
	// "MatchesRegexIgnoreCase", "DoesNotMatchRegex", "DoesNotMatchRegexIgnoreCase".
	Operator string `json:"operator" api:"required"`
	// Use a path starting with `$visitor.` for visitors or `$event.` for event
	// conditions. The leading `$` is required.
	Property string `json:"property" api:"required"`
	// String compared against the resolved property. Operators that take no value
	// (`IsFalsy`, `IsTruthy`, `IsNull`, `IsNotNull`, `IsUndefined`, `IsNotUndefined`,
	// `IsTrue`, `IsFalse`) ignore this field — send `""`.
	Value string `json:"value" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Operator    respjson.Field
		Property    respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AudienceNewResponseEventPerformedLogicEventPerformedConditionConditionsCondition) RawJSON() string {
	return r.JSON.raw
}
func (r *AudienceNewResponseEventPerformedLogicEventPerformedConditionConditionsCondition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// AudienceNewResponseEventPerformedLogicEventPerformedConditionConditionsNotUnion
// contains all possible properties and values from [string], [float64], [bool],
// [[]any], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfAudienceNewResponseEventPerformedLogicEventPerformedConditionConditionsNotMapItem]
type AudienceNewResponseEventPerformedLogicEventPerformedConditionConditionsNotUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfAudienceNewResponseEventPerformedLogicEventPerformedConditionConditionsNotMapItem any `json:",inline"`
	JSON                                                                                struct {
		OfString                                                                            respjson.Field
		OfFloat                                                                             respjson.Field
		OfBool                                                                              respjson.Field
		OfAnyArray                                                                          respjson.Field
		OfAudienceNewResponseEventPerformedLogicEventPerformedConditionConditionsNotMapItem respjson.Field
		raw                                                                                 string
	} `json:"-"`
}

func (u AudienceNewResponseEventPerformedLogicEventPerformedConditionConditionsNotUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceNewResponseEventPerformedLogicEventPerformedConditionConditionsNotUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceNewResponseEventPerformedLogicEventPerformedConditionConditionsNotUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceNewResponseEventPerformedLogicEventPerformedConditionConditionsNotUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceNewResponseEventPerformedLogicEventPerformedConditionConditionsNotUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u AudienceNewResponseEventPerformedLogicEventPerformedConditionConditionsNotUnion) RawJSON() string {
	return u.JSON.raw
}

func (r *AudienceNewResponseEventPerformedLogicEventPerformedConditionConditionsNotUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// AudienceNewResponseEventPerformedLogicEventPerformedConditionConditionsOrUnion
// contains all possible properties and values from [string], [float64], [bool],
// [[]any], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfAudienceNewResponseEventPerformedLogicEventPerformedConditionConditionsOrMapItem]
type AudienceNewResponseEventPerformedLogicEventPerformedConditionConditionsOrUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfAudienceNewResponseEventPerformedLogicEventPerformedConditionConditionsOrMapItem any `json:",inline"`
	JSON                                                                               struct {
		OfString                                                                           respjson.Field
		OfFloat                                                                            respjson.Field
		OfBool                                                                             respjson.Field
		OfAnyArray                                                                         respjson.Field
		OfAudienceNewResponseEventPerformedLogicEventPerformedConditionConditionsOrMapItem respjson.Field
		raw                                                                                string
	} `json:"-"`
}

func (u AudienceNewResponseEventPerformedLogicEventPerformedConditionConditionsOrUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceNewResponseEventPerformedLogicEventPerformedConditionConditionsOrUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceNewResponseEventPerformedLogicEventPerformedConditionConditionsOrUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceNewResponseEventPerformedLogicEventPerformedConditionConditionsOrUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceNewResponseEventPerformedLogicEventPerformedConditionConditionsOrUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u AudienceNewResponseEventPerformedLogicEventPerformedConditionConditionsOrUnion) RawJSON() string {
	return u.JSON.raw
}

func (r *AudienceNewResponseEventPerformedLogicEventPerformedConditionConditionsOrUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// AudienceNewResponseEventPerformedLogicNotUnion contains all possible properties
// and values from [string], [float64], [bool], [[]any], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfAudienceNewResponseEventPerformedLogicNotMapItem]
type AudienceNewResponseEventPerformedLogicNotUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfAudienceNewResponseEventPerformedLogicNotMapItem any `json:",inline"`
	JSON                                               struct {
		OfString                                           respjson.Field
		OfFloat                                            respjson.Field
		OfBool                                             respjson.Field
		OfAnyArray                                         respjson.Field
		OfAudienceNewResponseEventPerformedLogicNotMapItem respjson.Field
		raw                                                string
	} `json:"-"`
}

func (u AudienceNewResponseEventPerformedLogicNotUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceNewResponseEventPerformedLogicNotUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceNewResponseEventPerformedLogicNotUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceNewResponseEventPerformedLogicNotUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceNewResponseEventPerformedLogicNotUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u AudienceNewResponseEventPerformedLogicNotUnion) RawJSON() string { return u.JSON.raw }

func (r *AudienceNewResponseEventPerformedLogicNotUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// AudienceNewResponseEventPerformedLogicOrUnion contains all possible properties
// and values from [string], [float64], [bool], [[]any], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfAudienceNewResponseEventPerformedLogicOrMapItem]
type AudienceNewResponseEventPerformedLogicOrUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfAudienceNewResponseEventPerformedLogicOrMapItem any `json:",inline"`
	JSON                                              struct {
		OfString                                          respjson.Field
		OfFloat                                           respjson.Field
		OfBool                                            respjson.Field
		OfAnyArray                                        respjson.Field
		OfAudienceNewResponseEventPerformedLogicOrMapItem respjson.Field
		raw                                               string
	} `json:"-"`
}

func (u AudienceNewResponseEventPerformedLogicOrUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceNewResponseEventPerformedLogicOrUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceNewResponseEventPerformedLogicOrUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceNewResponseEventPerformedLogicOrUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceNewResponseEventPerformedLogicOrUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u AudienceNewResponseEventPerformedLogicOrUnion) RawJSON() string { return u.JSON.raw }

func (r *AudienceNewResponseEventPerformedLogicOrUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Acceptance of the data-sharing terms in the dashboard. Null until a person
// accepts them, and again after the last destination is removed.
type AudienceNewResponseSyncAcknowledgement struct {
	AcknowledgedAt string `json:"acknowledgedAt" api:"required"`
	// Version of the terms that was accepted.
	CopyVersion string `json:"copyVersion" api:"required"`
	// Destinations selected when the terms were accepted.
	DestinationIDs []string `json:"destinationIds" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AcknowledgedAt respjson.Field
		CopyVersion    respjson.Field
		DestinationIDs respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AudienceNewResponseSyncAcknowledgement) RawJSON() string { return r.JSON.raw }
func (r *AudienceNewResponseSyncAcknowledgement) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Conditions on the visitor. A node holds a `condition` or combines other nodes
// with `AND`, `OR`, or `NOT`. Example:
// `{ "AND": [{ "condition": { "property": "$visitor.state", "operator": "Is", "value": "CA" } }, { "condition": { "property": "$visitor.email", "operator": "IsNotNull", "value": "" } }] }`.
// `property` is a `$visitor.*` path; a custom visitor property is
// `$visitor.custom_properties.<name>`. `IsIn` and `IsNotIn` take a comma-separated
// `value`; `IsBetween` takes two dates separated by `|`. At most 4 levels deep.
type AudienceNewResponseVisitorLogic struct {
	// All child nodes must match. Each child is itself a logic node (leaf `condition`
	// or combinator).
	And       []map[string]AudienceNewResponseVisitorLogicAndUnion `json:"AND" api:"nullable"`
	Condition AudienceNewResponseVisitorLogicCondition             `json:"condition" api:"nullable"`
	// Negates a single child logic node.
	Not map[string]AudienceNewResponseVisitorLogicNotUnion `json:"NOT" api:"nullable"`
	// Any child node must match. Each child is itself a logic node (leaf `condition`
	// or combinator).
	Or []map[string]AudienceNewResponseVisitorLogicOrUnion `json:"OR" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		And         respjson.Field
		Condition   respjson.Field
		Not         respjson.Field
		Or          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AudienceNewResponseVisitorLogic) RawJSON() string { return r.JSON.raw }
func (r *AudienceNewResponseVisitorLogic) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// AudienceNewResponseVisitorLogicAndUnion contains all possible properties and
// values from [string], [float64], [bool], [[]any], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfAudienceNewResponseVisitorLogicAndMapItem]
type AudienceNewResponseVisitorLogicAndUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfAudienceNewResponseVisitorLogicAndMapItem any `json:",inline"`
	JSON                                        struct {
		OfString                                    respjson.Field
		OfFloat                                     respjson.Field
		OfBool                                      respjson.Field
		OfAnyArray                                  respjson.Field
		OfAudienceNewResponseVisitorLogicAndMapItem respjson.Field
		raw                                         string
	} `json:"-"`
}

func (u AudienceNewResponseVisitorLogicAndUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceNewResponseVisitorLogicAndUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceNewResponseVisitorLogicAndUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceNewResponseVisitorLogicAndUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceNewResponseVisitorLogicAndUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u AudienceNewResponseVisitorLogicAndUnion) RawJSON() string { return u.JSON.raw }

func (r *AudienceNewResponseVisitorLogicAndUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AudienceNewResponseVisitorLogicCondition struct {
	// Comparison verb in PascalCase. Equality/text: `Is`, `IsNot`, `Contains`,
	// `DoesNotContain`, `StartsWith`, `EndsWith`. Truthiness/nullability: `IsFalsy`,
	// `IsTruthy`, `IsNull`, `IsNotNull`, `IsUndefined`, `IsNotUndefined`, `IsTrue`,
	// `IsFalse`. Numeric: `IsGreaterThan`, `IsGreaterThanOrEqual`, `IsLessThan`,
	// `IsLessThanOrEqual`. Set membership: `IsIn`, `IsNotIn`, `IsFoundIn`,
	// `IsNotFoundIn`. Date: `IsBefore`, `IsAfter`, `IsBetween`, `IsOnOrBefore`,
	// `IsOnOrAfter`. Regex: `MatchesRegex`, `MatchesRegexIgnoreCase`,
	// `DoesNotMatchRegex`, `DoesNotMatchRegexIgnoreCase`.
	//
	// Any of "Is", "IsNot", "Contains", "DoesNotContain", "StartsWith", "EndsWith",
	// "IsFalsy", "IsTruthy", "IsNull", "IsNotNull", "IsUndefined", "IsNotUndefined",
	// "IsGreaterThan", "IsGreaterThanOrEqual", "IsLessThan", "IsLessThanOrEqual",
	// "IsIn", "IsNotIn", "IsFoundIn", "IsNotFoundIn", "IsTrue", "IsFalse", "IsBefore",
	// "IsAfter", "IsBetween", "IsOnOrBefore", "IsOnOrAfter", "MatchesRegex",
	// "MatchesRegexIgnoreCase", "DoesNotMatchRegex", "DoesNotMatchRegexIgnoreCase".
	Operator string `json:"operator" api:"required"`
	// Use a path starting with `$visitor.` for visitors or `$event.` for event
	// conditions. The leading `$` is required.
	Property string `json:"property" api:"required"`
	// String compared against the resolved property. Operators that take no value
	// (`IsFalsy`, `IsTruthy`, `IsNull`, `IsNotNull`, `IsUndefined`, `IsNotUndefined`,
	// `IsTrue`, `IsFalse`) ignore this field — send `""`.
	Value string `json:"value" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Operator    respjson.Field
		Property    respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AudienceNewResponseVisitorLogicCondition) RawJSON() string { return r.JSON.raw }
func (r *AudienceNewResponseVisitorLogicCondition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// AudienceNewResponseVisitorLogicNotUnion contains all possible properties and
// values from [string], [float64], [bool], [[]any], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfAudienceNewResponseVisitorLogicNotMapItem]
type AudienceNewResponseVisitorLogicNotUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfAudienceNewResponseVisitorLogicNotMapItem any `json:",inline"`
	JSON                                        struct {
		OfString                                    respjson.Field
		OfFloat                                     respjson.Field
		OfBool                                      respjson.Field
		OfAnyArray                                  respjson.Field
		OfAudienceNewResponseVisitorLogicNotMapItem respjson.Field
		raw                                         string
	} `json:"-"`
}

func (u AudienceNewResponseVisitorLogicNotUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceNewResponseVisitorLogicNotUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceNewResponseVisitorLogicNotUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceNewResponseVisitorLogicNotUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceNewResponseVisitorLogicNotUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u AudienceNewResponseVisitorLogicNotUnion) RawJSON() string { return u.JSON.raw }

func (r *AudienceNewResponseVisitorLogicNotUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// AudienceNewResponseVisitorLogicOrUnion contains all possible properties and
// values from [string], [float64], [bool], [[]any], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfAudienceNewResponseVisitorLogicOrMapItem]
type AudienceNewResponseVisitorLogicOrUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfAudienceNewResponseVisitorLogicOrMapItem any `json:",inline"`
	JSON                                       struct {
		OfString                                   respjson.Field
		OfFloat                                    respjson.Field
		OfBool                                     respjson.Field
		OfAnyArray                                 respjson.Field
		OfAudienceNewResponseVisitorLogicOrMapItem respjson.Field
		raw                                        string
	} `json:"-"`
}

func (u AudienceNewResponseVisitorLogicOrUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceNewResponseVisitorLogicOrUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceNewResponseVisitorLogicOrUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceNewResponseVisitorLogicOrUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceNewResponseVisitorLogicOrUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u AudienceNewResponseVisitorLogicOrUnion) RawJSON() string { return u.JSON.raw }

func (r *AudienceNewResponseVisitorLogicOrUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AudienceGetResponse struct {
	ID        string `json:"id" api:"required"`
	CreatedAt string `json:"createdAt" api:"required"`
	// Internal name. Never sent to a destination.
	Name string `json:"name" api:"required"`
	// Conditions on events the visitor performed. A node holds an
	// `eventPerformedCondition` or combines other nodes with `AND`, `OR`, or `NOT`.
	// Example, purchased at least twice in 30 days:
	// `{ "eventPerformedCondition": { "eventName": "purchase", "countOperator": "GreaterThanOrEqual", "count": 2, "inLastDays": 30 } }`.
	// At most 3 levels deep.
	EventPerformedLogic AudienceGetResponseEventPerformedLogic `json:"eventPerformedLogic" api:"nullable"`
	// The only name ad platforms and CSV files see. Must be unique among your
	// audiences after formatting for destinations. Names are lowercased, spaces become
	// hyphens, and underscores are preserved. Sync requires Latin letters or digits.
	// The formatted name can be up to 255 characters. Avoid names that reveal who is
	// in the audience.
	ExportName string `json:"exportName" api:"nullable"`
	// Acceptance of the data-sharing terms in the dashboard. Null until a person
	// accepts them, and again after the last destination is removed.
	SyncAcknowledgement AudienceGetResponseSyncAcknowledgement `json:"syncAcknowledgement" api:"nullable"`
	// Audience destinations that receive this audience once a day.
	SyncDestinationIDs []string `json:"syncDestinationIds" api:"nullable"`
	UpdatedAt          string   `json:"updatedAt" api:"nullable"`
	// Conditions on the visitor. A node holds a `condition` or combines other nodes
	// with `AND`, `OR`, or `NOT`. Example:
	// `{ "AND": [{ "condition": { "property": "$visitor.state", "operator": "Is", "value": "CA" } }, { "condition": { "property": "$visitor.email", "operator": "IsNotNull", "value": "" } }] }`.
	// `property` is a `$visitor.*` path; a custom visitor property is
	// `$visitor.custom_properties.<name>`. `IsIn` and `IsNotIn` take a comma-separated
	// `value`; `IsBetween` takes two dates separated by `|`. At most 4 levels deep.
	VisitorLogic AudienceGetResponseVisitorLogic `json:"visitorLogic" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                  respjson.Field
		CreatedAt           respjson.Field
		Name                respjson.Field
		EventPerformedLogic respjson.Field
		ExportName          respjson.Field
		SyncAcknowledgement respjson.Field
		SyncDestinationIDs  respjson.Field
		UpdatedAt           respjson.Field
		VisitorLogic        respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AudienceGetResponse) RawJSON() string { return r.JSON.raw }
func (r *AudienceGetResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Conditions on events the visitor performed. A node holds an
// `eventPerformedCondition` or combines other nodes with `AND`, `OR`, or `NOT`.
// Example, purchased at least twice in 30 days:
// `{ "eventPerformedCondition": { "eventName": "purchase", "countOperator": "GreaterThanOrEqual", "count": 2, "inLastDays": 30 } }`.
// At most 3 levels deep.
type AudienceGetResponseEventPerformedLogic struct {
	// All child nodes must match.
	And                     []map[string]AudienceGetResponseEventPerformedLogicAndUnion   `json:"AND" api:"nullable"`
	EventPerformedCondition AudienceGetResponseEventPerformedLogicEventPerformedCondition `json:"eventPerformedCondition" api:"nullable"`
	// Negates a single child node.
	Not map[string]AudienceGetResponseEventPerformedLogicNotUnion `json:"NOT" api:"nullable"`
	// Any child node must match.
	Or []map[string]AudienceGetResponseEventPerformedLogicOrUnion `json:"OR" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		And                     respjson.Field
		EventPerformedCondition respjson.Field
		Not                     respjson.Field
		Or                      respjson.Field
		ExtraFields             map[string]respjson.Field
		raw                     string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AudienceGetResponseEventPerformedLogic) RawJSON() string { return r.JSON.raw }
func (r *AudienceGetResponseEventPerformedLogic) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// AudienceGetResponseEventPerformedLogicAndUnion contains all possible properties
// and values from [string], [float64], [bool], [[]any], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfAudienceGetResponseEventPerformedLogicAndMapItem]
type AudienceGetResponseEventPerformedLogicAndUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfAudienceGetResponseEventPerformedLogicAndMapItem any `json:",inline"`
	JSON                                               struct {
		OfString                                           respjson.Field
		OfFloat                                            respjson.Field
		OfBool                                             respjson.Field
		OfAnyArray                                         respjson.Field
		OfAudienceGetResponseEventPerformedLogicAndMapItem respjson.Field
		raw                                                string
	} `json:"-"`
}

func (u AudienceGetResponseEventPerformedLogicAndUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceGetResponseEventPerformedLogicAndUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceGetResponseEventPerformedLogicAndUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceGetResponseEventPerformedLogicAndUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceGetResponseEventPerformedLogicAndUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u AudienceGetResponseEventPerformedLogicAndUnion) RawJSON() string { return u.JSON.raw }

func (r *AudienceGetResponseEventPerformedLogicAndUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AudienceGetResponseEventPerformedLogicEventPerformedCondition struct {
	// Number of matching events to compare against.
	Count int64 `json:"count" api:"required"`
	// How the number of matching events is compared.
	//
	// Any of "Is", "IsNot", "GreaterThan", "GreaterThanOrEqual", "LessThan",
	// "LessThanOrEqual".
	CountOperator string `json:"countOperator" api:"required"`
	// Event name to count, as listed by `GET /rest/v1/allowed-events`.
	EventName string `json:"eventName" api:"required"`
	// Conditions an event must meet to be counted, in the same shape as `visitorLogic`
	// but with `$event.*` properties, such as `$event.event_properties.value`.
	Conditions AudienceGetResponseEventPerformedLogicEventPerformedConditionConditions `json:"conditions" api:"nullable"`
	// Count only events from the last N days. Null or omitted counts all events.
	InLastDays int64 `json:"inLastDays" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Count         respjson.Field
		CountOperator respjson.Field
		EventName     respjson.Field
		Conditions    respjson.Field
		InLastDays    respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AudienceGetResponseEventPerformedLogicEventPerformedCondition) RawJSON() string {
	return r.JSON.raw
}
func (r *AudienceGetResponseEventPerformedLogicEventPerformedCondition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Conditions an event must meet to be counted, in the same shape as `visitorLogic`
// but with `$event.*` properties, such as `$event.event_properties.value`.
type AudienceGetResponseEventPerformedLogicEventPerformedConditionConditions struct {
	// All child nodes must match. Each child is itself a logic node (leaf `condition`
	// or combinator).
	And       []map[string]AudienceGetResponseEventPerformedLogicEventPerformedConditionConditionsAndUnion `json:"AND" api:"nullable"`
	Condition AudienceGetResponseEventPerformedLogicEventPerformedConditionConditionsCondition             `json:"condition" api:"nullable"`
	// Negates a single child logic node.
	Not map[string]AudienceGetResponseEventPerformedLogicEventPerformedConditionConditionsNotUnion `json:"NOT" api:"nullable"`
	// Any child node must match. Each child is itself a logic node (leaf `condition`
	// or combinator).
	Or []map[string]AudienceGetResponseEventPerformedLogicEventPerformedConditionConditionsOrUnion `json:"OR" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		And         respjson.Field
		Condition   respjson.Field
		Not         respjson.Field
		Or          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AudienceGetResponseEventPerformedLogicEventPerformedConditionConditions) RawJSON() string {
	return r.JSON.raw
}
func (r *AudienceGetResponseEventPerformedLogicEventPerformedConditionConditions) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// AudienceGetResponseEventPerformedLogicEventPerformedConditionConditionsAndUnion
// contains all possible properties and values from [string], [float64], [bool],
// [[]any], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfAudienceGetResponseEventPerformedLogicEventPerformedConditionConditionsAndMapItem]
type AudienceGetResponseEventPerformedLogicEventPerformedConditionConditionsAndUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfAudienceGetResponseEventPerformedLogicEventPerformedConditionConditionsAndMapItem any `json:",inline"`
	JSON                                                                                struct {
		OfString                                                                            respjson.Field
		OfFloat                                                                             respjson.Field
		OfBool                                                                              respjson.Field
		OfAnyArray                                                                          respjson.Field
		OfAudienceGetResponseEventPerformedLogicEventPerformedConditionConditionsAndMapItem respjson.Field
		raw                                                                                 string
	} `json:"-"`
}

func (u AudienceGetResponseEventPerformedLogicEventPerformedConditionConditionsAndUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceGetResponseEventPerformedLogicEventPerformedConditionConditionsAndUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceGetResponseEventPerformedLogicEventPerformedConditionConditionsAndUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceGetResponseEventPerformedLogicEventPerformedConditionConditionsAndUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceGetResponseEventPerformedLogicEventPerformedConditionConditionsAndUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u AudienceGetResponseEventPerformedLogicEventPerformedConditionConditionsAndUnion) RawJSON() string {
	return u.JSON.raw
}

func (r *AudienceGetResponseEventPerformedLogicEventPerformedConditionConditionsAndUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AudienceGetResponseEventPerformedLogicEventPerformedConditionConditionsCondition struct {
	// Comparison verb in PascalCase. Equality/text: `Is`, `IsNot`, `Contains`,
	// `DoesNotContain`, `StartsWith`, `EndsWith`. Truthiness/nullability: `IsFalsy`,
	// `IsTruthy`, `IsNull`, `IsNotNull`, `IsUndefined`, `IsNotUndefined`, `IsTrue`,
	// `IsFalse`. Numeric: `IsGreaterThan`, `IsGreaterThanOrEqual`, `IsLessThan`,
	// `IsLessThanOrEqual`. Set membership: `IsIn`, `IsNotIn`, `IsFoundIn`,
	// `IsNotFoundIn`. Date: `IsBefore`, `IsAfter`, `IsBetween`, `IsOnOrBefore`,
	// `IsOnOrAfter`. Regex: `MatchesRegex`, `MatchesRegexIgnoreCase`,
	// `DoesNotMatchRegex`, `DoesNotMatchRegexIgnoreCase`.
	//
	// Any of "Is", "IsNot", "Contains", "DoesNotContain", "StartsWith", "EndsWith",
	// "IsFalsy", "IsTruthy", "IsNull", "IsNotNull", "IsUndefined", "IsNotUndefined",
	// "IsGreaterThan", "IsGreaterThanOrEqual", "IsLessThan", "IsLessThanOrEqual",
	// "IsIn", "IsNotIn", "IsFoundIn", "IsNotFoundIn", "IsTrue", "IsFalse", "IsBefore",
	// "IsAfter", "IsBetween", "IsOnOrBefore", "IsOnOrAfter", "MatchesRegex",
	// "MatchesRegexIgnoreCase", "DoesNotMatchRegex", "DoesNotMatchRegexIgnoreCase".
	Operator string `json:"operator" api:"required"`
	// Use a path starting with `$visitor.` for visitors or `$event.` for event
	// conditions. The leading `$` is required.
	Property string `json:"property" api:"required"`
	// String compared against the resolved property. Operators that take no value
	// (`IsFalsy`, `IsTruthy`, `IsNull`, `IsNotNull`, `IsUndefined`, `IsNotUndefined`,
	// `IsTrue`, `IsFalse`) ignore this field — send `""`.
	Value string `json:"value" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Operator    respjson.Field
		Property    respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AudienceGetResponseEventPerformedLogicEventPerformedConditionConditionsCondition) RawJSON() string {
	return r.JSON.raw
}
func (r *AudienceGetResponseEventPerformedLogicEventPerformedConditionConditionsCondition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// AudienceGetResponseEventPerformedLogicEventPerformedConditionConditionsNotUnion
// contains all possible properties and values from [string], [float64], [bool],
// [[]any], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfAudienceGetResponseEventPerformedLogicEventPerformedConditionConditionsNotMapItem]
type AudienceGetResponseEventPerformedLogicEventPerformedConditionConditionsNotUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfAudienceGetResponseEventPerformedLogicEventPerformedConditionConditionsNotMapItem any `json:",inline"`
	JSON                                                                                struct {
		OfString                                                                            respjson.Field
		OfFloat                                                                             respjson.Field
		OfBool                                                                              respjson.Field
		OfAnyArray                                                                          respjson.Field
		OfAudienceGetResponseEventPerformedLogicEventPerformedConditionConditionsNotMapItem respjson.Field
		raw                                                                                 string
	} `json:"-"`
}

func (u AudienceGetResponseEventPerformedLogicEventPerformedConditionConditionsNotUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceGetResponseEventPerformedLogicEventPerformedConditionConditionsNotUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceGetResponseEventPerformedLogicEventPerformedConditionConditionsNotUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceGetResponseEventPerformedLogicEventPerformedConditionConditionsNotUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceGetResponseEventPerformedLogicEventPerformedConditionConditionsNotUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u AudienceGetResponseEventPerformedLogicEventPerformedConditionConditionsNotUnion) RawJSON() string {
	return u.JSON.raw
}

func (r *AudienceGetResponseEventPerformedLogicEventPerformedConditionConditionsNotUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// AudienceGetResponseEventPerformedLogicEventPerformedConditionConditionsOrUnion
// contains all possible properties and values from [string], [float64], [bool],
// [[]any], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfAudienceGetResponseEventPerformedLogicEventPerformedConditionConditionsOrMapItem]
type AudienceGetResponseEventPerformedLogicEventPerformedConditionConditionsOrUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfAudienceGetResponseEventPerformedLogicEventPerformedConditionConditionsOrMapItem any `json:",inline"`
	JSON                                                                               struct {
		OfString                                                                           respjson.Field
		OfFloat                                                                            respjson.Field
		OfBool                                                                             respjson.Field
		OfAnyArray                                                                         respjson.Field
		OfAudienceGetResponseEventPerformedLogicEventPerformedConditionConditionsOrMapItem respjson.Field
		raw                                                                                string
	} `json:"-"`
}

func (u AudienceGetResponseEventPerformedLogicEventPerformedConditionConditionsOrUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceGetResponseEventPerformedLogicEventPerformedConditionConditionsOrUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceGetResponseEventPerformedLogicEventPerformedConditionConditionsOrUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceGetResponseEventPerformedLogicEventPerformedConditionConditionsOrUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceGetResponseEventPerformedLogicEventPerformedConditionConditionsOrUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u AudienceGetResponseEventPerformedLogicEventPerformedConditionConditionsOrUnion) RawJSON() string {
	return u.JSON.raw
}

func (r *AudienceGetResponseEventPerformedLogicEventPerformedConditionConditionsOrUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// AudienceGetResponseEventPerformedLogicNotUnion contains all possible properties
// and values from [string], [float64], [bool], [[]any], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfAudienceGetResponseEventPerformedLogicNotMapItem]
type AudienceGetResponseEventPerformedLogicNotUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfAudienceGetResponseEventPerformedLogicNotMapItem any `json:",inline"`
	JSON                                               struct {
		OfString                                           respjson.Field
		OfFloat                                            respjson.Field
		OfBool                                             respjson.Field
		OfAnyArray                                         respjson.Field
		OfAudienceGetResponseEventPerformedLogicNotMapItem respjson.Field
		raw                                                string
	} `json:"-"`
}

func (u AudienceGetResponseEventPerformedLogicNotUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceGetResponseEventPerformedLogicNotUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceGetResponseEventPerformedLogicNotUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceGetResponseEventPerformedLogicNotUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceGetResponseEventPerformedLogicNotUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u AudienceGetResponseEventPerformedLogicNotUnion) RawJSON() string { return u.JSON.raw }

func (r *AudienceGetResponseEventPerformedLogicNotUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// AudienceGetResponseEventPerformedLogicOrUnion contains all possible properties
// and values from [string], [float64], [bool], [[]any], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfAudienceGetResponseEventPerformedLogicOrMapItem]
type AudienceGetResponseEventPerformedLogicOrUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfAudienceGetResponseEventPerformedLogicOrMapItem any `json:",inline"`
	JSON                                              struct {
		OfString                                          respjson.Field
		OfFloat                                           respjson.Field
		OfBool                                            respjson.Field
		OfAnyArray                                        respjson.Field
		OfAudienceGetResponseEventPerformedLogicOrMapItem respjson.Field
		raw                                               string
	} `json:"-"`
}

func (u AudienceGetResponseEventPerformedLogicOrUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceGetResponseEventPerformedLogicOrUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceGetResponseEventPerformedLogicOrUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceGetResponseEventPerformedLogicOrUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceGetResponseEventPerformedLogicOrUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u AudienceGetResponseEventPerformedLogicOrUnion) RawJSON() string { return u.JSON.raw }

func (r *AudienceGetResponseEventPerformedLogicOrUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Acceptance of the data-sharing terms in the dashboard. Null until a person
// accepts them, and again after the last destination is removed.
type AudienceGetResponseSyncAcknowledgement struct {
	AcknowledgedAt string `json:"acknowledgedAt" api:"required"`
	// Version of the terms that was accepted.
	CopyVersion string `json:"copyVersion" api:"required"`
	// Destinations selected when the terms were accepted.
	DestinationIDs []string `json:"destinationIds" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AcknowledgedAt respjson.Field
		CopyVersion    respjson.Field
		DestinationIDs respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AudienceGetResponseSyncAcknowledgement) RawJSON() string { return r.JSON.raw }
func (r *AudienceGetResponseSyncAcknowledgement) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Conditions on the visitor. A node holds a `condition` or combines other nodes
// with `AND`, `OR`, or `NOT`. Example:
// `{ "AND": [{ "condition": { "property": "$visitor.state", "operator": "Is", "value": "CA" } }, { "condition": { "property": "$visitor.email", "operator": "IsNotNull", "value": "" } }] }`.
// `property` is a `$visitor.*` path; a custom visitor property is
// `$visitor.custom_properties.<name>`. `IsIn` and `IsNotIn` take a comma-separated
// `value`; `IsBetween` takes two dates separated by `|`. At most 4 levels deep.
type AudienceGetResponseVisitorLogic struct {
	// All child nodes must match. Each child is itself a logic node (leaf `condition`
	// or combinator).
	And       []map[string]AudienceGetResponseVisitorLogicAndUnion `json:"AND" api:"nullable"`
	Condition AudienceGetResponseVisitorLogicCondition             `json:"condition" api:"nullable"`
	// Negates a single child logic node.
	Not map[string]AudienceGetResponseVisitorLogicNotUnion `json:"NOT" api:"nullable"`
	// Any child node must match. Each child is itself a logic node (leaf `condition`
	// or combinator).
	Or []map[string]AudienceGetResponseVisitorLogicOrUnion `json:"OR" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		And         respjson.Field
		Condition   respjson.Field
		Not         respjson.Field
		Or          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AudienceGetResponseVisitorLogic) RawJSON() string { return r.JSON.raw }
func (r *AudienceGetResponseVisitorLogic) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// AudienceGetResponseVisitorLogicAndUnion contains all possible properties and
// values from [string], [float64], [bool], [[]any], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfAudienceGetResponseVisitorLogicAndMapItem]
type AudienceGetResponseVisitorLogicAndUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfAudienceGetResponseVisitorLogicAndMapItem any `json:",inline"`
	JSON                                        struct {
		OfString                                    respjson.Field
		OfFloat                                     respjson.Field
		OfBool                                      respjson.Field
		OfAnyArray                                  respjson.Field
		OfAudienceGetResponseVisitorLogicAndMapItem respjson.Field
		raw                                         string
	} `json:"-"`
}

func (u AudienceGetResponseVisitorLogicAndUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceGetResponseVisitorLogicAndUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceGetResponseVisitorLogicAndUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceGetResponseVisitorLogicAndUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceGetResponseVisitorLogicAndUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u AudienceGetResponseVisitorLogicAndUnion) RawJSON() string { return u.JSON.raw }

func (r *AudienceGetResponseVisitorLogicAndUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AudienceGetResponseVisitorLogicCondition struct {
	// Comparison verb in PascalCase. Equality/text: `Is`, `IsNot`, `Contains`,
	// `DoesNotContain`, `StartsWith`, `EndsWith`. Truthiness/nullability: `IsFalsy`,
	// `IsTruthy`, `IsNull`, `IsNotNull`, `IsUndefined`, `IsNotUndefined`, `IsTrue`,
	// `IsFalse`. Numeric: `IsGreaterThan`, `IsGreaterThanOrEqual`, `IsLessThan`,
	// `IsLessThanOrEqual`. Set membership: `IsIn`, `IsNotIn`, `IsFoundIn`,
	// `IsNotFoundIn`. Date: `IsBefore`, `IsAfter`, `IsBetween`, `IsOnOrBefore`,
	// `IsOnOrAfter`. Regex: `MatchesRegex`, `MatchesRegexIgnoreCase`,
	// `DoesNotMatchRegex`, `DoesNotMatchRegexIgnoreCase`.
	//
	// Any of "Is", "IsNot", "Contains", "DoesNotContain", "StartsWith", "EndsWith",
	// "IsFalsy", "IsTruthy", "IsNull", "IsNotNull", "IsUndefined", "IsNotUndefined",
	// "IsGreaterThan", "IsGreaterThanOrEqual", "IsLessThan", "IsLessThanOrEqual",
	// "IsIn", "IsNotIn", "IsFoundIn", "IsNotFoundIn", "IsTrue", "IsFalse", "IsBefore",
	// "IsAfter", "IsBetween", "IsOnOrBefore", "IsOnOrAfter", "MatchesRegex",
	// "MatchesRegexIgnoreCase", "DoesNotMatchRegex", "DoesNotMatchRegexIgnoreCase".
	Operator string `json:"operator" api:"required"`
	// Use a path starting with `$visitor.` for visitors or `$event.` for event
	// conditions. The leading `$` is required.
	Property string `json:"property" api:"required"`
	// String compared against the resolved property. Operators that take no value
	// (`IsFalsy`, `IsTruthy`, `IsNull`, `IsNotNull`, `IsUndefined`, `IsNotUndefined`,
	// `IsTrue`, `IsFalse`) ignore this field — send `""`.
	Value string `json:"value" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Operator    respjson.Field
		Property    respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AudienceGetResponseVisitorLogicCondition) RawJSON() string { return r.JSON.raw }
func (r *AudienceGetResponseVisitorLogicCondition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// AudienceGetResponseVisitorLogicNotUnion contains all possible properties and
// values from [string], [float64], [bool], [[]any], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfAudienceGetResponseVisitorLogicNotMapItem]
type AudienceGetResponseVisitorLogicNotUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfAudienceGetResponseVisitorLogicNotMapItem any `json:",inline"`
	JSON                                        struct {
		OfString                                    respjson.Field
		OfFloat                                     respjson.Field
		OfBool                                      respjson.Field
		OfAnyArray                                  respjson.Field
		OfAudienceGetResponseVisitorLogicNotMapItem respjson.Field
		raw                                         string
	} `json:"-"`
}

func (u AudienceGetResponseVisitorLogicNotUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceGetResponseVisitorLogicNotUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceGetResponseVisitorLogicNotUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceGetResponseVisitorLogicNotUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceGetResponseVisitorLogicNotUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u AudienceGetResponseVisitorLogicNotUnion) RawJSON() string { return u.JSON.raw }

func (r *AudienceGetResponseVisitorLogicNotUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// AudienceGetResponseVisitorLogicOrUnion contains all possible properties and
// values from [string], [float64], [bool], [[]any], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfAudienceGetResponseVisitorLogicOrMapItem]
type AudienceGetResponseVisitorLogicOrUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfAudienceGetResponseVisitorLogicOrMapItem any `json:",inline"`
	JSON                                       struct {
		OfString                                   respjson.Field
		OfFloat                                    respjson.Field
		OfBool                                     respjson.Field
		OfAnyArray                                 respjson.Field
		OfAudienceGetResponseVisitorLogicOrMapItem respjson.Field
		raw                                        string
	} `json:"-"`
}

func (u AudienceGetResponseVisitorLogicOrUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceGetResponseVisitorLogicOrUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceGetResponseVisitorLogicOrUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceGetResponseVisitorLogicOrUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceGetResponseVisitorLogicOrUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u AudienceGetResponseVisitorLogicOrUnion) RawJSON() string { return u.JSON.raw }

func (r *AudienceGetResponseVisitorLogicOrUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AudienceUpdateResponse struct {
	ID        string `json:"id" api:"required"`
	CreatedAt string `json:"createdAt" api:"required"`
	// Internal name. Never sent to a destination.
	Name string `json:"name" api:"required"`
	// Conditions on events the visitor performed. A node holds an
	// `eventPerformedCondition` or combines other nodes with `AND`, `OR`, or `NOT`.
	// Example, purchased at least twice in 30 days:
	// `{ "eventPerformedCondition": { "eventName": "purchase", "countOperator": "GreaterThanOrEqual", "count": 2, "inLastDays": 30 } }`.
	// At most 3 levels deep.
	EventPerformedLogic AudienceUpdateResponseEventPerformedLogic `json:"eventPerformedLogic" api:"nullable"`
	// The only name ad platforms and CSV files see. Must be unique among your
	// audiences after formatting for destinations. Names are lowercased, spaces become
	// hyphens, and underscores are preserved. Sync requires Latin letters or digits.
	// The formatted name can be up to 255 characters. Avoid names that reveal who is
	// in the audience.
	ExportName string `json:"exportName" api:"nullable"`
	// Acceptance of the data-sharing terms in the dashboard. Null until a person
	// accepts them, and again after the last destination is removed.
	SyncAcknowledgement AudienceUpdateResponseSyncAcknowledgement `json:"syncAcknowledgement" api:"nullable"`
	// Audience destinations that receive this audience once a day.
	SyncDestinationIDs []string `json:"syncDestinationIds" api:"nullable"`
	UpdatedAt          string   `json:"updatedAt" api:"nullable"`
	// Conditions on the visitor. A node holds a `condition` or combines other nodes
	// with `AND`, `OR`, or `NOT`. Example:
	// `{ "AND": [{ "condition": { "property": "$visitor.state", "operator": "Is", "value": "CA" } }, { "condition": { "property": "$visitor.email", "operator": "IsNotNull", "value": "" } }] }`.
	// `property` is a `$visitor.*` path; a custom visitor property is
	// `$visitor.custom_properties.<name>`. `IsIn` and `IsNotIn` take a comma-separated
	// `value`; `IsBetween` takes two dates separated by `|`. At most 4 levels deep.
	VisitorLogic AudienceUpdateResponseVisitorLogic `json:"visitorLogic" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                  respjson.Field
		CreatedAt           respjson.Field
		Name                respjson.Field
		EventPerformedLogic respjson.Field
		ExportName          respjson.Field
		SyncAcknowledgement respjson.Field
		SyncDestinationIDs  respjson.Field
		UpdatedAt           respjson.Field
		VisitorLogic        respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AudienceUpdateResponse) RawJSON() string { return r.JSON.raw }
func (r *AudienceUpdateResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Conditions on events the visitor performed. A node holds an
// `eventPerformedCondition` or combines other nodes with `AND`, `OR`, or `NOT`.
// Example, purchased at least twice in 30 days:
// `{ "eventPerformedCondition": { "eventName": "purchase", "countOperator": "GreaterThanOrEqual", "count": 2, "inLastDays": 30 } }`.
// At most 3 levels deep.
type AudienceUpdateResponseEventPerformedLogic struct {
	// All child nodes must match.
	And                     []map[string]AudienceUpdateResponseEventPerformedLogicAndUnion   `json:"AND" api:"nullable"`
	EventPerformedCondition AudienceUpdateResponseEventPerformedLogicEventPerformedCondition `json:"eventPerformedCondition" api:"nullable"`
	// Negates a single child node.
	Not map[string]AudienceUpdateResponseEventPerformedLogicNotUnion `json:"NOT" api:"nullable"`
	// Any child node must match.
	Or []map[string]AudienceUpdateResponseEventPerformedLogicOrUnion `json:"OR" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		And                     respjson.Field
		EventPerformedCondition respjson.Field
		Not                     respjson.Field
		Or                      respjson.Field
		ExtraFields             map[string]respjson.Field
		raw                     string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AudienceUpdateResponseEventPerformedLogic) RawJSON() string { return r.JSON.raw }
func (r *AudienceUpdateResponseEventPerformedLogic) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// AudienceUpdateResponseEventPerformedLogicAndUnion contains all possible
// properties and values from [string], [float64], [bool], [[]any],
// [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfAudienceUpdateResponseEventPerformedLogicAndMapItem]
type AudienceUpdateResponseEventPerformedLogicAndUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfAudienceUpdateResponseEventPerformedLogicAndMapItem any `json:",inline"`
	JSON                                                  struct {
		OfString                                              respjson.Field
		OfFloat                                               respjson.Field
		OfBool                                                respjson.Field
		OfAnyArray                                            respjson.Field
		OfAudienceUpdateResponseEventPerformedLogicAndMapItem respjson.Field
		raw                                                   string
	} `json:"-"`
}

func (u AudienceUpdateResponseEventPerformedLogicAndUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceUpdateResponseEventPerformedLogicAndUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceUpdateResponseEventPerformedLogicAndUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceUpdateResponseEventPerformedLogicAndUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceUpdateResponseEventPerformedLogicAndUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u AudienceUpdateResponseEventPerformedLogicAndUnion) RawJSON() string { return u.JSON.raw }

func (r *AudienceUpdateResponseEventPerformedLogicAndUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AudienceUpdateResponseEventPerformedLogicEventPerformedCondition struct {
	// Number of matching events to compare against.
	Count int64 `json:"count" api:"required"`
	// How the number of matching events is compared.
	//
	// Any of "Is", "IsNot", "GreaterThan", "GreaterThanOrEqual", "LessThan",
	// "LessThanOrEqual".
	CountOperator string `json:"countOperator" api:"required"`
	// Event name to count, as listed by `GET /rest/v1/allowed-events`.
	EventName string `json:"eventName" api:"required"`
	// Conditions an event must meet to be counted, in the same shape as `visitorLogic`
	// but with `$event.*` properties, such as `$event.event_properties.value`.
	Conditions AudienceUpdateResponseEventPerformedLogicEventPerformedConditionConditions `json:"conditions" api:"nullable"`
	// Count only events from the last N days. Null or omitted counts all events.
	InLastDays int64 `json:"inLastDays" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Count         respjson.Field
		CountOperator respjson.Field
		EventName     respjson.Field
		Conditions    respjson.Field
		InLastDays    respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AudienceUpdateResponseEventPerformedLogicEventPerformedCondition) RawJSON() string {
	return r.JSON.raw
}
func (r *AudienceUpdateResponseEventPerformedLogicEventPerformedCondition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Conditions an event must meet to be counted, in the same shape as `visitorLogic`
// but with `$event.*` properties, such as `$event.event_properties.value`.
type AudienceUpdateResponseEventPerformedLogicEventPerformedConditionConditions struct {
	// All child nodes must match. Each child is itself a logic node (leaf `condition`
	// or combinator).
	And       []map[string]AudienceUpdateResponseEventPerformedLogicEventPerformedConditionConditionsAndUnion `json:"AND" api:"nullable"`
	Condition AudienceUpdateResponseEventPerformedLogicEventPerformedConditionConditionsCondition             `json:"condition" api:"nullable"`
	// Negates a single child logic node.
	Not map[string]AudienceUpdateResponseEventPerformedLogicEventPerformedConditionConditionsNotUnion `json:"NOT" api:"nullable"`
	// Any child node must match. Each child is itself a logic node (leaf `condition`
	// or combinator).
	Or []map[string]AudienceUpdateResponseEventPerformedLogicEventPerformedConditionConditionsOrUnion `json:"OR" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		And         respjson.Field
		Condition   respjson.Field
		Not         respjson.Field
		Or          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AudienceUpdateResponseEventPerformedLogicEventPerformedConditionConditions) RawJSON() string {
	return r.JSON.raw
}
func (r *AudienceUpdateResponseEventPerformedLogicEventPerformedConditionConditions) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// AudienceUpdateResponseEventPerformedLogicEventPerformedConditionConditionsAndUnion
// contains all possible properties and values from [string], [float64], [bool],
// [[]any], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfAudienceUpdateResponseEventPerformedLogicEventPerformedConditionConditionsAndMapItem]
type AudienceUpdateResponseEventPerformedLogicEventPerformedConditionConditionsAndUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfAudienceUpdateResponseEventPerformedLogicEventPerformedConditionConditionsAndMapItem any `json:",inline"`
	JSON                                                                                   struct {
		OfString                                                                               respjson.Field
		OfFloat                                                                                respjson.Field
		OfBool                                                                                 respjson.Field
		OfAnyArray                                                                             respjson.Field
		OfAudienceUpdateResponseEventPerformedLogicEventPerformedConditionConditionsAndMapItem respjson.Field
		raw                                                                                    string
	} `json:"-"`
}

func (u AudienceUpdateResponseEventPerformedLogicEventPerformedConditionConditionsAndUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceUpdateResponseEventPerformedLogicEventPerformedConditionConditionsAndUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceUpdateResponseEventPerformedLogicEventPerformedConditionConditionsAndUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceUpdateResponseEventPerformedLogicEventPerformedConditionConditionsAndUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceUpdateResponseEventPerformedLogicEventPerformedConditionConditionsAndUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u AudienceUpdateResponseEventPerformedLogicEventPerformedConditionConditionsAndUnion) RawJSON() string {
	return u.JSON.raw
}

func (r *AudienceUpdateResponseEventPerformedLogicEventPerformedConditionConditionsAndUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AudienceUpdateResponseEventPerformedLogicEventPerformedConditionConditionsCondition struct {
	// Comparison verb in PascalCase. Equality/text: `Is`, `IsNot`, `Contains`,
	// `DoesNotContain`, `StartsWith`, `EndsWith`. Truthiness/nullability: `IsFalsy`,
	// `IsTruthy`, `IsNull`, `IsNotNull`, `IsUndefined`, `IsNotUndefined`, `IsTrue`,
	// `IsFalse`. Numeric: `IsGreaterThan`, `IsGreaterThanOrEqual`, `IsLessThan`,
	// `IsLessThanOrEqual`. Set membership: `IsIn`, `IsNotIn`, `IsFoundIn`,
	// `IsNotFoundIn`. Date: `IsBefore`, `IsAfter`, `IsBetween`, `IsOnOrBefore`,
	// `IsOnOrAfter`. Regex: `MatchesRegex`, `MatchesRegexIgnoreCase`,
	// `DoesNotMatchRegex`, `DoesNotMatchRegexIgnoreCase`.
	//
	// Any of "Is", "IsNot", "Contains", "DoesNotContain", "StartsWith", "EndsWith",
	// "IsFalsy", "IsTruthy", "IsNull", "IsNotNull", "IsUndefined", "IsNotUndefined",
	// "IsGreaterThan", "IsGreaterThanOrEqual", "IsLessThan", "IsLessThanOrEqual",
	// "IsIn", "IsNotIn", "IsFoundIn", "IsNotFoundIn", "IsTrue", "IsFalse", "IsBefore",
	// "IsAfter", "IsBetween", "IsOnOrBefore", "IsOnOrAfter", "MatchesRegex",
	// "MatchesRegexIgnoreCase", "DoesNotMatchRegex", "DoesNotMatchRegexIgnoreCase".
	Operator string `json:"operator" api:"required"`
	// Use a path starting with `$visitor.` for visitors or `$event.` for event
	// conditions. The leading `$` is required.
	Property string `json:"property" api:"required"`
	// String compared against the resolved property. Operators that take no value
	// (`IsFalsy`, `IsTruthy`, `IsNull`, `IsNotNull`, `IsUndefined`, `IsNotUndefined`,
	// `IsTrue`, `IsFalse`) ignore this field — send `""`.
	Value string `json:"value" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Operator    respjson.Field
		Property    respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AudienceUpdateResponseEventPerformedLogicEventPerformedConditionConditionsCondition) RawJSON() string {
	return r.JSON.raw
}
func (r *AudienceUpdateResponseEventPerformedLogicEventPerformedConditionConditionsCondition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// AudienceUpdateResponseEventPerformedLogicEventPerformedConditionConditionsNotUnion
// contains all possible properties and values from [string], [float64], [bool],
// [[]any], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfAudienceUpdateResponseEventPerformedLogicEventPerformedConditionConditionsNotMapItem]
type AudienceUpdateResponseEventPerformedLogicEventPerformedConditionConditionsNotUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfAudienceUpdateResponseEventPerformedLogicEventPerformedConditionConditionsNotMapItem any `json:",inline"`
	JSON                                                                                   struct {
		OfString                                                                               respjson.Field
		OfFloat                                                                                respjson.Field
		OfBool                                                                                 respjson.Field
		OfAnyArray                                                                             respjson.Field
		OfAudienceUpdateResponseEventPerformedLogicEventPerformedConditionConditionsNotMapItem respjson.Field
		raw                                                                                    string
	} `json:"-"`
}

func (u AudienceUpdateResponseEventPerformedLogicEventPerformedConditionConditionsNotUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceUpdateResponseEventPerformedLogicEventPerformedConditionConditionsNotUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceUpdateResponseEventPerformedLogicEventPerformedConditionConditionsNotUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceUpdateResponseEventPerformedLogicEventPerformedConditionConditionsNotUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceUpdateResponseEventPerformedLogicEventPerformedConditionConditionsNotUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u AudienceUpdateResponseEventPerformedLogicEventPerformedConditionConditionsNotUnion) RawJSON() string {
	return u.JSON.raw
}

func (r *AudienceUpdateResponseEventPerformedLogicEventPerformedConditionConditionsNotUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// AudienceUpdateResponseEventPerformedLogicEventPerformedConditionConditionsOrUnion
// contains all possible properties and values from [string], [float64], [bool],
// [[]any], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfAudienceUpdateResponseEventPerformedLogicEventPerformedConditionConditionsOrMapItem]
type AudienceUpdateResponseEventPerformedLogicEventPerformedConditionConditionsOrUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfAudienceUpdateResponseEventPerformedLogicEventPerformedConditionConditionsOrMapItem any `json:",inline"`
	JSON                                                                                  struct {
		OfString                                                                              respjson.Field
		OfFloat                                                                               respjson.Field
		OfBool                                                                                respjson.Field
		OfAnyArray                                                                            respjson.Field
		OfAudienceUpdateResponseEventPerformedLogicEventPerformedConditionConditionsOrMapItem respjson.Field
		raw                                                                                   string
	} `json:"-"`
}

func (u AudienceUpdateResponseEventPerformedLogicEventPerformedConditionConditionsOrUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceUpdateResponseEventPerformedLogicEventPerformedConditionConditionsOrUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceUpdateResponseEventPerformedLogicEventPerformedConditionConditionsOrUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceUpdateResponseEventPerformedLogicEventPerformedConditionConditionsOrUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceUpdateResponseEventPerformedLogicEventPerformedConditionConditionsOrUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u AudienceUpdateResponseEventPerformedLogicEventPerformedConditionConditionsOrUnion) RawJSON() string {
	return u.JSON.raw
}

func (r *AudienceUpdateResponseEventPerformedLogicEventPerformedConditionConditionsOrUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// AudienceUpdateResponseEventPerformedLogicNotUnion contains all possible
// properties and values from [string], [float64], [bool], [[]any],
// [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfAudienceUpdateResponseEventPerformedLogicNotMapItem]
type AudienceUpdateResponseEventPerformedLogicNotUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfAudienceUpdateResponseEventPerformedLogicNotMapItem any `json:",inline"`
	JSON                                                  struct {
		OfString                                              respjson.Field
		OfFloat                                               respjson.Field
		OfBool                                                respjson.Field
		OfAnyArray                                            respjson.Field
		OfAudienceUpdateResponseEventPerformedLogicNotMapItem respjson.Field
		raw                                                   string
	} `json:"-"`
}

func (u AudienceUpdateResponseEventPerformedLogicNotUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceUpdateResponseEventPerformedLogicNotUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceUpdateResponseEventPerformedLogicNotUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceUpdateResponseEventPerformedLogicNotUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceUpdateResponseEventPerformedLogicNotUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u AudienceUpdateResponseEventPerformedLogicNotUnion) RawJSON() string { return u.JSON.raw }

func (r *AudienceUpdateResponseEventPerformedLogicNotUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// AudienceUpdateResponseEventPerformedLogicOrUnion contains all possible
// properties and values from [string], [float64], [bool], [[]any],
// [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfAudienceUpdateResponseEventPerformedLogicOrMapItem]
type AudienceUpdateResponseEventPerformedLogicOrUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfAudienceUpdateResponseEventPerformedLogicOrMapItem any `json:",inline"`
	JSON                                                 struct {
		OfString                                             respjson.Field
		OfFloat                                              respjson.Field
		OfBool                                               respjson.Field
		OfAnyArray                                           respjson.Field
		OfAudienceUpdateResponseEventPerformedLogicOrMapItem respjson.Field
		raw                                                  string
	} `json:"-"`
}

func (u AudienceUpdateResponseEventPerformedLogicOrUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceUpdateResponseEventPerformedLogicOrUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceUpdateResponseEventPerformedLogicOrUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceUpdateResponseEventPerformedLogicOrUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceUpdateResponseEventPerformedLogicOrUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u AudienceUpdateResponseEventPerformedLogicOrUnion) RawJSON() string { return u.JSON.raw }

func (r *AudienceUpdateResponseEventPerformedLogicOrUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Acceptance of the data-sharing terms in the dashboard. Null until a person
// accepts them, and again after the last destination is removed.
type AudienceUpdateResponseSyncAcknowledgement struct {
	AcknowledgedAt string `json:"acknowledgedAt" api:"required"`
	// Version of the terms that was accepted.
	CopyVersion string `json:"copyVersion" api:"required"`
	// Destinations selected when the terms were accepted.
	DestinationIDs []string `json:"destinationIds" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AcknowledgedAt respjson.Field
		CopyVersion    respjson.Field
		DestinationIDs respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AudienceUpdateResponseSyncAcknowledgement) RawJSON() string { return r.JSON.raw }
func (r *AudienceUpdateResponseSyncAcknowledgement) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Conditions on the visitor. A node holds a `condition` or combines other nodes
// with `AND`, `OR`, or `NOT`. Example:
// `{ "AND": [{ "condition": { "property": "$visitor.state", "operator": "Is", "value": "CA" } }, { "condition": { "property": "$visitor.email", "operator": "IsNotNull", "value": "" } }] }`.
// `property` is a `$visitor.*` path; a custom visitor property is
// `$visitor.custom_properties.<name>`. `IsIn` and `IsNotIn` take a comma-separated
// `value`; `IsBetween` takes two dates separated by `|`. At most 4 levels deep.
type AudienceUpdateResponseVisitorLogic struct {
	// All child nodes must match. Each child is itself a logic node (leaf `condition`
	// or combinator).
	And       []map[string]AudienceUpdateResponseVisitorLogicAndUnion `json:"AND" api:"nullable"`
	Condition AudienceUpdateResponseVisitorLogicCondition             `json:"condition" api:"nullable"`
	// Negates a single child logic node.
	Not map[string]AudienceUpdateResponseVisitorLogicNotUnion `json:"NOT" api:"nullable"`
	// Any child node must match. Each child is itself a logic node (leaf `condition`
	// or combinator).
	Or []map[string]AudienceUpdateResponseVisitorLogicOrUnion `json:"OR" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		And         respjson.Field
		Condition   respjson.Field
		Not         respjson.Field
		Or          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AudienceUpdateResponseVisitorLogic) RawJSON() string { return r.JSON.raw }
func (r *AudienceUpdateResponseVisitorLogic) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// AudienceUpdateResponseVisitorLogicAndUnion contains all possible properties and
// values from [string], [float64], [bool], [[]any], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfAudienceUpdateResponseVisitorLogicAndMapItem]
type AudienceUpdateResponseVisitorLogicAndUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfAudienceUpdateResponseVisitorLogicAndMapItem any `json:",inline"`
	JSON                                           struct {
		OfString                                       respjson.Field
		OfFloat                                        respjson.Field
		OfBool                                         respjson.Field
		OfAnyArray                                     respjson.Field
		OfAudienceUpdateResponseVisitorLogicAndMapItem respjson.Field
		raw                                            string
	} `json:"-"`
}

func (u AudienceUpdateResponseVisitorLogicAndUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceUpdateResponseVisitorLogicAndUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceUpdateResponseVisitorLogicAndUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceUpdateResponseVisitorLogicAndUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceUpdateResponseVisitorLogicAndUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u AudienceUpdateResponseVisitorLogicAndUnion) RawJSON() string { return u.JSON.raw }

func (r *AudienceUpdateResponseVisitorLogicAndUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AudienceUpdateResponseVisitorLogicCondition struct {
	// Comparison verb in PascalCase. Equality/text: `Is`, `IsNot`, `Contains`,
	// `DoesNotContain`, `StartsWith`, `EndsWith`. Truthiness/nullability: `IsFalsy`,
	// `IsTruthy`, `IsNull`, `IsNotNull`, `IsUndefined`, `IsNotUndefined`, `IsTrue`,
	// `IsFalse`. Numeric: `IsGreaterThan`, `IsGreaterThanOrEqual`, `IsLessThan`,
	// `IsLessThanOrEqual`. Set membership: `IsIn`, `IsNotIn`, `IsFoundIn`,
	// `IsNotFoundIn`. Date: `IsBefore`, `IsAfter`, `IsBetween`, `IsOnOrBefore`,
	// `IsOnOrAfter`. Regex: `MatchesRegex`, `MatchesRegexIgnoreCase`,
	// `DoesNotMatchRegex`, `DoesNotMatchRegexIgnoreCase`.
	//
	// Any of "Is", "IsNot", "Contains", "DoesNotContain", "StartsWith", "EndsWith",
	// "IsFalsy", "IsTruthy", "IsNull", "IsNotNull", "IsUndefined", "IsNotUndefined",
	// "IsGreaterThan", "IsGreaterThanOrEqual", "IsLessThan", "IsLessThanOrEqual",
	// "IsIn", "IsNotIn", "IsFoundIn", "IsNotFoundIn", "IsTrue", "IsFalse", "IsBefore",
	// "IsAfter", "IsBetween", "IsOnOrBefore", "IsOnOrAfter", "MatchesRegex",
	// "MatchesRegexIgnoreCase", "DoesNotMatchRegex", "DoesNotMatchRegexIgnoreCase".
	Operator string `json:"operator" api:"required"`
	// Use a path starting with `$visitor.` for visitors or `$event.` for event
	// conditions. The leading `$` is required.
	Property string `json:"property" api:"required"`
	// String compared against the resolved property. Operators that take no value
	// (`IsFalsy`, `IsTruthy`, `IsNull`, `IsNotNull`, `IsUndefined`, `IsNotUndefined`,
	// `IsTrue`, `IsFalse`) ignore this field — send `""`.
	Value string `json:"value" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Operator    respjson.Field
		Property    respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AudienceUpdateResponseVisitorLogicCondition) RawJSON() string { return r.JSON.raw }
func (r *AudienceUpdateResponseVisitorLogicCondition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// AudienceUpdateResponseVisitorLogicNotUnion contains all possible properties and
// values from [string], [float64], [bool], [[]any], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfAudienceUpdateResponseVisitorLogicNotMapItem]
type AudienceUpdateResponseVisitorLogicNotUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfAudienceUpdateResponseVisitorLogicNotMapItem any `json:",inline"`
	JSON                                           struct {
		OfString                                       respjson.Field
		OfFloat                                        respjson.Field
		OfBool                                         respjson.Field
		OfAnyArray                                     respjson.Field
		OfAudienceUpdateResponseVisitorLogicNotMapItem respjson.Field
		raw                                            string
	} `json:"-"`
}

func (u AudienceUpdateResponseVisitorLogicNotUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceUpdateResponseVisitorLogicNotUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceUpdateResponseVisitorLogicNotUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceUpdateResponseVisitorLogicNotUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceUpdateResponseVisitorLogicNotUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u AudienceUpdateResponseVisitorLogicNotUnion) RawJSON() string { return u.JSON.raw }

func (r *AudienceUpdateResponseVisitorLogicNotUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// AudienceUpdateResponseVisitorLogicOrUnion contains all possible properties and
// values from [string], [float64], [bool], [[]any], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfAudienceUpdateResponseVisitorLogicOrMapItem]
type AudienceUpdateResponseVisitorLogicOrUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfAudienceUpdateResponseVisitorLogicOrMapItem any `json:",inline"`
	JSON                                          struct {
		OfString                                      respjson.Field
		OfFloat                                       respjson.Field
		OfBool                                        respjson.Field
		OfAnyArray                                    respjson.Field
		OfAudienceUpdateResponseVisitorLogicOrMapItem respjson.Field
		raw                                           string
	} `json:"-"`
}

func (u AudienceUpdateResponseVisitorLogicOrUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceUpdateResponseVisitorLogicOrUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceUpdateResponseVisitorLogicOrUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceUpdateResponseVisitorLogicOrUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceUpdateResponseVisitorLogicOrUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u AudienceUpdateResponseVisitorLogicOrUnion) RawJSON() string { return u.JSON.raw }

func (r *AudienceUpdateResponseVisitorLogicOrUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AudienceDeleteResponse struct {
	ID string `json:"id" api:"required"`
	// Any of true.
	Deleted bool `json:"deleted" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Deleted     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AudienceDeleteResponse) RawJSON() string { return r.JSON.raw }
func (r *AudienceDeleteResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AudienceDuplicateResponse struct {
	ID        string `json:"id" api:"required"`
	CreatedAt string `json:"createdAt" api:"required"`
	// Internal name. Never sent to a destination.
	Name string `json:"name" api:"required"`
	// Conditions on events the visitor performed. A node holds an
	// `eventPerformedCondition` or combines other nodes with `AND`, `OR`, or `NOT`.
	// Example, purchased at least twice in 30 days:
	// `{ "eventPerformedCondition": { "eventName": "purchase", "countOperator": "GreaterThanOrEqual", "count": 2, "inLastDays": 30 } }`.
	// At most 3 levels deep.
	EventPerformedLogic AudienceDuplicateResponseEventPerformedLogic `json:"eventPerformedLogic" api:"nullable"`
	// The only name ad platforms and CSV files see. Must be unique among your
	// audiences after formatting for destinations. Names are lowercased, spaces become
	// hyphens, and underscores are preserved. Sync requires Latin letters or digits.
	// The formatted name can be up to 255 characters. Avoid names that reveal who is
	// in the audience.
	ExportName string `json:"exportName" api:"nullable"`
	// Acceptance of the data-sharing terms in the dashboard. Null until a person
	// accepts them, and again after the last destination is removed.
	SyncAcknowledgement AudienceDuplicateResponseSyncAcknowledgement `json:"syncAcknowledgement" api:"nullable"`
	// Audience destinations that receive this audience once a day.
	SyncDestinationIDs []string `json:"syncDestinationIds" api:"nullable"`
	UpdatedAt          string   `json:"updatedAt" api:"nullable"`
	// Conditions on the visitor. A node holds a `condition` or combines other nodes
	// with `AND`, `OR`, or `NOT`. Example:
	// `{ "AND": [{ "condition": { "property": "$visitor.state", "operator": "Is", "value": "CA" } }, { "condition": { "property": "$visitor.email", "operator": "IsNotNull", "value": "" } }] }`.
	// `property` is a `$visitor.*` path; a custom visitor property is
	// `$visitor.custom_properties.<name>`. `IsIn` and `IsNotIn` take a comma-separated
	// `value`; `IsBetween` takes two dates separated by `|`. At most 4 levels deep.
	VisitorLogic AudienceDuplicateResponseVisitorLogic `json:"visitorLogic" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                  respjson.Field
		CreatedAt           respjson.Field
		Name                respjson.Field
		EventPerformedLogic respjson.Field
		ExportName          respjson.Field
		SyncAcknowledgement respjson.Field
		SyncDestinationIDs  respjson.Field
		UpdatedAt           respjson.Field
		VisitorLogic        respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AudienceDuplicateResponse) RawJSON() string { return r.JSON.raw }
func (r *AudienceDuplicateResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Conditions on events the visitor performed. A node holds an
// `eventPerformedCondition` or combines other nodes with `AND`, `OR`, or `NOT`.
// Example, purchased at least twice in 30 days:
// `{ "eventPerformedCondition": { "eventName": "purchase", "countOperator": "GreaterThanOrEqual", "count": 2, "inLastDays": 30 } }`.
// At most 3 levels deep.
type AudienceDuplicateResponseEventPerformedLogic struct {
	// All child nodes must match.
	And                     []map[string]AudienceDuplicateResponseEventPerformedLogicAndUnion   `json:"AND" api:"nullable"`
	EventPerformedCondition AudienceDuplicateResponseEventPerformedLogicEventPerformedCondition `json:"eventPerformedCondition" api:"nullable"`
	// Negates a single child node.
	Not map[string]AudienceDuplicateResponseEventPerformedLogicNotUnion `json:"NOT" api:"nullable"`
	// Any child node must match.
	Or []map[string]AudienceDuplicateResponseEventPerformedLogicOrUnion `json:"OR" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		And                     respjson.Field
		EventPerformedCondition respjson.Field
		Not                     respjson.Field
		Or                      respjson.Field
		ExtraFields             map[string]respjson.Field
		raw                     string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AudienceDuplicateResponseEventPerformedLogic) RawJSON() string { return r.JSON.raw }
func (r *AudienceDuplicateResponseEventPerformedLogic) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// AudienceDuplicateResponseEventPerformedLogicAndUnion contains all possible
// properties and values from [string], [float64], [bool], [[]any],
// [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfAudienceDuplicateResponseEventPerformedLogicAndMapItem]
type AudienceDuplicateResponseEventPerformedLogicAndUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfAudienceDuplicateResponseEventPerformedLogicAndMapItem any `json:",inline"`
	JSON                                                     struct {
		OfString                                                 respjson.Field
		OfFloat                                                  respjson.Field
		OfBool                                                   respjson.Field
		OfAnyArray                                               respjson.Field
		OfAudienceDuplicateResponseEventPerformedLogicAndMapItem respjson.Field
		raw                                                      string
	} `json:"-"`
}

func (u AudienceDuplicateResponseEventPerformedLogicAndUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceDuplicateResponseEventPerformedLogicAndUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceDuplicateResponseEventPerformedLogicAndUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceDuplicateResponseEventPerformedLogicAndUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceDuplicateResponseEventPerformedLogicAndUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u AudienceDuplicateResponseEventPerformedLogicAndUnion) RawJSON() string { return u.JSON.raw }

func (r *AudienceDuplicateResponseEventPerformedLogicAndUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AudienceDuplicateResponseEventPerformedLogicEventPerformedCondition struct {
	// Number of matching events to compare against.
	Count int64 `json:"count" api:"required"`
	// How the number of matching events is compared.
	//
	// Any of "Is", "IsNot", "GreaterThan", "GreaterThanOrEqual", "LessThan",
	// "LessThanOrEqual".
	CountOperator string `json:"countOperator" api:"required"`
	// Event name to count, as listed by `GET /rest/v1/allowed-events`.
	EventName string `json:"eventName" api:"required"`
	// Conditions an event must meet to be counted, in the same shape as `visitorLogic`
	// but with `$event.*` properties, such as `$event.event_properties.value`.
	Conditions AudienceDuplicateResponseEventPerformedLogicEventPerformedConditionConditions `json:"conditions" api:"nullable"`
	// Count only events from the last N days. Null or omitted counts all events.
	InLastDays int64 `json:"inLastDays" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Count         respjson.Field
		CountOperator respjson.Field
		EventName     respjson.Field
		Conditions    respjson.Field
		InLastDays    respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AudienceDuplicateResponseEventPerformedLogicEventPerformedCondition) RawJSON() string {
	return r.JSON.raw
}
func (r *AudienceDuplicateResponseEventPerformedLogicEventPerformedCondition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Conditions an event must meet to be counted, in the same shape as `visitorLogic`
// but with `$event.*` properties, such as `$event.event_properties.value`.
type AudienceDuplicateResponseEventPerformedLogicEventPerformedConditionConditions struct {
	// All child nodes must match. Each child is itself a logic node (leaf `condition`
	// or combinator).
	And       []map[string]AudienceDuplicateResponseEventPerformedLogicEventPerformedConditionConditionsAndUnion `json:"AND" api:"nullable"`
	Condition AudienceDuplicateResponseEventPerformedLogicEventPerformedConditionConditionsCondition             `json:"condition" api:"nullable"`
	// Negates a single child logic node.
	Not map[string]AudienceDuplicateResponseEventPerformedLogicEventPerformedConditionConditionsNotUnion `json:"NOT" api:"nullable"`
	// Any child node must match. Each child is itself a logic node (leaf `condition`
	// or combinator).
	Or []map[string]AudienceDuplicateResponseEventPerformedLogicEventPerformedConditionConditionsOrUnion `json:"OR" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		And         respjson.Field
		Condition   respjson.Field
		Not         respjson.Field
		Or          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AudienceDuplicateResponseEventPerformedLogicEventPerformedConditionConditions) RawJSON() string {
	return r.JSON.raw
}
func (r *AudienceDuplicateResponseEventPerformedLogicEventPerformedConditionConditions) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// AudienceDuplicateResponseEventPerformedLogicEventPerformedConditionConditionsAndUnion
// contains all possible properties and values from [string], [float64], [bool],
// [[]any], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfAudienceDuplicateResponseEventPerformedLogicEventPerformedConditionConditionsAndMapItem]
type AudienceDuplicateResponseEventPerformedLogicEventPerformedConditionConditionsAndUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfAudienceDuplicateResponseEventPerformedLogicEventPerformedConditionConditionsAndMapItem any `json:",inline"`
	JSON                                                                                      struct {
		OfString                                                                                  respjson.Field
		OfFloat                                                                                   respjson.Field
		OfBool                                                                                    respjson.Field
		OfAnyArray                                                                                respjson.Field
		OfAudienceDuplicateResponseEventPerformedLogicEventPerformedConditionConditionsAndMapItem respjson.Field
		raw                                                                                       string
	} `json:"-"`
}

func (u AudienceDuplicateResponseEventPerformedLogicEventPerformedConditionConditionsAndUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceDuplicateResponseEventPerformedLogicEventPerformedConditionConditionsAndUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceDuplicateResponseEventPerformedLogicEventPerformedConditionConditionsAndUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceDuplicateResponseEventPerformedLogicEventPerformedConditionConditionsAndUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceDuplicateResponseEventPerformedLogicEventPerformedConditionConditionsAndUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u AudienceDuplicateResponseEventPerformedLogicEventPerformedConditionConditionsAndUnion) RawJSON() string {
	return u.JSON.raw
}

func (r *AudienceDuplicateResponseEventPerformedLogicEventPerformedConditionConditionsAndUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AudienceDuplicateResponseEventPerformedLogicEventPerformedConditionConditionsCondition struct {
	// Comparison verb in PascalCase. Equality/text: `Is`, `IsNot`, `Contains`,
	// `DoesNotContain`, `StartsWith`, `EndsWith`. Truthiness/nullability: `IsFalsy`,
	// `IsTruthy`, `IsNull`, `IsNotNull`, `IsUndefined`, `IsNotUndefined`, `IsTrue`,
	// `IsFalse`. Numeric: `IsGreaterThan`, `IsGreaterThanOrEqual`, `IsLessThan`,
	// `IsLessThanOrEqual`. Set membership: `IsIn`, `IsNotIn`, `IsFoundIn`,
	// `IsNotFoundIn`. Date: `IsBefore`, `IsAfter`, `IsBetween`, `IsOnOrBefore`,
	// `IsOnOrAfter`. Regex: `MatchesRegex`, `MatchesRegexIgnoreCase`,
	// `DoesNotMatchRegex`, `DoesNotMatchRegexIgnoreCase`.
	//
	// Any of "Is", "IsNot", "Contains", "DoesNotContain", "StartsWith", "EndsWith",
	// "IsFalsy", "IsTruthy", "IsNull", "IsNotNull", "IsUndefined", "IsNotUndefined",
	// "IsGreaterThan", "IsGreaterThanOrEqual", "IsLessThan", "IsLessThanOrEqual",
	// "IsIn", "IsNotIn", "IsFoundIn", "IsNotFoundIn", "IsTrue", "IsFalse", "IsBefore",
	// "IsAfter", "IsBetween", "IsOnOrBefore", "IsOnOrAfter", "MatchesRegex",
	// "MatchesRegexIgnoreCase", "DoesNotMatchRegex", "DoesNotMatchRegexIgnoreCase".
	Operator string `json:"operator" api:"required"`
	// Use a path starting with `$visitor.` for visitors or `$event.` for event
	// conditions. The leading `$` is required.
	Property string `json:"property" api:"required"`
	// String compared against the resolved property. Operators that take no value
	// (`IsFalsy`, `IsTruthy`, `IsNull`, `IsNotNull`, `IsUndefined`, `IsNotUndefined`,
	// `IsTrue`, `IsFalse`) ignore this field — send `""`.
	Value string `json:"value" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Operator    respjson.Field
		Property    respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AudienceDuplicateResponseEventPerformedLogicEventPerformedConditionConditionsCondition) RawJSON() string {
	return r.JSON.raw
}
func (r *AudienceDuplicateResponseEventPerformedLogicEventPerformedConditionConditionsCondition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// AudienceDuplicateResponseEventPerformedLogicEventPerformedConditionConditionsNotUnion
// contains all possible properties and values from [string], [float64], [bool],
// [[]any], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfAudienceDuplicateResponseEventPerformedLogicEventPerformedConditionConditionsNotMapItem]
type AudienceDuplicateResponseEventPerformedLogicEventPerformedConditionConditionsNotUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfAudienceDuplicateResponseEventPerformedLogicEventPerformedConditionConditionsNotMapItem any `json:",inline"`
	JSON                                                                                      struct {
		OfString                                                                                  respjson.Field
		OfFloat                                                                                   respjson.Field
		OfBool                                                                                    respjson.Field
		OfAnyArray                                                                                respjson.Field
		OfAudienceDuplicateResponseEventPerformedLogicEventPerformedConditionConditionsNotMapItem respjson.Field
		raw                                                                                       string
	} `json:"-"`
}

func (u AudienceDuplicateResponseEventPerformedLogicEventPerformedConditionConditionsNotUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceDuplicateResponseEventPerformedLogicEventPerformedConditionConditionsNotUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceDuplicateResponseEventPerformedLogicEventPerformedConditionConditionsNotUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceDuplicateResponseEventPerformedLogicEventPerformedConditionConditionsNotUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceDuplicateResponseEventPerformedLogicEventPerformedConditionConditionsNotUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u AudienceDuplicateResponseEventPerformedLogicEventPerformedConditionConditionsNotUnion) RawJSON() string {
	return u.JSON.raw
}

func (r *AudienceDuplicateResponseEventPerformedLogicEventPerformedConditionConditionsNotUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// AudienceDuplicateResponseEventPerformedLogicEventPerformedConditionConditionsOrUnion
// contains all possible properties and values from [string], [float64], [bool],
// [[]any], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfAudienceDuplicateResponseEventPerformedLogicEventPerformedConditionConditionsOrMapItem]
type AudienceDuplicateResponseEventPerformedLogicEventPerformedConditionConditionsOrUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfAudienceDuplicateResponseEventPerformedLogicEventPerformedConditionConditionsOrMapItem any `json:",inline"`
	JSON                                                                                     struct {
		OfString                                                                                 respjson.Field
		OfFloat                                                                                  respjson.Field
		OfBool                                                                                   respjson.Field
		OfAnyArray                                                                               respjson.Field
		OfAudienceDuplicateResponseEventPerformedLogicEventPerformedConditionConditionsOrMapItem respjson.Field
		raw                                                                                      string
	} `json:"-"`
}

func (u AudienceDuplicateResponseEventPerformedLogicEventPerformedConditionConditionsOrUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceDuplicateResponseEventPerformedLogicEventPerformedConditionConditionsOrUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceDuplicateResponseEventPerformedLogicEventPerformedConditionConditionsOrUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceDuplicateResponseEventPerformedLogicEventPerformedConditionConditionsOrUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceDuplicateResponseEventPerformedLogicEventPerformedConditionConditionsOrUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u AudienceDuplicateResponseEventPerformedLogicEventPerformedConditionConditionsOrUnion) RawJSON() string {
	return u.JSON.raw
}

func (r *AudienceDuplicateResponseEventPerformedLogicEventPerformedConditionConditionsOrUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// AudienceDuplicateResponseEventPerformedLogicNotUnion contains all possible
// properties and values from [string], [float64], [bool], [[]any],
// [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfAudienceDuplicateResponseEventPerformedLogicNotMapItem]
type AudienceDuplicateResponseEventPerformedLogicNotUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfAudienceDuplicateResponseEventPerformedLogicNotMapItem any `json:",inline"`
	JSON                                                     struct {
		OfString                                                 respjson.Field
		OfFloat                                                  respjson.Field
		OfBool                                                   respjson.Field
		OfAnyArray                                               respjson.Field
		OfAudienceDuplicateResponseEventPerformedLogicNotMapItem respjson.Field
		raw                                                      string
	} `json:"-"`
}

func (u AudienceDuplicateResponseEventPerformedLogicNotUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceDuplicateResponseEventPerformedLogicNotUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceDuplicateResponseEventPerformedLogicNotUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceDuplicateResponseEventPerformedLogicNotUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceDuplicateResponseEventPerformedLogicNotUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u AudienceDuplicateResponseEventPerformedLogicNotUnion) RawJSON() string { return u.JSON.raw }

func (r *AudienceDuplicateResponseEventPerformedLogicNotUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// AudienceDuplicateResponseEventPerformedLogicOrUnion contains all possible
// properties and values from [string], [float64], [bool], [[]any],
// [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfAudienceDuplicateResponseEventPerformedLogicOrMapItem]
type AudienceDuplicateResponseEventPerformedLogicOrUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfAudienceDuplicateResponseEventPerformedLogicOrMapItem any `json:",inline"`
	JSON                                                    struct {
		OfString                                                respjson.Field
		OfFloat                                                 respjson.Field
		OfBool                                                  respjson.Field
		OfAnyArray                                              respjson.Field
		OfAudienceDuplicateResponseEventPerformedLogicOrMapItem respjson.Field
		raw                                                     string
	} `json:"-"`
}

func (u AudienceDuplicateResponseEventPerformedLogicOrUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceDuplicateResponseEventPerformedLogicOrUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceDuplicateResponseEventPerformedLogicOrUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceDuplicateResponseEventPerformedLogicOrUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceDuplicateResponseEventPerformedLogicOrUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u AudienceDuplicateResponseEventPerformedLogicOrUnion) RawJSON() string { return u.JSON.raw }

func (r *AudienceDuplicateResponseEventPerformedLogicOrUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Acceptance of the data-sharing terms in the dashboard. Null until a person
// accepts them, and again after the last destination is removed.
type AudienceDuplicateResponseSyncAcknowledgement struct {
	AcknowledgedAt string `json:"acknowledgedAt" api:"required"`
	// Version of the terms that was accepted.
	CopyVersion string `json:"copyVersion" api:"required"`
	// Destinations selected when the terms were accepted.
	DestinationIDs []string `json:"destinationIds" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AcknowledgedAt respjson.Field
		CopyVersion    respjson.Field
		DestinationIDs respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AudienceDuplicateResponseSyncAcknowledgement) RawJSON() string { return r.JSON.raw }
func (r *AudienceDuplicateResponseSyncAcknowledgement) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Conditions on the visitor. A node holds a `condition` or combines other nodes
// with `AND`, `OR`, or `NOT`. Example:
// `{ "AND": [{ "condition": { "property": "$visitor.state", "operator": "Is", "value": "CA" } }, { "condition": { "property": "$visitor.email", "operator": "IsNotNull", "value": "" } }] }`.
// `property` is a `$visitor.*` path; a custom visitor property is
// `$visitor.custom_properties.<name>`. `IsIn` and `IsNotIn` take a comma-separated
// `value`; `IsBetween` takes two dates separated by `|`. At most 4 levels deep.
type AudienceDuplicateResponseVisitorLogic struct {
	// All child nodes must match. Each child is itself a logic node (leaf `condition`
	// or combinator).
	And       []map[string]AudienceDuplicateResponseVisitorLogicAndUnion `json:"AND" api:"nullable"`
	Condition AudienceDuplicateResponseVisitorLogicCondition             `json:"condition" api:"nullable"`
	// Negates a single child logic node.
	Not map[string]AudienceDuplicateResponseVisitorLogicNotUnion `json:"NOT" api:"nullable"`
	// Any child node must match. Each child is itself a logic node (leaf `condition`
	// or combinator).
	Or []map[string]AudienceDuplicateResponseVisitorLogicOrUnion `json:"OR" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		And         respjson.Field
		Condition   respjson.Field
		Not         respjson.Field
		Or          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AudienceDuplicateResponseVisitorLogic) RawJSON() string { return r.JSON.raw }
func (r *AudienceDuplicateResponseVisitorLogic) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// AudienceDuplicateResponseVisitorLogicAndUnion contains all possible properties
// and values from [string], [float64], [bool], [[]any], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfAudienceDuplicateResponseVisitorLogicAndMapItem]
type AudienceDuplicateResponseVisitorLogicAndUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfAudienceDuplicateResponseVisitorLogicAndMapItem any `json:",inline"`
	JSON                                              struct {
		OfString                                          respjson.Field
		OfFloat                                           respjson.Field
		OfBool                                            respjson.Field
		OfAnyArray                                        respjson.Field
		OfAudienceDuplicateResponseVisitorLogicAndMapItem respjson.Field
		raw                                               string
	} `json:"-"`
}

func (u AudienceDuplicateResponseVisitorLogicAndUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceDuplicateResponseVisitorLogicAndUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceDuplicateResponseVisitorLogicAndUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceDuplicateResponseVisitorLogicAndUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceDuplicateResponseVisitorLogicAndUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u AudienceDuplicateResponseVisitorLogicAndUnion) RawJSON() string { return u.JSON.raw }

func (r *AudienceDuplicateResponseVisitorLogicAndUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AudienceDuplicateResponseVisitorLogicCondition struct {
	// Comparison verb in PascalCase. Equality/text: `Is`, `IsNot`, `Contains`,
	// `DoesNotContain`, `StartsWith`, `EndsWith`. Truthiness/nullability: `IsFalsy`,
	// `IsTruthy`, `IsNull`, `IsNotNull`, `IsUndefined`, `IsNotUndefined`, `IsTrue`,
	// `IsFalse`. Numeric: `IsGreaterThan`, `IsGreaterThanOrEqual`, `IsLessThan`,
	// `IsLessThanOrEqual`. Set membership: `IsIn`, `IsNotIn`, `IsFoundIn`,
	// `IsNotFoundIn`. Date: `IsBefore`, `IsAfter`, `IsBetween`, `IsOnOrBefore`,
	// `IsOnOrAfter`. Regex: `MatchesRegex`, `MatchesRegexIgnoreCase`,
	// `DoesNotMatchRegex`, `DoesNotMatchRegexIgnoreCase`.
	//
	// Any of "Is", "IsNot", "Contains", "DoesNotContain", "StartsWith", "EndsWith",
	// "IsFalsy", "IsTruthy", "IsNull", "IsNotNull", "IsUndefined", "IsNotUndefined",
	// "IsGreaterThan", "IsGreaterThanOrEqual", "IsLessThan", "IsLessThanOrEqual",
	// "IsIn", "IsNotIn", "IsFoundIn", "IsNotFoundIn", "IsTrue", "IsFalse", "IsBefore",
	// "IsAfter", "IsBetween", "IsOnOrBefore", "IsOnOrAfter", "MatchesRegex",
	// "MatchesRegexIgnoreCase", "DoesNotMatchRegex", "DoesNotMatchRegexIgnoreCase".
	Operator string `json:"operator" api:"required"`
	// Use a path starting with `$visitor.` for visitors or `$event.` for event
	// conditions. The leading `$` is required.
	Property string `json:"property" api:"required"`
	// String compared against the resolved property. Operators that take no value
	// (`IsFalsy`, `IsTruthy`, `IsNull`, `IsNotNull`, `IsUndefined`, `IsNotUndefined`,
	// `IsTrue`, `IsFalse`) ignore this field — send `""`.
	Value string `json:"value" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Operator    respjson.Field
		Property    respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AudienceDuplicateResponseVisitorLogicCondition) RawJSON() string { return r.JSON.raw }
func (r *AudienceDuplicateResponseVisitorLogicCondition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// AudienceDuplicateResponseVisitorLogicNotUnion contains all possible properties
// and values from [string], [float64], [bool], [[]any], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfAudienceDuplicateResponseVisitorLogicNotMapItem]
type AudienceDuplicateResponseVisitorLogicNotUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfAudienceDuplicateResponseVisitorLogicNotMapItem any `json:",inline"`
	JSON                                              struct {
		OfString                                          respjson.Field
		OfFloat                                           respjson.Field
		OfBool                                            respjson.Field
		OfAnyArray                                        respjson.Field
		OfAudienceDuplicateResponseVisitorLogicNotMapItem respjson.Field
		raw                                               string
	} `json:"-"`
}

func (u AudienceDuplicateResponseVisitorLogicNotUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceDuplicateResponseVisitorLogicNotUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceDuplicateResponseVisitorLogicNotUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceDuplicateResponseVisitorLogicNotUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceDuplicateResponseVisitorLogicNotUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u AudienceDuplicateResponseVisitorLogicNotUnion) RawJSON() string { return u.JSON.raw }

func (r *AudienceDuplicateResponseVisitorLogicNotUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// AudienceDuplicateResponseVisitorLogicOrUnion contains all possible properties
// and values from [string], [float64], [bool], [[]any], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfAudienceDuplicateResponseVisitorLogicOrMapItem]
type AudienceDuplicateResponseVisitorLogicOrUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfAudienceDuplicateResponseVisitorLogicOrMapItem any `json:",inline"`
	JSON                                             struct {
		OfString                                         respjson.Field
		OfFloat                                          respjson.Field
		OfBool                                           respjson.Field
		OfAnyArray                                       respjson.Field
		OfAudienceDuplicateResponseVisitorLogicOrMapItem respjson.Field
		raw                                              string
	} `json:"-"`
}

func (u AudienceDuplicateResponseVisitorLogicOrUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceDuplicateResponseVisitorLogicOrUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceDuplicateResponseVisitorLogicOrUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceDuplicateResponseVisitorLogicOrUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceDuplicateResponseVisitorLogicOrUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u AudienceDuplicateResponseVisitorLogicOrUnion) RawJSON() string { return u.JSON.raw }

func (r *AudienceDuplicateResponseVisitorLogicOrUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AudienceListParams struct {
	// Maximum number of items to return. Defaults to 25; values below 1 are clamped to
	// 1 and values above 100 are clamped to 100.
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// Opaque pagination cursor from pagination.nextCursor in the previous response. Do
	// not decode or modify it. Malformed cursors return 400 Bad Request.
	Cursor param.Opt[string] `query:"cursor,omitzero" json:"-"`
	// Case-insensitive match on the audience name.
	Search param.Opt[string] `query:"search,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [AudienceListParams]'s query parameters as `url.Values`.
func (r AudienceListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type AudienceNewParams struct {
	// Internal audience name. Never sent to a destination.
	Name string `json:"name" api:"required"`
	// The only name ad platforms and CSV files see. Must be unique among your
	// audiences after formatting for destinations. Names are lowercased, spaces become
	// hyphens, and underscores are preserved. Sync requires Latin letters or digits.
	// The formatted name can be up to 255 characters. Avoid names that reveal who is
	// in the audience. Omit it to get a random neutral name.
	ExportName param.Opt[string] `json:"exportName,omitzero"`
	// Conditions on events the visitor performed. A node holds an
	// `eventPerformedCondition` or combines other nodes with `AND`, `OR`, or `NOT`.
	// Example, purchased at least twice in 30 days:
	// `{ "eventPerformedCondition": { "eventName": "purchase", "countOperator": "GreaterThanOrEqual", "count": 2, "inLastDays": 30 } }`.
	// At most 3 levels deep. A visitor must match both `visitorLogic` and
	// `eventPerformedLogic` when both are set.
	EventPerformedLogic AudienceNewParamsEventPerformedLogic `json:"eventPerformedLogic,omitzero"`
	// Conditions on the visitor. A node holds a `condition` or combines other nodes
	// with `AND`, `OR`, or `NOT`. Example:
	// `{ "AND": [{ "condition": { "property": "$visitor.state", "operator": "Is", "value": "CA" } }, { "condition": { "property": "$visitor.email", "operator": "IsNotNull", "value": "" } }] }`.
	// `property` is a `$visitor.*` path; a custom visitor property is
	// `$visitor.custom_properties.<name>`. `IsIn` and `IsNotIn` take a comma-separated
	// `value`; `IsBetween` takes two dates separated by `|`. At most 4 levels deep. A
	// visitor must match both `visitorLogic` and `eventPerformedLogic` when both are
	// set.
	VisitorLogic AudienceNewParamsVisitorLogic `json:"visitorLogic,omitzero"`
	paramObj
}

func (r AudienceNewParams) MarshalJSON() (data []byte, err error) {
	type shadow AudienceNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AudienceNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Conditions on events the visitor performed. A node holds an
// `eventPerformedCondition` or combines other nodes with `AND`, `OR`, or `NOT`.
// Example, purchased at least twice in 30 days:
// `{ "eventPerformedCondition": { "eventName": "purchase", "countOperator": "GreaterThanOrEqual", "count": 2, "inLastDays": 30 } }`.
// At most 3 levels deep. A visitor must match both `visitorLogic` and
// `eventPerformedLogic` when both are set.
type AudienceNewParamsEventPerformedLogic struct {
	// All child nodes must match.
	And                     []map[string]AudienceNewParamsEventPerformedLogicAndUnion   `json:"AND,omitzero"`
	EventPerformedCondition AudienceNewParamsEventPerformedLogicEventPerformedCondition `json:"eventPerformedCondition,omitzero"`
	// Negates a single child node.
	Not map[string]AudienceNewParamsEventPerformedLogicNotUnion `json:"NOT,omitzero"`
	// Any child node must match.
	Or []map[string]AudienceNewParamsEventPerformedLogicOrUnion `json:"OR,omitzero"`
	paramObj
}

func (r AudienceNewParamsEventPerformedLogic) MarshalJSON() (data []byte, err error) {
	type shadow AudienceNewParamsEventPerformedLogic
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AudienceNewParamsEventPerformedLogic) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type AudienceNewParamsEventPerformedLogicAndUnion struct {
	OfString   param.Opt[string]  `json:",omitzero,inline"`
	OfFloat    param.Opt[float64] `json:",omitzero,inline"`
	OfBool     param.Opt[bool]    `json:",omitzero,inline"`
	OfAnyArray []any              `json:",omitzero,inline"`
	OfAnyMap   map[string]any     `json:",omitzero,inline"`
	paramUnion
}

func (u AudienceNewParamsEventPerformedLogicAndUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfString,
		u.OfFloat,
		u.OfBool,
		u.OfAnyArray,
		u.OfAnyMap)
}
func (u *AudienceNewParamsEventPerformedLogicAndUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// The properties Count, CountOperator, EventName are required.
type AudienceNewParamsEventPerformedLogicEventPerformedCondition struct {
	// Number of matching events to compare against.
	Count int64 `json:"count" api:"required"`
	// How the number of matching events is compared.
	//
	// Any of "Is", "IsNot", "GreaterThan", "GreaterThanOrEqual", "LessThan",
	// "LessThanOrEqual".
	CountOperator string `json:"countOperator,omitzero" api:"required"`
	// Event name to count, as listed by `GET /rest/v1/allowed-events`.
	EventName string `json:"eventName" api:"required"`
	// Count only events from the last N days. Null or omitted counts all events.
	InLastDays param.Opt[int64] `json:"inLastDays,omitzero"`
	// Conditions an event must meet to be counted, in the same shape as `visitorLogic`
	// but with `$event.*` properties, such as `$event.event_properties.value`.
	Conditions AudienceNewParamsEventPerformedLogicEventPerformedConditionConditions `json:"conditions,omitzero"`
	paramObj
}

func (r AudienceNewParamsEventPerformedLogicEventPerformedCondition) MarshalJSON() (data []byte, err error) {
	type shadow AudienceNewParamsEventPerformedLogicEventPerformedCondition
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AudienceNewParamsEventPerformedLogicEventPerformedCondition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[AudienceNewParamsEventPerformedLogicEventPerformedCondition](
		"countOperator", "Is", "IsNot", "GreaterThan", "GreaterThanOrEqual", "LessThan", "LessThanOrEqual",
	)
}

// Conditions an event must meet to be counted, in the same shape as `visitorLogic`
// but with `$event.*` properties, such as `$event.event_properties.value`.
type AudienceNewParamsEventPerformedLogicEventPerformedConditionConditions struct {
	// All child nodes must match. Each child is itself a logic node (leaf `condition`
	// or combinator).
	And       []map[string]AudienceNewParamsEventPerformedLogicEventPerformedConditionConditionsAndUnion `json:"AND,omitzero"`
	Condition AudienceNewParamsEventPerformedLogicEventPerformedConditionConditionsCondition             `json:"condition,omitzero"`
	// Negates a single child logic node.
	Not map[string]AudienceNewParamsEventPerformedLogicEventPerformedConditionConditionsNotUnion `json:"NOT,omitzero"`
	// Any child node must match. Each child is itself a logic node (leaf `condition`
	// or combinator).
	Or []map[string]AudienceNewParamsEventPerformedLogicEventPerformedConditionConditionsOrUnion `json:"OR,omitzero"`
	paramObj
}

func (r AudienceNewParamsEventPerformedLogicEventPerformedConditionConditions) MarshalJSON() (data []byte, err error) {
	type shadow AudienceNewParamsEventPerformedLogicEventPerformedConditionConditions
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AudienceNewParamsEventPerformedLogicEventPerformedConditionConditions) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type AudienceNewParamsEventPerformedLogicEventPerformedConditionConditionsAndUnion struct {
	OfString   param.Opt[string]  `json:",omitzero,inline"`
	OfFloat    param.Opt[float64] `json:",omitzero,inline"`
	OfBool     param.Opt[bool]    `json:",omitzero,inline"`
	OfAnyArray []any              `json:",omitzero,inline"`
	OfAnyMap   map[string]any     `json:",omitzero,inline"`
	paramUnion
}

func (u AudienceNewParamsEventPerformedLogicEventPerformedConditionConditionsAndUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfString,
		u.OfFloat,
		u.OfBool,
		u.OfAnyArray,
		u.OfAnyMap)
}
func (u *AudienceNewParamsEventPerformedLogicEventPerformedConditionConditionsAndUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// The properties Operator, Property, Value are required.
type AudienceNewParamsEventPerformedLogicEventPerformedConditionConditionsCondition struct {
	// Comparison verb in PascalCase. Equality/text: `Is`, `IsNot`, `Contains`,
	// `DoesNotContain`, `StartsWith`, `EndsWith`. Truthiness/nullability: `IsFalsy`,
	// `IsTruthy`, `IsNull`, `IsNotNull`, `IsUndefined`, `IsNotUndefined`, `IsTrue`,
	// `IsFalse`. Numeric: `IsGreaterThan`, `IsGreaterThanOrEqual`, `IsLessThan`,
	// `IsLessThanOrEqual`. Set membership: `IsIn`, `IsNotIn`, `IsFoundIn`,
	// `IsNotFoundIn`. Date: `IsBefore`, `IsAfter`, `IsBetween`, `IsOnOrBefore`,
	// `IsOnOrAfter`. Regex: `MatchesRegex`, `MatchesRegexIgnoreCase`,
	// `DoesNotMatchRegex`, `DoesNotMatchRegexIgnoreCase`.
	//
	// Any of "Is", "IsNot", "Contains", "DoesNotContain", "StartsWith", "EndsWith",
	// "IsFalsy", "IsTruthy", "IsNull", "IsNotNull", "IsUndefined", "IsNotUndefined",
	// "IsGreaterThan", "IsGreaterThanOrEqual", "IsLessThan", "IsLessThanOrEqual",
	// "IsIn", "IsNotIn", "IsFoundIn", "IsNotFoundIn", "IsTrue", "IsFalse", "IsBefore",
	// "IsAfter", "IsBetween", "IsOnOrBefore", "IsOnOrAfter", "MatchesRegex",
	// "MatchesRegexIgnoreCase", "DoesNotMatchRegex", "DoesNotMatchRegexIgnoreCase".
	Operator string `json:"operator,omitzero" api:"required"`
	// Use a path starting with `$visitor.` for visitors or `$event.` for event
	// conditions. The leading `$` is required.
	Property string `json:"property" api:"required"`
	// String compared against the resolved property. Operators that take no value
	// (`IsFalsy`, `IsTruthy`, `IsNull`, `IsNotNull`, `IsUndefined`, `IsNotUndefined`,
	// `IsTrue`, `IsFalse`) ignore this field — send `""`.
	Value string `json:"value" api:"required"`
	paramObj
}

func (r AudienceNewParamsEventPerformedLogicEventPerformedConditionConditionsCondition) MarshalJSON() (data []byte, err error) {
	type shadow AudienceNewParamsEventPerformedLogicEventPerformedConditionConditionsCondition
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AudienceNewParamsEventPerformedLogicEventPerformedConditionConditionsCondition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[AudienceNewParamsEventPerformedLogicEventPerformedConditionConditionsCondition](
		"operator", "Is", "IsNot", "Contains", "DoesNotContain", "StartsWith", "EndsWith", "IsFalsy", "IsTruthy", "IsNull", "IsNotNull", "IsUndefined", "IsNotUndefined", "IsGreaterThan", "IsGreaterThanOrEqual", "IsLessThan", "IsLessThanOrEqual", "IsIn", "IsNotIn", "IsFoundIn", "IsNotFoundIn", "IsTrue", "IsFalse", "IsBefore", "IsAfter", "IsBetween", "IsOnOrBefore", "IsOnOrAfter", "MatchesRegex", "MatchesRegexIgnoreCase", "DoesNotMatchRegex", "DoesNotMatchRegexIgnoreCase",
	)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type AudienceNewParamsEventPerformedLogicEventPerformedConditionConditionsNotUnion struct {
	OfString   param.Opt[string]  `json:",omitzero,inline"`
	OfFloat    param.Opt[float64] `json:",omitzero,inline"`
	OfBool     param.Opt[bool]    `json:",omitzero,inline"`
	OfAnyArray []any              `json:",omitzero,inline"`
	OfAnyMap   map[string]any     `json:",omitzero,inline"`
	paramUnion
}

func (u AudienceNewParamsEventPerformedLogicEventPerformedConditionConditionsNotUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfString,
		u.OfFloat,
		u.OfBool,
		u.OfAnyArray,
		u.OfAnyMap)
}
func (u *AudienceNewParamsEventPerformedLogicEventPerformedConditionConditionsNotUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type AudienceNewParamsEventPerformedLogicEventPerformedConditionConditionsOrUnion struct {
	OfString   param.Opt[string]  `json:",omitzero,inline"`
	OfFloat    param.Opt[float64] `json:",omitzero,inline"`
	OfBool     param.Opt[bool]    `json:",omitzero,inline"`
	OfAnyArray []any              `json:",omitzero,inline"`
	OfAnyMap   map[string]any     `json:",omitzero,inline"`
	paramUnion
}

func (u AudienceNewParamsEventPerformedLogicEventPerformedConditionConditionsOrUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfString,
		u.OfFloat,
		u.OfBool,
		u.OfAnyArray,
		u.OfAnyMap)
}
func (u *AudienceNewParamsEventPerformedLogicEventPerformedConditionConditionsOrUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type AudienceNewParamsEventPerformedLogicNotUnion struct {
	OfString   param.Opt[string]  `json:",omitzero,inline"`
	OfFloat    param.Opt[float64] `json:",omitzero,inline"`
	OfBool     param.Opt[bool]    `json:",omitzero,inline"`
	OfAnyArray []any              `json:",omitzero,inline"`
	OfAnyMap   map[string]any     `json:",omitzero,inline"`
	paramUnion
}

func (u AudienceNewParamsEventPerformedLogicNotUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfString,
		u.OfFloat,
		u.OfBool,
		u.OfAnyArray,
		u.OfAnyMap)
}
func (u *AudienceNewParamsEventPerformedLogicNotUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type AudienceNewParamsEventPerformedLogicOrUnion struct {
	OfString   param.Opt[string]  `json:",omitzero,inline"`
	OfFloat    param.Opt[float64] `json:",omitzero,inline"`
	OfBool     param.Opt[bool]    `json:",omitzero,inline"`
	OfAnyArray []any              `json:",omitzero,inline"`
	OfAnyMap   map[string]any     `json:",omitzero,inline"`
	paramUnion
}

func (u AudienceNewParamsEventPerformedLogicOrUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfString,
		u.OfFloat,
		u.OfBool,
		u.OfAnyArray,
		u.OfAnyMap)
}
func (u *AudienceNewParamsEventPerformedLogicOrUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Conditions on the visitor. A node holds a `condition` or combines other nodes
// with `AND`, `OR`, or `NOT`. Example:
// `{ "AND": [{ "condition": { "property": "$visitor.state", "operator": "Is", "value": "CA" } }, { "condition": { "property": "$visitor.email", "operator": "IsNotNull", "value": "" } }] }`.
// `property` is a `$visitor.*` path; a custom visitor property is
// `$visitor.custom_properties.<name>`. `IsIn` and `IsNotIn` take a comma-separated
// `value`; `IsBetween` takes two dates separated by `|`. At most 4 levels deep. A
// visitor must match both `visitorLogic` and `eventPerformedLogic` when both are
// set.
type AudienceNewParamsVisitorLogic struct {
	// All child nodes must match. Each child is itself a logic node (leaf `condition`
	// or combinator).
	And       []map[string]AudienceNewParamsVisitorLogicAndUnion `json:"AND,omitzero"`
	Condition AudienceNewParamsVisitorLogicCondition             `json:"condition,omitzero"`
	// Negates a single child logic node.
	Not map[string]AudienceNewParamsVisitorLogicNotUnion `json:"NOT,omitzero"`
	// Any child node must match. Each child is itself a logic node (leaf `condition`
	// or combinator).
	Or []map[string]AudienceNewParamsVisitorLogicOrUnion `json:"OR,omitzero"`
	paramObj
}

func (r AudienceNewParamsVisitorLogic) MarshalJSON() (data []byte, err error) {
	type shadow AudienceNewParamsVisitorLogic
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AudienceNewParamsVisitorLogic) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type AudienceNewParamsVisitorLogicAndUnion struct {
	OfString   param.Opt[string]  `json:",omitzero,inline"`
	OfFloat    param.Opt[float64] `json:",omitzero,inline"`
	OfBool     param.Opt[bool]    `json:",omitzero,inline"`
	OfAnyArray []any              `json:",omitzero,inline"`
	OfAnyMap   map[string]any     `json:",omitzero,inline"`
	paramUnion
}

func (u AudienceNewParamsVisitorLogicAndUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfString,
		u.OfFloat,
		u.OfBool,
		u.OfAnyArray,
		u.OfAnyMap)
}
func (u *AudienceNewParamsVisitorLogicAndUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// The properties Operator, Property, Value are required.
type AudienceNewParamsVisitorLogicCondition struct {
	// Comparison verb in PascalCase. Equality/text: `Is`, `IsNot`, `Contains`,
	// `DoesNotContain`, `StartsWith`, `EndsWith`. Truthiness/nullability: `IsFalsy`,
	// `IsTruthy`, `IsNull`, `IsNotNull`, `IsUndefined`, `IsNotUndefined`, `IsTrue`,
	// `IsFalse`. Numeric: `IsGreaterThan`, `IsGreaterThanOrEqual`, `IsLessThan`,
	// `IsLessThanOrEqual`. Set membership: `IsIn`, `IsNotIn`, `IsFoundIn`,
	// `IsNotFoundIn`. Date: `IsBefore`, `IsAfter`, `IsBetween`, `IsOnOrBefore`,
	// `IsOnOrAfter`. Regex: `MatchesRegex`, `MatchesRegexIgnoreCase`,
	// `DoesNotMatchRegex`, `DoesNotMatchRegexIgnoreCase`.
	//
	// Any of "Is", "IsNot", "Contains", "DoesNotContain", "StartsWith", "EndsWith",
	// "IsFalsy", "IsTruthy", "IsNull", "IsNotNull", "IsUndefined", "IsNotUndefined",
	// "IsGreaterThan", "IsGreaterThanOrEqual", "IsLessThan", "IsLessThanOrEqual",
	// "IsIn", "IsNotIn", "IsFoundIn", "IsNotFoundIn", "IsTrue", "IsFalse", "IsBefore",
	// "IsAfter", "IsBetween", "IsOnOrBefore", "IsOnOrAfter", "MatchesRegex",
	// "MatchesRegexIgnoreCase", "DoesNotMatchRegex", "DoesNotMatchRegexIgnoreCase".
	Operator string `json:"operator,omitzero" api:"required"`
	// Use a path starting with `$visitor.` for visitors or `$event.` for event
	// conditions. The leading `$` is required.
	Property string `json:"property" api:"required"`
	// String compared against the resolved property. Operators that take no value
	// (`IsFalsy`, `IsTruthy`, `IsNull`, `IsNotNull`, `IsUndefined`, `IsNotUndefined`,
	// `IsTrue`, `IsFalse`) ignore this field — send `""`.
	Value string `json:"value" api:"required"`
	paramObj
}

func (r AudienceNewParamsVisitorLogicCondition) MarshalJSON() (data []byte, err error) {
	type shadow AudienceNewParamsVisitorLogicCondition
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AudienceNewParamsVisitorLogicCondition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[AudienceNewParamsVisitorLogicCondition](
		"operator", "Is", "IsNot", "Contains", "DoesNotContain", "StartsWith", "EndsWith", "IsFalsy", "IsTruthy", "IsNull", "IsNotNull", "IsUndefined", "IsNotUndefined", "IsGreaterThan", "IsGreaterThanOrEqual", "IsLessThan", "IsLessThanOrEqual", "IsIn", "IsNotIn", "IsFoundIn", "IsNotFoundIn", "IsTrue", "IsFalse", "IsBefore", "IsAfter", "IsBetween", "IsOnOrBefore", "IsOnOrAfter", "MatchesRegex", "MatchesRegexIgnoreCase", "DoesNotMatchRegex", "DoesNotMatchRegexIgnoreCase",
	)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type AudienceNewParamsVisitorLogicNotUnion struct {
	OfString   param.Opt[string]  `json:",omitzero,inline"`
	OfFloat    param.Opt[float64] `json:",omitzero,inline"`
	OfBool     param.Opt[bool]    `json:",omitzero,inline"`
	OfAnyArray []any              `json:",omitzero,inline"`
	OfAnyMap   map[string]any     `json:",omitzero,inline"`
	paramUnion
}

func (u AudienceNewParamsVisitorLogicNotUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfString,
		u.OfFloat,
		u.OfBool,
		u.OfAnyArray,
		u.OfAnyMap)
}
func (u *AudienceNewParamsVisitorLogicNotUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type AudienceNewParamsVisitorLogicOrUnion struct {
	OfString   param.Opt[string]  `json:",omitzero,inline"`
	OfFloat    param.Opt[float64] `json:",omitzero,inline"`
	OfBool     param.Opt[bool]    `json:",omitzero,inline"`
	OfAnyArray []any              `json:",omitzero,inline"`
	OfAnyMap   map[string]any     `json:",omitzero,inline"`
	paramUnion
}

func (u AudienceNewParamsVisitorLogicOrUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfString,
		u.OfFloat,
		u.OfBool,
		u.OfAnyArray,
		u.OfAnyMap)
}
func (u *AudienceNewParamsVisitorLogicOrUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

type AudienceUpdateParams struct {
	// The only name ad platforms and CSV files see. Must be unique among your
	// audiences after formatting for destinations. Names are lowercased, spaces become
	// hyphens, and underscores are preserved. Sync requires Latin letters or digits.
	// The formatted name can be up to 255 characters. Avoid names that reveal who is
	// in the audience. Null clears it, which is refused while the audience syncs.
	ExportName param.Opt[string] `json:"exportName,omitzero"`
	// New internal name. Never sent to a destination.
	Name param.Opt[string] `json:"name,omitzero"`
	// Conditions on events the visitor performed. A node holds an
	// `eventPerformedCondition` or combines other nodes with `AND`, `OR`, or `NOT`.
	// Example, purchased at least twice in 30 days:
	// `{ "eventPerformedCondition": { "eventName": "purchase", "countOperator": "GreaterThanOrEqual", "count": 2, "inLastDays": 30 } }`.
	// At most 3 levels deep. A visitor must match both `visitorLogic` and
	// `eventPerformedLogic` when both are set. Replaces the whole tree; null removes
	// it.
	EventPerformedLogic AudienceUpdateParamsEventPerformedLogic `json:"eventPerformedLogic,omitzero"`
	// Conditions on the visitor. A node holds a `condition` or combines other nodes
	// with `AND`, `OR`, or `NOT`. Example:
	// `{ "AND": [{ "condition": { "property": "$visitor.state", "operator": "Is", "value": "CA" } }, { "condition": { "property": "$visitor.email", "operator": "IsNotNull", "value": "" } }] }`.
	// `property` is a `$visitor.*` path; a custom visitor property is
	// `$visitor.custom_properties.<name>`. `IsIn` and `IsNotIn` take a comma-separated
	// `value`; `IsBetween` takes two dates separated by `|`. At most 4 levels deep. A
	// visitor must match both `visitorLogic` and `eventPerformedLogic` when both are
	// set. Replaces the whole tree; null removes it.
	VisitorLogic AudienceUpdateParamsVisitorLogic `json:"visitorLogic,omitzero"`
	// Replaces the full list of destinations that receive this audience once a day.
	// Only audience destinations with at least one identifier turned on are accepted.
	// Adding one needs the `audienceBuilder:sync` permission, and a person must first
	// have accepted the data-sharing terms for this audience in the dashboard. An
	// empty list stops syncing and clears that acceptance.
	SyncDestinationIDs []string `json:"syncDestinationIds,omitzero"`
	paramObj
}

func (r AudienceUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow AudienceUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AudienceUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Conditions on events the visitor performed. A node holds an
// `eventPerformedCondition` or combines other nodes with `AND`, `OR`, or `NOT`.
// Example, purchased at least twice in 30 days:
// `{ "eventPerformedCondition": { "eventName": "purchase", "countOperator": "GreaterThanOrEqual", "count": 2, "inLastDays": 30 } }`.
// At most 3 levels deep. A visitor must match both `visitorLogic` and
// `eventPerformedLogic` when both are set. Replaces the whole tree; null removes
// it.
type AudienceUpdateParamsEventPerformedLogic struct {
	// All child nodes must match.
	And                     []map[string]AudienceUpdateParamsEventPerformedLogicAndUnion   `json:"AND,omitzero"`
	EventPerformedCondition AudienceUpdateParamsEventPerformedLogicEventPerformedCondition `json:"eventPerformedCondition,omitzero"`
	// Negates a single child node.
	Not map[string]AudienceUpdateParamsEventPerformedLogicNotUnion `json:"NOT,omitzero"`
	// Any child node must match.
	Or []map[string]AudienceUpdateParamsEventPerformedLogicOrUnion `json:"OR,omitzero"`
	paramObj
}

func (r AudienceUpdateParamsEventPerformedLogic) MarshalJSON() (data []byte, err error) {
	type shadow AudienceUpdateParamsEventPerformedLogic
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AudienceUpdateParamsEventPerformedLogic) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type AudienceUpdateParamsEventPerformedLogicAndUnion struct {
	OfString   param.Opt[string]  `json:",omitzero,inline"`
	OfFloat    param.Opt[float64] `json:",omitzero,inline"`
	OfBool     param.Opt[bool]    `json:",omitzero,inline"`
	OfAnyArray []any              `json:",omitzero,inline"`
	OfAnyMap   map[string]any     `json:",omitzero,inline"`
	paramUnion
}

func (u AudienceUpdateParamsEventPerformedLogicAndUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfString,
		u.OfFloat,
		u.OfBool,
		u.OfAnyArray,
		u.OfAnyMap)
}
func (u *AudienceUpdateParamsEventPerformedLogicAndUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// The properties Count, CountOperator, EventName are required.
type AudienceUpdateParamsEventPerformedLogicEventPerformedCondition struct {
	// Number of matching events to compare against.
	Count int64 `json:"count" api:"required"`
	// How the number of matching events is compared.
	//
	// Any of "Is", "IsNot", "GreaterThan", "GreaterThanOrEqual", "LessThan",
	// "LessThanOrEqual".
	CountOperator string `json:"countOperator,omitzero" api:"required"`
	// Event name to count, as listed by `GET /rest/v1/allowed-events`.
	EventName string `json:"eventName" api:"required"`
	// Count only events from the last N days. Null or omitted counts all events.
	InLastDays param.Opt[int64] `json:"inLastDays,omitzero"`
	// Conditions an event must meet to be counted, in the same shape as `visitorLogic`
	// but with `$event.*` properties, such as `$event.event_properties.value`.
	Conditions AudienceUpdateParamsEventPerformedLogicEventPerformedConditionConditions `json:"conditions,omitzero"`
	paramObj
}

func (r AudienceUpdateParamsEventPerformedLogicEventPerformedCondition) MarshalJSON() (data []byte, err error) {
	type shadow AudienceUpdateParamsEventPerformedLogicEventPerformedCondition
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AudienceUpdateParamsEventPerformedLogicEventPerformedCondition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[AudienceUpdateParamsEventPerformedLogicEventPerformedCondition](
		"countOperator", "Is", "IsNot", "GreaterThan", "GreaterThanOrEqual", "LessThan", "LessThanOrEqual",
	)
}

// Conditions an event must meet to be counted, in the same shape as `visitorLogic`
// but with `$event.*` properties, such as `$event.event_properties.value`.
type AudienceUpdateParamsEventPerformedLogicEventPerformedConditionConditions struct {
	// All child nodes must match. Each child is itself a logic node (leaf `condition`
	// or combinator).
	And       []map[string]AudienceUpdateParamsEventPerformedLogicEventPerformedConditionConditionsAndUnion `json:"AND,omitzero"`
	Condition AudienceUpdateParamsEventPerformedLogicEventPerformedConditionConditionsCondition             `json:"condition,omitzero"`
	// Negates a single child logic node.
	Not map[string]AudienceUpdateParamsEventPerformedLogicEventPerformedConditionConditionsNotUnion `json:"NOT,omitzero"`
	// Any child node must match. Each child is itself a logic node (leaf `condition`
	// or combinator).
	Or []map[string]AudienceUpdateParamsEventPerformedLogicEventPerformedConditionConditionsOrUnion `json:"OR,omitzero"`
	paramObj
}

func (r AudienceUpdateParamsEventPerformedLogicEventPerformedConditionConditions) MarshalJSON() (data []byte, err error) {
	type shadow AudienceUpdateParamsEventPerformedLogicEventPerformedConditionConditions
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AudienceUpdateParamsEventPerformedLogicEventPerformedConditionConditions) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type AudienceUpdateParamsEventPerformedLogicEventPerformedConditionConditionsAndUnion struct {
	OfString   param.Opt[string]  `json:",omitzero,inline"`
	OfFloat    param.Opt[float64] `json:",omitzero,inline"`
	OfBool     param.Opt[bool]    `json:",omitzero,inline"`
	OfAnyArray []any              `json:",omitzero,inline"`
	OfAnyMap   map[string]any     `json:",omitzero,inline"`
	paramUnion
}

func (u AudienceUpdateParamsEventPerformedLogicEventPerformedConditionConditionsAndUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfString,
		u.OfFloat,
		u.OfBool,
		u.OfAnyArray,
		u.OfAnyMap)
}
func (u *AudienceUpdateParamsEventPerformedLogicEventPerformedConditionConditionsAndUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// The properties Operator, Property, Value are required.
type AudienceUpdateParamsEventPerformedLogicEventPerformedConditionConditionsCondition struct {
	// Comparison verb in PascalCase. Equality/text: `Is`, `IsNot`, `Contains`,
	// `DoesNotContain`, `StartsWith`, `EndsWith`. Truthiness/nullability: `IsFalsy`,
	// `IsTruthy`, `IsNull`, `IsNotNull`, `IsUndefined`, `IsNotUndefined`, `IsTrue`,
	// `IsFalse`. Numeric: `IsGreaterThan`, `IsGreaterThanOrEqual`, `IsLessThan`,
	// `IsLessThanOrEqual`. Set membership: `IsIn`, `IsNotIn`, `IsFoundIn`,
	// `IsNotFoundIn`. Date: `IsBefore`, `IsAfter`, `IsBetween`, `IsOnOrBefore`,
	// `IsOnOrAfter`. Regex: `MatchesRegex`, `MatchesRegexIgnoreCase`,
	// `DoesNotMatchRegex`, `DoesNotMatchRegexIgnoreCase`.
	//
	// Any of "Is", "IsNot", "Contains", "DoesNotContain", "StartsWith", "EndsWith",
	// "IsFalsy", "IsTruthy", "IsNull", "IsNotNull", "IsUndefined", "IsNotUndefined",
	// "IsGreaterThan", "IsGreaterThanOrEqual", "IsLessThan", "IsLessThanOrEqual",
	// "IsIn", "IsNotIn", "IsFoundIn", "IsNotFoundIn", "IsTrue", "IsFalse", "IsBefore",
	// "IsAfter", "IsBetween", "IsOnOrBefore", "IsOnOrAfter", "MatchesRegex",
	// "MatchesRegexIgnoreCase", "DoesNotMatchRegex", "DoesNotMatchRegexIgnoreCase".
	Operator string `json:"operator,omitzero" api:"required"`
	// Use a path starting with `$visitor.` for visitors or `$event.` for event
	// conditions. The leading `$` is required.
	Property string `json:"property" api:"required"`
	// String compared against the resolved property. Operators that take no value
	// (`IsFalsy`, `IsTruthy`, `IsNull`, `IsNotNull`, `IsUndefined`, `IsNotUndefined`,
	// `IsTrue`, `IsFalse`) ignore this field — send `""`.
	Value string `json:"value" api:"required"`
	paramObj
}

func (r AudienceUpdateParamsEventPerformedLogicEventPerformedConditionConditionsCondition) MarshalJSON() (data []byte, err error) {
	type shadow AudienceUpdateParamsEventPerformedLogicEventPerformedConditionConditionsCondition
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AudienceUpdateParamsEventPerformedLogicEventPerformedConditionConditionsCondition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[AudienceUpdateParamsEventPerformedLogicEventPerformedConditionConditionsCondition](
		"operator", "Is", "IsNot", "Contains", "DoesNotContain", "StartsWith", "EndsWith", "IsFalsy", "IsTruthy", "IsNull", "IsNotNull", "IsUndefined", "IsNotUndefined", "IsGreaterThan", "IsGreaterThanOrEqual", "IsLessThan", "IsLessThanOrEqual", "IsIn", "IsNotIn", "IsFoundIn", "IsNotFoundIn", "IsTrue", "IsFalse", "IsBefore", "IsAfter", "IsBetween", "IsOnOrBefore", "IsOnOrAfter", "MatchesRegex", "MatchesRegexIgnoreCase", "DoesNotMatchRegex", "DoesNotMatchRegexIgnoreCase",
	)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type AudienceUpdateParamsEventPerformedLogicEventPerformedConditionConditionsNotUnion struct {
	OfString   param.Opt[string]  `json:",omitzero,inline"`
	OfFloat    param.Opt[float64] `json:",omitzero,inline"`
	OfBool     param.Opt[bool]    `json:",omitzero,inline"`
	OfAnyArray []any              `json:",omitzero,inline"`
	OfAnyMap   map[string]any     `json:",omitzero,inline"`
	paramUnion
}

func (u AudienceUpdateParamsEventPerformedLogicEventPerformedConditionConditionsNotUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfString,
		u.OfFloat,
		u.OfBool,
		u.OfAnyArray,
		u.OfAnyMap)
}
func (u *AudienceUpdateParamsEventPerformedLogicEventPerformedConditionConditionsNotUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type AudienceUpdateParamsEventPerformedLogicEventPerformedConditionConditionsOrUnion struct {
	OfString   param.Opt[string]  `json:",omitzero,inline"`
	OfFloat    param.Opt[float64] `json:",omitzero,inline"`
	OfBool     param.Opt[bool]    `json:",omitzero,inline"`
	OfAnyArray []any              `json:",omitzero,inline"`
	OfAnyMap   map[string]any     `json:",omitzero,inline"`
	paramUnion
}

func (u AudienceUpdateParamsEventPerformedLogicEventPerformedConditionConditionsOrUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfString,
		u.OfFloat,
		u.OfBool,
		u.OfAnyArray,
		u.OfAnyMap)
}
func (u *AudienceUpdateParamsEventPerformedLogicEventPerformedConditionConditionsOrUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type AudienceUpdateParamsEventPerformedLogicNotUnion struct {
	OfString   param.Opt[string]  `json:",omitzero,inline"`
	OfFloat    param.Opt[float64] `json:",omitzero,inline"`
	OfBool     param.Opt[bool]    `json:",omitzero,inline"`
	OfAnyArray []any              `json:",omitzero,inline"`
	OfAnyMap   map[string]any     `json:",omitzero,inline"`
	paramUnion
}

func (u AudienceUpdateParamsEventPerformedLogicNotUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfString,
		u.OfFloat,
		u.OfBool,
		u.OfAnyArray,
		u.OfAnyMap)
}
func (u *AudienceUpdateParamsEventPerformedLogicNotUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type AudienceUpdateParamsEventPerformedLogicOrUnion struct {
	OfString   param.Opt[string]  `json:",omitzero,inline"`
	OfFloat    param.Opt[float64] `json:",omitzero,inline"`
	OfBool     param.Opt[bool]    `json:",omitzero,inline"`
	OfAnyArray []any              `json:",omitzero,inline"`
	OfAnyMap   map[string]any     `json:",omitzero,inline"`
	paramUnion
}

func (u AudienceUpdateParamsEventPerformedLogicOrUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfString,
		u.OfFloat,
		u.OfBool,
		u.OfAnyArray,
		u.OfAnyMap)
}
func (u *AudienceUpdateParamsEventPerformedLogicOrUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Conditions on the visitor. A node holds a `condition` or combines other nodes
// with `AND`, `OR`, or `NOT`. Example:
// `{ "AND": [{ "condition": { "property": "$visitor.state", "operator": "Is", "value": "CA" } }, { "condition": { "property": "$visitor.email", "operator": "IsNotNull", "value": "" } }] }`.
// `property` is a `$visitor.*` path; a custom visitor property is
// `$visitor.custom_properties.<name>`. `IsIn` and `IsNotIn` take a comma-separated
// `value`; `IsBetween` takes two dates separated by `|`. At most 4 levels deep. A
// visitor must match both `visitorLogic` and `eventPerformedLogic` when both are
// set. Replaces the whole tree; null removes it.
type AudienceUpdateParamsVisitorLogic struct {
	// All child nodes must match. Each child is itself a logic node (leaf `condition`
	// or combinator).
	And       []map[string]AudienceUpdateParamsVisitorLogicAndUnion `json:"AND,omitzero"`
	Condition AudienceUpdateParamsVisitorLogicCondition             `json:"condition,omitzero"`
	// Negates a single child logic node.
	Not map[string]AudienceUpdateParamsVisitorLogicNotUnion `json:"NOT,omitzero"`
	// Any child node must match. Each child is itself a logic node (leaf `condition`
	// or combinator).
	Or []map[string]AudienceUpdateParamsVisitorLogicOrUnion `json:"OR,omitzero"`
	paramObj
}

func (r AudienceUpdateParamsVisitorLogic) MarshalJSON() (data []byte, err error) {
	type shadow AudienceUpdateParamsVisitorLogic
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AudienceUpdateParamsVisitorLogic) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type AudienceUpdateParamsVisitorLogicAndUnion struct {
	OfString   param.Opt[string]  `json:",omitzero,inline"`
	OfFloat    param.Opt[float64] `json:",omitzero,inline"`
	OfBool     param.Opt[bool]    `json:",omitzero,inline"`
	OfAnyArray []any              `json:",omitzero,inline"`
	OfAnyMap   map[string]any     `json:",omitzero,inline"`
	paramUnion
}

func (u AudienceUpdateParamsVisitorLogicAndUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfString,
		u.OfFloat,
		u.OfBool,
		u.OfAnyArray,
		u.OfAnyMap)
}
func (u *AudienceUpdateParamsVisitorLogicAndUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// The properties Operator, Property, Value are required.
type AudienceUpdateParamsVisitorLogicCondition struct {
	// Comparison verb in PascalCase. Equality/text: `Is`, `IsNot`, `Contains`,
	// `DoesNotContain`, `StartsWith`, `EndsWith`. Truthiness/nullability: `IsFalsy`,
	// `IsTruthy`, `IsNull`, `IsNotNull`, `IsUndefined`, `IsNotUndefined`, `IsTrue`,
	// `IsFalse`. Numeric: `IsGreaterThan`, `IsGreaterThanOrEqual`, `IsLessThan`,
	// `IsLessThanOrEqual`. Set membership: `IsIn`, `IsNotIn`, `IsFoundIn`,
	// `IsNotFoundIn`. Date: `IsBefore`, `IsAfter`, `IsBetween`, `IsOnOrBefore`,
	// `IsOnOrAfter`. Regex: `MatchesRegex`, `MatchesRegexIgnoreCase`,
	// `DoesNotMatchRegex`, `DoesNotMatchRegexIgnoreCase`.
	//
	// Any of "Is", "IsNot", "Contains", "DoesNotContain", "StartsWith", "EndsWith",
	// "IsFalsy", "IsTruthy", "IsNull", "IsNotNull", "IsUndefined", "IsNotUndefined",
	// "IsGreaterThan", "IsGreaterThanOrEqual", "IsLessThan", "IsLessThanOrEqual",
	// "IsIn", "IsNotIn", "IsFoundIn", "IsNotFoundIn", "IsTrue", "IsFalse", "IsBefore",
	// "IsAfter", "IsBetween", "IsOnOrBefore", "IsOnOrAfter", "MatchesRegex",
	// "MatchesRegexIgnoreCase", "DoesNotMatchRegex", "DoesNotMatchRegexIgnoreCase".
	Operator string `json:"operator,omitzero" api:"required"`
	// Use a path starting with `$visitor.` for visitors or `$event.` for event
	// conditions. The leading `$` is required.
	Property string `json:"property" api:"required"`
	// String compared against the resolved property. Operators that take no value
	// (`IsFalsy`, `IsTruthy`, `IsNull`, `IsNotNull`, `IsUndefined`, `IsNotUndefined`,
	// `IsTrue`, `IsFalse`) ignore this field — send `""`.
	Value string `json:"value" api:"required"`
	paramObj
}

func (r AudienceUpdateParamsVisitorLogicCondition) MarshalJSON() (data []byte, err error) {
	type shadow AudienceUpdateParamsVisitorLogicCondition
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AudienceUpdateParamsVisitorLogicCondition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[AudienceUpdateParamsVisitorLogicCondition](
		"operator", "Is", "IsNot", "Contains", "DoesNotContain", "StartsWith", "EndsWith", "IsFalsy", "IsTruthy", "IsNull", "IsNotNull", "IsUndefined", "IsNotUndefined", "IsGreaterThan", "IsGreaterThanOrEqual", "IsLessThan", "IsLessThanOrEqual", "IsIn", "IsNotIn", "IsFoundIn", "IsNotFoundIn", "IsTrue", "IsFalse", "IsBefore", "IsAfter", "IsBetween", "IsOnOrBefore", "IsOnOrAfter", "MatchesRegex", "MatchesRegexIgnoreCase", "DoesNotMatchRegex", "DoesNotMatchRegexIgnoreCase",
	)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type AudienceUpdateParamsVisitorLogicNotUnion struct {
	OfString   param.Opt[string]  `json:",omitzero,inline"`
	OfFloat    param.Opt[float64] `json:",omitzero,inline"`
	OfBool     param.Opt[bool]    `json:",omitzero,inline"`
	OfAnyArray []any              `json:",omitzero,inline"`
	OfAnyMap   map[string]any     `json:",omitzero,inline"`
	paramUnion
}

func (u AudienceUpdateParamsVisitorLogicNotUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfString,
		u.OfFloat,
		u.OfBool,
		u.OfAnyArray,
		u.OfAnyMap)
}
func (u *AudienceUpdateParamsVisitorLogicNotUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type AudienceUpdateParamsVisitorLogicOrUnion struct {
	OfString   param.Opt[string]  `json:",omitzero,inline"`
	OfFloat    param.Opt[float64] `json:",omitzero,inline"`
	OfBool     param.Opt[bool]    `json:",omitzero,inline"`
	OfAnyArray []any              `json:",omitzero,inline"`
	OfAnyMap   map[string]any     `json:",omitzero,inline"`
	paramUnion
}

func (u AudienceUpdateParamsVisitorLogicOrUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfString,
		u.OfFloat,
		u.OfBool,
		u.OfAnyArray,
		u.OfAnyMap)
}
func (u *AudienceUpdateParamsVisitorLogicOrUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}
