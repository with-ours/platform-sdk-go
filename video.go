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

// VideoService contains methods and other services that help with interacting with
// the ours-privacy-platform API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewVideoService] method instead.
type VideoService struct {
	Options []option.RequestOption
}

// NewVideoService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewVideoService(opts ...option.RequestOption) (r VideoService) {
	r = VideoService{}
	r.Options = opts
	return
}

// List videos for the account, newest first. Supports cursor pagination and an
// optional case-insensitive title filter. Requires API-key scope or current OAuth
// user permission: media:list
func (r *VideoService) List(ctx context.Context, query VideoListParams, opts ...option.RequestOption) (res *pagination.Cursor[VideoListResponse], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "rest/v1/videos"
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

// List videos for the account, newest first. Supports cursor pagination and an
// optional case-insensitive title filter. Requires API-key scope or current OAuth
// user permission: media:list
func (r *VideoService) ListAutoPaging(ctx context.Context, query VideoListParams, opts ...option.RequestOption) *pagination.CursorAutoPager[VideoListResponse] {
	return pagination.NewCursorAutoPager(r.List(ctx, query, opts...))
}

// Create a video record and return a temporary upload target for the original MP4
// or WebM file. PUT the file to the returned URL with the exact `Content-Type`
// header in `upload.contentType`, then poll the video to observe processing
// progress. Requires API-key scope or current OAuth user permission: media:create
func (r *VideoService) New(ctx context.Context, body VideoNewParams, opts ...option.RequestOption) (res *VideoNewResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "rest/v1/videos"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Fetch a video and its current playback asset availability. The processed video,
// poster, and transcript are prepared asynchronously after upload. Requires
// API-key scope or current OAuth user permission: media:find
func (r *VideoService) Get(ctx context.Context, id string, opts ...option.RequestOption) (res *VideoGetResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/videos/%s", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Partially update video metadata. Only fields included in the body change; send
// `null` to clear a nullable field. Requires API-key scope or current OAuth user
// permission: media:update
func (r *VideoService) Update(ctx context.Context, id string, body VideoUpdateParams, opts ...option.RequestOption) (res *VideoUpdateResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/videos/%s", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, body, &res, opts...)
	return res, err
}

// Delete a video and its related assets. Requires API-key scope or current OAuth
// user permission: media:delete
func (r *VideoService) Delete(ctx context.Context, id string, opts ...option.RequestOption) (res *VideoDeleteResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/videos/%s", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &res, opts...)
	return res, err
}

// Return a temporary upload target for replacing this video’s original MP4 or WebM
// source. PUT the file to the returned URL with the exact `Content-Type` header in
// `contentType`, then poll the video to observe processing progress. Requires
// API-key scope or current OAuth user permission: media:update
func (r *VideoService) Upload(ctx context.Context, id string, body VideoUploadParams, opts ...option.RequestOption) (res *VideoUploadResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/videos/%s/upload", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Read the current WebVTT transcript. Transcript text is available wherever the
// video is embedded, so do not include PHI or other confidential information.
// Requires API-key scope or current OAuth user permission: media:find
func (r *VideoService) Transcript(ctx context.Context, id string, query VideoTranscriptParams, opts ...option.RequestOption) (res *VideoTranscriptResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/videos/%s/transcript", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Replace the transcript with VTT or SRT text. SRT is normalized to WebVTT.
// Transcript text is available wherever the video is embedded, so do not include
// PHI or other confidential information. Requires API-key scope or current OAuth
// user permission: media:update
func (r *VideoService) UpdateTranscript(ctx context.Context, id string, body VideoUpdateTranscriptParams, opts ...option.RequestOption) (res *VideoUpdateTranscriptResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/videos/%s/transcript", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, body, &res, opts...)
	return res, err
}

// Queue a target-language caption translation. Specify replace to explicitly
// overwrite a track. Requires API-key scope or current OAuth user permission:
// media:update
func (r *VideoService) RequestCaptionTranslation(ctx context.Context, id string, body VideoRequestCaptionTranslationParams, opts ...option.RequestOption) (res *VideoRequestCaptionTranslationResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/videos/%s/translate", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Cancel a queued or in-progress language translation without modifying other
// tracks. Requires API-key scope or current OAuth user permission: media:update
func (r *VideoService) CancelCaptionTranslation(ctx context.Context, id string, body VideoCancelCaptionTranslationParams, opts ...option.RequestOption) (res *VideoCancelCaptionTranslationResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/videos/%s/cancel-translation", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Return per-video starts, unique viewers, completion rate, and average watch time
// for a date window. Optionally filter to one video with `videoId`; omit it to
// include all account videos. This derived report uses `limit` and `offset`
// pagination; `total` is the number of rows returned through the current offset,
// not a total match count. Requires API-key scope or current OAuth user
// permission: report:video-analytics
func (r *VideoService) Analytics(ctx context.Context, query VideoAnalyticsParams, opts ...option.RequestOption) (res *VideoAnalyticsResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "rest/v1/videos/analytics"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Return daily or hourly starts, unique viewers, completions, and completion rate
// for one video. Daily windows support up to 90 days; hourly windows support up to
// 14 days. Requires API-key scope or current OAuth user permission:
// report:video-analytics
func (r *VideoService) AnalyticsTimeseries(ctx context.Context, id string, query VideoAnalyticsTimeseriesParams, opts ...option.RequestOption) (res *VideoAnalyticsTimeseriesResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/videos/%s/analytics", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

type VideoListResponse struct {
	ID                    string                          `json:"id" api:"required"`
	AccountID             string                          `json:"accountId" api:"required"`
	CaptionTracks         []VideoListResponseCaptionTrack `json:"captionTracks" api:"required"`
	CreatedAt             string                          `json:"createdAt" api:"required"`
	Type                  string                          `json:"type" api:"required"`
	CaptionsUpdatedAt     string                          `json:"captionsUpdatedAt" api:"nullable"`
	CaptionsUpdatedByName string                          `json:"captionsUpdatedByName" api:"nullable"`
	Description           string                          `json:"description" api:"nullable"`
	Duration              float64                         `json:"duration" api:"nullable"`
	// Organization folder this video is filed in, or `null` when unassigned.
	FolderID           string  `json:"folderId" api:"nullable"`
	HasVideoUpload     bool    `json:"hasVideoUpload" api:"nullable"`
	Height             float64 `json:"height" api:"nullable"`
	Name               string  `json:"name" api:"nullable"`
	SourceLanguageCode string  `json:"sourceLanguageCode" api:"nullable"`
	UpdatedAt          string  `json:"updatedAt" api:"nullable"`
	Width              float64 `json:"width" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                    respjson.Field
		AccountID             respjson.Field
		CaptionTracks         respjson.Field
		CreatedAt             respjson.Field
		Type                  respjson.Field
		CaptionsUpdatedAt     respjson.Field
		CaptionsUpdatedByName respjson.Field
		Description           respjson.Field
		Duration              respjson.Field
		FolderID              respjson.Field
		HasVideoUpload        respjson.Field
		Height                respjson.Field
		Name                  respjson.Field
		SourceLanguageCode    respjson.Field
		UpdatedAt             respjson.Field
		Width                 respjson.Field
		ExtraFields           map[string]respjson.Field
		raw                   string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VideoListResponse) RawJSON() string { return r.JSON.raw }
func (r *VideoListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type VideoListResponseCaptionTrack struct {
	IsMachineTranslated bool   `json:"isMachineTranslated" api:"required"`
	Label               string `json:"label" api:"required"`
	LanguageCode        string `json:"languageCode" api:"required"`
	Origin              string `json:"origin" api:"required"`
	Status              string `json:"status" api:"required"`
	URL                 string `json:"url" api:"required"`
	HumanEditedAt       string `json:"humanEditedAt" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		IsMachineTranslated respjson.Field
		Label               respjson.Field
		LanguageCode        respjson.Field
		Origin              respjson.Field
		Status              respjson.Field
		URL                 respjson.Field
		HumanEditedAt       respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VideoListResponseCaptionTrack) RawJSON() string { return r.JSON.raw }
func (r *VideoListResponseCaptionTrack) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type VideoNewResponse struct {
	ID                    string                         `json:"id" api:"required"`
	AccountID             string                         `json:"accountId" api:"required"`
	CaptionTracks         []VideoNewResponseCaptionTrack `json:"captionTracks" api:"required"`
	CreatedAt             string                         `json:"createdAt" api:"required"`
	Type                  string                         `json:"type" api:"required"`
	Upload                VideoNewResponseUpload         `json:"upload" api:"required"`
	CaptionsUpdatedAt     string                         `json:"captionsUpdatedAt" api:"nullable"`
	CaptionsUpdatedByName string                         `json:"captionsUpdatedByName" api:"nullable"`
	Description           string                         `json:"description" api:"nullable"`
	Duration              float64                        `json:"duration" api:"nullable"`
	// Organization folder this video is filed in, or `null` when unassigned.
	FolderID           string  `json:"folderId" api:"nullable"`
	HasVideoUpload     bool    `json:"hasVideoUpload" api:"nullable"`
	Height             float64 `json:"height" api:"nullable"`
	Name               string  `json:"name" api:"nullable"`
	SourceLanguageCode string  `json:"sourceLanguageCode" api:"nullable"`
	UpdatedAt          string  `json:"updatedAt" api:"nullable"`
	Width              float64 `json:"width" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                    respjson.Field
		AccountID             respjson.Field
		CaptionTracks         respjson.Field
		CreatedAt             respjson.Field
		Type                  respjson.Field
		Upload                respjson.Field
		CaptionsUpdatedAt     respjson.Field
		CaptionsUpdatedByName respjson.Field
		Description           respjson.Field
		Duration              respjson.Field
		FolderID              respjson.Field
		HasVideoUpload        respjson.Field
		Height                respjson.Field
		Name                  respjson.Field
		SourceLanguageCode    respjson.Field
		UpdatedAt             respjson.Field
		Width                 respjson.Field
		ExtraFields           map[string]respjson.Field
		raw                   string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VideoNewResponse) RawJSON() string { return r.JSON.raw }
func (r *VideoNewResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type VideoNewResponseCaptionTrack struct {
	IsMachineTranslated bool   `json:"isMachineTranslated" api:"required"`
	Label               string `json:"label" api:"required"`
	LanguageCode        string `json:"languageCode" api:"required"`
	Origin              string `json:"origin" api:"required"`
	Status              string `json:"status" api:"required"`
	URL                 string `json:"url" api:"required"`
	HumanEditedAt       string `json:"humanEditedAt" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		IsMachineTranslated respjson.Field
		Label               respjson.Field
		LanguageCode        respjson.Field
		Origin              respjson.Field
		Status              respjson.Field
		URL                 respjson.Field
		HumanEditedAt       respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VideoNewResponseCaptionTrack) RawJSON() string { return r.JSON.raw }
func (r *VideoNewResponseCaptionTrack) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type VideoNewResponseUpload struct {
	// Required Content-Type header for the signed PUT.
	//
	// Any of "video/mp4", "video/webm".
	ContentType string `json:"contentType" api:"required"`
	// Any of "MP4", "WEBM".
	MimeType VideoNewResponseUploadMimeType `json:"mimeType" api:"required"`
	URL      string                         `json:"url" api:"required" format:"uri"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ContentType respjson.Field
		MimeType    respjson.Field
		URL         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VideoNewResponseUpload) RawJSON() string { return r.JSON.raw }
func (r *VideoNewResponseUpload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type VideoNewResponseUploadMimeType string

const (
	VideoNewResponseUploadMimeTypeMP4  VideoNewResponseUploadMimeType = "MP4"
	VideoNewResponseUploadMimeTypeWebm VideoNewResponseUploadMimeType = "WEBM"
)

type VideoGetResponse struct {
	ID                    string                         `json:"id" api:"required"`
	AccountID             string                         `json:"accountId" api:"required"`
	CaptionTracks         []VideoGetResponseCaptionTrack `json:"captionTracks" api:"required"`
	CreatedAt             string                         `json:"createdAt" api:"required"`
	Type                  string                         `json:"type" api:"required"`
	CaptionsUpdatedAt     string                         `json:"captionsUpdatedAt" api:"nullable"`
	CaptionsUpdatedByName string                         `json:"captionsUpdatedByName" api:"nullable"`
	Description           string                         `json:"description" api:"nullable"`
	Duration              float64                        `json:"duration" api:"nullable"`
	// Organization folder this video is filed in, or `null` when unassigned.
	FolderID           string  `json:"folderId" api:"nullable"`
	HasVideoUpload     bool    `json:"hasVideoUpload" api:"nullable"`
	Height             float64 `json:"height" api:"nullable"`
	Name               string  `json:"name" api:"nullable"`
	ResolvedValues     any     `json:"resolvedValues" api:"nullable"`
	SourceLanguageCode string  `json:"sourceLanguageCode" api:"nullable"`
	UpdatedAt          string  `json:"updatedAt" api:"nullable"`
	Width              float64 `json:"width" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                    respjson.Field
		AccountID             respjson.Field
		CaptionTracks         respjson.Field
		CreatedAt             respjson.Field
		Type                  respjson.Field
		CaptionsUpdatedAt     respjson.Field
		CaptionsUpdatedByName respjson.Field
		Description           respjson.Field
		Duration              respjson.Field
		FolderID              respjson.Field
		HasVideoUpload        respjson.Field
		Height                respjson.Field
		Name                  respjson.Field
		ResolvedValues        respjson.Field
		SourceLanguageCode    respjson.Field
		UpdatedAt             respjson.Field
		Width                 respjson.Field
		ExtraFields           map[string]respjson.Field
		raw                   string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VideoGetResponse) RawJSON() string { return r.JSON.raw }
func (r *VideoGetResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type VideoGetResponseCaptionTrack struct {
	IsMachineTranslated bool   `json:"isMachineTranslated" api:"required"`
	Label               string `json:"label" api:"required"`
	LanguageCode        string `json:"languageCode" api:"required"`
	Origin              string `json:"origin" api:"required"`
	Status              string `json:"status" api:"required"`
	URL                 string `json:"url" api:"required"`
	HumanEditedAt       string `json:"humanEditedAt" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		IsMachineTranslated respjson.Field
		Label               respjson.Field
		LanguageCode        respjson.Field
		Origin              respjson.Field
		Status              respjson.Field
		URL                 respjson.Field
		HumanEditedAt       respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VideoGetResponseCaptionTrack) RawJSON() string { return r.JSON.raw }
func (r *VideoGetResponseCaptionTrack) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type VideoUpdateResponse struct {
	ID                    string                            `json:"id" api:"required"`
	AccountID             string                            `json:"accountId" api:"required"`
	CaptionTracks         []VideoUpdateResponseCaptionTrack `json:"captionTracks" api:"required"`
	CreatedAt             string                            `json:"createdAt" api:"required"`
	Type                  string                            `json:"type" api:"required"`
	CaptionsUpdatedAt     string                            `json:"captionsUpdatedAt" api:"nullable"`
	CaptionsUpdatedByName string                            `json:"captionsUpdatedByName" api:"nullable"`
	Description           string                            `json:"description" api:"nullable"`
	Duration              float64                           `json:"duration" api:"nullable"`
	// Organization folder this video is filed in, or `null` when unassigned.
	FolderID           string  `json:"folderId" api:"nullable"`
	HasVideoUpload     bool    `json:"hasVideoUpload" api:"nullable"`
	Height             float64 `json:"height" api:"nullable"`
	Name               string  `json:"name" api:"nullable"`
	SourceLanguageCode string  `json:"sourceLanguageCode" api:"nullable"`
	UpdatedAt          string  `json:"updatedAt" api:"nullable"`
	Width              float64 `json:"width" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                    respjson.Field
		AccountID             respjson.Field
		CaptionTracks         respjson.Field
		CreatedAt             respjson.Field
		Type                  respjson.Field
		CaptionsUpdatedAt     respjson.Field
		CaptionsUpdatedByName respjson.Field
		Description           respjson.Field
		Duration              respjson.Field
		FolderID              respjson.Field
		HasVideoUpload        respjson.Field
		Height                respjson.Field
		Name                  respjson.Field
		SourceLanguageCode    respjson.Field
		UpdatedAt             respjson.Field
		Width                 respjson.Field
		ExtraFields           map[string]respjson.Field
		raw                   string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VideoUpdateResponse) RawJSON() string { return r.JSON.raw }
func (r *VideoUpdateResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type VideoUpdateResponseCaptionTrack struct {
	IsMachineTranslated bool   `json:"isMachineTranslated" api:"required"`
	Label               string `json:"label" api:"required"`
	LanguageCode        string `json:"languageCode" api:"required"`
	Origin              string `json:"origin" api:"required"`
	Status              string `json:"status" api:"required"`
	URL                 string `json:"url" api:"required"`
	HumanEditedAt       string `json:"humanEditedAt" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		IsMachineTranslated respjson.Field
		Label               respjson.Field
		LanguageCode        respjson.Field
		Origin              respjson.Field
		Status              respjson.Field
		URL                 respjson.Field
		HumanEditedAt       respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VideoUpdateResponseCaptionTrack) RawJSON() string { return r.JSON.raw }
func (r *VideoUpdateResponseCaptionTrack) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type VideoDeleteResponse struct {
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
func (r VideoDeleteResponse) RawJSON() string { return r.JSON.raw }
func (r *VideoDeleteResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type VideoUploadResponse struct {
	// Required Content-Type header for the signed PUT.
	//
	// Any of "video/mp4", "video/webm".
	ContentType VideoUploadResponseContentType `json:"contentType" api:"required"`
	// Any of "MP4", "WEBM".
	MimeType VideoUploadResponseMimeType `json:"mimeType" api:"required"`
	URL      string                      `json:"url" api:"required" format:"uri"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ContentType respjson.Field
		MimeType    respjson.Field
		URL         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VideoUploadResponse) RawJSON() string { return r.JSON.raw }
func (r *VideoUploadResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Required Content-Type header for the signed PUT.
type VideoUploadResponseContentType string

const (
	VideoUploadResponseContentTypeVideoMP4  VideoUploadResponseContentType = "video/mp4"
	VideoUploadResponseContentTypeVideoWebm VideoUploadResponseContentType = "video/webm"
)

type VideoUploadResponseMimeType string

const (
	VideoUploadResponseMimeTypeMP4  VideoUploadResponseMimeType = "MP4"
	VideoUploadResponseMimeTypeWebm VideoUploadResponseMimeType = "WEBM"
)

type VideoTranscriptResponse struct {
	Content string `json:"content" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Content     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VideoTranscriptResponse) RawJSON() string { return r.JSON.raw }
func (r *VideoTranscriptResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type VideoUpdateTranscriptResponse struct {
	ID                    string                                      `json:"id" api:"required"`
	AccountID             string                                      `json:"accountId" api:"required"`
	CaptionTracks         []VideoUpdateTranscriptResponseCaptionTrack `json:"captionTracks" api:"required"`
	CreatedAt             string                                      `json:"createdAt" api:"required"`
	Type                  string                                      `json:"type" api:"required"`
	CaptionsUpdatedAt     string                                      `json:"captionsUpdatedAt" api:"nullable"`
	CaptionsUpdatedByName string                                      `json:"captionsUpdatedByName" api:"nullable"`
	Description           string                                      `json:"description" api:"nullable"`
	Duration              float64                                     `json:"duration" api:"nullable"`
	// Organization folder this video is filed in, or `null` when unassigned.
	FolderID           string  `json:"folderId" api:"nullable"`
	HasVideoUpload     bool    `json:"hasVideoUpload" api:"nullable"`
	Height             float64 `json:"height" api:"nullable"`
	Name               string  `json:"name" api:"nullable"`
	SourceLanguageCode string  `json:"sourceLanguageCode" api:"nullable"`
	UpdatedAt          string  `json:"updatedAt" api:"nullable"`
	Width              float64 `json:"width" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                    respjson.Field
		AccountID             respjson.Field
		CaptionTracks         respjson.Field
		CreatedAt             respjson.Field
		Type                  respjson.Field
		CaptionsUpdatedAt     respjson.Field
		CaptionsUpdatedByName respjson.Field
		Description           respjson.Field
		Duration              respjson.Field
		FolderID              respjson.Field
		HasVideoUpload        respjson.Field
		Height                respjson.Field
		Name                  respjson.Field
		SourceLanguageCode    respjson.Field
		UpdatedAt             respjson.Field
		Width                 respjson.Field
		ExtraFields           map[string]respjson.Field
		raw                   string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VideoUpdateTranscriptResponse) RawJSON() string { return r.JSON.raw }
func (r *VideoUpdateTranscriptResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type VideoUpdateTranscriptResponseCaptionTrack struct {
	IsMachineTranslated bool   `json:"isMachineTranslated" api:"required"`
	Label               string `json:"label" api:"required"`
	LanguageCode        string `json:"languageCode" api:"required"`
	Origin              string `json:"origin" api:"required"`
	Status              string `json:"status" api:"required"`
	URL                 string `json:"url" api:"required"`
	HumanEditedAt       string `json:"humanEditedAt" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		IsMachineTranslated respjson.Field
		Label               respjson.Field
		LanguageCode        respjson.Field
		Origin              respjson.Field
		Status              respjson.Field
		URL                 respjson.Field
		HumanEditedAt       respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VideoUpdateTranscriptResponseCaptionTrack) RawJSON() string { return r.JSON.raw }
func (r *VideoUpdateTranscriptResponseCaptionTrack) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type VideoRequestCaptionTranslationResponse struct {
	ID            string                                               `json:"id" api:"required"`
	AccountID     string                                               `json:"accountId" api:"required"`
	CaptionTracks []VideoRequestCaptionTranslationResponseCaptionTrack `json:"captionTracks" api:"required"`
	CreatedAt     string                                               `json:"createdAt" api:"required"`
	// Any of "Video".
	Type                  VideoRequestCaptionTranslationResponseType `json:"type" api:"required"`
	CaptionsUpdatedAt     string                                     `json:"captionsUpdatedAt" api:"nullable"`
	CaptionsUpdatedByName string                                     `json:"captionsUpdatedByName" api:"nullable"`
	Description           string                                     `json:"description" api:"nullable"`
	Duration              float64                                    `json:"duration" api:"nullable"`
	// Organization folder this video is filed in, or `null` when unassigned.
	FolderID           string  `json:"folderId" api:"nullable"`
	HasVideoUpload     bool    `json:"hasVideoUpload" api:"nullable"`
	Height             float64 `json:"height" api:"nullable"`
	Name               string  `json:"name" api:"nullable"`
	SourceLanguageCode string  `json:"sourceLanguageCode" api:"nullable"`
	UpdatedAt          string  `json:"updatedAt" api:"nullable"`
	Width              float64 `json:"width" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                    respjson.Field
		AccountID             respjson.Field
		CaptionTracks         respjson.Field
		CreatedAt             respjson.Field
		Type                  respjson.Field
		CaptionsUpdatedAt     respjson.Field
		CaptionsUpdatedByName respjson.Field
		Description           respjson.Field
		Duration              respjson.Field
		FolderID              respjson.Field
		HasVideoUpload        respjson.Field
		Height                respjson.Field
		Name                  respjson.Field
		SourceLanguageCode    respjson.Field
		UpdatedAt             respjson.Field
		Width                 respjson.Field
		ExtraFields           map[string]respjson.Field
		raw                   string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VideoRequestCaptionTranslationResponse) RawJSON() string { return r.JSON.raw }
func (r *VideoRequestCaptionTranslationResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type VideoRequestCaptionTranslationResponseCaptionTrack struct {
	IsMachineTranslated bool   `json:"isMachineTranslated" api:"required"`
	Label               string `json:"label" api:"required"`
	LanguageCode        string `json:"languageCode" api:"required"`
	Origin              string `json:"origin" api:"required"`
	Status              string `json:"status" api:"required"`
	URL                 string `json:"url" api:"required"`
	HumanEditedAt       string `json:"humanEditedAt" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		IsMachineTranslated respjson.Field
		Label               respjson.Field
		LanguageCode        respjson.Field
		Origin              respjson.Field
		Status              respjson.Field
		URL                 respjson.Field
		HumanEditedAt       respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VideoRequestCaptionTranslationResponseCaptionTrack) RawJSON() string { return r.JSON.raw }
func (r *VideoRequestCaptionTranslationResponseCaptionTrack) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type VideoRequestCaptionTranslationResponseType string

const (
	VideoRequestCaptionTranslationResponseTypeVideo VideoRequestCaptionTranslationResponseType = "Video"
)

type VideoCancelCaptionTranslationResponse struct {
	ID            string                                              `json:"id" api:"required"`
	AccountID     string                                              `json:"accountId" api:"required"`
	CaptionTracks []VideoCancelCaptionTranslationResponseCaptionTrack `json:"captionTracks" api:"required"`
	CreatedAt     string                                              `json:"createdAt" api:"required"`
	// Any of "Video".
	Type                  VideoCancelCaptionTranslationResponseType `json:"type" api:"required"`
	CaptionsUpdatedAt     string                                    `json:"captionsUpdatedAt" api:"nullable"`
	CaptionsUpdatedByName string                                    `json:"captionsUpdatedByName" api:"nullable"`
	Description           string                                    `json:"description" api:"nullable"`
	Duration              float64                                   `json:"duration" api:"nullable"`
	// Organization folder this video is filed in, or `null` when unassigned.
	FolderID           string  `json:"folderId" api:"nullable"`
	HasVideoUpload     bool    `json:"hasVideoUpload" api:"nullable"`
	Height             float64 `json:"height" api:"nullable"`
	Name               string  `json:"name" api:"nullable"`
	SourceLanguageCode string  `json:"sourceLanguageCode" api:"nullable"`
	UpdatedAt          string  `json:"updatedAt" api:"nullable"`
	Width              float64 `json:"width" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                    respjson.Field
		AccountID             respjson.Field
		CaptionTracks         respjson.Field
		CreatedAt             respjson.Field
		Type                  respjson.Field
		CaptionsUpdatedAt     respjson.Field
		CaptionsUpdatedByName respjson.Field
		Description           respjson.Field
		Duration              respjson.Field
		FolderID              respjson.Field
		HasVideoUpload        respjson.Field
		Height                respjson.Field
		Name                  respjson.Field
		SourceLanguageCode    respjson.Field
		UpdatedAt             respjson.Field
		Width                 respjson.Field
		ExtraFields           map[string]respjson.Field
		raw                   string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VideoCancelCaptionTranslationResponse) RawJSON() string { return r.JSON.raw }
func (r *VideoCancelCaptionTranslationResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type VideoCancelCaptionTranslationResponseCaptionTrack struct {
	IsMachineTranslated bool   `json:"isMachineTranslated" api:"required"`
	Label               string `json:"label" api:"required"`
	LanguageCode        string `json:"languageCode" api:"required"`
	Origin              string `json:"origin" api:"required"`
	Status              string `json:"status" api:"required"`
	URL                 string `json:"url" api:"required"`
	HumanEditedAt       string `json:"humanEditedAt" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		IsMachineTranslated respjson.Field
		Label               respjson.Field
		LanguageCode        respjson.Field
		Origin              respjson.Field
		Status              respjson.Field
		URL                 respjson.Field
		HumanEditedAt       respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VideoCancelCaptionTranslationResponseCaptionTrack) RawJSON() string { return r.JSON.raw }
func (r *VideoCancelCaptionTranslationResponseCaptionTrack) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type VideoCancelCaptionTranslationResponseType string

const (
	VideoCancelCaptionTranslationResponseTypeVideo VideoCancelCaptionTranslationResponseType = "Video"
)

type VideoAnalyticsResponse struct {
	HasMore bool                         `json:"hasMore" api:"required"`
	Items   []VideoAnalyticsResponseItem `json:"items" api:"required"`
	Total   int64                        `json:"total" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		HasMore     respjson.Field
		Items       respjson.Field
		Total       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VideoAnalyticsResponse) RawJSON() string { return r.JSON.raw }
func (r *VideoAnalyticsResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type VideoAnalyticsResponseItem struct {
	AvgVideoDurationSeconds float64 `json:"avgVideoDurationSeconds" api:"required"`
	AvgWatchTimeSeconds     float64 `json:"avgWatchTimeSeconds" api:"required"`
	CompletionRate          float64 `json:"completionRate" api:"required"`
	UniqueViewers           int64   `json:"uniqueViewers" api:"required"`
	VideoStarts             int64   `json:"videoStarts" api:"required"`
	VideoTitle              string  `json:"videoTitle" api:"required"`
	VideoID                 string  `json:"videoId" api:"nullable"`
	VideoURL                string  `json:"videoUrl" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AvgVideoDurationSeconds respjson.Field
		AvgWatchTimeSeconds     respjson.Field
		CompletionRate          respjson.Field
		UniqueViewers           respjson.Field
		VideoStarts             respjson.Field
		VideoTitle              respjson.Field
		VideoID                 respjson.Field
		VideoURL                respjson.Field
		ExtraFields             map[string]respjson.Field
		raw                     string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VideoAnalyticsResponseItem) RawJSON() string { return r.JSON.raw }
func (r *VideoAnalyticsResponseItem) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type VideoAnalyticsTimeseriesResponse struct {
	Items []VideoAnalyticsTimeseriesResponseItem `json:"items" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Items       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VideoAnalyticsTimeseriesResponse) RawJSON() string { return r.JSON.raw }
func (r *VideoAnalyticsTimeseriesResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type VideoAnalyticsTimeseriesResponseItem struct {
	CompletionRate float64 `json:"completionRate" api:"required"`
	Completions    int64   `json:"completions" api:"required"`
	DateTime       string  `json:"dateTime" api:"required"`
	UniqueViewers  int64   `json:"uniqueViewers" api:"required"`
	VideoStarts    int64   `json:"videoStarts" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CompletionRate respjson.Field
		Completions    respjson.Field
		DateTime       respjson.Field
		UniqueViewers  respjson.Field
		VideoStarts    respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VideoAnalyticsTimeseriesResponseItem) RawJSON() string { return r.JSON.raw }
func (r *VideoAnalyticsTimeseriesResponseItem) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type VideoListParams struct {
	// Maximum number of items to return. Defaults to 25; values below 1 are clamped to
	// 1 and values above 100 are clamped to 100.
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// Opaque pagination cursor from pagination.nextCursor in the previous response. Do
	// not decode or modify it. Malformed cursors return 400 Bad Request.
	Cursor param.Opt[string] `query:"cursor,omitzero" json:"-"`
	// Case-insensitive substring match on the video title.
	NameContains param.Opt[string] `query:"nameContains,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [VideoListParams]'s query parameters as `url.Values`.
func (r VideoListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type VideoNewParams struct {
	// Format of the original video upload: `MP4` or `WEBM`.
	//
	// Any of "MP4", "WEBM".
	MimeType    VideoNewParamsMimeType `json:"mimeType,omitzero" api:"required"`
	Description param.Opt[string]      `json:"description,omitzero"`
	// Video title. Defaults to `New Video` when omitted.
	Name               param.Opt[string] `json:"name,omitzero"`
	SourceLanguageCode param.Opt[string] `json:"sourceLanguageCode,omitzero"`
	paramObj
}

func (r VideoNewParams) MarshalJSON() (data []byte, err error) {
	type shadow VideoNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *VideoNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Format of the original video upload: `MP4` or `WEBM`.
type VideoNewParamsMimeType string

const (
	VideoNewParamsMimeTypeMP4  VideoNewParamsMimeType = "MP4"
	VideoNewParamsMimeTypeWebm VideoNewParamsMimeType = "WEBM"
)

type VideoUpdateParams struct {
	Description    param.Opt[string]  `json:"description,omitzero"`
	Duration       param.Opt[float64] `json:"duration,omitzero"`
	HasVideoUpload param.Opt[bool]    `json:"hasVideoUpload,omitzero"`
	Height         param.Opt[float64] `json:"height,omitzero"`
	Name           param.Opt[string]  `json:"name,omitzero"`
	Width          param.Opt[float64] `json:"width,omitzero"`
	paramObj
}

func (r VideoUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow VideoUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *VideoUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type VideoUploadParams struct {
	// Format of the replacement original video: `MP4` or `WEBM`.
	//
	// Any of "MP4", "WEBM".
	MimeType           VideoUploadParamsMimeType `json:"mimeType,omitzero" api:"required"`
	SourceLanguageCode param.Opt[string]         `json:"sourceLanguageCode,omitzero"`
	paramObj
}

func (r VideoUploadParams) MarshalJSON() (data []byte, err error) {
	type shadow VideoUploadParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *VideoUploadParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Format of the replacement original video: `MP4` or `WEBM`.
type VideoUploadParamsMimeType string

const (
	VideoUploadParamsMimeTypeMP4  VideoUploadParamsMimeType = "MP4"
	VideoUploadParamsMimeTypeWebm VideoUploadParamsMimeType = "WEBM"
)

type VideoTranscriptParams struct {
	LanguageCode param.Opt[string] `query:"languageCode,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [VideoTranscriptParams]'s query parameters as `url.Values`.
func (r VideoTranscriptParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type VideoUpdateTranscriptParams struct {
	// Transcript text, limited to 1 MB.
	Content string `json:"content" api:"required"`
	// Transcript source format. SRT content is normalized to WebVTT before it is
	// saved.
	//
	// Any of "SRT", "VTT".
	Format VideoUpdateTranscriptParamsFormat `json:"format,omitzero" api:"required"`
	// Caption track language to replace. Omit or send `null` to replace the source
	// transcript in the video's source language (`en` when none is set); another
	// language edits that translated track.
	//
	// Any of "af", "sq", "am", "ar", "hy", "az", "bn", "bs", "bg", "ca", "zh",
	// "zh-TW", "hr", "cs", "da", "fa-AF", "nl", "en", "et", "fa", "tl", "fi", "fr",
	// "fr-CA", "ka", "de", "el", "gu", "ht", "ha", "he", "hi", "hu", "is", "id", "ga",
	// "it", "ja", "kn", "kk", "ko", "lv", "lt", "mk", "ms", "ml", "mt", "mr", "mn",
	// "no", "ps", "pl", "pt", "pt-PT", "pa", "ro", "ru", "sr", "si", "sk", "sl", "so",
	// "es", "es-MX", "sw", "sv", "ta", "te", "th", "tr", "uk", "ur", "uz", "vi", "cy".
	LanguageCode VideoUpdateTranscriptParamsLanguageCode `json:"languageCode,omitzero"`
	paramObj
}

func (r VideoUpdateTranscriptParams) MarshalJSON() (data []byte, err error) {
	type shadow VideoUpdateTranscriptParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *VideoUpdateTranscriptParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Transcript source format. SRT content is normalized to WebVTT before it is
// saved.
type VideoUpdateTranscriptParamsFormat string

const (
	VideoUpdateTranscriptParamsFormatSrt VideoUpdateTranscriptParamsFormat = "SRT"
	VideoUpdateTranscriptParamsFormatVtt VideoUpdateTranscriptParamsFormat = "VTT"
)

// Caption track language to replace. Omit or send `null` to replace the source
// transcript in the video's source language (`en` when none is set); another
// language edits that translated track.
type VideoUpdateTranscriptParamsLanguageCode string

const (
	VideoUpdateTranscriptParamsLanguageCodeAf   VideoUpdateTranscriptParamsLanguageCode = "af"
	VideoUpdateTranscriptParamsLanguageCodeSq   VideoUpdateTranscriptParamsLanguageCode = "sq"
	VideoUpdateTranscriptParamsLanguageCodeAm   VideoUpdateTranscriptParamsLanguageCode = "am"
	VideoUpdateTranscriptParamsLanguageCodeAr   VideoUpdateTranscriptParamsLanguageCode = "ar"
	VideoUpdateTranscriptParamsLanguageCodeHy   VideoUpdateTranscriptParamsLanguageCode = "hy"
	VideoUpdateTranscriptParamsLanguageCodeAz   VideoUpdateTranscriptParamsLanguageCode = "az"
	VideoUpdateTranscriptParamsLanguageCodeBn   VideoUpdateTranscriptParamsLanguageCode = "bn"
	VideoUpdateTranscriptParamsLanguageCodeBs   VideoUpdateTranscriptParamsLanguageCode = "bs"
	VideoUpdateTranscriptParamsLanguageCodeBg   VideoUpdateTranscriptParamsLanguageCode = "bg"
	VideoUpdateTranscriptParamsLanguageCodeCa   VideoUpdateTranscriptParamsLanguageCode = "ca"
	VideoUpdateTranscriptParamsLanguageCodeZh   VideoUpdateTranscriptParamsLanguageCode = "zh"
	VideoUpdateTranscriptParamsLanguageCodeZhTw VideoUpdateTranscriptParamsLanguageCode = "zh-TW"
	VideoUpdateTranscriptParamsLanguageCodeHr   VideoUpdateTranscriptParamsLanguageCode = "hr"
	VideoUpdateTranscriptParamsLanguageCodeCs   VideoUpdateTranscriptParamsLanguageCode = "cs"
	VideoUpdateTranscriptParamsLanguageCodeDa   VideoUpdateTranscriptParamsLanguageCode = "da"
	VideoUpdateTranscriptParamsLanguageCodeFaAf VideoUpdateTranscriptParamsLanguageCode = "fa-AF"
	VideoUpdateTranscriptParamsLanguageCodeNl   VideoUpdateTranscriptParamsLanguageCode = "nl"
	VideoUpdateTranscriptParamsLanguageCodeEn   VideoUpdateTranscriptParamsLanguageCode = "en"
	VideoUpdateTranscriptParamsLanguageCodeEt   VideoUpdateTranscriptParamsLanguageCode = "et"
	VideoUpdateTranscriptParamsLanguageCodeFa   VideoUpdateTranscriptParamsLanguageCode = "fa"
	VideoUpdateTranscriptParamsLanguageCodeTl   VideoUpdateTranscriptParamsLanguageCode = "tl"
	VideoUpdateTranscriptParamsLanguageCodeFi   VideoUpdateTranscriptParamsLanguageCode = "fi"
	VideoUpdateTranscriptParamsLanguageCodeFr   VideoUpdateTranscriptParamsLanguageCode = "fr"
	VideoUpdateTranscriptParamsLanguageCodeFrCa VideoUpdateTranscriptParamsLanguageCode = "fr-CA"
	VideoUpdateTranscriptParamsLanguageCodeKa   VideoUpdateTranscriptParamsLanguageCode = "ka"
	VideoUpdateTranscriptParamsLanguageCodeDe   VideoUpdateTranscriptParamsLanguageCode = "de"
	VideoUpdateTranscriptParamsLanguageCodeEl   VideoUpdateTranscriptParamsLanguageCode = "el"
	VideoUpdateTranscriptParamsLanguageCodeGu   VideoUpdateTranscriptParamsLanguageCode = "gu"
	VideoUpdateTranscriptParamsLanguageCodeHt   VideoUpdateTranscriptParamsLanguageCode = "ht"
	VideoUpdateTranscriptParamsLanguageCodeHa   VideoUpdateTranscriptParamsLanguageCode = "ha"
	VideoUpdateTranscriptParamsLanguageCodeHe   VideoUpdateTranscriptParamsLanguageCode = "he"
	VideoUpdateTranscriptParamsLanguageCodeHi   VideoUpdateTranscriptParamsLanguageCode = "hi"
	VideoUpdateTranscriptParamsLanguageCodeHu   VideoUpdateTranscriptParamsLanguageCode = "hu"
	VideoUpdateTranscriptParamsLanguageCodeIs   VideoUpdateTranscriptParamsLanguageCode = "is"
	VideoUpdateTranscriptParamsLanguageCodeID   VideoUpdateTranscriptParamsLanguageCode = "id"
	VideoUpdateTranscriptParamsLanguageCodeGa   VideoUpdateTranscriptParamsLanguageCode = "ga"
	VideoUpdateTranscriptParamsLanguageCodeIt   VideoUpdateTranscriptParamsLanguageCode = "it"
	VideoUpdateTranscriptParamsLanguageCodeJa   VideoUpdateTranscriptParamsLanguageCode = "ja"
	VideoUpdateTranscriptParamsLanguageCodeKn   VideoUpdateTranscriptParamsLanguageCode = "kn"
	VideoUpdateTranscriptParamsLanguageCodeKk   VideoUpdateTranscriptParamsLanguageCode = "kk"
	VideoUpdateTranscriptParamsLanguageCodeKo   VideoUpdateTranscriptParamsLanguageCode = "ko"
	VideoUpdateTranscriptParamsLanguageCodeLv   VideoUpdateTranscriptParamsLanguageCode = "lv"
	VideoUpdateTranscriptParamsLanguageCodeLt   VideoUpdateTranscriptParamsLanguageCode = "lt"
	VideoUpdateTranscriptParamsLanguageCodeMk   VideoUpdateTranscriptParamsLanguageCode = "mk"
	VideoUpdateTranscriptParamsLanguageCodeMs   VideoUpdateTranscriptParamsLanguageCode = "ms"
	VideoUpdateTranscriptParamsLanguageCodeMl   VideoUpdateTranscriptParamsLanguageCode = "ml"
	VideoUpdateTranscriptParamsLanguageCodeMt   VideoUpdateTranscriptParamsLanguageCode = "mt"
	VideoUpdateTranscriptParamsLanguageCodeMr   VideoUpdateTranscriptParamsLanguageCode = "mr"
	VideoUpdateTranscriptParamsLanguageCodeMn   VideoUpdateTranscriptParamsLanguageCode = "mn"
	VideoUpdateTranscriptParamsLanguageCodeNo   VideoUpdateTranscriptParamsLanguageCode = "no"
	VideoUpdateTranscriptParamsLanguageCodePs   VideoUpdateTranscriptParamsLanguageCode = "ps"
	VideoUpdateTranscriptParamsLanguageCodePl   VideoUpdateTranscriptParamsLanguageCode = "pl"
	VideoUpdateTranscriptParamsLanguageCodePt   VideoUpdateTranscriptParamsLanguageCode = "pt"
	VideoUpdateTranscriptParamsLanguageCodePtPt VideoUpdateTranscriptParamsLanguageCode = "pt-PT"
	VideoUpdateTranscriptParamsLanguageCodePa   VideoUpdateTranscriptParamsLanguageCode = "pa"
	VideoUpdateTranscriptParamsLanguageCodeRo   VideoUpdateTranscriptParamsLanguageCode = "ro"
	VideoUpdateTranscriptParamsLanguageCodeRu   VideoUpdateTranscriptParamsLanguageCode = "ru"
	VideoUpdateTranscriptParamsLanguageCodeSr   VideoUpdateTranscriptParamsLanguageCode = "sr"
	VideoUpdateTranscriptParamsLanguageCodeSi   VideoUpdateTranscriptParamsLanguageCode = "si"
	VideoUpdateTranscriptParamsLanguageCodeSk   VideoUpdateTranscriptParamsLanguageCode = "sk"
	VideoUpdateTranscriptParamsLanguageCodeSl   VideoUpdateTranscriptParamsLanguageCode = "sl"
	VideoUpdateTranscriptParamsLanguageCodeSo   VideoUpdateTranscriptParamsLanguageCode = "so"
	VideoUpdateTranscriptParamsLanguageCodeEs   VideoUpdateTranscriptParamsLanguageCode = "es"
	VideoUpdateTranscriptParamsLanguageCodeEsMx VideoUpdateTranscriptParamsLanguageCode = "es-MX"
	VideoUpdateTranscriptParamsLanguageCodeSw   VideoUpdateTranscriptParamsLanguageCode = "sw"
	VideoUpdateTranscriptParamsLanguageCodeSv   VideoUpdateTranscriptParamsLanguageCode = "sv"
	VideoUpdateTranscriptParamsLanguageCodeTa   VideoUpdateTranscriptParamsLanguageCode = "ta"
	VideoUpdateTranscriptParamsLanguageCodeTe   VideoUpdateTranscriptParamsLanguageCode = "te"
	VideoUpdateTranscriptParamsLanguageCodeTh   VideoUpdateTranscriptParamsLanguageCode = "th"
	VideoUpdateTranscriptParamsLanguageCodeTr   VideoUpdateTranscriptParamsLanguageCode = "tr"
	VideoUpdateTranscriptParamsLanguageCodeUk   VideoUpdateTranscriptParamsLanguageCode = "uk"
	VideoUpdateTranscriptParamsLanguageCodeUr   VideoUpdateTranscriptParamsLanguageCode = "ur"
	VideoUpdateTranscriptParamsLanguageCodeUz   VideoUpdateTranscriptParamsLanguageCode = "uz"
	VideoUpdateTranscriptParamsLanguageCodeVi   VideoUpdateTranscriptParamsLanguageCode = "vi"
	VideoUpdateTranscriptParamsLanguageCodeCy   VideoUpdateTranscriptParamsLanguageCode = "cy"
)

type VideoRequestCaptionTranslationParams struct {
	// Target language for the machine-translated caption track. Must differ from the
	// video's source language.
	//
	// Any of "af", "sq", "am", "ar", "hy", "az", "bn", "bs", "bg", "ca", "zh",
	// "zh-TW", "hr", "cs", "da", "fa-AF", "nl", "en", "et", "fa", "tl", "fi", "fr",
	// "fr-CA", "ka", "de", "el", "gu", "ht", "ha", "he", "hi", "hu", "is", "id", "ga",
	// "it", "ja", "kn", "kk", "ko", "lv", "lt", "mk", "ms", "ml", "mt", "mr", "mn",
	// "no", "ps", "pl", "pt", "pt-PT", "pa", "ro", "ru", "sr", "si", "sk", "sl", "so",
	// "es", "es-MX", "sw", "sv", "ta", "te", "th", "tr", "uk", "ur", "uz", "vi", "cy".
	LanguageCode VideoRequestCaptionTranslationParamsLanguageCode `json:"languageCode,omitzero" api:"required"`
	Replace      param.Opt[bool]                                  `json:"replace,omitzero"`
	paramObj
}

func (r VideoRequestCaptionTranslationParams) MarshalJSON() (data []byte, err error) {
	type shadow VideoRequestCaptionTranslationParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *VideoRequestCaptionTranslationParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Target language for the machine-translated caption track. Must differ from the
// video's source language.
type VideoRequestCaptionTranslationParamsLanguageCode string

const (
	VideoRequestCaptionTranslationParamsLanguageCodeAf   VideoRequestCaptionTranslationParamsLanguageCode = "af"
	VideoRequestCaptionTranslationParamsLanguageCodeSq   VideoRequestCaptionTranslationParamsLanguageCode = "sq"
	VideoRequestCaptionTranslationParamsLanguageCodeAm   VideoRequestCaptionTranslationParamsLanguageCode = "am"
	VideoRequestCaptionTranslationParamsLanguageCodeAr   VideoRequestCaptionTranslationParamsLanguageCode = "ar"
	VideoRequestCaptionTranslationParamsLanguageCodeHy   VideoRequestCaptionTranslationParamsLanguageCode = "hy"
	VideoRequestCaptionTranslationParamsLanguageCodeAz   VideoRequestCaptionTranslationParamsLanguageCode = "az"
	VideoRequestCaptionTranslationParamsLanguageCodeBn   VideoRequestCaptionTranslationParamsLanguageCode = "bn"
	VideoRequestCaptionTranslationParamsLanguageCodeBs   VideoRequestCaptionTranslationParamsLanguageCode = "bs"
	VideoRequestCaptionTranslationParamsLanguageCodeBg   VideoRequestCaptionTranslationParamsLanguageCode = "bg"
	VideoRequestCaptionTranslationParamsLanguageCodeCa   VideoRequestCaptionTranslationParamsLanguageCode = "ca"
	VideoRequestCaptionTranslationParamsLanguageCodeZh   VideoRequestCaptionTranslationParamsLanguageCode = "zh"
	VideoRequestCaptionTranslationParamsLanguageCodeZhTw VideoRequestCaptionTranslationParamsLanguageCode = "zh-TW"
	VideoRequestCaptionTranslationParamsLanguageCodeHr   VideoRequestCaptionTranslationParamsLanguageCode = "hr"
	VideoRequestCaptionTranslationParamsLanguageCodeCs   VideoRequestCaptionTranslationParamsLanguageCode = "cs"
	VideoRequestCaptionTranslationParamsLanguageCodeDa   VideoRequestCaptionTranslationParamsLanguageCode = "da"
	VideoRequestCaptionTranslationParamsLanguageCodeFaAf VideoRequestCaptionTranslationParamsLanguageCode = "fa-AF"
	VideoRequestCaptionTranslationParamsLanguageCodeNl   VideoRequestCaptionTranslationParamsLanguageCode = "nl"
	VideoRequestCaptionTranslationParamsLanguageCodeEn   VideoRequestCaptionTranslationParamsLanguageCode = "en"
	VideoRequestCaptionTranslationParamsLanguageCodeEt   VideoRequestCaptionTranslationParamsLanguageCode = "et"
	VideoRequestCaptionTranslationParamsLanguageCodeFa   VideoRequestCaptionTranslationParamsLanguageCode = "fa"
	VideoRequestCaptionTranslationParamsLanguageCodeTl   VideoRequestCaptionTranslationParamsLanguageCode = "tl"
	VideoRequestCaptionTranslationParamsLanguageCodeFi   VideoRequestCaptionTranslationParamsLanguageCode = "fi"
	VideoRequestCaptionTranslationParamsLanguageCodeFr   VideoRequestCaptionTranslationParamsLanguageCode = "fr"
	VideoRequestCaptionTranslationParamsLanguageCodeFrCa VideoRequestCaptionTranslationParamsLanguageCode = "fr-CA"
	VideoRequestCaptionTranslationParamsLanguageCodeKa   VideoRequestCaptionTranslationParamsLanguageCode = "ka"
	VideoRequestCaptionTranslationParamsLanguageCodeDe   VideoRequestCaptionTranslationParamsLanguageCode = "de"
	VideoRequestCaptionTranslationParamsLanguageCodeEl   VideoRequestCaptionTranslationParamsLanguageCode = "el"
	VideoRequestCaptionTranslationParamsLanguageCodeGu   VideoRequestCaptionTranslationParamsLanguageCode = "gu"
	VideoRequestCaptionTranslationParamsLanguageCodeHt   VideoRequestCaptionTranslationParamsLanguageCode = "ht"
	VideoRequestCaptionTranslationParamsLanguageCodeHa   VideoRequestCaptionTranslationParamsLanguageCode = "ha"
	VideoRequestCaptionTranslationParamsLanguageCodeHe   VideoRequestCaptionTranslationParamsLanguageCode = "he"
	VideoRequestCaptionTranslationParamsLanguageCodeHi   VideoRequestCaptionTranslationParamsLanguageCode = "hi"
	VideoRequestCaptionTranslationParamsLanguageCodeHu   VideoRequestCaptionTranslationParamsLanguageCode = "hu"
	VideoRequestCaptionTranslationParamsLanguageCodeIs   VideoRequestCaptionTranslationParamsLanguageCode = "is"
	VideoRequestCaptionTranslationParamsLanguageCodeID   VideoRequestCaptionTranslationParamsLanguageCode = "id"
	VideoRequestCaptionTranslationParamsLanguageCodeGa   VideoRequestCaptionTranslationParamsLanguageCode = "ga"
	VideoRequestCaptionTranslationParamsLanguageCodeIt   VideoRequestCaptionTranslationParamsLanguageCode = "it"
	VideoRequestCaptionTranslationParamsLanguageCodeJa   VideoRequestCaptionTranslationParamsLanguageCode = "ja"
	VideoRequestCaptionTranslationParamsLanguageCodeKn   VideoRequestCaptionTranslationParamsLanguageCode = "kn"
	VideoRequestCaptionTranslationParamsLanguageCodeKk   VideoRequestCaptionTranslationParamsLanguageCode = "kk"
	VideoRequestCaptionTranslationParamsLanguageCodeKo   VideoRequestCaptionTranslationParamsLanguageCode = "ko"
	VideoRequestCaptionTranslationParamsLanguageCodeLv   VideoRequestCaptionTranslationParamsLanguageCode = "lv"
	VideoRequestCaptionTranslationParamsLanguageCodeLt   VideoRequestCaptionTranslationParamsLanguageCode = "lt"
	VideoRequestCaptionTranslationParamsLanguageCodeMk   VideoRequestCaptionTranslationParamsLanguageCode = "mk"
	VideoRequestCaptionTranslationParamsLanguageCodeMs   VideoRequestCaptionTranslationParamsLanguageCode = "ms"
	VideoRequestCaptionTranslationParamsLanguageCodeMl   VideoRequestCaptionTranslationParamsLanguageCode = "ml"
	VideoRequestCaptionTranslationParamsLanguageCodeMt   VideoRequestCaptionTranslationParamsLanguageCode = "mt"
	VideoRequestCaptionTranslationParamsLanguageCodeMr   VideoRequestCaptionTranslationParamsLanguageCode = "mr"
	VideoRequestCaptionTranslationParamsLanguageCodeMn   VideoRequestCaptionTranslationParamsLanguageCode = "mn"
	VideoRequestCaptionTranslationParamsLanguageCodeNo   VideoRequestCaptionTranslationParamsLanguageCode = "no"
	VideoRequestCaptionTranslationParamsLanguageCodePs   VideoRequestCaptionTranslationParamsLanguageCode = "ps"
	VideoRequestCaptionTranslationParamsLanguageCodePl   VideoRequestCaptionTranslationParamsLanguageCode = "pl"
	VideoRequestCaptionTranslationParamsLanguageCodePt   VideoRequestCaptionTranslationParamsLanguageCode = "pt"
	VideoRequestCaptionTranslationParamsLanguageCodePtPt VideoRequestCaptionTranslationParamsLanguageCode = "pt-PT"
	VideoRequestCaptionTranslationParamsLanguageCodePa   VideoRequestCaptionTranslationParamsLanguageCode = "pa"
	VideoRequestCaptionTranslationParamsLanguageCodeRo   VideoRequestCaptionTranslationParamsLanguageCode = "ro"
	VideoRequestCaptionTranslationParamsLanguageCodeRu   VideoRequestCaptionTranslationParamsLanguageCode = "ru"
	VideoRequestCaptionTranslationParamsLanguageCodeSr   VideoRequestCaptionTranslationParamsLanguageCode = "sr"
	VideoRequestCaptionTranslationParamsLanguageCodeSi   VideoRequestCaptionTranslationParamsLanguageCode = "si"
	VideoRequestCaptionTranslationParamsLanguageCodeSk   VideoRequestCaptionTranslationParamsLanguageCode = "sk"
	VideoRequestCaptionTranslationParamsLanguageCodeSl   VideoRequestCaptionTranslationParamsLanguageCode = "sl"
	VideoRequestCaptionTranslationParamsLanguageCodeSo   VideoRequestCaptionTranslationParamsLanguageCode = "so"
	VideoRequestCaptionTranslationParamsLanguageCodeEs   VideoRequestCaptionTranslationParamsLanguageCode = "es"
	VideoRequestCaptionTranslationParamsLanguageCodeEsMx VideoRequestCaptionTranslationParamsLanguageCode = "es-MX"
	VideoRequestCaptionTranslationParamsLanguageCodeSw   VideoRequestCaptionTranslationParamsLanguageCode = "sw"
	VideoRequestCaptionTranslationParamsLanguageCodeSv   VideoRequestCaptionTranslationParamsLanguageCode = "sv"
	VideoRequestCaptionTranslationParamsLanguageCodeTa   VideoRequestCaptionTranslationParamsLanguageCode = "ta"
	VideoRequestCaptionTranslationParamsLanguageCodeTe   VideoRequestCaptionTranslationParamsLanguageCode = "te"
	VideoRequestCaptionTranslationParamsLanguageCodeTh   VideoRequestCaptionTranslationParamsLanguageCode = "th"
	VideoRequestCaptionTranslationParamsLanguageCodeTr   VideoRequestCaptionTranslationParamsLanguageCode = "tr"
	VideoRequestCaptionTranslationParamsLanguageCodeUk   VideoRequestCaptionTranslationParamsLanguageCode = "uk"
	VideoRequestCaptionTranslationParamsLanguageCodeUr   VideoRequestCaptionTranslationParamsLanguageCode = "ur"
	VideoRequestCaptionTranslationParamsLanguageCodeUz   VideoRequestCaptionTranslationParamsLanguageCode = "uz"
	VideoRequestCaptionTranslationParamsLanguageCodeVi   VideoRequestCaptionTranslationParamsLanguageCode = "vi"
	VideoRequestCaptionTranslationParamsLanguageCodeCy   VideoRequestCaptionTranslationParamsLanguageCode = "cy"
)

type VideoCancelCaptionTranslationParams struct {
	// Target language whose queued or in-progress caption translation to cancel.
	//
	// Any of "af", "sq", "am", "ar", "hy", "az", "bn", "bs", "bg", "ca", "zh",
	// "zh-TW", "hr", "cs", "da", "fa-AF", "nl", "en", "et", "fa", "tl", "fi", "fr",
	// "fr-CA", "ka", "de", "el", "gu", "ht", "ha", "he", "hi", "hu", "is", "id", "ga",
	// "it", "ja", "kn", "kk", "ko", "lv", "lt", "mk", "ms", "ml", "mt", "mr", "mn",
	// "no", "ps", "pl", "pt", "pt-PT", "pa", "ro", "ru", "sr", "si", "sk", "sl", "so",
	// "es", "es-MX", "sw", "sv", "ta", "te", "th", "tr", "uk", "ur", "uz", "vi", "cy".
	LanguageCode VideoCancelCaptionTranslationParamsLanguageCode `json:"languageCode,omitzero" api:"required"`
	paramObj
}

func (r VideoCancelCaptionTranslationParams) MarshalJSON() (data []byte, err error) {
	type shadow VideoCancelCaptionTranslationParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *VideoCancelCaptionTranslationParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Target language whose queued or in-progress caption translation to cancel.
type VideoCancelCaptionTranslationParamsLanguageCode string

const (
	VideoCancelCaptionTranslationParamsLanguageCodeAf   VideoCancelCaptionTranslationParamsLanguageCode = "af"
	VideoCancelCaptionTranslationParamsLanguageCodeSq   VideoCancelCaptionTranslationParamsLanguageCode = "sq"
	VideoCancelCaptionTranslationParamsLanguageCodeAm   VideoCancelCaptionTranslationParamsLanguageCode = "am"
	VideoCancelCaptionTranslationParamsLanguageCodeAr   VideoCancelCaptionTranslationParamsLanguageCode = "ar"
	VideoCancelCaptionTranslationParamsLanguageCodeHy   VideoCancelCaptionTranslationParamsLanguageCode = "hy"
	VideoCancelCaptionTranslationParamsLanguageCodeAz   VideoCancelCaptionTranslationParamsLanguageCode = "az"
	VideoCancelCaptionTranslationParamsLanguageCodeBn   VideoCancelCaptionTranslationParamsLanguageCode = "bn"
	VideoCancelCaptionTranslationParamsLanguageCodeBs   VideoCancelCaptionTranslationParamsLanguageCode = "bs"
	VideoCancelCaptionTranslationParamsLanguageCodeBg   VideoCancelCaptionTranslationParamsLanguageCode = "bg"
	VideoCancelCaptionTranslationParamsLanguageCodeCa   VideoCancelCaptionTranslationParamsLanguageCode = "ca"
	VideoCancelCaptionTranslationParamsLanguageCodeZh   VideoCancelCaptionTranslationParamsLanguageCode = "zh"
	VideoCancelCaptionTranslationParamsLanguageCodeZhTw VideoCancelCaptionTranslationParamsLanguageCode = "zh-TW"
	VideoCancelCaptionTranslationParamsLanguageCodeHr   VideoCancelCaptionTranslationParamsLanguageCode = "hr"
	VideoCancelCaptionTranslationParamsLanguageCodeCs   VideoCancelCaptionTranslationParamsLanguageCode = "cs"
	VideoCancelCaptionTranslationParamsLanguageCodeDa   VideoCancelCaptionTranslationParamsLanguageCode = "da"
	VideoCancelCaptionTranslationParamsLanguageCodeFaAf VideoCancelCaptionTranslationParamsLanguageCode = "fa-AF"
	VideoCancelCaptionTranslationParamsLanguageCodeNl   VideoCancelCaptionTranslationParamsLanguageCode = "nl"
	VideoCancelCaptionTranslationParamsLanguageCodeEn   VideoCancelCaptionTranslationParamsLanguageCode = "en"
	VideoCancelCaptionTranslationParamsLanguageCodeEt   VideoCancelCaptionTranslationParamsLanguageCode = "et"
	VideoCancelCaptionTranslationParamsLanguageCodeFa   VideoCancelCaptionTranslationParamsLanguageCode = "fa"
	VideoCancelCaptionTranslationParamsLanguageCodeTl   VideoCancelCaptionTranslationParamsLanguageCode = "tl"
	VideoCancelCaptionTranslationParamsLanguageCodeFi   VideoCancelCaptionTranslationParamsLanguageCode = "fi"
	VideoCancelCaptionTranslationParamsLanguageCodeFr   VideoCancelCaptionTranslationParamsLanguageCode = "fr"
	VideoCancelCaptionTranslationParamsLanguageCodeFrCa VideoCancelCaptionTranslationParamsLanguageCode = "fr-CA"
	VideoCancelCaptionTranslationParamsLanguageCodeKa   VideoCancelCaptionTranslationParamsLanguageCode = "ka"
	VideoCancelCaptionTranslationParamsLanguageCodeDe   VideoCancelCaptionTranslationParamsLanguageCode = "de"
	VideoCancelCaptionTranslationParamsLanguageCodeEl   VideoCancelCaptionTranslationParamsLanguageCode = "el"
	VideoCancelCaptionTranslationParamsLanguageCodeGu   VideoCancelCaptionTranslationParamsLanguageCode = "gu"
	VideoCancelCaptionTranslationParamsLanguageCodeHt   VideoCancelCaptionTranslationParamsLanguageCode = "ht"
	VideoCancelCaptionTranslationParamsLanguageCodeHa   VideoCancelCaptionTranslationParamsLanguageCode = "ha"
	VideoCancelCaptionTranslationParamsLanguageCodeHe   VideoCancelCaptionTranslationParamsLanguageCode = "he"
	VideoCancelCaptionTranslationParamsLanguageCodeHi   VideoCancelCaptionTranslationParamsLanguageCode = "hi"
	VideoCancelCaptionTranslationParamsLanguageCodeHu   VideoCancelCaptionTranslationParamsLanguageCode = "hu"
	VideoCancelCaptionTranslationParamsLanguageCodeIs   VideoCancelCaptionTranslationParamsLanguageCode = "is"
	VideoCancelCaptionTranslationParamsLanguageCodeID   VideoCancelCaptionTranslationParamsLanguageCode = "id"
	VideoCancelCaptionTranslationParamsLanguageCodeGa   VideoCancelCaptionTranslationParamsLanguageCode = "ga"
	VideoCancelCaptionTranslationParamsLanguageCodeIt   VideoCancelCaptionTranslationParamsLanguageCode = "it"
	VideoCancelCaptionTranslationParamsLanguageCodeJa   VideoCancelCaptionTranslationParamsLanguageCode = "ja"
	VideoCancelCaptionTranslationParamsLanguageCodeKn   VideoCancelCaptionTranslationParamsLanguageCode = "kn"
	VideoCancelCaptionTranslationParamsLanguageCodeKk   VideoCancelCaptionTranslationParamsLanguageCode = "kk"
	VideoCancelCaptionTranslationParamsLanguageCodeKo   VideoCancelCaptionTranslationParamsLanguageCode = "ko"
	VideoCancelCaptionTranslationParamsLanguageCodeLv   VideoCancelCaptionTranslationParamsLanguageCode = "lv"
	VideoCancelCaptionTranslationParamsLanguageCodeLt   VideoCancelCaptionTranslationParamsLanguageCode = "lt"
	VideoCancelCaptionTranslationParamsLanguageCodeMk   VideoCancelCaptionTranslationParamsLanguageCode = "mk"
	VideoCancelCaptionTranslationParamsLanguageCodeMs   VideoCancelCaptionTranslationParamsLanguageCode = "ms"
	VideoCancelCaptionTranslationParamsLanguageCodeMl   VideoCancelCaptionTranslationParamsLanguageCode = "ml"
	VideoCancelCaptionTranslationParamsLanguageCodeMt   VideoCancelCaptionTranslationParamsLanguageCode = "mt"
	VideoCancelCaptionTranslationParamsLanguageCodeMr   VideoCancelCaptionTranslationParamsLanguageCode = "mr"
	VideoCancelCaptionTranslationParamsLanguageCodeMn   VideoCancelCaptionTranslationParamsLanguageCode = "mn"
	VideoCancelCaptionTranslationParamsLanguageCodeNo   VideoCancelCaptionTranslationParamsLanguageCode = "no"
	VideoCancelCaptionTranslationParamsLanguageCodePs   VideoCancelCaptionTranslationParamsLanguageCode = "ps"
	VideoCancelCaptionTranslationParamsLanguageCodePl   VideoCancelCaptionTranslationParamsLanguageCode = "pl"
	VideoCancelCaptionTranslationParamsLanguageCodePt   VideoCancelCaptionTranslationParamsLanguageCode = "pt"
	VideoCancelCaptionTranslationParamsLanguageCodePtPt VideoCancelCaptionTranslationParamsLanguageCode = "pt-PT"
	VideoCancelCaptionTranslationParamsLanguageCodePa   VideoCancelCaptionTranslationParamsLanguageCode = "pa"
	VideoCancelCaptionTranslationParamsLanguageCodeRo   VideoCancelCaptionTranslationParamsLanguageCode = "ro"
	VideoCancelCaptionTranslationParamsLanguageCodeRu   VideoCancelCaptionTranslationParamsLanguageCode = "ru"
	VideoCancelCaptionTranslationParamsLanguageCodeSr   VideoCancelCaptionTranslationParamsLanguageCode = "sr"
	VideoCancelCaptionTranslationParamsLanguageCodeSi   VideoCancelCaptionTranslationParamsLanguageCode = "si"
	VideoCancelCaptionTranslationParamsLanguageCodeSk   VideoCancelCaptionTranslationParamsLanguageCode = "sk"
	VideoCancelCaptionTranslationParamsLanguageCodeSl   VideoCancelCaptionTranslationParamsLanguageCode = "sl"
	VideoCancelCaptionTranslationParamsLanguageCodeSo   VideoCancelCaptionTranslationParamsLanguageCode = "so"
	VideoCancelCaptionTranslationParamsLanguageCodeEs   VideoCancelCaptionTranslationParamsLanguageCode = "es"
	VideoCancelCaptionTranslationParamsLanguageCodeEsMx VideoCancelCaptionTranslationParamsLanguageCode = "es-MX"
	VideoCancelCaptionTranslationParamsLanguageCodeSw   VideoCancelCaptionTranslationParamsLanguageCode = "sw"
	VideoCancelCaptionTranslationParamsLanguageCodeSv   VideoCancelCaptionTranslationParamsLanguageCode = "sv"
	VideoCancelCaptionTranslationParamsLanguageCodeTa   VideoCancelCaptionTranslationParamsLanguageCode = "ta"
	VideoCancelCaptionTranslationParamsLanguageCodeTe   VideoCancelCaptionTranslationParamsLanguageCode = "te"
	VideoCancelCaptionTranslationParamsLanguageCodeTh   VideoCancelCaptionTranslationParamsLanguageCode = "th"
	VideoCancelCaptionTranslationParamsLanguageCodeTr   VideoCancelCaptionTranslationParamsLanguageCode = "tr"
	VideoCancelCaptionTranslationParamsLanguageCodeUk   VideoCancelCaptionTranslationParamsLanguageCode = "uk"
	VideoCancelCaptionTranslationParamsLanguageCodeUr   VideoCancelCaptionTranslationParamsLanguageCode = "ur"
	VideoCancelCaptionTranslationParamsLanguageCodeUz   VideoCancelCaptionTranslationParamsLanguageCode = "uz"
	VideoCancelCaptionTranslationParamsLanguageCodeVi   VideoCancelCaptionTranslationParamsLanguageCode = "vi"
	VideoCancelCaptionTranslationParamsLanguageCodeCy   VideoCancelCaptionTranslationParamsLanguageCode = "cy"
)

type VideoAnalyticsParams struct {
	// Inclusive UTC start day in `YYYY-MM-DD` format.
	From string `query:"from" api:"required" json:"-"`
	// Inclusive UTC end day in `YYYY-MM-DD` format.
	To string `query:"to" api:"required" json:"-"`
	// Zero-based row offset. This report is an intentional offset-pagination
	// exception.
	Offset param.Opt[int64] `query:"offset,omitzero" json:"-"`
	// Maximum number of video rows to return. Defaults to 50.
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// Filter analytics to one video by its ID. Omit to include all account videos.
	VideoID param.Opt[string] `query:"videoId,omitzero" format:"uuid" json:"-"`
	paramObj
}

// URLQuery serializes [VideoAnalyticsParams]'s query parameters as `url.Values`.
func (r VideoAnalyticsParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type VideoAnalyticsTimeseriesParams struct {
	// Inclusive UTC start day in `YYYY-MM-DD` format.
	From string `query:"from" api:"required" json:"-"`
	// Inclusive UTC end day in `YYYY-MM-DD` format.
	To string `query:"to" api:"required" json:"-"`
	// Bucket size. Defaults to `DAILY`; `HOURLY` supports windows of up to 14 days.
	//
	// Any of "DAILY", "HOURLY".
	Granularity VideoAnalyticsTimeseriesParamsGranularity `query:"granularity,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [VideoAnalyticsTimeseriesParams]'s query parameters as
// `url.Values`.
func (r VideoAnalyticsTimeseriesParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Bucket size. Defaults to `DAILY`; `HOURLY` supports windows of up to 14 days.
type VideoAnalyticsTimeseriesParamsGranularity string

const (
	VideoAnalyticsTimeseriesParamsGranularityDaily  VideoAnalyticsTimeseriesParamsGranularity = "DAILY"
	VideoAnalyticsTimeseriesParamsGranularityHourly VideoAnalyticsTimeseriesParamsGranularity = "HOURLY"
)
