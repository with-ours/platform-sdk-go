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
	"github.com/with-ours/platform-sdk-go/v2/internal/redact"
	"github.com/with-ours/platform-sdk-go/v2/internal/requestconfig"
	"github.com/with-ours/platform-sdk-go/v2/option"
	"github.com/with-ours/platform-sdk-go/v2/packages/pagination"
	"github.com/with-ours/platform-sdk-go/v2/packages/param"
	"github.com/with-ours/platform-sdk-go/v2/packages/respjson"
)

// SourceService contains methods and other services that help with interacting
// with the ours-privacy-platform API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewSourceService] method instead.
type SourceService struct {
	Options []option.RequestOption
}

// NewSourceService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewSourceService(opts ...option.RequestOption) (r SourceService) {
	r = SourceService{}
	r.Options = opts
	return
}

// List all sources for this account. Supports cursor pagination and optional
// filters for `type`, `status`, and `nameContains`. Results are sorted by creation
// date descending. Requires API-key scope or current OAuth user permission:
// source:list
func (r *SourceService) List(ctx context.Context, query SourceListParams, opts ...option.RequestOption) (res *pagination.Cursor[SourceListResponse], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "rest/v1/sources"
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

// List all sources for this account. Supports cursor pagination and optional
// filters for `type`, `status`, and `nameContains`. Results are sorted by creation
// date descending. Requires API-key scope or current OAuth user permission:
// source:list
func (r *SourceService) ListAutoPaging(ctx context.Context, query SourceListParams, opts ...option.RequestOption) *pagination.CursorAutoPager[SourceListResponse] {
	return pagination.NewCursorAutoPager(r.List(ctx, query, opts...))
}

// Create a new source. Returns the full source entity (same shape as GET
// /sources/{id}) so callers can read all server-assigned fields without a
// follow-up GET. Requires API-key scope or current OAuth user permission:
// source:create
func (r *SourceService) New(ctx context.Context, body SourceNewParams, opts ...option.RequestOption) (res *SourceNewResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "rest/v1/sources"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Find a single source by ID. Requires API-key scope or current OAuth user
// permission: source:view
func (r *SourceService) Get(ctx context.Context, id string, opts ...option.RequestOption) (res *SourceGetResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/sources/%s", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Partially update a source. Only the fields you send are changed; omitted fields
// are unchanged. Send explicit `null` to clear a nullable field. Returns the full
// source entity after the update. Requires API-key scope or current OAuth user
// permission: source:update
func (r *SourceService) Update(ctx context.Context, id string, body SourceUpdateParams, opts ...option.RequestOption) (res *SourceUpdateResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/sources/%s", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, body, &res, opts...)
	return res, err
}

// Delete a source. Requires API-key scope or current OAuth user permission:
// source:delete
func (r *SourceService) Delete(ctx context.Context, id string, opts ...option.RequestOption) (res *SourceDeleteResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/sources/%s", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &res, opts...)
	return res, err
}

// Returns the install or ingest tokens for a source. The response is a
// discriminated union on `sourceType`: pixel sources return
// `{ sourceType: "pixel", token, testToken, installScript, testInstallScript, customDomain }`,
// and webhook sources return
// `{ sourceType: "webhook", token, testToken, ingestUrl, testIngestUrl, sampleCurl }`.
// Inspect the source's `type` field (`GET /rest/v1/sources/{id}`) to know which
// variant to expect. Pixel install scripts load from the first ready custom domain
// unless `customDomain` names another ready domain or is empty for the Ours CDN;
// `customDomain` in the response says which was used. Requires API-key scope or
// current OAuth user permission: source:view
func (r *SourceService) Tokens(ctx context.Context, id string, query SourceTokensParams, opts ...option.RequestOption) (res *SourceTokensResponseUnion, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/sources/%s/tokens", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

type SourceListResponse struct {
	ID string `json:"id" api:"required"`
	// Organization id that owns this source.
	AccountID string `json:"accountId" api:"required"`
	CreatedAt string `json:"createdAt" api:"required"`
	// Whether published short-link campaign tags are forwarded to missing destination
	// UTM keys. Existing sources default to false.
	ForwardUtmToDestination bool `json:"forwardUtmToDestination" api:"required"`
	// Any of "Disabled", "Enabled".
	Status SourceListResponseStatus `json:"status" api:"required"`
	// Any of "AlchemerWebhook", "AndroidNativeApi", "Branch", "CSharpApi",
	// "CalComWebhooks", "CalendlyWebhook", "CallRail", "CallTrackingMetrics",
	// "DotNetApi", "FacebookLeadAds", "FlutterApi", "FormsortWebhooks", "Formstack",
	// "GoLangApi", "HTTPApiSource", "Healthie", "Heyflow", "HubspotAppActions",
	// "HubspotFormWebhook", "JotFormWebhooks", "KotlinApi", "Liine", "Moonfall",
	// "NodejsApi", "PHPApi", "PixelImage", "PythonApi", "ReactNativeApi",
	// "RedirectSource", "RubyApi", "SegmentWebPlugin", "TypeformWebhooks", "Vonage",
	// "WebSource", "Webhook", "WhatConverts", "iOSNativeApi".
	Type SourceListResponseType `json:"type" api:"required"`
	// Any of "Allow", "Block", "Threshold".
	BotControlMode        SourceListResponseBotControlMode `json:"botControlMode" api:"nullable"`
	BotScoreThreshold     float64                          `json:"botScoreThreshold" api:"nullable"`
	ExcludeRequestContext bool                             `json:"excludeRequestContext" api:"nullable"`
	// Optional RFC-3339 expiry instant for a RedirectSource. Send null to clear it.
	ExpiresAt time.Time `json:"expiresAt" api:"nullable" format:"date-time"`
	// Organization folder this source is filed in, or `null` when unassigned. Filter
	// the list by it with `folder`.
	FolderID string `json:"folderId" api:"nullable"`
	// Whether this source exists in the currently published version. A source that is
	// not published will not accept events.
	IsPublished           bool                                    `json:"isPublished" api:"nullable"`
	Name                  string                                  `json:"name" api:"nullable"`
	ProbabilisticIdentity SourceListResponseProbabilisticIdentity `json:"probabilisticIdentity" api:"nullable"`
	ProjectAPIKey         string                                  `json:"projectAPIKey" api:"nullable"`
	RedirectURL           string                                  `json:"redirectUrl" api:"nullable"`
	// Derived, read-only credential state.
	ResolvedValues    SourceListResponseResolvedValues `json:"resolvedValues" api:"nullable"`
	SelectedAccountID string                           `json:"selectedAccountId" api:"nullable"`
	// Type-specific source settings. settings.dataImport contains a draft file,
	// warehouse or HTTP import definition, with transformation, schedule and
	// credential references. Account publication activates imports.
	Settings map[string]any `json:"settings" api:"nullable"`
	// Limits which domains can send events to the CDP. When set, only requests from
	// these domains are accepted for this source. Separate from experiment settings
	// `whitelistDomains`, which limits which domains can load your experiments.
	WhitelistDomains []string `json:"whitelistDomains" api:"nullable"`
	WhitelistIPs     []string `json:"whitelistIps" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                      respjson.Field
		AccountID               respjson.Field
		CreatedAt               respjson.Field
		ForwardUtmToDestination respjson.Field
		Status                  respjson.Field
		Type                    respjson.Field
		BotControlMode          respjson.Field
		BotScoreThreshold       respjson.Field
		ExcludeRequestContext   respjson.Field
		ExpiresAt               respjson.Field
		FolderID                respjson.Field
		IsPublished             respjson.Field
		Name                    respjson.Field
		ProbabilisticIdentity   respjson.Field
		ProjectAPIKey           respjson.Field
		RedirectURL             respjson.Field
		ResolvedValues          respjson.Field
		SelectedAccountID       respjson.Field
		Settings                respjson.Field
		WhitelistDomains        respjson.Field
		WhitelistIPs            respjson.Field
		ExtraFields             map[string]respjson.Field
		raw                     string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SourceListResponse) RawJSON() string { return r.JSON.raw }
func (r *SourceListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SourceListResponseStatus string

const (
	SourceListResponseStatusDisabled SourceListResponseStatus = "Disabled"
	SourceListResponseStatusEnabled  SourceListResponseStatus = "Enabled"
)

type SourceListResponseType string

const (
	SourceListResponseTypeAlchemerWebhook     SourceListResponseType = "AlchemerWebhook"
	SourceListResponseTypeAndroidNativeAPI    SourceListResponseType = "AndroidNativeApi"
	SourceListResponseTypeBranch              SourceListResponseType = "Branch"
	SourceListResponseTypeCSharpAPI           SourceListResponseType = "CSharpApi"
	SourceListResponseTypeCalComWebhooks      SourceListResponseType = "CalComWebhooks"
	SourceListResponseTypeCalendlyWebhook     SourceListResponseType = "CalendlyWebhook"
	SourceListResponseTypeCallRail            SourceListResponseType = "CallRail"
	SourceListResponseTypeCallTrackingMetrics SourceListResponseType = "CallTrackingMetrics"
	SourceListResponseTypeDotNetAPI           SourceListResponseType = "DotNetApi"
	SourceListResponseTypeFacebookLeadAds     SourceListResponseType = "FacebookLeadAds"
	SourceListResponseTypeFlutterAPI          SourceListResponseType = "FlutterApi"
	SourceListResponseTypeFormsortWebhooks    SourceListResponseType = "FormsortWebhooks"
	SourceListResponseTypeFormstack           SourceListResponseType = "Formstack"
	SourceListResponseTypeGoLangAPI           SourceListResponseType = "GoLangApi"
	SourceListResponseTypeHTTPAPISource       SourceListResponseType = "HTTPApiSource"
	SourceListResponseTypeHealthie            SourceListResponseType = "Healthie"
	SourceListResponseTypeHeyflow             SourceListResponseType = "Heyflow"
	SourceListResponseTypeHubspotAppActions   SourceListResponseType = "HubspotAppActions"
	SourceListResponseTypeHubspotFormWebhook  SourceListResponseType = "HubspotFormWebhook"
	SourceListResponseTypeJotFormWebhooks     SourceListResponseType = "JotFormWebhooks"
	SourceListResponseTypeKotlinAPI           SourceListResponseType = "KotlinApi"
	SourceListResponseTypeLiine               SourceListResponseType = "Liine"
	SourceListResponseTypeMoonfall            SourceListResponseType = "Moonfall"
	SourceListResponseTypeNodejsAPI           SourceListResponseType = "NodejsApi"
	SourceListResponseTypePhpAPI              SourceListResponseType = "PHPApi"
	SourceListResponseTypePixelImage          SourceListResponseType = "PixelImage"
	SourceListResponseTypePythonAPI           SourceListResponseType = "PythonApi"
	SourceListResponseTypeReactNativeAPI      SourceListResponseType = "ReactNativeApi"
	SourceListResponseTypeRedirectSource      SourceListResponseType = "RedirectSource"
	SourceListResponseTypeRubyAPI             SourceListResponseType = "RubyApi"
	SourceListResponseTypeSegmentWebPlugin    SourceListResponseType = "SegmentWebPlugin"
	SourceListResponseTypeTypeformWebhooks    SourceListResponseType = "TypeformWebhooks"
	SourceListResponseTypeVonage              SourceListResponseType = "Vonage"
	SourceListResponseTypeWebSource           SourceListResponseType = "WebSource"
	SourceListResponseTypeWebhook             SourceListResponseType = "Webhook"
	SourceListResponseTypeWhatConverts        SourceListResponseType = "WhatConverts"
	SourceListResponseTypeIOsNativeAPI        SourceListResponseType = "iOSNativeApi"
)

type SourceListResponseBotControlMode string

const (
	SourceListResponseBotControlModeAllow     SourceListResponseBotControlMode = "Allow"
	SourceListResponseBotControlModeBlock     SourceListResponseBotControlMode = "Block"
	SourceListResponseBotControlModeThreshold SourceListResponseBotControlMode = "Threshold"
)

type SourceListResponseProbabilisticIdentity struct {
	Enabled            bool  `json:"enabled" api:"required"`
	MatchWindowMinutes int64 `json:"matchWindowMinutes" api:"required"`
	MaxMatchesPerIP    int64 `json:"maxMatchesPerIp" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Enabled            respjson.Field
		MatchWindowMinutes respjson.Field
		MaxMatchesPerIP    respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SourceListResponseProbabilisticIdentity) RawJSON() string { return r.JSON.raw }
func (r *SourceListResponseProbabilisticIdentity) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Derived, read-only credential state.
type SourceListResponseResolvedValues struct {
	// Keys of the secrets that hold a stored value. A nested source secret uses its
	// full path, such as `settings.clientSecret`. Secret values are masked in
	// responses. On PATCH, send the mask back unchanged to keep a secret, a new value
	// to replace it, or `null` to clear it.
	ConfiguredSecretKeys []string `json:"configuredSecretKeys" api:"required"`
	// Last-four previews for configured secrets with at least 12 printable ASCII
	// characters. An encrypted secret saved before hints were recorded has none, nor
	// does a value with whitespace; use `configuredSecretKeys` for state.
	SecretHints []SourceListResponseResolvedValuesSecretHint `json:"secretHints" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ConfiguredSecretKeys respjson.Field
		SecretHints          respjson.Field
		ExtraFields          map[string]respjson.Field
		raw                  string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SourceListResponseResolvedValues) RawJSON() string { return r.JSON.raw }
func (r *SourceListResponseResolvedValues) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SourceListResponseResolvedValuesSecretHint struct {
	// The last four characters of the stored value, after a mask.
	Hint string `json:"hint" api:"required"`
	// Secret key, as in `configuredSecretKeys`.
	Key string `json:"key" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Hint        respjson.Field
		Key         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SourceListResponseResolvedValuesSecretHint) RawJSON() string { return r.JSON.raw }
func (r *SourceListResponseResolvedValuesSecretHint) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SourceNewResponse struct {
	ID string `json:"id" api:"required"`
	// Organization id that owns this source.
	AccountID string `json:"accountId" api:"required"`
	CreatedAt string `json:"createdAt" api:"required"`
	// Whether published short-link campaign tags are forwarded to missing destination
	// UTM keys. Existing sources default to false.
	ForwardUtmToDestination bool `json:"forwardUtmToDestination" api:"required"`
	// Any of "Disabled", "Enabled".
	Status SourceNewResponseStatus `json:"status" api:"required"`
	// Any of "AlchemerWebhook", "AndroidNativeApi", "Branch", "CSharpApi",
	// "CalComWebhooks", "CalendlyWebhook", "CallRail", "CallTrackingMetrics",
	// "DotNetApi", "FacebookLeadAds", "FlutterApi", "FormsortWebhooks", "Formstack",
	// "GoLangApi", "HTTPApiSource", "Healthie", "Heyflow", "HubspotAppActions",
	// "HubspotFormWebhook", "JotFormWebhooks", "KotlinApi", "Liine", "Moonfall",
	// "NodejsApi", "PHPApi", "PixelImage", "PythonApi", "ReactNativeApi",
	// "RedirectSource", "RubyApi", "SegmentWebPlugin", "TypeformWebhooks", "Vonage",
	// "WebSource", "Webhook", "WhatConverts", "iOSNativeApi".
	Type SourceNewResponseType `json:"type" api:"required"`
	// Any of "Allow", "Block", "Threshold".
	BotControlMode        SourceNewResponseBotControlMode `json:"botControlMode" api:"nullable"`
	BotScoreThreshold     float64                         `json:"botScoreThreshold" api:"nullable"`
	ExcludeRequestContext bool                            `json:"excludeRequestContext" api:"nullable"`
	// Optional RFC-3339 expiry instant for a RedirectSource. Send null to clear it.
	ExpiresAt time.Time `json:"expiresAt" api:"nullable" format:"date-time"`
	// Organization folder this source is filed in, or `null` when unassigned. Filter
	// the list by it with `folder`.
	FolderID string `json:"folderId" api:"nullable"`
	// Whether this source exists in the currently published version. A source that is
	// not published will not accept events.
	IsPublished           bool                                   `json:"isPublished" api:"nullable"`
	Name                  string                                 `json:"name" api:"nullable"`
	ProbabilisticIdentity SourceNewResponseProbabilisticIdentity `json:"probabilisticIdentity" api:"nullable"`
	ProjectAPIKey         string                                 `json:"projectAPIKey" api:"nullable"`
	RedirectURL           string                                 `json:"redirectUrl" api:"nullable"`
	// Derived, read-only credential state.
	ResolvedValues    SourceNewResponseResolvedValues `json:"resolvedValues" api:"nullable"`
	SelectedAccountID string                          `json:"selectedAccountId" api:"nullable"`
	// Type-specific source settings. settings.dataImport contains a draft file,
	// warehouse or HTTP import definition, with transformation, schedule and
	// credential references. Account publication activates imports.
	Settings map[string]any `json:"settings" api:"nullable"`
	// Limits which domains can send events to the CDP. When set, only requests from
	// these domains are accepted for this source. Separate from experiment settings
	// `whitelistDomains`, which limits which domains can load your experiments.
	WhitelistDomains []string `json:"whitelistDomains" api:"nullable"`
	WhitelistIPs     []string `json:"whitelistIps" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                      respjson.Field
		AccountID               respjson.Field
		CreatedAt               respjson.Field
		ForwardUtmToDestination respjson.Field
		Status                  respjson.Field
		Type                    respjson.Field
		BotControlMode          respjson.Field
		BotScoreThreshold       respjson.Field
		ExcludeRequestContext   respjson.Field
		ExpiresAt               respjson.Field
		FolderID                respjson.Field
		IsPublished             respjson.Field
		Name                    respjson.Field
		ProbabilisticIdentity   respjson.Field
		ProjectAPIKey           respjson.Field
		RedirectURL             respjson.Field
		ResolvedValues          respjson.Field
		SelectedAccountID       respjson.Field
		Settings                respjson.Field
		WhitelistDomains        respjson.Field
		WhitelistIPs            respjson.Field
		ExtraFields             map[string]respjson.Field
		raw                     string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SourceNewResponse) RawJSON() string { return r.JSON.raw }
func (r *SourceNewResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SourceNewResponseStatus string

const (
	SourceNewResponseStatusDisabled SourceNewResponseStatus = "Disabled"
	SourceNewResponseStatusEnabled  SourceNewResponseStatus = "Enabled"
)

type SourceNewResponseType string

const (
	SourceNewResponseTypeAlchemerWebhook     SourceNewResponseType = "AlchemerWebhook"
	SourceNewResponseTypeAndroidNativeAPI    SourceNewResponseType = "AndroidNativeApi"
	SourceNewResponseTypeBranch              SourceNewResponseType = "Branch"
	SourceNewResponseTypeCSharpAPI           SourceNewResponseType = "CSharpApi"
	SourceNewResponseTypeCalComWebhooks      SourceNewResponseType = "CalComWebhooks"
	SourceNewResponseTypeCalendlyWebhook     SourceNewResponseType = "CalendlyWebhook"
	SourceNewResponseTypeCallRail            SourceNewResponseType = "CallRail"
	SourceNewResponseTypeCallTrackingMetrics SourceNewResponseType = "CallTrackingMetrics"
	SourceNewResponseTypeDotNetAPI           SourceNewResponseType = "DotNetApi"
	SourceNewResponseTypeFacebookLeadAds     SourceNewResponseType = "FacebookLeadAds"
	SourceNewResponseTypeFlutterAPI          SourceNewResponseType = "FlutterApi"
	SourceNewResponseTypeFormsortWebhooks    SourceNewResponseType = "FormsortWebhooks"
	SourceNewResponseTypeFormstack           SourceNewResponseType = "Formstack"
	SourceNewResponseTypeGoLangAPI           SourceNewResponseType = "GoLangApi"
	SourceNewResponseTypeHTTPAPISource       SourceNewResponseType = "HTTPApiSource"
	SourceNewResponseTypeHealthie            SourceNewResponseType = "Healthie"
	SourceNewResponseTypeHeyflow             SourceNewResponseType = "Heyflow"
	SourceNewResponseTypeHubspotAppActions   SourceNewResponseType = "HubspotAppActions"
	SourceNewResponseTypeHubspotFormWebhook  SourceNewResponseType = "HubspotFormWebhook"
	SourceNewResponseTypeJotFormWebhooks     SourceNewResponseType = "JotFormWebhooks"
	SourceNewResponseTypeKotlinAPI           SourceNewResponseType = "KotlinApi"
	SourceNewResponseTypeLiine               SourceNewResponseType = "Liine"
	SourceNewResponseTypeMoonfall            SourceNewResponseType = "Moonfall"
	SourceNewResponseTypeNodejsAPI           SourceNewResponseType = "NodejsApi"
	SourceNewResponseTypePhpAPI              SourceNewResponseType = "PHPApi"
	SourceNewResponseTypePixelImage          SourceNewResponseType = "PixelImage"
	SourceNewResponseTypePythonAPI           SourceNewResponseType = "PythonApi"
	SourceNewResponseTypeReactNativeAPI      SourceNewResponseType = "ReactNativeApi"
	SourceNewResponseTypeRedirectSource      SourceNewResponseType = "RedirectSource"
	SourceNewResponseTypeRubyAPI             SourceNewResponseType = "RubyApi"
	SourceNewResponseTypeSegmentWebPlugin    SourceNewResponseType = "SegmentWebPlugin"
	SourceNewResponseTypeTypeformWebhooks    SourceNewResponseType = "TypeformWebhooks"
	SourceNewResponseTypeVonage              SourceNewResponseType = "Vonage"
	SourceNewResponseTypeWebSource           SourceNewResponseType = "WebSource"
	SourceNewResponseTypeWebhook             SourceNewResponseType = "Webhook"
	SourceNewResponseTypeWhatConverts        SourceNewResponseType = "WhatConverts"
	SourceNewResponseTypeIOsNativeAPI        SourceNewResponseType = "iOSNativeApi"
)

type SourceNewResponseBotControlMode string

const (
	SourceNewResponseBotControlModeAllow     SourceNewResponseBotControlMode = "Allow"
	SourceNewResponseBotControlModeBlock     SourceNewResponseBotControlMode = "Block"
	SourceNewResponseBotControlModeThreshold SourceNewResponseBotControlMode = "Threshold"
)

type SourceNewResponseProbabilisticIdentity struct {
	Enabled            bool  `json:"enabled" api:"required"`
	MatchWindowMinutes int64 `json:"matchWindowMinutes" api:"required"`
	MaxMatchesPerIP    int64 `json:"maxMatchesPerIp" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Enabled            respjson.Field
		MatchWindowMinutes respjson.Field
		MaxMatchesPerIP    respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SourceNewResponseProbabilisticIdentity) RawJSON() string { return r.JSON.raw }
func (r *SourceNewResponseProbabilisticIdentity) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Derived, read-only credential state.
type SourceNewResponseResolvedValues struct {
	// Keys of the secrets that hold a stored value. A nested source secret uses its
	// full path, such as `settings.clientSecret`. Secret values are masked in
	// responses. On PATCH, send the mask back unchanged to keep a secret, a new value
	// to replace it, or `null` to clear it.
	ConfiguredSecretKeys []string `json:"configuredSecretKeys" api:"required"`
	// Last-four previews for configured secrets with at least 12 printable ASCII
	// characters. An encrypted secret saved before hints were recorded has none, nor
	// does a value with whitespace; use `configuredSecretKeys` for state.
	SecretHints []SourceNewResponseResolvedValuesSecretHint `json:"secretHints" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ConfiguredSecretKeys respjson.Field
		SecretHints          respjson.Field
		ExtraFields          map[string]respjson.Field
		raw                  string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SourceNewResponseResolvedValues) RawJSON() string { return r.JSON.raw }
func (r *SourceNewResponseResolvedValues) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SourceNewResponseResolvedValuesSecretHint struct {
	// The last four characters of the stored value, after a mask.
	Hint string `json:"hint" api:"required"`
	// Secret key, as in `configuredSecretKeys`.
	Key string `json:"key" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Hint        respjson.Field
		Key         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SourceNewResponseResolvedValuesSecretHint) RawJSON() string { return r.JSON.raw }
func (r *SourceNewResponseResolvedValuesSecretHint) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SourceGetResponse struct {
	ID string `json:"id" api:"required"`
	// Organization id that owns this source.
	AccountID string `json:"accountId" api:"required"`
	CreatedAt string `json:"createdAt" api:"required"`
	// Whether published short-link campaign tags are forwarded to missing destination
	// UTM keys. Existing sources default to false.
	ForwardUtmToDestination bool `json:"forwardUtmToDestination" api:"required"`
	// Any of "Disabled", "Enabled".
	Status SourceGetResponseStatus `json:"status" api:"required"`
	// Any of "AlchemerWebhook", "AndroidNativeApi", "Branch", "CSharpApi",
	// "CalComWebhooks", "CalendlyWebhook", "CallRail", "CallTrackingMetrics",
	// "DotNetApi", "FacebookLeadAds", "FlutterApi", "FormsortWebhooks", "Formstack",
	// "GoLangApi", "HTTPApiSource", "Healthie", "Heyflow", "HubspotAppActions",
	// "HubspotFormWebhook", "JotFormWebhooks", "KotlinApi", "Liine", "Moonfall",
	// "NodejsApi", "PHPApi", "PixelImage", "PythonApi", "ReactNativeApi",
	// "RedirectSource", "RubyApi", "SegmentWebPlugin", "TypeformWebhooks", "Vonage",
	// "WebSource", "Webhook", "WhatConverts", "iOSNativeApi".
	Type SourceGetResponseType `json:"type" api:"required"`
	// Any of "Allow", "Block", "Threshold".
	BotControlMode        SourceGetResponseBotControlMode `json:"botControlMode" api:"nullable"`
	BotScoreThreshold     float64                         `json:"botScoreThreshold" api:"nullable"`
	ExcludeRequestContext bool                            `json:"excludeRequestContext" api:"nullable"`
	// Optional RFC-3339 expiry instant for a RedirectSource. Send null to clear it.
	ExpiresAt time.Time `json:"expiresAt" api:"nullable" format:"date-time"`
	// Organization folder this source is filed in, or `null` when unassigned. Filter
	// the list by it with `folder`.
	FolderID string `json:"folderId" api:"nullable"`
	// Whether this source exists in the currently published version. A source that is
	// not published will not accept events.
	IsPublished           bool                                   `json:"isPublished" api:"nullable"`
	Name                  string                                 `json:"name" api:"nullable"`
	ProbabilisticIdentity SourceGetResponseProbabilisticIdentity `json:"probabilisticIdentity" api:"nullable"`
	ProjectAPIKey         string                                 `json:"projectAPIKey" api:"nullable"`
	RedirectURL           string                                 `json:"redirectUrl" api:"nullable"`
	// Derived, read-only credential state.
	ResolvedValues    SourceGetResponseResolvedValues `json:"resolvedValues" api:"nullable"`
	SelectedAccountID string                          `json:"selectedAccountId" api:"nullable"`
	// Type-specific source settings. settings.dataImport contains a draft file,
	// warehouse or HTTP import definition, with transformation, schedule and
	// credential references. Account publication activates imports.
	Settings map[string]any `json:"settings" api:"nullable"`
	// Limits which domains can send events to the CDP. When set, only requests from
	// these domains are accepted for this source. Separate from experiment settings
	// `whitelistDomains`, which limits which domains can load your experiments.
	WhitelistDomains []string `json:"whitelistDomains" api:"nullable"`
	WhitelistIPs     []string `json:"whitelistIps" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                      respjson.Field
		AccountID               respjson.Field
		CreatedAt               respjson.Field
		ForwardUtmToDestination respjson.Field
		Status                  respjson.Field
		Type                    respjson.Field
		BotControlMode          respjson.Field
		BotScoreThreshold       respjson.Field
		ExcludeRequestContext   respjson.Field
		ExpiresAt               respjson.Field
		FolderID                respjson.Field
		IsPublished             respjson.Field
		Name                    respjson.Field
		ProbabilisticIdentity   respjson.Field
		ProjectAPIKey           respjson.Field
		RedirectURL             respjson.Field
		ResolvedValues          respjson.Field
		SelectedAccountID       respjson.Field
		Settings                respjson.Field
		WhitelistDomains        respjson.Field
		WhitelistIPs            respjson.Field
		ExtraFields             map[string]respjson.Field
		raw                     string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SourceGetResponse) RawJSON() string { return r.JSON.raw }
func (r *SourceGetResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SourceGetResponseStatus string

const (
	SourceGetResponseStatusDisabled SourceGetResponseStatus = "Disabled"
	SourceGetResponseStatusEnabled  SourceGetResponseStatus = "Enabled"
)

type SourceGetResponseType string

const (
	SourceGetResponseTypeAlchemerWebhook     SourceGetResponseType = "AlchemerWebhook"
	SourceGetResponseTypeAndroidNativeAPI    SourceGetResponseType = "AndroidNativeApi"
	SourceGetResponseTypeBranch              SourceGetResponseType = "Branch"
	SourceGetResponseTypeCSharpAPI           SourceGetResponseType = "CSharpApi"
	SourceGetResponseTypeCalComWebhooks      SourceGetResponseType = "CalComWebhooks"
	SourceGetResponseTypeCalendlyWebhook     SourceGetResponseType = "CalendlyWebhook"
	SourceGetResponseTypeCallRail            SourceGetResponseType = "CallRail"
	SourceGetResponseTypeCallTrackingMetrics SourceGetResponseType = "CallTrackingMetrics"
	SourceGetResponseTypeDotNetAPI           SourceGetResponseType = "DotNetApi"
	SourceGetResponseTypeFacebookLeadAds     SourceGetResponseType = "FacebookLeadAds"
	SourceGetResponseTypeFlutterAPI          SourceGetResponseType = "FlutterApi"
	SourceGetResponseTypeFormsortWebhooks    SourceGetResponseType = "FormsortWebhooks"
	SourceGetResponseTypeFormstack           SourceGetResponseType = "Formstack"
	SourceGetResponseTypeGoLangAPI           SourceGetResponseType = "GoLangApi"
	SourceGetResponseTypeHTTPAPISource       SourceGetResponseType = "HTTPApiSource"
	SourceGetResponseTypeHealthie            SourceGetResponseType = "Healthie"
	SourceGetResponseTypeHeyflow             SourceGetResponseType = "Heyflow"
	SourceGetResponseTypeHubspotAppActions   SourceGetResponseType = "HubspotAppActions"
	SourceGetResponseTypeHubspotFormWebhook  SourceGetResponseType = "HubspotFormWebhook"
	SourceGetResponseTypeJotFormWebhooks     SourceGetResponseType = "JotFormWebhooks"
	SourceGetResponseTypeKotlinAPI           SourceGetResponseType = "KotlinApi"
	SourceGetResponseTypeLiine               SourceGetResponseType = "Liine"
	SourceGetResponseTypeMoonfall            SourceGetResponseType = "Moonfall"
	SourceGetResponseTypeNodejsAPI           SourceGetResponseType = "NodejsApi"
	SourceGetResponseTypePhpAPI              SourceGetResponseType = "PHPApi"
	SourceGetResponseTypePixelImage          SourceGetResponseType = "PixelImage"
	SourceGetResponseTypePythonAPI           SourceGetResponseType = "PythonApi"
	SourceGetResponseTypeReactNativeAPI      SourceGetResponseType = "ReactNativeApi"
	SourceGetResponseTypeRedirectSource      SourceGetResponseType = "RedirectSource"
	SourceGetResponseTypeRubyAPI             SourceGetResponseType = "RubyApi"
	SourceGetResponseTypeSegmentWebPlugin    SourceGetResponseType = "SegmentWebPlugin"
	SourceGetResponseTypeTypeformWebhooks    SourceGetResponseType = "TypeformWebhooks"
	SourceGetResponseTypeVonage              SourceGetResponseType = "Vonage"
	SourceGetResponseTypeWebSource           SourceGetResponseType = "WebSource"
	SourceGetResponseTypeWebhook             SourceGetResponseType = "Webhook"
	SourceGetResponseTypeWhatConverts        SourceGetResponseType = "WhatConverts"
	SourceGetResponseTypeIOsNativeAPI        SourceGetResponseType = "iOSNativeApi"
)

type SourceGetResponseBotControlMode string

const (
	SourceGetResponseBotControlModeAllow     SourceGetResponseBotControlMode = "Allow"
	SourceGetResponseBotControlModeBlock     SourceGetResponseBotControlMode = "Block"
	SourceGetResponseBotControlModeThreshold SourceGetResponseBotControlMode = "Threshold"
)

type SourceGetResponseProbabilisticIdentity struct {
	Enabled            bool  `json:"enabled" api:"required"`
	MatchWindowMinutes int64 `json:"matchWindowMinutes" api:"required"`
	MaxMatchesPerIP    int64 `json:"maxMatchesPerIp" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Enabled            respjson.Field
		MatchWindowMinutes respjson.Field
		MaxMatchesPerIP    respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SourceGetResponseProbabilisticIdentity) RawJSON() string { return r.JSON.raw }
func (r *SourceGetResponseProbabilisticIdentity) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Derived, read-only credential state.
type SourceGetResponseResolvedValues struct {
	// Keys of the secrets that hold a stored value. A nested source secret uses its
	// full path, such as `settings.clientSecret`. Secret values are masked in
	// responses. On PATCH, send the mask back unchanged to keep a secret, a new value
	// to replace it, or `null` to clear it.
	ConfiguredSecretKeys []string `json:"configuredSecretKeys" api:"required"`
	// Last-four previews for configured secrets with at least 12 printable ASCII
	// characters. An encrypted secret saved before hints were recorded has none, nor
	// does a value with whitespace; use `configuredSecretKeys` for state.
	SecretHints []SourceGetResponseResolvedValuesSecretHint `json:"secretHints" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ConfiguredSecretKeys respjson.Field
		SecretHints          respjson.Field
		ExtraFields          map[string]respjson.Field
		raw                  string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SourceGetResponseResolvedValues) RawJSON() string { return r.JSON.raw }
func (r *SourceGetResponseResolvedValues) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SourceGetResponseResolvedValuesSecretHint struct {
	// The last four characters of the stored value, after a mask.
	Hint string `json:"hint" api:"required"`
	// Secret key, as in `configuredSecretKeys`.
	Key string `json:"key" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Hint        respjson.Field
		Key         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SourceGetResponseResolvedValuesSecretHint) RawJSON() string { return r.JSON.raw }
func (r *SourceGetResponseResolvedValuesSecretHint) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SourceUpdateResponse struct {
	ID string `json:"id" api:"required"`
	// Organization id that owns this source.
	AccountID string `json:"accountId" api:"required"`
	CreatedAt string `json:"createdAt" api:"required"`
	// Whether published short-link campaign tags are forwarded to missing destination
	// UTM keys. Existing sources default to false.
	ForwardUtmToDestination bool `json:"forwardUtmToDestination" api:"required"`
	// Any of "Disabled", "Enabled".
	Status SourceUpdateResponseStatus `json:"status" api:"required"`
	// Any of "AlchemerWebhook", "AndroidNativeApi", "Branch", "CSharpApi",
	// "CalComWebhooks", "CalendlyWebhook", "CallRail", "CallTrackingMetrics",
	// "DotNetApi", "FacebookLeadAds", "FlutterApi", "FormsortWebhooks", "Formstack",
	// "GoLangApi", "HTTPApiSource", "Healthie", "Heyflow", "HubspotAppActions",
	// "HubspotFormWebhook", "JotFormWebhooks", "KotlinApi", "Liine", "Moonfall",
	// "NodejsApi", "PHPApi", "PixelImage", "PythonApi", "ReactNativeApi",
	// "RedirectSource", "RubyApi", "SegmentWebPlugin", "TypeformWebhooks", "Vonage",
	// "WebSource", "Webhook", "WhatConverts", "iOSNativeApi".
	Type SourceUpdateResponseType `json:"type" api:"required"`
	// Any of "Allow", "Block", "Threshold".
	BotControlMode        SourceUpdateResponseBotControlMode `json:"botControlMode" api:"nullable"`
	BotScoreThreshold     float64                            `json:"botScoreThreshold" api:"nullable"`
	ExcludeRequestContext bool                               `json:"excludeRequestContext" api:"nullable"`
	// Optional RFC-3339 expiry instant for a RedirectSource. Send null to clear it.
	ExpiresAt time.Time `json:"expiresAt" api:"nullable" format:"date-time"`
	// Organization folder this source is filed in, or `null` when unassigned. Filter
	// the list by it with `folder`.
	FolderID string `json:"folderId" api:"nullable"`
	// Whether this source exists in the currently published version. A source that is
	// not published will not accept events.
	IsPublished           bool                                      `json:"isPublished" api:"nullable"`
	Name                  string                                    `json:"name" api:"nullable"`
	ProbabilisticIdentity SourceUpdateResponseProbabilisticIdentity `json:"probabilisticIdentity" api:"nullable"`
	ProjectAPIKey         string                                    `json:"projectAPIKey" api:"nullable"`
	RedirectURL           string                                    `json:"redirectUrl" api:"nullable"`
	// Derived, read-only credential state.
	ResolvedValues    SourceUpdateResponseResolvedValues `json:"resolvedValues" api:"nullable"`
	SelectedAccountID string                             `json:"selectedAccountId" api:"nullable"`
	// Type-specific source settings. settings.dataImport contains a draft file,
	// warehouse or HTTP import definition, with transformation, schedule and
	// credential references. Account publication activates imports.
	Settings map[string]any `json:"settings" api:"nullable"`
	// Limits which domains can send events to the CDP. When set, only requests from
	// these domains are accepted for this source. Separate from experiment settings
	// `whitelistDomains`, which limits which domains can load your experiments.
	WhitelistDomains []string `json:"whitelistDomains" api:"nullable"`
	WhitelistIPs     []string `json:"whitelistIps" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                      respjson.Field
		AccountID               respjson.Field
		CreatedAt               respjson.Field
		ForwardUtmToDestination respjson.Field
		Status                  respjson.Field
		Type                    respjson.Field
		BotControlMode          respjson.Field
		BotScoreThreshold       respjson.Field
		ExcludeRequestContext   respjson.Field
		ExpiresAt               respjson.Field
		FolderID                respjson.Field
		IsPublished             respjson.Field
		Name                    respjson.Field
		ProbabilisticIdentity   respjson.Field
		ProjectAPIKey           respjson.Field
		RedirectURL             respjson.Field
		ResolvedValues          respjson.Field
		SelectedAccountID       respjson.Field
		Settings                respjson.Field
		WhitelistDomains        respjson.Field
		WhitelistIPs            respjson.Field
		ExtraFields             map[string]respjson.Field
		raw                     string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SourceUpdateResponse) RawJSON() string { return r.JSON.raw }
func (r *SourceUpdateResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SourceUpdateResponseStatus string

const (
	SourceUpdateResponseStatusDisabled SourceUpdateResponseStatus = "Disabled"
	SourceUpdateResponseStatusEnabled  SourceUpdateResponseStatus = "Enabled"
)

type SourceUpdateResponseType string

const (
	SourceUpdateResponseTypeAlchemerWebhook     SourceUpdateResponseType = "AlchemerWebhook"
	SourceUpdateResponseTypeAndroidNativeAPI    SourceUpdateResponseType = "AndroidNativeApi"
	SourceUpdateResponseTypeBranch              SourceUpdateResponseType = "Branch"
	SourceUpdateResponseTypeCSharpAPI           SourceUpdateResponseType = "CSharpApi"
	SourceUpdateResponseTypeCalComWebhooks      SourceUpdateResponseType = "CalComWebhooks"
	SourceUpdateResponseTypeCalendlyWebhook     SourceUpdateResponseType = "CalendlyWebhook"
	SourceUpdateResponseTypeCallRail            SourceUpdateResponseType = "CallRail"
	SourceUpdateResponseTypeCallTrackingMetrics SourceUpdateResponseType = "CallTrackingMetrics"
	SourceUpdateResponseTypeDotNetAPI           SourceUpdateResponseType = "DotNetApi"
	SourceUpdateResponseTypeFacebookLeadAds     SourceUpdateResponseType = "FacebookLeadAds"
	SourceUpdateResponseTypeFlutterAPI          SourceUpdateResponseType = "FlutterApi"
	SourceUpdateResponseTypeFormsortWebhooks    SourceUpdateResponseType = "FormsortWebhooks"
	SourceUpdateResponseTypeFormstack           SourceUpdateResponseType = "Formstack"
	SourceUpdateResponseTypeGoLangAPI           SourceUpdateResponseType = "GoLangApi"
	SourceUpdateResponseTypeHTTPAPISource       SourceUpdateResponseType = "HTTPApiSource"
	SourceUpdateResponseTypeHealthie            SourceUpdateResponseType = "Healthie"
	SourceUpdateResponseTypeHeyflow             SourceUpdateResponseType = "Heyflow"
	SourceUpdateResponseTypeHubspotAppActions   SourceUpdateResponseType = "HubspotAppActions"
	SourceUpdateResponseTypeHubspotFormWebhook  SourceUpdateResponseType = "HubspotFormWebhook"
	SourceUpdateResponseTypeJotFormWebhooks     SourceUpdateResponseType = "JotFormWebhooks"
	SourceUpdateResponseTypeKotlinAPI           SourceUpdateResponseType = "KotlinApi"
	SourceUpdateResponseTypeLiine               SourceUpdateResponseType = "Liine"
	SourceUpdateResponseTypeMoonfall            SourceUpdateResponseType = "Moonfall"
	SourceUpdateResponseTypeNodejsAPI           SourceUpdateResponseType = "NodejsApi"
	SourceUpdateResponseTypePhpAPI              SourceUpdateResponseType = "PHPApi"
	SourceUpdateResponseTypePixelImage          SourceUpdateResponseType = "PixelImage"
	SourceUpdateResponseTypePythonAPI           SourceUpdateResponseType = "PythonApi"
	SourceUpdateResponseTypeReactNativeAPI      SourceUpdateResponseType = "ReactNativeApi"
	SourceUpdateResponseTypeRedirectSource      SourceUpdateResponseType = "RedirectSource"
	SourceUpdateResponseTypeRubyAPI             SourceUpdateResponseType = "RubyApi"
	SourceUpdateResponseTypeSegmentWebPlugin    SourceUpdateResponseType = "SegmentWebPlugin"
	SourceUpdateResponseTypeTypeformWebhooks    SourceUpdateResponseType = "TypeformWebhooks"
	SourceUpdateResponseTypeVonage              SourceUpdateResponseType = "Vonage"
	SourceUpdateResponseTypeWebSource           SourceUpdateResponseType = "WebSource"
	SourceUpdateResponseTypeWebhook             SourceUpdateResponseType = "Webhook"
	SourceUpdateResponseTypeWhatConverts        SourceUpdateResponseType = "WhatConverts"
	SourceUpdateResponseTypeIOsNativeAPI        SourceUpdateResponseType = "iOSNativeApi"
)

type SourceUpdateResponseBotControlMode string

const (
	SourceUpdateResponseBotControlModeAllow     SourceUpdateResponseBotControlMode = "Allow"
	SourceUpdateResponseBotControlModeBlock     SourceUpdateResponseBotControlMode = "Block"
	SourceUpdateResponseBotControlModeThreshold SourceUpdateResponseBotControlMode = "Threshold"
)

type SourceUpdateResponseProbabilisticIdentity struct {
	Enabled            bool  `json:"enabled" api:"required"`
	MatchWindowMinutes int64 `json:"matchWindowMinutes" api:"required"`
	MaxMatchesPerIP    int64 `json:"maxMatchesPerIp" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Enabled            respjson.Field
		MatchWindowMinutes respjson.Field
		MaxMatchesPerIP    respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SourceUpdateResponseProbabilisticIdentity) RawJSON() string { return r.JSON.raw }
func (r *SourceUpdateResponseProbabilisticIdentity) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Derived, read-only credential state.
type SourceUpdateResponseResolvedValues struct {
	// Keys of the secrets that hold a stored value. A nested source secret uses its
	// full path, such as `settings.clientSecret`. Secret values are masked in
	// responses. On PATCH, send the mask back unchanged to keep a secret, a new value
	// to replace it, or `null` to clear it.
	ConfiguredSecretKeys []string `json:"configuredSecretKeys" api:"required"`
	// Last-four previews for configured secrets with at least 12 printable ASCII
	// characters. An encrypted secret saved before hints were recorded has none, nor
	// does a value with whitespace; use `configuredSecretKeys` for state.
	SecretHints []SourceUpdateResponseResolvedValuesSecretHint `json:"secretHints" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ConfiguredSecretKeys respjson.Field
		SecretHints          respjson.Field
		ExtraFields          map[string]respjson.Field
		raw                  string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SourceUpdateResponseResolvedValues) RawJSON() string { return r.JSON.raw }
func (r *SourceUpdateResponseResolvedValues) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SourceUpdateResponseResolvedValuesSecretHint struct {
	// The last four characters of the stored value, after a mask.
	Hint string `json:"hint" api:"required"`
	// Secret key, as in `configuredSecretKeys`.
	Key string `json:"key" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Hint        respjson.Field
		Key         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SourceUpdateResponseResolvedValuesSecretHint) RawJSON() string { return r.JSON.raw }
func (r *SourceUpdateResponseResolvedValuesSecretHint) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SourceDeleteResponse struct {
	// Any of true.
	Deleted bool `json:"deleted" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Deleted     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SourceDeleteResponse) RawJSON() string { return r.JSON.raw }
func (r *SourceDeleteResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// SourceTokensResponseUnion contains all possible properties and values from
// [SourceTokensResponseObject], [SourceTokensResponseObject2].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type SourceTokensResponseUnion struct {
	Token string `json:"token"`
	// This field is from variant [SourceTokensResponseObject].
	CustomDomain string `json:"customDomain"`
	// This field is from variant [SourceTokensResponseObject].
	InstallScript string `json:"installScript"`
	SourceType    string `json:"sourceType"`
	// This field is from variant [SourceTokensResponseObject].
	TestInstallScript string `json:"testInstallScript"`
	TestToken         string `json:"testToken"`
	// This field is from variant [SourceTokensResponseObject2].
	IngestURL string `json:"ingestUrl"`
	// This field is from variant [SourceTokensResponseObject2].
	SampleCurl string `json:"sampleCurl"`
	// This field is from variant [SourceTokensResponseObject2].
	TestIngestURL string `json:"testIngestUrl"`
	JSON          struct {
		Token             respjson.Field
		CustomDomain      respjson.Field
		InstallScript     respjson.Field
		SourceType        respjson.Field
		TestInstallScript respjson.Field
		TestToken         respjson.Field
		IngestURL         respjson.Field
		SampleCurl        respjson.Field
		TestIngestURL     respjson.Field
		raw               string
	} `json:"-"`
}

func (u SourceTokensResponseUnion) AsSourceTokensResponseObject() (v SourceTokensResponseObject) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u SourceTokensResponseUnion) AsSourceTokensResponseObject2() (v SourceTokensResponseObject2) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u SourceTokensResponseUnion) RawJSON() string { return u.JSON.raw }

func (r *SourceTokensResponseUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SourceTokensResponseObject struct {
	// Install token for the source.
	Token string `json:"token" api:"required"`
	// Custom domain the install scripts load from, or null when they load from the
	// Ours CDN.
	CustomDomain string `json:"customDomain" api:"required"`
	// Ready-to-paste install snippet for the production token, including linked
	// runtime tokens for supported modules.
	InstallScript string `json:"installScript" api:"required"`
	// Discriminator: this is a pixel/web source.
	//
	// Any of "pixel".
	SourceType string `json:"sourceType" api:"required"`
	// Ready-to-paste install snippet for the test token, suitable for validation
	// before a live install.
	TestInstallScript string `json:"testInstallScript" api:"required"`
	// Test-mode token derived from `token`.
	TestToken string `json:"testToken" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Token             respjson.Field
		CustomDomain      respjson.Field
		InstallScript     respjson.Field
		SourceType        respjson.Field
		TestInstallScript respjson.Field
		TestToken         respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SourceTokensResponseObject) RawJSON() string { return r.JSON.raw }
func (r *SourceTokensResponseObject) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SourceTokensResponseObject2 struct {
	// Ingest token embedded in the webhook URL path.
	Token string `json:"token" api:"required"`
	// Production ingest URL for the webhook source.
	IngestURL string `json:"ingestUrl" api:"required"`
	// Example curl command showing how to POST a sample event to the ingest URL. Copy
	// and run to verify connectivity.
	SampleCurl string `json:"sampleCurl" api:"required"`
	// Discriminator: this is a webhook source.
	//
	// Any of "webhook".
	SourceType string `json:"sourceType" api:"required"`
	// Test-mode ingest URL.
	TestIngestURL string `json:"testIngestUrl" api:"required"`
	// Test-mode ingest token derived from `token`.
	TestToken string `json:"testToken" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Token         respjson.Field
		IngestURL     respjson.Field
		SampleCurl    respjson.Field
		SourceType    respjson.Field
		TestIngestURL respjson.Field
		TestToken     respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SourceTokensResponseObject2) RawJSON() string { return r.JSON.raw }
func (r *SourceTokensResponseObject2) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SourceListParams struct {
	// Maximum number of sources to return. Defaults to 25; values below 1 are clamped
	// to 1 and values above 200 are clamped to 200.
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// Opaque pagination cursor from pagination.nextCursor in the previous response. Do
	// not decode or modify it. Malformed cursors return 400 Bad Request.
	Cursor param.Opt[string] `query:"cursor,omitzero" json:"-"`
	// Case-insensitive substring filter on the source name.
	NameContains param.Opt[string] `query:"nameContains,omitzero" json:"-"`
	// Optional case-insensitive text search matched against source name, type, ID,
	// allowed domains, connected account, and redirect host.
	Search param.Opt[string] `query:"search,omitzero" json:"-"`
	// Exclude redirects with a short-link design. Defaults to false.
	ExcludeShortLinks SourceListParamsExcludeShortLinksUnion `query:"excludeShortLinks,omitzero" json:"-"`
	// Optional folder filter: a folder ID lists only the sources in that folder, and
	// `__unassigned` lists the sources in no folder. Empty values apply no filter.
	Folder SourceListParamsFolder `query:"folder,omitzero" json:"-"`
	// Filter by source status.
	//
	// Any of "Disabled", "Enabled".
	Status SourceListParamsStatus `query:"status,omitzero" json:"-"`
	// Filter by source type.
	//
	// Any of "AlchemerWebhook", "AndroidNativeApi", "Branch", "CSharpApi",
	// "CalComWebhooks", "CalendlyWebhook", "CallRail", "CallTrackingMetrics",
	// "DotNetApi", "FacebookLeadAds", "FlutterApi", "FormsortWebhooks", "Formstack",
	// "GoLangApi", "HTTPApiSource", "Healthie", "Heyflow", "HubspotAppActions",
	// "HubspotFormWebhook", "JotFormWebhooks", "KotlinApi", "Liine", "Moonfall",
	// "NodejsApi", "PHPApi", "PixelImage", "PythonApi", "ReactNativeApi",
	// "RedirectSource", "RubyApi", "SegmentWebPlugin", "TypeformWebhooks", "Vonage",
	// "WebSource", "Webhook", "WhatConverts", "iOSNativeApi".
	Type SourceListParamsType `query:"type,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [SourceListParams]'s query parameters as `url.Values`.
func (r SourceListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type SourceListParamsExcludeShortLinksUnion struct {
	OfBool param.Opt[bool] `query:",omitzero,inline"`
	// Check if union is this variant with
	// !param.IsOmitted(union.OfSourceListsExcludeShortLinksString)
	OfSourceListsExcludeShortLinksString param.Opt[string] `query:",omitzero,inline"`
	paramUnion
}

type SourceListParamsExcludeShortLinksString string

const (
	SourceListParamsExcludeShortLinksStringTrue  SourceListParamsExcludeShortLinksString = "true"
	SourceListParamsExcludeShortLinksStringFalse SourceListParamsExcludeShortLinksString = "false"
)

// Optional folder filter: a folder ID lists only the sources in that folder, and
// `__unassigned` lists the sources in no folder. Empty values apply no filter.
type SourceListParamsFolder string

const (
	SourceListParamsFolder_Unassigned SourceListParamsFolder = "__unassigned"
	SourceListParamsFolderEmpty       SourceListParamsFolder = ""
)

// Filter by source status.
type SourceListParamsStatus string

const (
	SourceListParamsStatusDisabled SourceListParamsStatus = "Disabled"
	SourceListParamsStatusEnabled  SourceListParamsStatus = "Enabled"
)

// Filter by source type.
type SourceListParamsType string

const (
	SourceListParamsTypeAlchemerWebhook     SourceListParamsType = "AlchemerWebhook"
	SourceListParamsTypeAndroidNativeAPI    SourceListParamsType = "AndroidNativeApi"
	SourceListParamsTypeBranch              SourceListParamsType = "Branch"
	SourceListParamsTypeCSharpAPI           SourceListParamsType = "CSharpApi"
	SourceListParamsTypeCalComWebhooks      SourceListParamsType = "CalComWebhooks"
	SourceListParamsTypeCalendlyWebhook     SourceListParamsType = "CalendlyWebhook"
	SourceListParamsTypeCallRail            SourceListParamsType = "CallRail"
	SourceListParamsTypeCallTrackingMetrics SourceListParamsType = "CallTrackingMetrics"
	SourceListParamsTypeDotNetAPI           SourceListParamsType = "DotNetApi"
	SourceListParamsTypeFacebookLeadAds     SourceListParamsType = "FacebookLeadAds"
	SourceListParamsTypeFlutterAPI          SourceListParamsType = "FlutterApi"
	SourceListParamsTypeFormsortWebhooks    SourceListParamsType = "FormsortWebhooks"
	SourceListParamsTypeFormstack           SourceListParamsType = "Formstack"
	SourceListParamsTypeGoLangAPI           SourceListParamsType = "GoLangApi"
	SourceListParamsTypeHTTPAPISource       SourceListParamsType = "HTTPApiSource"
	SourceListParamsTypeHealthie            SourceListParamsType = "Healthie"
	SourceListParamsTypeHeyflow             SourceListParamsType = "Heyflow"
	SourceListParamsTypeHubspotAppActions   SourceListParamsType = "HubspotAppActions"
	SourceListParamsTypeHubspotFormWebhook  SourceListParamsType = "HubspotFormWebhook"
	SourceListParamsTypeJotFormWebhooks     SourceListParamsType = "JotFormWebhooks"
	SourceListParamsTypeKotlinAPI           SourceListParamsType = "KotlinApi"
	SourceListParamsTypeLiine               SourceListParamsType = "Liine"
	SourceListParamsTypeMoonfall            SourceListParamsType = "Moonfall"
	SourceListParamsTypeNodejsAPI           SourceListParamsType = "NodejsApi"
	SourceListParamsTypePhpAPI              SourceListParamsType = "PHPApi"
	SourceListParamsTypePixelImage          SourceListParamsType = "PixelImage"
	SourceListParamsTypePythonAPI           SourceListParamsType = "PythonApi"
	SourceListParamsTypeReactNativeAPI      SourceListParamsType = "ReactNativeApi"
	SourceListParamsTypeRedirectSource      SourceListParamsType = "RedirectSource"
	SourceListParamsTypeRubyAPI             SourceListParamsType = "RubyApi"
	SourceListParamsTypeSegmentWebPlugin    SourceListParamsType = "SegmentWebPlugin"
	SourceListParamsTypeTypeformWebhooks    SourceListParamsType = "TypeformWebhooks"
	SourceListParamsTypeVonage              SourceListParamsType = "Vonage"
	SourceListParamsTypeWebSource           SourceListParamsType = "WebSource"
	SourceListParamsTypeWebhook             SourceListParamsType = "Webhook"
	SourceListParamsTypeWhatConverts        SourceListParamsType = "WhatConverts"
	SourceListParamsTypeIOsNativeAPI        SourceListParamsType = "iOSNativeApi"
)

type SourceNewParams struct {
	// Any of "AlchemerWebhook", "AndroidNativeApi", "Branch", "CSharpApi",
	// "CalComWebhooks", "CalendlyWebhook", "CallRail", "CallTrackingMetrics",
	// "DotNetApi", "FacebookLeadAds", "FlutterApi", "FormsortWebhooks", "Formstack",
	// "GoLangApi", "HTTPApiSource", "Healthie", "Heyflow", "HubspotAppActions",
	// "HubspotFormWebhook", "JotFormWebhooks", "KotlinApi", "Liine", "Moonfall",
	// "NodejsApi", "PHPApi", "PixelImage", "PythonApi", "ReactNativeApi",
	// "RedirectSource", "RubyApi", "SegmentWebPlugin", "TypeformWebhooks", "Vonage",
	// "WebSource", "Webhook", "WhatConverts", "iOSNativeApi".
	Type SourceNewParamsType `json:"type,omitzero" api:"required"`
	Name param.Opt[string]   `json:"name,omitzero"`
	// Destination URL for a RedirectSource (short link). Ignored by other source
	// types. Must be a valid http(s) URL.
	RedirectURL param.Opt[string] `json:"redirectUrl,omitzero" format:"uri"`
	paramObj
}

func (r SourceNewParams) MarshalJSON() (data []byte, err error) {
	type shadow SourceNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SourceNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SourceNewParamsType string

const (
	SourceNewParamsTypeAlchemerWebhook     SourceNewParamsType = "AlchemerWebhook"
	SourceNewParamsTypeAndroidNativeAPI    SourceNewParamsType = "AndroidNativeApi"
	SourceNewParamsTypeBranch              SourceNewParamsType = "Branch"
	SourceNewParamsTypeCSharpAPI           SourceNewParamsType = "CSharpApi"
	SourceNewParamsTypeCalComWebhooks      SourceNewParamsType = "CalComWebhooks"
	SourceNewParamsTypeCalendlyWebhook     SourceNewParamsType = "CalendlyWebhook"
	SourceNewParamsTypeCallRail            SourceNewParamsType = "CallRail"
	SourceNewParamsTypeCallTrackingMetrics SourceNewParamsType = "CallTrackingMetrics"
	SourceNewParamsTypeDotNetAPI           SourceNewParamsType = "DotNetApi"
	SourceNewParamsTypeFacebookLeadAds     SourceNewParamsType = "FacebookLeadAds"
	SourceNewParamsTypeFlutterAPI          SourceNewParamsType = "FlutterApi"
	SourceNewParamsTypeFormsortWebhooks    SourceNewParamsType = "FormsortWebhooks"
	SourceNewParamsTypeFormstack           SourceNewParamsType = "Formstack"
	SourceNewParamsTypeGoLangAPI           SourceNewParamsType = "GoLangApi"
	SourceNewParamsTypeHTTPAPISource       SourceNewParamsType = "HTTPApiSource"
	SourceNewParamsTypeHealthie            SourceNewParamsType = "Healthie"
	SourceNewParamsTypeHeyflow             SourceNewParamsType = "Heyflow"
	SourceNewParamsTypeHubspotAppActions   SourceNewParamsType = "HubspotAppActions"
	SourceNewParamsTypeHubspotFormWebhook  SourceNewParamsType = "HubspotFormWebhook"
	SourceNewParamsTypeJotFormWebhooks     SourceNewParamsType = "JotFormWebhooks"
	SourceNewParamsTypeKotlinAPI           SourceNewParamsType = "KotlinApi"
	SourceNewParamsTypeLiine               SourceNewParamsType = "Liine"
	SourceNewParamsTypeMoonfall            SourceNewParamsType = "Moonfall"
	SourceNewParamsTypeNodejsAPI           SourceNewParamsType = "NodejsApi"
	SourceNewParamsTypePhpAPI              SourceNewParamsType = "PHPApi"
	SourceNewParamsTypePixelImage          SourceNewParamsType = "PixelImage"
	SourceNewParamsTypePythonAPI           SourceNewParamsType = "PythonApi"
	SourceNewParamsTypeReactNativeAPI      SourceNewParamsType = "ReactNativeApi"
	SourceNewParamsTypeRedirectSource      SourceNewParamsType = "RedirectSource"
	SourceNewParamsTypeRubyAPI             SourceNewParamsType = "RubyApi"
	SourceNewParamsTypeSegmentWebPlugin    SourceNewParamsType = "SegmentWebPlugin"
	SourceNewParamsTypeTypeformWebhooks    SourceNewParamsType = "TypeformWebhooks"
	SourceNewParamsTypeVonage              SourceNewParamsType = "Vonage"
	SourceNewParamsTypeWebSource           SourceNewParamsType = "WebSource"
	SourceNewParamsTypeWebhook             SourceNewParamsType = "Webhook"
	SourceNewParamsTypeWhatConverts        SourceNewParamsType = "WhatConverts"
	SourceNewParamsTypeIOsNativeAPI        SourceNewParamsType = "iOSNativeApi"
)

type SourceUpdateParams struct {
	BotScoreThreshold     param.Opt[float64] `json:"botScoreThreshold,omitzero"`
	ExcludeRequestContext param.Opt[bool]    `json:"excludeRequestContext,omitzero"`
	// Optional RFC-3339 expiry instant for a RedirectSource. Send null to clear it.
	ExpiresAt         param.Opt[time.Time] `json:"expiresAt,omitzero" format:"date-time"`
	Name              param.Opt[string]    `json:"name,omitzero"`
	ProjectAPIKey     param.Opt[string]    `json:"projectAPIKey,omitzero"`
	RedirectURL       param.Opt[string]    `json:"redirectUrl,omitzero" format:"uri"`
	SelectedAccountID param.Opt[string]    `json:"selectedAccountId,omitzero"`
	// Any of "Allow", "Block", "Threshold".
	BotControlMode        SourceUpdateParamsBotControlMode        `json:"botControlMode,omitzero"`
	ProbabilisticIdentity SourceUpdateParamsProbabilisticIdentity `json:"probabilisticIdentity,omitzero"`
	// Type-specific source settings. Omitted keys remain unchanged; null clears all
	// settings. settings.dataImport configures an import on an HTTP API source; null
	// clears just that definition. Publish the source to activate import changes.
	Settings map[string]any `json:"settings,omitzero"`
	// Any of "Disabled", "Enabled".
	Status           SourceUpdateParamsStatus `json:"status,omitzero"`
	WhitelistDomains []string                 `json:"whitelistDomains,omitzero"`
	WhitelistIPs     []string                 `json:"whitelistIps,omitzero"`
	paramObj
}

func (r SourceUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow SourceUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SourceUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r SourceUpdateParams) Format(f fmt.State, verb rune) {
	redact.WriteParams(f, r)
}

type SourceUpdateParamsBotControlMode string

const (
	SourceUpdateParamsBotControlModeAllow     SourceUpdateParamsBotControlMode = "Allow"
	SourceUpdateParamsBotControlModeBlock     SourceUpdateParamsBotControlMode = "Block"
	SourceUpdateParamsBotControlModeThreshold SourceUpdateParamsBotControlMode = "Threshold"
)

// The property Enabled is required.
type SourceUpdateParamsProbabilisticIdentity struct {
	Enabled            bool             `json:"enabled" api:"required"`
	MatchWindowMinutes param.Opt[int64] `json:"matchWindowMinutes,omitzero"`
	MaxMatchesPerIP    param.Opt[int64] `json:"maxMatchesPerIp,omitzero"`
	paramObj
}

func (r SourceUpdateParamsProbabilisticIdentity) MarshalJSON() (data []byte, err error) {
	type shadow SourceUpdateParamsProbabilisticIdentity
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SourceUpdateParamsProbabilisticIdentity) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SourceUpdateParamsStatus string

const (
	SourceUpdateParamsStatusDisabled SourceUpdateParamsStatus = "Disabled"
	SourceUpdateParamsStatusEnabled  SourceUpdateParamsStatus = "Enabled"
)

type SourceTokensParams struct {
	// Custom domain a pixel source's install scripts load from. Omit it to use the
	// account's first ready custom domain, or the Ours CDN when none is ready. Send an
	// empty string to use the Ours CDN, or a ready domain from the custom domain setup
	// to use that one; any other domain is a 400. Webhook sources ignore it.
	CustomDomain param.Opt[string] `query:"customDomain,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [SourceTokensParams]'s query parameters as `url.Values`.
func (r SourceTokensParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
