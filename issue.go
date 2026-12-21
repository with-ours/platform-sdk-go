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
	"time"

	"github.com/with-ours/platform-sdk-go/v2/internal/apijson"
	"github.com/with-ours/platform-sdk-go/v2/internal/apiquery"
	"github.com/with-ours/platform-sdk-go/v2/internal/requestconfig"
	"github.com/with-ours/platform-sdk-go/v2/option"
	"github.com/with-ours/platform-sdk-go/v2/packages/pagination"
	"github.com/with-ours/platform-sdk-go/v2/packages/param"
	"github.com/with-ours/platform-sdk-go/v2/packages/respjson"
)

// IssueService contains methods and other services that help with interacting with
// the ours-privacy-platform API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewIssueService] method instead.
type IssueService struct {
	Options []option.RequestOption
}

// NewIssueService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewIssueService(opts ...option.RequestOption) (r IssueService) {
	r = IssueService{}
	r.Options = opts
	return
}

// List the problems found across the account, in one state, most severe and most
// recently changed first. Each issue says what is wrong, why it matters, and what
// was checked. Only issues in areas the caller can read are returned: consent
// needs `consentSettings:list`, `webScanner:list`, and `webScanner:find`, web
// scanner `webScanner:list`, destinations `destination:list`, sources
// `source:list`, and data governance `globalDispatch:list`; setup issues need no
// more. API keys cannot hold the analytics and account read scopes, so those
// issues are not returned to an API key. Use `GET /rest/v1/issues/{id}` for how to
// fix one, then `POST /rest/v1/issues/{id}/snooze`, `/ignore`, `/resolve`, or
// `/reopen` to triage it. Requires the Issues feature. Requires API-key scope or
// current OAuth user permission: issue:list
func (r *IssueService) List(ctx context.Context, query IssueListParams, opts ...option.RequestOption) (res *pagination.Cursor[IssueListResponse], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "rest/v1/issues"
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

// List the problems found across the account, in one state, most severe and most
// recently changed first. Each issue says what is wrong, why it matters, and what
// was checked. Only issues in areas the caller can read are returned: consent
// needs `consentSettings:list`, `webScanner:list`, and `webScanner:find`, web
// scanner `webScanner:list`, destinations `destination:list`, sources
// `source:list`, and data governance `globalDispatch:list`; setup issues need no
// more. API keys cannot hold the analytics and account read scopes, so those
// issues are not returned to an API key. Use `GET /rest/v1/issues/{id}` for how to
// fix one, then `POST /rest/v1/issues/{id}/snooze`, `/ignore`, `/resolve`, or
// `/reopen` to triage it. Requires the Issues feature. Requires API-key scope or
// current OAuth user permission: issue:list
func (r *IssueService) ListAutoPaging(ctx context.Context, query IssueListParams, opts ...option.RequestOption) *pagination.CursorAutoPager[IssueListResponse] {
	return pagination.NewCursorAutoPager(r.List(ctx, query, opts...))
}

// Fetch one issue with its affected items, the newest page of its history, and a
// guide to fixing it with links to the dashboard pages where the fix is made. An
// issue in an area the caller cannot read returns 404, the same as a missing id.
// Requires the Issues feature. Requires API-key scope or current OAuth user
// permission: issue:find
func (r *IssueService) Get(ctx context.Context, id string, opts ...option.RequestOption) (res *IssueGetResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/issues/%s", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Page through every change to an issue: when it opened, reopened, and was
// snoozed, ignored, or resolved, and by whom. Pass `pagination.nextCursor` as
// `cursor` for older changes. Requires the Issues feature. Requires API-key scope
// or current OAuth user permission: issue:find
func (r *IssueService) History(ctx context.Context, id string, query IssueHistoryParams, opts ...option.RequestOption) (res *IssueHistoryResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/issues/%s/history", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Hide an open or snoozed issue until a time up to 180 days ahead, with a reason.
// It reopens on its own at that time, or sooner if a later check finds new
// affected items or a worse severity. Snoozing changes only the issue, never the
// product setting behind it. Requires the issue:triage scope and the read scope of
// the issue area. Requires API-key scope or current OAuth user permission:
// issue:triage
func (r *IssueService) Snooze(ctx context.Context, id string, body IssueSnoozeParams, opts ...option.RequestOption) (res *IssueSnoozeResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/issues/%s/snooze", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Stop showing an open or snoozed issue as work to do, with a reason such as an
// accepted risk or a false positive. It stays ignored until a later check finds
// new affected items or a worse severity, or someone reopens it. Requires the
// issue:triage scope and the read scope of the issue area. Requires API-key scope
// or current OAuth user permission: issue:triage
func (r *IssueService) Ignore(ctx context.Context, id string, body IssueIgnoreParams, opts ...option.RequestOption) (res *IssueIgnoreResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/issues/%s/ignore", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Mark an open, snoozed, or ignored issue fixed. The next check reopens it if the
// problem is still there. Requires the issue:triage scope and the read scope of
// the issue area. Requires API-key scope or current OAuth user permission:
// issue:triage
func (r *IssueService) Resolve(ctx context.Context, id string, body IssueResolveParams, opts ...option.RequestOption) (res *IssueResolveResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/issues/%s/resolve", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Reopen a snoozed, ignored, or resolved issue so it shows as work to do again.
// Requires the issue:triage scope and the read scope of the issue area. Requires
// API-key scope or current OAuth user permission: issue:triage
func (r *IssueService) Reopen(ctx context.Context, id string, opts ...option.RequestOption) (res *IssueReopenResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/issues/%s/reopen", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

// Fix one vendor on a `consent.cmp-uncategorized-vendors` issue: add it to the
// issue's consent banner, in a consent category you choose, covering every host
// the latest scans found for it. `vendor` is one of the issue's
// `affectedMemberKeys`; `category` is the `value` of one of the banner's
// categories, from `GET /rest/v1/consent-settings/{id}` with the issue's
// `subjectId`. This changes the saved banner, not the live one: the vendor stays
// on the issue, counted in `facts.unpublishedVendorCount`, until you publish with
// `POST /rest/v1/versions` (list the banner in `includeConsentSettings` to publish
// only it) and the next daily check runs. Requires API-key scope or current OAuth
// user permission: issue:triage, consentSettings:list, consentSettings:update,
// webScanner:list, webScanner:find, webScanner:update
func (r *IssueService) AddVendorToCmp(ctx context.Context, id string, body IssueAddVendorToCmpParams, opts ...option.RequestOption) (res *IssueAddVendorToCmpResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/issues/%s/add-vendor-to-cmp", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

type IssueListResponse struct {
	ID string `json:"id" api:"required"`
	// The grouped findings under this issue, such as hosts, vendors, or event names.
	AffectedMemberKeys []string `json:"affectedMemberKeys" api:"required"`
	// The product area the issue belongs to.
	//
	// Any of "CONSENT", "WEB_SCANNER", "DESTINATIONS", "SOURCES", "DATA_GOVERNANCE",
	// "ANALYTICS", "SETUP", "ACCOUNT".
	Area IssueListResponseArea `json:"area" api:"required"`
	// The check missed its expected run, so the issue may be out of date.
	CheckDelayed bool `json:"checkDelayed" api:"required"`
	// A newer check has started and not finished.
	CheckPending bool `json:"checkPending" api:"required"`
	// The issue type: the check that found it.
	Detector string `json:"detector" api:"required"`
	// Counts, flags, and categories the check recorded. Never event payloads.
	Facts       map[string]IssueListResponseFactUnion `json:"facts" api:"required"`
	FirstSeenAt string                                `json:"firstSeenAt" api:"required"`
	// Why the issue matters.
	Impact string `json:"impact" api:"required"`
	// When the issue last opened, changed severity, or gained affected members.
	LastMaterialChangeAt string `json:"lastMaterialChangeAt" api:"required"`
	// Starts at 1 and goes up each time the problem returns after a verified fix.
	Occurrence int64 `json:"occurrence" api:"required"`
	// Any of "CRITICAL", "HIGH", "MEDIUM", "LOW", "INFO".
	Severity IssueListResponseSeverity `json:"severity" api:"required"`
	// Any of "OPEN", "SNOOZED", "RESOLVED", "IGNORED".
	State IssueListResponseState `json:"state" api:"required"`
	// The id of the checked item.
	SubjectID string `json:"subjectId" api:"required"`
	// What was checked, such as a web scanner or a destination.
	SubjectKind   string `json:"subjectKind" api:"required"`
	Title         string `json:"title" api:"required"`
	LastCheckedAt string `json:"lastCheckedAt" api:"nullable"`
	// How a resolved issue was resolved: `AUTO` when a later check proved the problem
	// gone, `PERSON` when someone marked it fixed, `NO_LONGER_APPLICABLE` when the
	// checked item was disabled or deleted.
	//
	// Any of "AUTO", "PERSON", "NO_LONGER_APPLICABLE".
	Resolution IssueListResponseResolution `json:"resolution" api:"nullable"`
	// What a person recorded when they snoozed, ignored, or resolved the issue.
	Triage IssueListResponseTriage `json:"triage" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                   respjson.Field
		AffectedMemberKeys   respjson.Field
		Area                 respjson.Field
		CheckDelayed         respjson.Field
		CheckPending         respjson.Field
		Detector             respjson.Field
		Facts                respjson.Field
		FirstSeenAt          respjson.Field
		Impact               respjson.Field
		LastMaterialChangeAt respjson.Field
		Occurrence           respjson.Field
		Severity             respjson.Field
		State                respjson.Field
		SubjectID            respjson.Field
		SubjectKind          respjson.Field
		Title                respjson.Field
		LastCheckedAt        respjson.Field
		Resolution           respjson.Field
		Triage               respjson.Field
		ExtraFields          map[string]respjson.Field
		raw                  string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IssueListResponse) RawJSON() string { return r.JSON.raw }
func (r *IssueListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The product area the issue belongs to.
type IssueListResponseArea string

const (
	IssueListResponseAreaConsent        IssueListResponseArea = "CONSENT"
	IssueListResponseAreaWebScanner     IssueListResponseArea = "WEB_SCANNER"
	IssueListResponseAreaDestinations   IssueListResponseArea = "DESTINATIONS"
	IssueListResponseAreaSources        IssueListResponseArea = "SOURCES"
	IssueListResponseAreaDataGovernance IssueListResponseArea = "DATA_GOVERNANCE"
	IssueListResponseAreaAnalytics      IssueListResponseArea = "ANALYTICS"
	IssueListResponseAreaSetup          IssueListResponseArea = "SETUP"
	IssueListResponseAreaAccount        IssueListResponseArea = "ACCOUNT"
)

// IssueListResponseFactUnion contains all possible properties and values from
// [string], [float64], [bool], [[]any], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfIssueListResponseFactMapItem]
type IssueListResponseFactUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfIssueListResponseFactMapItem any `json:",inline"`
	JSON                           struct {
		OfString                       respjson.Field
		OfFloat                        respjson.Field
		OfBool                         respjson.Field
		OfAnyArray                     respjson.Field
		OfIssueListResponseFactMapItem respjson.Field
		raw                            string
	} `json:"-"`
}

func (u IssueListResponseFactUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u IssueListResponseFactUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u IssueListResponseFactUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u IssueListResponseFactUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u IssueListResponseFactUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u IssueListResponseFactUnion) RawJSON() string { return u.JSON.raw }

func (r *IssueListResponseFactUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IssueListResponseSeverity string

const (
	IssueListResponseSeverityCritical IssueListResponseSeverity = "CRITICAL"
	IssueListResponseSeverityHigh     IssueListResponseSeverity = "HIGH"
	IssueListResponseSeverityMedium   IssueListResponseSeverity = "MEDIUM"
	IssueListResponseSeverityLow      IssueListResponseSeverity = "LOW"
	IssueListResponseSeverityInfo     IssueListResponseSeverity = "INFO"
)

type IssueListResponseState string

const (
	IssueListResponseStateOpen     IssueListResponseState = "OPEN"
	IssueListResponseStateSnoozed  IssueListResponseState = "SNOOZED"
	IssueListResponseStateResolved IssueListResponseState = "RESOLVED"
	IssueListResponseStateIgnored  IssueListResponseState = "IGNORED"
)

// How a resolved issue was resolved: `AUTO` when a later check proved the problem
// gone, `PERSON` when someone marked it fixed, `NO_LONGER_APPLICABLE` when the
// checked item was disabled or deleted.
type IssueListResponseResolution string

const (
	IssueListResponseResolutionAuto               IssueListResponseResolution = "AUTO"
	IssueListResponseResolutionPerson             IssueListResponseResolution = "PERSON"
	IssueListResponseResolutionNoLongerApplicable IssueListResponseResolution = "NO_LONGER_APPLICABLE"
)

// What a person recorded when they snoozed, ignored, or resolved the issue.
type IssueListResponseTriage struct {
	At     string `json:"at" api:"required"`
	UserID string `json:"userId" api:"required"`
	// Any of "ACCEPTED_RISK", "FALSE_POSITIVE", "NOT_RELEVANT", "OTHER".
	IgnoreReason string `json:"ignoreReason" api:"nullable"`
	Note         string `json:"note" api:"nullable"`
	SnoozedUntil string `json:"snoozedUntil" api:"nullable"`
	// Any of "FIX_IN_PROGRESS", "PLANNED", "WAITING_ON_SOMEONE", "OTHER".
	SnoozeReason string `json:"snoozeReason" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		At           respjson.Field
		UserID       respjson.Field
		IgnoreReason respjson.Field
		Note         respjson.Field
		SnoozedUntil respjson.Field
		SnoozeReason respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IssueListResponseTriage) RawJSON() string { return r.JSON.raw }
func (r *IssueListResponseTriage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IssueGetResponse struct {
	ID string `json:"id" api:"required"`
	// The grouped findings under this issue, such as hosts, vendors, or event names.
	AffectedMemberKeys []string `json:"affectedMemberKeys" api:"required"`
	// The product area the issue belongs to.
	//
	// Any of "CONSENT", "WEB_SCANNER", "DESTINATIONS", "SOURCES", "DATA_GOVERNANCE",
	// "ANALYTICS", "SETUP", "ACCOUNT".
	Area IssueGetResponseArea `json:"area" api:"required"`
	// The check missed its expected run, so the issue may be out of date.
	CheckDelayed bool `json:"checkDelayed" api:"required"`
	// A newer check has started and not finished.
	CheckPending bool `json:"checkPending" api:"required"`
	// The issue type: the check that found it.
	Detector string `json:"detector" api:"required"`
	// Counts, flags, and categories the check recorded. Never event payloads.
	Facts       map[string]IssueGetResponseFactUnion `json:"facts" api:"required"`
	FirstSeenAt string                               `json:"firstSeenAt" api:"required"`
	// Why the issue matters.
	Impact string `json:"impact" api:"required"`
	// When the issue last opened, changed severity, or gained affected members.
	LastMaterialChangeAt string `json:"lastMaterialChangeAt" api:"required"`
	// Starts at 1 and goes up each time the problem returns after a verified fix.
	Occurrence     int64                          `json:"occurrence" api:"required"`
	ResolvedValues IssueGetResponseResolvedValues `json:"resolvedValues" api:"required"`
	// Any of "CRITICAL", "HIGH", "MEDIUM", "LOW", "INFO".
	Severity IssueGetResponseSeverity `json:"severity" api:"required"`
	// Any of "OPEN", "SNOOZED", "RESOLVED", "IGNORED".
	State IssueGetResponseState `json:"state" api:"required"`
	// The id of the checked item.
	SubjectID string `json:"subjectId" api:"required"`
	// What was checked, such as a web scanner or a destination.
	SubjectKind   string `json:"subjectKind" api:"required"`
	Title         string `json:"title" api:"required"`
	LastCheckedAt string `json:"lastCheckedAt" api:"nullable"`
	// How a resolved issue was resolved: `AUTO` when a later check proved the problem
	// gone, `PERSON` when someone marked it fixed, `NO_LONGER_APPLICABLE` when the
	// checked item was disabled or deleted.
	//
	// Any of "AUTO", "PERSON", "NO_LONGER_APPLICABLE".
	Resolution IssueGetResponseResolution `json:"resolution" api:"nullable"`
	// What a person recorded when they snoozed, ignored, or resolved the issue.
	Triage IssueGetResponseTriage `json:"triage" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                   respjson.Field
		AffectedMemberKeys   respjson.Field
		Area                 respjson.Field
		CheckDelayed         respjson.Field
		CheckPending         respjson.Field
		Detector             respjson.Field
		Facts                respjson.Field
		FirstSeenAt          respjson.Field
		Impact               respjson.Field
		LastMaterialChangeAt respjson.Field
		Occurrence           respjson.Field
		ResolvedValues       respjson.Field
		Severity             respjson.Field
		State                respjson.Field
		SubjectID            respjson.Field
		SubjectKind          respjson.Field
		Title                respjson.Field
		LastCheckedAt        respjson.Field
		Resolution           respjson.Field
		Triage               respjson.Field
		ExtraFields          map[string]respjson.Field
		raw                  string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IssueGetResponse) RawJSON() string { return r.JSON.raw }
func (r *IssueGetResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The product area the issue belongs to.
type IssueGetResponseArea string

const (
	IssueGetResponseAreaConsent        IssueGetResponseArea = "CONSENT"
	IssueGetResponseAreaWebScanner     IssueGetResponseArea = "WEB_SCANNER"
	IssueGetResponseAreaDestinations   IssueGetResponseArea = "DESTINATIONS"
	IssueGetResponseAreaSources        IssueGetResponseArea = "SOURCES"
	IssueGetResponseAreaDataGovernance IssueGetResponseArea = "DATA_GOVERNANCE"
	IssueGetResponseAreaAnalytics      IssueGetResponseArea = "ANALYTICS"
	IssueGetResponseAreaSetup          IssueGetResponseArea = "SETUP"
	IssueGetResponseAreaAccount        IssueGetResponseArea = "ACCOUNT"
)

// IssueGetResponseFactUnion contains all possible properties and values from
// [string], [float64], [bool], [[]any], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray OfIssueGetResponseFactMapItem]
type IssueGetResponseFactUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfIssueGetResponseFactMapItem any `json:",inline"`
	JSON                          struct {
		OfString                      respjson.Field
		OfFloat                       respjson.Field
		OfBool                        respjson.Field
		OfAnyArray                    respjson.Field
		OfIssueGetResponseFactMapItem respjson.Field
		raw                           string
	} `json:"-"`
}

func (u IssueGetResponseFactUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u IssueGetResponseFactUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u IssueGetResponseFactUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u IssueGetResponseFactUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u IssueGetResponseFactUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u IssueGetResponseFactUnion) RawJSON() string { return u.JSON.raw }

func (r *IssueGetResponseFactUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IssueGetResponseResolvedValues struct {
	// The newest page of changes. Use GET /rest/v1/issues/{id}/history for older
	// pages.
	History IssueGetResponseResolvedValuesHistory `json:"history" api:"required"`
	// How to understand and fix this type of issue. Null for a type without a guide.
	Guide IssueGetResponseResolvedValuesGuide `json:"guide" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		History     respjson.Field
		Guide       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IssueGetResponseResolvedValues) RawJSON() string { return r.JSON.raw }
func (r *IssueGetResponseResolvedValues) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The newest page of changes. Use GET /rest/v1/issues/{id}/history for older
// pages.
type IssueGetResponseResolvedValuesHistory struct {
	// Changes to the issue, newest first, 25 a page.
	Entities   []IssueGetResponseResolvedValuesHistoryEntity   `json:"entities" api:"required"`
	Pagination IssueGetResponseResolvedValuesHistoryPagination `json:"pagination" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Entities    respjson.Field
		Pagination  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IssueGetResponseResolvedValuesHistory) RawJSON() string { return r.JSON.raw }
func (r *IssueGetResponseResolvedValuesHistory) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IssueGetResponseResolvedValuesHistoryEntity struct {
	At string `json:"at" api:"required"`
	// Any of "OPENED", "REOPENED", "SNOOZED", "IGNORED", "RESOLVED".
	Kind       string `json:"kind" api:"required"`
	Occurrence int64  `json:"occurrence" api:"required"`
	// Any of "NEW_MEMBER", "WORSE_SEVERITY", "SNOOZE_ENDED", "STILL_PRESENT",
	// "PERSON".
	Cause string `json:"cause" api:"nullable"`
	// Any of "ACCEPTED_RISK", "FALSE_POSITIVE", "NOT_RELEVANT", "OTHER".
	IgnoreReason string `json:"ignoreReason" api:"nullable"`
	// Any of "AUTO", "PERSON", "NO_LONGER_APPLICABLE".
	Resolution   string `json:"resolution" api:"nullable"`
	SnoozedUntil string `json:"snoozedUntil" api:"nullable"`
	// Any of "FIX_IN_PROGRESS", "PLANNED", "WAITING_ON_SOMEONE", "OTHER".
	SnoozeReason string `json:"snoozeReason" api:"nullable"`
	// Set when a person made the change.
	UserID string `json:"userId" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		At           respjson.Field
		Kind         respjson.Field
		Occurrence   respjson.Field
		Cause        respjson.Field
		IgnoreReason respjson.Field
		Resolution   respjson.Field
		SnoozedUntil respjson.Field
		SnoozeReason respjson.Field
		UserID       respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IssueGetResponseResolvedValuesHistoryEntity) RawJSON() string { return r.JSON.raw }
func (r *IssueGetResponseResolvedValuesHistoryEntity) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IssueGetResponseResolvedValuesHistoryPagination struct {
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
func (r IssueGetResponseResolvedValuesHistoryPagination) RawJSON() string { return r.JSON.raw }
func (r *IssueGetResponseResolvedValuesHistoryPagination) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// How to understand and fix this type of issue. Null for a type without a guide.
type IssueGetResponseResolvedValuesGuide struct {
	Actions     []IssueGetResponseResolvedValuesGuideAction `json:"actions" api:"required"`
	Explanation string                                      `json:"explanation" api:"required"`
	HowToFix    string                                      `json:"howToFix" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Actions     respjson.Field
		Explanation respjson.Field
		HowToFix    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IssueGetResponseResolvedValuesGuide) RawJSON() string { return r.JSON.raw }
func (r *IssueGetResponseResolvedValuesGuide) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IssueGetResponseResolvedValuesGuideAction struct {
	ID    string `json:"id" api:"required"`
	Label string `json:"label" api:"required"`
	// The dashboard page where the fix is made.
	Path string `json:"path" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Label       respjson.Field
		Path        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IssueGetResponseResolvedValuesGuideAction) RawJSON() string { return r.JSON.raw }
func (r *IssueGetResponseResolvedValuesGuideAction) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IssueGetResponseSeverity string

const (
	IssueGetResponseSeverityCritical IssueGetResponseSeverity = "CRITICAL"
	IssueGetResponseSeverityHigh     IssueGetResponseSeverity = "HIGH"
	IssueGetResponseSeverityMedium   IssueGetResponseSeverity = "MEDIUM"
	IssueGetResponseSeverityLow      IssueGetResponseSeverity = "LOW"
	IssueGetResponseSeverityInfo     IssueGetResponseSeverity = "INFO"
)

type IssueGetResponseState string

const (
	IssueGetResponseStateOpen     IssueGetResponseState = "OPEN"
	IssueGetResponseStateSnoozed  IssueGetResponseState = "SNOOZED"
	IssueGetResponseStateResolved IssueGetResponseState = "RESOLVED"
	IssueGetResponseStateIgnored  IssueGetResponseState = "IGNORED"
)

// How a resolved issue was resolved: `AUTO` when a later check proved the problem
// gone, `PERSON` when someone marked it fixed, `NO_LONGER_APPLICABLE` when the
// checked item was disabled or deleted.
type IssueGetResponseResolution string

const (
	IssueGetResponseResolutionAuto               IssueGetResponseResolution = "AUTO"
	IssueGetResponseResolutionPerson             IssueGetResponseResolution = "PERSON"
	IssueGetResponseResolutionNoLongerApplicable IssueGetResponseResolution = "NO_LONGER_APPLICABLE"
)

// What a person recorded when they snoozed, ignored, or resolved the issue.
type IssueGetResponseTriage struct {
	At     string `json:"at" api:"required"`
	UserID string `json:"userId" api:"required"`
	// Any of "ACCEPTED_RISK", "FALSE_POSITIVE", "NOT_RELEVANT", "OTHER".
	IgnoreReason string `json:"ignoreReason" api:"nullable"`
	Note         string `json:"note" api:"nullable"`
	SnoozedUntil string `json:"snoozedUntil" api:"nullable"`
	// Any of "FIX_IN_PROGRESS", "PLANNED", "WAITING_ON_SOMEONE", "OTHER".
	SnoozeReason string `json:"snoozeReason" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		At           respjson.Field
		UserID       respjson.Field
		IgnoreReason respjson.Field
		Note         respjson.Field
		SnoozedUntil respjson.Field
		SnoozeReason respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IssueGetResponseTriage) RawJSON() string { return r.JSON.raw }
func (r *IssueGetResponseTriage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IssueHistoryResponse struct {
	// Changes to the issue, newest first, 25 a page.
	Entities   []IssueHistoryResponseEntity   `json:"entities" api:"required"`
	Pagination IssueHistoryResponsePagination `json:"pagination" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Entities    respjson.Field
		Pagination  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IssueHistoryResponse) RawJSON() string { return r.JSON.raw }
func (r *IssueHistoryResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IssueHistoryResponseEntity struct {
	At string `json:"at" api:"required"`
	// Any of "OPENED", "REOPENED", "SNOOZED", "IGNORED", "RESOLVED".
	Kind       string `json:"kind" api:"required"`
	Occurrence int64  `json:"occurrence" api:"required"`
	// Any of "NEW_MEMBER", "WORSE_SEVERITY", "SNOOZE_ENDED", "STILL_PRESENT",
	// "PERSON".
	Cause string `json:"cause" api:"nullable"`
	// Any of "ACCEPTED_RISK", "FALSE_POSITIVE", "NOT_RELEVANT", "OTHER".
	IgnoreReason string `json:"ignoreReason" api:"nullable"`
	// Any of "AUTO", "PERSON", "NO_LONGER_APPLICABLE".
	Resolution   string `json:"resolution" api:"nullable"`
	SnoozedUntil string `json:"snoozedUntil" api:"nullable"`
	// Any of "FIX_IN_PROGRESS", "PLANNED", "WAITING_ON_SOMEONE", "OTHER".
	SnoozeReason string `json:"snoozeReason" api:"nullable"`
	// Set when a person made the change.
	UserID string `json:"userId" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		At           respjson.Field
		Kind         respjson.Field
		Occurrence   respjson.Field
		Cause        respjson.Field
		IgnoreReason respjson.Field
		Resolution   respjson.Field
		SnoozedUntil respjson.Field
		SnoozeReason respjson.Field
		UserID       respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IssueHistoryResponseEntity) RawJSON() string { return r.JSON.raw }
func (r *IssueHistoryResponseEntity) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IssueHistoryResponsePagination struct {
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
func (r IssueHistoryResponsePagination) RawJSON() string { return r.JSON.raw }
func (r *IssueHistoryResponsePagination) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IssueSnoozeResponse struct {
	ID string `json:"id" api:"required"`
	// The grouped findings under this issue, such as hosts, vendors, or event names.
	AffectedMemberKeys []string `json:"affectedMemberKeys" api:"required"`
	// The product area the issue belongs to.
	//
	// Any of "CONSENT", "WEB_SCANNER", "DESTINATIONS", "SOURCES", "DATA_GOVERNANCE",
	// "ANALYTICS", "SETUP", "ACCOUNT".
	Area IssueSnoozeResponseArea `json:"area" api:"required"`
	// The check missed its expected run, so the issue may be out of date.
	CheckDelayed bool `json:"checkDelayed" api:"required"`
	// A newer check has started and not finished.
	CheckPending bool `json:"checkPending" api:"required"`
	// The issue type: the check that found it.
	Detector string `json:"detector" api:"required"`
	// Counts, flags, and categories the check recorded. Never event payloads.
	Facts       map[string]IssueSnoozeResponseFactUnion `json:"facts" api:"required"`
	FirstSeenAt string                                  `json:"firstSeenAt" api:"required"`
	// Why the issue matters.
	Impact string `json:"impact" api:"required"`
	// When the issue last opened, changed severity, or gained affected members.
	LastMaterialChangeAt string `json:"lastMaterialChangeAt" api:"required"`
	// Starts at 1 and goes up each time the problem returns after a verified fix.
	Occurrence int64 `json:"occurrence" api:"required"`
	// Any of "CRITICAL", "HIGH", "MEDIUM", "LOW", "INFO".
	Severity IssueSnoozeResponseSeverity `json:"severity" api:"required"`
	// Any of "OPEN", "SNOOZED", "RESOLVED", "IGNORED".
	State IssueSnoozeResponseState `json:"state" api:"required"`
	// The id of the checked item.
	SubjectID string `json:"subjectId" api:"required"`
	// What was checked, such as a web scanner or a destination.
	SubjectKind   string `json:"subjectKind" api:"required"`
	Title         string `json:"title" api:"required"`
	LastCheckedAt string `json:"lastCheckedAt" api:"nullable"`
	// How a resolved issue was resolved: `AUTO` when a later check proved the problem
	// gone, `PERSON` when someone marked it fixed, `NO_LONGER_APPLICABLE` when the
	// checked item was disabled or deleted.
	//
	// Any of "AUTO", "PERSON", "NO_LONGER_APPLICABLE".
	Resolution IssueSnoozeResponseResolution `json:"resolution" api:"nullable"`
	// What a person recorded when they snoozed, ignored, or resolved the issue.
	Triage IssueSnoozeResponseTriage `json:"triage" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                   respjson.Field
		AffectedMemberKeys   respjson.Field
		Area                 respjson.Field
		CheckDelayed         respjson.Field
		CheckPending         respjson.Field
		Detector             respjson.Field
		Facts                respjson.Field
		FirstSeenAt          respjson.Field
		Impact               respjson.Field
		LastMaterialChangeAt respjson.Field
		Occurrence           respjson.Field
		Severity             respjson.Field
		State                respjson.Field
		SubjectID            respjson.Field
		SubjectKind          respjson.Field
		Title                respjson.Field
		LastCheckedAt        respjson.Field
		Resolution           respjson.Field
		Triage               respjson.Field
		ExtraFields          map[string]respjson.Field
		raw                  string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IssueSnoozeResponse) RawJSON() string { return r.JSON.raw }
func (r *IssueSnoozeResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The product area the issue belongs to.
type IssueSnoozeResponseArea string

const (
	IssueSnoozeResponseAreaConsent        IssueSnoozeResponseArea = "CONSENT"
	IssueSnoozeResponseAreaWebScanner     IssueSnoozeResponseArea = "WEB_SCANNER"
	IssueSnoozeResponseAreaDestinations   IssueSnoozeResponseArea = "DESTINATIONS"
	IssueSnoozeResponseAreaSources        IssueSnoozeResponseArea = "SOURCES"
	IssueSnoozeResponseAreaDataGovernance IssueSnoozeResponseArea = "DATA_GOVERNANCE"
	IssueSnoozeResponseAreaAnalytics      IssueSnoozeResponseArea = "ANALYTICS"
	IssueSnoozeResponseAreaSetup          IssueSnoozeResponseArea = "SETUP"
	IssueSnoozeResponseAreaAccount        IssueSnoozeResponseArea = "ACCOUNT"
)

// IssueSnoozeResponseFactUnion contains all possible properties and values from
// [string], [float64], [bool], [[]any], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfIssueSnoozeResponseFactMapItem]
type IssueSnoozeResponseFactUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfIssueSnoozeResponseFactMapItem any `json:",inline"`
	JSON                             struct {
		OfString                         respjson.Field
		OfFloat                          respjson.Field
		OfBool                           respjson.Field
		OfAnyArray                       respjson.Field
		OfIssueSnoozeResponseFactMapItem respjson.Field
		raw                              string
	} `json:"-"`
}

func (u IssueSnoozeResponseFactUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u IssueSnoozeResponseFactUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u IssueSnoozeResponseFactUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u IssueSnoozeResponseFactUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u IssueSnoozeResponseFactUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u IssueSnoozeResponseFactUnion) RawJSON() string { return u.JSON.raw }

func (r *IssueSnoozeResponseFactUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IssueSnoozeResponseSeverity string

const (
	IssueSnoozeResponseSeverityCritical IssueSnoozeResponseSeverity = "CRITICAL"
	IssueSnoozeResponseSeverityHigh     IssueSnoozeResponseSeverity = "HIGH"
	IssueSnoozeResponseSeverityMedium   IssueSnoozeResponseSeverity = "MEDIUM"
	IssueSnoozeResponseSeverityLow      IssueSnoozeResponseSeverity = "LOW"
	IssueSnoozeResponseSeverityInfo     IssueSnoozeResponseSeverity = "INFO"
)

type IssueSnoozeResponseState string

const (
	IssueSnoozeResponseStateOpen     IssueSnoozeResponseState = "OPEN"
	IssueSnoozeResponseStateSnoozed  IssueSnoozeResponseState = "SNOOZED"
	IssueSnoozeResponseStateResolved IssueSnoozeResponseState = "RESOLVED"
	IssueSnoozeResponseStateIgnored  IssueSnoozeResponseState = "IGNORED"
)

// How a resolved issue was resolved: `AUTO` when a later check proved the problem
// gone, `PERSON` when someone marked it fixed, `NO_LONGER_APPLICABLE` when the
// checked item was disabled or deleted.
type IssueSnoozeResponseResolution string

const (
	IssueSnoozeResponseResolutionAuto               IssueSnoozeResponseResolution = "AUTO"
	IssueSnoozeResponseResolutionPerson             IssueSnoozeResponseResolution = "PERSON"
	IssueSnoozeResponseResolutionNoLongerApplicable IssueSnoozeResponseResolution = "NO_LONGER_APPLICABLE"
)

// What a person recorded when they snoozed, ignored, or resolved the issue.
type IssueSnoozeResponseTriage struct {
	At     string `json:"at" api:"required"`
	UserID string `json:"userId" api:"required"`
	// Any of "ACCEPTED_RISK", "FALSE_POSITIVE", "NOT_RELEVANT", "OTHER".
	IgnoreReason string `json:"ignoreReason" api:"nullable"`
	Note         string `json:"note" api:"nullable"`
	SnoozedUntil string `json:"snoozedUntil" api:"nullable"`
	// Any of "FIX_IN_PROGRESS", "PLANNED", "WAITING_ON_SOMEONE", "OTHER".
	SnoozeReason string `json:"snoozeReason" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		At           respjson.Field
		UserID       respjson.Field
		IgnoreReason respjson.Field
		Note         respjson.Field
		SnoozedUntil respjson.Field
		SnoozeReason respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IssueSnoozeResponseTriage) RawJSON() string { return r.JSON.raw }
func (r *IssueSnoozeResponseTriage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IssueIgnoreResponse struct {
	ID string `json:"id" api:"required"`
	// The grouped findings under this issue, such as hosts, vendors, or event names.
	AffectedMemberKeys []string `json:"affectedMemberKeys" api:"required"`
	// The product area the issue belongs to.
	//
	// Any of "CONSENT", "WEB_SCANNER", "DESTINATIONS", "SOURCES", "DATA_GOVERNANCE",
	// "ANALYTICS", "SETUP", "ACCOUNT".
	Area IssueIgnoreResponseArea `json:"area" api:"required"`
	// The check missed its expected run, so the issue may be out of date.
	CheckDelayed bool `json:"checkDelayed" api:"required"`
	// A newer check has started and not finished.
	CheckPending bool `json:"checkPending" api:"required"`
	// The issue type: the check that found it.
	Detector string `json:"detector" api:"required"`
	// Counts, flags, and categories the check recorded. Never event payloads.
	Facts       map[string]IssueIgnoreResponseFactUnion `json:"facts" api:"required"`
	FirstSeenAt string                                  `json:"firstSeenAt" api:"required"`
	// Why the issue matters.
	Impact string `json:"impact" api:"required"`
	// When the issue last opened, changed severity, or gained affected members.
	LastMaterialChangeAt string `json:"lastMaterialChangeAt" api:"required"`
	// Starts at 1 and goes up each time the problem returns after a verified fix.
	Occurrence int64 `json:"occurrence" api:"required"`
	// Any of "CRITICAL", "HIGH", "MEDIUM", "LOW", "INFO".
	Severity IssueIgnoreResponseSeverity `json:"severity" api:"required"`
	// Any of "OPEN", "SNOOZED", "RESOLVED", "IGNORED".
	State IssueIgnoreResponseState `json:"state" api:"required"`
	// The id of the checked item.
	SubjectID string `json:"subjectId" api:"required"`
	// What was checked, such as a web scanner or a destination.
	SubjectKind   string `json:"subjectKind" api:"required"`
	Title         string `json:"title" api:"required"`
	LastCheckedAt string `json:"lastCheckedAt" api:"nullable"`
	// How a resolved issue was resolved: `AUTO` when a later check proved the problem
	// gone, `PERSON` when someone marked it fixed, `NO_LONGER_APPLICABLE` when the
	// checked item was disabled or deleted.
	//
	// Any of "AUTO", "PERSON", "NO_LONGER_APPLICABLE".
	Resolution IssueIgnoreResponseResolution `json:"resolution" api:"nullable"`
	// What a person recorded when they snoozed, ignored, or resolved the issue.
	Triage IssueIgnoreResponseTriage `json:"triage" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                   respjson.Field
		AffectedMemberKeys   respjson.Field
		Area                 respjson.Field
		CheckDelayed         respjson.Field
		CheckPending         respjson.Field
		Detector             respjson.Field
		Facts                respjson.Field
		FirstSeenAt          respjson.Field
		Impact               respjson.Field
		LastMaterialChangeAt respjson.Field
		Occurrence           respjson.Field
		Severity             respjson.Field
		State                respjson.Field
		SubjectID            respjson.Field
		SubjectKind          respjson.Field
		Title                respjson.Field
		LastCheckedAt        respjson.Field
		Resolution           respjson.Field
		Triage               respjson.Field
		ExtraFields          map[string]respjson.Field
		raw                  string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IssueIgnoreResponse) RawJSON() string { return r.JSON.raw }
func (r *IssueIgnoreResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The product area the issue belongs to.
type IssueIgnoreResponseArea string

const (
	IssueIgnoreResponseAreaConsent        IssueIgnoreResponseArea = "CONSENT"
	IssueIgnoreResponseAreaWebScanner     IssueIgnoreResponseArea = "WEB_SCANNER"
	IssueIgnoreResponseAreaDestinations   IssueIgnoreResponseArea = "DESTINATIONS"
	IssueIgnoreResponseAreaSources        IssueIgnoreResponseArea = "SOURCES"
	IssueIgnoreResponseAreaDataGovernance IssueIgnoreResponseArea = "DATA_GOVERNANCE"
	IssueIgnoreResponseAreaAnalytics      IssueIgnoreResponseArea = "ANALYTICS"
	IssueIgnoreResponseAreaSetup          IssueIgnoreResponseArea = "SETUP"
	IssueIgnoreResponseAreaAccount        IssueIgnoreResponseArea = "ACCOUNT"
)

// IssueIgnoreResponseFactUnion contains all possible properties and values from
// [string], [float64], [bool], [[]any], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfIssueIgnoreResponseFactMapItem]
type IssueIgnoreResponseFactUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfIssueIgnoreResponseFactMapItem any `json:",inline"`
	JSON                             struct {
		OfString                         respjson.Field
		OfFloat                          respjson.Field
		OfBool                           respjson.Field
		OfAnyArray                       respjson.Field
		OfIssueIgnoreResponseFactMapItem respjson.Field
		raw                              string
	} `json:"-"`
}

func (u IssueIgnoreResponseFactUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u IssueIgnoreResponseFactUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u IssueIgnoreResponseFactUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u IssueIgnoreResponseFactUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u IssueIgnoreResponseFactUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u IssueIgnoreResponseFactUnion) RawJSON() string { return u.JSON.raw }

func (r *IssueIgnoreResponseFactUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IssueIgnoreResponseSeverity string

const (
	IssueIgnoreResponseSeverityCritical IssueIgnoreResponseSeverity = "CRITICAL"
	IssueIgnoreResponseSeverityHigh     IssueIgnoreResponseSeverity = "HIGH"
	IssueIgnoreResponseSeverityMedium   IssueIgnoreResponseSeverity = "MEDIUM"
	IssueIgnoreResponseSeverityLow      IssueIgnoreResponseSeverity = "LOW"
	IssueIgnoreResponseSeverityInfo     IssueIgnoreResponseSeverity = "INFO"
)

type IssueIgnoreResponseState string

const (
	IssueIgnoreResponseStateOpen     IssueIgnoreResponseState = "OPEN"
	IssueIgnoreResponseStateSnoozed  IssueIgnoreResponseState = "SNOOZED"
	IssueIgnoreResponseStateResolved IssueIgnoreResponseState = "RESOLVED"
	IssueIgnoreResponseStateIgnored  IssueIgnoreResponseState = "IGNORED"
)

// How a resolved issue was resolved: `AUTO` when a later check proved the problem
// gone, `PERSON` when someone marked it fixed, `NO_LONGER_APPLICABLE` when the
// checked item was disabled or deleted.
type IssueIgnoreResponseResolution string

const (
	IssueIgnoreResponseResolutionAuto               IssueIgnoreResponseResolution = "AUTO"
	IssueIgnoreResponseResolutionPerson             IssueIgnoreResponseResolution = "PERSON"
	IssueIgnoreResponseResolutionNoLongerApplicable IssueIgnoreResponseResolution = "NO_LONGER_APPLICABLE"
)

// What a person recorded when they snoozed, ignored, or resolved the issue.
type IssueIgnoreResponseTriage struct {
	At     string `json:"at" api:"required"`
	UserID string `json:"userId" api:"required"`
	// Any of "ACCEPTED_RISK", "FALSE_POSITIVE", "NOT_RELEVANT", "OTHER".
	IgnoreReason string `json:"ignoreReason" api:"nullable"`
	Note         string `json:"note" api:"nullable"`
	SnoozedUntil string `json:"snoozedUntil" api:"nullable"`
	// Any of "FIX_IN_PROGRESS", "PLANNED", "WAITING_ON_SOMEONE", "OTHER".
	SnoozeReason string `json:"snoozeReason" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		At           respjson.Field
		UserID       respjson.Field
		IgnoreReason respjson.Field
		Note         respjson.Field
		SnoozedUntil respjson.Field
		SnoozeReason respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IssueIgnoreResponseTriage) RawJSON() string { return r.JSON.raw }
func (r *IssueIgnoreResponseTriage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IssueResolveResponse struct {
	ID string `json:"id" api:"required"`
	// The grouped findings under this issue, such as hosts, vendors, or event names.
	AffectedMemberKeys []string `json:"affectedMemberKeys" api:"required"`
	// The product area the issue belongs to.
	//
	// Any of "CONSENT", "WEB_SCANNER", "DESTINATIONS", "SOURCES", "DATA_GOVERNANCE",
	// "ANALYTICS", "SETUP", "ACCOUNT".
	Area IssueResolveResponseArea `json:"area" api:"required"`
	// The check missed its expected run, so the issue may be out of date.
	CheckDelayed bool `json:"checkDelayed" api:"required"`
	// A newer check has started and not finished.
	CheckPending bool `json:"checkPending" api:"required"`
	// The issue type: the check that found it.
	Detector string `json:"detector" api:"required"`
	// Counts, flags, and categories the check recorded. Never event payloads.
	Facts       map[string]IssueResolveResponseFactUnion `json:"facts" api:"required"`
	FirstSeenAt string                                   `json:"firstSeenAt" api:"required"`
	// Why the issue matters.
	Impact string `json:"impact" api:"required"`
	// When the issue last opened, changed severity, or gained affected members.
	LastMaterialChangeAt string `json:"lastMaterialChangeAt" api:"required"`
	// Starts at 1 and goes up each time the problem returns after a verified fix.
	Occurrence int64 `json:"occurrence" api:"required"`
	// Any of "CRITICAL", "HIGH", "MEDIUM", "LOW", "INFO".
	Severity IssueResolveResponseSeverity `json:"severity" api:"required"`
	// Any of "OPEN", "SNOOZED", "RESOLVED", "IGNORED".
	State IssueResolveResponseState `json:"state" api:"required"`
	// The id of the checked item.
	SubjectID string `json:"subjectId" api:"required"`
	// What was checked, such as a web scanner or a destination.
	SubjectKind   string `json:"subjectKind" api:"required"`
	Title         string `json:"title" api:"required"`
	LastCheckedAt string `json:"lastCheckedAt" api:"nullable"`
	// How a resolved issue was resolved: `AUTO` when a later check proved the problem
	// gone, `PERSON` when someone marked it fixed, `NO_LONGER_APPLICABLE` when the
	// checked item was disabled or deleted.
	//
	// Any of "AUTO", "PERSON", "NO_LONGER_APPLICABLE".
	Resolution IssueResolveResponseResolution `json:"resolution" api:"nullable"`
	// What a person recorded when they snoozed, ignored, or resolved the issue.
	Triage IssueResolveResponseTriage `json:"triage" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                   respjson.Field
		AffectedMemberKeys   respjson.Field
		Area                 respjson.Field
		CheckDelayed         respjson.Field
		CheckPending         respjson.Field
		Detector             respjson.Field
		Facts                respjson.Field
		FirstSeenAt          respjson.Field
		Impact               respjson.Field
		LastMaterialChangeAt respjson.Field
		Occurrence           respjson.Field
		Severity             respjson.Field
		State                respjson.Field
		SubjectID            respjson.Field
		SubjectKind          respjson.Field
		Title                respjson.Field
		LastCheckedAt        respjson.Field
		Resolution           respjson.Field
		Triage               respjson.Field
		ExtraFields          map[string]respjson.Field
		raw                  string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IssueResolveResponse) RawJSON() string { return r.JSON.raw }
func (r *IssueResolveResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The product area the issue belongs to.
type IssueResolveResponseArea string

const (
	IssueResolveResponseAreaConsent        IssueResolveResponseArea = "CONSENT"
	IssueResolveResponseAreaWebScanner     IssueResolveResponseArea = "WEB_SCANNER"
	IssueResolveResponseAreaDestinations   IssueResolveResponseArea = "DESTINATIONS"
	IssueResolveResponseAreaSources        IssueResolveResponseArea = "SOURCES"
	IssueResolveResponseAreaDataGovernance IssueResolveResponseArea = "DATA_GOVERNANCE"
	IssueResolveResponseAreaAnalytics      IssueResolveResponseArea = "ANALYTICS"
	IssueResolveResponseAreaSetup          IssueResolveResponseArea = "SETUP"
	IssueResolveResponseAreaAccount        IssueResolveResponseArea = "ACCOUNT"
)

// IssueResolveResponseFactUnion contains all possible properties and values from
// [string], [float64], [bool], [[]any], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfIssueResolveResponseFactMapItem]
type IssueResolveResponseFactUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfIssueResolveResponseFactMapItem any `json:",inline"`
	JSON                              struct {
		OfString                          respjson.Field
		OfFloat                           respjson.Field
		OfBool                            respjson.Field
		OfAnyArray                        respjson.Field
		OfIssueResolveResponseFactMapItem respjson.Field
		raw                               string
	} `json:"-"`
}

func (u IssueResolveResponseFactUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u IssueResolveResponseFactUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u IssueResolveResponseFactUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u IssueResolveResponseFactUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u IssueResolveResponseFactUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u IssueResolveResponseFactUnion) RawJSON() string { return u.JSON.raw }

func (r *IssueResolveResponseFactUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IssueResolveResponseSeverity string

const (
	IssueResolveResponseSeverityCritical IssueResolveResponseSeverity = "CRITICAL"
	IssueResolveResponseSeverityHigh     IssueResolveResponseSeverity = "HIGH"
	IssueResolveResponseSeverityMedium   IssueResolveResponseSeverity = "MEDIUM"
	IssueResolveResponseSeverityLow      IssueResolveResponseSeverity = "LOW"
	IssueResolveResponseSeverityInfo     IssueResolveResponseSeverity = "INFO"
)

type IssueResolveResponseState string

const (
	IssueResolveResponseStateOpen     IssueResolveResponseState = "OPEN"
	IssueResolveResponseStateSnoozed  IssueResolveResponseState = "SNOOZED"
	IssueResolveResponseStateResolved IssueResolveResponseState = "RESOLVED"
	IssueResolveResponseStateIgnored  IssueResolveResponseState = "IGNORED"
)

// How a resolved issue was resolved: `AUTO` when a later check proved the problem
// gone, `PERSON` when someone marked it fixed, `NO_LONGER_APPLICABLE` when the
// checked item was disabled or deleted.
type IssueResolveResponseResolution string

const (
	IssueResolveResponseResolutionAuto               IssueResolveResponseResolution = "AUTO"
	IssueResolveResponseResolutionPerson             IssueResolveResponseResolution = "PERSON"
	IssueResolveResponseResolutionNoLongerApplicable IssueResolveResponseResolution = "NO_LONGER_APPLICABLE"
)

// What a person recorded when they snoozed, ignored, or resolved the issue.
type IssueResolveResponseTriage struct {
	At     string `json:"at" api:"required"`
	UserID string `json:"userId" api:"required"`
	// Any of "ACCEPTED_RISK", "FALSE_POSITIVE", "NOT_RELEVANT", "OTHER".
	IgnoreReason string `json:"ignoreReason" api:"nullable"`
	Note         string `json:"note" api:"nullable"`
	SnoozedUntil string `json:"snoozedUntil" api:"nullable"`
	// Any of "FIX_IN_PROGRESS", "PLANNED", "WAITING_ON_SOMEONE", "OTHER".
	SnoozeReason string `json:"snoozeReason" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		At           respjson.Field
		UserID       respjson.Field
		IgnoreReason respjson.Field
		Note         respjson.Field
		SnoozedUntil respjson.Field
		SnoozeReason respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IssueResolveResponseTriage) RawJSON() string { return r.JSON.raw }
func (r *IssueResolveResponseTriage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IssueReopenResponse struct {
	ID string `json:"id" api:"required"`
	// The grouped findings under this issue, such as hosts, vendors, or event names.
	AffectedMemberKeys []string `json:"affectedMemberKeys" api:"required"`
	// The product area the issue belongs to.
	//
	// Any of "CONSENT", "WEB_SCANNER", "DESTINATIONS", "SOURCES", "DATA_GOVERNANCE",
	// "ANALYTICS", "SETUP", "ACCOUNT".
	Area IssueReopenResponseArea `json:"area" api:"required"`
	// The check missed its expected run, so the issue may be out of date.
	CheckDelayed bool `json:"checkDelayed" api:"required"`
	// A newer check has started and not finished.
	CheckPending bool `json:"checkPending" api:"required"`
	// The issue type: the check that found it.
	Detector string `json:"detector" api:"required"`
	// Counts, flags, and categories the check recorded. Never event payloads.
	Facts       map[string]IssueReopenResponseFactUnion `json:"facts" api:"required"`
	FirstSeenAt string                                  `json:"firstSeenAt" api:"required"`
	// Why the issue matters.
	Impact string `json:"impact" api:"required"`
	// When the issue last opened, changed severity, or gained affected members.
	LastMaterialChangeAt string `json:"lastMaterialChangeAt" api:"required"`
	// Starts at 1 and goes up each time the problem returns after a verified fix.
	Occurrence int64 `json:"occurrence" api:"required"`
	// Any of "CRITICAL", "HIGH", "MEDIUM", "LOW", "INFO".
	Severity IssueReopenResponseSeverity `json:"severity" api:"required"`
	// Any of "OPEN", "SNOOZED", "RESOLVED", "IGNORED".
	State IssueReopenResponseState `json:"state" api:"required"`
	// The id of the checked item.
	SubjectID string `json:"subjectId" api:"required"`
	// What was checked, such as a web scanner or a destination.
	SubjectKind   string `json:"subjectKind" api:"required"`
	Title         string `json:"title" api:"required"`
	LastCheckedAt string `json:"lastCheckedAt" api:"nullable"`
	// How a resolved issue was resolved: `AUTO` when a later check proved the problem
	// gone, `PERSON` when someone marked it fixed, `NO_LONGER_APPLICABLE` when the
	// checked item was disabled or deleted.
	//
	// Any of "AUTO", "PERSON", "NO_LONGER_APPLICABLE".
	Resolution IssueReopenResponseResolution `json:"resolution" api:"nullable"`
	// What a person recorded when they snoozed, ignored, or resolved the issue.
	Triage IssueReopenResponseTriage `json:"triage" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                   respjson.Field
		AffectedMemberKeys   respjson.Field
		Area                 respjson.Field
		CheckDelayed         respjson.Field
		CheckPending         respjson.Field
		Detector             respjson.Field
		Facts                respjson.Field
		FirstSeenAt          respjson.Field
		Impact               respjson.Field
		LastMaterialChangeAt respjson.Field
		Occurrence           respjson.Field
		Severity             respjson.Field
		State                respjson.Field
		SubjectID            respjson.Field
		SubjectKind          respjson.Field
		Title                respjson.Field
		LastCheckedAt        respjson.Field
		Resolution           respjson.Field
		Triage               respjson.Field
		ExtraFields          map[string]respjson.Field
		raw                  string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IssueReopenResponse) RawJSON() string { return r.JSON.raw }
func (r *IssueReopenResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The product area the issue belongs to.
type IssueReopenResponseArea string

const (
	IssueReopenResponseAreaConsent        IssueReopenResponseArea = "CONSENT"
	IssueReopenResponseAreaWebScanner     IssueReopenResponseArea = "WEB_SCANNER"
	IssueReopenResponseAreaDestinations   IssueReopenResponseArea = "DESTINATIONS"
	IssueReopenResponseAreaSources        IssueReopenResponseArea = "SOURCES"
	IssueReopenResponseAreaDataGovernance IssueReopenResponseArea = "DATA_GOVERNANCE"
	IssueReopenResponseAreaAnalytics      IssueReopenResponseArea = "ANALYTICS"
	IssueReopenResponseAreaSetup          IssueReopenResponseArea = "SETUP"
	IssueReopenResponseAreaAccount        IssueReopenResponseArea = "ACCOUNT"
)

// IssueReopenResponseFactUnion contains all possible properties and values from
// [string], [float64], [bool], [[]any], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfIssueReopenResponseFactMapItem]
type IssueReopenResponseFactUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfIssueReopenResponseFactMapItem any `json:",inline"`
	JSON                             struct {
		OfString                         respjson.Field
		OfFloat                          respjson.Field
		OfBool                           respjson.Field
		OfAnyArray                       respjson.Field
		OfIssueReopenResponseFactMapItem respjson.Field
		raw                              string
	} `json:"-"`
}

func (u IssueReopenResponseFactUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u IssueReopenResponseFactUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u IssueReopenResponseFactUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u IssueReopenResponseFactUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u IssueReopenResponseFactUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u IssueReopenResponseFactUnion) RawJSON() string { return u.JSON.raw }

func (r *IssueReopenResponseFactUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IssueReopenResponseSeverity string

const (
	IssueReopenResponseSeverityCritical IssueReopenResponseSeverity = "CRITICAL"
	IssueReopenResponseSeverityHigh     IssueReopenResponseSeverity = "HIGH"
	IssueReopenResponseSeverityMedium   IssueReopenResponseSeverity = "MEDIUM"
	IssueReopenResponseSeverityLow      IssueReopenResponseSeverity = "LOW"
	IssueReopenResponseSeverityInfo     IssueReopenResponseSeverity = "INFO"
)

type IssueReopenResponseState string

const (
	IssueReopenResponseStateOpen     IssueReopenResponseState = "OPEN"
	IssueReopenResponseStateSnoozed  IssueReopenResponseState = "SNOOZED"
	IssueReopenResponseStateResolved IssueReopenResponseState = "RESOLVED"
	IssueReopenResponseStateIgnored  IssueReopenResponseState = "IGNORED"
)

// How a resolved issue was resolved: `AUTO` when a later check proved the problem
// gone, `PERSON` when someone marked it fixed, `NO_LONGER_APPLICABLE` when the
// checked item was disabled or deleted.
type IssueReopenResponseResolution string

const (
	IssueReopenResponseResolutionAuto               IssueReopenResponseResolution = "AUTO"
	IssueReopenResponseResolutionPerson             IssueReopenResponseResolution = "PERSON"
	IssueReopenResponseResolutionNoLongerApplicable IssueReopenResponseResolution = "NO_LONGER_APPLICABLE"
)

// What a person recorded when they snoozed, ignored, or resolved the issue.
type IssueReopenResponseTriage struct {
	At     string `json:"at" api:"required"`
	UserID string `json:"userId" api:"required"`
	// Any of "ACCEPTED_RISK", "FALSE_POSITIVE", "NOT_RELEVANT", "OTHER".
	IgnoreReason string `json:"ignoreReason" api:"nullable"`
	Note         string `json:"note" api:"nullable"`
	SnoozedUntil string `json:"snoozedUntil" api:"nullable"`
	// Any of "FIX_IN_PROGRESS", "PLANNED", "WAITING_ON_SOMEONE", "OTHER".
	SnoozeReason string `json:"snoozeReason" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		At           respjson.Field
		UserID       respjson.Field
		IgnoreReason respjson.Field
		Note         respjson.Field
		SnoozedUntil respjson.Field
		SnoozeReason respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IssueReopenResponseTriage) RawJSON() string { return r.JSON.raw }
func (r *IssueReopenResponseTriage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IssueAddVendorToCmpResponse struct {
	ID string `json:"id" api:"required"`
	// The grouped findings under this issue, such as hosts, vendors, or event names.
	AffectedMemberKeys []string `json:"affectedMemberKeys" api:"required"`
	// The product area the issue belongs to.
	//
	// Any of "CONSENT", "WEB_SCANNER", "DESTINATIONS", "SOURCES", "DATA_GOVERNANCE",
	// "ANALYTICS", "SETUP", "ACCOUNT".
	Area IssueAddVendorToCmpResponseArea `json:"area" api:"required"`
	// The check missed its expected run, so the issue may be out of date.
	CheckDelayed bool `json:"checkDelayed" api:"required"`
	// A newer check has started and not finished.
	CheckPending bool `json:"checkPending" api:"required"`
	// The issue type: the check that found it.
	Detector string `json:"detector" api:"required"`
	// Counts, flags, and categories the check recorded. Never event payloads.
	Facts       map[string]IssueAddVendorToCmpResponseFactUnion `json:"facts" api:"required"`
	FirstSeenAt string                                          `json:"firstSeenAt" api:"required"`
	// Why the issue matters.
	Impact string `json:"impact" api:"required"`
	// When the issue last opened, changed severity, or gained affected members.
	LastMaterialChangeAt string `json:"lastMaterialChangeAt" api:"required"`
	// Starts at 1 and goes up each time the problem returns after a verified fix.
	Occurrence int64 `json:"occurrence" api:"required"`
	// Any of "CRITICAL", "HIGH", "MEDIUM", "LOW", "INFO".
	Severity IssueAddVendorToCmpResponseSeverity `json:"severity" api:"required"`
	// Any of "OPEN", "SNOOZED", "RESOLVED", "IGNORED".
	State IssueAddVendorToCmpResponseState `json:"state" api:"required"`
	// The id of the checked item.
	SubjectID string `json:"subjectId" api:"required"`
	// What was checked, such as a web scanner or a destination.
	SubjectKind   string `json:"subjectKind" api:"required"`
	Title         string `json:"title" api:"required"`
	LastCheckedAt string `json:"lastCheckedAt" api:"nullable"`
	// How a resolved issue was resolved: `AUTO` when a later check proved the problem
	// gone, `PERSON` when someone marked it fixed, `NO_LONGER_APPLICABLE` when the
	// checked item was disabled or deleted.
	//
	// Any of "AUTO", "PERSON", "NO_LONGER_APPLICABLE".
	Resolution IssueAddVendorToCmpResponseResolution `json:"resolution" api:"nullable"`
	// What a person recorded when they snoozed, ignored, or resolved the issue.
	Triage IssueAddVendorToCmpResponseTriage `json:"triage" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                   respjson.Field
		AffectedMemberKeys   respjson.Field
		Area                 respjson.Field
		CheckDelayed         respjson.Field
		CheckPending         respjson.Field
		Detector             respjson.Field
		Facts                respjson.Field
		FirstSeenAt          respjson.Field
		Impact               respjson.Field
		LastMaterialChangeAt respjson.Field
		Occurrence           respjson.Field
		Severity             respjson.Field
		State                respjson.Field
		SubjectID            respjson.Field
		SubjectKind          respjson.Field
		Title                respjson.Field
		LastCheckedAt        respjson.Field
		Resolution           respjson.Field
		Triage               respjson.Field
		ExtraFields          map[string]respjson.Field
		raw                  string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IssueAddVendorToCmpResponse) RawJSON() string { return r.JSON.raw }
func (r *IssueAddVendorToCmpResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The product area the issue belongs to.
type IssueAddVendorToCmpResponseArea string

const (
	IssueAddVendorToCmpResponseAreaConsent        IssueAddVendorToCmpResponseArea = "CONSENT"
	IssueAddVendorToCmpResponseAreaWebScanner     IssueAddVendorToCmpResponseArea = "WEB_SCANNER"
	IssueAddVendorToCmpResponseAreaDestinations   IssueAddVendorToCmpResponseArea = "DESTINATIONS"
	IssueAddVendorToCmpResponseAreaSources        IssueAddVendorToCmpResponseArea = "SOURCES"
	IssueAddVendorToCmpResponseAreaDataGovernance IssueAddVendorToCmpResponseArea = "DATA_GOVERNANCE"
	IssueAddVendorToCmpResponseAreaAnalytics      IssueAddVendorToCmpResponseArea = "ANALYTICS"
	IssueAddVendorToCmpResponseAreaSetup          IssueAddVendorToCmpResponseArea = "SETUP"
	IssueAddVendorToCmpResponseAreaAccount        IssueAddVendorToCmpResponseArea = "ACCOUNT"
)

// IssueAddVendorToCmpResponseFactUnion contains all possible properties and values
// from [string], [float64], [bool], [[]any], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfIssueAddVendorToCmpResponseFactMapItem]
type IssueAddVendorToCmpResponseFactUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfIssueAddVendorToCmpResponseFactMapItem any `json:",inline"`
	JSON                                     struct {
		OfString                                 respjson.Field
		OfFloat                                  respjson.Field
		OfBool                                   respjson.Field
		OfAnyArray                               respjson.Field
		OfIssueAddVendorToCmpResponseFactMapItem respjson.Field
		raw                                      string
	} `json:"-"`
}

func (u IssueAddVendorToCmpResponseFactUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u IssueAddVendorToCmpResponseFactUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u IssueAddVendorToCmpResponseFactUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u IssueAddVendorToCmpResponseFactUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u IssueAddVendorToCmpResponseFactUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u IssueAddVendorToCmpResponseFactUnion) RawJSON() string { return u.JSON.raw }

func (r *IssueAddVendorToCmpResponseFactUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IssueAddVendorToCmpResponseSeverity string

const (
	IssueAddVendorToCmpResponseSeverityCritical IssueAddVendorToCmpResponseSeverity = "CRITICAL"
	IssueAddVendorToCmpResponseSeverityHigh     IssueAddVendorToCmpResponseSeverity = "HIGH"
	IssueAddVendorToCmpResponseSeverityMedium   IssueAddVendorToCmpResponseSeverity = "MEDIUM"
	IssueAddVendorToCmpResponseSeverityLow      IssueAddVendorToCmpResponseSeverity = "LOW"
	IssueAddVendorToCmpResponseSeverityInfo     IssueAddVendorToCmpResponseSeverity = "INFO"
)

type IssueAddVendorToCmpResponseState string

const (
	IssueAddVendorToCmpResponseStateOpen     IssueAddVendorToCmpResponseState = "OPEN"
	IssueAddVendorToCmpResponseStateSnoozed  IssueAddVendorToCmpResponseState = "SNOOZED"
	IssueAddVendorToCmpResponseStateResolved IssueAddVendorToCmpResponseState = "RESOLVED"
	IssueAddVendorToCmpResponseStateIgnored  IssueAddVendorToCmpResponseState = "IGNORED"
)

// How a resolved issue was resolved: `AUTO` when a later check proved the problem
// gone, `PERSON` when someone marked it fixed, `NO_LONGER_APPLICABLE` when the
// checked item was disabled or deleted.
type IssueAddVendorToCmpResponseResolution string

const (
	IssueAddVendorToCmpResponseResolutionAuto               IssueAddVendorToCmpResponseResolution = "AUTO"
	IssueAddVendorToCmpResponseResolutionPerson             IssueAddVendorToCmpResponseResolution = "PERSON"
	IssueAddVendorToCmpResponseResolutionNoLongerApplicable IssueAddVendorToCmpResponseResolution = "NO_LONGER_APPLICABLE"
)

// What a person recorded when they snoozed, ignored, or resolved the issue.
type IssueAddVendorToCmpResponseTriage struct {
	At     string `json:"at" api:"required"`
	UserID string `json:"userId" api:"required"`
	// Any of "ACCEPTED_RISK", "FALSE_POSITIVE", "NOT_RELEVANT", "OTHER".
	IgnoreReason string `json:"ignoreReason" api:"nullable"`
	Note         string `json:"note" api:"nullable"`
	SnoozedUntil string `json:"snoozedUntil" api:"nullable"`
	// Any of "FIX_IN_PROGRESS", "PLANNED", "WAITING_ON_SOMEONE", "OTHER".
	SnoozeReason string `json:"snoozeReason" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		At           respjson.Field
		UserID       respjson.Field
		IgnoreReason respjson.Field
		Note         respjson.Field
		SnoozedUntil respjson.Field
		SnoozeReason respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IssueAddVendorToCmpResponseTriage) RawJSON() string { return r.JSON.raw }
func (r *IssueAddVendorToCmpResponseTriage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IssueListParams struct {
	// Which queue to list. `OPEN` is the work to do; a snooze that has ended reopens
	// before the list is read.
	//
	// Any of "OPEN", "SNOOZED", "RESOLVED", "IGNORED".
	State IssueListParamsState `query:"state,omitzero" api:"required" json:"-"`
	// Opaque pagination cursor from pagination.nextCursor in the previous response.
	// Malformed cursors return 400 Bad Request.
	Cursor param.Opt[string] `query:"cursor,omitzero" json:"-"`
	// Maximum number of issues to return. Defaults to 25. Must be at least 1; values
	// above 25 are clamped to 25.
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// Only issues in this product area.
	//
	// Any of "CONSENT", "WEB_SCANNER", "DESTINATIONS", "SOURCES", "DATA_GOVERNANCE",
	// "ANALYTICS", "SETUP", "ACCOUNT".
	Area IssueListParamsArea `query:"area,omitzero" json:"-"`
	// Only issues of this severity.
	//
	// Any of "CRITICAL", "HIGH", "MEDIUM", "LOW", "INFO".
	Severity IssueListParamsSeverity `query:"severity,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [IssueListParams]'s query parameters as `url.Values`.
func (r IssueListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Which queue to list. `OPEN` is the work to do; a snooze that has ended reopens
// before the list is read.
type IssueListParamsState string

const (
	IssueListParamsStateOpen     IssueListParamsState = "OPEN"
	IssueListParamsStateSnoozed  IssueListParamsState = "SNOOZED"
	IssueListParamsStateResolved IssueListParamsState = "RESOLVED"
	IssueListParamsStateIgnored  IssueListParamsState = "IGNORED"
)

// Only issues in this product area.
type IssueListParamsArea string

const (
	IssueListParamsAreaConsent        IssueListParamsArea = "CONSENT"
	IssueListParamsAreaWebScanner     IssueListParamsArea = "WEB_SCANNER"
	IssueListParamsAreaDestinations   IssueListParamsArea = "DESTINATIONS"
	IssueListParamsAreaSources        IssueListParamsArea = "SOURCES"
	IssueListParamsAreaDataGovernance IssueListParamsArea = "DATA_GOVERNANCE"
	IssueListParamsAreaAnalytics      IssueListParamsArea = "ANALYTICS"
	IssueListParamsAreaSetup          IssueListParamsArea = "SETUP"
	IssueListParamsAreaAccount        IssueListParamsArea = "ACCOUNT"
)

// Only issues of this severity.
type IssueListParamsSeverity string

const (
	IssueListParamsSeverityCritical IssueListParamsSeverity = "CRITICAL"
	IssueListParamsSeverityHigh     IssueListParamsSeverity = "HIGH"
	IssueListParamsSeverityMedium   IssueListParamsSeverity = "MEDIUM"
	IssueListParamsSeverityLow      IssueListParamsSeverity = "LOW"
	IssueListParamsSeverityInfo     IssueListParamsSeverity = "INFO"
)

type IssueHistoryParams struct {
	// Opaque pagination cursor from pagination.nextCursor in the previous response.
	Cursor param.Opt[string] `query:"cursor,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [IssueHistoryParams]'s query parameters as `url.Values`.
func (r IssueHistoryParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type IssueSnoozeParams struct {
	// Any of "FIX_IN_PROGRESS", "PLANNED", "WAITING_ON_SOMEONE", "OTHER".
	Reason IssueSnoozeParamsReason `json:"reason,omitzero" api:"required"`
	// ISO 8601 time when the issue reopens, up to 180 days ahead. A check that finds
	// new affected members or a worse severity reopens it sooner.
	Until time.Time `json:"until" api:"required" format:"date-time"`
	// Optional note shown in the issue history, up to 280 characters.
	Note param.Opt[string] `json:"note,omitzero"`
	paramObj
}

func (r IssueSnoozeParams) MarshalJSON() (data []byte, err error) {
	type shadow IssueSnoozeParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *IssueSnoozeParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IssueSnoozeParamsReason string

const (
	IssueSnoozeParamsReasonFixInProgress    IssueSnoozeParamsReason = "FIX_IN_PROGRESS"
	IssueSnoozeParamsReasonPlanned          IssueSnoozeParamsReason = "PLANNED"
	IssueSnoozeParamsReasonWaitingOnSomeone IssueSnoozeParamsReason = "WAITING_ON_SOMEONE"
	IssueSnoozeParamsReasonOther            IssueSnoozeParamsReason = "OTHER"
)

type IssueIgnoreParams struct {
	// Any of "ACCEPTED_RISK", "FALSE_POSITIVE", "NOT_RELEVANT", "OTHER".
	Reason IssueIgnoreParamsReason `json:"reason,omitzero" api:"required"`
	// Optional note shown in the issue history, up to 280 characters.
	Note param.Opt[string] `json:"note,omitzero"`
	paramObj
}

func (r IssueIgnoreParams) MarshalJSON() (data []byte, err error) {
	type shadow IssueIgnoreParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *IssueIgnoreParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IssueIgnoreParamsReason string

const (
	IssueIgnoreParamsReasonAcceptedRisk  IssueIgnoreParamsReason = "ACCEPTED_RISK"
	IssueIgnoreParamsReasonFalsePositive IssueIgnoreParamsReason = "FALSE_POSITIVE"
	IssueIgnoreParamsReasonNotRelevant   IssueIgnoreParamsReason = "NOT_RELEVANT"
	IssueIgnoreParamsReasonOther         IssueIgnoreParamsReason = "OTHER"
)

type IssueResolveParams struct {
	// Optional note shown in the issue history, up to 280 characters.
	Note param.Opt[string] `json:"note,omitzero"`
	paramObj
}

func (r IssueResolveParams) MarshalJSON() (data []byte, err error) {
	type shadow IssueResolveParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *IssueResolveParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IssueAddVendorToCmpParams struct {
	// The `value` of one of the banner's consent categories. The banner is the consent
	// settings whose id is the issue's `subjectId`.
	Category string `json:"category" api:"required"`
	// The vendor to add, exactly as it appears in the issue's `affectedMemberKeys`.
	Vendor string `json:"vendor" api:"required"`
	paramObj
}

func (r IssueAddVendorToCmpParams) MarshalJSON() (data []byte, err error) {
	type shadow IssueAddVendorToCmpParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *IssueAddVendorToCmpParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
