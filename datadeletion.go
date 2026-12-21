// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package oursprivacy

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/with-ours/platform-sdk-go/v2/internal/apijson"
	"github.com/with-ours/platform-sdk-go/v2/internal/requestconfig"
	"github.com/with-ours/platform-sdk-go/v2/option"
	"github.com/with-ours/platform-sdk-go/v2/packages/param"
	"github.com/with-ours/platform-sdk-go/v2/packages/respjson"
)

// DataDeletionService contains methods and other services that help with
// interacting with the ours-privacy-platform API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewDataDeletionService] method instead.
type DataDeletionService struct {
	Options []option.RequestOption
}

// NewDataDeletionService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewDataDeletionService(opts ...option.RequestOption) (r DataDeletionService) {
	r = DataDeletionService{}
	r.Options = opts
	return
}

// Queue a permanent deletion of everything Ours stores about the people these
// visitor IDs, emails, or external IDs identify: events, dispatches, visitor
// profiles, sessions, session replays, and caches. Up to 2,000 identifiers,
// matched inside your account only and never by IP address. Send a unique
// `clientRequestKey`: retrying with the same key and body returns the original
// deletion, and the same key with a different body returns 409. Set `dryRun` to
// see what would be deleted without deleting anything. Poll
// `GET /rest/v1/data-deletions/{id}` for progress. Requires the
// privacy:delete-subject-data scope, which only admins hold by default. Requires
// API-key scope or current OAuth user permission: privacy:delete-subject-data
func (r *DataDeletionService) New(ctx context.Context, body DataDeletionNewParams, opts ...option.RequestOption) (res *DataDeletionNewResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "rest/v1/data-deletions"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Retrieve a deletion's state, its Mixpanel-style task status, how many visitors
// it matched, and its progress in each store. It never returns the identifiers you
// sent. Another account's deletion returns 404. Requires API-key scope or current
// OAuth user permission: privacy:delete-subject-data
func (r *DataDeletionService) Get(ctx context.Context, id string, opts ...option.RequestOption) (res *DataDeletionGetResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/data-deletions/%s", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Stop a deletion before anything is deleted. A pending deletion becomes
// `canceled` at once. One a run has picked up but not started deleting keeps its
// state with `cancelRequested: true` until the run stops, then becomes `canceled`.
// Canceling a canceled deletion returns it again. Poll
// `GET /rest/v1/data-deletions/{id}` to see it end. Another account's deletion
// returns 404. Requires API-key scope or current OAuth user permission:
// privacy:delete-subject-data
func (r *DataDeletionService) Cancel(ctx context.Context, id string, opts ...option.RequestOption) (res *DataDeletionCancelResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/data-deletions/%s/cancel", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

type DataDeletionNewResponse struct {
	// Data deletion ID.
	ID string `json:"id" api:"required"`
	// Whether a cancel can still stop it before anything is deleted.
	Cancelable bool `json:"cancelable" api:"required"`
	// Whether a cancel was requested.
	CancelRequested bool `json:"cancelRequested" api:"required"`
	// The regulation the request was made under.
	//
	// Any of "GDPR", "CCPA".
	ComplianceType DataDeletionNewResponseComplianceType `json:"complianceType" api:"required"`
	// ISO 8601 timestamp when the request was created.
	CreatedAt time.Time `json:"createdAt" api:"required" format:"date-time"`
	// Whether this request only reports what it would delete.
	DryRun bool `json:"dryRun" api:"required"`
	// A fixed message when the deletion failed or is retrying, or null.
	Error string `json:"error" api:"required"`
	// ISO 8601 timestamp when it reached a final state, or null.
	FinishedAt string `json:"finishedAt" api:"required"`
	// Distinct visitors the identifiers resolved to. A request that matched no
	// visitors completes at once.
	MatchedVisitorCount int64 `json:"matchedVisitorCount" api:"required"`
	// Whether a failed attempt will be retried automatically.
	Retrying bool `json:"retrying" api:"required"`
	// ISO 8601 timestamp when a run started on it, or null.
	StartedAt string `json:"startedAt" api:"required"`
	// pending until a run picks it up, planning while it finds the rows, running while
	// it deletes, verifying while it re-reads every store, then completed, failed, or
	// canceled.
	//
	// Any of "pending", "planning", "running", "verifying", "completed", "failed",
	// "canceled".
	State DataDeletionNewResponseState `json:"state" api:"required"`
	// The same state as a Mixpanel GDPR API task status.
	//
	// Any of "PENDING", "STAGING", "STARTED", "SUCCESS", "FAILURE", "REVOKED".
	Status DataDeletionNewResponseStatus `json:"status" api:"required"`
	// Progress in each store. Empty until the deletion is planned.
	Stores []DataDeletionNewResponseStore `json:"stores" api:"required"`
	// ISO 8601 timestamp of the last change.
	UpdatedAt time.Time `json:"updatedAt" api:"required" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                  respjson.Field
		Cancelable          respjson.Field
		CancelRequested     respjson.Field
		ComplianceType      respjson.Field
		CreatedAt           respjson.Field
		DryRun              respjson.Field
		Error               respjson.Field
		FinishedAt          respjson.Field
		MatchedVisitorCount respjson.Field
		Retrying            respjson.Field
		StartedAt           respjson.Field
		State               respjson.Field
		Status              respjson.Field
		Stores              respjson.Field
		UpdatedAt           respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r DataDeletionNewResponse) RawJSON() string { return r.JSON.raw }
func (r *DataDeletionNewResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The regulation the request was made under.
type DataDeletionNewResponseComplianceType string

const (
	DataDeletionNewResponseComplianceTypeGdpr DataDeletionNewResponseComplianceType = "GDPR"
	DataDeletionNewResponseComplianceTypeCcpa DataDeletionNewResponseComplianceType = "CCPA"
)

// pending until a run picks it up, planning while it finds the rows, running while
// it deletes, verifying while it re-reads every store, then completed, failed, or
// canceled.
type DataDeletionNewResponseState string

const (
	DataDeletionNewResponseStatePending   DataDeletionNewResponseState = "pending"
	DataDeletionNewResponseStatePlanning  DataDeletionNewResponseState = "planning"
	DataDeletionNewResponseStateRunning   DataDeletionNewResponseState = "running"
	DataDeletionNewResponseStateVerifying DataDeletionNewResponseState = "verifying"
	DataDeletionNewResponseStateCompleted DataDeletionNewResponseState = "completed"
	DataDeletionNewResponseStateFailed    DataDeletionNewResponseState = "failed"
	DataDeletionNewResponseStateCanceled  DataDeletionNewResponseState = "canceled"
)

// The same state as a Mixpanel GDPR API task status.
type DataDeletionNewResponseStatus string

const (
	DataDeletionNewResponseStatusPending DataDeletionNewResponseStatus = "PENDING"
	DataDeletionNewResponseStatusStaging DataDeletionNewResponseStatus = "STAGING"
	DataDeletionNewResponseStatusStarted DataDeletionNewResponseStatus = "STARTED"
	DataDeletionNewResponseStatusSuccess DataDeletionNewResponseStatus = "SUCCESS"
	DataDeletionNewResponseStatusFailure DataDeletionNewResponseStatus = "FAILURE"
	DataDeletionNewResponseStatusRevoked DataDeletionNewResponseStatus = "REVOKED"
)

type DataDeletionNewResponseStore struct {
	// planned before deletion, deleted once removed, verified once a re-read found
	// nothing left, skipped when the store held nothing, failed on error.
	//
	// Any of "planned", "skipped", "deleted", "verified", "failed".
	Status string `json:"status" api:"required"`
	// Where Ours keeps this copy of the data.
	//
	// Any of "events", "dispatches", "visitorProfiles", "sessions", "sessionReplays",
	// "caches".
	Store string `json:"store" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		Store       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r DataDeletionNewResponseStore) RawJSON() string { return r.JSON.raw }
func (r *DataDeletionNewResponseStore) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DataDeletionGetResponse struct {
	// Data deletion ID.
	ID string `json:"id" api:"required"`
	// Whether a cancel can still stop it before anything is deleted.
	Cancelable bool `json:"cancelable" api:"required"`
	// Whether a cancel was requested.
	CancelRequested bool `json:"cancelRequested" api:"required"`
	// The regulation the request was made under.
	//
	// Any of "GDPR", "CCPA".
	ComplianceType DataDeletionGetResponseComplianceType `json:"complianceType" api:"required"`
	// ISO 8601 timestamp when the request was created.
	CreatedAt time.Time `json:"createdAt" api:"required" format:"date-time"`
	// Whether this request only reports what it would delete.
	DryRun bool `json:"dryRun" api:"required"`
	// A fixed message when the deletion failed or is retrying, or null.
	Error string `json:"error" api:"required"`
	// ISO 8601 timestamp when it reached a final state, or null.
	FinishedAt string `json:"finishedAt" api:"required"`
	// Distinct visitors the identifiers resolved to. A request that matched no
	// visitors completes at once.
	MatchedVisitorCount int64 `json:"matchedVisitorCount" api:"required"`
	// Whether a failed attempt will be retried automatically.
	Retrying bool `json:"retrying" api:"required"`
	// ISO 8601 timestamp when a run started on it, or null.
	StartedAt string `json:"startedAt" api:"required"`
	// pending until a run picks it up, planning while it finds the rows, running while
	// it deletes, verifying while it re-reads every store, then completed, failed, or
	// canceled.
	//
	// Any of "pending", "planning", "running", "verifying", "completed", "failed",
	// "canceled".
	State DataDeletionGetResponseState `json:"state" api:"required"`
	// The same state as a Mixpanel GDPR API task status.
	//
	// Any of "PENDING", "STAGING", "STARTED", "SUCCESS", "FAILURE", "REVOKED".
	Status DataDeletionGetResponseStatus `json:"status" api:"required"`
	// Progress in each store. Empty until the deletion is planned.
	Stores []DataDeletionGetResponseStore `json:"stores" api:"required"`
	// ISO 8601 timestamp of the last change.
	UpdatedAt time.Time `json:"updatedAt" api:"required" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                  respjson.Field
		Cancelable          respjson.Field
		CancelRequested     respjson.Field
		ComplianceType      respjson.Field
		CreatedAt           respjson.Field
		DryRun              respjson.Field
		Error               respjson.Field
		FinishedAt          respjson.Field
		MatchedVisitorCount respjson.Field
		Retrying            respjson.Field
		StartedAt           respjson.Field
		State               respjson.Field
		Status              respjson.Field
		Stores              respjson.Field
		UpdatedAt           respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r DataDeletionGetResponse) RawJSON() string { return r.JSON.raw }
func (r *DataDeletionGetResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The regulation the request was made under.
type DataDeletionGetResponseComplianceType string

const (
	DataDeletionGetResponseComplianceTypeGdpr DataDeletionGetResponseComplianceType = "GDPR"
	DataDeletionGetResponseComplianceTypeCcpa DataDeletionGetResponseComplianceType = "CCPA"
)

// pending until a run picks it up, planning while it finds the rows, running while
// it deletes, verifying while it re-reads every store, then completed, failed, or
// canceled.
type DataDeletionGetResponseState string

const (
	DataDeletionGetResponseStatePending   DataDeletionGetResponseState = "pending"
	DataDeletionGetResponseStatePlanning  DataDeletionGetResponseState = "planning"
	DataDeletionGetResponseStateRunning   DataDeletionGetResponseState = "running"
	DataDeletionGetResponseStateVerifying DataDeletionGetResponseState = "verifying"
	DataDeletionGetResponseStateCompleted DataDeletionGetResponseState = "completed"
	DataDeletionGetResponseStateFailed    DataDeletionGetResponseState = "failed"
	DataDeletionGetResponseStateCanceled  DataDeletionGetResponseState = "canceled"
)

// The same state as a Mixpanel GDPR API task status.
type DataDeletionGetResponseStatus string

const (
	DataDeletionGetResponseStatusPending DataDeletionGetResponseStatus = "PENDING"
	DataDeletionGetResponseStatusStaging DataDeletionGetResponseStatus = "STAGING"
	DataDeletionGetResponseStatusStarted DataDeletionGetResponseStatus = "STARTED"
	DataDeletionGetResponseStatusSuccess DataDeletionGetResponseStatus = "SUCCESS"
	DataDeletionGetResponseStatusFailure DataDeletionGetResponseStatus = "FAILURE"
	DataDeletionGetResponseStatusRevoked DataDeletionGetResponseStatus = "REVOKED"
)

type DataDeletionGetResponseStore struct {
	// planned before deletion, deleted once removed, verified once a re-read found
	// nothing left, skipped when the store held nothing, failed on error.
	//
	// Any of "planned", "skipped", "deleted", "verified", "failed".
	Status string `json:"status" api:"required"`
	// Where Ours keeps this copy of the data.
	//
	// Any of "events", "dispatches", "visitorProfiles", "sessions", "sessionReplays",
	// "caches".
	Store string `json:"store" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		Store       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r DataDeletionGetResponseStore) RawJSON() string { return r.JSON.raw }
func (r *DataDeletionGetResponseStore) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DataDeletionCancelResponse struct {
	// Data deletion ID.
	ID string `json:"id" api:"required"`
	// Whether a cancel can still stop it before anything is deleted.
	Cancelable bool `json:"cancelable" api:"required"`
	// Whether a cancel was requested.
	CancelRequested bool `json:"cancelRequested" api:"required"`
	// The regulation the request was made under.
	//
	// Any of "GDPR", "CCPA".
	ComplianceType DataDeletionCancelResponseComplianceType `json:"complianceType" api:"required"`
	// ISO 8601 timestamp when the request was created.
	CreatedAt time.Time `json:"createdAt" api:"required" format:"date-time"`
	// Whether this request only reports what it would delete.
	DryRun bool `json:"dryRun" api:"required"`
	// A fixed message when the deletion failed or is retrying, or null.
	Error string `json:"error" api:"required"`
	// ISO 8601 timestamp when it reached a final state, or null.
	FinishedAt string `json:"finishedAt" api:"required"`
	// Distinct visitors the identifiers resolved to. A request that matched no
	// visitors completes at once.
	MatchedVisitorCount int64 `json:"matchedVisitorCount" api:"required"`
	// Whether a failed attempt will be retried automatically.
	Retrying bool `json:"retrying" api:"required"`
	// ISO 8601 timestamp when a run started on it, or null.
	StartedAt string `json:"startedAt" api:"required"`
	// pending until a run picks it up, planning while it finds the rows, running while
	// it deletes, verifying while it re-reads every store, then completed, failed, or
	// canceled.
	//
	// Any of "pending", "planning", "running", "verifying", "completed", "failed",
	// "canceled".
	State DataDeletionCancelResponseState `json:"state" api:"required"`
	// The same state as a Mixpanel GDPR API task status.
	//
	// Any of "PENDING", "STAGING", "STARTED", "SUCCESS", "FAILURE", "REVOKED".
	Status DataDeletionCancelResponseStatus `json:"status" api:"required"`
	// Progress in each store. Empty until the deletion is planned.
	Stores []DataDeletionCancelResponseStore `json:"stores" api:"required"`
	// ISO 8601 timestamp of the last change.
	UpdatedAt time.Time `json:"updatedAt" api:"required" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                  respjson.Field
		Cancelable          respjson.Field
		CancelRequested     respjson.Field
		ComplianceType      respjson.Field
		CreatedAt           respjson.Field
		DryRun              respjson.Field
		Error               respjson.Field
		FinishedAt          respjson.Field
		MatchedVisitorCount respjson.Field
		Retrying            respjson.Field
		StartedAt           respjson.Field
		State               respjson.Field
		Status              respjson.Field
		Stores              respjson.Field
		UpdatedAt           respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r DataDeletionCancelResponse) RawJSON() string { return r.JSON.raw }
func (r *DataDeletionCancelResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The regulation the request was made under.
type DataDeletionCancelResponseComplianceType string

const (
	DataDeletionCancelResponseComplianceTypeGdpr DataDeletionCancelResponseComplianceType = "GDPR"
	DataDeletionCancelResponseComplianceTypeCcpa DataDeletionCancelResponseComplianceType = "CCPA"
)

// pending until a run picks it up, planning while it finds the rows, running while
// it deletes, verifying while it re-reads every store, then completed, failed, or
// canceled.
type DataDeletionCancelResponseState string

const (
	DataDeletionCancelResponseStatePending   DataDeletionCancelResponseState = "pending"
	DataDeletionCancelResponseStatePlanning  DataDeletionCancelResponseState = "planning"
	DataDeletionCancelResponseStateRunning   DataDeletionCancelResponseState = "running"
	DataDeletionCancelResponseStateVerifying DataDeletionCancelResponseState = "verifying"
	DataDeletionCancelResponseStateCompleted DataDeletionCancelResponseState = "completed"
	DataDeletionCancelResponseStateFailed    DataDeletionCancelResponseState = "failed"
	DataDeletionCancelResponseStateCanceled  DataDeletionCancelResponseState = "canceled"
)

// The same state as a Mixpanel GDPR API task status.
type DataDeletionCancelResponseStatus string

const (
	DataDeletionCancelResponseStatusPending DataDeletionCancelResponseStatus = "PENDING"
	DataDeletionCancelResponseStatusStaging DataDeletionCancelResponseStatus = "STAGING"
	DataDeletionCancelResponseStatusStarted DataDeletionCancelResponseStatus = "STARTED"
	DataDeletionCancelResponseStatusSuccess DataDeletionCancelResponseStatus = "SUCCESS"
	DataDeletionCancelResponseStatusFailure DataDeletionCancelResponseStatus = "FAILURE"
	DataDeletionCancelResponseStatusRevoked DataDeletionCancelResponseStatus = "REVOKED"
)

type DataDeletionCancelResponseStore struct {
	// planned before deletion, deleted once removed, verified once a re-read found
	// nothing left, skipped when the store held nothing, failed on error.
	//
	// Any of "planned", "skipped", "deleted", "verified", "failed".
	Status string `json:"status" api:"required"`
	// Where Ours keeps this copy of the data.
	//
	// Any of "events", "dispatches", "visitorProfiles", "sessions", "sessionReplays",
	// "caches".
	Store string `json:"store" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		Store       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r DataDeletionCancelResponseStore) RawJSON() string { return r.JSON.raw }
func (r *DataDeletionCancelResponseStore) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DataDeletionNewParams struct {
	// Your unique key for this request, such as a UUID. Retrying with the same key and
	// body returns the original request; the same key with a different body
	// returns 409.
	ClientRequestKey string `json:"clientRequestKey" api:"required"`
	// The regulation the request is made under. Recorded with the request.
	//
	// Any of "GDPR", "CCPA".
	ComplianceType DataDeletionNewParamsComplianceType `json:"complianceType,omitzero" api:"required"`
	// Resolve the identifiers and report what would be deleted without deleting
	// anything. Defaults to false.
	DryRun param.Opt[bool] `json:"dryRun,omitzero"`
	// Email addresses whose visitors to delete. Matched case-insensitively against the
	// emails your sources sent. Up to 2,000 across visitorIds, emails, and externalIds
	// together.
	Emails []string `json:"emails,omitzero" format:"email"`
	// External user IDs whose visitors to delete, as your sources sent them (ingest
	// trims and keeps up to 2,000 characters). Up to 2,000 across visitorIds, emails,
	// and externalIds together.
	ExternalIDs []string `json:"externalIds,omitzero"`
	// Exact Ours visitor IDs to delete. Leading and trailing spaces are significant.
	// Up to 2,000 across visitorIds, emails, and externalIds together.
	VisitorIDs []string `json:"visitorIds,omitzero"`
	paramObj
}

func (r DataDeletionNewParams) MarshalJSON() (data []byte, err error) {
	type shadow DataDeletionNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *DataDeletionNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The regulation the request is made under. Recorded with the request.
type DataDeletionNewParamsComplianceType string

const (
	DataDeletionNewParamsComplianceTypeGdpr DataDeletionNewParamsComplianceType = "GDPR"
	DataDeletionNewParamsComplianceTypeCcpa DataDeletionNewParamsComplianceType = "CCPA"
)
