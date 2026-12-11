// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package oursprivacy

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"

	"github.com/with-ours/platform-sdk-go/v2/internal/apijson"
	"github.com/with-ours/platform-sdk-go/v2/internal/apiquery"
	"github.com/with-ours/platform-sdk-go/v2/internal/requestconfig"
	"github.com/with-ours/platform-sdk-go/v2/option"
	"github.com/with-ours/platform-sdk-go/v2/packages/param"
	"github.com/with-ours/platform-sdk-go/v2/packages/respjson"
)

// AllowedEventService contains methods and other services that help with
// interacting with the ours-privacy-platform API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewAllowedEventService] method instead.
type AllowedEventService struct {
	Options []option.RequestOption
}

// NewAllowedEventService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewAllowedEventService(opts ...option.RequestOption) (r AllowedEventService) {
	r = AllowedEventService{}
	r.Options = opts
	return
}

// List every allowed event for this account. Allowed events sit between sources
// and destinations in the dispatch flow — only inbound events whose `event` field
// matches the `name` of an allowed event (case-insensitive) can be routed to that
// event's `destinationIds`. Events without a matching allowed event are dropped.
// The list is not paginated; the per-account count is bounded. System events
// (names beginning with `$`, e.g. `$heatmap_click`) are hidden from the response —
// only `$identify` is creatable as an allowed event. Requires API-key scope or
// current OAuth user permission: allowedEvent:list
func (r *AllowedEventService) List(ctx context.Context, opts ...option.RequestOption) (res *AllowedEventListResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "rest/v1/allowed-events"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Create a new allowed event for this account.
//
//   - `name` is required, trimmed, case-insensitively unique within the account, and
//     rejected if it exceeds the platform event-name length limit.
//   - Names starting with `$` are reserved for system events. Only `$identify` is
//     accepted.
//   - `destinationIds` is optional. Unknown ids and ids belonging to other accounts
//     are silently filtered out at write time (the destination must exist on this
//     account to be saved). A workflow destination (`type: Workflow`) is refused
//     with 409, since only its workflow links it.
//
// Returns the full entity so callers can read the server-assigned `id`,
// `createdAt`, and the filtered `destinationIds` without a follow-up GET. Known
// input failures (duplicate name, name length, `$`-prefix reservation, empty name,
// workflow destination) are returned as HTTP 409 with the reason in the response
// `error` field. Requires API-key scope or current OAuth user permission:
// allowedEvent:create
func (r *AllowedEventService) New(ctx context.Context, body AllowedEventNewParams, opts ...option.RequestOption) (res *AllowedEventNewResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "rest/v1/allowed-events"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Fetch a single allowed event by id. Returns 404 when no record matches the
// supplied id or it belongs to a different account. Requires API-key scope or
// current OAuth user permission: allowedEvent:find
func (r *AllowedEventService) Get(ctx context.Context, id string, opts ...option.RequestOption) (res *AllowedEventGetResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/allowed-events/%s", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Partially update an allowed event. Only the fields you send are changed; omitted
// fields keep their current value.
//
//   - `destinationIds` is replaced wholesale when sent — the canonical way to add or
//     remove a destination is to fetch, modify the array, and PATCH it back. Stale
//     ids (deleted destinations or destinations on another account) are silently
//     filtered out at write time. Workflow destinations (`type: Workflow`) the event
//     already routes to stay even when left out, and adding a new one is refused
//     with 409.
//   - `name` is subject to the same rules as create: case-insensitive uniqueness,
//     length cap, `$`-prefix reservation.
//   - `trigger` accepts `null` to clear the existing value.
//
// Returns the full entity. Known input failures (duplicate name, length,
// `$`-prefix, empty name, workflow destination) are returned as HTTP 409 with the
// reason in the response `error` field. Requires API-key scope or current OAuth
// user permission: allowedEvent:update
func (r *AllowedEventService) Update(ctx context.Context, id string, body AllowedEventUpdateParams, opts ...option.RequestOption) (res *AllowedEventUpdateResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/allowed-events/%s", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, body, &res, opts...)
	return res, err
}

// Delete an allowed event. After deletion, inbound events whose `event` field
// matches the deleted name are no longer routed and are dropped at the allow-list
// stage of the dispatch flow. Requires API-key scope or current OAuth user
// permission: allowedEvent:delete
func (r *AllowedEventService) Delete(ctx context.Context, id string, opts ...option.RequestOption) (res *bool, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/allowed-events/%s", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &res, opts...)
	return res, err
}

// Route this event to one more destination, leaving its other destinations
// unchanged. Unlike PATCH, which replaces `destinationIds` wholesale, this cannot
// drop a destination another caller added since you last read the event. Adding a
// destination that is already routed changes nothing and returns the event. Find
// destination ids with `GET /destinations`; undo with
// `DELETE /allowed-events/{id}/destinations`. Requires API-key scope or current
// OAuth user permission: allowedEvent:update
func (r *AllowedEventService) AddDestination(ctx context.Context, id string, body AllowedEventAddDestinationParams, opts ...option.RequestOption) (res *AllowedEventAddDestinationResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/allowed-events/%s/destinations", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Stop routing this event to one destination, identified by the `destinationId`
// query parameter, leaving its other destinations unchanged. The destination and
// the allowed event are not deleted. Removing a destination that is not routed
// changes nothing and returns the event. Requires API-key scope or current OAuth
// user permission: allowedEvent:update
func (r *AllowedEventService) RemoveDestination(ctx context.Context, id string, body AllowedEventRemoveDestinationParams, opts ...option.RequestOption) (res *AllowedEventRemoveDestinationResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/allowed-events/%s/destinations", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, body, &res, opts...)
	return res, err
}

type AllowedEventListResponse struct {
	Entities []AllowedEventListResponseEntity `json:"entities" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Entities    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AllowedEventListResponse) RawJSON() string { return r.JSON.raw }
func (r *AllowedEventListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AllowedEventListResponseEntity struct {
	// Server-assigned UUID for this allowed event.
	ID string `json:"id" api:"required"`
	// ISO 8601 timestamp when the allowed event was created.
	CreatedAt string `json:"createdAt" api:"required"`
	// Destinations that receive this event. Empty array means the event is allowed but
	// routed nowhere (effectively dropped). Add or remove one destination with `POST`
	// or `DELETE /allowed-events/{id}/destinations`; PATCH replaces this list
	// wholesale.
	DestinationIDs []string `json:"destinationIds" api:"required"`
	// Case-insensitive event name. Inbound events whose `event` field matches this
	// value are gated through this allowed event. Reserved: names starting with `$`
	// are system events and cannot be created (except `$identify`).
	Name string `json:"name" api:"required"`
	// Optional free-form trigger description. Not used by the dispatch pipeline —
	// surfaced in the dashboard so teams can record where each event fires.
	Trigger string `json:"trigger" api:"nullable"`
	// ISO 8601 timestamp of the last PATCH. Equal to createdAt on a freshly created
	// event.
	UpdatedAt string `json:"updatedAt" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID             respjson.Field
		CreatedAt      respjson.Field
		DestinationIDs respjson.Field
		Name           respjson.Field
		Trigger        respjson.Field
		UpdatedAt      respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AllowedEventListResponseEntity) RawJSON() string { return r.JSON.raw }
func (r *AllowedEventListResponseEntity) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AllowedEventNewResponse struct {
	// Server-assigned UUID for this allowed event.
	ID string `json:"id" api:"required"`
	// ISO 8601 timestamp when the allowed event was created.
	CreatedAt string `json:"createdAt" api:"required"`
	// Destinations that receive this event. Empty array means the event is allowed but
	// routed nowhere (effectively dropped). Add or remove one destination with `POST`
	// or `DELETE /allowed-events/{id}/destinations`; PATCH replaces this list
	// wholesale.
	DestinationIDs []string `json:"destinationIds" api:"required"`
	// Case-insensitive event name. Inbound events whose `event` field matches this
	// value are gated through this allowed event. Reserved: names starting with `$`
	// are system events and cannot be created (except `$identify`).
	Name string `json:"name" api:"required"`
	// Optional free-form trigger description. Not used by the dispatch pipeline —
	// surfaced in the dashboard so teams can record where each event fires.
	Trigger string `json:"trigger" api:"nullable"`
	// ISO 8601 timestamp of the last PATCH. Equal to createdAt on a freshly created
	// event.
	UpdatedAt string `json:"updatedAt" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID             respjson.Field
		CreatedAt      respjson.Field
		DestinationIDs respjson.Field
		Name           respjson.Field
		Trigger        respjson.Field
		UpdatedAt      respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AllowedEventNewResponse) RawJSON() string { return r.JSON.raw }
func (r *AllowedEventNewResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AllowedEventGetResponse struct {
	// Server-assigned UUID for this allowed event.
	ID string `json:"id" api:"required"`
	// ISO 8601 timestamp when the allowed event was created.
	CreatedAt string `json:"createdAt" api:"required"`
	// Destinations that receive this event. Empty array means the event is allowed but
	// routed nowhere (effectively dropped). Add or remove one destination with `POST`
	// or `DELETE /allowed-events/{id}/destinations`; PATCH replaces this list
	// wholesale.
	DestinationIDs []string `json:"destinationIds" api:"required"`
	// Case-insensitive event name. Inbound events whose `event` field matches this
	// value are gated through this allowed event. Reserved: names starting with `$`
	// are system events and cannot be created (except `$identify`).
	Name string `json:"name" api:"required"`
	// Optional free-form trigger description. Not used by the dispatch pipeline —
	// surfaced in the dashboard so teams can record where each event fires.
	Trigger string `json:"trigger" api:"nullable"`
	// ISO 8601 timestamp of the last PATCH. Equal to createdAt on a freshly created
	// event.
	UpdatedAt string `json:"updatedAt" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID             respjson.Field
		CreatedAt      respjson.Field
		DestinationIDs respjson.Field
		Name           respjson.Field
		Trigger        respjson.Field
		UpdatedAt      respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AllowedEventGetResponse) RawJSON() string { return r.JSON.raw }
func (r *AllowedEventGetResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AllowedEventUpdateResponse struct {
	// Server-assigned UUID for this allowed event.
	ID string `json:"id" api:"required"`
	// ISO 8601 timestamp when the allowed event was created.
	CreatedAt string `json:"createdAt" api:"required"`
	// Destinations that receive this event. Empty array means the event is allowed but
	// routed nowhere (effectively dropped). Add or remove one destination with `POST`
	// or `DELETE /allowed-events/{id}/destinations`; PATCH replaces this list
	// wholesale.
	DestinationIDs []string `json:"destinationIds" api:"required"`
	// Case-insensitive event name. Inbound events whose `event` field matches this
	// value are gated through this allowed event. Reserved: names starting with `$`
	// are system events and cannot be created (except `$identify`).
	Name string `json:"name" api:"required"`
	// Optional free-form trigger description. Not used by the dispatch pipeline —
	// surfaced in the dashboard so teams can record where each event fires.
	Trigger string `json:"trigger" api:"nullable"`
	// ISO 8601 timestamp of the last PATCH. Equal to createdAt on a freshly created
	// event.
	UpdatedAt string `json:"updatedAt" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID             respjson.Field
		CreatedAt      respjson.Field
		DestinationIDs respjson.Field
		Name           respjson.Field
		Trigger        respjson.Field
		UpdatedAt      respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AllowedEventUpdateResponse) RawJSON() string { return r.JSON.raw }
func (r *AllowedEventUpdateResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AllowedEventAddDestinationResponse struct {
	// Server-assigned UUID for this allowed event.
	ID string `json:"id" api:"required"`
	// ISO 8601 timestamp when the allowed event was created.
	CreatedAt string `json:"createdAt" api:"required"`
	// Destinations that receive this event. Empty array means the event is allowed but
	// routed nowhere (effectively dropped). Add or remove one destination with `POST`
	// or `DELETE /allowed-events/{id}/destinations`; PATCH replaces this list
	// wholesale.
	DestinationIDs []string `json:"destinationIds" api:"required"`
	// Case-insensitive event name. Inbound events whose `event` field matches this
	// value are gated through this allowed event. Reserved: names starting with `$`
	// are system events and cannot be created (except `$identify`).
	Name string `json:"name" api:"required"`
	// Optional free-form trigger description. Not used by the dispatch pipeline —
	// surfaced in the dashboard so teams can record where each event fires.
	Trigger string `json:"trigger" api:"nullable"`
	// ISO 8601 timestamp of the last PATCH. Equal to createdAt on a freshly created
	// event.
	UpdatedAt string `json:"updatedAt" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID             respjson.Field
		CreatedAt      respjson.Field
		DestinationIDs respjson.Field
		Name           respjson.Field
		Trigger        respjson.Field
		UpdatedAt      respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AllowedEventAddDestinationResponse) RawJSON() string { return r.JSON.raw }
func (r *AllowedEventAddDestinationResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AllowedEventRemoveDestinationResponse struct {
	// Server-assigned UUID for this allowed event.
	ID string `json:"id" api:"required"`
	// ISO 8601 timestamp when the allowed event was created.
	CreatedAt string `json:"createdAt" api:"required"`
	// Destinations that receive this event. Empty array means the event is allowed but
	// routed nowhere (effectively dropped). Add or remove one destination with `POST`
	// or `DELETE /allowed-events/{id}/destinations`; PATCH replaces this list
	// wholesale.
	DestinationIDs []string `json:"destinationIds" api:"required"`
	// Case-insensitive event name. Inbound events whose `event` field matches this
	// value are gated through this allowed event. Reserved: names starting with `$`
	// are system events and cannot be created (except `$identify`).
	Name string `json:"name" api:"required"`
	// Optional free-form trigger description. Not used by the dispatch pipeline —
	// surfaced in the dashboard so teams can record where each event fires.
	Trigger string `json:"trigger" api:"nullable"`
	// ISO 8601 timestamp of the last PATCH. Equal to createdAt on a freshly created
	// event.
	UpdatedAt string `json:"updatedAt" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID             respjson.Field
		CreatedAt      respjson.Field
		DestinationIDs respjson.Field
		Name           respjson.Field
		Trigger        respjson.Field
		UpdatedAt      respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AllowedEventRemoveDestinationResponse) RawJSON() string { return r.JSON.raw }
func (r *AllowedEventRemoveDestinationResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AllowedEventNewParams struct {
	Name           string   `json:"name" api:"required"`
	DestinationIDs []string `json:"destinationIds,omitzero"`
	paramObj
}

func (r AllowedEventNewParams) MarshalJSON() (data []byte, err error) {
	type shadow AllowedEventNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AllowedEventNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AllowedEventUpdateParams struct {
	// New event name. Subject to the same rules as create: case-insensitive uniqueness
	// within the account, max length enforced by the platform, and the `$`-prefix
	// reservation (only `$identify` is allowed). Omit to leave the name unchanged.
	Name param.Opt[string] `json:"name,omitzero"`
	// Free-form trigger description shown in the dashboard. Send `null` to clear. Not
	// used by the dispatch pipeline.
	Trigger param.Opt[string] `json:"trigger,omitzero"`
	// Destinations that should receive this event. Wholesale replacement — the sent
	// list becomes the new value. Stale IDs (destinations from another account or
	// deleted destinations) are silently filtered out at write time. Send `[]` to gate
	// the event from every destination.
	DestinationIDs []string `json:"destinationIds,omitzero"`
	paramObj
}

func (r AllowedEventUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow AllowedEventUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AllowedEventUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AllowedEventAddDestinationParams struct {
	// A destination on this account. Use list_destinations or GET /destinations to
	// find it. A missing id and another account’s id return the same 400.
	DestinationID string `json:"destinationId" api:"required" format:"uuid"`
	paramObj
}

func (r AllowedEventAddDestinationParams) MarshalJSON() (data []byte, err error) {
	type shadow AllowedEventAddDestinationParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AllowedEventAddDestinationParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AllowedEventRemoveDestinationParams struct {
	// A destination on this account. Use list_destinations or GET /destinations to
	// find it. A missing id and another account’s id return the same 400.
	DestinationID string `query:"destinationId" api:"required" format:"uuid" json:"-"`
	paramObj
}

// URLQuery serializes [AllowedEventRemoveDestinationParams]'s query parameters as
// `url.Values`.
func (r AllowedEventRemoveDestinationParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
