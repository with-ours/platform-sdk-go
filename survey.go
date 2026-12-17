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

// SurveyService contains methods and other services that help with interacting
// with the ours-privacy-platform API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewSurveyService] method instead.
type SurveyService struct {
	Options []option.RequestOption
}

// NewSurveyService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewSurveyService(opts ...option.RequestOption) (r SurveyService) {
	r = SurveyService{}
	r.Options = opts
	return
}

// List surveys, most recently updated first, with cursor pagination and optional
// `search` (name) and `status` filters. Entries omit the questions and display
// options; fetch a survey by id for them. A survey changed while you page moves to
// the front, so it can be skipped; to change every survey, collect the ids first.
// Requires API-key scope or current OAuth user permission: survey:list
func (r *SurveyService) List(ctx context.Context, query SurveyListParams, opts ...option.RequestOption) (res *pagination.Cursor[SurveyListResponse], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "rest/v1/surveys"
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

// List surveys, most recently updated first, with cursor pagination and optional
// `search` (name) and `status` filters. Entries omit the questions and display
// options; fetch a survey by id for them. A survey changed while you page moves to
// the front, so it can be skipped; to change every survey, collect the ids first.
// Requires API-key scope or current OAuth user permission: survey:list
func (r *SurveyService) ListAutoPaging(ctx context.Context, query SurveyListParams, opts ...option.RequestOption) *pagination.CursorAutoPager[SurveyListResponse] {
	return pagination.NewCursorAutoPager(r.List(ctx, query, opts...))
}

// Create a draft survey, blank or from a template (`templateId`). To build a
// survey from your own full definition, create it and then send the complete
// `definition`, plus any `presentation` or `settings` changes, with
// `PATCH /rest/v1/surveys/{id}`. A new survey is a draft until
// `POST /rest/v1/surveys/{id}/publish`. The response includes `shortId` for the
// install snippets. Requires API-key scope or current OAuth user permission:
// survey:create
func (r *SurveyService) New(ctx context.Context, body SurveyNewParams, opts ...option.RequestOption) (res *SurveyNewResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "rest/v1/surveys"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Fetch a survey with its questions, display options, settings, status, and
// `shortId` for the install snippets. Returns 404 when no survey matches the id.
// Requires API-key scope or current OAuth user permission: survey:find
func (r *SurveyService) Get(ctx context.Context, id string, opts ...option.RequestOption) (res *SurveyGetResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/surveys/%s", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Edit a survey. `definition` replaces the whole definition; `presentation` and
// `settings` are JSON merge patches, so send only the keys to change and `null`
// resets a key to its default. Each is validated before saving, and errors name
// the failing path. None of them can be cleared with a top-level `null`. Edits to
// a live survey reach your sites with the next version publish. Requires API-key
// scope or current OAuth user permission: survey:update
func (r *SurveyService) Update(ctx context.Context, id string, body SurveyUpdateParams, opts ...option.RequestOption) (res *SurveyUpdateResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/surveys/%s", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, body, &res, opts...)
	return res, err
}

// Delete a survey. A live survey stops loading on your sites without a version
// publish. Its results are no longer available through the survey endpoints;
// responses already recorded stay in your events. Requires API-key scope or
// current OAuth user permission: survey:delete
func (r *SurveyService) Delete(ctx context.Context, id string, opts ...option.RequestOption) (res *SurveyDeleteResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/surveys/%s", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &res, opts...)
	return res, err
}

// Copy a survey as a new draft with a new id and `shortId`, named with a ` (Copy)`
// suffix. The copy keeps the questions, display options, and settings. Requires
// API-key scope or current OAuth user permission: survey:create, survey:find
func (r *SurveyService) Duplicate(ctx context.Context, id string, opts ...option.RequestOption) (res *SurveyDuplicateResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/surveys/%s/duplicate", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

// Set a draft or closed survey live. Your sites show it once a new version is
// published; by default this call publishes one right away (`publishAfter: true`),
// carrying only this survey and its web source. The request body is optional.
// Install it with the `shortId`, for example
// `<div data-ours-survey-inline="SHORT_ID"></div>` plus the survey script.
// Requires API-key scope or current OAuth user permission: survey:publish
func (r *SurveyService) Publish(ctx context.Context, id string, body SurveyPublishParams, opts ...option.RequestOption) (res *SurveyPublishResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/surveys/%s/publish", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Close a live survey so it stops showing on your sites and accepting responses
// once a new version is published; by default this call publishes one right away
// (`publishAfter: true`). Publish it again to reopen it. The request body is
// optional. Requires API-key scope or current OAuth user permission:
// survey:publish
func (r *SurveyService) Close(ctx context.Context, id string, body SurveyCloseParams, opts ...option.RequestOption) (res *SurveyCloseResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/surveys/%s/close", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Aggregate results for a survey over a date window: times shown, started,
// completed, and dismissed, response and completion rates, median time to
// complete, and NPS when the survey has an NPS question. Also returns the same
// metrics for the preceding window of equal length. Contains no individual
// answers. Requires API-key scope or current OAuth user permission:
// report:survey-results
func (r *SurveyService) Summary(ctx context.Context, id string, query SurveySummaryParams, opts ...option.RequestOption) (res *SurveySummaryResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/surveys/%s/summary", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Per-question aggregate results for a date window: answer counts and percentages
// for choice, scale, yes/no, and consent questions, averages for number and rating
// questions, and NPS or CSAT scores. Free-text answers are counted, not returned.
// Requires API-key scope or current OAuth user permission: report:survey-results
func (r *SurveyService) Results(ctx context.Context, id string, query SurveyResultsParams, opts ...option.RequestOption) (res *SurveyResultsResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/surveys/%s/results", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

type SurveyListResponse struct {
	ID        string `json:"id" api:"required"`
	AccountID string `json:"accountId" api:"required"`
	// The survey launcher script for the install snippets, for example
	// `<script src="EMBED_SCRIPT_URL" data-ours-survey="SHORT_ID" async></script>`.
	EmbedScriptURL string `json:"embedScriptUrl" api:"required"`
	// Full-page survey link to send by email or text. Add `?your_hidden_field=value`
	// to pass hidden fields.
	HostedURL string `json:"hostedUrl" api:"required"`
	Name      string `json:"name" api:"required"`
	// Short id used by the install snippets and the survey link, for example
	// `<div data-ours-survey-inline="SHORT_ID"></div>` or
	// `data-ours-survey="SHORT_ID"` on the survey script.
	ShortID string `json:"shortId" api:"required"`
	// `draft` has never gone live; `live` is shown on your sites once the latest
	// version is published; `closed` is no longer shown and accepts no new responses.
	//
	// Any of "draft", "live", "closed".
	Status SurveyListResponseStatus `json:"status" api:"required"`
	// When the survey was last closed.
	ClosedAt        string `json:"closedAt" api:"nullable"`
	CreatedAt       string `json:"createdAt" api:"nullable"`
	CreatedByUserID string `json:"createdByUserId" api:"nullable"`
	// When the survey last went live.
	PublishedAt string `json:"publishedAt" api:"nullable"`
	// Template the survey started from, if any.
	TemplateID      string `json:"templateId" api:"nullable"`
	UpdatedAt       string `json:"updatedAt" api:"nullable"`
	UpdatedByUserID string `json:"updatedByUserId" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID              respjson.Field
		AccountID       respjson.Field
		EmbedScriptURL  respjson.Field
		HostedURL       respjson.Field
		Name            respjson.Field
		ShortID         respjson.Field
		Status          respjson.Field
		ClosedAt        respjson.Field
		CreatedAt       respjson.Field
		CreatedByUserID respjson.Field
		PublishedAt     respjson.Field
		TemplateID      respjson.Field
		UpdatedAt       respjson.Field
		UpdatedByUserID respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SurveyListResponse) RawJSON() string { return r.JSON.raw }
func (r *SurveyListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// `draft` has never gone live; `live` is shown on your sites once the latest
// version is published; `closed` is no longer shown and accepts no new responses.
type SurveyListResponseStatus string

const (
	SurveyListResponseStatusDraft  SurveyListResponseStatus = "draft"
	SurveyListResponseStatusLive   SurveyListResponseStatus = "live"
	SurveyListResponseStatusClosed SurveyListResponseStatus = "closed"
)

type SurveyNewResponse struct {
	ID        string `json:"id" api:"required"`
	AccountID string `json:"accountId" api:"required"`
	// Questions, logic, and endings: `schemaVersion: 1`, `title`, `pages` (each with
	// an `id` and 1-50 `elements`), at least one entry in `endings`, plus optional
	// `hiddenFields`, `variables`, `logic`, `settings`, and `theme`. Element `type` is
	// one of short_text, long_text, email, phone, number, single_choice,
	// multiple_choice, dropdown, rating, nps, csat, yes_no, date, consent, or
	// statement. single_choice, multiple_choice, and dropdown need
	// `choices: [{ "id": "…", "label": { "default": "…" } }]`; the
	// `patient-experience` template has examples. Visitor-facing text is an object
	// such as `{ "default": "How likely are you to recommend us?" }`. Read a survey
	// created from a template for a complete example.
	Definition map[string]any `json:"definition" api:"required"`
	// The survey launcher script for the install snippets, for example
	// `<script src="EMBED_SCRIPT_URL" data-ours-survey="SHORT_ID" async></script>`.
	EmbedScriptURL string `json:"embedScriptUrl" api:"required"`
	// Full-page survey link to send by email or text. Add `?your_hidden_field=value`
	// to pass hidden fields.
	HostedURL string `json:"hostedUrl" api:"required"`
	Name      string `json:"name" api:"required"`
	// How and where the survey appears: `mode` (popover, modal, widget, inline, or
	// hosted), `trigger` (`type` pageLoad, delay, scroll, exitIntent, click, or
	// manual, with `delaySeconds`, `scrollPercent`, or `selector`), `targeting`
	// (`urlRules` of `{ op, value }`, `urlMatch`, `devices`, `sampleRate`,
	// `frequency`, `waitDaysAfterDismiss`), `launcher` (`position`, `label`,
	// `openIn`), and `width` in pixels.
	Presentation map[string]any `json:"presentation" api:"required"`
	// Response settings: `responseLimit`, `closesAt` (ISO 8601 timestamp),
	// `collectPartialResponses`, and `webSourceId`, the web source that records
	// responses on the survey link.
	Settings map[string]any `json:"settings" api:"required"`
	// Short id used by the install snippets and the survey link, for example
	// `<div data-ours-survey-inline="SHORT_ID"></div>` or
	// `data-ours-survey="SHORT_ID"` on the survey script.
	ShortID string `json:"shortId" api:"required"`
	// `draft` has never gone live; `live` is shown on your sites once the latest
	// version is published; `closed` is no longer shown and accepts no new responses.
	//
	// Any of "draft", "live", "closed".
	Status SurveyNewResponseStatus `json:"status" api:"required"`
	// When the survey was last closed.
	ClosedAt        string `json:"closedAt" api:"nullable"`
	CreatedAt       string `json:"createdAt" api:"nullable"`
	CreatedByUserID string `json:"createdByUserId" api:"nullable"`
	// When the survey last went live.
	PublishedAt string `json:"publishedAt" api:"nullable"`
	// Template the survey started from, if any.
	TemplateID      string `json:"templateId" api:"nullable"`
	UpdatedAt       string `json:"updatedAt" api:"nullable"`
	UpdatedByUserID string `json:"updatedByUserId" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID              respjson.Field
		AccountID       respjson.Field
		Definition      respjson.Field
		EmbedScriptURL  respjson.Field
		HostedURL       respjson.Field
		Name            respjson.Field
		Presentation    respjson.Field
		Settings        respjson.Field
		ShortID         respjson.Field
		Status          respjson.Field
		ClosedAt        respjson.Field
		CreatedAt       respjson.Field
		CreatedByUserID respjson.Field
		PublishedAt     respjson.Field
		TemplateID      respjson.Field
		UpdatedAt       respjson.Field
		UpdatedByUserID respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SurveyNewResponse) RawJSON() string { return r.JSON.raw }
func (r *SurveyNewResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// `draft` has never gone live; `live` is shown on your sites once the latest
// version is published; `closed` is no longer shown and accepts no new responses.
type SurveyNewResponseStatus string

const (
	SurveyNewResponseStatusDraft  SurveyNewResponseStatus = "draft"
	SurveyNewResponseStatusLive   SurveyNewResponseStatus = "live"
	SurveyNewResponseStatusClosed SurveyNewResponseStatus = "closed"
)

type SurveyGetResponse struct {
	ID        string `json:"id" api:"required"`
	AccountID string `json:"accountId" api:"required"`
	// Questions, logic, and endings: `schemaVersion: 1`, `title`, `pages` (each with
	// an `id` and 1-50 `elements`), at least one entry in `endings`, plus optional
	// `hiddenFields`, `variables`, `logic`, `settings`, and `theme`. Element `type` is
	// one of short_text, long_text, email, phone, number, single_choice,
	// multiple_choice, dropdown, rating, nps, csat, yes_no, date, consent, or
	// statement. single_choice, multiple_choice, and dropdown need
	// `choices: [{ "id": "…", "label": { "default": "…" } }]`; the
	// `patient-experience` template has examples. Visitor-facing text is an object
	// such as `{ "default": "How likely are you to recommend us?" }`. Read a survey
	// created from a template for a complete example.
	Definition map[string]any `json:"definition" api:"required"`
	// The survey launcher script for the install snippets, for example
	// `<script src="EMBED_SCRIPT_URL" data-ours-survey="SHORT_ID" async></script>`.
	EmbedScriptURL string `json:"embedScriptUrl" api:"required"`
	// Full-page survey link to send by email or text. Add `?your_hidden_field=value`
	// to pass hidden fields.
	HostedURL string `json:"hostedUrl" api:"required"`
	Name      string `json:"name" api:"required"`
	// How and where the survey appears: `mode` (popover, modal, widget, inline, or
	// hosted), `trigger` (`type` pageLoad, delay, scroll, exitIntent, click, or
	// manual, with `delaySeconds`, `scrollPercent`, or `selector`), `targeting`
	// (`urlRules` of `{ op, value }`, `urlMatch`, `devices`, `sampleRate`,
	// `frequency`, `waitDaysAfterDismiss`), `launcher` (`position`, `label`,
	// `openIn`), and `width` in pixels.
	Presentation map[string]any `json:"presentation" api:"required"`
	// Response settings: `responseLimit`, `closesAt` (ISO 8601 timestamp),
	// `collectPartialResponses`, and `webSourceId`, the web source that records
	// responses on the survey link.
	Settings map[string]any `json:"settings" api:"required"`
	// Short id used by the install snippets and the survey link, for example
	// `<div data-ours-survey-inline="SHORT_ID"></div>` or
	// `data-ours-survey="SHORT_ID"` on the survey script.
	ShortID string `json:"shortId" api:"required"`
	// `draft` has never gone live; `live` is shown on your sites once the latest
	// version is published; `closed` is no longer shown and accepts no new responses.
	//
	// Any of "draft", "live", "closed".
	Status SurveyGetResponseStatus `json:"status" api:"required"`
	// When the survey was last closed.
	ClosedAt        string `json:"closedAt" api:"nullable"`
	CreatedAt       string `json:"createdAt" api:"nullable"`
	CreatedByUserID string `json:"createdByUserId" api:"nullable"`
	// When the survey last went live.
	PublishedAt string `json:"publishedAt" api:"nullable"`
	// Template the survey started from, if any.
	TemplateID      string `json:"templateId" api:"nullable"`
	UpdatedAt       string `json:"updatedAt" api:"nullable"`
	UpdatedByUserID string `json:"updatedByUserId" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID              respjson.Field
		AccountID       respjson.Field
		Definition      respjson.Field
		EmbedScriptURL  respjson.Field
		HostedURL       respjson.Field
		Name            respjson.Field
		Presentation    respjson.Field
		Settings        respjson.Field
		ShortID         respjson.Field
		Status          respjson.Field
		ClosedAt        respjson.Field
		CreatedAt       respjson.Field
		CreatedByUserID respjson.Field
		PublishedAt     respjson.Field
		TemplateID      respjson.Field
		UpdatedAt       respjson.Field
		UpdatedByUserID respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SurveyGetResponse) RawJSON() string { return r.JSON.raw }
func (r *SurveyGetResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// `draft` has never gone live; `live` is shown on your sites once the latest
// version is published; `closed` is no longer shown and accepts no new responses.
type SurveyGetResponseStatus string

const (
	SurveyGetResponseStatusDraft  SurveyGetResponseStatus = "draft"
	SurveyGetResponseStatusLive   SurveyGetResponseStatus = "live"
	SurveyGetResponseStatusClosed SurveyGetResponseStatus = "closed"
)

type SurveyUpdateResponse struct {
	ID        string `json:"id" api:"required"`
	AccountID string `json:"accountId" api:"required"`
	// Questions, logic, and endings: `schemaVersion: 1`, `title`, `pages` (each with
	// an `id` and 1-50 `elements`), at least one entry in `endings`, plus optional
	// `hiddenFields`, `variables`, `logic`, `settings`, and `theme`. Element `type` is
	// one of short_text, long_text, email, phone, number, single_choice,
	// multiple_choice, dropdown, rating, nps, csat, yes_no, date, consent, or
	// statement. single_choice, multiple_choice, and dropdown need
	// `choices: [{ "id": "…", "label": { "default": "…" } }]`; the
	// `patient-experience` template has examples. Visitor-facing text is an object
	// such as `{ "default": "How likely are you to recommend us?" }`. Read a survey
	// created from a template for a complete example.
	Definition map[string]any `json:"definition" api:"required"`
	// The survey launcher script for the install snippets, for example
	// `<script src="EMBED_SCRIPT_URL" data-ours-survey="SHORT_ID" async></script>`.
	EmbedScriptURL string `json:"embedScriptUrl" api:"required"`
	// Full-page survey link to send by email or text. Add `?your_hidden_field=value`
	// to pass hidden fields.
	HostedURL string `json:"hostedUrl" api:"required"`
	Name      string `json:"name" api:"required"`
	// How and where the survey appears: `mode` (popover, modal, widget, inline, or
	// hosted), `trigger` (`type` pageLoad, delay, scroll, exitIntent, click, or
	// manual, with `delaySeconds`, `scrollPercent`, or `selector`), `targeting`
	// (`urlRules` of `{ op, value }`, `urlMatch`, `devices`, `sampleRate`,
	// `frequency`, `waitDaysAfterDismiss`), `launcher` (`position`, `label`,
	// `openIn`), and `width` in pixels.
	Presentation map[string]any `json:"presentation" api:"required"`
	// Response settings: `responseLimit`, `closesAt` (ISO 8601 timestamp),
	// `collectPartialResponses`, and `webSourceId`, the web source that records
	// responses on the survey link.
	Settings map[string]any `json:"settings" api:"required"`
	// Short id used by the install snippets and the survey link, for example
	// `<div data-ours-survey-inline="SHORT_ID"></div>` or
	// `data-ours-survey="SHORT_ID"` on the survey script.
	ShortID string `json:"shortId" api:"required"`
	// `draft` has never gone live; `live` is shown on your sites once the latest
	// version is published; `closed` is no longer shown and accepts no new responses.
	//
	// Any of "draft", "live", "closed".
	Status SurveyUpdateResponseStatus `json:"status" api:"required"`
	// When the survey was last closed.
	ClosedAt        string `json:"closedAt" api:"nullable"`
	CreatedAt       string `json:"createdAt" api:"nullable"`
	CreatedByUserID string `json:"createdByUserId" api:"nullable"`
	// When the survey last went live.
	PublishedAt string `json:"publishedAt" api:"nullable"`
	// Template the survey started from, if any.
	TemplateID      string `json:"templateId" api:"nullable"`
	UpdatedAt       string `json:"updatedAt" api:"nullable"`
	UpdatedByUserID string `json:"updatedByUserId" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID              respjson.Field
		AccountID       respjson.Field
		Definition      respjson.Field
		EmbedScriptURL  respjson.Field
		HostedURL       respjson.Field
		Name            respjson.Field
		Presentation    respjson.Field
		Settings        respjson.Field
		ShortID         respjson.Field
		Status          respjson.Field
		ClosedAt        respjson.Field
		CreatedAt       respjson.Field
		CreatedByUserID respjson.Field
		PublishedAt     respjson.Field
		TemplateID      respjson.Field
		UpdatedAt       respjson.Field
		UpdatedByUserID respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SurveyUpdateResponse) RawJSON() string { return r.JSON.raw }
func (r *SurveyUpdateResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// `draft` has never gone live; `live` is shown on your sites once the latest
// version is published; `closed` is no longer shown and accepts no new responses.
type SurveyUpdateResponseStatus string

const (
	SurveyUpdateResponseStatusDraft  SurveyUpdateResponseStatus = "draft"
	SurveyUpdateResponseStatusLive   SurveyUpdateResponseStatus = "live"
	SurveyUpdateResponseStatusClosed SurveyUpdateResponseStatus = "closed"
)

type SurveyDeleteResponse struct {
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
func (r SurveyDeleteResponse) RawJSON() string { return r.JSON.raw }
func (r *SurveyDeleteResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SurveyDuplicateResponse struct {
	ID        string `json:"id" api:"required"`
	AccountID string `json:"accountId" api:"required"`
	// Questions, logic, and endings: `schemaVersion: 1`, `title`, `pages` (each with
	// an `id` and 1-50 `elements`), at least one entry in `endings`, plus optional
	// `hiddenFields`, `variables`, `logic`, `settings`, and `theme`. Element `type` is
	// one of short_text, long_text, email, phone, number, single_choice,
	// multiple_choice, dropdown, rating, nps, csat, yes_no, date, consent, or
	// statement. single_choice, multiple_choice, and dropdown need
	// `choices: [{ "id": "…", "label": { "default": "…" } }]`; the
	// `patient-experience` template has examples. Visitor-facing text is an object
	// such as `{ "default": "How likely are you to recommend us?" }`. Read a survey
	// created from a template for a complete example.
	Definition map[string]any `json:"definition" api:"required"`
	// The survey launcher script for the install snippets, for example
	// `<script src="EMBED_SCRIPT_URL" data-ours-survey="SHORT_ID" async></script>`.
	EmbedScriptURL string `json:"embedScriptUrl" api:"required"`
	// Full-page survey link to send by email or text. Add `?your_hidden_field=value`
	// to pass hidden fields.
	HostedURL string `json:"hostedUrl" api:"required"`
	Name      string `json:"name" api:"required"`
	// How and where the survey appears: `mode` (popover, modal, widget, inline, or
	// hosted), `trigger` (`type` pageLoad, delay, scroll, exitIntent, click, or
	// manual, with `delaySeconds`, `scrollPercent`, or `selector`), `targeting`
	// (`urlRules` of `{ op, value }`, `urlMatch`, `devices`, `sampleRate`,
	// `frequency`, `waitDaysAfterDismiss`), `launcher` (`position`, `label`,
	// `openIn`), and `width` in pixels.
	Presentation map[string]any `json:"presentation" api:"required"`
	// Response settings: `responseLimit`, `closesAt` (ISO 8601 timestamp),
	// `collectPartialResponses`, and `webSourceId`, the web source that records
	// responses on the survey link.
	Settings map[string]any `json:"settings" api:"required"`
	// Short id used by the install snippets and the survey link, for example
	// `<div data-ours-survey-inline="SHORT_ID"></div>` or
	// `data-ours-survey="SHORT_ID"` on the survey script.
	ShortID string `json:"shortId" api:"required"`
	// `draft` has never gone live; `live` is shown on your sites once the latest
	// version is published; `closed` is no longer shown and accepts no new responses.
	//
	// Any of "draft", "live", "closed".
	Status SurveyDuplicateResponseStatus `json:"status" api:"required"`
	// When the survey was last closed.
	ClosedAt        string `json:"closedAt" api:"nullable"`
	CreatedAt       string `json:"createdAt" api:"nullable"`
	CreatedByUserID string `json:"createdByUserId" api:"nullable"`
	// When the survey last went live.
	PublishedAt string `json:"publishedAt" api:"nullable"`
	// Template the survey started from, if any.
	TemplateID      string `json:"templateId" api:"nullable"`
	UpdatedAt       string `json:"updatedAt" api:"nullable"`
	UpdatedByUserID string `json:"updatedByUserId" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID              respjson.Field
		AccountID       respjson.Field
		Definition      respjson.Field
		EmbedScriptURL  respjson.Field
		HostedURL       respjson.Field
		Name            respjson.Field
		Presentation    respjson.Field
		Settings        respjson.Field
		ShortID         respjson.Field
		Status          respjson.Field
		ClosedAt        respjson.Field
		CreatedAt       respjson.Field
		CreatedByUserID respjson.Field
		PublishedAt     respjson.Field
		TemplateID      respjson.Field
		UpdatedAt       respjson.Field
		UpdatedByUserID respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SurveyDuplicateResponse) RawJSON() string { return r.JSON.raw }
func (r *SurveyDuplicateResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// `draft` has never gone live; `live` is shown on your sites once the latest
// version is published; `closed` is no longer shown and accepts no new responses.
type SurveyDuplicateResponseStatus string

const (
	SurveyDuplicateResponseStatusDraft  SurveyDuplicateResponseStatus = "draft"
	SurveyDuplicateResponseStatusLive   SurveyDuplicateResponseStatus = "live"
	SurveyDuplicateResponseStatusClosed SurveyDuplicateResponseStatus = "closed"
)

type SurveyPublishResponse struct {
	// `published` when a new version went out with this change; `pending_publish` when
	// it waits for the next version publish.
	//
	// Any of "published", "pending_publish".
	PublishStatus SurveyPublishResponsePublishStatus `json:"publishStatus" api:"required"`
	Survey        SurveyPublishResponseSurvey        `json:"survey" api:"required"`
	// Unpublished version changes found when the change was made, including this one.
	// The others stay in draft, unless the account had never published a version. Null
	// when no publish was requested or the changes could not be counted.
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
	PendingReason SurveyPublishResponsePendingReason `json:"pendingReason" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		PublishStatus            respjson.Field
		Survey                   respjson.Field
		ConcurrentVersionChanges respjson.Field
		PendingReason            respjson.Field
		ExtraFields              map[string]respjson.Field
		raw                      string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SurveyPublishResponse) RawJSON() string { return r.JSON.raw }
func (r *SurveyPublishResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// `published` when a new version went out with this change; `pending_publish` when
// it waits for the next version publish.
type SurveyPublishResponsePublishStatus string

const (
	SurveyPublishResponsePublishStatusPublished      SurveyPublishResponsePublishStatus = "published"
	SurveyPublishResponsePublishStatusPendingPublish SurveyPublishResponsePublishStatus = "pending_publish"
)

type SurveyPublishResponseSurvey struct {
	ID        string `json:"id" api:"required"`
	AccountID string `json:"accountId" api:"required"`
	// Questions, logic, and endings: `schemaVersion: 1`, `title`, `pages` (each with
	// an `id` and 1-50 `elements`), at least one entry in `endings`, plus optional
	// `hiddenFields`, `variables`, `logic`, `settings`, and `theme`. Element `type` is
	// one of short_text, long_text, email, phone, number, single_choice,
	// multiple_choice, dropdown, rating, nps, csat, yes_no, date, consent, or
	// statement. single_choice, multiple_choice, and dropdown need
	// `choices: [{ "id": "…", "label": { "default": "…" } }]`; the
	// `patient-experience` template has examples. Visitor-facing text is an object
	// such as `{ "default": "How likely are you to recommend us?" }`. Read a survey
	// created from a template for a complete example.
	Definition map[string]any `json:"definition" api:"required"`
	// The survey launcher script for the install snippets, for example
	// `<script src="EMBED_SCRIPT_URL" data-ours-survey="SHORT_ID" async></script>`.
	EmbedScriptURL string `json:"embedScriptUrl" api:"required"`
	// Full-page survey link to send by email or text. Add `?your_hidden_field=value`
	// to pass hidden fields.
	HostedURL string `json:"hostedUrl" api:"required"`
	Name      string `json:"name" api:"required"`
	// How and where the survey appears: `mode` (popover, modal, widget, inline, or
	// hosted), `trigger` (`type` pageLoad, delay, scroll, exitIntent, click, or
	// manual, with `delaySeconds`, `scrollPercent`, or `selector`), `targeting`
	// (`urlRules` of `{ op, value }`, `urlMatch`, `devices`, `sampleRate`,
	// `frequency`, `waitDaysAfterDismiss`), `launcher` (`position`, `label`,
	// `openIn`), and `width` in pixels.
	Presentation map[string]any `json:"presentation" api:"required"`
	// Response settings: `responseLimit`, `closesAt` (ISO 8601 timestamp),
	// `collectPartialResponses`, and `webSourceId`, the web source that records
	// responses on the survey link.
	Settings map[string]any `json:"settings" api:"required"`
	// Short id used by the install snippets and the survey link, for example
	// `<div data-ours-survey-inline="SHORT_ID"></div>` or
	// `data-ours-survey="SHORT_ID"` on the survey script.
	ShortID string `json:"shortId" api:"required"`
	// `draft` has never gone live; `live` is shown on your sites once the latest
	// version is published; `closed` is no longer shown and accepts no new responses.
	//
	// Any of "draft", "live", "closed".
	Status string `json:"status" api:"required"`
	// When the survey was last closed.
	ClosedAt        string `json:"closedAt" api:"nullable"`
	CreatedAt       string `json:"createdAt" api:"nullable"`
	CreatedByUserID string `json:"createdByUserId" api:"nullable"`
	// When the survey last went live.
	PublishedAt string `json:"publishedAt" api:"nullable"`
	// Template the survey started from, if any.
	TemplateID      string `json:"templateId" api:"nullable"`
	UpdatedAt       string `json:"updatedAt" api:"nullable"`
	UpdatedByUserID string `json:"updatedByUserId" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID              respjson.Field
		AccountID       respjson.Field
		Definition      respjson.Field
		EmbedScriptURL  respjson.Field
		HostedURL       respjson.Field
		Name            respjson.Field
		Presentation    respjson.Field
		Settings        respjson.Field
		ShortID         respjson.Field
		Status          respjson.Field
		ClosedAt        respjson.Field
		CreatedAt       respjson.Field
		CreatedByUserID respjson.Field
		PublishedAt     respjson.Field
		TemplateID      respjson.Field
		UpdatedAt       respjson.Field
		UpdatedByUserID respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SurveyPublishResponseSurvey) RawJSON() string { return r.JSON.raw }
func (r *SurveyPublishResponseSurvey) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Why the change waits, when `publishStatus` is `pending_publish`: `not_requested`
// (`publishAfter: false`), `impersonation` (a support session never publishes),
// `no_publish_access` (the key lacks `version:publish`), `no_changes`,
// `blocked_by_configuration` (your setup blocks publishing, most often a web
// source with no allowed domains; fix it in Settings, then publish a version), or
// `publish_failed` (try `POST /rest/v1/versions`). Null when published.
type SurveyPublishResponsePendingReason string

const (
	SurveyPublishResponsePendingReasonNotRequested           SurveyPublishResponsePendingReason = "not_requested"
	SurveyPublishResponsePendingReasonImpersonation          SurveyPublishResponsePendingReason = "impersonation"
	SurveyPublishResponsePendingReasonNoPublishAccess        SurveyPublishResponsePendingReason = "no_publish_access"
	SurveyPublishResponsePendingReasonNoChanges              SurveyPublishResponsePendingReason = "no_changes"
	SurveyPublishResponsePendingReasonBlockedByConfiguration SurveyPublishResponsePendingReason = "blocked_by_configuration"
	SurveyPublishResponsePendingReasonPublishFailed          SurveyPublishResponsePendingReason = "publish_failed"
)

type SurveyCloseResponse struct {
	// `published` when a new version went out with this change; `pending_publish` when
	// it waits for the next version publish.
	//
	// Any of "published", "pending_publish".
	PublishStatus SurveyCloseResponsePublishStatus `json:"publishStatus" api:"required"`
	Survey        SurveyCloseResponseSurvey        `json:"survey" api:"required"`
	// Unpublished version changes found when the change was made, including this one.
	// The others stay in draft, unless the account had never published a version. Null
	// when no publish was requested or the changes could not be counted.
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
	PendingReason SurveyCloseResponsePendingReason `json:"pendingReason" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		PublishStatus            respjson.Field
		Survey                   respjson.Field
		ConcurrentVersionChanges respjson.Field
		PendingReason            respjson.Field
		ExtraFields              map[string]respjson.Field
		raw                      string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SurveyCloseResponse) RawJSON() string { return r.JSON.raw }
func (r *SurveyCloseResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// `published` when a new version went out with this change; `pending_publish` when
// it waits for the next version publish.
type SurveyCloseResponsePublishStatus string

const (
	SurveyCloseResponsePublishStatusPublished      SurveyCloseResponsePublishStatus = "published"
	SurveyCloseResponsePublishStatusPendingPublish SurveyCloseResponsePublishStatus = "pending_publish"
)

type SurveyCloseResponseSurvey struct {
	ID        string `json:"id" api:"required"`
	AccountID string `json:"accountId" api:"required"`
	// Questions, logic, and endings: `schemaVersion: 1`, `title`, `pages` (each with
	// an `id` and 1-50 `elements`), at least one entry in `endings`, plus optional
	// `hiddenFields`, `variables`, `logic`, `settings`, and `theme`. Element `type` is
	// one of short_text, long_text, email, phone, number, single_choice,
	// multiple_choice, dropdown, rating, nps, csat, yes_no, date, consent, or
	// statement. single_choice, multiple_choice, and dropdown need
	// `choices: [{ "id": "…", "label": { "default": "…" } }]`; the
	// `patient-experience` template has examples. Visitor-facing text is an object
	// such as `{ "default": "How likely are you to recommend us?" }`. Read a survey
	// created from a template for a complete example.
	Definition map[string]any `json:"definition" api:"required"`
	// The survey launcher script for the install snippets, for example
	// `<script src="EMBED_SCRIPT_URL" data-ours-survey="SHORT_ID" async></script>`.
	EmbedScriptURL string `json:"embedScriptUrl" api:"required"`
	// Full-page survey link to send by email or text. Add `?your_hidden_field=value`
	// to pass hidden fields.
	HostedURL string `json:"hostedUrl" api:"required"`
	Name      string `json:"name" api:"required"`
	// How and where the survey appears: `mode` (popover, modal, widget, inline, or
	// hosted), `trigger` (`type` pageLoad, delay, scroll, exitIntent, click, or
	// manual, with `delaySeconds`, `scrollPercent`, or `selector`), `targeting`
	// (`urlRules` of `{ op, value }`, `urlMatch`, `devices`, `sampleRate`,
	// `frequency`, `waitDaysAfterDismiss`), `launcher` (`position`, `label`,
	// `openIn`), and `width` in pixels.
	Presentation map[string]any `json:"presentation" api:"required"`
	// Response settings: `responseLimit`, `closesAt` (ISO 8601 timestamp),
	// `collectPartialResponses`, and `webSourceId`, the web source that records
	// responses on the survey link.
	Settings map[string]any `json:"settings" api:"required"`
	// Short id used by the install snippets and the survey link, for example
	// `<div data-ours-survey-inline="SHORT_ID"></div>` or
	// `data-ours-survey="SHORT_ID"` on the survey script.
	ShortID string `json:"shortId" api:"required"`
	// `draft` has never gone live; `live` is shown on your sites once the latest
	// version is published; `closed` is no longer shown and accepts no new responses.
	//
	// Any of "draft", "live", "closed".
	Status string `json:"status" api:"required"`
	// When the survey was last closed.
	ClosedAt        string `json:"closedAt" api:"nullable"`
	CreatedAt       string `json:"createdAt" api:"nullable"`
	CreatedByUserID string `json:"createdByUserId" api:"nullable"`
	// When the survey last went live.
	PublishedAt string `json:"publishedAt" api:"nullable"`
	// Template the survey started from, if any.
	TemplateID      string `json:"templateId" api:"nullable"`
	UpdatedAt       string `json:"updatedAt" api:"nullable"`
	UpdatedByUserID string `json:"updatedByUserId" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID              respjson.Field
		AccountID       respjson.Field
		Definition      respjson.Field
		EmbedScriptURL  respjson.Field
		HostedURL       respjson.Field
		Name            respjson.Field
		Presentation    respjson.Field
		Settings        respjson.Field
		ShortID         respjson.Field
		Status          respjson.Field
		ClosedAt        respjson.Field
		CreatedAt       respjson.Field
		CreatedByUserID respjson.Field
		PublishedAt     respjson.Field
		TemplateID      respjson.Field
		UpdatedAt       respjson.Field
		UpdatedByUserID respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SurveyCloseResponseSurvey) RawJSON() string { return r.JSON.raw }
func (r *SurveyCloseResponseSurvey) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Why the change waits, when `publishStatus` is `pending_publish`: `not_requested`
// (`publishAfter: false`), `impersonation` (a support session never publishes),
// `no_publish_access` (the key lacks `version:publish`), `no_changes`,
// `blocked_by_configuration` (your setup blocks publishing, most often a web
// source with no allowed domains; fix it in Settings, then publish a version), or
// `publish_failed` (try `POST /rest/v1/versions`). Null when published.
type SurveyCloseResponsePendingReason string

const (
	SurveyCloseResponsePendingReasonNotRequested           SurveyCloseResponsePendingReason = "not_requested"
	SurveyCloseResponsePendingReasonImpersonation          SurveyCloseResponsePendingReason = "impersonation"
	SurveyCloseResponsePendingReasonNoPublishAccess        SurveyCloseResponsePendingReason = "no_publish_access"
	SurveyCloseResponsePendingReasonNoChanges              SurveyCloseResponsePendingReason = "no_changes"
	SurveyCloseResponsePendingReasonBlockedByConfiguration SurveyCloseResponsePendingReason = "blocked_by_configuration"
	SurveyCloseResponsePendingReasonPublishFailed          SurveyCloseResponsePendingReason = "publish_failed"
)

type SurveySummaryResponse struct {
	Current SurveySummaryResponseCurrent `json:"current" api:"required"`
	// The same metrics for `previousRange`, for comparison.
	Previous SurveySummaryResponsePrevious `json:"previous" api:"required"`
	// Window of the same length immediately before `range`.
	PreviousRange SurveySummaryResponsePreviousRange `json:"previousRange" api:"required"`
	Range         SurveySummaryResponseRange         `json:"range" api:"required"`
	SurveyID      string                             `json:"surveyId" api:"required"`
	// The organization's reporting time zone the days were counted in (UTC unless
	// set).
	TimeZone string `json:"timeZone" api:"required"`
	// Question the NPS score is computed from, if the survey has one.
	NpsElementID string `json:"npsElementId" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Current       respjson.Field
		Previous      respjson.Field
		PreviousRange respjson.Field
		Range         respjson.Field
		SurveyID      respjson.Field
		TimeZone      respjson.Field
		NpsElementID  respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SurveySummaryResponse) RawJSON() string { return r.JSON.raw }
func (r *SurveySummaryResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SurveySummaryResponseCurrent struct {
	Completed int64 `json:"completed" api:"required"`
	// Closed without completing.
	Dismissed    int64 `json:"dismissed" api:"required"`
	NpsResponses int64 `json:"npsResponses" api:"required"`
	// Distinct visitors who started.
	Respondents int64 `json:"respondents" api:"required"`
	// Times the survey was displayed.
	Shown int64 `json:"shown" api:"required"`
	// Responses with at least one answered page.
	Started int64 `json:"started" api:"required"`
	// Completed divided by started, as a percentage. Null when nothing was started.
	CompletionRate          float64 `json:"completionRate" api:"nullable"`
	LastResponseAt          string  `json:"lastResponseAt" api:"nullable"`
	MedianSecondsToComplete float64 `json:"medianSecondsToComplete" api:"nullable"`
	// Promoters minus detractors as a percentage of NPS answers. Null without NPS
	// answers.
	NpsScore float64 `json:"npsScore" api:"nullable"`
	// Started divided by shown, as a percentage. Null when nothing was shown.
	ResponseRate float64 `json:"responseRate" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Completed               respjson.Field
		Dismissed               respjson.Field
		NpsResponses            respjson.Field
		Respondents             respjson.Field
		Shown                   respjson.Field
		Started                 respjson.Field
		CompletionRate          respjson.Field
		LastResponseAt          respjson.Field
		MedianSecondsToComplete respjson.Field
		NpsScore                respjson.Field
		ResponseRate            respjson.Field
		ExtraFields             map[string]respjson.Field
		raw                     string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SurveySummaryResponseCurrent) RawJSON() string { return r.JSON.raw }
func (r *SurveySummaryResponseCurrent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The same metrics for `previousRange`, for comparison.
type SurveySummaryResponsePrevious struct {
	Completed int64 `json:"completed" api:"required"`
	// Closed without completing.
	Dismissed    int64 `json:"dismissed" api:"required"`
	NpsResponses int64 `json:"npsResponses" api:"required"`
	// Distinct visitors who started.
	Respondents int64 `json:"respondents" api:"required"`
	// Times the survey was displayed.
	Shown int64 `json:"shown" api:"required"`
	// Responses with at least one answered page.
	Started int64 `json:"started" api:"required"`
	// Completed divided by started, as a percentage. Null when nothing was started.
	CompletionRate          float64 `json:"completionRate" api:"nullable"`
	LastResponseAt          string  `json:"lastResponseAt" api:"nullable"`
	MedianSecondsToComplete float64 `json:"medianSecondsToComplete" api:"nullable"`
	// Promoters minus detractors as a percentage of NPS answers. Null without NPS
	// answers.
	NpsScore float64 `json:"npsScore" api:"nullable"`
	// Started divided by shown, as a percentage. Null when nothing was shown.
	ResponseRate float64 `json:"responseRate" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Completed               respjson.Field
		Dismissed               respjson.Field
		NpsResponses            respjson.Field
		Respondents             respjson.Field
		Shown                   respjson.Field
		Started                 respjson.Field
		CompletionRate          respjson.Field
		LastResponseAt          respjson.Field
		MedianSecondsToComplete respjson.Field
		NpsScore                respjson.Field
		ResponseRate            respjson.Field
		ExtraFields             map[string]respjson.Field
		raw                     string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SurveySummaryResponsePrevious) RawJSON() string { return r.JSON.raw }
func (r *SurveySummaryResponsePrevious) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Window of the same length immediately before `range`.
type SurveySummaryResponsePreviousRange struct {
	From string `json:"from" api:"required"`
	To   string `json:"to" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		From        respjson.Field
		To          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SurveySummaryResponsePreviousRange) RawJSON() string { return r.JSON.raw }
func (r *SurveySummaryResponsePreviousRange) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SurveySummaryResponseRange struct {
	From string `json:"from" api:"required"`
	To   string `json:"to" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		From        respjson.Field
		To          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SurveySummaryResponseRange) RawJSON() string { return r.JSON.raw }
func (r *SurveySummaryResponseRange) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SurveyResultsResponse struct {
	Questions []SurveyResultsResponseQuestion `json:"questions" api:"required"`
	SurveyID  string                          `json:"surveyId" api:"required"`
	// Responses in scope after filters.
	TotalResponses int64 `json:"totalResponses" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Questions      respjson.Field
		SurveyID       respjson.Field
		TotalResponses respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SurveyResultsResponse) RawJSON() string { return r.JSON.raw }
func (r *SurveyResultsResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SurveyResultsResponseQuestion struct {
	Answered int64 `json:"answered" api:"required"`
	// True when the question has answers but has since been removed from the survey.
	Archived bool `json:"archived" api:"required"`
	// Answer distribution for choice, scale, yes/no, and consent questions.
	Buckets     []SurveyResultsResponseQuestionBucket `json:"buckets" api:"required"`
	ElementID   string                                `json:"elementId" api:"required"`
	ElementType string                                `json:"elementType" api:"required"`
	PageID      string                                `json:"pageId" api:"required"`
	Title       string                                `json:"title" api:"required"`
	Nps         SurveyResultsResponseQuestionNps      `json:"nps" api:"nullable"`
	Numeric     SurveyResultsResponseQuestionNumeric  `json:"numeric" api:"nullable"`
	// Top-box share for CSAT questions.
	SatisfiedPercent float64 `json:"satisfiedPercent" api:"nullable"`
	Scale            float64 `json:"scale" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Answered         respjson.Field
		Archived         respjson.Field
		Buckets          respjson.Field
		ElementID        respjson.Field
		ElementType      respjson.Field
		PageID           respjson.Field
		Title            respjson.Field
		Nps              respjson.Field
		Numeric          respjson.Field
		SatisfiedPercent respjson.Field
		Scale            respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SurveyResultsResponseQuestion) RawJSON() string { return r.JSON.raw }
func (r *SurveyResultsResponseQuestion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SurveyResultsResponseQuestionBucket struct {
	Count int64  `json:"count" api:"required"`
	Label string `json:"label" api:"required"`
	// Share of the responses that answered this question.
	Percent float64 `json:"percent" api:"required"`
	// Choice id, scale number, or true/false. `__other__` groups write-ins and removed
	// choices.
	Value string `json:"value" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Count       respjson.Field
		Label       respjson.Field
		Percent     respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SurveyResultsResponseQuestionBucket) RawJSON() string { return r.JSON.raw }
func (r *SurveyResultsResponseQuestionBucket) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SurveyResultsResponseQuestionNps struct {
	Detractors int64   `json:"detractors" api:"required"`
	Passives   int64   `json:"passives" api:"required"`
	Promoters  int64   `json:"promoters" api:"required"`
	Score      float64 `json:"score" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Detractors  respjson.Field
		Passives    respjson.Field
		Promoters   respjson.Field
		Score       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SurveyResultsResponseQuestionNps) RawJSON() string { return r.JSON.raw }
func (r *SurveyResultsResponseQuestionNps) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SurveyResultsResponseQuestionNumeric struct {
	Max    float64 `json:"max" api:"nullable"`
	Mean   float64 `json:"mean" api:"nullable"`
	Median float64 `json:"median" api:"nullable"`
	Min    float64 `json:"min" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Max         respjson.Field
		Mean        respjson.Field
		Median      respjson.Field
		Min         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SurveyResultsResponseQuestionNumeric) RawJSON() string { return r.JSON.raw }
func (r *SurveyResultsResponseQuestionNumeric) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SurveyListParams struct {
	// Maximum number of items to return. Defaults to 25; values below 1 are clamped to
	// 1 and values above 100 are clamped to 100.
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// Opaque pagination cursor from pagination.nextCursor in the previous response. Do
	// not decode or modify it. Malformed cursors return 400 Bad Request.
	Cursor param.Opt[string] `query:"cursor,omitzero" json:"-"`
	// Case-insensitive match on the survey name.
	Search param.Opt[string] `query:"search,omitzero" json:"-"`
	// `draft` has never gone live; `live` is shown on your sites once the latest
	// version is published; `closed` is no longer shown and accepts no new responses.
	//
	// Any of "draft", "live", "closed".
	Status SurveyListParamsStatus `query:"status,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [SurveyListParams]'s query parameters as `url.Values`.
func (r SurveyListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// `draft` has never gone live; `live` is shown on your sites once the latest
// version is published; `closed` is no longer shown and accepts no new responses.
type SurveyListParamsStatus string

const (
	SurveyListParamsStatusDraft  SurveyListParamsStatus = "draft"
	SurveyListParamsStatusLive   SurveyListParamsStatus = "live"
	SurveyListParamsStatusClosed SurveyListParamsStatus = "closed"
)

type SurveyNewParams struct {
	// Survey name shown in the dashboard.
	Name string `json:"name" api:"required"`
	// Start from a ready-made template: `nps`, `csat`, `patient-experience`,
	// `appointment-request`. Omit for a blank survey with one open question.
	//
	// Any of "nps", "csat", "patient-experience", "appointment-request".
	TemplateID SurveyNewParamsTemplateID `json:"templateId,omitzero"`
	paramObj
}

func (r SurveyNewParams) MarshalJSON() (data []byte, err error) {
	type shadow SurveyNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SurveyNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Start from a ready-made template: `nps`, `csat`, `patient-experience`,
// `appointment-request`. Omit for a blank survey with one open question.
type SurveyNewParamsTemplateID string

const (
	SurveyNewParamsTemplateIDNps                SurveyNewParamsTemplateID = "nps"
	SurveyNewParamsTemplateIDCsat               SurveyNewParamsTemplateID = "csat"
	SurveyNewParamsTemplateIDPatientExperience  SurveyNewParamsTemplateID = "patient-experience"
	SurveyNewParamsTemplateIDAppointmentRequest SurveyNewParamsTemplateID = "appointment-request"
)

type SurveyUpdateParams struct {
	// New survey name.
	Name param.Opt[string] `json:"name,omitzero"`
	// Questions, logic, and endings: `schemaVersion: 1`, `title`, `pages` (each with
	// an `id` and 1-50 `elements`), at least one entry in `endings`, plus optional
	// `hiddenFields`, `variables`, `logic`, `settings`, and `theme`. Element `type` is
	// one of short_text, long_text, email, phone, number, single_choice,
	// multiple_choice, dropdown, rating, nps, csat, yes_no, date, consent, or
	// statement. single_choice, multiple_choice, and dropdown need
	// `choices: [{ "id": "…", "label": { "default": "…" } }]`; the
	// `patient-experience` template has examples. Visitor-facing text is an object
	// such as `{ "default": "How likely are you to recommend us?" }`. Read a survey
	// created from a template for a complete example. Replaces the whole definition.
	Definition map[string]any `json:"definition,omitzero"`
	// How and where the survey appears: `mode` (popover, modal, widget, inline, or
	// hosted), `trigger` (`type` pageLoad, delay, scroll, exitIntent, click, or
	// manual, with `delaySeconds`, `scrollPercent`, or `selector`), `targeting`
	// (`urlRules` of `{ op, value }`, `urlMatch`, `devices`, `sampleRate`,
	// `frequency`, `waitDaysAfterDismiss`), `launcher` (`position`, `label`,
	// `openIn`), and `width` in pixels. A JSON merge patch: send only the keys to
	// change; a null value resets that key to its default.
	Presentation map[string]any `json:"presentation,omitzero"`
	// Response settings: `responseLimit`, `closesAt` (ISO 8601 timestamp),
	// `collectPartialResponses`, and `webSourceId`, the web source that records
	// responses on the survey link. A JSON merge patch: send only the keys to change;
	// a null value resets that key to its default.
	Settings map[string]any `json:"settings,omitzero"`
	paramObj
}

func (r SurveyUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow SurveyUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SurveyUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SurveyPublishParams struct {
	// Publish a new version right away so your sites pick up the change. Defaults to
	// true. Needs version publish access; without it, or when `false`, the change
	// waits for the next version publish, `publishStatus` is `pending_publish`, and
	// `pendingReason` says why. That version carries only this survey and, when going
	// live, its web source; other unpublished changes stay drafts.
	PublishAfter param.Opt[bool] `json:"publishAfter,omitzero"`
	paramObj
}

func (r SurveyPublishParams) MarshalJSON() (data []byte, err error) {
	type shadow SurveyPublishParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SurveyPublishParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SurveyCloseParams struct {
	// Publish a new version right away so your sites pick up the change. Defaults to
	// true. Needs version publish access; without it, or when `false`, the change
	// waits for the next version publish, `publishStatus` is `pending_publish`, and
	// `pendingReason` says why. That version carries only this survey and, when going
	// live, its web source; other unpublished changes stay drafts.
	PublishAfter param.Opt[bool] `json:"publishAfter,omitzero"`
	paramObj
}

func (r SurveyCloseParams) MarshalJSON() (data []byte, err error) {
	type shadow SurveyCloseParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SurveyCloseParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SurveySummaryParams struct {
	// Inclusive start of the reporting window, a calendar day in the organization
	// reporting time zone (UTC unless set), in `YYYY-MM-DD` format. The window spans
	// at most 93 days.
	From string `query:"from" api:"required" json:"-"`
	// Inclusive end of the reporting window, a calendar day in the organization
	// reporting time zone (UTC unless set), in `YYYY-MM-DD` format. Must be on or
	// after `from`.
	To string `query:"to" api:"required" json:"-"`
	// Limit answer analysis, including the NPS score, to completed responses. Shown
	// and started counts always include every response.
	CompletedOnly param.Opt[bool] `query:"completedOnly,omitzero" json:"-"`
	// Only count responses collected in these display modes. JSON-encoded array, for
	// example `["popover","inline"]`.
	DisplayModes param.Opt[string] `query:"displayModes,omitzero" json:"-"`
	// Only count responses submitted on page URLs containing this text.
	PageURLContains param.Opt[string] `query:"pageUrlContains,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [SurveySummaryParams]'s query parameters as `url.Values`.
func (r SurveySummaryParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type SurveyResultsParams struct {
	// Inclusive start of the reporting window, a calendar day in the organization
	// reporting time zone (UTC unless set), in `YYYY-MM-DD` format. The window spans
	// at most 93 days.
	From string `query:"from" api:"required" json:"-"`
	// Inclusive end of the reporting window, a calendar day in the organization
	// reporting time zone (UTC unless set), in `YYYY-MM-DD` format. Must be on or
	// after `from`.
	To string `query:"to" api:"required" json:"-"`
	// Limit answer analysis, including the NPS score, to completed responses. Shown
	// and started counts always include every response.
	CompletedOnly param.Opt[bool] `query:"completedOnly,omitzero" json:"-"`
	// Only count responses collected in these display modes. JSON-encoded array, for
	// example `["popover","inline"]`.
	DisplayModes param.Opt[string] `query:"displayModes,omitzero" json:"-"`
	// Only count responses submitted on page URLs containing this text.
	PageURLContains param.Opt[string] `query:"pageUrlContains,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [SurveyResultsParams]'s query parameters as `url.Values`.
func (r SurveyResultsParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
