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

// FlagService contains methods and other services that help with interacting with
// the ours-privacy-platform API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewFlagService] method instead.
type FlagService struct {
	Options []option.RequestOption
}

// NewFlagService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewFlagService(opts ...option.RequestOption) (r FlagService) {
	r = FlagService{}
	r.Options = opts
	return
}

// List feature flags, most recently changed first. Each flag includes its
// variants, targeting, rollout, folder, and change log. Filter by `status`,
// `folder`, and free-text `search` on ID, key, name, and description; filters
// combine with AND. Experiments are listed under `GET /experiments`. Requires
// API-key scope or current OAuth user permission: experiment:list
func (r *FlagService) List(ctx context.Context, query FlagListParams, opts ...option.RequestOption) (res *pagination.Cursor[FlagListResponse], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "rest/v1/flags"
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

// List feature flags, most recently changed first. Each flag includes its
// variants, targeting, rollout, folder, and change log. Filter by `status`,
// `folder`, and free-text `search` on ID, key, name, and description; filters
// combine with AND. Experiments are listed under `GET /experiments`. Requires
// API-key scope or current OAuth user permission: experiment:list
func (r *FlagService) ListAutoPaging(ctx context.Context, query FlagListParams, opts ...option.RequestOption) *pagination.CursorAutoPager[FlagListResponse] {
	return pagination.NewCursorAutoPager(r.List(ctx, query, opts...))
}

// Create a feature flag in `draft`. A `boolean` flag gets one variant, `on`, with
// value `true`; a `multivariate` flag needs 2 to 20 variants whose weights
// total 100. A draft serves nothing until `POST /flags/{id}/start`. Invalid keys,
// variants, or weights return 400; a key already used by a flag or experiment
// returns 409 with code `FLAG_KEY_IN_USE`. Requires API-key scope or current OAuth
// user permission: experiment:create
func (r *FlagService) New(ctx context.Context, body FlagNewParams, opts ...option.RequestOption) (res *FlagNewResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "rest/v1/flags"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Retrieve one feature flag with its variants, targeting, rollout, released
// variant, folder, and change log. Missing IDs and IDs this credential cannot
// access return the same 404. Requires API-key scope or current OAuth user
// permission: experiment:find
func (r *FlagService) Get(ctx context.Context, id string, opts ...option.RequestOption) (res *FlagGetResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/flags/%s", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Partially update a feature flag. Only the fields you send change;
// `targetingRules` and `variants` replace the saved value as a whole. Edits to a
// flag that is `on` go live immediately and are recorded in the change log. While
// a flag is `on`, variant keys cannot be added, removed, or renamed (409
// `FLAG_VARIANTS_LOCKED`); archived flags cannot be edited (409 `FLAG_ARCHIVED`).
// Missing IDs and IDs this credential cannot access return the same 404. Requires
// API-key scope or current OAuth user permission: experiment:update
func (r *FlagService) Update(ctx context.Context, id string, body FlagUpdateParams, opts ...option.RequestOption) (res *FlagUpdateResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/flags/%s", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, body, &res, opts...)
	return res, err
}

// Delete a `draft` flag. A flag that has left draft returns 409 `FLAG_NOT_DRAFT`;
// archive it with `POST /flags/{id}/archive` so it keeps its history. Missing IDs
// and IDs this credential cannot access return the same 404. Requires API-key
// scope or current OAuth user permission: experiment:delete
func (r *FlagService) Delete(ctx context.Context, id string, opts ...option.RequestOption) (res *bool, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/flags/%s", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &res, opts...)
	return res, err
}

// Turn a flag on so it serves variants to eligible visitors. Publishes
// immediately. Starting a flag that is already on changes nothing. Missing IDs and
// IDs this credential cannot access return the same 404. Requires API-key scope or
// current OAuth user permission: experiment:start
func (r *FlagService) Start(ctx context.Context, id string, opts ...option.RequestOption) (res *FlagStartResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/flags/%s/start", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

// Turn a flag off so it serves nothing and keeps its setup. Publishes when the
// flag was on. Stopping an archived or draft flag moves it to `off`, which is how
// an archived flag comes back. Missing IDs and IDs this credential cannot access
// return the same 404. Requires API-key scope or current OAuth user permission:
// experiment:stop
func (r *FlagService) Stop(ctx context.Context, id string, opts ...option.RequestOption) (res *FlagStopResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/flags/%s/stop", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

// Retire a flag: it serves nothing, clears any released variant, and keeps its
// history. Publishes when the flag was on. Bring it back as `off` with
// `POST /flags/{id}/stop`. Missing IDs and IDs this credential cannot access
// return the same 404. Requires API-key scope or current OAuth user permission:
// experiment:stop
func (r *FlagService) Archive(ctx context.Context, id string, opts ...option.RequestOption) (res *FlagArchiveResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/flags/%s/archive", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

// Serve one variant to every eligible visitor, ignoring the rollout percentage.
// Goes live immediately when the flag is `on`; otherwise it is saved for when the
// flag starts. Reverse with `POST /flags/{id}/end-rollout`. A variant from another
// flag returns 400; an archived flag returns 409 `FLAG_ARCHIVED`. Missing IDs and
// IDs this credential cannot access return the same 404. Requires API-key scope or
// current OAuth user permission: experiment:update
func (r *FlagService) Rollout(ctx context.Context, id string, body FlagRolloutParams, opts ...option.RequestOption) (res *FlagRolloutResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/flags/%s/rollout", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Count the distinct visitors who got each variant of a flag, in total and per
// day. Send `goalEvent` to also count how many of them did that event after they
// first got the variant in the window. These are counts, not a significance test;
// use an experiment to compare variants. Missing IDs and IDs this credential
// cannot access return the same 404. Requires API-key scope or current OAuth user
// permission: experiment:find
func (r *FlagService) Results(ctx context.Context, id string, query FlagResultsParams, opts ...option.RequestOption) (res *FlagResultsResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/flags/%s/results", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Stop serving the released variant so visitors return to their own variants under
// the rollout percentage. Ending when nothing is released changes nothing. Missing
// IDs and IDs this credential cannot access return the same 404. Requires API-key
// scope or current OAuth user permission: experiment:update
func (r *FlagService) EndRollout(ctx context.Context, id string, opts ...option.RequestOption) (res *FlagEndRolloutResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/flags/%s/end-rollout", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

type FlagListResponse struct {
	// Flag ID.
	ID string `json:"id" api:"required"`
	// Changes made after the flag left draft, oldest first.
	ChangeLog []FlagListResponseChangeLog `json:"changeLog" api:"required"`
	// ISO 8601 creation time.
	CreatedAt string `json:"createdAt" api:"required"`
	// Stable code-facing key passed to `getFlag(key)` and `isFlagEnabled(key)`.
	Key string `json:"key" api:"required"`
	// `boolean` flags have one variant, `on`, with value `true`. Every other flag is
	// `multivariate`.
	//
	// Any of "boolean", "multivariate".
	Kind FlagListResponseKind `json:"kind" api:"required"`
	// Human-readable name.
	Name string `json:"name" api:"required"`
	// Percentage of eligible visitors (0 to 100) who receive a variant. A visitor
	// keeps the same variant as the rollout grows; lowering it drops visitors from the
	// flag.
	RolloutPercentage int64 `json:"rolloutPercentage" api:"required"`
	// Lifecycle state. `draft` is being set up and serves nothing. `on` serves
	// variants to eligible visitors. `off` serves nothing and keeps its setup.
	// `archived` is retired and serves nothing until it is unarchived.
	//
	// Any of "archived", "draft", "off", "on".
	Status FlagListResponseStatus `json:"status" api:"required"`
	// Variants a visitor can receive, in creation order.
	Variants []FlagListResponseVariant `json:"variants" api:"required"`
	// What the flag does, if described.
	Description string `json:"description" api:"nullable"`
	// Organization folder this flag is filed in, or `null` when unassigned. Filter the
	// list by it with `folder`.
	FolderID string `json:"folderId" api:"nullable"`
	// True while visitors still get the version before the latest change, because that
	// change is saved but not published. Null when this could not be checked.
	IsPendingPublish bool `json:"isPendingPublish" api:"nullable"`
	// When set, every eligible visitor receives this variant regardless of the
	// rollout. Set it with `POST /flags/{id}/rollout`; clear it with
	// `POST /flags/{id}/end-rollout`.
	ReleasedVariantID string `json:"releasedVariantId" api:"nullable"`
	// Who is eligible. Visitors who do not match receive no variant.
	TargetingRules FlagListResponseTargetingRules `json:"targetingRules" api:"nullable"`
	// ISO 8601 time of the last update, if any.
	UpdatedAt string `json:"updatedAt" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                respjson.Field
		ChangeLog         respjson.Field
		CreatedAt         respjson.Field
		Key               respjson.Field
		Kind              respjson.Field
		Name              respjson.Field
		RolloutPercentage respjson.Field
		Status            respjson.Field
		Variants          respjson.Field
		Description       respjson.Field
		FolderID          respjson.Field
		IsPendingPublish  respjson.Field
		ReleasedVariantID respjson.Field
		TargetingRules    respjson.Field
		UpdatedAt         respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FlagListResponse) RawJSON() string { return r.JSON.raw }
func (r *FlagListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FlagListResponseChangeLog struct {
	// ISO 8601 time of the change.
	At string `json:"at" api:"required"`
	// What changed.
	Note string `json:"note" api:"required"`
	// User who made the change, when known.
	UserID string `json:"userId" api:"nullable"`
	// Display name of that user; null for API-key changes and unknown users.
	UserName string `json:"userName" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		At          respjson.Field
		Note        respjson.Field
		UserID      respjson.Field
		UserName    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FlagListResponseChangeLog) RawJSON() string { return r.JSON.raw }
func (r *FlagListResponseChangeLog) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// `boolean` flags have one variant, `on`, with value `true`. Every other flag is
// `multivariate`.
type FlagListResponseKind string

const (
	FlagListResponseKindBoolean      FlagListResponseKind = "boolean"
	FlagListResponseKindMultivariate FlagListResponseKind = "multivariate"
)

// Lifecycle state. `draft` is being set up and serves nothing. `on` serves
// variants to eligible visitors. `off` serves nothing and keeps its setup.
// `archived` is retired and serves nothing until it is unarchived.
type FlagListResponseStatus string

const (
	FlagListResponseStatusArchived FlagListResponseStatus = "archived"
	FlagListResponseStatusDraft    FlagListResponseStatus = "draft"
	FlagListResponseStatusOff      FlagListResponseStatus = "off"
	FlagListResponseStatusOn       FlagListResponseStatus = "on"
)

type FlagListResponseVariant struct {
	// Variant ID. Pass it to `POST /flags/{id}/rollout` to serve this variant to
	// everyone.
	ID string `json:"id" api:"required"`
	// Code-facing variant key, returned as `getFlag(key).variant` in the browser.
	Key string `json:"key" api:"required"`
	// Share of the flag's rollout, as a whole-number percentage. Weights total 100.
	Weight int64 `json:"weight" api:"required"`
	// JSON value your code receives with this variant: a string, number, boolean,
	// array, object, or null. At most 4096 bytes as JSON.
	Value FlagListResponseVariantValueUnion `json:"value" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Key         respjson.Field
		Weight      respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FlagListResponseVariant) RawJSON() string { return r.JSON.raw }
func (r *FlagListResponseVariant) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// FlagListResponseVariantValueUnion contains all possible properties and values
// from [string], [float64], [bool],
// [[]FlagListResponseVariantValueArrayItemUnion], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfFlagListResponseVariantValueArray
// OfFlagListResponseVariantValueMapItem]
type FlagListResponseVariantValueUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a
	// [[]FlagListResponseVariantValueArrayItemUnion] instead of an object.
	OfFlagListResponseVariantValueArray []FlagListResponseVariantValueArrayItemUnion `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfFlagListResponseVariantValueMapItem any `json:",inline"`
	JSON                                  struct {
		OfString                              respjson.Field
		OfFloat                               respjson.Field
		OfBool                                respjson.Field
		OfFlagListResponseVariantValueArray   respjson.Field
		OfFlagListResponseVariantValueMapItem respjson.Field
		raw                                   string
	} `json:"-"`
}

func (u FlagListResponseVariantValueUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagListResponseVariantValueUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagListResponseVariantValueUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagListResponseVariantValueUnion) AsFlagListResponseVariantValueArray() (v []FlagListResponseVariantValueArrayItemUnion) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagListResponseVariantValueUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u FlagListResponseVariantValueUnion) RawJSON() string { return u.JSON.raw }

func (r *FlagListResponseVariantValueUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// FlagListResponseVariantValueArrayItemUnion contains all possible properties and
// values from [string], [float64], [bool], [[]any], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfFlagListResponseVariantValueArrayItemMapItem]
type FlagListResponseVariantValueArrayItemUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfFlagListResponseVariantValueArrayItemMapItem any `json:",inline"`
	JSON                                           struct {
		OfString                                       respjson.Field
		OfFloat                                        respjson.Field
		OfBool                                         respjson.Field
		OfAnyArray                                     respjson.Field
		OfFlagListResponseVariantValueArrayItemMapItem respjson.Field
		raw                                            string
	} `json:"-"`
}

func (u FlagListResponseVariantValueArrayItemUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagListResponseVariantValueArrayItemUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagListResponseVariantValueArrayItemUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagListResponseVariantValueArrayItemUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagListResponseVariantValueArrayItemUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u FlagListResponseVariantValueArrayItemUnion) RawJSON() string { return u.JSON.raw }

func (r *FlagListResponseVariantValueArrayItemUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Who is eligible. Visitors who do not match receive no variant.
type FlagListResponseTargetingRules struct {
	// Glob-style URL patterns that must match for the experiment to be eligible. Each
	// pattern is either a path (`/pricing`, matched on any domain) or a host-qualified
	// pattern (`get.example.com/pricing` or `https://get.example.com/pricing`, matched
	// against the full URL so a single domain or subdomain can be targeted). Use `*`
	// to match within a path segment and `**` to match across segments. Up to 200
	// patterns; each pattern up to 2000 characters. An empty array (or omitting the
	// field) matches all URLs — equivalent to `['**']`. The host(s) targeted here must
	// also appear in the parent experiment settings' `whitelistDomains` — that
	// allowlist is what limits which domains can load your experiments (see
	// `GET /experiment-settings`). If the host is missing, the SDK refuses to load
	// there and the experiment never runs, even after `POST /experiments/{id}/start`
	// succeeds.
	URLPatterns []string `json:"urlPatterns" api:"required"`
	// Reserved audience identifier. It is stored with the experiment but is not
	// evaluated by the browser or server-side experiment runtime. Use
	// `visitorProperties`, URL patterns, query parameters, or visitor status for
	// runtime eligibility.
	AudienceID string `json:"audienceId" api:"nullable"`
	// Additional query-string conditions that must all match for the visitor to
	// qualify.
	QueryParams []FlagListResponseTargetingRulesQueryParam `json:"queryParams" api:"nullable"`
	// Optional runtime targeting rules. Recognized namespaced keys read visitor
	// context (`geo.*`, `utm.*`, `initial_utm.*`, `device.*`, `time.*`,
	// `query_params.*`, `visitor_status`, and `referrer`); any other bare key reads an
	// accumulated personalization property.
	VisitorProperties any `json:"visitorProperties" api:"nullable"`
	// Whether the experiment should target new visitors, returning visitors, or any
	// visitor.
	//
	// Any of "any", "new", "returning".
	VisitorStatus string `json:"visitorStatus" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		URLPatterns       respjson.Field
		AudienceID        respjson.Field
		QueryParams       respjson.Field
		VisitorProperties respjson.Field
		VisitorStatus     respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FlagListResponseTargetingRules) RawJSON() string { return r.JSON.raw }
func (r *FlagListResponseTargetingRules) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FlagListResponseTargetingRulesQueryParam struct {
	// Query string key to inspect on the current page URL.
	Key string `json:"key" api:"required"`
	// Comparison operator applied to the query string value.
	//
	// Any of "contains", "equals", "exists", "not_equals", "not_exists", "regex".
	Operator string `json:"operator" api:"required"`
	// Comparison value used by operators that require one. Omit for `exists` and
	// `not_exists`.
	Value string `json:"value" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Key         respjson.Field
		Operator    respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FlagListResponseTargetingRulesQueryParam) RawJSON() string { return r.JSON.raw }
func (r *FlagListResponseTargetingRulesQueryParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FlagNewResponse struct {
	// Flag ID.
	ID string `json:"id" api:"required"`
	// Changes made after the flag left draft, oldest first.
	ChangeLog []FlagNewResponseChangeLog `json:"changeLog" api:"required"`
	// ISO 8601 creation time.
	CreatedAt string `json:"createdAt" api:"required"`
	// Stable code-facing key passed to `getFlag(key)` and `isFlagEnabled(key)`.
	Key string `json:"key" api:"required"`
	// `boolean` flags have one variant, `on`, with value `true`. Every other flag is
	// `multivariate`.
	//
	// Any of "boolean", "multivariate".
	Kind FlagNewResponseKind `json:"kind" api:"required"`
	// Human-readable name.
	Name string `json:"name" api:"required"`
	// Percentage of eligible visitors (0 to 100) who receive a variant. A visitor
	// keeps the same variant as the rollout grows; lowering it drops visitors from the
	// flag.
	RolloutPercentage int64 `json:"rolloutPercentage" api:"required"`
	// Lifecycle state. `draft` is being set up and serves nothing. `on` serves
	// variants to eligible visitors. `off` serves nothing and keeps its setup.
	// `archived` is retired and serves nothing until it is unarchived.
	//
	// Any of "archived", "draft", "off", "on".
	Status FlagNewResponseStatus `json:"status" api:"required"`
	// Variants a visitor can receive, in creation order.
	Variants []FlagNewResponseVariant `json:"variants" api:"required"`
	// What the flag does, if described.
	Description string `json:"description" api:"nullable"`
	// Organization folder this flag is filed in, or `null` when unassigned. Filter the
	// list by it with `folder`.
	FolderID string `json:"folderId" api:"nullable"`
	// True while visitors still get the version before the latest change, because that
	// change is saved but not published. Null when this could not be checked.
	IsPendingPublish bool `json:"isPendingPublish" api:"nullable"`
	// When set, every eligible visitor receives this variant regardless of the
	// rollout. Set it with `POST /flags/{id}/rollout`; clear it with
	// `POST /flags/{id}/end-rollout`.
	ReleasedVariantID string `json:"releasedVariantId" api:"nullable"`
	// Who is eligible. Visitors who do not match receive no variant.
	TargetingRules FlagNewResponseTargetingRules `json:"targetingRules" api:"nullable"`
	// ISO 8601 time of the last update, if any.
	UpdatedAt string `json:"updatedAt" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                respjson.Field
		ChangeLog         respjson.Field
		CreatedAt         respjson.Field
		Key               respjson.Field
		Kind              respjson.Field
		Name              respjson.Field
		RolloutPercentage respjson.Field
		Status            respjson.Field
		Variants          respjson.Field
		Description       respjson.Field
		FolderID          respjson.Field
		IsPendingPublish  respjson.Field
		ReleasedVariantID respjson.Field
		TargetingRules    respjson.Field
		UpdatedAt         respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FlagNewResponse) RawJSON() string { return r.JSON.raw }
func (r *FlagNewResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FlagNewResponseChangeLog struct {
	// ISO 8601 time of the change.
	At string `json:"at" api:"required"`
	// What changed.
	Note string `json:"note" api:"required"`
	// User who made the change, when known.
	UserID string `json:"userId" api:"nullable"`
	// Display name of that user; null for API-key changes and unknown users.
	UserName string `json:"userName" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		At          respjson.Field
		Note        respjson.Field
		UserID      respjson.Field
		UserName    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FlagNewResponseChangeLog) RawJSON() string { return r.JSON.raw }
func (r *FlagNewResponseChangeLog) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// `boolean` flags have one variant, `on`, with value `true`. Every other flag is
// `multivariate`.
type FlagNewResponseKind string

const (
	FlagNewResponseKindBoolean      FlagNewResponseKind = "boolean"
	FlagNewResponseKindMultivariate FlagNewResponseKind = "multivariate"
)

// Lifecycle state. `draft` is being set up and serves nothing. `on` serves
// variants to eligible visitors. `off` serves nothing and keeps its setup.
// `archived` is retired and serves nothing until it is unarchived.
type FlagNewResponseStatus string

const (
	FlagNewResponseStatusArchived FlagNewResponseStatus = "archived"
	FlagNewResponseStatusDraft    FlagNewResponseStatus = "draft"
	FlagNewResponseStatusOff      FlagNewResponseStatus = "off"
	FlagNewResponseStatusOn       FlagNewResponseStatus = "on"
)

type FlagNewResponseVariant struct {
	// Variant ID. Pass it to `POST /flags/{id}/rollout` to serve this variant to
	// everyone.
	ID string `json:"id" api:"required"`
	// Code-facing variant key, returned as `getFlag(key).variant` in the browser.
	Key string `json:"key" api:"required"`
	// Share of the flag's rollout, as a whole-number percentage. Weights total 100.
	Weight int64 `json:"weight" api:"required"`
	// JSON value your code receives with this variant: a string, number, boolean,
	// array, object, or null. At most 4096 bytes as JSON.
	Value FlagNewResponseVariantValueUnion `json:"value" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Key         respjson.Field
		Weight      respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FlagNewResponseVariant) RawJSON() string { return r.JSON.raw }
func (r *FlagNewResponseVariant) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// FlagNewResponseVariantValueUnion contains all possible properties and values
// from [string], [float64], [bool], [[]FlagNewResponseVariantValueArrayItemUnion],
// [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfFlagNewResponseVariantValueArray
// OfFlagNewResponseVariantValueMapItem]
type FlagNewResponseVariantValueUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a
	// [[]FlagNewResponseVariantValueArrayItemUnion] instead of an object.
	OfFlagNewResponseVariantValueArray []FlagNewResponseVariantValueArrayItemUnion `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfFlagNewResponseVariantValueMapItem any `json:",inline"`
	JSON                                 struct {
		OfString                             respjson.Field
		OfFloat                              respjson.Field
		OfBool                               respjson.Field
		OfFlagNewResponseVariantValueArray   respjson.Field
		OfFlagNewResponseVariantValueMapItem respjson.Field
		raw                                  string
	} `json:"-"`
}

func (u FlagNewResponseVariantValueUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagNewResponseVariantValueUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagNewResponseVariantValueUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagNewResponseVariantValueUnion) AsFlagNewResponseVariantValueArray() (v []FlagNewResponseVariantValueArrayItemUnion) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagNewResponseVariantValueUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u FlagNewResponseVariantValueUnion) RawJSON() string { return u.JSON.raw }

func (r *FlagNewResponseVariantValueUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// FlagNewResponseVariantValueArrayItemUnion contains all possible properties and
// values from [string], [float64], [bool], [[]any], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfFlagNewResponseVariantValueArrayItemMapItem]
type FlagNewResponseVariantValueArrayItemUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfFlagNewResponseVariantValueArrayItemMapItem any `json:",inline"`
	JSON                                          struct {
		OfString                                      respjson.Field
		OfFloat                                       respjson.Field
		OfBool                                        respjson.Field
		OfAnyArray                                    respjson.Field
		OfFlagNewResponseVariantValueArrayItemMapItem respjson.Field
		raw                                           string
	} `json:"-"`
}

func (u FlagNewResponseVariantValueArrayItemUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagNewResponseVariantValueArrayItemUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagNewResponseVariantValueArrayItemUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagNewResponseVariantValueArrayItemUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagNewResponseVariantValueArrayItemUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u FlagNewResponseVariantValueArrayItemUnion) RawJSON() string { return u.JSON.raw }

func (r *FlagNewResponseVariantValueArrayItemUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Who is eligible. Visitors who do not match receive no variant.
type FlagNewResponseTargetingRules struct {
	// Glob-style URL patterns that must match for the experiment to be eligible. Each
	// pattern is either a path (`/pricing`, matched on any domain) or a host-qualified
	// pattern (`get.example.com/pricing` or `https://get.example.com/pricing`, matched
	// against the full URL so a single domain or subdomain can be targeted). Use `*`
	// to match within a path segment and `**` to match across segments. Up to 200
	// patterns; each pattern up to 2000 characters. An empty array (or omitting the
	// field) matches all URLs — equivalent to `['**']`. The host(s) targeted here must
	// also appear in the parent experiment settings' `whitelistDomains` — that
	// allowlist is what limits which domains can load your experiments (see
	// `GET /experiment-settings`). If the host is missing, the SDK refuses to load
	// there and the experiment never runs, even after `POST /experiments/{id}/start`
	// succeeds.
	URLPatterns []string `json:"urlPatterns" api:"required"`
	// Reserved audience identifier. It is stored with the experiment but is not
	// evaluated by the browser or server-side experiment runtime. Use
	// `visitorProperties`, URL patterns, query parameters, or visitor status for
	// runtime eligibility.
	AudienceID string `json:"audienceId" api:"nullable"`
	// Additional query-string conditions that must all match for the visitor to
	// qualify.
	QueryParams []FlagNewResponseTargetingRulesQueryParam `json:"queryParams" api:"nullable"`
	// Optional runtime targeting rules. Recognized namespaced keys read visitor
	// context (`geo.*`, `utm.*`, `initial_utm.*`, `device.*`, `time.*`,
	// `query_params.*`, `visitor_status`, and `referrer`); any other bare key reads an
	// accumulated personalization property.
	VisitorProperties any `json:"visitorProperties" api:"nullable"`
	// Whether the experiment should target new visitors, returning visitors, or any
	// visitor.
	//
	// Any of "any", "new", "returning".
	VisitorStatus string `json:"visitorStatus" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		URLPatterns       respjson.Field
		AudienceID        respjson.Field
		QueryParams       respjson.Field
		VisitorProperties respjson.Field
		VisitorStatus     respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FlagNewResponseTargetingRules) RawJSON() string { return r.JSON.raw }
func (r *FlagNewResponseTargetingRules) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FlagNewResponseTargetingRulesQueryParam struct {
	// Query string key to inspect on the current page URL.
	Key string `json:"key" api:"required"`
	// Comparison operator applied to the query string value.
	//
	// Any of "contains", "equals", "exists", "not_equals", "not_exists", "regex".
	Operator string `json:"operator" api:"required"`
	// Comparison value used by operators that require one. Omit for `exists` and
	// `not_exists`.
	Value string `json:"value" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Key         respjson.Field
		Operator    respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FlagNewResponseTargetingRulesQueryParam) RawJSON() string { return r.JSON.raw }
func (r *FlagNewResponseTargetingRulesQueryParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FlagGetResponse struct {
	// Flag ID.
	ID string `json:"id" api:"required"`
	// Changes made after the flag left draft, oldest first.
	ChangeLog []FlagGetResponseChangeLog `json:"changeLog" api:"required"`
	// ISO 8601 creation time.
	CreatedAt string `json:"createdAt" api:"required"`
	// Stable code-facing key passed to `getFlag(key)` and `isFlagEnabled(key)`.
	Key string `json:"key" api:"required"`
	// `boolean` flags have one variant, `on`, with value `true`. Every other flag is
	// `multivariate`.
	//
	// Any of "boolean", "multivariate".
	Kind FlagGetResponseKind `json:"kind" api:"required"`
	// Human-readable name.
	Name string `json:"name" api:"required"`
	// Percentage of eligible visitors (0 to 100) who receive a variant. A visitor
	// keeps the same variant as the rollout grows; lowering it drops visitors from the
	// flag.
	RolloutPercentage int64 `json:"rolloutPercentage" api:"required"`
	// Lifecycle state. `draft` is being set up and serves nothing. `on` serves
	// variants to eligible visitors. `off` serves nothing and keeps its setup.
	// `archived` is retired and serves nothing until it is unarchived.
	//
	// Any of "archived", "draft", "off", "on".
	Status FlagGetResponseStatus `json:"status" api:"required"`
	// Variants a visitor can receive, in creation order.
	Variants []FlagGetResponseVariant `json:"variants" api:"required"`
	// What the flag does, if described.
	Description string `json:"description" api:"nullable"`
	// Organization folder this flag is filed in, or `null` when unassigned. Filter the
	// list by it with `folder`.
	FolderID string `json:"folderId" api:"nullable"`
	// True while visitors still get the version before the latest change, because that
	// change is saved but not published. Null when this could not be checked.
	IsPendingPublish bool `json:"isPendingPublish" api:"nullable"`
	// When set, every eligible visitor receives this variant regardless of the
	// rollout. Set it with `POST /flags/{id}/rollout`; clear it with
	// `POST /flags/{id}/end-rollout`.
	ReleasedVariantID string `json:"releasedVariantId" api:"nullable"`
	// Who is eligible. Visitors who do not match receive no variant.
	TargetingRules FlagGetResponseTargetingRules `json:"targetingRules" api:"nullable"`
	// ISO 8601 time of the last update, if any.
	UpdatedAt string `json:"updatedAt" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                respjson.Field
		ChangeLog         respjson.Field
		CreatedAt         respjson.Field
		Key               respjson.Field
		Kind              respjson.Field
		Name              respjson.Field
		RolloutPercentage respjson.Field
		Status            respjson.Field
		Variants          respjson.Field
		Description       respjson.Field
		FolderID          respjson.Field
		IsPendingPublish  respjson.Field
		ReleasedVariantID respjson.Field
		TargetingRules    respjson.Field
		UpdatedAt         respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FlagGetResponse) RawJSON() string { return r.JSON.raw }
func (r *FlagGetResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FlagGetResponseChangeLog struct {
	// ISO 8601 time of the change.
	At string `json:"at" api:"required"`
	// What changed.
	Note string `json:"note" api:"required"`
	// User who made the change, when known.
	UserID string `json:"userId" api:"nullable"`
	// Display name of that user; null for API-key changes and unknown users.
	UserName string `json:"userName" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		At          respjson.Field
		Note        respjson.Field
		UserID      respjson.Field
		UserName    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FlagGetResponseChangeLog) RawJSON() string { return r.JSON.raw }
func (r *FlagGetResponseChangeLog) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// `boolean` flags have one variant, `on`, with value `true`. Every other flag is
// `multivariate`.
type FlagGetResponseKind string

const (
	FlagGetResponseKindBoolean      FlagGetResponseKind = "boolean"
	FlagGetResponseKindMultivariate FlagGetResponseKind = "multivariate"
)

// Lifecycle state. `draft` is being set up and serves nothing. `on` serves
// variants to eligible visitors. `off` serves nothing and keeps its setup.
// `archived` is retired and serves nothing until it is unarchived.
type FlagGetResponseStatus string

const (
	FlagGetResponseStatusArchived FlagGetResponseStatus = "archived"
	FlagGetResponseStatusDraft    FlagGetResponseStatus = "draft"
	FlagGetResponseStatusOff      FlagGetResponseStatus = "off"
	FlagGetResponseStatusOn       FlagGetResponseStatus = "on"
)

type FlagGetResponseVariant struct {
	// Variant ID. Pass it to `POST /flags/{id}/rollout` to serve this variant to
	// everyone.
	ID string `json:"id" api:"required"`
	// Code-facing variant key, returned as `getFlag(key).variant` in the browser.
	Key string `json:"key" api:"required"`
	// Share of the flag's rollout, as a whole-number percentage. Weights total 100.
	Weight int64 `json:"weight" api:"required"`
	// JSON value your code receives with this variant: a string, number, boolean,
	// array, object, or null. At most 4096 bytes as JSON.
	Value FlagGetResponseVariantValueUnion `json:"value" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Key         respjson.Field
		Weight      respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FlagGetResponseVariant) RawJSON() string { return r.JSON.raw }
func (r *FlagGetResponseVariant) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// FlagGetResponseVariantValueUnion contains all possible properties and values
// from [string], [float64], [bool], [[]FlagGetResponseVariantValueArrayItemUnion],
// [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfFlagGetResponseVariantValueArray
// OfFlagGetResponseVariantValueMapItem]
type FlagGetResponseVariantValueUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a
	// [[]FlagGetResponseVariantValueArrayItemUnion] instead of an object.
	OfFlagGetResponseVariantValueArray []FlagGetResponseVariantValueArrayItemUnion `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfFlagGetResponseVariantValueMapItem any `json:",inline"`
	JSON                                 struct {
		OfString                             respjson.Field
		OfFloat                              respjson.Field
		OfBool                               respjson.Field
		OfFlagGetResponseVariantValueArray   respjson.Field
		OfFlagGetResponseVariantValueMapItem respjson.Field
		raw                                  string
	} `json:"-"`
}

func (u FlagGetResponseVariantValueUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagGetResponseVariantValueUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagGetResponseVariantValueUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagGetResponseVariantValueUnion) AsFlagGetResponseVariantValueArray() (v []FlagGetResponseVariantValueArrayItemUnion) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagGetResponseVariantValueUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u FlagGetResponseVariantValueUnion) RawJSON() string { return u.JSON.raw }

func (r *FlagGetResponseVariantValueUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// FlagGetResponseVariantValueArrayItemUnion contains all possible properties and
// values from [string], [float64], [bool], [[]any], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfFlagGetResponseVariantValueArrayItemMapItem]
type FlagGetResponseVariantValueArrayItemUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfFlagGetResponseVariantValueArrayItemMapItem any `json:",inline"`
	JSON                                          struct {
		OfString                                      respjson.Field
		OfFloat                                       respjson.Field
		OfBool                                        respjson.Field
		OfAnyArray                                    respjson.Field
		OfFlagGetResponseVariantValueArrayItemMapItem respjson.Field
		raw                                           string
	} `json:"-"`
}

func (u FlagGetResponseVariantValueArrayItemUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagGetResponseVariantValueArrayItemUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagGetResponseVariantValueArrayItemUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagGetResponseVariantValueArrayItemUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagGetResponseVariantValueArrayItemUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u FlagGetResponseVariantValueArrayItemUnion) RawJSON() string { return u.JSON.raw }

func (r *FlagGetResponseVariantValueArrayItemUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Who is eligible. Visitors who do not match receive no variant.
type FlagGetResponseTargetingRules struct {
	// Glob-style URL patterns that must match for the experiment to be eligible. Each
	// pattern is either a path (`/pricing`, matched on any domain) or a host-qualified
	// pattern (`get.example.com/pricing` or `https://get.example.com/pricing`, matched
	// against the full URL so a single domain or subdomain can be targeted). Use `*`
	// to match within a path segment and `**` to match across segments. Up to 200
	// patterns; each pattern up to 2000 characters. An empty array (or omitting the
	// field) matches all URLs — equivalent to `['**']`. The host(s) targeted here must
	// also appear in the parent experiment settings' `whitelistDomains` — that
	// allowlist is what limits which domains can load your experiments (see
	// `GET /experiment-settings`). If the host is missing, the SDK refuses to load
	// there and the experiment never runs, even after `POST /experiments/{id}/start`
	// succeeds.
	URLPatterns []string `json:"urlPatterns" api:"required"`
	// Reserved audience identifier. It is stored with the experiment but is not
	// evaluated by the browser or server-side experiment runtime. Use
	// `visitorProperties`, URL patterns, query parameters, or visitor status for
	// runtime eligibility.
	AudienceID string `json:"audienceId" api:"nullable"`
	// Additional query-string conditions that must all match for the visitor to
	// qualify.
	QueryParams []FlagGetResponseTargetingRulesQueryParam `json:"queryParams" api:"nullable"`
	// Optional runtime targeting rules. Recognized namespaced keys read visitor
	// context (`geo.*`, `utm.*`, `initial_utm.*`, `device.*`, `time.*`,
	// `query_params.*`, `visitor_status`, and `referrer`); any other bare key reads an
	// accumulated personalization property.
	VisitorProperties any `json:"visitorProperties" api:"nullable"`
	// Whether the experiment should target new visitors, returning visitors, or any
	// visitor.
	//
	// Any of "any", "new", "returning".
	VisitorStatus string `json:"visitorStatus" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		URLPatterns       respjson.Field
		AudienceID        respjson.Field
		QueryParams       respjson.Field
		VisitorProperties respjson.Field
		VisitorStatus     respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FlagGetResponseTargetingRules) RawJSON() string { return r.JSON.raw }
func (r *FlagGetResponseTargetingRules) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FlagGetResponseTargetingRulesQueryParam struct {
	// Query string key to inspect on the current page URL.
	Key string `json:"key" api:"required"`
	// Comparison operator applied to the query string value.
	//
	// Any of "contains", "equals", "exists", "not_equals", "not_exists", "regex".
	Operator string `json:"operator" api:"required"`
	// Comparison value used by operators that require one. Omit for `exists` and
	// `not_exists`.
	Value string `json:"value" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Key         respjson.Field
		Operator    respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FlagGetResponseTargetingRulesQueryParam) RawJSON() string { return r.JSON.raw }
func (r *FlagGetResponseTargetingRulesQueryParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FlagUpdateResponse struct {
	// The flag after the change.
	Flag FlagUpdateResponseFlag `json:"flag" api:"required"`
	// Unpublished changes found when publishing, this one included. Only this flag
	// goes live, so above 1 means other changes are still waiting to be published.
	// Null when nothing was published.
	ConcurrentVersionChanges float64 `json:"concurrentVersionChanges" api:"nullable"`
	// `published` when the change went live. `pending_publish` means it is saved but
	// not live yet, for example because the credential cannot publish. Null when the
	// change does not affect what visitors are served.
	//
	// Any of "pending_publish", "published".
	PublishStatus FlagUpdateResponsePublishStatus `json:"publishStatus" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Flag                     respjson.Field
		ConcurrentVersionChanges respjson.Field
		PublishStatus            respjson.Field
		ExtraFields              map[string]respjson.Field
		raw                      string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FlagUpdateResponse) RawJSON() string { return r.JSON.raw }
func (r *FlagUpdateResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The flag after the change.
type FlagUpdateResponseFlag struct {
	// Flag ID.
	ID string `json:"id" api:"required"`
	// Changes made after the flag left draft, oldest first.
	ChangeLog []FlagUpdateResponseFlagChangeLog `json:"changeLog" api:"required"`
	// ISO 8601 creation time.
	CreatedAt string `json:"createdAt" api:"required"`
	// Stable code-facing key passed to `getFlag(key)` and `isFlagEnabled(key)`.
	Key string `json:"key" api:"required"`
	// `boolean` flags have one variant, `on`, with value `true`. Every other flag is
	// `multivariate`.
	//
	// Any of "boolean", "multivariate".
	Kind string `json:"kind" api:"required"`
	// Human-readable name.
	Name string `json:"name" api:"required"`
	// Percentage of eligible visitors (0 to 100) who receive a variant. A visitor
	// keeps the same variant as the rollout grows; lowering it drops visitors from the
	// flag.
	RolloutPercentage int64 `json:"rolloutPercentage" api:"required"`
	// Lifecycle state. `draft` is being set up and serves nothing. `on` serves
	// variants to eligible visitors. `off` serves nothing and keeps its setup.
	// `archived` is retired and serves nothing until it is unarchived.
	//
	// Any of "archived", "draft", "off", "on".
	Status string `json:"status" api:"required"`
	// Variants a visitor can receive, in creation order.
	Variants []FlagUpdateResponseFlagVariant `json:"variants" api:"required"`
	// What the flag does, if described.
	Description string `json:"description" api:"nullable"`
	// Organization folder this flag is filed in, or `null` when unassigned. Filter the
	// list by it with `folder`.
	FolderID string `json:"folderId" api:"nullable"`
	// True while visitors still get the version before the latest change, because that
	// change is saved but not published. Null when this could not be checked.
	IsPendingPublish bool `json:"isPendingPublish" api:"nullable"`
	// When set, every eligible visitor receives this variant regardless of the
	// rollout. Set it with `POST /flags/{id}/rollout`; clear it with
	// `POST /flags/{id}/end-rollout`.
	ReleasedVariantID string `json:"releasedVariantId" api:"nullable"`
	// Who is eligible. Visitors who do not match receive no variant.
	TargetingRules FlagUpdateResponseFlagTargetingRules `json:"targetingRules" api:"nullable"`
	// ISO 8601 time of the last update, if any.
	UpdatedAt string `json:"updatedAt" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                respjson.Field
		ChangeLog         respjson.Field
		CreatedAt         respjson.Field
		Key               respjson.Field
		Kind              respjson.Field
		Name              respjson.Field
		RolloutPercentage respjson.Field
		Status            respjson.Field
		Variants          respjson.Field
		Description       respjson.Field
		FolderID          respjson.Field
		IsPendingPublish  respjson.Field
		ReleasedVariantID respjson.Field
		TargetingRules    respjson.Field
		UpdatedAt         respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FlagUpdateResponseFlag) RawJSON() string { return r.JSON.raw }
func (r *FlagUpdateResponseFlag) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FlagUpdateResponseFlagChangeLog struct {
	// ISO 8601 time of the change.
	At string `json:"at" api:"required"`
	// What changed.
	Note string `json:"note" api:"required"`
	// User who made the change, when known.
	UserID string `json:"userId" api:"nullable"`
	// Display name of that user; null for API-key changes and unknown users.
	UserName string `json:"userName" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		At          respjson.Field
		Note        respjson.Field
		UserID      respjson.Field
		UserName    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FlagUpdateResponseFlagChangeLog) RawJSON() string { return r.JSON.raw }
func (r *FlagUpdateResponseFlagChangeLog) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FlagUpdateResponseFlagVariant struct {
	// Variant ID. Pass it to `POST /flags/{id}/rollout` to serve this variant to
	// everyone.
	ID string `json:"id" api:"required"`
	// Code-facing variant key, returned as `getFlag(key).variant` in the browser.
	Key string `json:"key" api:"required"`
	// Share of the flag's rollout, as a whole-number percentage. Weights total 100.
	Weight int64 `json:"weight" api:"required"`
	// JSON value your code receives with this variant: a string, number, boolean,
	// array, object, or null. At most 4096 bytes as JSON.
	Value FlagUpdateResponseFlagVariantValueUnion `json:"value" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Key         respjson.Field
		Weight      respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FlagUpdateResponseFlagVariant) RawJSON() string { return r.JSON.raw }
func (r *FlagUpdateResponseFlagVariant) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// FlagUpdateResponseFlagVariantValueUnion contains all possible properties and
// values from [string], [float64], [bool],
// [[]FlagUpdateResponseFlagVariantValueArrayItemUnion], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfFlagUpdateResponseFlagVariantValueArray
// OfFlagUpdateResponseFlagVariantValueMapItem]
type FlagUpdateResponseFlagVariantValueUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a
	// [[]FlagUpdateResponseFlagVariantValueArrayItemUnion] instead of an object.
	OfFlagUpdateResponseFlagVariantValueArray []FlagUpdateResponseFlagVariantValueArrayItemUnion `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfFlagUpdateResponseFlagVariantValueMapItem any `json:",inline"`
	JSON                                        struct {
		OfString                                    respjson.Field
		OfFloat                                     respjson.Field
		OfBool                                      respjson.Field
		OfFlagUpdateResponseFlagVariantValueArray   respjson.Field
		OfFlagUpdateResponseFlagVariantValueMapItem respjson.Field
		raw                                         string
	} `json:"-"`
}

func (u FlagUpdateResponseFlagVariantValueUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagUpdateResponseFlagVariantValueUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagUpdateResponseFlagVariantValueUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagUpdateResponseFlagVariantValueUnion) AsFlagUpdateResponseFlagVariantValueArray() (v []FlagUpdateResponseFlagVariantValueArrayItemUnion) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagUpdateResponseFlagVariantValueUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u FlagUpdateResponseFlagVariantValueUnion) RawJSON() string { return u.JSON.raw }

func (r *FlagUpdateResponseFlagVariantValueUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// FlagUpdateResponseFlagVariantValueArrayItemUnion contains all possible
// properties and values from [string], [float64], [bool], [[]any],
// [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfFlagUpdateResponseFlagVariantValueArrayItemMapItem]
type FlagUpdateResponseFlagVariantValueArrayItemUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfFlagUpdateResponseFlagVariantValueArrayItemMapItem any `json:",inline"`
	JSON                                                 struct {
		OfString                                             respjson.Field
		OfFloat                                              respjson.Field
		OfBool                                               respjson.Field
		OfAnyArray                                           respjson.Field
		OfFlagUpdateResponseFlagVariantValueArrayItemMapItem respjson.Field
		raw                                                  string
	} `json:"-"`
}

func (u FlagUpdateResponseFlagVariantValueArrayItemUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagUpdateResponseFlagVariantValueArrayItemUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagUpdateResponseFlagVariantValueArrayItemUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagUpdateResponseFlagVariantValueArrayItemUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagUpdateResponseFlagVariantValueArrayItemUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u FlagUpdateResponseFlagVariantValueArrayItemUnion) RawJSON() string { return u.JSON.raw }

func (r *FlagUpdateResponseFlagVariantValueArrayItemUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Who is eligible. Visitors who do not match receive no variant.
type FlagUpdateResponseFlagTargetingRules struct {
	// Glob-style URL patterns that must match for the experiment to be eligible. Each
	// pattern is either a path (`/pricing`, matched on any domain) or a host-qualified
	// pattern (`get.example.com/pricing` or `https://get.example.com/pricing`, matched
	// against the full URL so a single domain or subdomain can be targeted). Use `*`
	// to match within a path segment and `**` to match across segments. Up to 200
	// patterns; each pattern up to 2000 characters. An empty array (or omitting the
	// field) matches all URLs — equivalent to `['**']`. The host(s) targeted here must
	// also appear in the parent experiment settings' `whitelistDomains` — that
	// allowlist is what limits which domains can load your experiments (see
	// `GET /experiment-settings`). If the host is missing, the SDK refuses to load
	// there and the experiment never runs, even after `POST /experiments/{id}/start`
	// succeeds.
	URLPatterns []string `json:"urlPatterns" api:"required"`
	// Reserved audience identifier. It is stored with the experiment but is not
	// evaluated by the browser or server-side experiment runtime. Use
	// `visitorProperties`, URL patterns, query parameters, or visitor status for
	// runtime eligibility.
	AudienceID string `json:"audienceId" api:"nullable"`
	// Additional query-string conditions that must all match for the visitor to
	// qualify.
	QueryParams []FlagUpdateResponseFlagTargetingRulesQueryParam `json:"queryParams" api:"nullable"`
	// Optional runtime targeting rules. Recognized namespaced keys read visitor
	// context (`geo.*`, `utm.*`, `initial_utm.*`, `device.*`, `time.*`,
	// `query_params.*`, `visitor_status`, and `referrer`); any other bare key reads an
	// accumulated personalization property.
	VisitorProperties any `json:"visitorProperties" api:"nullable"`
	// Whether the experiment should target new visitors, returning visitors, or any
	// visitor.
	//
	// Any of "any", "new", "returning".
	VisitorStatus string `json:"visitorStatus" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		URLPatterns       respjson.Field
		AudienceID        respjson.Field
		QueryParams       respjson.Field
		VisitorProperties respjson.Field
		VisitorStatus     respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FlagUpdateResponseFlagTargetingRules) RawJSON() string { return r.JSON.raw }
func (r *FlagUpdateResponseFlagTargetingRules) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FlagUpdateResponseFlagTargetingRulesQueryParam struct {
	// Query string key to inspect on the current page URL.
	Key string `json:"key" api:"required"`
	// Comparison operator applied to the query string value.
	//
	// Any of "contains", "equals", "exists", "not_equals", "not_exists", "regex".
	Operator string `json:"operator" api:"required"`
	// Comparison value used by operators that require one. Omit for `exists` and
	// `not_exists`.
	Value string `json:"value" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Key         respjson.Field
		Operator    respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FlagUpdateResponseFlagTargetingRulesQueryParam) RawJSON() string { return r.JSON.raw }
func (r *FlagUpdateResponseFlagTargetingRulesQueryParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// `published` when the change went live. `pending_publish` means it is saved but
// not live yet, for example because the credential cannot publish. Null when the
// change does not affect what visitors are served.
type FlagUpdateResponsePublishStatus string

const (
	FlagUpdateResponsePublishStatusPendingPublish FlagUpdateResponsePublishStatus = "pending_publish"
	FlagUpdateResponsePublishStatusPublished      FlagUpdateResponsePublishStatus = "published"
)

type FlagStartResponse struct {
	// The flag after the change.
	Flag FlagStartResponseFlag `json:"flag" api:"required"`
	// Unpublished changes found when publishing, this one included. Only this flag
	// goes live, so above 1 means other changes are still waiting to be published.
	// Null when nothing was published.
	ConcurrentVersionChanges float64 `json:"concurrentVersionChanges" api:"nullable"`
	// `published` when the change went live. `pending_publish` means it is saved but
	// not live yet, for example because the credential cannot publish. Null when the
	// change does not affect what visitors are served.
	//
	// Any of "pending_publish", "published".
	PublishStatus FlagStartResponsePublishStatus `json:"publishStatus" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Flag                     respjson.Field
		ConcurrentVersionChanges respjson.Field
		PublishStatus            respjson.Field
		ExtraFields              map[string]respjson.Field
		raw                      string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FlagStartResponse) RawJSON() string { return r.JSON.raw }
func (r *FlagStartResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The flag after the change.
type FlagStartResponseFlag struct {
	// Flag ID.
	ID string `json:"id" api:"required"`
	// Changes made after the flag left draft, oldest first.
	ChangeLog []FlagStartResponseFlagChangeLog `json:"changeLog" api:"required"`
	// ISO 8601 creation time.
	CreatedAt string `json:"createdAt" api:"required"`
	// Stable code-facing key passed to `getFlag(key)` and `isFlagEnabled(key)`.
	Key string `json:"key" api:"required"`
	// `boolean` flags have one variant, `on`, with value `true`. Every other flag is
	// `multivariate`.
	//
	// Any of "boolean", "multivariate".
	Kind string `json:"kind" api:"required"`
	// Human-readable name.
	Name string `json:"name" api:"required"`
	// Percentage of eligible visitors (0 to 100) who receive a variant. A visitor
	// keeps the same variant as the rollout grows; lowering it drops visitors from the
	// flag.
	RolloutPercentage int64 `json:"rolloutPercentage" api:"required"`
	// Lifecycle state. `draft` is being set up and serves nothing. `on` serves
	// variants to eligible visitors. `off` serves nothing and keeps its setup.
	// `archived` is retired and serves nothing until it is unarchived.
	//
	// Any of "archived", "draft", "off", "on".
	Status string `json:"status" api:"required"`
	// Variants a visitor can receive, in creation order.
	Variants []FlagStartResponseFlagVariant `json:"variants" api:"required"`
	// What the flag does, if described.
	Description string `json:"description" api:"nullable"`
	// Organization folder this flag is filed in, or `null` when unassigned. Filter the
	// list by it with `folder`.
	FolderID string `json:"folderId" api:"nullable"`
	// True while visitors still get the version before the latest change, because that
	// change is saved but not published. Null when this could not be checked.
	IsPendingPublish bool `json:"isPendingPublish" api:"nullable"`
	// When set, every eligible visitor receives this variant regardless of the
	// rollout. Set it with `POST /flags/{id}/rollout`; clear it with
	// `POST /flags/{id}/end-rollout`.
	ReleasedVariantID string `json:"releasedVariantId" api:"nullable"`
	// Who is eligible. Visitors who do not match receive no variant.
	TargetingRules FlagStartResponseFlagTargetingRules `json:"targetingRules" api:"nullable"`
	// ISO 8601 time of the last update, if any.
	UpdatedAt string `json:"updatedAt" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                respjson.Field
		ChangeLog         respjson.Field
		CreatedAt         respjson.Field
		Key               respjson.Field
		Kind              respjson.Field
		Name              respjson.Field
		RolloutPercentage respjson.Field
		Status            respjson.Field
		Variants          respjson.Field
		Description       respjson.Field
		FolderID          respjson.Field
		IsPendingPublish  respjson.Field
		ReleasedVariantID respjson.Field
		TargetingRules    respjson.Field
		UpdatedAt         respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FlagStartResponseFlag) RawJSON() string { return r.JSON.raw }
func (r *FlagStartResponseFlag) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FlagStartResponseFlagChangeLog struct {
	// ISO 8601 time of the change.
	At string `json:"at" api:"required"`
	// What changed.
	Note string `json:"note" api:"required"`
	// User who made the change, when known.
	UserID string `json:"userId" api:"nullable"`
	// Display name of that user; null for API-key changes and unknown users.
	UserName string `json:"userName" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		At          respjson.Field
		Note        respjson.Field
		UserID      respjson.Field
		UserName    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FlagStartResponseFlagChangeLog) RawJSON() string { return r.JSON.raw }
func (r *FlagStartResponseFlagChangeLog) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FlagStartResponseFlagVariant struct {
	// Variant ID. Pass it to `POST /flags/{id}/rollout` to serve this variant to
	// everyone.
	ID string `json:"id" api:"required"`
	// Code-facing variant key, returned as `getFlag(key).variant` in the browser.
	Key string `json:"key" api:"required"`
	// Share of the flag's rollout, as a whole-number percentage. Weights total 100.
	Weight int64 `json:"weight" api:"required"`
	// JSON value your code receives with this variant: a string, number, boolean,
	// array, object, or null. At most 4096 bytes as JSON.
	Value FlagStartResponseFlagVariantValueUnion `json:"value" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Key         respjson.Field
		Weight      respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FlagStartResponseFlagVariant) RawJSON() string { return r.JSON.raw }
func (r *FlagStartResponseFlagVariant) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// FlagStartResponseFlagVariantValueUnion contains all possible properties and
// values from [string], [float64], [bool],
// [[]FlagStartResponseFlagVariantValueArrayItemUnion], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfFlagStartResponseFlagVariantValueArray
// OfFlagStartResponseFlagVariantValueMapItem]
type FlagStartResponseFlagVariantValueUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a
	// [[]FlagStartResponseFlagVariantValueArrayItemUnion] instead of an object.
	OfFlagStartResponseFlagVariantValueArray []FlagStartResponseFlagVariantValueArrayItemUnion `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfFlagStartResponseFlagVariantValueMapItem any `json:",inline"`
	JSON                                       struct {
		OfString                                   respjson.Field
		OfFloat                                    respjson.Field
		OfBool                                     respjson.Field
		OfFlagStartResponseFlagVariantValueArray   respjson.Field
		OfFlagStartResponseFlagVariantValueMapItem respjson.Field
		raw                                        string
	} `json:"-"`
}

func (u FlagStartResponseFlagVariantValueUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagStartResponseFlagVariantValueUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagStartResponseFlagVariantValueUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagStartResponseFlagVariantValueUnion) AsFlagStartResponseFlagVariantValueArray() (v []FlagStartResponseFlagVariantValueArrayItemUnion) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagStartResponseFlagVariantValueUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u FlagStartResponseFlagVariantValueUnion) RawJSON() string { return u.JSON.raw }

func (r *FlagStartResponseFlagVariantValueUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// FlagStartResponseFlagVariantValueArrayItemUnion contains all possible properties
// and values from [string], [float64], [bool], [[]any], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfFlagStartResponseFlagVariantValueArrayItemMapItem]
type FlagStartResponseFlagVariantValueArrayItemUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfFlagStartResponseFlagVariantValueArrayItemMapItem any `json:",inline"`
	JSON                                                struct {
		OfString                                            respjson.Field
		OfFloat                                             respjson.Field
		OfBool                                              respjson.Field
		OfAnyArray                                          respjson.Field
		OfFlagStartResponseFlagVariantValueArrayItemMapItem respjson.Field
		raw                                                 string
	} `json:"-"`
}

func (u FlagStartResponseFlagVariantValueArrayItemUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagStartResponseFlagVariantValueArrayItemUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagStartResponseFlagVariantValueArrayItemUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagStartResponseFlagVariantValueArrayItemUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagStartResponseFlagVariantValueArrayItemUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u FlagStartResponseFlagVariantValueArrayItemUnion) RawJSON() string { return u.JSON.raw }

func (r *FlagStartResponseFlagVariantValueArrayItemUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Who is eligible. Visitors who do not match receive no variant.
type FlagStartResponseFlagTargetingRules struct {
	// Glob-style URL patterns that must match for the experiment to be eligible. Each
	// pattern is either a path (`/pricing`, matched on any domain) or a host-qualified
	// pattern (`get.example.com/pricing` or `https://get.example.com/pricing`, matched
	// against the full URL so a single domain or subdomain can be targeted). Use `*`
	// to match within a path segment and `**` to match across segments. Up to 200
	// patterns; each pattern up to 2000 characters. An empty array (or omitting the
	// field) matches all URLs — equivalent to `['**']`. The host(s) targeted here must
	// also appear in the parent experiment settings' `whitelistDomains` — that
	// allowlist is what limits which domains can load your experiments (see
	// `GET /experiment-settings`). If the host is missing, the SDK refuses to load
	// there and the experiment never runs, even after `POST /experiments/{id}/start`
	// succeeds.
	URLPatterns []string `json:"urlPatterns" api:"required"`
	// Reserved audience identifier. It is stored with the experiment but is not
	// evaluated by the browser or server-side experiment runtime. Use
	// `visitorProperties`, URL patterns, query parameters, or visitor status for
	// runtime eligibility.
	AudienceID string `json:"audienceId" api:"nullable"`
	// Additional query-string conditions that must all match for the visitor to
	// qualify.
	QueryParams []FlagStartResponseFlagTargetingRulesQueryParam `json:"queryParams" api:"nullable"`
	// Optional runtime targeting rules. Recognized namespaced keys read visitor
	// context (`geo.*`, `utm.*`, `initial_utm.*`, `device.*`, `time.*`,
	// `query_params.*`, `visitor_status`, and `referrer`); any other bare key reads an
	// accumulated personalization property.
	VisitorProperties any `json:"visitorProperties" api:"nullable"`
	// Whether the experiment should target new visitors, returning visitors, or any
	// visitor.
	//
	// Any of "any", "new", "returning".
	VisitorStatus string `json:"visitorStatus" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		URLPatterns       respjson.Field
		AudienceID        respjson.Field
		QueryParams       respjson.Field
		VisitorProperties respjson.Field
		VisitorStatus     respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FlagStartResponseFlagTargetingRules) RawJSON() string { return r.JSON.raw }
func (r *FlagStartResponseFlagTargetingRules) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FlagStartResponseFlagTargetingRulesQueryParam struct {
	// Query string key to inspect on the current page URL.
	Key string `json:"key" api:"required"`
	// Comparison operator applied to the query string value.
	//
	// Any of "contains", "equals", "exists", "not_equals", "not_exists", "regex".
	Operator string `json:"operator" api:"required"`
	// Comparison value used by operators that require one. Omit for `exists` and
	// `not_exists`.
	Value string `json:"value" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Key         respjson.Field
		Operator    respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FlagStartResponseFlagTargetingRulesQueryParam) RawJSON() string { return r.JSON.raw }
func (r *FlagStartResponseFlagTargetingRulesQueryParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// `published` when the change went live. `pending_publish` means it is saved but
// not live yet, for example because the credential cannot publish. Null when the
// change does not affect what visitors are served.
type FlagStartResponsePublishStatus string

const (
	FlagStartResponsePublishStatusPendingPublish FlagStartResponsePublishStatus = "pending_publish"
	FlagStartResponsePublishStatusPublished      FlagStartResponsePublishStatus = "published"
)

type FlagStopResponse struct {
	// The flag after the change.
	Flag FlagStopResponseFlag `json:"flag" api:"required"`
	// Unpublished changes found when publishing, this one included. Only this flag
	// goes live, so above 1 means other changes are still waiting to be published.
	// Null when nothing was published.
	ConcurrentVersionChanges float64 `json:"concurrentVersionChanges" api:"nullable"`
	// `published` when the change went live. `pending_publish` means it is saved but
	// not live yet, for example because the credential cannot publish. Null when the
	// change does not affect what visitors are served.
	//
	// Any of "pending_publish", "published".
	PublishStatus FlagStopResponsePublishStatus `json:"publishStatus" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Flag                     respjson.Field
		ConcurrentVersionChanges respjson.Field
		PublishStatus            respjson.Field
		ExtraFields              map[string]respjson.Field
		raw                      string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FlagStopResponse) RawJSON() string { return r.JSON.raw }
func (r *FlagStopResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The flag after the change.
type FlagStopResponseFlag struct {
	// Flag ID.
	ID string `json:"id" api:"required"`
	// Changes made after the flag left draft, oldest first.
	ChangeLog []FlagStopResponseFlagChangeLog `json:"changeLog" api:"required"`
	// ISO 8601 creation time.
	CreatedAt string `json:"createdAt" api:"required"`
	// Stable code-facing key passed to `getFlag(key)` and `isFlagEnabled(key)`.
	Key string `json:"key" api:"required"`
	// `boolean` flags have one variant, `on`, with value `true`. Every other flag is
	// `multivariate`.
	//
	// Any of "boolean", "multivariate".
	Kind string `json:"kind" api:"required"`
	// Human-readable name.
	Name string `json:"name" api:"required"`
	// Percentage of eligible visitors (0 to 100) who receive a variant. A visitor
	// keeps the same variant as the rollout grows; lowering it drops visitors from the
	// flag.
	RolloutPercentage int64 `json:"rolloutPercentage" api:"required"`
	// Lifecycle state. `draft` is being set up and serves nothing. `on` serves
	// variants to eligible visitors. `off` serves nothing and keeps its setup.
	// `archived` is retired and serves nothing until it is unarchived.
	//
	// Any of "archived", "draft", "off", "on".
	Status string `json:"status" api:"required"`
	// Variants a visitor can receive, in creation order.
	Variants []FlagStopResponseFlagVariant `json:"variants" api:"required"`
	// What the flag does, if described.
	Description string `json:"description" api:"nullable"`
	// Organization folder this flag is filed in, or `null` when unassigned. Filter the
	// list by it with `folder`.
	FolderID string `json:"folderId" api:"nullable"`
	// True while visitors still get the version before the latest change, because that
	// change is saved but not published. Null when this could not be checked.
	IsPendingPublish bool `json:"isPendingPublish" api:"nullable"`
	// When set, every eligible visitor receives this variant regardless of the
	// rollout. Set it with `POST /flags/{id}/rollout`; clear it with
	// `POST /flags/{id}/end-rollout`.
	ReleasedVariantID string `json:"releasedVariantId" api:"nullable"`
	// Who is eligible. Visitors who do not match receive no variant.
	TargetingRules FlagStopResponseFlagTargetingRules `json:"targetingRules" api:"nullable"`
	// ISO 8601 time of the last update, if any.
	UpdatedAt string `json:"updatedAt" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                respjson.Field
		ChangeLog         respjson.Field
		CreatedAt         respjson.Field
		Key               respjson.Field
		Kind              respjson.Field
		Name              respjson.Field
		RolloutPercentage respjson.Field
		Status            respjson.Field
		Variants          respjson.Field
		Description       respjson.Field
		FolderID          respjson.Field
		IsPendingPublish  respjson.Field
		ReleasedVariantID respjson.Field
		TargetingRules    respjson.Field
		UpdatedAt         respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FlagStopResponseFlag) RawJSON() string { return r.JSON.raw }
func (r *FlagStopResponseFlag) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FlagStopResponseFlagChangeLog struct {
	// ISO 8601 time of the change.
	At string `json:"at" api:"required"`
	// What changed.
	Note string `json:"note" api:"required"`
	// User who made the change, when known.
	UserID string `json:"userId" api:"nullable"`
	// Display name of that user; null for API-key changes and unknown users.
	UserName string `json:"userName" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		At          respjson.Field
		Note        respjson.Field
		UserID      respjson.Field
		UserName    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FlagStopResponseFlagChangeLog) RawJSON() string { return r.JSON.raw }
func (r *FlagStopResponseFlagChangeLog) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FlagStopResponseFlagVariant struct {
	// Variant ID. Pass it to `POST /flags/{id}/rollout` to serve this variant to
	// everyone.
	ID string `json:"id" api:"required"`
	// Code-facing variant key, returned as `getFlag(key).variant` in the browser.
	Key string `json:"key" api:"required"`
	// Share of the flag's rollout, as a whole-number percentage. Weights total 100.
	Weight int64 `json:"weight" api:"required"`
	// JSON value your code receives with this variant: a string, number, boolean,
	// array, object, or null. At most 4096 bytes as JSON.
	Value FlagStopResponseFlagVariantValueUnion `json:"value" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Key         respjson.Field
		Weight      respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FlagStopResponseFlagVariant) RawJSON() string { return r.JSON.raw }
func (r *FlagStopResponseFlagVariant) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// FlagStopResponseFlagVariantValueUnion contains all possible properties and
// values from [string], [float64], [bool],
// [[]FlagStopResponseFlagVariantValueArrayItemUnion], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfFlagStopResponseFlagVariantValueArray
// OfFlagStopResponseFlagVariantValueMapItem]
type FlagStopResponseFlagVariantValueUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a
	// [[]FlagStopResponseFlagVariantValueArrayItemUnion] instead of an object.
	OfFlagStopResponseFlagVariantValueArray []FlagStopResponseFlagVariantValueArrayItemUnion `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfFlagStopResponseFlagVariantValueMapItem any `json:",inline"`
	JSON                                      struct {
		OfString                                  respjson.Field
		OfFloat                                   respjson.Field
		OfBool                                    respjson.Field
		OfFlagStopResponseFlagVariantValueArray   respjson.Field
		OfFlagStopResponseFlagVariantValueMapItem respjson.Field
		raw                                       string
	} `json:"-"`
}

func (u FlagStopResponseFlagVariantValueUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagStopResponseFlagVariantValueUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagStopResponseFlagVariantValueUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagStopResponseFlagVariantValueUnion) AsFlagStopResponseFlagVariantValueArray() (v []FlagStopResponseFlagVariantValueArrayItemUnion) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagStopResponseFlagVariantValueUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u FlagStopResponseFlagVariantValueUnion) RawJSON() string { return u.JSON.raw }

func (r *FlagStopResponseFlagVariantValueUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// FlagStopResponseFlagVariantValueArrayItemUnion contains all possible properties
// and values from [string], [float64], [bool], [[]any], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfFlagStopResponseFlagVariantValueArrayItemMapItem]
type FlagStopResponseFlagVariantValueArrayItemUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfFlagStopResponseFlagVariantValueArrayItemMapItem any `json:",inline"`
	JSON                                               struct {
		OfString                                           respjson.Field
		OfFloat                                            respjson.Field
		OfBool                                             respjson.Field
		OfAnyArray                                         respjson.Field
		OfFlagStopResponseFlagVariantValueArrayItemMapItem respjson.Field
		raw                                                string
	} `json:"-"`
}

func (u FlagStopResponseFlagVariantValueArrayItemUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagStopResponseFlagVariantValueArrayItemUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagStopResponseFlagVariantValueArrayItemUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagStopResponseFlagVariantValueArrayItemUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagStopResponseFlagVariantValueArrayItemUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u FlagStopResponseFlagVariantValueArrayItemUnion) RawJSON() string { return u.JSON.raw }

func (r *FlagStopResponseFlagVariantValueArrayItemUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Who is eligible. Visitors who do not match receive no variant.
type FlagStopResponseFlagTargetingRules struct {
	// Glob-style URL patterns that must match for the experiment to be eligible. Each
	// pattern is either a path (`/pricing`, matched on any domain) or a host-qualified
	// pattern (`get.example.com/pricing` or `https://get.example.com/pricing`, matched
	// against the full URL so a single domain or subdomain can be targeted). Use `*`
	// to match within a path segment and `**` to match across segments. Up to 200
	// patterns; each pattern up to 2000 characters. An empty array (or omitting the
	// field) matches all URLs — equivalent to `['**']`. The host(s) targeted here must
	// also appear in the parent experiment settings' `whitelistDomains` — that
	// allowlist is what limits which domains can load your experiments (see
	// `GET /experiment-settings`). If the host is missing, the SDK refuses to load
	// there and the experiment never runs, even after `POST /experiments/{id}/start`
	// succeeds.
	URLPatterns []string `json:"urlPatterns" api:"required"`
	// Reserved audience identifier. It is stored with the experiment but is not
	// evaluated by the browser or server-side experiment runtime. Use
	// `visitorProperties`, URL patterns, query parameters, or visitor status for
	// runtime eligibility.
	AudienceID string `json:"audienceId" api:"nullable"`
	// Additional query-string conditions that must all match for the visitor to
	// qualify.
	QueryParams []FlagStopResponseFlagTargetingRulesQueryParam `json:"queryParams" api:"nullable"`
	// Optional runtime targeting rules. Recognized namespaced keys read visitor
	// context (`geo.*`, `utm.*`, `initial_utm.*`, `device.*`, `time.*`,
	// `query_params.*`, `visitor_status`, and `referrer`); any other bare key reads an
	// accumulated personalization property.
	VisitorProperties any `json:"visitorProperties" api:"nullable"`
	// Whether the experiment should target new visitors, returning visitors, or any
	// visitor.
	//
	// Any of "any", "new", "returning".
	VisitorStatus string `json:"visitorStatus" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		URLPatterns       respjson.Field
		AudienceID        respjson.Field
		QueryParams       respjson.Field
		VisitorProperties respjson.Field
		VisitorStatus     respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FlagStopResponseFlagTargetingRules) RawJSON() string { return r.JSON.raw }
func (r *FlagStopResponseFlagTargetingRules) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FlagStopResponseFlagTargetingRulesQueryParam struct {
	// Query string key to inspect on the current page URL.
	Key string `json:"key" api:"required"`
	// Comparison operator applied to the query string value.
	//
	// Any of "contains", "equals", "exists", "not_equals", "not_exists", "regex".
	Operator string `json:"operator" api:"required"`
	// Comparison value used by operators that require one. Omit for `exists` and
	// `not_exists`.
	Value string `json:"value" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Key         respjson.Field
		Operator    respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FlagStopResponseFlagTargetingRulesQueryParam) RawJSON() string { return r.JSON.raw }
func (r *FlagStopResponseFlagTargetingRulesQueryParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// `published` when the change went live. `pending_publish` means it is saved but
// not live yet, for example because the credential cannot publish. Null when the
// change does not affect what visitors are served.
type FlagStopResponsePublishStatus string

const (
	FlagStopResponsePublishStatusPendingPublish FlagStopResponsePublishStatus = "pending_publish"
	FlagStopResponsePublishStatusPublished      FlagStopResponsePublishStatus = "published"
)

type FlagArchiveResponse struct {
	// The flag after the change.
	Flag FlagArchiveResponseFlag `json:"flag" api:"required"`
	// Unpublished changes found when publishing, this one included. Only this flag
	// goes live, so above 1 means other changes are still waiting to be published.
	// Null when nothing was published.
	ConcurrentVersionChanges float64 `json:"concurrentVersionChanges" api:"nullable"`
	// `published` when the change went live. `pending_publish` means it is saved but
	// not live yet, for example because the credential cannot publish. Null when the
	// change does not affect what visitors are served.
	//
	// Any of "pending_publish", "published".
	PublishStatus FlagArchiveResponsePublishStatus `json:"publishStatus" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Flag                     respjson.Field
		ConcurrentVersionChanges respjson.Field
		PublishStatus            respjson.Field
		ExtraFields              map[string]respjson.Field
		raw                      string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FlagArchiveResponse) RawJSON() string { return r.JSON.raw }
func (r *FlagArchiveResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The flag after the change.
type FlagArchiveResponseFlag struct {
	// Flag ID.
	ID string `json:"id" api:"required"`
	// Changes made after the flag left draft, oldest first.
	ChangeLog []FlagArchiveResponseFlagChangeLog `json:"changeLog" api:"required"`
	// ISO 8601 creation time.
	CreatedAt string `json:"createdAt" api:"required"`
	// Stable code-facing key passed to `getFlag(key)` and `isFlagEnabled(key)`.
	Key string `json:"key" api:"required"`
	// `boolean` flags have one variant, `on`, with value `true`. Every other flag is
	// `multivariate`.
	//
	// Any of "boolean", "multivariate".
	Kind string `json:"kind" api:"required"`
	// Human-readable name.
	Name string `json:"name" api:"required"`
	// Percentage of eligible visitors (0 to 100) who receive a variant. A visitor
	// keeps the same variant as the rollout grows; lowering it drops visitors from the
	// flag.
	RolloutPercentage int64 `json:"rolloutPercentage" api:"required"`
	// Lifecycle state. `draft` is being set up and serves nothing. `on` serves
	// variants to eligible visitors. `off` serves nothing and keeps its setup.
	// `archived` is retired and serves nothing until it is unarchived.
	//
	// Any of "archived", "draft", "off", "on".
	Status string `json:"status" api:"required"`
	// Variants a visitor can receive, in creation order.
	Variants []FlagArchiveResponseFlagVariant `json:"variants" api:"required"`
	// What the flag does, if described.
	Description string `json:"description" api:"nullable"`
	// Organization folder this flag is filed in, or `null` when unassigned. Filter the
	// list by it with `folder`.
	FolderID string `json:"folderId" api:"nullable"`
	// True while visitors still get the version before the latest change, because that
	// change is saved but not published. Null when this could not be checked.
	IsPendingPublish bool `json:"isPendingPublish" api:"nullable"`
	// When set, every eligible visitor receives this variant regardless of the
	// rollout. Set it with `POST /flags/{id}/rollout`; clear it with
	// `POST /flags/{id}/end-rollout`.
	ReleasedVariantID string `json:"releasedVariantId" api:"nullable"`
	// Who is eligible. Visitors who do not match receive no variant.
	TargetingRules FlagArchiveResponseFlagTargetingRules `json:"targetingRules" api:"nullable"`
	// ISO 8601 time of the last update, if any.
	UpdatedAt string `json:"updatedAt" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                respjson.Field
		ChangeLog         respjson.Field
		CreatedAt         respjson.Field
		Key               respjson.Field
		Kind              respjson.Field
		Name              respjson.Field
		RolloutPercentage respjson.Field
		Status            respjson.Field
		Variants          respjson.Field
		Description       respjson.Field
		FolderID          respjson.Field
		IsPendingPublish  respjson.Field
		ReleasedVariantID respjson.Field
		TargetingRules    respjson.Field
		UpdatedAt         respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FlagArchiveResponseFlag) RawJSON() string { return r.JSON.raw }
func (r *FlagArchiveResponseFlag) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FlagArchiveResponseFlagChangeLog struct {
	// ISO 8601 time of the change.
	At string `json:"at" api:"required"`
	// What changed.
	Note string `json:"note" api:"required"`
	// User who made the change, when known.
	UserID string `json:"userId" api:"nullable"`
	// Display name of that user; null for API-key changes and unknown users.
	UserName string `json:"userName" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		At          respjson.Field
		Note        respjson.Field
		UserID      respjson.Field
		UserName    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FlagArchiveResponseFlagChangeLog) RawJSON() string { return r.JSON.raw }
func (r *FlagArchiveResponseFlagChangeLog) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FlagArchiveResponseFlagVariant struct {
	// Variant ID. Pass it to `POST /flags/{id}/rollout` to serve this variant to
	// everyone.
	ID string `json:"id" api:"required"`
	// Code-facing variant key, returned as `getFlag(key).variant` in the browser.
	Key string `json:"key" api:"required"`
	// Share of the flag's rollout, as a whole-number percentage. Weights total 100.
	Weight int64 `json:"weight" api:"required"`
	// JSON value your code receives with this variant: a string, number, boolean,
	// array, object, or null. At most 4096 bytes as JSON.
	Value FlagArchiveResponseFlagVariantValueUnion `json:"value" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Key         respjson.Field
		Weight      respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FlagArchiveResponseFlagVariant) RawJSON() string { return r.JSON.raw }
func (r *FlagArchiveResponseFlagVariant) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// FlagArchiveResponseFlagVariantValueUnion contains all possible properties and
// values from [string], [float64], [bool],
// [[]FlagArchiveResponseFlagVariantValueArrayItemUnion], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool
// OfFlagArchiveResponseFlagVariantValueArray
// OfFlagArchiveResponseFlagVariantValueMapItem]
type FlagArchiveResponseFlagVariantValueUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a
	// [[]FlagArchiveResponseFlagVariantValueArrayItemUnion] instead of an object.
	OfFlagArchiveResponseFlagVariantValueArray []FlagArchiveResponseFlagVariantValueArrayItemUnion `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfFlagArchiveResponseFlagVariantValueMapItem any `json:",inline"`
	JSON                                         struct {
		OfString                                     respjson.Field
		OfFloat                                      respjson.Field
		OfBool                                       respjson.Field
		OfFlagArchiveResponseFlagVariantValueArray   respjson.Field
		OfFlagArchiveResponseFlagVariantValueMapItem respjson.Field
		raw                                          string
	} `json:"-"`
}

func (u FlagArchiveResponseFlagVariantValueUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagArchiveResponseFlagVariantValueUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagArchiveResponseFlagVariantValueUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagArchiveResponseFlagVariantValueUnion) AsFlagArchiveResponseFlagVariantValueArray() (v []FlagArchiveResponseFlagVariantValueArrayItemUnion) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagArchiveResponseFlagVariantValueUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u FlagArchiveResponseFlagVariantValueUnion) RawJSON() string { return u.JSON.raw }

func (r *FlagArchiveResponseFlagVariantValueUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// FlagArchiveResponseFlagVariantValueArrayItemUnion contains all possible
// properties and values from [string], [float64], [bool], [[]any],
// [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfFlagArchiveResponseFlagVariantValueArrayItemMapItem]
type FlagArchiveResponseFlagVariantValueArrayItemUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfFlagArchiveResponseFlagVariantValueArrayItemMapItem any `json:",inline"`
	JSON                                                  struct {
		OfString                                              respjson.Field
		OfFloat                                               respjson.Field
		OfBool                                                respjson.Field
		OfAnyArray                                            respjson.Field
		OfFlagArchiveResponseFlagVariantValueArrayItemMapItem respjson.Field
		raw                                                   string
	} `json:"-"`
}

func (u FlagArchiveResponseFlagVariantValueArrayItemUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagArchiveResponseFlagVariantValueArrayItemUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagArchiveResponseFlagVariantValueArrayItemUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagArchiveResponseFlagVariantValueArrayItemUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagArchiveResponseFlagVariantValueArrayItemUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u FlagArchiveResponseFlagVariantValueArrayItemUnion) RawJSON() string { return u.JSON.raw }

func (r *FlagArchiveResponseFlagVariantValueArrayItemUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Who is eligible. Visitors who do not match receive no variant.
type FlagArchiveResponseFlagTargetingRules struct {
	// Glob-style URL patterns that must match for the experiment to be eligible. Each
	// pattern is either a path (`/pricing`, matched on any domain) or a host-qualified
	// pattern (`get.example.com/pricing` or `https://get.example.com/pricing`, matched
	// against the full URL so a single domain or subdomain can be targeted). Use `*`
	// to match within a path segment and `**` to match across segments. Up to 200
	// patterns; each pattern up to 2000 characters. An empty array (or omitting the
	// field) matches all URLs — equivalent to `['**']`. The host(s) targeted here must
	// also appear in the parent experiment settings' `whitelistDomains` — that
	// allowlist is what limits which domains can load your experiments (see
	// `GET /experiment-settings`). If the host is missing, the SDK refuses to load
	// there and the experiment never runs, even after `POST /experiments/{id}/start`
	// succeeds.
	URLPatterns []string `json:"urlPatterns" api:"required"`
	// Reserved audience identifier. It is stored with the experiment but is not
	// evaluated by the browser or server-side experiment runtime. Use
	// `visitorProperties`, URL patterns, query parameters, or visitor status for
	// runtime eligibility.
	AudienceID string `json:"audienceId" api:"nullable"`
	// Additional query-string conditions that must all match for the visitor to
	// qualify.
	QueryParams []FlagArchiveResponseFlagTargetingRulesQueryParam `json:"queryParams" api:"nullable"`
	// Optional runtime targeting rules. Recognized namespaced keys read visitor
	// context (`geo.*`, `utm.*`, `initial_utm.*`, `device.*`, `time.*`,
	// `query_params.*`, `visitor_status`, and `referrer`); any other bare key reads an
	// accumulated personalization property.
	VisitorProperties any `json:"visitorProperties" api:"nullable"`
	// Whether the experiment should target new visitors, returning visitors, or any
	// visitor.
	//
	// Any of "any", "new", "returning".
	VisitorStatus string `json:"visitorStatus" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		URLPatterns       respjson.Field
		AudienceID        respjson.Field
		QueryParams       respjson.Field
		VisitorProperties respjson.Field
		VisitorStatus     respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FlagArchiveResponseFlagTargetingRules) RawJSON() string { return r.JSON.raw }
func (r *FlagArchiveResponseFlagTargetingRules) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FlagArchiveResponseFlagTargetingRulesQueryParam struct {
	// Query string key to inspect on the current page URL.
	Key string `json:"key" api:"required"`
	// Comparison operator applied to the query string value.
	//
	// Any of "contains", "equals", "exists", "not_equals", "not_exists", "regex".
	Operator string `json:"operator" api:"required"`
	// Comparison value used by operators that require one. Omit for `exists` and
	// `not_exists`.
	Value string `json:"value" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Key         respjson.Field
		Operator    respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FlagArchiveResponseFlagTargetingRulesQueryParam) RawJSON() string { return r.JSON.raw }
func (r *FlagArchiveResponseFlagTargetingRulesQueryParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// `published` when the change went live. `pending_publish` means it is saved but
// not live yet, for example because the credential cannot publish. Null when the
// change does not affect what visitors are served.
type FlagArchiveResponsePublishStatus string

const (
	FlagArchiveResponsePublishStatusPendingPublish FlagArchiveResponsePublishStatus = "pending_publish"
	FlagArchiveResponsePublishStatusPublished      FlagArchiveResponsePublishStatus = "published"
)

type FlagRolloutResponse struct {
	// The flag after the change.
	Flag FlagRolloutResponseFlag `json:"flag" api:"required"`
	// Unpublished changes found when publishing, this one included. Only this flag
	// goes live, so above 1 means other changes are still waiting to be published.
	// Null when nothing was published.
	ConcurrentVersionChanges float64 `json:"concurrentVersionChanges" api:"nullable"`
	// `published` when the change went live. `pending_publish` means it is saved but
	// not live yet, for example because the credential cannot publish. Null when the
	// change does not affect what visitors are served.
	//
	// Any of "pending_publish", "published".
	PublishStatus FlagRolloutResponsePublishStatus `json:"publishStatus" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Flag                     respjson.Field
		ConcurrentVersionChanges respjson.Field
		PublishStatus            respjson.Field
		ExtraFields              map[string]respjson.Field
		raw                      string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FlagRolloutResponse) RawJSON() string { return r.JSON.raw }
func (r *FlagRolloutResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The flag after the change.
type FlagRolloutResponseFlag struct {
	// Flag ID.
	ID string `json:"id" api:"required"`
	// Changes made after the flag left draft, oldest first.
	ChangeLog []FlagRolloutResponseFlagChangeLog `json:"changeLog" api:"required"`
	// ISO 8601 creation time.
	CreatedAt string `json:"createdAt" api:"required"`
	// Stable code-facing key passed to `getFlag(key)` and `isFlagEnabled(key)`.
	Key string `json:"key" api:"required"`
	// `boolean` flags have one variant, `on`, with value `true`. Every other flag is
	// `multivariate`.
	//
	// Any of "boolean", "multivariate".
	Kind string `json:"kind" api:"required"`
	// Human-readable name.
	Name string `json:"name" api:"required"`
	// Percentage of eligible visitors (0 to 100) who receive a variant. A visitor
	// keeps the same variant as the rollout grows; lowering it drops visitors from the
	// flag.
	RolloutPercentage int64 `json:"rolloutPercentage" api:"required"`
	// Lifecycle state. `draft` is being set up and serves nothing. `on` serves
	// variants to eligible visitors. `off` serves nothing and keeps its setup.
	// `archived` is retired and serves nothing until it is unarchived.
	//
	// Any of "archived", "draft", "off", "on".
	Status string `json:"status" api:"required"`
	// Variants a visitor can receive, in creation order.
	Variants []FlagRolloutResponseFlagVariant `json:"variants" api:"required"`
	// What the flag does, if described.
	Description string `json:"description" api:"nullable"`
	// Organization folder this flag is filed in, or `null` when unassigned. Filter the
	// list by it with `folder`.
	FolderID string `json:"folderId" api:"nullable"`
	// True while visitors still get the version before the latest change, because that
	// change is saved but not published. Null when this could not be checked.
	IsPendingPublish bool `json:"isPendingPublish" api:"nullable"`
	// When set, every eligible visitor receives this variant regardless of the
	// rollout. Set it with `POST /flags/{id}/rollout`; clear it with
	// `POST /flags/{id}/end-rollout`.
	ReleasedVariantID string `json:"releasedVariantId" api:"nullable"`
	// Who is eligible. Visitors who do not match receive no variant.
	TargetingRules FlagRolloutResponseFlagTargetingRules `json:"targetingRules" api:"nullable"`
	// ISO 8601 time of the last update, if any.
	UpdatedAt string `json:"updatedAt" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                respjson.Field
		ChangeLog         respjson.Field
		CreatedAt         respjson.Field
		Key               respjson.Field
		Kind              respjson.Field
		Name              respjson.Field
		RolloutPercentage respjson.Field
		Status            respjson.Field
		Variants          respjson.Field
		Description       respjson.Field
		FolderID          respjson.Field
		IsPendingPublish  respjson.Field
		ReleasedVariantID respjson.Field
		TargetingRules    respjson.Field
		UpdatedAt         respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FlagRolloutResponseFlag) RawJSON() string { return r.JSON.raw }
func (r *FlagRolloutResponseFlag) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FlagRolloutResponseFlagChangeLog struct {
	// ISO 8601 time of the change.
	At string `json:"at" api:"required"`
	// What changed.
	Note string `json:"note" api:"required"`
	// User who made the change, when known.
	UserID string `json:"userId" api:"nullable"`
	// Display name of that user; null for API-key changes and unknown users.
	UserName string `json:"userName" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		At          respjson.Field
		Note        respjson.Field
		UserID      respjson.Field
		UserName    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FlagRolloutResponseFlagChangeLog) RawJSON() string { return r.JSON.raw }
func (r *FlagRolloutResponseFlagChangeLog) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FlagRolloutResponseFlagVariant struct {
	// Variant ID. Pass it to `POST /flags/{id}/rollout` to serve this variant to
	// everyone.
	ID string `json:"id" api:"required"`
	// Code-facing variant key, returned as `getFlag(key).variant` in the browser.
	Key string `json:"key" api:"required"`
	// Share of the flag's rollout, as a whole-number percentage. Weights total 100.
	Weight int64 `json:"weight" api:"required"`
	// JSON value your code receives with this variant: a string, number, boolean,
	// array, object, or null. At most 4096 bytes as JSON.
	Value FlagRolloutResponseFlagVariantValueUnion `json:"value" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Key         respjson.Field
		Weight      respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FlagRolloutResponseFlagVariant) RawJSON() string { return r.JSON.raw }
func (r *FlagRolloutResponseFlagVariant) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// FlagRolloutResponseFlagVariantValueUnion contains all possible properties and
// values from [string], [float64], [bool],
// [[]FlagRolloutResponseFlagVariantValueArrayItemUnion], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool
// OfFlagRolloutResponseFlagVariantValueArray
// OfFlagRolloutResponseFlagVariantValueMapItem]
type FlagRolloutResponseFlagVariantValueUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a
	// [[]FlagRolloutResponseFlagVariantValueArrayItemUnion] instead of an object.
	OfFlagRolloutResponseFlagVariantValueArray []FlagRolloutResponseFlagVariantValueArrayItemUnion `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfFlagRolloutResponseFlagVariantValueMapItem any `json:",inline"`
	JSON                                         struct {
		OfString                                     respjson.Field
		OfFloat                                      respjson.Field
		OfBool                                       respjson.Field
		OfFlagRolloutResponseFlagVariantValueArray   respjson.Field
		OfFlagRolloutResponseFlagVariantValueMapItem respjson.Field
		raw                                          string
	} `json:"-"`
}

func (u FlagRolloutResponseFlagVariantValueUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagRolloutResponseFlagVariantValueUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagRolloutResponseFlagVariantValueUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagRolloutResponseFlagVariantValueUnion) AsFlagRolloutResponseFlagVariantValueArray() (v []FlagRolloutResponseFlagVariantValueArrayItemUnion) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagRolloutResponseFlagVariantValueUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u FlagRolloutResponseFlagVariantValueUnion) RawJSON() string { return u.JSON.raw }

func (r *FlagRolloutResponseFlagVariantValueUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// FlagRolloutResponseFlagVariantValueArrayItemUnion contains all possible
// properties and values from [string], [float64], [bool], [[]any],
// [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfFlagRolloutResponseFlagVariantValueArrayItemMapItem]
type FlagRolloutResponseFlagVariantValueArrayItemUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfFlagRolloutResponseFlagVariantValueArrayItemMapItem any `json:",inline"`
	JSON                                                  struct {
		OfString                                              respjson.Field
		OfFloat                                               respjson.Field
		OfBool                                                respjson.Field
		OfAnyArray                                            respjson.Field
		OfFlagRolloutResponseFlagVariantValueArrayItemMapItem respjson.Field
		raw                                                   string
	} `json:"-"`
}

func (u FlagRolloutResponseFlagVariantValueArrayItemUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagRolloutResponseFlagVariantValueArrayItemUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagRolloutResponseFlagVariantValueArrayItemUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagRolloutResponseFlagVariantValueArrayItemUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagRolloutResponseFlagVariantValueArrayItemUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u FlagRolloutResponseFlagVariantValueArrayItemUnion) RawJSON() string { return u.JSON.raw }

func (r *FlagRolloutResponseFlagVariantValueArrayItemUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Who is eligible. Visitors who do not match receive no variant.
type FlagRolloutResponseFlagTargetingRules struct {
	// Glob-style URL patterns that must match for the experiment to be eligible. Each
	// pattern is either a path (`/pricing`, matched on any domain) or a host-qualified
	// pattern (`get.example.com/pricing` or `https://get.example.com/pricing`, matched
	// against the full URL so a single domain or subdomain can be targeted). Use `*`
	// to match within a path segment and `**` to match across segments. Up to 200
	// patterns; each pattern up to 2000 characters. An empty array (or omitting the
	// field) matches all URLs — equivalent to `['**']`. The host(s) targeted here must
	// also appear in the parent experiment settings' `whitelistDomains` — that
	// allowlist is what limits which domains can load your experiments (see
	// `GET /experiment-settings`). If the host is missing, the SDK refuses to load
	// there and the experiment never runs, even after `POST /experiments/{id}/start`
	// succeeds.
	URLPatterns []string `json:"urlPatterns" api:"required"`
	// Reserved audience identifier. It is stored with the experiment but is not
	// evaluated by the browser or server-side experiment runtime. Use
	// `visitorProperties`, URL patterns, query parameters, or visitor status for
	// runtime eligibility.
	AudienceID string `json:"audienceId" api:"nullable"`
	// Additional query-string conditions that must all match for the visitor to
	// qualify.
	QueryParams []FlagRolloutResponseFlagTargetingRulesQueryParam `json:"queryParams" api:"nullable"`
	// Optional runtime targeting rules. Recognized namespaced keys read visitor
	// context (`geo.*`, `utm.*`, `initial_utm.*`, `device.*`, `time.*`,
	// `query_params.*`, `visitor_status`, and `referrer`); any other bare key reads an
	// accumulated personalization property.
	VisitorProperties any `json:"visitorProperties" api:"nullable"`
	// Whether the experiment should target new visitors, returning visitors, or any
	// visitor.
	//
	// Any of "any", "new", "returning".
	VisitorStatus string `json:"visitorStatus" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		URLPatterns       respjson.Field
		AudienceID        respjson.Field
		QueryParams       respjson.Field
		VisitorProperties respjson.Field
		VisitorStatus     respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FlagRolloutResponseFlagTargetingRules) RawJSON() string { return r.JSON.raw }
func (r *FlagRolloutResponseFlagTargetingRules) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FlagRolloutResponseFlagTargetingRulesQueryParam struct {
	// Query string key to inspect on the current page URL.
	Key string `json:"key" api:"required"`
	// Comparison operator applied to the query string value.
	//
	// Any of "contains", "equals", "exists", "not_equals", "not_exists", "regex".
	Operator string `json:"operator" api:"required"`
	// Comparison value used by operators that require one. Omit for `exists` and
	// `not_exists`.
	Value string `json:"value" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Key         respjson.Field
		Operator    respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FlagRolloutResponseFlagTargetingRulesQueryParam) RawJSON() string { return r.JSON.raw }
func (r *FlagRolloutResponseFlagTargetingRulesQueryParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// `published` when the change went live. `pending_publish` means it is saved but
// not live yet, for example because the credential cannot publish. Null when the
// change does not affect what visitors are served.
type FlagRolloutResponsePublishStatus string

const (
	FlagRolloutResponsePublishStatusPendingPublish FlagRolloutResponsePublishStatus = "pending_publish"
	FlagRolloutResponsePublishStatusPublished      FlagRolloutResponsePublishStatus = "published"
)

type FlagResultsResponse struct {
	// Visitors per day and variant, oldest first. Days with no visitors are omitted.
	Daily []FlagResultsResponseDaily `json:"daily" api:"required"`
	// ISO 8601 start of the window.
	From string `json:"from" api:"required"`
	// Time zone the days are counted in.
	TimeZone string `json:"timeZone" api:"required"`
	// ISO 8601 end of the window.
	To string `json:"to" api:"required"`
	// Each of the flag's current variants, including those nobody got.
	Variants []FlagResultsResponseVariant `json:"variants" api:"required"`
	// Distinct visitors who got the flag. A visitor who got several variants counts
	// once here, so this can be less than the sum of `variants`.
	Visitors int64 `json:"visitors" api:"required"`
	// Distinct visitors who did `goalEvent` after they first got the variant in the
	// window. Null without a `goalEvent`.
	Conversions float64 `json:"conversions" api:"nullable"`
	// The goal event the conversions count, if you sent one.
	GoalEvent string `json:"goalEvent" api:"nullable"`
	// ISO 8601 time a visitor last got the flag in the window. Null when no one did.
	LastServedAt string `json:"lastServedAt" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Daily        respjson.Field
		From         respjson.Field
		TimeZone     respjson.Field
		To           respjson.Field
		Variants     respjson.Field
		Visitors     respjson.Field
		Conversions  respjson.Field
		GoalEvent    respjson.Field
		LastServedAt respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FlagResultsResponse) RawJSON() string { return r.JSON.raw }
func (r *FlagResultsResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FlagResultsResponseDaily struct {
	// Calendar day in `timeZone`.
	Date string `json:"date" api:"required"`
	// Variant ID.
	VariantID string `json:"variantId" api:"required"`
	// Distinct visitors who got this variant that day.
	Visitors int64 `json:"visitors" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Date        respjson.Field
		VariantID   respjson.Field
		Visitors    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FlagResultsResponseDaily) RawJSON() string { return r.JSON.raw }
func (r *FlagResultsResponseDaily) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FlagResultsResponseVariant struct {
	// Variant ID.
	VariantID string `json:"variantId" api:"required"`
	// Code-facing variant key.
	VariantKey string `json:"variantKey" api:"required"`
	// Distinct visitors who got this variant.
	Visitors int64 `json:"visitors" api:"required"`
	// Visitors who did `goalEvent` after they first got the variant in the window.
	// Null without a `goalEvent`.
	Conversions float64 `json:"conversions" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		VariantID   respjson.Field
		VariantKey  respjson.Field
		Visitors    respjson.Field
		Conversions respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FlagResultsResponseVariant) RawJSON() string { return r.JSON.raw }
func (r *FlagResultsResponseVariant) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FlagEndRolloutResponse struct {
	// The flag after the change.
	Flag FlagEndRolloutResponseFlag `json:"flag" api:"required"`
	// Unpublished changes found when publishing, this one included. Only this flag
	// goes live, so above 1 means other changes are still waiting to be published.
	// Null when nothing was published.
	ConcurrentVersionChanges float64 `json:"concurrentVersionChanges" api:"nullable"`
	// `published` when the change went live. `pending_publish` means it is saved but
	// not live yet, for example because the credential cannot publish. Null when the
	// change does not affect what visitors are served.
	//
	// Any of "pending_publish", "published".
	PublishStatus FlagEndRolloutResponsePublishStatus `json:"publishStatus" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Flag                     respjson.Field
		ConcurrentVersionChanges respjson.Field
		PublishStatus            respjson.Field
		ExtraFields              map[string]respjson.Field
		raw                      string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FlagEndRolloutResponse) RawJSON() string { return r.JSON.raw }
func (r *FlagEndRolloutResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The flag after the change.
type FlagEndRolloutResponseFlag struct {
	// Flag ID.
	ID string `json:"id" api:"required"`
	// Changes made after the flag left draft, oldest first.
	ChangeLog []FlagEndRolloutResponseFlagChangeLog `json:"changeLog" api:"required"`
	// ISO 8601 creation time.
	CreatedAt string `json:"createdAt" api:"required"`
	// Stable code-facing key passed to `getFlag(key)` and `isFlagEnabled(key)`.
	Key string `json:"key" api:"required"`
	// `boolean` flags have one variant, `on`, with value `true`. Every other flag is
	// `multivariate`.
	//
	// Any of "boolean", "multivariate".
	Kind string `json:"kind" api:"required"`
	// Human-readable name.
	Name string `json:"name" api:"required"`
	// Percentage of eligible visitors (0 to 100) who receive a variant. A visitor
	// keeps the same variant as the rollout grows; lowering it drops visitors from the
	// flag.
	RolloutPercentage int64 `json:"rolloutPercentage" api:"required"`
	// Lifecycle state. `draft` is being set up and serves nothing. `on` serves
	// variants to eligible visitors. `off` serves nothing and keeps its setup.
	// `archived` is retired and serves nothing until it is unarchived.
	//
	// Any of "archived", "draft", "off", "on".
	Status string `json:"status" api:"required"`
	// Variants a visitor can receive, in creation order.
	Variants []FlagEndRolloutResponseFlagVariant `json:"variants" api:"required"`
	// What the flag does, if described.
	Description string `json:"description" api:"nullable"`
	// Organization folder this flag is filed in, or `null` when unassigned. Filter the
	// list by it with `folder`.
	FolderID string `json:"folderId" api:"nullable"`
	// True while visitors still get the version before the latest change, because that
	// change is saved but not published. Null when this could not be checked.
	IsPendingPublish bool `json:"isPendingPublish" api:"nullable"`
	// When set, every eligible visitor receives this variant regardless of the
	// rollout. Set it with `POST /flags/{id}/rollout`; clear it with
	// `POST /flags/{id}/end-rollout`.
	ReleasedVariantID string `json:"releasedVariantId" api:"nullable"`
	// Who is eligible. Visitors who do not match receive no variant.
	TargetingRules FlagEndRolloutResponseFlagTargetingRules `json:"targetingRules" api:"nullable"`
	// ISO 8601 time of the last update, if any.
	UpdatedAt string `json:"updatedAt" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                respjson.Field
		ChangeLog         respjson.Field
		CreatedAt         respjson.Field
		Key               respjson.Field
		Kind              respjson.Field
		Name              respjson.Field
		RolloutPercentage respjson.Field
		Status            respjson.Field
		Variants          respjson.Field
		Description       respjson.Field
		FolderID          respjson.Field
		IsPendingPublish  respjson.Field
		ReleasedVariantID respjson.Field
		TargetingRules    respjson.Field
		UpdatedAt         respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FlagEndRolloutResponseFlag) RawJSON() string { return r.JSON.raw }
func (r *FlagEndRolloutResponseFlag) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FlagEndRolloutResponseFlagChangeLog struct {
	// ISO 8601 time of the change.
	At string `json:"at" api:"required"`
	// What changed.
	Note string `json:"note" api:"required"`
	// User who made the change, when known.
	UserID string `json:"userId" api:"nullable"`
	// Display name of that user; null for API-key changes and unknown users.
	UserName string `json:"userName" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		At          respjson.Field
		Note        respjson.Field
		UserID      respjson.Field
		UserName    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FlagEndRolloutResponseFlagChangeLog) RawJSON() string { return r.JSON.raw }
func (r *FlagEndRolloutResponseFlagChangeLog) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FlagEndRolloutResponseFlagVariant struct {
	// Variant ID. Pass it to `POST /flags/{id}/rollout` to serve this variant to
	// everyone.
	ID string `json:"id" api:"required"`
	// Code-facing variant key, returned as `getFlag(key).variant` in the browser.
	Key string `json:"key" api:"required"`
	// Share of the flag's rollout, as a whole-number percentage. Weights total 100.
	Weight int64 `json:"weight" api:"required"`
	// JSON value your code receives with this variant: a string, number, boolean,
	// array, object, or null. At most 4096 bytes as JSON.
	Value FlagEndRolloutResponseFlagVariantValueUnion `json:"value" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Key         respjson.Field
		Weight      respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FlagEndRolloutResponseFlagVariant) RawJSON() string { return r.JSON.raw }
func (r *FlagEndRolloutResponseFlagVariant) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// FlagEndRolloutResponseFlagVariantValueUnion contains all possible properties and
// values from [string], [float64], [bool],
// [[]FlagEndRolloutResponseFlagVariantValueArrayItemUnion], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool
// OfFlagEndRolloutResponseFlagVariantValueArray
// OfFlagEndRolloutResponseFlagVariantValueMapItem]
type FlagEndRolloutResponseFlagVariantValueUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a
	// [[]FlagEndRolloutResponseFlagVariantValueArrayItemUnion] instead of an object.
	OfFlagEndRolloutResponseFlagVariantValueArray []FlagEndRolloutResponseFlagVariantValueArrayItemUnion `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfFlagEndRolloutResponseFlagVariantValueMapItem any `json:",inline"`
	JSON                                            struct {
		OfString                                        respjson.Field
		OfFloat                                         respjson.Field
		OfBool                                          respjson.Field
		OfFlagEndRolloutResponseFlagVariantValueArray   respjson.Field
		OfFlagEndRolloutResponseFlagVariantValueMapItem respjson.Field
		raw                                             string
	} `json:"-"`
}

func (u FlagEndRolloutResponseFlagVariantValueUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagEndRolloutResponseFlagVariantValueUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagEndRolloutResponseFlagVariantValueUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagEndRolloutResponseFlagVariantValueUnion) AsFlagEndRolloutResponseFlagVariantValueArray() (v []FlagEndRolloutResponseFlagVariantValueArrayItemUnion) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagEndRolloutResponseFlagVariantValueUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u FlagEndRolloutResponseFlagVariantValueUnion) RawJSON() string { return u.JSON.raw }

func (r *FlagEndRolloutResponseFlagVariantValueUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// FlagEndRolloutResponseFlagVariantValueArrayItemUnion contains all possible
// properties and values from [string], [float64], [bool], [[]any],
// [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfFlagEndRolloutResponseFlagVariantValueArrayItemMapItem]
type FlagEndRolloutResponseFlagVariantValueArrayItemUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfFlagEndRolloutResponseFlagVariantValueArrayItemMapItem any `json:",inline"`
	JSON                                                     struct {
		OfString                                                 respjson.Field
		OfFloat                                                  respjson.Field
		OfBool                                                   respjson.Field
		OfAnyArray                                               respjson.Field
		OfFlagEndRolloutResponseFlagVariantValueArrayItemMapItem respjson.Field
		raw                                                      string
	} `json:"-"`
}

func (u FlagEndRolloutResponseFlagVariantValueArrayItemUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagEndRolloutResponseFlagVariantValueArrayItemUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagEndRolloutResponseFlagVariantValueArrayItemUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagEndRolloutResponseFlagVariantValueArrayItemUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FlagEndRolloutResponseFlagVariantValueArrayItemUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u FlagEndRolloutResponseFlagVariantValueArrayItemUnion) RawJSON() string { return u.JSON.raw }

func (r *FlagEndRolloutResponseFlagVariantValueArrayItemUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Who is eligible. Visitors who do not match receive no variant.
type FlagEndRolloutResponseFlagTargetingRules struct {
	// Glob-style URL patterns that must match for the experiment to be eligible. Each
	// pattern is either a path (`/pricing`, matched on any domain) or a host-qualified
	// pattern (`get.example.com/pricing` or `https://get.example.com/pricing`, matched
	// against the full URL so a single domain or subdomain can be targeted). Use `*`
	// to match within a path segment and `**` to match across segments. Up to 200
	// patterns; each pattern up to 2000 characters. An empty array (or omitting the
	// field) matches all URLs — equivalent to `['**']`. The host(s) targeted here must
	// also appear in the parent experiment settings' `whitelistDomains` — that
	// allowlist is what limits which domains can load your experiments (see
	// `GET /experiment-settings`). If the host is missing, the SDK refuses to load
	// there and the experiment never runs, even after `POST /experiments/{id}/start`
	// succeeds.
	URLPatterns []string `json:"urlPatterns" api:"required"`
	// Reserved audience identifier. It is stored with the experiment but is not
	// evaluated by the browser or server-side experiment runtime. Use
	// `visitorProperties`, URL patterns, query parameters, or visitor status for
	// runtime eligibility.
	AudienceID string `json:"audienceId" api:"nullable"`
	// Additional query-string conditions that must all match for the visitor to
	// qualify.
	QueryParams []FlagEndRolloutResponseFlagTargetingRulesQueryParam `json:"queryParams" api:"nullable"`
	// Optional runtime targeting rules. Recognized namespaced keys read visitor
	// context (`geo.*`, `utm.*`, `initial_utm.*`, `device.*`, `time.*`,
	// `query_params.*`, `visitor_status`, and `referrer`); any other bare key reads an
	// accumulated personalization property.
	VisitorProperties any `json:"visitorProperties" api:"nullable"`
	// Whether the experiment should target new visitors, returning visitors, or any
	// visitor.
	//
	// Any of "any", "new", "returning".
	VisitorStatus string `json:"visitorStatus" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		URLPatterns       respjson.Field
		AudienceID        respjson.Field
		QueryParams       respjson.Field
		VisitorProperties respjson.Field
		VisitorStatus     respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FlagEndRolloutResponseFlagTargetingRules) RawJSON() string { return r.JSON.raw }
func (r *FlagEndRolloutResponseFlagTargetingRules) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FlagEndRolloutResponseFlagTargetingRulesQueryParam struct {
	// Query string key to inspect on the current page URL.
	Key string `json:"key" api:"required"`
	// Comparison operator applied to the query string value.
	//
	// Any of "contains", "equals", "exists", "not_equals", "not_exists", "regex".
	Operator string `json:"operator" api:"required"`
	// Comparison value used by operators that require one. Omit for `exists` and
	// `not_exists`.
	Value string `json:"value" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Key         respjson.Field
		Operator    respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FlagEndRolloutResponseFlagTargetingRulesQueryParam) RawJSON() string { return r.JSON.raw }
func (r *FlagEndRolloutResponseFlagTargetingRulesQueryParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// `published` when the change went live. `pending_publish` means it is saved but
// not live yet, for example because the credential cannot publish. Null when the
// change does not affect what visitors are served.
type FlagEndRolloutResponsePublishStatus string

const (
	FlagEndRolloutResponsePublishStatusPendingPublish FlagEndRolloutResponsePublishStatus = "pending_publish"
	FlagEndRolloutResponsePublishStatusPublished      FlagEndRolloutResponsePublishStatus = "published"
)

type FlagListParams struct {
	// Maximum number of items to return. Defaults to 25; values below 1 are clamped to
	// 1 and values above 100 are clamped to 100.
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// Opaque pagination cursor from pagination.nextCursor in the previous response. Do
	// not decode or modify it. Malformed cursors return 400 Bad Request.
	Cursor param.Opt[string] `query:"cursor,omitzero" json:"-"`
	// Case-insensitive text matched against flag ID, key, name, and description.
	Search param.Opt[string] `query:"search,omitzero" json:"-"`
	// Optional folder filter: a folder ID lists only the flags in that folder, and
	// `__unassigned` lists the flags in no folder. Empty values apply no filter.
	Folder FlagListParamsFolder `query:"folder,omitzero" json:"-"`
	// Order of the whole list. Names ignore case and accents and read digits as
	// numbers. Empty or omitted sorts by most recently changed. Keep it the same while
	// paging.
	//
	// Any of "CREATED_ASC", "CREATED_DESC", "NAME_ASC", "NAME_DESC", "UPDATED_ASC",
	// "UPDATED_DESC", "".
	Sort FlagListParamsSort `query:"sort,omitzero" json:"-"`
	// Only flags in this status. Empty values apply no filter.
	//
	// Any of "archived", "draft", "off", "on", "".
	Status FlagListParamsStatus `query:"status,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [FlagListParams]'s query parameters as `url.Values`.
func (r FlagListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Optional folder filter: a folder ID lists only the flags in that folder, and
// `__unassigned` lists the flags in no folder. Empty values apply no filter.
type FlagListParamsFolder string

const (
	FlagListParamsFolder_Unassigned FlagListParamsFolder = "__unassigned"
	FlagListParamsFolderEmpty       FlagListParamsFolder = ""
)

// Order of the whole list. Names ignore case and accents and read digits as
// numbers. Empty or omitted sorts by most recently changed. Keep it the same while
// paging.
type FlagListParamsSort string

const (
	FlagListParamsSortCreatedAsc  FlagListParamsSort = "CREATED_ASC"
	FlagListParamsSortCreatedDesc FlagListParamsSort = "CREATED_DESC"
	FlagListParamsSortNameAsc     FlagListParamsSort = "NAME_ASC"
	FlagListParamsSortNameDesc    FlagListParamsSort = "NAME_DESC"
	FlagListParamsSortUpdatedAsc  FlagListParamsSort = "UPDATED_ASC"
	FlagListParamsSortUpdatedDesc FlagListParamsSort = "UPDATED_DESC"
	FlagListParamsSortEmpty       FlagListParamsSort = ""
)

// Only flags in this status. Empty values apply no filter.
type FlagListParamsStatus string

const (
	FlagListParamsStatusArchived FlagListParamsStatus = "archived"
	FlagListParamsStatusDraft    FlagListParamsStatus = "draft"
	FlagListParamsStatusOff      FlagListParamsStatus = "off"
	FlagListParamsStatusOn       FlagListParamsStatus = "on"
	FlagListParamsStatusEmpty    FlagListParamsStatus = ""
)

type FlagNewParams struct {
	// Experiment settings that own the flag. Find it with `GET /experiment-settings`.
	ExperimentSettingsID string `json:"experimentSettingsId" api:"required"`
	// Stable key your code reads the flag by. Lowercase letters, digits, `-` and `_`,
	// starting with a letter or digit; at most 100 characters. Unique across the
	// account's flags and experiments; it cannot change later.
	Key string `json:"key" api:"required"`
	// `boolean` for an on/off flag (one variant, `on`, with value `true`), or
	// `multivariate` to serve one of several variants.
	//
	// Any of "boolean", "multivariate".
	Kind FlagNewParamsKind `json:"kind,omitzero" api:"required"`
	// Human-readable name.
	Name string `json:"name" api:"required"`
	// What the flag does.
	Description param.Opt[string] `json:"description,omitzero"`
	// Percentage of eligible visitors (0 to 100) who receive a variant. A visitor
	// keeps the same variant as the rollout grows; lowering it drops visitors from the
	// flag. Defaults to 100.
	RolloutPercentage param.Opt[int64] `json:"rolloutPercentage,omitzero"`
	// Who is eligible. Omit to target every visitor on every page.
	TargetingRules FlagNewParamsTargetingRules `json:"targetingRules,omitzero"`
	// Required for `multivariate` flags: 2 to 20 variants whose weights total 100.
	// Omit for `boolean` flags.
	Variants []FlagNewParamsVariant `json:"variants,omitzero"`
	paramObj
}

func (r FlagNewParams) MarshalJSON() (data []byte, err error) {
	type shadow FlagNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *FlagNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// `boolean` for an on/off flag (one variant, `on`, with value `true`), or
// `multivariate` to serve one of several variants.
type FlagNewParamsKind string

const (
	FlagNewParamsKindBoolean      FlagNewParamsKind = "boolean"
	FlagNewParamsKindMultivariate FlagNewParamsKind = "multivariate"
)

// Who is eligible. Omit to target every visitor on every page.
//
// The property URLPatterns is required.
type FlagNewParamsTargetingRules struct {
	// Glob-style URL patterns that must match for the experiment to be eligible. Each
	// pattern is either a path (`/pricing`, matched on any domain) or a host-qualified
	// pattern (`get.example.com/pricing` or `https://get.example.com/pricing`, matched
	// against the full URL so a single domain or subdomain can be targeted). Use `*`
	// to match within a path segment and `**` to match across segments. Up to 200
	// patterns; each pattern up to 2000 characters. An empty array (or omitting the
	// field) matches all URLs — equivalent to `['**']`. The host(s) targeted here must
	// also appear in the parent experiment settings' `whitelistDomains` — that
	// allowlist is what limits which domains can load your experiments (see
	// `GET /experiment-settings`). If the host is missing, the SDK refuses to load
	// there and the experiment never runs, even after `POST /experiments/{id}/start`
	// succeeds.
	URLPatterns []string `json:"urlPatterns,omitzero" api:"required"`
	// Reserved audience identifier. It is stored with the experiment but is not
	// evaluated by the browser or server-side experiment runtime. Use
	// `visitorProperties`, URL patterns, query parameters, or visitor status for
	// runtime eligibility.
	AudienceID param.Opt[string] `json:"audienceId,omitzero"`
	// Additional query-string conditions that must all match for the visitor to
	// qualify.
	QueryParams []FlagNewParamsTargetingRulesQueryParam `json:"queryParams,omitzero"`
	// Optional runtime targeting rules. Recognized namespaced keys read visitor
	// context (`geo.*`, `utm.*`, `initial_utm.*`, `device.*`, `time.*`,
	// `query_params.*`, `visitor_status`, and `referrer`); any other bare key reads an
	// accumulated personalization property.
	VisitorProperties any `json:"visitorProperties,omitzero"`
	// Whether the experiment should target new visitors, returning visitors, or any
	// visitor.
	//
	// Any of "any", "new", "returning".
	VisitorStatus string `json:"visitorStatus,omitzero"`
	paramObj
}

func (r FlagNewParamsTargetingRules) MarshalJSON() (data []byte, err error) {
	type shadow FlagNewParamsTargetingRules
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *FlagNewParamsTargetingRules) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[FlagNewParamsTargetingRules](
		"visitorStatus", "any", "new", "returning",
	)
}

// The properties Key, Operator are required.
type FlagNewParamsTargetingRulesQueryParam struct {
	// Query string key to inspect on the current page URL.
	Key string `json:"key" api:"required"`
	// Comparison operator applied to the query string value.
	//
	// Any of "contains", "equals", "exists", "not_equals", "not_exists", "regex".
	Operator string `json:"operator,omitzero" api:"required"`
	// Comparison value used by operators that require one. Omit for `exists` and
	// `not_exists`.
	Value param.Opt[string] `json:"value,omitzero"`
	paramObj
}

func (r FlagNewParamsTargetingRulesQueryParam) MarshalJSON() (data []byte, err error) {
	type shadow FlagNewParamsTargetingRulesQueryParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *FlagNewParamsTargetingRulesQueryParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[FlagNewParamsTargetingRulesQueryParam](
		"operator", "contains", "equals", "exists", "not_equals", "not_exists", "regex",
	)
}

// The properties Key, Weight are required.
type FlagNewParamsVariant struct {
	// Code-facing variant key, unique within the flag. Lowercase letters, digits, `-`
	// and `_`, starting with a letter or digit; at most 100 characters.
	Key string `json:"key" api:"required"`
	// Share of the flag's rollout, as a whole-number percentage. Weights must
	// total 100.
	Weight int64 `json:"weight" api:"required"`
	// JSON value your code receives with this variant: a string, number, boolean,
	// array, object, or null. At most 4096 bytes as JSON.
	Value FlagNewParamsVariantValueUnion `json:"value,omitzero"`
	paramObj
}

func (r FlagNewParamsVariant) MarshalJSON() (data []byte, err error) {
	type shadow FlagNewParamsVariant
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *FlagNewParamsVariant) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type FlagNewParamsVariantValueUnion struct {
	OfString                    param.Opt[string]                         `json:",omitzero,inline"`
	OfFloat                     param.Opt[float64]                        `json:",omitzero,inline"`
	OfBool                      param.Opt[bool]                           `json:",omitzero,inline"`
	OfFlagNewsVariantValueArray []FlagNewParamsVariantValueArrayItemUnion `json:",omitzero,inline"`
	OfAnyMap                    map[string]any                            `json:",omitzero,inline"`
	paramUnion
}

func (u FlagNewParamsVariantValueUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfString,
		u.OfFloat,
		u.OfBool,
		u.OfFlagNewsVariantValueArray,
		u.OfAnyMap)
}
func (u *FlagNewParamsVariantValueUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type FlagNewParamsVariantValueArrayItemUnion struct {
	OfString   param.Opt[string]  `json:",omitzero,inline"`
	OfFloat    param.Opt[float64] `json:",omitzero,inline"`
	OfBool     param.Opt[bool]    `json:",omitzero,inline"`
	OfAnyArray []any              `json:",omitzero,inline"`
	OfAnyMap   map[string]any     `json:",omitzero,inline"`
	paramUnion
}

func (u FlagNewParamsVariantValueArrayItemUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfString,
		u.OfFloat,
		u.OfBool,
		u.OfAnyArray,
		u.OfAnyMap)
}
func (u *FlagNewParamsVariantValueArrayItemUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

type FlagUpdateParams struct {
	// New description. Send null to clear it.
	Description param.Opt[string] `json:"description,omitzero"`
	// New name. Omit to keep it.
	Name param.Opt[string] `json:"name,omitzero"`
	// Percentage of eligible visitors (0 to 100) who receive a variant. A visitor
	// keeps the same variant as the rollout grows; lowering it drops visitors from the
	// flag. Omit to keep it.
	RolloutPercentage param.Opt[int64] `json:"rolloutPercentage,omitzero"`
	// Replaces the targeting rules as a whole. Send null to target every visitor.
	TargetingRules FlagUpdateParamsTargetingRules `json:"targetingRules,omitzero"`
	// Replaces the variant set, matched by key so existing variants keep their IDs and
	// visitors keep their assignments. While the flag is `on`, only values and weights
	// can change; stop it to add, remove, or rename variants.
	Variants []FlagUpdateParamsVariant `json:"variants,omitzero"`
	paramObj
}

func (r FlagUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow FlagUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *FlagUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Replaces the targeting rules as a whole. Send null to target every visitor.
//
// The property URLPatterns is required.
type FlagUpdateParamsTargetingRules struct {
	// Glob-style URL patterns that must match for the experiment to be eligible. Each
	// pattern is either a path (`/pricing`, matched on any domain) or a host-qualified
	// pattern (`get.example.com/pricing` or `https://get.example.com/pricing`, matched
	// against the full URL so a single domain or subdomain can be targeted). Use `*`
	// to match within a path segment and `**` to match across segments. Up to 200
	// patterns; each pattern up to 2000 characters. An empty array (or omitting the
	// field) matches all URLs — equivalent to `['**']`. The host(s) targeted here must
	// also appear in the parent experiment settings' `whitelistDomains` — that
	// allowlist is what limits which domains can load your experiments (see
	// `GET /experiment-settings`). If the host is missing, the SDK refuses to load
	// there and the experiment never runs, even after `POST /experiments/{id}/start`
	// succeeds.
	URLPatterns []string `json:"urlPatterns,omitzero" api:"required"`
	// Reserved audience identifier. It is stored with the experiment but is not
	// evaluated by the browser or server-side experiment runtime. Use
	// `visitorProperties`, URL patterns, query parameters, or visitor status for
	// runtime eligibility.
	AudienceID param.Opt[string] `json:"audienceId,omitzero"`
	// Additional query-string conditions that must all match for the visitor to
	// qualify.
	QueryParams []FlagUpdateParamsTargetingRulesQueryParam `json:"queryParams,omitzero"`
	// Optional runtime targeting rules. Recognized namespaced keys read visitor
	// context (`geo.*`, `utm.*`, `initial_utm.*`, `device.*`, `time.*`,
	// `query_params.*`, `visitor_status`, and `referrer`); any other bare key reads an
	// accumulated personalization property.
	VisitorProperties any `json:"visitorProperties,omitzero"`
	// Whether the experiment should target new visitors, returning visitors, or any
	// visitor.
	//
	// Any of "any", "new", "returning".
	VisitorStatus string `json:"visitorStatus,omitzero"`
	paramObj
}

func (r FlagUpdateParamsTargetingRules) MarshalJSON() (data []byte, err error) {
	type shadow FlagUpdateParamsTargetingRules
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *FlagUpdateParamsTargetingRules) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[FlagUpdateParamsTargetingRules](
		"visitorStatus", "any", "new", "returning",
	)
}

// The properties Key, Operator are required.
type FlagUpdateParamsTargetingRulesQueryParam struct {
	// Query string key to inspect on the current page URL.
	Key string `json:"key" api:"required"`
	// Comparison operator applied to the query string value.
	//
	// Any of "contains", "equals", "exists", "not_equals", "not_exists", "regex".
	Operator string `json:"operator,omitzero" api:"required"`
	// Comparison value used by operators that require one. Omit for `exists` and
	// `not_exists`.
	Value param.Opt[string] `json:"value,omitzero"`
	paramObj
}

func (r FlagUpdateParamsTargetingRulesQueryParam) MarshalJSON() (data []byte, err error) {
	type shadow FlagUpdateParamsTargetingRulesQueryParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *FlagUpdateParamsTargetingRulesQueryParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[FlagUpdateParamsTargetingRulesQueryParam](
		"operator", "contains", "equals", "exists", "not_equals", "not_exists", "regex",
	)
}

// The properties Key, Weight are required.
type FlagUpdateParamsVariant struct {
	// Code-facing variant key, unique within the flag. Lowercase letters, digits, `-`
	// and `_`, starting with a letter or digit; at most 100 characters.
	Key string `json:"key" api:"required"`
	// Share of the flag's rollout, as a whole-number percentage. Weights must
	// total 100.
	Weight int64 `json:"weight" api:"required"`
	// JSON value your code receives with this variant: a string, number, boolean,
	// array, object, or null. At most 4096 bytes as JSON.
	Value FlagUpdateParamsVariantValueUnion `json:"value,omitzero"`
	paramObj
}

func (r FlagUpdateParamsVariant) MarshalJSON() (data []byte, err error) {
	type shadow FlagUpdateParamsVariant
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *FlagUpdateParamsVariant) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type FlagUpdateParamsVariantValueUnion struct {
	OfString                       param.Opt[string]                            `json:",omitzero,inline"`
	OfFloat                        param.Opt[float64]                           `json:",omitzero,inline"`
	OfBool                         param.Opt[bool]                              `json:",omitzero,inline"`
	OfFlagUpdatesVariantValueArray []FlagUpdateParamsVariantValueArrayItemUnion `json:",omitzero,inline"`
	OfAnyMap                       map[string]any                               `json:",omitzero,inline"`
	paramUnion
}

func (u FlagUpdateParamsVariantValueUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfString,
		u.OfFloat,
		u.OfBool,
		u.OfFlagUpdatesVariantValueArray,
		u.OfAnyMap)
}
func (u *FlagUpdateParamsVariantValueUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type FlagUpdateParamsVariantValueArrayItemUnion struct {
	OfString   param.Opt[string]  `json:",omitzero,inline"`
	OfFloat    param.Opt[float64] `json:",omitzero,inline"`
	OfBool     param.Opt[bool]    `json:",omitzero,inline"`
	OfAnyArray []any              `json:",omitzero,inline"`
	OfAnyMap   map[string]any     `json:",omitzero,inline"`
	paramUnion
}

func (u FlagUpdateParamsVariantValueArrayItemUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfString,
		u.OfFloat,
		u.OfBool,
		u.OfAnyArray,
		u.OfAnyMap)
}
func (u *FlagUpdateParamsVariantValueArrayItemUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

type FlagRolloutParams struct {
	// Variant to serve to every eligible visitor, from the flag's `variants`.
	VariantID string `json:"variantId" api:"required"`
	paramObj
}

func (r FlagRolloutParams) MarshalJSON() (data []byte, err error) {
	type shadow FlagRolloutParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *FlagRolloutParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FlagResultsParams struct {
	// Calendar days to count, ending today, in the organization's reporting time zone.
	// Defaults to 30.
	Days param.Opt[int64] `query:"days,omitzero" json:"-"`
	// Event name that counts as a conversion, for example a booking. Without it, every
	// `conversions` is null.
	GoalEvent param.Opt[string] `query:"goalEvent,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [FlagResultsParams]'s query parameters as `url.Values`.
func (r FlagResultsParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
