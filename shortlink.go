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
	"github.com/with-ours/platform-sdk-go/v2/internal/apiquery"
	"github.com/with-ours/platform-sdk-go/v2/internal/requestconfig"
	"github.com/with-ours/platform-sdk-go/v2/option"
	"github.com/with-ours/platform-sdk-go/v2/packages/pagination"
	"github.com/with-ours/platform-sdk-go/v2/packages/param"
	"github.com/with-ours/platform-sdk-go/v2/packages/respjson"
)

// ShortLinkService contains methods and other services that help with interacting
// with the ours-privacy-platform API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewShortLinkService] method instead.
type ShortLinkService struct {
	Options []option.RequestOption
}

// NewShortLinkService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewShortLinkService(opts ...option.RequestOption) (r ShortLinkService) {
	r = ShortLinkService{}
	r.Options = opts
	return
}

// List links managed through Short Links for this account, newest first unless
// `sort` says otherwise. Ordinary Redirect Tracking sources and legacy links
// without a saved short-link design are excluded. Supports cursor pagination and
// optional `status`, `nameContains`, and `search` filters. Search matches names,
// destinations, and codes. Each entity bundles the destination URL, code, path
// format, and QR/campaign design. Requires API-key scope or current OAuth user
// permission: source:list
func (r *ShortLinkService) List(ctx context.Context, query ShortLinkListParams, opts ...option.RequestOption) (res *pagination.Cursor[ShortLinkListResponse], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "rest/v1/short-links"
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

// List links managed through Short Links for this account, newest first unless
// `sort` says otherwise. Ordinary Redirect Tracking sources and legacy links
// without a saved short-link design are excluded. Supports cursor pagination and
// optional `status`, `nameContains`, and `search` filters. Search matches names,
// destinations, and codes. Each entity bundles the destination URL, code, path
// format, and QR/campaign design. Requires API-key scope or current OAuth user
// permission: source:list
func (r *ShortLinkService) ListAutoPaging(ctx context.Context, query ShortLinkListParams, opts ...option.RequestOption) *pagination.CursorAutoPager[ShortLinkListResponse] {
	return pagination.NewCursorAutoPager(r.List(ctx, query, opts...))
}

// Create a short link (QR code / redirect) with its destination, campaign tags,
// and QR styling in a single call. Send `code` to choose the public code, or omit
// it to get a generated one. All body fields are optional: send `{}` to create an
// unconfigured link and fill it in later with PATCH. A new short link redirects
// once it is published: send its id in `includeSources` to
// `POST /rest/v1/versions`, which publishes only that link and leaves other drafts
// alone. To create many links, use `POST /rest/v1/short-links/batch`. Requires
// API-key scope or current OAuth user permission: source:create
func (r *ShortLinkService) New(ctx context.Context, body ShortLinkNewParams, opts ...option.RequestOption) (res *ShortLinkNewResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "rest/v1/short-links"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Fetch a single short link by id, including its destination, code, composed
// `shortUrl`, and QR/campaign design. Returns 404 when no short link matches the
// id or it belongs to a different account. Requires API-key scope or current OAuth
// user permission: source:view
func (r *ShortLinkService) Get(ctx context.Context, id string, opts ...option.RequestOption) (res *ShortLinkGetResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/short-links/%s", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Partially update a short link. Only the fields you send are changed; omitted
// fields are unchanged. Send explicit `null` to clear `redirectUrl` or
// `expiresAt`. The `utm` and `qr` objects are replaced wholesale when sent. `code`
// can change only until the link is first published. Changes take effect after
// publishing: send the link id in `includeSources` to `POST /rest/v1/versions`.
// Returns the full short link entity after the update. Requires API-key scope or
// current OAuth user permission: source:update
func (r *ShortLinkService) Update(ctx context.Context, id string, body ShortLinkUpdateParams, opts ...option.RequestOption) (res *ShortLinkUpdateResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/short-links/%s", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, body, &res, opts...)
	return res, err
}

// Delete a short link and its QR/campaign design. After deletion the short URL
// stops resolving on the next publish. Requires API-key scope or current OAuth
// user permission: source:delete
func (r *ShortLinkService) Delete(ctx context.Context, id string, opts ...option.RequestOption) (res *ShortLinkDeleteResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/short-links/%s", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &res, opts...)
	return res, err
}

// Create up to 200 short links in one call. Each link succeeds or fails on its
// own, so a 200 response can include failures: check `failedCount`, then read
// `error` on each result. A malformed link returns 400 and creates nothing. Give
// each link its own `code` if you may retry: a link that already exists then fails
// with `SHORT_LINK_CODE_TAKEN` instead of being created twice. New links redirect
// once published: send the created ids in `includeSources` to
// `POST /rest/v1/versions`, which publishes only those links and leaves other
// drafts alone. Requires API-key scope or current OAuth user permission:
// source:create
func (r *ShortLinkService) Batch(ctx context.Context, body ShortLinkBatchParams, opts ...option.RequestOption) (res *ShortLinkBatchResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "rest/v1/short-links/batch"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Duplicate a short link with its campaign tags and QR styling. The copy starts
// disabled with a new code. Requires permission to view the original and create a
// source. Requires API-key scope or current OAuth user permission: source:create,
// source:view
func (r *ShortLinkService) Clone(ctx context.Context, id string, opts ...option.RequestOption) (res *ShortLinkCloneResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/short-links/%s/clone", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

// Aggregate click analytics across every short link that shares a campaign tag
// (`utm.campaign`), in the same shape as `GET /rest/v1/short-links/{id}/results`.
// A campaign with no clicks in the window returns zeros. Requires the
// `shortlink:reporting` scope. Requires API-key scope or current OAuth user
// permission: shortlink:reporting
func (r *ShortLinkService) CampaignResults(ctx context.Context, query ShortLinkCampaignResultsParams, opts ...option.RequestOption) (res *ShortLinkCampaignResultsResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "rest/v1/short-links/campaign-results"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Aggregate click analytics for a short link over a date window: total and unique
// clicks, a time series (daily or hourly), and breakdowns by country, city, and
// device. QR scans are counted as clicks. Pass `from`/`to` as UTC calendar days
// (`YYYY-MM-DD`); set `granularity=HOURLY` for hourly buckets and
// `excludeBots=false` to include bot traffic. Requires the `shortlink:reporting`
// scope, which is gated separately because analytics data is PHI-bearing. Requires
// API-key scope or current OAuth user permission: shortlink:reporting
func (r *ShortLinkService) Results(ctx context.Context, id string, query ShortLinkResultsParams, opts ...option.RequestOption) (res *ShortLinkResultsResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/short-links/%s/results", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

type ShortLinkListResponse struct {
	ID string `json:"id" api:"required"`
	// Organization id that owns this short link.
	AccountID string `json:"accountId" api:"required"`
	CreatedAt string `json:"createdAt" api:"required"`
	// Whether saved published design campaign tags are added to the destination when
	// enabled. Existing destination UTMs stay unchanged. Defaults to true for new
	// short links and false for existing links without a stored setting.
	ForwardUtmToDestination bool `json:"forwardUtmToDestination" api:"required"`
	// Short link status. A disabled link does not redirect.
	//
	// Any of "Disabled", "Enabled".
	Status ShortLinkListResponseStatus `json:"status" api:"required"`
	// When the link stops redirecting, as an RFC 3339 timestamp. Changes take effect
	// after publishing.
	ExpiresAt time.Time `json:"expiresAt" api:"nullable" format:"date-time"`
	// Whether the code was chosen by a caller instead of generated.
	HasCustomShortLinkCode bool `json:"hasCustomShortLinkCode" api:"nullable"`
	// Whether this short link exists in the currently published version. An
	// unpublished short link does not redirect.
	IsPublished bool   `json:"isPublished" api:"nullable"`
	Name        string `json:"name" api:"nullable"`
	// The short code in the public URL (`/r/{pixel}` for new links).
	Pixel string `json:"pixel" api:"nullable"`
	// The destination URL this short link redirects to.
	RedirectURL string `json:"redirectUrl" api:"nullable"`
	// The public code embedded in the short-link URL.
	ShortLinkCode string `json:"shortLinkCode" api:"nullable"`
	// QR styling and campaign tags. New links include an empty design; legacy
	// redirects may return null.
	ShortLinkDesign ShortLinkListResponseShortLinkDesign `json:"shortLinkDesign" api:"nullable"`
	// The public short-link URL that the QR encodes and callers share. New links use
	// `/r/{pixel}`. Also resolves on branded custom domains configured for the
	// account.
	ShortURL string `json:"shortUrl" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                      respjson.Field
		AccountID               respjson.Field
		CreatedAt               respjson.Field
		ForwardUtmToDestination respjson.Field
		Status                  respjson.Field
		ExpiresAt               respjson.Field
		HasCustomShortLinkCode  respjson.Field
		IsPublished             respjson.Field
		Name                    respjson.Field
		Pixel                   respjson.Field
		RedirectURL             respjson.Field
		ShortLinkCode           respjson.Field
		ShortLinkDesign         respjson.Field
		ShortURL                respjson.Field
		ExtraFields             map[string]respjson.Field
		raw                     string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ShortLinkListResponse) RawJSON() string { return r.JSON.raw }
func (r *ShortLinkListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Short link status. A disabled link does not redirect.
type ShortLinkListResponseStatus string

const (
	ShortLinkListResponseStatusDisabled ShortLinkListResponseStatus = "Disabled"
	ShortLinkListResponseStatusEnabled  ShortLinkListResponseStatus = "Enabled"
)

// QR styling and campaign tags. New links include an empty design; legacy
// redirects may return null.
type ShortLinkListResponseShortLinkDesign struct {
	Qr  ShortLinkListResponseShortLinkDesignQr  `json:"qr" api:"nullable"`
	Utm ShortLinkListResponseShortLinkDesignUtm `json:"utm" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Qr          respjson.Field
		Utm         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ShortLinkListResponseShortLinkDesign) RawJSON() string { return r.JSON.raw }
func (r *ShortLinkListResponseShortLinkDesign) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ShortLinkListResponseShortLinkDesignQr struct {
	// Background color.
	BgColor string `json:"bgColor" api:"nullable"`
	// Finder (corner) dot shape.
	CornerDotStyle string `json:"cornerDotStyle" api:"nullable"`
	// Finder (corner) square shape.
	CornerSquareStyle string `json:"cornerSquareStyle" api:"nullable"`
	// Module shape.
	DotStyle string `json:"dotStyle" api:"nullable"`
	// Foreground (module) color.
	FgColor string `json:"fgColor" api:"nullable"`
	// Download frame.
	FrameShape string `json:"frameShape" api:"nullable"`
	// A two-stop gradient fill for the QR modules.
	Gradient ShortLinkListResponseShortLinkDesignQrGradient `json:"gradient" api:"nullable"`
	// Base64 data URL of a centered logo overlay.
	Logo string `json:"logo" api:"nullable"`
	// Logo size as a fraction of the QR (0 to 0.4).
	LogoSizeRatio float64 `json:"logoSizeRatio" api:"nullable"`
	// The selected preset theme id.
	Theme string `json:"theme" api:"nullable"`
	// When true, the background is exported transparent.
	TransparentBackground bool `json:"transparentBackground" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		BgColor               respjson.Field
		CornerDotStyle        respjson.Field
		CornerSquareStyle     respjson.Field
		DotStyle              respjson.Field
		FgColor               respjson.Field
		FrameShape            respjson.Field
		Gradient              respjson.Field
		Logo                  respjson.Field
		LogoSizeRatio         respjson.Field
		Theme                 respjson.Field
		TransparentBackground respjson.Field
		ExtraFields           map[string]respjson.Field
		raw                   string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ShortLinkListResponseShortLinkDesignQr) RawJSON() string { return r.JSON.raw }
func (r *ShortLinkListResponseShortLinkDesignQr) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A two-stop gradient fill for the QR modules.
type ShortLinkListResponseShortLinkDesignQrGradient struct {
	// Gradient end color.
	EndColor string `json:"endColor" api:"required"`
	// Gradient start color.
	StartColor string `json:"startColor" api:"required"`
	// Gradient type: `linear` or `radial`.
	Type string `json:"type" api:"required"`
	// Rotation in radians (linear gradients only).
	Rotation float64 `json:"rotation" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		EndColor    respjson.Field
		StartColor  respjson.Field
		Type        respjson.Field
		Rotation    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ShortLinkListResponseShortLinkDesignQrGradient) RawJSON() string { return r.JSON.raw }
func (r *ShortLinkListResponseShortLinkDesignQrGradient) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ShortLinkListResponseShortLinkDesignUtm struct {
	// The `utm_campaign` value recorded for the link.
	Campaign string `json:"campaign" api:"nullable"`
	// The `utm_content` value.
	Content string `json:"content" api:"nullable"`
	// The `utm_medium` value.
	Medium string `json:"medium" api:"nullable"`
	// The `utm_source` value.
	Source string `json:"source" api:"nullable"`
	// The `utm_term` value.
	Term string `json:"term" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Campaign    respjson.Field
		Content     respjson.Field
		Medium      respjson.Field
		Source      respjson.Field
		Term        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ShortLinkListResponseShortLinkDesignUtm) RawJSON() string { return r.JSON.raw }
func (r *ShortLinkListResponseShortLinkDesignUtm) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ShortLinkNewResponse struct {
	ID string `json:"id" api:"required"`
	// Organization id that owns this short link.
	AccountID string `json:"accountId" api:"required"`
	CreatedAt string `json:"createdAt" api:"required"`
	// Whether saved published design campaign tags are added to the destination when
	// enabled. Existing destination UTMs stay unchanged. Defaults to true for new
	// short links and false for existing links without a stored setting.
	ForwardUtmToDestination bool `json:"forwardUtmToDestination" api:"required"`
	// Short link status. A disabled link does not redirect.
	//
	// Any of "Disabled", "Enabled".
	Status ShortLinkNewResponseStatus `json:"status" api:"required"`
	// When the link stops redirecting, as an RFC 3339 timestamp. Changes take effect
	// after publishing.
	ExpiresAt time.Time `json:"expiresAt" api:"nullable" format:"date-time"`
	// Whether the code was chosen by a caller instead of generated.
	HasCustomShortLinkCode bool `json:"hasCustomShortLinkCode" api:"nullable"`
	// Whether this short link exists in the currently published version. An
	// unpublished short link does not redirect.
	IsPublished bool   `json:"isPublished" api:"nullable"`
	Name        string `json:"name" api:"nullable"`
	// The short code in the public URL (`/r/{pixel}` for new links).
	Pixel string `json:"pixel" api:"nullable"`
	// The destination URL this short link redirects to.
	RedirectURL string `json:"redirectUrl" api:"nullable"`
	// The public code embedded in the short-link URL.
	ShortLinkCode string `json:"shortLinkCode" api:"nullable"`
	// QR styling and campaign tags. New links include an empty design; legacy
	// redirects may return null.
	ShortLinkDesign ShortLinkNewResponseShortLinkDesign `json:"shortLinkDesign" api:"nullable"`
	// The public short-link URL that the QR encodes and callers share. New links use
	// `/r/{pixel}`. Also resolves on branded custom domains configured for the
	// account.
	ShortURL string `json:"shortUrl" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                      respjson.Field
		AccountID               respjson.Field
		CreatedAt               respjson.Field
		ForwardUtmToDestination respjson.Field
		Status                  respjson.Field
		ExpiresAt               respjson.Field
		HasCustomShortLinkCode  respjson.Field
		IsPublished             respjson.Field
		Name                    respjson.Field
		Pixel                   respjson.Field
		RedirectURL             respjson.Field
		ShortLinkCode           respjson.Field
		ShortLinkDesign         respjson.Field
		ShortURL                respjson.Field
		ExtraFields             map[string]respjson.Field
		raw                     string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ShortLinkNewResponse) RawJSON() string { return r.JSON.raw }
func (r *ShortLinkNewResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Short link status. A disabled link does not redirect.
type ShortLinkNewResponseStatus string

const (
	ShortLinkNewResponseStatusDisabled ShortLinkNewResponseStatus = "Disabled"
	ShortLinkNewResponseStatusEnabled  ShortLinkNewResponseStatus = "Enabled"
)

// QR styling and campaign tags. New links include an empty design; legacy
// redirects may return null.
type ShortLinkNewResponseShortLinkDesign struct {
	Qr  ShortLinkNewResponseShortLinkDesignQr  `json:"qr" api:"nullable"`
	Utm ShortLinkNewResponseShortLinkDesignUtm `json:"utm" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Qr          respjson.Field
		Utm         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ShortLinkNewResponseShortLinkDesign) RawJSON() string { return r.JSON.raw }
func (r *ShortLinkNewResponseShortLinkDesign) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ShortLinkNewResponseShortLinkDesignQr struct {
	// Background color.
	BgColor string `json:"bgColor" api:"nullable"`
	// Finder (corner) dot shape.
	CornerDotStyle string `json:"cornerDotStyle" api:"nullable"`
	// Finder (corner) square shape.
	CornerSquareStyle string `json:"cornerSquareStyle" api:"nullable"`
	// Module shape.
	DotStyle string `json:"dotStyle" api:"nullable"`
	// Foreground (module) color.
	FgColor string `json:"fgColor" api:"nullable"`
	// Download frame.
	FrameShape string `json:"frameShape" api:"nullable"`
	// A two-stop gradient fill for the QR modules.
	Gradient ShortLinkNewResponseShortLinkDesignQrGradient `json:"gradient" api:"nullable"`
	// Base64 data URL of a centered logo overlay.
	Logo string `json:"logo" api:"nullable"`
	// Logo size as a fraction of the QR (0 to 0.4).
	LogoSizeRatio float64 `json:"logoSizeRatio" api:"nullable"`
	// The selected preset theme id.
	Theme string `json:"theme" api:"nullable"`
	// When true, the background is exported transparent.
	TransparentBackground bool `json:"transparentBackground" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		BgColor               respjson.Field
		CornerDotStyle        respjson.Field
		CornerSquareStyle     respjson.Field
		DotStyle              respjson.Field
		FgColor               respjson.Field
		FrameShape            respjson.Field
		Gradient              respjson.Field
		Logo                  respjson.Field
		LogoSizeRatio         respjson.Field
		Theme                 respjson.Field
		TransparentBackground respjson.Field
		ExtraFields           map[string]respjson.Field
		raw                   string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ShortLinkNewResponseShortLinkDesignQr) RawJSON() string { return r.JSON.raw }
func (r *ShortLinkNewResponseShortLinkDesignQr) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A two-stop gradient fill for the QR modules.
type ShortLinkNewResponseShortLinkDesignQrGradient struct {
	// Gradient end color.
	EndColor string `json:"endColor" api:"required"`
	// Gradient start color.
	StartColor string `json:"startColor" api:"required"`
	// Gradient type: `linear` or `radial`.
	Type string `json:"type" api:"required"`
	// Rotation in radians (linear gradients only).
	Rotation float64 `json:"rotation" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		EndColor    respjson.Field
		StartColor  respjson.Field
		Type        respjson.Field
		Rotation    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ShortLinkNewResponseShortLinkDesignQrGradient) RawJSON() string { return r.JSON.raw }
func (r *ShortLinkNewResponseShortLinkDesignQrGradient) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ShortLinkNewResponseShortLinkDesignUtm struct {
	// The `utm_campaign` value recorded for the link.
	Campaign string `json:"campaign" api:"nullable"`
	// The `utm_content` value.
	Content string `json:"content" api:"nullable"`
	// The `utm_medium` value.
	Medium string `json:"medium" api:"nullable"`
	// The `utm_source` value.
	Source string `json:"source" api:"nullable"`
	// The `utm_term` value.
	Term string `json:"term" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Campaign    respjson.Field
		Content     respjson.Field
		Medium      respjson.Field
		Source      respjson.Field
		Term        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ShortLinkNewResponseShortLinkDesignUtm) RawJSON() string { return r.JSON.raw }
func (r *ShortLinkNewResponseShortLinkDesignUtm) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ShortLinkGetResponse struct {
	ID string `json:"id" api:"required"`
	// Organization id that owns this short link.
	AccountID string `json:"accountId" api:"required"`
	CreatedAt string `json:"createdAt" api:"required"`
	// Whether saved published design campaign tags are added to the destination when
	// enabled. Existing destination UTMs stay unchanged. Defaults to true for new
	// short links and false for existing links without a stored setting.
	ForwardUtmToDestination bool `json:"forwardUtmToDestination" api:"required"`
	// Short link status. A disabled link does not redirect.
	//
	// Any of "Disabled", "Enabled".
	Status ShortLinkGetResponseStatus `json:"status" api:"required"`
	// When the link stops redirecting, as an RFC 3339 timestamp. Changes take effect
	// after publishing.
	ExpiresAt time.Time `json:"expiresAt" api:"nullable" format:"date-time"`
	// Whether the code was chosen by a caller instead of generated.
	HasCustomShortLinkCode bool `json:"hasCustomShortLinkCode" api:"nullable"`
	// Whether this short link exists in the currently published version. An
	// unpublished short link does not redirect.
	IsPublished bool   `json:"isPublished" api:"nullable"`
	Name        string `json:"name" api:"nullable"`
	// The short code in the public URL (`/r/{pixel}` for new links).
	Pixel string `json:"pixel" api:"nullable"`
	// The destination URL this short link redirects to.
	RedirectURL string `json:"redirectUrl" api:"nullable"`
	// The public code embedded in the short-link URL.
	ShortLinkCode string `json:"shortLinkCode" api:"nullable"`
	// QR styling and campaign tags. New links include an empty design; legacy
	// redirects may return null.
	ShortLinkDesign ShortLinkGetResponseShortLinkDesign `json:"shortLinkDesign" api:"nullable"`
	// The public short-link URL that the QR encodes and callers share. New links use
	// `/r/{pixel}`. Also resolves on branded custom domains configured for the
	// account.
	ShortURL string `json:"shortUrl" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                      respjson.Field
		AccountID               respjson.Field
		CreatedAt               respjson.Field
		ForwardUtmToDestination respjson.Field
		Status                  respjson.Field
		ExpiresAt               respjson.Field
		HasCustomShortLinkCode  respjson.Field
		IsPublished             respjson.Field
		Name                    respjson.Field
		Pixel                   respjson.Field
		RedirectURL             respjson.Field
		ShortLinkCode           respjson.Field
		ShortLinkDesign         respjson.Field
		ShortURL                respjson.Field
		ExtraFields             map[string]respjson.Field
		raw                     string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ShortLinkGetResponse) RawJSON() string { return r.JSON.raw }
func (r *ShortLinkGetResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Short link status. A disabled link does not redirect.
type ShortLinkGetResponseStatus string

const (
	ShortLinkGetResponseStatusDisabled ShortLinkGetResponseStatus = "Disabled"
	ShortLinkGetResponseStatusEnabled  ShortLinkGetResponseStatus = "Enabled"
)

// QR styling and campaign tags. New links include an empty design; legacy
// redirects may return null.
type ShortLinkGetResponseShortLinkDesign struct {
	Qr  ShortLinkGetResponseShortLinkDesignQr  `json:"qr" api:"nullable"`
	Utm ShortLinkGetResponseShortLinkDesignUtm `json:"utm" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Qr          respjson.Field
		Utm         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ShortLinkGetResponseShortLinkDesign) RawJSON() string { return r.JSON.raw }
func (r *ShortLinkGetResponseShortLinkDesign) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ShortLinkGetResponseShortLinkDesignQr struct {
	// Background color.
	BgColor string `json:"bgColor" api:"nullable"`
	// Finder (corner) dot shape.
	CornerDotStyle string `json:"cornerDotStyle" api:"nullable"`
	// Finder (corner) square shape.
	CornerSquareStyle string `json:"cornerSquareStyle" api:"nullable"`
	// Module shape.
	DotStyle string `json:"dotStyle" api:"nullable"`
	// Foreground (module) color.
	FgColor string `json:"fgColor" api:"nullable"`
	// Download frame.
	FrameShape string `json:"frameShape" api:"nullable"`
	// A two-stop gradient fill for the QR modules.
	Gradient ShortLinkGetResponseShortLinkDesignQrGradient `json:"gradient" api:"nullable"`
	// Base64 data URL of a centered logo overlay.
	Logo string `json:"logo" api:"nullable"`
	// Logo size as a fraction of the QR (0 to 0.4).
	LogoSizeRatio float64 `json:"logoSizeRatio" api:"nullable"`
	// The selected preset theme id.
	Theme string `json:"theme" api:"nullable"`
	// When true, the background is exported transparent.
	TransparentBackground bool `json:"transparentBackground" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		BgColor               respjson.Field
		CornerDotStyle        respjson.Field
		CornerSquareStyle     respjson.Field
		DotStyle              respjson.Field
		FgColor               respjson.Field
		FrameShape            respjson.Field
		Gradient              respjson.Field
		Logo                  respjson.Field
		LogoSizeRatio         respjson.Field
		Theme                 respjson.Field
		TransparentBackground respjson.Field
		ExtraFields           map[string]respjson.Field
		raw                   string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ShortLinkGetResponseShortLinkDesignQr) RawJSON() string { return r.JSON.raw }
func (r *ShortLinkGetResponseShortLinkDesignQr) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A two-stop gradient fill for the QR modules.
type ShortLinkGetResponseShortLinkDesignQrGradient struct {
	// Gradient end color.
	EndColor string `json:"endColor" api:"required"`
	// Gradient start color.
	StartColor string `json:"startColor" api:"required"`
	// Gradient type: `linear` or `radial`.
	Type string `json:"type" api:"required"`
	// Rotation in radians (linear gradients only).
	Rotation float64 `json:"rotation" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		EndColor    respjson.Field
		StartColor  respjson.Field
		Type        respjson.Field
		Rotation    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ShortLinkGetResponseShortLinkDesignQrGradient) RawJSON() string { return r.JSON.raw }
func (r *ShortLinkGetResponseShortLinkDesignQrGradient) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ShortLinkGetResponseShortLinkDesignUtm struct {
	// The `utm_campaign` value recorded for the link.
	Campaign string `json:"campaign" api:"nullable"`
	// The `utm_content` value.
	Content string `json:"content" api:"nullable"`
	// The `utm_medium` value.
	Medium string `json:"medium" api:"nullable"`
	// The `utm_source` value.
	Source string `json:"source" api:"nullable"`
	// The `utm_term` value.
	Term string `json:"term" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Campaign    respjson.Field
		Content     respjson.Field
		Medium      respjson.Field
		Source      respjson.Field
		Term        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ShortLinkGetResponseShortLinkDesignUtm) RawJSON() string { return r.JSON.raw }
func (r *ShortLinkGetResponseShortLinkDesignUtm) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ShortLinkUpdateResponse struct {
	ID string `json:"id" api:"required"`
	// Organization id that owns this short link.
	AccountID string `json:"accountId" api:"required"`
	CreatedAt string `json:"createdAt" api:"required"`
	// Whether saved published design campaign tags are added to the destination when
	// enabled. Existing destination UTMs stay unchanged. Defaults to true for new
	// short links and false for existing links without a stored setting.
	ForwardUtmToDestination bool `json:"forwardUtmToDestination" api:"required"`
	// Short link status. A disabled link does not redirect.
	//
	// Any of "Disabled", "Enabled".
	Status ShortLinkUpdateResponseStatus `json:"status" api:"required"`
	// When the link stops redirecting, as an RFC 3339 timestamp. Changes take effect
	// after publishing.
	ExpiresAt time.Time `json:"expiresAt" api:"nullable" format:"date-time"`
	// Whether the code was chosen by a caller instead of generated.
	HasCustomShortLinkCode bool `json:"hasCustomShortLinkCode" api:"nullable"`
	// Whether this short link exists in the currently published version. An
	// unpublished short link does not redirect.
	IsPublished bool   `json:"isPublished" api:"nullable"`
	Name        string `json:"name" api:"nullable"`
	// The short code in the public URL (`/r/{pixel}` for new links).
	Pixel string `json:"pixel" api:"nullable"`
	// The destination URL this short link redirects to.
	RedirectURL string `json:"redirectUrl" api:"nullable"`
	// The public code embedded in the short-link URL.
	ShortLinkCode string `json:"shortLinkCode" api:"nullable"`
	// QR styling and campaign tags. New links include an empty design; legacy
	// redirects may return null.
	ShortLinkDesign ShortLinkUpdateResponseShortLinkDesign `json:"shortLinkDesign" api:"nullable"`
	// The public short-link URL that the QR encodes and callers share. New links use
	// `/r/{pixel}`. Also resolves on branded custom domains configured for the
	// account.
	ShortURL string `json:"shortUrl" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                      respjson.Field
		AccountID               respjson.Field
		CreatedAt               respjson.Field
		ForwardUtmToDestination respjson.Field
		Status                  respjson.Field
		ExpiresAt               respjson.Field
		HasCustomShortLinkCode  respjson.Field
		IsPublished             respjson.Field
		Name                    respjson.Field
		Pixel                   respjson.Field
		RedirectURL             respjson.Field
		ShortLinkCode           respjson.Field
		ShortLinkDesign         respjson.Field
		ShortURL                respjson.Field
		ExtraFields             map[string]respjson.Field
		raw                     string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ShortLinkUpdateResponse) RawJSON() string { return r.JSON.raw }
func (r *ShortLinkUpdateResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Short link status. A disabled link does not redirect.
type ShortLinkUpdateResponseStatus string

const (
	ShortLinkUpdateResponseStatusDisabled ShortLinkUpdateResponseStatus = "Disabled"
	ShortLinkUpdateResponseStatusEnabled  ShortLinkUpdateResponseStatus = "Enabled"
)

// QR styling and campaign tags. New links include an empty design; legacy
// redirects may return null.
type ShortLinkUpdateResponseShortLinkDesign struct {
	Qr  ShortLinkUpdateResponseShortLinkDesignQr  `json:"qr" api:"nullable"`
	Utm ShortLinkUpdateResponseShortLinkDesignUtm `json:"utm" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Qr          respjson.Field
		Utm         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ShortLinkUpdateResponseShortLinkDesign) RawJSON() string { return r.JSON.raw }
func (r *ShortLinkUpdateResponseShortLinkDesign) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ShortLinkUpdateResponseShortLinkDesignQr struct {
	// Background color.
	BgColor string `json:"bgColor" api:"nullable"`
	// Finder (corner) dot shape.
	CornerDotStyle string `json:"cornerDotStyle" api:"nullable"`
	// Finder (corner) square shape.
	CornerSquareStyle string `json:"cornerSquareStyle" api:"nullable"`
	// Module shape.
	DotStyle string `json:"dotStyle" api:"nullable"`
	// Foreground (module) color.
	FgColor string `json:"fgColor" api:"nullable"`
	// Download frame.
	FrameShape string `json:"frameShape" api:"nullable"`
	// A two-stop gradient fill for the QR modules.
	Gradient ShortLinkUpdateResponseShortLinkDesignQrGradient `json:"gradient" api:"nullable"`
	// Base64 data URL of a centered logo overlay.
	Logo string `json:"logo" api:"nullable"`
	// Logo size as a fraction of the QR (0 to 0.4).
	LogoSizeRatio float64 `json:"logoSizeRatio" api:"nullable"`
	// The selected preset theme id.
	Theme string `json:"theme" api:"nullable"`
	// When true, the background is exported transparent.
	TransparentBackground bool `json:"transparentBackground" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		BgColor               respjson.Field
		CornerDotStyle        respjson.Field
		CornerSquareStyle     respjson.Field
		DotStyle              respjson.Field
		FgColor               respjson.Field
		FrameShape            respjson.Field
		Gradient              respjson.Field
		Logo                  respjson.Field
		LogoSizeRatio         respjson.Field
		Theme                 respjson.Field
		TransparentBackground respjson.Field
		ExtraFields           map[string]respjson.Field
		raw                   string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ShortLinkUpdateResponseShortLinkDesignQr) RawJSON() string { return r.JSON.raw }
func (r *ShortLinkUpdateResponseShortLinkDesignQr) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A two-stop gradient fill for the QR modules.
type ShortLinkUpdateResponseShortLinkDesignQrGradient struct {
	// Gradient end color.
	EndColor string `json:"endColor" api:"required"`
	// Gradient start color.
	StartColor string `json:"startColor" api:"required"`
	// Gradient type: `linear` or `radial`.
	Type string `json:"type" api:"required"`
	// Rotation in radians (linear gradients only).
	Rotation float64 `json:"rotation" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		EndColor    respjson.Field
		StartColor  respjson.Field
		Type        respjson.Field
		Rotation    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ShortLinkUpdateResponseShortLinkDesignQrGradient) RawJSON() string { return r.JSON.raw }
func (r *ShortLinkUpdateResponseShortLinkDesignQrGradient) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ShortLinkUpdateResponseShortLinkDesignUtm struct {
	// The `utm_campaign` value recorded for the link.
	Campaign string `json:"campaign" api:"nullable"`
	// The `utm_content` value.
	Content string `json:"content" api:"nullable"`
	// The `utm_medium` value.
	Medium string `json:"medium" api:"nullable"`
	// The `utm_source` value.
	Source string `json:"source" api:"nullable"`
	// The `utm_term` value.
	Term string `json:"term" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Campaign    respjson.Field
		Content     respjson.Field
		Medium      respjson.Field
		Source      respjson.Field
		Term        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ShortLinkUpdateResponseShortLinkDesignUtm) RawJSON() string { return r.JSON.raw }
func (r *ShortLinkUpdateResponseShortLinkDesignUtm) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ShortLinkDeleteResponse struct {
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
func (r ShortLinkDeleteResponse) RawJSON() string { return r.JSON.raw }
func (r *ShortLinkDeleteResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ShortLinkBatchResponse struct {
	// How many links were created.
	CreatedCount float64 `json:"createdCount" api:"required"`
	// How many links were not created.
	FailedCount float64 `json:"failedCount" api:"required"`
	// One result per submitted link, in the order sent.
	Results []ShortLinkBatchResponseResult `json:"results" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CreatedCount respjson.Field
		FailedCount  respjson.Field
		Results      respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ShortLinkBatchResponse) RawJSON() string { return r.JSON.raw }
func (r *ShortLinkBatchResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ShortLinkBatchResponseResult struct {
	// Why the link was not created, or null.
	Error ShortLinkBatchResponseResultError `json:"error" api:"required"`
	// Position of this link in the submitted `links`, from 0.
	Index float64 `json:"index" api:"required"`
	// The created link, or null when it was not created.
	Link ShortLinkBatchResponseResultLink `json:"link" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Error       respjson.Field
		Index       respjson.Field
		Link        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ShortLinkBatchResponseResult) RawJSON() string { return r.JSON.raw }
func (r *ShortLinkBatchResponseResult) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Why the link was not created, or null.
type ShortLinkBatchResponseResultError struct {
	// Stable reason such as `SHORT_LINK_CODE_TAKEN`, or null.
	Code    string `json:"code" api:"required"`
	Message string `json:"message" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Code        respjson.Field
		Message     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ShortLinkBatchResponseResultError) RawJSON() string { return r.JSON.raw }
func (r *ShortLinkBatchResponseResultError) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The created link, or null when it was not created.
type ShortLinkBatchResponseResultLink struct {
	ID   string `json:"id" api:"required"`
	Name string `json:"name" api:"nullable"`
	// The destination URL this short link redirects to.
	RedirectURL string `json:"redirectUrl" api:"nullable"`
	// The public code embedded in the short-link URL.
	ShortLinkCode string `json:"shortLinkCode" api:"nullable"`
	// The public short-link URL that the QR encodes and callers share. New links use
	// `/r/{pixel}`. Also resolves on branded custom domains configured for the
	// account.
	ShortURL string `json:"shortUrl" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID            respjson.Field
		Name          respjson.Field
		RedirectURL   respjson.Field
		ShortLinkCode respjson.Field
		ShortURL      respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ShortLinkBatchResponseResultLink) RawJSON() string { return r.JSON.raw }
func (r *ShortLinkBatchResponseResultLink) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ShortLinkCloneResponse struct {
	ID string `json:"id" api:"required"`
	// Organization id that owns this short link.
	AccountID string `json:"accountId" api:"required"`
	CreatedAt string `json:"createdAt" api:"required"`
	// Whether saved published design campaign tags are added to the destination when
	// enabled. Existing destination UTMs stay unchanged. Defaults to true for new
	// short links and false for existing links without a stored setting.
	ForwardUtmToDestination bool `json:"forwardUtmToDestination" api:"required"`
	// Short link status. A disabled link does not redirect.
	//
	// Any of "Disabled", "Enabled".
	Status ShortLinkCloneResponseStatus `json:"status" api:"required"`
	// When the link stops redirecting, as an RFC 3339 timestamp. Changes take effect
	// after publishing.
	ExpiresAt time.Time `json:"expiresAt" api:"nullable" format:"date-time"`
	// Whether the code was chosen by a caller instead of generated.
	HasCustomShortLinkCode bool `json:"hasCustomShortLinkCode" api:"nullable"`
	// Whether this short link exists in the currently published version. An
	// unpublished short link does not redirect.
	IsPublished bool   `json:"isPublished" api:"nullable"`
	Name        string `json:"name" api:"nullable"`
	// The short code in the public URL (`/r/{pixel}` for new links).
	Pixel string `json:"pixel" api:"nullable"`
	// The destination URL this short link redirects to.
	RedirectURL string `json:"redirectUrl" api:"nullable"`
	// The public code embedded in the short-link URL.
	ShortLinkCode string `json:"shortLinkCode" api:"nullable"`
	// QR styling and campaign tags. New links include an empty design; legacy
	// redirects may return null.
	ShortLinkDesign ShortLinkCloneResponseShortLinkDesign `json:"shortLinkDesign" api:"nullable"`
	// The public short-link URL that the QR encodes and callers share. New links use
	// `/r/{pixel}`. Also resolves on branded custom domains configured for the
	// account.
	ShortURL string `json:"shortUrl" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                      respjson.Field
		AccountID               respjson.Field
		CreatedAt               respjson.Field
		ForwardUtmToDestination respjson.Field
		Status                  respjson.Field
		ExpiresAt               respjson.Field
		HasCustomShortLinkCode  respjson.Field
		IsPublished             respjson.Field
		Name                    respjson.Field
		Pixel                   respjson.Field
		RedirectURL             respjson.Field
		ShortLinkCode           respjson.Field
		ShortLinkDesign         respjson.Field
		ShortURL                respjson.Field
		ExtraFields             map[string]respjson.Field
		raw                     string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ShortLinkCloneResponse) RawJSON() string { return r.JSON.raw }
func (r *ShortLinkCloneResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Short link status. A disabled link does not redirect.
type ShortLinkCloneResponseStatus string

const (
	ShortLinkCloneResponseStatusDisabled ShortLinkCloneResponseStatus = "Disabled"
	ShortLinkCloneResponseStatusEnabled  ShortLinkCloneResponseStatus = "Enabled"
)

// QR styling and campaign tags. New links include an empty design; legacy
// redirects may return null.
type ShortLinkCloneResponseShortLinkDesign struct {
	Qr  ShortLinkCloneResponseShortLinkDesignQr  `json:"qr" api:"nullable"`
	Utm ShortLinkCloneResponseShortLinkDesignUtm `json:"utm" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Qr          respjson.Field
		Utm         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ShortLinkCloneResponseShortLinkDesign) RawJSON() string { return r.JSON.raw }
func (r *ShortLinkCloneResponseShortLinkDesign) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ShortLinkCloneResponseShortLinkDesignQr struct {
	// Background color.
	BgColor string `json:"bgColor" api:"nullable"`
	// Finder (corner) dot shape.
	CornerDotStyle string `json:"cornerDotStyle" api:"nullable"`
	// Finder (corner) square shape.
	CornerSquareStyle string `json:"cornerSquareStyle" api:"nullable"`
	// Module shape.
	DotStyle string `json:"dotStyle" api:"nullable"`
	// Foreground (module) color.
	FgColor string `json:"fgColor" api:"nullable"`
	// Download frame.
	FrameShape string `json:"frameShape" api:"nullable"`
	// A two-stop gradient fill for the QR modules.
	Gradient ShortLinkCloneResponseShortLinkDesignQrGradient `json:"gradient" api:"nullable"`
	// Base64 data URL of a centered logo overlay.
	Logo string `json:"logo" api:"nullable"`
	// Logo size as a fraction of the QR (0 to 0.4).
	LogoSizeRatio float64 `json:"logoSizeRatio" api:"nullable"`
	// The selected preset theme id.
	Theme string `json:"theme" api:"nullable"`
	// When true, the background is exported transparent.
	TransparentBackground bool `json:"transparentBackground" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		BgColor               respjson.Field
		CornerDotStyle        respjson.Field
		CornerSquareStyle     respjson.Field
		DotStyle              respjson.Field
		FgColor               respjson.Field
		FrameShape            respjson.Field
		Gradient              respjson.Field
		Logo                  respjson.Field
		LogoSizeRatio         respjson.Field
		Theme                 respjson.Field
		TransparentBackground respjson.Field
		ExtraFields           map[string]respjson.Field
		raw                   string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ShortLinkCloneResponseShortLinkDesignQr) RawJSON() string { return r.JSON.raw }
func (r *ShortLinkCloneResponseShortLinkDesignQr) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A two-stop gradient fill for the QR modules.
type ShortLinkCloneResponseShortLinkDesignQrGradient struct {
	// Gradient end color.
	EndColor string `json:"endColor" api:"required"`
	// Gradient start color.
	StartColor string `json:"startColor" api:"required"`
	// Gradient type: `linear` or `radial`.
	Type string `json:"type" api:"required"`
	// Rotation in radians (linear gradients only).
	Rotation float64 `json:"rotation" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		EndColor    respjson.Field
		StartColor  respjson.Field
		Type        respjson.Field
		Rotation    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ShortLinkCloneResponseShortLinkDesignQrGradient) RawJSON() string { return r.JSON.raw }
func (r *ShortLinkCloneResponseShortLinkDesignQrGradient) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ShortLinkCloneResponseShortLinkDesignUtm struct {
	// The `utm_campaign` value recorded for the link.
	Campaign string `json:"campaign" api:"nullable"`
	// The `utm_content` value.
	Content string `json:"content" api:"nullable"`
	// The `utm_medium` value.
	Medium string `json:"medium" api:"nullable"`
	// The `utm_source` value.
	Source string `json:"source" api:"nullable"`
	// The `utm_term` value.
	Term string `json:"term" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Campaign    respjson.Field
		Content     respjson.Field
		Medium      respjson.Field
		Source      respjson.Field
		Term        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ShortLinkCloneResponseShortLinkDesignUtm) RawJSON() string { return r.JSON.raw }
func (r *ShortLinkCloneResponseShortLinkDesignUtm) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ShortLinkCampaignResultsResponse struct {
	Devices      []ShortLinkCampaignResultsResponseDevice       `json:"devices" api:"required"`
	GeoByCity    []ShortLinkCampaignResultsResponseGeoByCity    `json:"geoByCity" api:"required"`
	GeoByCountry []ShortLinkCampaignResultsResponseGeoByCountry `json:"geoByCountry" api:"required"`
	TimeSeries   []ShortLinkCampaignResultsResponseTimeSeries   `json:"timeSeries" api:"required"`
	TotalClicks  float64                                        `json:"totalClicks" api:"required"`
	UniqueClicks float64                                        `json:"uniqueClicks" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Devices      respjson.Field
		GeoByCity    respjson.Field
		GeoByCountry respjson.Field
		TimeSeries   respjson.Field
		TotalClicks  respjson.Field
		UniqueClicks respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ShortLinkCampaignResultsResponse) RawJSON() string { return r.JSON.raw }
func (r *ShortLinkCampaignResultsResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ShortLinkCampaignResultsResponseDevice struct {
	Clicks       float64 `json:"clicks" api:"required"`
	Name         string  `json:"name" api:"required"`
	UniqueClicks float64 `json:"uniqueClicks" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Clicks       respjson.Field
		Name         respjson.Field
		UniqueClicks respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ShortLinkCampaignResultsResponseDevice) RawJSON() string { return r.JSON.raw }
func (r *ShortLinkCampaignResultsResponseDevice) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ShortLinkCampaignResultsResponseGeoByCity struct {
	Clicks       float64 `json:"clicks" api:"required"`
	Name         string  `json:"name" api:"required"`
	UniqueClicks float64 `json:"uniqueClicks" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Clicks       respjson.Field
		Name         respjson.Field
		UniqueClicks respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ShortLinkCampaignResultsResponseGeoByCity) RawJSON() string { return r.JSON.raw }
func (r *ShortLinkCampaignResultsResponseGeoByCity) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ShortLinkCampaignResultsResponseGeoByCountry struct {
	Clicks       float64 `json:"clicks" api:"required"`
	Name         string  `json:"name" api:"required"`
	UniqueClicks float64 `json:"uniqueClicks" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Clicks       respjson.Field
		Name         respjson.Field
		UniqueClicks respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ShortLinkCampaignResultsResponseGeoByCountry) RawJSON() string { return r.JSON.raw }
func (r *ShortLinkCampaignResultsResponseGeoByCountry) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ShortLinkCampaignResultsResponseTimeSeries struct {
	Clicks       float64 `json:"clicks" api:"required"`
	Period       string  `json:"period" api:"required"`
	UniqueClicks float64 `json:"uniqueClicks" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Clicks       respjson.Field
		Period       respjson.Field
		UniqueClicks respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ShortLinkCampaignResultsResponseTimeSeries) RawJSON() string { return r.JSON.raw }
func (r *ShortLinkCampaignResultsResponseTimeSeries) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ShortLinkResultsResponse struct {
	Devices      []ShortLinkResultsResponseDevice       `json:"devices" api:"required"`
	GeoByCity    []ShortLinkResultsResponseGeoByCity    `json:"geoByCity" api:"required"`
	GeoByCountry []ShortLinkResultsResponseGeoByCountry `json:"geoByCountry" api:"required"`
	TimeSeries   []ShortLinkResultsResponseTimeSeries   `json:"timeSeries" api:"required"`
	TotalClicks  float64                                `json:"totalClicks" api:"required"`
	UniqueClicks float64                                `json:"uniqueClicks" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Devices      respjson.Field
		GeoByCity    respjson.Field
		GeoByCountry respjson.Field
		TimeSeries   respjson.Field
		TotalClicks  respjson.Field
		UniqueClicks respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ShortLinkResultsResponse) RawJSON() string { return r.JSON.raw }
func (r *ShortLinkResultsResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ShortLinkResultsResponseDevice struct {
	Clicks       float64 `json:"clicks" api:"required"`
	Name         string  `json:"name" api:"required"`
	UniqueClicks float64 `json:"uniqueClicks" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Clicks       respjson.Field
		Name         respjson.Field
		UniqueClicks respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ShortLinkResultsResponseDevice) RawJSON() string { return r.JSON.raw }
func (r *ShortLinkResultsResponseDevice) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ShortLinkResultsResponseGeoByCity struct {
	Clicks       float64 `json:"clicks" api:"required"`
	Name         string  `json:"name" api:"required"`
	UniqueClicks float64 `json:"uniqueClicks" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Clicks       respjson.Field
		Name         respjson.Field
		UniqueClicks respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ShortLinkResultsResponseGeoByCity) RawJSON() string { return r.JSON.raw }
func (r *ShortLinkResultsResponseGeoByCity) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ShortLinkResultsResponseGeoByCountry struct {
	Clicks       float64 `json:"clicks" api:"required"`
	Name         string  `json:"name" api:"required"`
	UniqueClicks float64 `json:"uniqueClicks" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Clicks       respjson.Field
		Name         respjson.Field
		UniqueClicks respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ShortLinkResultsResponseGeoByCountry) RawJSON() string { return r.JSON.raw }
func (r *ShortLinkResultsResponseGeoByCountry) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ShortLinkResultsResponseTimeSeries struct {
	Clicks       float64 `json:"clicks" api:"required"`
	Period       string  `json:"period" api:"required"`
	UniqueClicks float64 `json:"uniqueClicks" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Clicks       respjson.Field
		Period       respjson.Field
		UniqueClicks respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ShortLinkResultsResponseTimeSeries) RawJSON() string { return r.JSON.raw }
func (r *ShortLinkResultsResponseTimeSeries) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ShortLinkListParams struct {
	// Maximum number of items to return. Defaults to 25; values below 1 are clamped to
	// 1 and values above 100 are clamped to 100.
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// Opaque pagination cursor from pagination.nextCursor in the previous response. Do
	// not decode or modify it. Malformed cursors return 400 Bad Request.
	Cursor param.Opt[string] `query:"cursor,omitzero" json:"-"`
	// Case-insensitive substring filter on the short link name.
	NameContains param.Opt[string] `query:"nameContains,omitzero" json:"-"`
	// Case-insensitive search across name, destination URL, and public code. Use it to
	// find the link behind a code or URL.
	Search param.Opt[string] `query:"search,omitzero" json:"-"`
	// Order of the whole list. Names ignore case and accents and read digits as
	// numbers. Omitted sorts newest first. Keep it the same while paging.
	//
	// Any of "NAME_ASC", "NAME_DESC", "CREATED_ASC", "CREATED_DESC", "UPDATED_ASC",
	// "UPDATED_DESC".
	Sort ShortLinkListParamsSort `query:"sort,omitzero" json:"-"`
	// Filter by short link status.
	//
	// Any of "Disabled", "Enabled".
	Status ShortLinkListParamsStatus `query:"status,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [ShortLinkListParams]'s query parameters as `url.Values`.
func (r ShortLinkListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Order of the whole list. Names ignore case and accents and read digits as
// numbers. Omitted sorts newest first. Keep it the same while paging.
type ShortLinkListParamsSort string

const (
	ShortLinkListParamsSortNameAsc     ShortLinkListParamsSort = "NAME_ASC"
	ShortLinkListParamsSortNameDesc    ShortLinkListParamsSort = "NAME_DESC"
	ShortLinkListParamsSortCreatedAsc  ShortLinkListParamsSort = "CREATED_ASC"
	ShortLinkListParamsSortCreatedDesc ShortLinkListParamsSort = "CREATED_DESC"
	ShortLinkListParamsSortUpdatedAsc  ShortLinkListParamsSort = "UPDATED_ASC"
	ShortLinkListParamsSortUpdatedDesc ShortLinkListParamsSort = "UPDATED_DESC"
)

// Filter by short link status.
type ShortLinkListParamsStatus string

const (
	ShortLinkListParamsStatusDisabled ShortLinkListParamsStatus = "Disabled"
	ShortLinkListParamsStatusEnabled  ShortLinkListParamsStatus = "Enabled"
)

type ShortLinkNewParams struct {
	// Custom code for the public URL: 3 to 50 lowercase letters, numbers, and single
	// hyphens. Codes are shared by every account, so one may already be taken. Omit to
	// get a generated code.
	Code param.Opt[string] `json:"code,omitzero"`
	// Human-readable name. Also sent as the tracked event name on every click or scan.
	Name param.Opt[string] `json:"name,omitzero"`
	// Destination URL the short link redirects to. Must be an http or https URL.
	RedirectURL param.Opt[string] `json:"redirectUrl,omitzero" format:"uri"`
	// When enabled, add saved published design campaign tags to the destination after
	// publishing. Defaults to true when omitted; null is rejected.
	ForwardUtmToDestination param.Opt[bool] `json:"forwardUtmToDestination,omitzero"`
	// QR code visual styling.
	Qr ShortLinkNewParamsQr `json:"qr,omitzero"`
	// Campaign (UTM) tags recorded when the link is opened.
	Utm ShortLinkNewParamsUtm `json:"utm,omitzero"`
	paramObj
}

func (r ShortLinkNewParams) MarshalJSON() (data []byte, err error) {
	type shadow ShortLinkNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ShortLinkNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// QR code visual styling.
type ShortLinkNewParamsQr struct {
	// Background color.
	BgColor param.Opt[string] `json:"bgColor,omitzero"`
	// Foreground (module) color.
	FgColor param.Opt[string] `json:"fgColor,omitzero"`
	// Base64 data URL of a centered logo overlay.
	Logo param.Opt[string] `json:"logo,omitzero"`
	// Logo size as a fraction of the QR.
	LogoSizeRatio param.Opt[float64] `json:"logoSizeRatio,omitzero"`
	// The selected preset theme id.
	Theme param.Opt[string] `json:"theme,omitzero"`
	// When true, the background is exported transparent.
	TransparentBackground param.Opt[bool] `json:"transparentBackground,omitzero"`
	// Finder (corner) dot shape.
	//
	// Any of "square", "dot".
	CornerDotStyle string `json:"cornerDotStyle,omitzero"`
	// Finder (corner) square shape.
	//
	// Any of "square", "dot", "extra-rounded".
	CornerSquareStyle string `json:"cornerSquareStyle,omitzero"`
	// Module shape.
	//
	// Any of "square", "rounded", "dots", "classy", "classy-rounded", "extra-rounded".
	DotStyle string `json:"dotStyle,omitzero"`
	// Download frame.
	//
	// Any of "square", "rounded", "circle".
	FrameShape string `json:"frameShape,omitzero"`
	// A two-stop gradient fill for the QR modules.
	Gradient ShortLinkNewParamsQrGradient `json:"gradient,omitzero"`
	paramObj
}

func (r ShortLinkNewParamsQr) MarshalJSON() (data []byte, err error) {
	type shadow ShortLinkNewParamsQr
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ShortLinkNewParamsQr) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[ShortLinkNewParamsQr](
		"cornerDotStyle", "square", "dot",
	)
	apijson.RegisterFieldValidator[ShortLinkNewParamsQr](
		"cornerSquareStyle", "square", "dot", "extra-rounded",
	)
	apijson.RegisterFieldValidator[ShortLinkNewParamsQr](
		"dotStyle", "square", "rounded", "dots", "classy", "classy-rounded", "extra-rounded",
	)
	apijson.RegisterFieldValidator[ShortLinkNewParamsQr](
		"frameShape", "square", "rounded", "circle",
	)
}

// A two-stop gradient fill for the QR modules.
//
// The properties EndColor, StartColor, Type are required.
type ShortLinkNewParamsQrGradient struct {
	// Gradient end color.
	EndColor string `json:"endColor" api:"required"`
	// Gradient start color.
	StartColor string `json:"startColor" api:"required"`
	// Gradient type.
	//
	// Any of "linear", "radial".
	Type string `json:"type,omitzero" api:"required"`
	// Rotation in radians (linear gradients only).
	Rotation param.Opt[float64] `json:"rotation,omitzero"`
	paramObj
}

func (r ShortLinkNewParamsQrGradient) MarshalJSON() (data []byte, err error) {
	type shadow ShortLinkNewParamsQrGradient
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ShortLinkNewParamsQrGradient) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[ShortLinkNewParamsQrGradient](
		"type", "linear", "radial",
	)
}

// Campaign (UTM) tags recorded when the link is opened.
type ShortLinkNewParamsUtm struct {
	// The `utm_campaign` value recorded for the link.
	Campaign param.Opt[string] `json:"campaign,omitzero"`
	// The `utm_content` value.
	Content param.Opt[string] `json:"content,omitzero"`
	// The `utm_medium` value.
	Medium param.Opt[string] `json:"medium,omitzero"`
	// The `utm_source` value.
	Source param.Opt[string] `json:"source,omitzero"`
	// The `utm_term` value.
	Term param.Opt[string] `json:"term,omitzero"`
	paramObj
}

func (r ShortLinkNewParamsUtm) MarshalJSON() (data []byte, err error) {
	type shadow ShortLinkNewParamsUtm
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ShortLinkNewParamsUtm) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ShortLinkUpdateParams struct {
	// Replace the code of a link that has never been published. Once published,
	// changing it returns 409. Custom code for the public URL: 3 to 50 lowercase
	// letters, numbers, and single hyphens. Codes are shared by every account, so one
	// may already be taken. Omit to get a generated code.
	Code param.Opt[string] `json:"code,omitzero"`
	// When the link stops redirecting, as an RFC 3339 timestamp with an offset, for
	// example `2027-06-01T12:00:00Z`. Send `null` to clear it.
	ExpiresAt param.Opt[time.Time] `json:"expiresAt,omitzero" format:"date-time"`
	// Updated human-readable name.
	Name param.Opt[string] `json:"name,omitzero"`
	// Destination URL the short link redirects to. Must be an http or https URL. Send
	// `null` to clear it.
	RedirectURL param.Opt[string] `json:"redirectUrl,omitzero" format:"uri"`
	// When enabled, add saved published design campaign tags to the destination after
	// publishing. Omit to leave unchanged; null is rejected.
	ForwardUtmToDestination param.Opt[bool] `json:"forwardUtmToDestination,omitzero"`
	// QR code visual styling. Replaced as a whole when sent; send `null` to clear.
	Qr ShortLinkUpdateParamsQr `json:"qr,omitzero"`
	// Campaign (UTM) tags. Replaced as a whole when sent; send `null` to clear.
	Utm ShortLinkUpdateParamsUtm `json:"utm,omitzero"`
	// Whether the short link redirects. Omit to leave it unchanged; `null` is
	// rejected.
	//
	// Any of "Disabled", "Enabled".
	Status ShortLinkUpdateParamsStatus `json:"status,omitzero"`
	paramObj
}

func (r ShortLinkUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow ShortLinkUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ShortLinkUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// QR code visual styling. Replaced as a whole when sent; send `null` to clear.
type ShortLinkUpdateParamsQr struct {
	// Background color.
	BgColor param.Opt[string] `json:"bgColor,omitzero"`
	// Foreground (module) color.
	FgColor param.Opt[string] `json:"fgColor,omitzero"`
	// Base64 data URL of a centered logo overlay.
	Logo param.Opt[string] `json:"logo,omitzero"`
	// Logo size as a fraction of the QR.
	LogoSizeRatio param.Opt[float64] `json:"logoSizeRatio,omitzero"`
	// The selected preset theme id.
	Theme param.Opt[string] `json:"theme,omitzero"`
	// When true, the background is exported transparent.
	TransparentBackground param.Opt[bool] `json:"transparentBackground,omitzero"`
	// Finder (corner) dot shape.
	//
	// Any of "square", "dot".
	CornerDotStyle string `json:"cornerDotStyle,omitzero"`
	// Finder (corner) square shape.
	//
	// Any of "square", "dot", "extra-rounded".
	CornerSquareStyle string `json:"cornerSquareStyle,omitzero"`
	// Module shape.
	//
	// Any of "square", "rounded", "dots", "classy", "classy-rounded", "extra-rounded".
	DotStyle string `json:"dotStyle,omitzero"`
	// Download frame.
	//
	// Any of "square", "rounded", "circle".
	FrameShape string `json:"frameShape,omitzero"`
	// A two-stop gradient fill for the QR modules.
	Gradient ShortLinkUpdateParamsQrGradient `json:"gradient,omitzero"`
	paramObj
}

func (r ShortLinkUpdateParamsQr) MarshalJSON() (data []byte, err error) {
	type shadow ShortLinkUpdateParamsQr
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ShortLinkUpdateParamsQr) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[ShortLinkUpdateParamsQr](
		"cornerDotStyle", "square", "dot",
	)
	apijson.RegisterFieldValidator[ShortLinkUpdateParamsQr](
		"cornerSquareStyle", "square", "dot", "extra-rounded",
	)
	apijson.RegisterFieldValidator[ShortLinkUpdateParamsQr](
		"dotStyle", "square", "rounded", "dots", "classy", "classy-rounded", "extra-rounded",
	)
	apijson.RegisterFieldValidator[ShortLinkUpdateParamsQr](
		"frameShape", "square", "rounded", "circle",
	)
}

// A two-stop gradient fill for the QR modules.
//
// The properties EndColor, StartColor, Type are required.
type ShortLinkUpdateParamsQrGradient struct {
	// Gradient end color.
	EndColor string `json:"endColor" api:"required"`
	// Gradient start color.
	StartColor string `json:"startColor" api:"required"`
	// Gradient type.
	//
	// Any of "linear", "radial".
	Type string `json:"type,omitzero" api:"required"`
	// Rotation in radians (linear gradients only).
	Rotation param.Opt[float64] `json:"rotation,omitzero"`
	paramObj
}

func (r ShortLinkUpdateParamsQrGradient) MarshalJSON() (data []byte, err error) {
	type shadow ShortLinkUpdateParamsQrGradient
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ShortLinkUpdateParamsQrGradient) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[ShortLinkUpdateParamsQrGradient](
		"type", "linear", "radial",
	)
}

// Whether the short link redirects. Omit to leave it unchanged; `null` is
// rejected.
type ShortLinkUpdateParamsStatus string

const (
	ShortLinkUpdateParamsStatusDisabled ShortLinkUpdateParamsStatus = "Disabled"
	ShortLinkUpdateParamsStatusEnabled  ShortLinkUpdateParamsStatus = "Enabled"
)

// Campaign (UTM) tags. Replaced as a whole when sent; send `null` to clear.
type ShortLinkUpdateParamsUtm struct {
	// The `utm_campaign` value recorded for the link.
	Campaign param.Opt[string] `json:"campaign,omitzero"`
	// The `utm_content` value.
	Content param.Opt[string] `json:"content,omitzero"`
	// The `utm_medium` value.
	Medium param.Opt[string] `json:"medium,omitzero"`
	// The `utm_source` value.
	Source param.Opt[string] `json:"source,omitzero"`
	// The `utm_term` value.
	Term param.Opt[string] `json:"term,omitzero"`
	paramObj
}

func (r ShortLinkUpdateParamsUtm) MarshalJSON() (data []byte, err error) {
	type shadow ShortLinkUpdateParamsUtm
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ShortLinkUpdateParamsUtm) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ShortLinkBatchParams struct {
	// The links to create, 1 to 200. Each takes the same fields as a single create.
	Links []ShortLinkBatchParamsLink `json:"links,omitzero" api:"required"`
	paramObj
}

func (r ShortLinkBatchParams) MarshalJSON() (data []byte, err error) {
	type shadow ShortLinkBatchParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ShortLinkBatchParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ShortLinkBatchParamsLink struct {
	// Custom code for the public URL: 3 to 50 lowercase letters, numbers, and single
	// hyphens. Codes are shared by every account, so one may already be taken. Omit to
	// get a generated code.
	Code param.Opt[string] `json:"code,omitzero"`
	// Human-readable name. Also sent as the tracked event name on every click or scan.
	Name param.Opt[string] `json:"name,omitzero"`
	// Destination URL the short link redirects to. Must be an http or https URL.
	RedirectURL param.Opt[string] `json:"redirectUrl,omitzero" format:"uri"`
	// When enabled, add saved published design campaign tags to the destination after
	// publishing. Defaults to true when omitted; null is rejected.
	ForwardUtmToDestination param.Opt[bool] `json:"forwardUtmToDestination,omitzero"`
	// QR code visual styling.
	Qr ShortLinkBatchParamsLinkQr `json:"qr,omitzero"`
	// Campaign (UTM) tags recorded when the link is opened.
	Utm ShortLinkBatchParamsLinkUtm `json:"utm,omitzero"`
	paramObj
}

func (r ShortLinkBatchParamsLink) MarshalJSON() (data []byte, err error) {
	type shadow ShortLinkBatchParamsLink
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ShortLinkBatchParamsLink) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// QR code visual styling.
type ShortLinkBatchParamsLinkQr struct {
	// Background color.
	BgColor param.Opt[string] `json:"bgColor,omitzero"`
	// Foreground (module) color.
	FgColor param.Opt[string] `json:"fgColor,omitzero"`
	// Base64 data URL of a centered logo overlay.
	Logo param.Opt[string] `json:"logo,omitzero"`
	// Logo size as a fraction of the QR.
	LogoSizeRatio param.Opt[float64] `json:"logoSizeRatio,omitzero"`
	// The selected preset theme id.
	Theme param.Opt[string] `json:"theme,omitzero"`
	// When true, the background is exported transparent.
	TransparentBackground param.Opt[bool] `json:"transparentBackground,omitzero"`
	// Finder (corner) dot shape.
	//
	// Any of "square", "dot".
	CornerDotStyle string `json:"cornerDotStyle,omitzero"`
	// Finder (corner) square shape.
	//
	// Any of "square", "dot", "extra-rounded".
	CornerSquareStyle string `json:"cornerSquareStyle,omitzero"`
	// Module shape.
	//
	// Any of "square", "rounded", "dots", "classy", "classy-rounded", "extra-rounded".
	DotStyle string `json:"dotStyle,omitzero"`
	// Download frame.
	//
	// Any of "square", "rounded", "circle".
	FrameShape string `json:"frameShape,omitzero"`
	// A two-stop gradient fill for the QR modules.
	Gradient ShortLinkBatchParamsLinkQrGradient `json:"gradient,omitzero"`
	paramObj
}

func (r ShortLinkBatchParamsLinkQr) MarshalJSON() (data []byte, err error) {
	type shadow ShortLinkBatchParamsLinkQr
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ShortLinkBatchParamsLinkQr) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[ShortLinkBatchParamsLinkQr](
		"cornerDotStyle", "square", "dot",
	)
	apijson.RegisterFieldValidator[ShortLinkBatchParamsLinkQr](
		"cornerSquareStyle", "square", "dot", "extra-rounded",
	)
	apijson.RegisterFieldValidator[ShortLinkBatchParamsLinkQr](
		"dotStyle", "square", "rounded", "dots", "classy", "classy-rounded", "extra-rounded",
	)
	apijson.RegisterFieldValidator[ShortLinkBatchParamsLinkQr](
		"frameShape", "square", "rounded", "circle",
	)
}

// A two-stop gradient fill for the QR modules.
//
// The properties EndColor, StartColor, Type are required.
type ShortLinkBatchParamsLinkQrGradient struct {
	// Gradient end color.
	EndColor string `json:"endColor" api:"required"`
	// Gradient start color.
	StartColor string `json:"startColor" api:"required"`
	// Gradient type.
	//
	// Any of "linear", "radial".
	Type string `json:"type,omitzero" api:"required"`
	// Rotation in radians (linear gradients only).
	Rotation param.Opt[float64] `json:"rotation,omitzero"`
	paramObj
}

func (r ShortLinkBatchParamsLinkQrGradient) MarshalJSON() (data []byte, err error) {
	type shadow ShortLinkBatchParamsLinkQrGradient
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ShortLinkBatchParamsLinkQrGradient) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[ShortLinkBatchParamsLinkQrGradient](
		"type", "linear", "radial",
	)
}

// Campaign (UTM) tags recorded when the link is opened.
type ShortLinkBatchParamsLinkUtm struct {
	// The `utm_campaign` value recorded for the link.
	Campaign param.Opt[string] `json:"campaign,omitzero"`
	// The `utm_content` value.
	Content param.Opt[string] `json:"content,omitzero"`
	// The `utm_medium` value.
	Medium param.Opt[string] `json:"medium,omitzero"`
	// The `utm_source` value.
	Source param.Opt[string] `json:"source,omitzero"`
	// The `utm_term` value.
	Term param.Opt[string] `json:"term,omitzero"`
	paramObj
}

func (r ShortLinkBatchParamsLinkUtm) MarshalJSON() (data []byte, err error) {
	type shadow ShortLinkBatchParamsLinkUtm
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ShortLinkBatchParamsLinkUtm) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ShortLinkCampaignResultsParams struct {
	// The campaign tag (`utm.campaign`) the links share. Matches the whole value and
	// is case-sensitive.
	Campaign string `query:"campaign" api:"required" json:"-"`
	// First day of the report, a UTC calendar day in `YYYY-MM-DD`.
	From string `query:"from" api:"required" json:"-"`
	// Last day of the report, a UTC calendar day in `YYYY-MM-DD`. The window can span
	// up to 92 days, or 31 with hourly buckets.
	To string `query:"to" api:"required" json:"-"`
	// Exclude bot traffic from the counts. Defaults to `true`.
	ExcludeBots param.Opt[bool] `query:"excludeBots,omitzero" json:"-"`
	// Time-series bucket size. Defaults to `DAILY`.
	//
	// Any of "DAILY", "HOURLY".
	Granularity ShortLinkCampaignResultsParamsGranularity `query:"granularity,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [ShortLinkCampaignResultsParams]'s query parameters as
// `url.Values`.
func (r ShortLinkCampaignResultsParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Time-series bucket size. Defaults to `DAILY`.
type ShortLinkCampaignResultsParamsGranularity string

const (
	ShortLinkCampaignResultsParamsGranularityDaily  ShortLinkCampaignResultsParamsGranularity = "DAILY"
	ShortLinkCampaignResultsParamsGranularityHourly ShortLinkCampaignResultsParamsGranularity = "HOURLY"
)

type ShortLinkResultsParams struct {
	// First day of the report, a UTC calendar day in `YYYY-MM-DD`.
	From string `query:"from" api:"required" json:"-"`
	// Last day of the report, a UTC calendar day in `YYYY-MM-DD`. The window can span
	// up to 92 days, or 31 with hourly buckets.
	To string `query:"to" api:"required" json:"-"`
	// Exclude bot traffic from the counts. Defaults to `true`.
	ExcludeBots param.Opt[bool] `query:"excludeBots,omitzero" json:"-"`
	// Time-series bucket size. Defaults to `DAILY`.
	//
	// Any of "DAILY", "HOURLY".
	Granularity ShortLinkResultsParamsGranularity `query:"granularity,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [ShortLinkResultsParams]'s query parameters as `url.Values`.
func (r ShortLinkResultsParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Time-series bucket size. Defaults to `DAILY`.
type ShortLinkResultsParamsGranularity string

const (
	ShortLinkResultsParamsGranularityDaily  ShortLinkResultsParamsGranularity = "DAILY"
	ShortLinkResultsParamsGranularityHourly ShortLinkResultsParamsGranularity = "HOURLY"
)
