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
	"github.com/with-ours/platform-sdk-go/v2/packages/pagination"
	"github.com/with-ours/platform-sdk-go/v2/packages/param"
	"github.com/with-ours/platform-sdk-go/v2/packages/respjson"
)

// WorkflowService contains methods and other services that help with interacting
// with the ours-privacy-platform API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewWorkflowService] method instead.
type WorkflowService struct {
	Options []option.RequestOption
}

// NewWorkflowService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewWorkflowService(opts ...option.RequestOption) (r WorkflowService) {
	r = WorkflowService{}
	r.Options = opts
	return
}

// List workflows, most recently updated first, with cursor pagination and optional
// `search` (name) and `status` filters. Entries omit the definitions; fetch one
// with `GET /rest/v1/workflows/{id}`. A workflow changed while you page moves to
// the front, so it can be skipped; to change every workflow, collect the ids
// first. Workflows need the Workflows plan feature. Requires API-key scope or
// current OAuth user permission: workflow:list
func (r *WorkflowService) List(ctx context.Context, query WorkflowListParams, opts ...option.RequestOption) (res *pagination.Cursor[WorkflowListResponse], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "rest/v1/workflows"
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

// List workflows, most recently updated first, with cursor pagination and optional
// `search` (name) and `status` filters. Entries omit the definitions; fetch one
// with `GET /rest/v1/workflows/{id}`. A workflow changed while you page moves to
// the front, so it can be skipped; to change every workflow, collect the ids
// first. Workflows need the Workflows plan feature. Requires API-key scope or
// current OAuth user permission: workflow:list
func (r *WorkflowService) ListAutoPaging(ctx context.Context, query WorkflowListParams, opts ...option.RequestOption) *pagination.CursorAutoPager[WorkflowListResponse] {
	return pagination.NewCursorAutoPager(r.List(ctx, query, opts...))
}

// Create a draft workflow with a name and an empty definition. Next, send its
// trigger and steps as `definition` with `PATCH /rest/v1/workflows/{id}`, then set
// it live with `POST /rest/v1/workflows/{id}/publish`. A `send_to_destination`
// step needs a destination id from `GET /rest/v1/destinations`. Workflows need the
// Workflows plan feature. Requires API-key scope or current OAuth user permission:
// workflow:create
func (r *WorkflowService) New(ctx context.Context, body WorkflowNewParams, opts ...option.RequestOption) (res *WorkflowNewResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "rest/v1/workflows"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Fetch a workflow with its working `definition`, the `publishedDefinition` new
// runs use, its status, and `hasUnpublishedChanges`. Returns 404 when no workflow
// matches the id. Workflows need the Workflows plan feature. Requires API-key
// scope or current OAuth user permission: workflow:find
func (r *WorkflowService) Get(ctx context.Context, id string, opts ...option.RequestOption) (res *WorkflowGetResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/workflows/%s", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Edit a workflow name, description, or working `definition`. `definition`
// replaces the whole working copy and is validated on save; steps that cannot run
// yet still save, and publish reports them. A live workflow keeps running its
// published definition until `POST /rest/v1/workflows/{id}/publish`. Workflows
// need the Workflows plan feature. Requires API-key scope or current OAuth user
// permission: workflow:update
func (r *WorkflowService) Update(ctx context.Context, id string, body WorkflowUpdateParams, opts ...option.RequestOption) (res *WorkflowUpdateResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/workflows/%s", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, body, &res, opts...)
	return res, err
}

// Delete a draft or paused workflow. A live workflow must be paused first with
// `POST /rest/v1/workflows/{id}/pause`. Workflows need the Workflows plan feature.
// Requires API-key scope or current OAuth user permission: workflow:delete
func (r *WorkflowService) Delete(ctx context.Context, id string, opts ...option.RequestOption) (res *WorkflowDeleteResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/workflows/%s", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &res, opts...)
	return res, err
}

// Publish the working `definition` as the next published version and set the
// workflow live, including a paused one. New runs start once a new org version is
// published; by default this call publishes one right away (`publishAfter: true`),
// together with any other unpublished changes. The request body is optional. Pause
// it with `POST /rest/v1/workflows/{id}/pause`. Workflows need the Workflows plan
// feature. Requires API-key scope or current OAuth user permission:
// workflow:publish
func (r *WorkflowService) Publish(ctx context.Context, id string, body WorkflowPublishParams, opts ...option.RequestOption) (res *WorkflowPublishResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/workflows/%s/publish", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Pause a live workflow so it starts no new runs once a new org version is
// published; by default this call publishes one right away (`publishAfter: true`).
// It keeps its published definition; resume it with
// `POST /rest/v1/workflows/{id}/resume`, or delete it with
// `DELETE /rest/v1/workflows/{id}`. The request body is optional. Workflows need
// the Workflows plan feature. Requires API-key scope or current OAuth user
// permission: workflow:publish
func (r *WorkflowService) Pause(ctx context.Context, id string, body WorkflowPauseParams, opts ...option.RequestOption) (res *WorkflowPauseResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/workflows/%s/pause", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Set a paused workflow live again on its published definition, ignoring
// unpublished edits; use `POST /rest/v1/workflows/{id}/publish` instead to go live
// with them. By default this call publishes a new org version right away
// (`publishAfter: true`). The request body is optional. Workflows need the
// Workflows plan feature. Requires API-key scope or current OAuth user permission:
// workflow:publish
func (r *WorkflowService) Resume(ctx context.Context, id string, body WorkflowResumeParams, opts ...option.RequestOption) (res *WorkflowResumeResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/workflows/%s/resume", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

type WorkflowListResponse struct {
	ID        string `json:"id" api:"required"`
	AccountID string `json:"accountId" api:"required"`
	// True when `definition` differs from `publishedDefinition`. Always false before
	// the first publish.
	HasUnpublishedChanges bool   `json:"hasUnpublishedChanges" api:"required"`
	Name                  string `json:"name" api:"required"`
	// Increments on every publish; 0 until the first publish.
	PublishedVersion int64 `json:"publishedVersion" api:"required"`
	// `draft` has never gone live; `live` starts runs when its trigger fires; `paused`
	// starts no new runs and keeps its published definition until resumed.
	//
	// Any of "draft", "live", "paused".
	Status          WorkflowListResponseStatus `json:"status" api:"required"`
	CreatedAt       string                     `json:"createdAt" api:"nullable"`
	CreatedByUserID string                     `json:"createdByUserId" api:"nullable"`
	Description     string                     `json:"description" api:"nullable"`
	// When the workflow was last published.
	PublishedAt       string `json:"publishedAt" api:"nullable"`
	PublishedByUserID string `json:"publishedByUserId" api:"nullable"`
	UpdatedAt         string `json:"updatedAt" api:"nullable"`
	UpdatedByUserID   string `json:"updatedByUserId" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                    respjson.Field
		AccountID             respjson.Field
		HasUnpublishedChanges respjson.Field
		Name                  respjson.Field
		PublishedVersion      respjson.Field
		Status                respjson.Field
		CreatedAt             respjson.Field
		CreatedByUserID       respjson.Field
		Description           respjson.Field
		PublishedAt           respjson.Field
		PublishedByUserID     respjson.Field
		UpdatedAt             respjson.Field
		UpdatedByUserID       respjson.Field
		ExtraFields           map[string]respjson.Field
		raw                   string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkflowListResponse) RawJSON() string { return r.JSON.raw }
func (r *WorkflowListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// `draft` has never gone live; `live` starts runs when its trigger fires; `paused`
// starts no new runs and keeps its published definition until resumed.
type WorkflowListResponseStatus string

const (
	WorkflowListResponseStatusDraft  WorkflowListResponseStatus = "draft"
	WorkflowListResponseStatusLive   WorkflowListResponseStatus = "live"
	WorkflowListResponseStatusPaused WorkflowListResponseStatus = "paused"
)

type WorkflowNewResponse struct {
	ID        string `json:"id" api:"required"`
	AccountID string `json:"accountId" api:"required"`
	// The workflow graph: `trigger`, `entry`, optional `goal`, `startStepId`, and
	// `steps`. `trigger` is
	// `{ "type": "event", "eventName": "signup_completed", "where": <logic> }`;
	// audience, survey, and experiment triggers save but cannot publish yet. `entry`
	// is `{ "reentry": "once" | "after_exit" | "always", "who": <logic> }`. `steps`
	// holds up to 100 steps, each with a unique `id` (lowercase letters, digits, and
	// underscores) and a `type`; `next` names the following step, and null ends the
	// run. Steps that run today: `update_profile` (`set`:
	// `[{ "property", "value" }]`), `send_to_destination` (`destinationId` from
	// `GET /rest/v1/destinations`, `eventName` sent downstream), and `exit`. `delay`,
	// `wait_until`, `branch`, `split`, and `send_email` save but cannot publish yet. A
	// `<logic>` tree is
	// `{ "AND" | "OR": [...], "NOT": {...}, "condition": { "property", "operator", "value" } }`.
	// This is the working copy; edits reach new runs on the next publish.
	Definition map[string]any `json:"definition" api:"required"`
	// True when `definition` differs from `publishedDefinition`. Always false before
	// the first publish.
	HasUnpublishedChanges bool   `json:"hasUnpublishedChanges" api:"required"`
	Name                  string `json:"name" api:"required"`
	// Increments on every publish; 0 until the first publish.
	PublishedVersion int64 `json:"publishedVersion" api:"required"`
	// `draft` has never gone live; `live` starts runs when its trigger fires; `paused`
	// starts no new runs and keeps its published definition until resumed.
	//
	// Any of "draft", "live", "paused".
	Status          WorkflowNewResponseStatus `json:"status" api:"required"`
	CreatedAt       string                    `json:"createdAt" api:"nullable"`
	CreatedByUserID string                    `json:"createdByUserId" api:"nullable"`
	Description     string                    `json:"description" api:"nullable"`
	// When the workflow was last published.
	PublishedAt       string `json:"publishedAt" api:"nullable"`
	PublishedByUserID string `json:"publishedByUserId" api:"nullable"`
	// The definition new runs use. Null until the first publish.
	PublishedDefinition map[string]any `json:"publishedDefinition" api:"nullable"`
	UpdatedAt           string         `json:"updatedAt" api:"nullable"`
	UpdatedByUserID     string         `json:"updatedByUserId" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                    respjson.Field
		AccountID             respjson.Field
		Definition            respjson.Field
		HasUnpublishedChanges respjson.Field
		Name                  respjson.Field
		PublishedVersion      respjson.Field
		Status                respjson.Field
		CreatedAt             respjson.Field
		CreatedByUserID       respjson.Field
		Description           respjson.Field
		PublishedAt           respjson.Field
		PublishedByUserID     respjson.Field
		PublishedDefinition   respjson.Field
		UpdatedAt             respjson.Field
		UpdatedByUserID       respjson.Field
		ExtraFields           map[string]respjson.Field
		raw                   string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkflowNewResponse) RawJSON() string { return r.JSON.raw }
func (r *WorkflowNewResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// `draft` has never gone live; `live` starts runs when its trigger fires; `paused`
// starts no new runs and keeps its published definition until resumed.
type WorkflowNewResponseStatus string

const (
	WorkflowNewResponseStatusDraft  WorkflowNewResponseStatus = "draft"
	WorkflowNewResponseStatusLive   WorkflowNewResponseStatus = "live"
	WorkflowNewResponseStatusPaused WorkflowNewResponseStatus = "paused"
)

type WorkflowGetResponse struct {
	ID        string `json:"id" api:"required"`
	AccountID string `json:"accountId" api:"required"`
	// The workflow graph: `trigger`, `entry`, optional `goal`, `startStepId`, and
	// `steps`. `trigger` is
	// `{ "type": "event", "eventName": "signup_completed", "where": <logic> }`;
	// audience, survey, and experiment triggers save but cannot publish yet. `entry`
	// is `{ "reentry": "once" | "after_exit" | "always", "who": <logic> }`. `steps`
	// holds up to 100 steps, each with a unique `id` (lowercase letters, digits, and
	// underscores) and a `type`; `next` names the following step, and null ends the
	// run. Steps that run today: `update_profile` (`set`:
	// `[{ "property", "value" }]`), `send_to_destination` (`destinationId` from
	// `GET /rest/v1/destinations`, `eventName` sent downstream), and `exit`. `delay`,
	// `wait_until`, `branch`, `split`, and `send_email` save but cannot publish yet. A
	// `<logic>` tree is
	// `{ "AND" | "OR": [...], "NOT": {...}, "condition": { "property", "operator", "value" } }`.
	// This is the working copy; edits reach new runs on the next publish.
	Definition map[string]any `json:"definition" api:"required"`
	// True when `definition` differs from `publishedDefinition`. Always false before
	// the first publish.
	HasUnpublishedChanges bool   `json:"hasUnpublishedChanges" api:"required"`
	Name                  string `json:"name" api:"required"`
	// Increments on every publish; 0 until the first publish.
	PublishedVersion int64 `json:"publishedVersion" api:"required"`
	// `draft` has never gone live; `live` starts runs when its trigger fires; `paused`
	// starts no new runs and keeps its published definition until resumed.
	//
	// Any of "draft", "live", "paused".
	Status          WorkflowGetResponseStatus `json:"status" api:"required"`
	CreatedAt       string                    `json:"createdAt" api:"nullable"`
	CreatedByUserID string                    `json:"createdByUserId" api:"nullable"`
	Description     string                    `json:"description" api:"nullable"`
	// When the workflow was last published.
	PublishedAt       string `json:"publishedAt" api:"nullable"`
	PublishedByUserID string `json:"publishedByUserId" api:"nullable"`
	// The definition new runs use. Null until the first publish.
	PublishedDefinition map[string]any `json:"publishedDefinition" api:"nullable"`
	UpdatedAt           string         `json:"updatedAt" api:"nullable"`
	UpdatedByUserID     string         `json:"updatedByUserId" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                    respjson.Field
		AccountID             respjson.Field
		Definition            respjson.Field
		HasUnpublishedChanges respjson.Field
		Name                  respjson.Field
		PublishedVersion      respjson.Field
		Status                respjson.Field
		CreatedAt             respjson.Field
		CreatedByUserID       respjson.Field
		Description           respjson.Field
		PublishedAt           respjson.Field
		PublishedByUserID     respjson.Field
		PublishedDefinition   respjson.Field
		UpdatedAt             respjson.Field
		UpdatedByUserID       respjson.Field
		ExtraFields           map[string]respjson.Field
		raw                   string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkflowGetResponse) RawJSON() string { return r.JSON.raw }
func (r *WorkflowGetResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// `draft` has never gone live; `live` starts runs when its trigger fires; `paused`
// starts no new runs and keeps its published definition until resumed.
type WorkflowGetResponseStatus string

const (
	WorkflowGetResponseStatusDraft  WorkflowGetResponseStatus = "draft"
	WorkflowGetResponseStatusLive   WorkflowGetResponseStatus = "live"
	WorkflowGetResponseStatusPaused WorkflowGetResponseStatus = "paused"
)

type WorkflowUpdateResponse struct {
	ID        string `json:"id" api:"required"`
	AccountID string `json:"accountId" api:"required"`
	// The workflow graph: `trigger`, `entry`, optional `goal`, `startStepId`, and
	// `steps`. `trigger` is
	// `{ "type": "event", "eventName": "signup_completed", "where": <logic> }`;
	// audience, survey, and experiment triggers save but cannot publish yet. `entry`
	// is `{ "reentry": "once" | "after_exit" | "always", "who": <logic> }`. `steps`
	// holds up to 100 steps, each with a unique `id` (lowercase letters, digits, and
	// underscores) and a `type`; `next` names the following step, and null ends the
	// run. Steps that run today: `update_profile` (`set`:
	// `[{ "property", "value" }]`), `send_to_destination` (`destinationId` from
	// `GET /rest/v1/destinations`, `eventName` sent downstream), and `exit`. `delay`,
	// `wait_until`, `branch`, `split`, and `send_email` save but cannot publish yet. A
	// `<logic>` tree is
	// `{ "AND" | "OR": [...], "NOT": {...}, "condition": { "property", "operator", "value" } }`.
	// This is the working copy; edits reach new runs on the next publish.
	Definition map[string]any `json:"definition" api:"required"`
	// True when `definition` differs from `publishedDefinition`. Always false before
	// the first publish.
	HasUnpublishedChanges bool   `json:"hasUnpublishedChanges" api:"required"`
	Name                  string `json:"name" api:"required"`
	// Increments on every publish; 0 until the first publish.
	PublishedVersion int64 `json:"publishedVersion" api:"required"`
	// `draft` has never gone live; `live` starts runs when its trigger fires; `paused`
	// starts no new runs and keeps its published definition until resumed.
	//
	// Any of "draft", "live", "paused".
	Status          WorkflowUpdateResponseStatus `json:"status" api:"required"`
	CreatedAt       string                       `json:"createdAt" api:"nullable"`
	CreatedByUserID string                       `json:"createdByUserId" api:"nullable"`
	Description     string                       `json:"description" api:"nullable"`
	// When the workflow was last published.
	PublishedAt       string `json:"publishedAt" api:"nullable"`
	PublishedByUserID string `json:"publishedByUserId" api:"nullable"`
	// The definition new runs use. Null until the first publish.
	PublishedDefinition map[string]any `json:"publishedDefinition" api:"nullable"`
	UpdatedAt           string         `json:"updatedAt" api:"nullable"`
	UpdatedByUserID     string         `json:"updatedByUserId" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                    respjson.Field
		AccountID             respjson.Field
		Definition            respjson.Field
		HasUnpublishedChanges respjson.Field
		Name                  respjson.Field
		PublishedVersion      respjson.Field
		Status                respjson.Field
		CreatedAt             respjson.Field
		CreatedByUserID       respjson.Field
		Description           respjson.Field
		PublishedAt           respjson.Field
		PublishedByUserID     respjson.Field
		PublishedDefinition   respjson.Field
		UpdatedAt             respjson.Field
		UpdatedByUserID       respjson.Field
		ExtraFields           map[string]respjson.Field
		raw                   string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkflowUpdateResponse) RawJSON() string { return r.JSON.raw }
func (r *WorkflowUpdateResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// `draft` has never gone live; `live` starts runs when its trigger fires; `paused`
// starts no new runs and keeps its published definition until resumed.
type WorkflowUpdateResponseStatus string

const (
	WorkflowUpdateResponseStatusDraft  WorkflowUpdateResponseStatus = "draft"
	WorkflowUpdateResponseStatusLive   WorkflowUpdateResponseStatus = "live"
	WorkflowUpdateResponseStatusPaused WorkflowUpdateResponseStatus = "paused"
)

type WorkflowDeleteResponse struct {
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
func (r WorkflowDeleteResponse) RawJSON() string { return r.JSON.raw }
func (r *WorkflowDeleteResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WorkflowPublishResponse struct {
	// `published` when a new version went out with this change; `pending_publish` when
	// it waits for the next version publish.
	//
	// Any of "published", "pending_publish".
	PublishStatus WorkflowPublishResponsePublishStatus `json:"publishStatus" api:"required"`
	Workflow      WorkflowPublishResponseWorkflow      `json:"workflow" api:"required"`
	// Unpublished version changes found when the change was made, including this one.
	// Null when no publish was requested or the changes could not be counted.
	ConcurrentVersionChanges float64 `json:"concurrentVersionChanges" api:"nullable"`
	// Why the change waits, when `publishStatus` is `pending_publish`: `not_requested`
	// (`publishAfter: false`), `impersonation` (a support session never publishes),
	// `no_publish_access` (the key lacks `version:publish`), `no_changes`,
	// `blocked_by_configuration` (your setup blocks publishing, most often a web
	// source with no allowed domains; fix it in Settings, then publish a version), or
	// `publish_failed` (try `POST /rest/v1/versions`). Null when published.
	//
	// Any of "not_requested", "impersonation", "no_publish_access", "no_changes",
	// "blocked_by_configuration", "publish_failed".
	PendingReason WorkflowPublishResponsePendingReason `json:"pendingReason" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		PublishStatus            respjson.Field
		Workflow                 respjson.Field
		ConcurrentVersionChanges respjson.Field
		PendingReason            respjson.Field
		ExtraFields              map[string]respjson.Field
		raw                      string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkflowPublishResponse) RawJSON() string { return r.JSON.raw }
func (r *WorkflowPublishResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// `published` when a new version went out with this change; `pending_publish` when
// it waits for the next version publish.
type WorkflowPublishResponsePublishStatus string

const (
	WorkflowPublishResponsePublishStatusPublished      WorkflowPublishResponsePublishStatus = "published"
	WorkflowPublishResponsePublishStatusPendingPublish WorkflowPublishResponsePublishStatus = "pending_publish"
)

type WorkflowPublishResponseWorkflow struct {
	ID        string `json:"id" api:"required"`
	AccountID string `json:"accountId" api:"required"`
	// The workflow graph: `trigger`, `entry`, optional `goal`, `startStepId`, and
	// `steps`. `trigger` is
	// `{ "type": "event", "eventName": "signup_completed", "where": <logic> }`;
	// audience, survey, and experiment triggers save but cannot publish yet. `entry`
	// is `{ "reentry": "once" | "after_exit" | "always", "who": <logic> }`. `steps`
	// holds up to 100 steps, each with a unique `id` (lowercase letters, digits, and
	// underscores) and a `type`; `next` names the following step, and null ends the
	// run. Steps that run today: `update_profile` (`set`:
	// `[{ "property", "value" }]`), `send_to_destination` (`destinationId` from
	// `GET /rest/v1/destinations`, `eventName` sent downstream), and `exit`. `delay`,
	// `wait_until`, `branch`, `split`, and `send_email` save but cannot publish yet. A
	// `<logic>` tree is
	// `{ "AND" | "OR": [...], "NOT": {...}, "condition": { "property", "operator", "value" } }`.
	// This is the working copy; edits reach new runs on the next publish.
	Definition map[string]any `json:"definition" api:"required"`
	// True when `definition` differs from `publishedDefinition`. Always false before
	// the first publish.
	HasUnpublishedChanges bool   `json:"hasUnpublishedChanges" api:"required"`
	Name                  string `json:"name" api:"required"`
	// Increments on every publish; 0 until the first publish.
	PublishedVersion int64 `json:"publishedVersion" api:"required"`
	// `draft` has never gone live; `live` starts runs when its trigger fires; `paused`
	// starts no new runs and keeps its published definition until resumed.
	//
	// Any of "draft", "live", "paused".
	Status          string `json:"status" api:"required"`
	CreatedAt       string `json:"createdAt" api:"nullable"`
	CreatedByUserID string `json:"createdByUserId" api:"nullable"`
	Description     string `json:"description" api:"nullable"`
	// When the workflow was last published.
	PublishedAt       string `json:"publishedAt" api:"nullable"`
	PublishedByUserID string `json:"publishedByUserId" api:"nullable"`
	// The definition new runs use. Null until the first publish.
	PublishedDefinition map[string]any `json:"publishedDefinition" api:"nullable"`
	UpdatedAt           string         `json:"updatedAt" api:"nullable"`
	UpdatedByUserID     string         `json:"updatedByUserId" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                    respjson.Field
		AccountID             respjson.Field
		Definition            respjson.Field
		HasUnpublishedChanges respjson.Field
		Name                  respjson.Field
		PublishedVersion      respjson.Field
		Status                respjson.Field
		CreatedAt             respjson.Field
		CreatedByUserID       respjson.Field
		Description           respjson.Field
		PublishedAt           respjson.Field
		PublishedByUserID     respjson.Field
		PublishedDefinition   respjson.Field
		UpdatedAt             respjson.Field
		UpdatedByUserID       respjson.Field
		ExtraFields           map[string]respjson.Field
		raw                   string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkflowPublishResponseWorkflow) RawJSON() string { return r.JSON.raw }
func (r *WorkflowPublishResponseWorkflow) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Why the change waits, when `publishStatus` is `pending_publish`: `not_requested`
// (`publishAfter: false`), `impersonation` (a support session never publishes),
// `no_publish_access` (the key lacks `version:publish`), `no_changes`,
// `blocked_by_configuration` (your setup blocks publishing, most often a web
// source with no allowed domains; fix it in Settings, then publish a version), or
// `publish_failed` (try `POST /rest/v1/versions`). Null when published.
type WorkflowPublishResponsePendingReason string

const (
	WorkflowPublishResponsePendingReasonNotRequested           WorkflowPublishResponsePendingReason = "not_requested"
	WorkflowPublishResponsePendingReasonImpersonation          WorkflowPublishResponsePendingReason = "impersonation"
	WorkflowPublishResponsePendingReasonNoPublishAccess        WorkflowPublishResponsePendingReason = "no_publish_access"
	WorkflowPublishResponsePendingReasonNoChanges              WorkflowPublishResponsePendingReason = "no_changes"
	WorkflowPublishResponsePendingReasonBlockedByConfiguration WorkflowPublishResponsePendingReason = "blocked_by_configuration"
	WorkflowPublishResponsePendingReasonPublishFailed          WorkflowPublishResponsePendingReason = "publish_failed"
)

type WorkflowPauseResponse struct {
	// `published` when a new version went out with this change; `pending_publish` when
	// it waits for the next version publish.
	//
	// Any of "published", "pending_publish".
	PublishStatus WorkflowPauseResponsePublishStatus `json:"publishStatus" api:"required"`
	Workflow      WorkflowPauseResponseWorkflow      `json:"workflow" api:"required"`
	// Unpublished version changes found when the change was made, including this one.
	// Null when no publish was requested or the changes could not be counted.
	ConcurrentVersionChanges float64 `json:"concurrentVersionChanges" api:"nullable"`
	// Why the change waits, when `publishStatus` is `pending_publish`: `not_requested`
	// (`publishAfter: false`), `impersonation` (a support session never publishes),
	// `no_publish_access` (the key lacks `version:publish`), `no_changes`,
	// `blocked_by_configuration` (your setup blocks publishing, most often a web
	// source with no allowed domains; fix it in Settings, then publish a version), or
	// `publish_failed` (try `POST /rest/v1/versions`). Null when published.
	//
	// Any of "not_requested", "impersonation", "no_publish_access", "no_changes",
	// "blocked_by_configuration", "publish_failed".
	PendingReason WorkflowPauseResponsePendingReason `json:"pendingReason" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		PublishStatus            respjson.Field
		Workflow                 respjson.Field
		ConcurrentVersionChanges respjson.Field
		PendingReason            respjson.Field
		ExtraFields              map[string]respjson.Field
		raw                      string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkflowPauseResponse) RawJSON() string { return r.JSON.raw }
func (r *WorkflowPauseResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// `published` when a new version went out with this change; `pending_publish` when
// it waits for the next version publish.
type WorkflowPauseResponsePublishStatus string

const (
	WorkflowPauseResponsePublishStatusPublished      WorkflowPauseResponsePublishStatus = "published"
	WorkflowPauseResponsePublishStatusPendingPublish WorkflowPauseResponsePublishStatus = "pending_publish"
)

type WorkflowPauseResponseWorkflow struct {
	ID        string `json:"id" api:"required"`
	AccountID string `json:"accountId" api:"required"`
	// The workflow graph: `trigger`, `entry`, optional `goal`, `startStepId`, and
	// `steps`. `trigger` is
	// `{ "type": "event", "eventName": "signup_completed", "where": <logic> }`;
	// audience, survey, and experiment triggers save but cannot publish yet. `entry`
	// is `{ "reentry": "once" | "after_exit" | "always", "who": <logic> }`. `steps`
	// holds up to 100 steps, each with a unique `id` (lowercase letters, digits, and
	// underscores) and a `type`; `next` names the following step, and null ends the
	// run. Steps that run today: `update_profile` (`set`:
	// `[{ "property", "value" }]`), `send_to_destination` (`destinationId` from
	// `GET /rest/v1/destinations`, `eventName` sent downstream), and `exit`. `delay`,
	// `wait_until`, `branch`, `split`, and `send_email` save but cannot publish yet. A
	// `<logic>` tree is
	// `{ "AND" | "OR": [...], "NOT": {...}, "condition": { "property", "operator", "value" } }`.
	// This is the working copy; edits reach new runs on the next publish.
	Definition map[string]any `json:"definition" api:"required"`
	// True when `definition` differs from `publishedDefinition`. Always false before
	// the first publish.
	HasUnpublishedChanges bool   `json:"hasUnpublishedChanges" api:"required"`
	Name                  string `json:"name" api:"required"`
	// Increments on every publish; 0 until the first publish.
	PublishedVersion int64 `json:"publishedVersion" api:"required"`
	// `draft` has never gone live; `live` starts runs when its trigger fires; `paused`
	// starts no new runs and keeps its published definition until resumed.
	//
	// Any of "draft", "live", "paused".
	Status          string `json:"status" api:"required"`
	CreatedAt       string `json:"createdAt" api:"nullable"`
	CreatedByUserID string `json:"createdByUserId" api:"nullable"`
	Description     string `json:"description" api:"nullable"`
	// When the workflow was last published.
	PublishedAt       string `json:"publishedAt" api:"nullable"`
	PublishedByUserID string `json:"publishedByUserId" api:"nullable"`
	// The definition new runs use. Null until the first publish.
	PublishedDefinition map[string]any `json:"publishedDefinition" api:"nullable"`
	UpdatedAt           string         `json:"updatedAt" api:"nullable"`
	UpdatedByUserID     string         `json:"updatedByUserId" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                    respjson.Field
		AccountID             respjson.Field
		Definition            respjson.Field
		HasUnpublishedChanges respjson.Field
		Name                  respjson.Field
		PublishedVersion      respjson.Field
		Status                respjson.Field
		CreatedAt             respjson.Field
		CreatedByUserID       respjson.Field
		Description           respjson.Field
		PublishedAt           respjson.Field
		PublishedByUserID     respjson.Field
		PublishedDefinition   respjson.Field
		UpdatedAt             respjson.Field
		UpdatedByUserID       respjson.Field
		ExtraFields           map[string]respjson.Field
		raw                   string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkflowPauseResponseWorkflow) RawJSON() string { return r.JSON.raw }
func (r *WorkflowPauseResponseWorkflow) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Why the change waits, when `publishStatus` is `pending_publish`: `not_requested`
// (`publishAfter: false`), `impersonation` (a support session never publishes),
// `no_publish_access` (the key lacks `version:publish`), `no_changes`,
// `blocked_by_configuration` (your setup blocks publishing, most often a web
// source with no allowed domains; fix it in Settings, then publish a version), or
// `publish_failed` (try `POST /rest/v1/versions`). Null when published.
type WorkflowPauseResponsePendingReason string

const (
	WorkflowPauseResponsePendingReasonNotRequested           WorkflowPauseResponsePendingReason = "not_requested"
	WorkflowPauseResponsePendingReasonImpersonation          WorkflowPauseResponsePendingReason = "impersonation"
	WorkflowPauseResponsePendingReasonNoPublishAccess        WorkflowPauseResponsePendingReason = "no_publish_access"
	WorkflowPauseResponsePendingReasonNoChanges              WorkflowPauseResponsePendingReason = "no_changes"
	WorkflowPauseResponsePendingReasonBlockedByConfiguration WorkflowPauseResponsePendingReason = "blocked_by_configuration"
	WorkflowPauseResponsePendingReasonPublishFailed          WorkflowPauseResponsePendingReason = "publish_failed"
)

type WorkflowResumeResponse struct {
	// `published` when a new version went out with this change; `pending_publish` when
	// it waits for the next version publish.
	//
	// Any of "published", "pending_publish".
	PublishStatus WorkflowResumeResponsePublishStatus `json:"publishStatus" api:"required"`
	Workflow      WorkflowResumeResponseWorkflow      `json:"workflow" api:"required"`
	// Unpublished version changes found when the change was made, including this one.
	// Null when no publish was requested or the changes could not be counted.
	ConcurrentVersionChanges float64 `json:"concurrentVersionChanges" api:"nullable"`
	// Why the change waits, when `publishStatus` is `pending_publish`: `not_requested`
	// (`publishAfter: false`), `impersonation` (a support session never publishes),
	// `no_publish_access` (the key lacks `version:publish`), `no_changes`,
	// `blocked_by_configuration` (your setup blocks publishing, most often a web
	// source with no allowed domains; fix it in Settings, then publish a version), or
	// `publish_failed` (try `POST /rest/v1/versions`). Null when published.
	//
	// Any of "not_requested", "impersonation", "no_publish_access", "no_changes",
	// "blocked_by_configuration", "publish_failed".
	PendingReason WorkflowResumeResponsePendingReason `json:"pendingReason" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		PublishStatus            respjson.Field
		Workflow                 respjson.Field
		ConcurrentVersionChanges respjson.Field
		PendingReason            respjson.Field
		ExtraFields              map[string]respjson.Field
		raw                      string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkflowResumeResponse) RawJSON() string { return r.JSON.raw }
func (r *WorkflowResumeResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// `published` when a new version went out with this change; `pending_publish` when
// it waits for the next version publish.
type WorkflowResumeResponsePublishStatus string

const (
	WorkflowResumeResponsePublishStatusPublished      WorkflowResumeResponsePublishStatus = "published"
	WorkflowResumeResponsePublishStatusPendingPublish WorkflowResumeResponsePublishStatus = "pending_publish"
)

type WorkflowResumeResponseWorkflow struct {
	ID        string `json:"id" api:"required"`
	AccountID string `json:"accountId" api:"required"`
	// The workflow graph: `trigger`, `entry`, optional `goal`, `startStepId`, and
	// `steps`. `trigger` is
	// `{ "type": "event", "eventName": "signup_completed", "where": <logic> }`;
	// audience, survey, and experiment triggers save but cannot publish yet. `entry`
	// is `{ "reentry": "once" | "after_exit" | "always", "who": <logic> }`. `steps`
	// holds up to 100 steps, each with a unique `id` (lowercase letters, digits, and
	// underscores) and a `type`; `next` names the following step, and null ends the
	// run. Steps that run today: `update_profile` (`set`:
	// `[{ "property", "value" }]`), `send_to_destination` (`destinationId` from
	// `GET /rest/v1/destinations`, `eventName` sent downstream), and `exit`. `delay`,
	// `wait_until`, `branch`, `split`, and `send_email` save but cannot publish yet. A
	// `<logic>` tree is
	// `{ "AND" | "OR": [...], "NOT": {...}, "condition": { "property", "operator", "value" } }`.
	// This is the working copy; edits reach new runs on the next publish.
	Definition map[string]any `json:"definition" api:"required"`
	// True when `definition` differs from `publishedDefinition`. Always false before
	// the first publish.
	HasUnpublishedChanges bool   `json:"hasUnpublishedChanges" api:"required"`
	Name                  string `json:"name" api:"required"`
	// Increments on every publish; 0 until the first publish.
	PublishedVersion int64 `json:"publishedVersion" api:"required"`
	// `draft` has never gone live; `live` starts runs when its trigger fires; `paused`
	// starts no new runs and keeps its published definition until resumed.
	//
	// Any of "draft", "live", "paused".
	Status          string `json:"status" api:"required"`
	CreatedAt       string `json:"createdAt" api:"nullable"`
	CreatedByUserID string `json:"createdByUserId" api:"nullable"`
	Description     string `json:"description" api:"nullable"`
	// When the workflow was last published.
	PublishedAt       string `json:"publishedAt" api:"nullable"`
	PublishedByUserID string `json:"publishedByUserId" api:"nullable"`
	// The definition new runs use. Null until the first publish.
	PublishedDefinition map[string]any `json:"publishedDefinition" api:"nullable"`
	UpdatedAt           string         `json:"updatedAt" api:"nullable"`
	UpdatedByUserID     string         `json:"updatedByUserId" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                    respjson.Field
		AccountID             respjson.Field
		Definition            respjson.Field
		HasUnpublishedChanges respjson.Field
		Name                  respjson.Field
		PublishedVersion      respjson.Field
		Status                respjson.Field
		CreatedAt             respjson.Field
		CreatedByUserID       respjson.Field
		Description           respjson.Field
		PublishedAt           respjson.Field
		PublishedByUserID     respjson.Field
		PublishedDefinition   respjson.Field
		UpdatedAt             respjson.Field
		UpdatedByUserID       respjson.Field
		ExtraFields           map[string]respjson.Field
		raw                   string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkflowResumeResponseWorkflow) RawJSON() string { return r.JSON.raw }
func (r *WorkflowResumeResponseWorkflow) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Why the change waits, when `publishStatus` is `pending_publish`: `not_requested`
// (`publishAfter: false`), `impersonation` (a support session never publishes),
// `no_publish_access` (the key lacks `version:publish`), `no_changes`,
// `blocked_by_configuration` (your setup blocks publishing, most often a web
// source with no allowed domains; fix it in Settings, then publish a version), or
// `publish_failed` (try `POST /rest/v1/versions`). Null when published.
type WorkflowResumeResponsePendingReason string

const (
	WorkflowResumeResponsePendingReasonNotRequested           WorkflowResumeResponsePendingReason = "not_requested"
	WorkflowResumeResponsePendingReasonImpersonation          WorkflowResumeResponsePendingReason = "impersonation"
	WorkflowResumeResponsePendingReasonNoPublishAccess        WorkflowResumeResponsePendingReason = "no_publish_access"
	WorkflowResumeResponsePendingReasonNoChanges              WorkflowResumeResponsePendingReason = "no_changes"
	WorkflowResumeResponsePendingReasonBlockedByConfiguration WorkflowResumeResponsePendingReason = "blocked_by_configuration"
	WorkflowResumeResponsePendingReasonPublishFailed          WorkflowResumeResponsePendingReason = "publish_failed"
)

type WorkflowListParams struct {
	// Maximum number of items to return. Defaults to 25; values below 1 are clamped to
	// 1 and values above 100 are clamped to 100.
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// Opaque pagination cursor from pagination.nextCursor in the previous response. Do
	// not decode or modify it. Malformed cursors return 400 Bad Request.
	Cursor param.Opt[string] `query:"cursor,omitzero" json:"-"`
	// Case-insensitive match on the workflow name.
	Search param.Opt[string] `query:"search,omitzero" json:"-"`
	// `draft` has never gone live; `live` starts runs when its trigger fires; `paused`
	// starts no new runs and keeps its published definition until resumed.
	//
	// Any of "draft", "live", "paused".
	Status WorkflowListParamsStatus `query:"status,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [WorkflowListParams]'s query parameters as `url.Values`.
func (r WorkflowListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// `draft` has never gone live; `live` starts runs when its trigger fires; `paused`
// starts no new runs and keeps its published definition until resumed.
type WorkflowListParamsStatus string

const (
	WorkflowListParamsStatusDraft  WorkflowListParamsStatus = "draft"
	WorkflowListParamsStatusLive   WorkflowListParamsStatus = "live"
	WorkflowListParamsStatusPaused WorkflowListParamsStatus = "paused"
)

type WorkflowNewParams struct {
	// Workflow name shown in the dashboard.
	Name string `json:"name" api:"required"`
	// What the workflow is for, shown under its name.
	Description param.Opt[string] `json:"description,omitzero"`
	paramObj
}

func (r WorkflowNewParams) MarshalJSON() (data []byte, err error) {
	type shadow WorkflowNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkflowNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WorkflowUpdateParams struct {
	// New description; null clears it.
	Description param.Opt[string] `json:"description,omitzero"`
	// New workflow name.
	Name param.Opt[string] `json:"name,omitzero"`
	// The workflow graph: `trigger`, `entry`, optional `goal`, `startStepId`, and
	// `steps`. `trigger` is
	// `{ "type": "event", "eventName": "signup_completed", "where": <logic> }`;
	// audience, survey, and experiment triggers save but cannot publish yet. `entry`
	// is `{ "reentry": "once" | "after_exit" | "always", "who": <logic> }`. `steps`
	// holds up to 100 steps, each with a unique `id` (lowercase letters, digits, and
	// underscores) and a `type`; `next` names the following step, and null ends the
	// run. Steps that run today: `update_profile` (`set`:
	// `[{ "property", "value" }]`), `send_to_destination` (`destinationId` from
	// `GET /rest/v1/destinations`, `eventName` sent downstream), and `exit`. `delay`,
	// `wait_until`, `branch`, `split`, and `send_email` save but cannot publish yet. A
	// `<logic>` tree is
	// `{ "AND" | "OR": [...], "NOT": {...}, "condition": { "property", "operator", "value" } }`.
	// Replaces the whole working copy. It is validated on save, and errors name the
	// failing path. A live workflow keeps running its published definition until the
	// next publish.
	Definition map[string]any `json:"definition,omitzero"`
	paramObj
}

func (r WorkflowUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow WorkflowUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkflowUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WorkflowPublishParams struct {
	// Publish a new org version right away so the change reaches incoming events.
	// Defaults to true. Needs version publish access; without it, or when `false`, the
	// change waits for the next version publish, `publishStatus` is `pending_publish`,
	// and `pendingReason` says why. Other unpublished changes go out in the same
	// version.
	PublishAfter param.Opt[bool] `json:"publishAfter,omitzero"`
	paramObj
}

func (r WorkflowPublishParams) MarshalJSON() (data []byte, err error) {
	type shadow WorkflowPublishParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkflowPublishParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WorkflowPauseParams struct {
	// Publish a new org version right away so the change reaches incoming events.
	// Defaults to true. Needs version publish access; without it, or when `false`, the
	// change waits for the next version publish, `publishStatus` is `pending_publish`,
	// and `pendingReason` says why. Other unpublished changes go out in the same
	// version.
	PublishAfter param.Opt[bool] `json:"publishAfter,omitzero"`
	paramObj
}

func (r WorkflowPauseParams) MarshalJSON() (data []byte, err error) {
	type shadow WorkflowPauseParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkflowPauseParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WorkflowResumeParams struct {
	// Publish a new org version right away so the change reaches incoming events.
	// Defaults to true. Needs version publish access; without it, or when `false`, the
	// change waits for the next version publish, `publishStatus` is `pending_publish`,
	// and `pendingReason` says why. Other unpublished changes go out in the same
	// version.
	PublishAfter param.Opt[bool] `json:"publishAfter,omitzero"`
	paramObj
}

func (r WorkflowResumeParams) MarshalJSON() (data []byte, err error) {
	type shadow WorkflowResumeParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkflowResumeParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
