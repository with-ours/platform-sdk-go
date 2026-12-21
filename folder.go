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

// FolderService contains methods and other services that help with interacting
// with the ours-privacy-platform API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewFolderService] method instead.
type FolderService struct {
	Options []option.RequestOption
}

// NewFolderService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewFolderService(opts ...option.RequestOption) (r FolderService) {
	r = FolderService{}
	r.Options = opts
	return
}

// List the organization folders that group sources, destinations, experiments,
// feature flags, dashboards, locations, and videos, in name order. `itemCount`
// counts every kind of item unless you send `entityKind`. Folders only organize;
// they never change how an item runs. Folders inside a tag manager are separate:
// see `GET /rest/v1/tag-manager-folders`. Requires API-key scope or current OAuth
// user permission: folder:list
func (r *FolderService) List(ctx context.Context, query FolderListParams, opts ...option.RequestOption) (res *pagination.Cursor[FolderListResponse], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "rest/v1/folders"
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

// List the organization folders that group sources, destinations, experiments,
// feature flags, dashboards, locations, and videos, in name order. `itemCount`
// counts every kind of item unless you send `entityKind`. Folders only organize;
// they never change how an item runs. Folders inside a tag manager are separate:
// see `GET /rest/v1/tag-manager-folders`. Requires API-key scope or current OAuth
// user permission: folder:list
func (r *FolderService) ListAutoPaging(ctx context.Context, query FolderListParams, opts ...option.RequestOption) *pagination.CursorAutoPager[FolderListResponse] {
	return pagination.NewCursorAutoPager(r.List(ctx, query, opts...))
}

// Create an empty folder for the whole organization, then file items in it with
// `POST /rest/v1/folders/move`. Names are unique ignoring case, so a repeated
// request returns 409 instead of a second folder. Requires API-key scope or
// current OAuth user permission: folder:create
func (r *FolderService) New(ctx context.Context, body FolderNewParams, opts ...option.RequestOption) (res *FolderNewResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "rest/v1/folders"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Retrieve one folder. `itemCount` is null here; read it from
// `GET /rest/v1/folders`. Missing IDs and IDs this credential cannot access return
// the same 404. Requires API-key scope or current OAuth user permission:
// folder:find
func (r *FolderService) Get(ctx context.Context, id string, opts ...option.RequestOption) (res *FolderGetResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/folders/%s", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Rename a folder, or change its color or description. Only the fields you send
// change; items stay in the folder. Requires API-key scope or current OAuth user
// permission: folder:update
func (r *FolderService) Update(ctx context.Context, id string, body FolderUpdateParams, opts ...option.RequestOption) (res *FolderUpdateResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/folders/%s", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, body, &res, opts...)
	return res, err
}

// Delete a folder for everyone in the organization. Its items are kept and become
// unfiled. This cannot be undone. Requires API-key scope or current OAuth user
// permission: folder:delete
func (r *FolderService) Delete(ctx context.Context, id string, opts ...option.RequestOption) (res *FolderDeleteResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/folders/%s", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &res, opts...)
	return res, err
}

// Move up to 100 items of one kind into a folder, or send `folderId: null` to take
// them out. An item is in one folder at a time, so this replaces its current one.
// The change is immediate and needs no publish. The credential also needs the
// scope that edits the items, for example `source:update` for sources or
// `web-analytics:write` for dashboards. If any item or the folder is missing or
// not editable by this credential, the call returns 404 and moves nothing.
// Repeating the same call is safe. Requires API-key scope or current OAuth user
// permission: folder:update
func (r *FolderService) Move(ctx context.Context, body FolderMoveParams, opts ...option.RequestOption) (res *FolderMoveResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "rest/v1/folders/move"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

type FolderListResponse struct {
	ID        string `json:"id" api:"required" format:"uuid"`
	AccountID string `json:"accountId" api:"required"`
	Name      string `json:"name" api:"required"`
	// Badge color, or null.
	//
	// Any of "slate", "blue", "indigo", "violet", "pink", "red", "orange", "amber",
	// "emerald", "teal", "cyan".
	Color       FolderListResponseColor `json:"color" api:"nullable"`
	CreatedAt   string                  `json:"createdAt" api:"nullable"`
	Description string                  `json:"description" api:"nullable"`
	// Items filed in the folder. Counted on the folder list only; null elsewhere.
	ItemCount int64  `json:"itemCount" api:"nullable"`
	UpdatedAt string `json:"updatedAt" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		AccountID   respjson.Field
		Name        respjson.Field
		Color       respjson.Field
		CreatedAt   respjson.Field
		Description respjson.Field
		ItemCount   respjson.Field
		UpdatedAt   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FolderListResponse) RawJSON() string { return r.JSON.raw }
func (r *FolderListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Badge color, or null.
type FolderListResponseColor string

const (
	FolderListResponseColorSlate   FolderListResponseColor = "slate"
	FolderListResponseColorBlue    FolderListResponseColor = "blue"
	FolderListResponseColorIndigo  FolderListResponseColor = "indigo"
	FolderListResponseColorViolet  FolderListResponseColor = "violet"
	FolderListResponseColorPink    FolderListResponseColor = "pink"
	FolderListResponseColorRed     FolderListResponseColor = "red"
	FolderListResponseColorOrange  FolderListResponseColor = "orange"
	FolderListResponseColorAmber   FolderListResponseColor = "amber"
	FolderListResponseColorEmerald FolderListResponseColor = "emerald"
	FolderListResponseColorTeal    FolderListResponseColor = "teal"
	FolderListResponseColorCyan    FolderListResponseColor = "cyan"
)

type FolderNewResponse struct {
	ID        string `json:"id" api:"required" format:"uuid"`
	AccountID string `json:"accountId" api:"required"`
	Name      string `json:"name" api:"required"`
	// Badge color, or null.
	//
	// Any of "slate", "blue", "indigo", "violet", "pink", "red", "orange", "amber",
	// "emerald", "teal", "cyan".
	Color       FolderNewResponseColor `json:"color" api:"nullable"`
	CreatedAt   string                 `json:"createdAt" api:"nullable"`
	Description string                 `json:"description" api:"nullable"`
	// Items filed in the folder. Counted on the folder list only; null elsewhere.
	ItemCount int64  `json:"itemCount" api:"nullable"`
	UpdatedAt string `json:"updatedAt" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		AccountID   respjson.Field
		Name        respjson.Field
		Color       respjson.Field
		CreatedAt   respjson.Field
		Description respjson.Field
		ItemCount   respjson.Field
		UpdatedAt   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FolderNewResponse) RawJSON() string { return r.JSON.raw }
func (r *FolderNewResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Badge color, or null.
type FolderNewResponseColor string

const (
	FolderNewResponseColorSlate   FolderNewResponseColor = "slate"
	FolderNewResponseColorBlue    FolderNewResponseColor = "blue"
	FolderNewResponseColorIndigo  FolderNewResponseColor = "indigo"
	FolderNewResponseColorViolet  FolderNewResponseColor = "violet"
	FolderNewResponseColorPink    FolderNewResponseColor = "pink"
	FolderNewResponseColorRed     FolderNewResponseColor = "red"
	FolderNewResponseColorOrange  FolderNewResponseColor = "orange"
	FolderNewResponseColorAmber   FolderNewResponseColor = "amber"
	FolderNewResponseColorEmerald FolderNewResponseColor = "emerald"
	FolderNewResponseColorTeal    FolderNewResponseColor = "teal"
	FolderNewResponseColorCyan    FolderNewResponseColor = "cyan"
)

type FolderGetResponse struct {
	ID        string `json:"id" api:"required" format:"uuid"`
	AccountID string `json:"accountId" api:"required"`
	Name      string `json:"name" api:"required"`
	// Badge color, or null.
	//
	// Any of "slate", "blue", "indigo", "violet", "pink", "red", "orange", "amber",
	// "emerald", "teal", "cyan".
	Color       FolderGetResponseColor `json:"color" api:"nullable"`
	CreatedAt   string                 `json:"createdAt" api:"nullable"`
	Description string                 `json:"description" api:"nullable"`
	// Items filed in the folder. Counted on the folder list only; null elsewhere.
	ItemCount int64  `json:"itemCount" api:"nullable"`
	UpdatedAt string `json:"updatedAt" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		AccountID   respjson.Field
		Name        respjson.Field
		Color       respjson.Field
		CreatedAt   respjson.Field
		Description respjson.Field
		ItemCount   respjson.Field
		UpdatedAt   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FolderGetResponse) RawJSON() string { return r.JSON.raw }
func (r *FolderGetResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Badge color, or null.
type FolderGetResponseColor string

const (
	FolderGetResponseColorSlate   FolderGetResponseColor = "slate"
	FolderGetResponseColorBlue    FolderGetResponseColor = "blue"
	FolderGetResponseColorIndigo  FolderGetResponseColor = "indigo"
	FolderGetResponseColorViolet  FolderGetResponseColor = "violet"
	FolderGetResponseColorPink    FolderGetResponseColor = "pink"
	FolderGetResponseColorRed     FolderGetResponseColor = "red"
	FolderGetResponseColorOrange  FolderGetResponseColor = "orange"
	FolderGetResponseColorAmber   FolderGetResponseColor = "amber"
	FolderGetResponseColorEmerald FolderGetResponseColor = "emerald"
	FolderGetResponseColorTeal    FolderGetResponseColor = "teal"
	FolderGetResponseColorCyan    FolderGetResponseColor = "cyan"
)

type FolderUpdateResponse struct {
	ID        string `json:"id" api:"required" format:"uuid"`
	AccountID string `json:"accountId" api:"required"`
	Name      string `json:"name" api:"required"`
	// Badge color, or null.
	//
	// Any of "slate", "blue", "indigo", "violet", "pink", "red", "orange", "amber",
	// "emerald", "teal", "cyan".
	Color       FolderUpdateResponseColor `json:"color" api:"nullable"`
	CreatedAt   string                    `json:"createdAt" api:"nullable"`
	Description string                    `json:"description" api:"nullable"`
	// Items filed in the folder. Counted on the folder list only; null elsewhere.
	ItemCount int64  `json:"itemCount" api:"nullable"`
	UpdatedAt string `json:"updatedAt" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		AccountID   respjson.Field
		Name        respjson.Field
		Color       respjson.Field
		CreatedAt   respjson.Field
		Description respjson.Field
		ItemCount   respjson.Field
		UpdatedAt   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FolderUpdateResponse) RawJSON() string { return r.JSON.raw }
func (r *FolderUpdateResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Badge color, or null.
type FolderUpdateResponseColor string

const (
	FolderUpdateResponseColorSlate   FolderUpdateResponseColor = "slate"
	FolderUpdateResponseColorBlue    FolderUpdateResponseColor = "blue"
	FolderUpdateResponseColorIndigo  FolderUpdateResponseColor = "indigo"
	FolderUpdateResponseColorViolet  FolderUpdateResponseColor = "violet"
	FolderUpdateResponseColorPink    FolderUpdateResponseColor = "pink"
	FolderUpdateResponseColorRed     FolderUpdateResponseColor = "red"
	FolderUpdateResponseColorOrange  FolderUpdateResponseColor = "orange"
	FolderUpdateResponseColorAmber   FolderUpdateResponseColor = "amber"
	FolderUpdateResponseColorEmerald FolderUpdateResponseColor = "emerald"
	FolderUpdateResponseColorTeal    FolderUpdateResponseColor = "teal"
	FolderUpdateResponseColorCyan    FolderUpdateResponseColor = "cyan"
)

type FolderDeleteResponse struct {
	ID      string `json:"id" api:"required"`
	Deleted bool   `json:"deleted" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Deleted     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FolderDeleteResponse) RawJSON() string { return r.JSON.raw }
func (r *FolderDeleteResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FolderMoveResponse struct {
	// Items now in the folder, or now unfiled when folderId is null.
	AssignedCount int64                          `json:"assignedCount" api:"required"`
	Assignments   []FolderMoveResponseAssignment `json:"assignments" api:"required"`
	// Any of "source", "destination", "experiment", "featureFlag", "dashboard", "map",
	// "media".
	EntityKind FolderMoveResponseEntityKind `json:"entityKind" api:"required"`
	FolderID   string                       `json:"folderId" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AssignedCount respjson.Field
		Assignments   respjson.Field
		EntityKind    respjson.Field
		FolderID      respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FolderMoveResponse) RawJSON() string { return r.JSON.raw }
func (r *FolderMoveResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FolderMoveResponseAssignment struct {
	EntityID string `json:"entityId" api:"required"`
	FolderID string `json:"folderId" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		EntityID    respjson.Field
		FolderID    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FolderMoveResponseAssignment) RawJSON() string { return r.JSON.raw }
func (r *FolderMoveResponseAssignment) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FolderMoveResponseEntityKind string

const (
	FolderMoveResponseEntityKindSource      FolderMoveResponseEntityKind = "source"
	FolderMoveResponseEntityKindDestination FolderMoveResponseEntityKind = "destination"
	FolderMoveResponseEntityKindExperiment  FolderMoveResponseEntityKind = "experiment"
	FolderMoveResponseEntityKindFeatureFlag FolderMoveResponseEntityKind = "featureFlag"
	FolderMoveResponseEntityKindDashboard   FolderMoveResponseEntityKind = "dashboard"
	FolderMoveResponseEntityKindMap         FolderMoveResponseEntityKind = "map"
	FolderMoveResponseEntityKindMedia       FolderMoveResponseEntityKind = "media"
)

type FolderListParams struct {
	// Opaque pagination.nextCursor from the previous page. It belongs to one search
	// and entityKind; changing either needs a new list without a cursor.
	Cursor param.Opt[string] `query:"cursor,omitzero" json:"-"`
	// Maximum number of folders to return. Defaults to 100. Must be at least 1; values
	// above 500 are clamped to 500.
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// Case-insensitive substring match on the folder name.
	Search param.Opt[string] `query:"search,omitzero" json:"-"`
	// Count only items of this kind in itemCount, and list folders that hold some
	// first. Every folder is still returned.
	//
	// Any of "source", "destination", "experiment", "featureFlag", "dashboard", "map",
	// "media".
	EntityKind FolderListParamsEntityKind `query:"entityKind,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [FolderListParams]'s query parameters as `url.Values`.
func (r FolderListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Count only items of this kind in itemCount, and list folders that hold some
// first. Every folder is still returned.
type FolderListParamsEntityKind string

const (
	FolderListParamsEntityKindSource      FolderListParamsEntityKind = "source"
	FolderListParamsEntityKindDestination FolderListParamsEntityKind = "destination"
	FolderListParamsEntityKindExperiment  FolderListParamsEntityKind = "experiment"
	FolderListParamsEntityKindFeatureFlag FolderListParamsEntityKind = "featureFlag"
	FolderListParamsEntityKindDashboard   FolderListParamsEntityKind = "dashboard"
	FolderListParamsEntityKindMap         FolderListParamsEntityKind = "map"
	FolderListParamsEntityKindMedia       FolderListParamsEntityKind = "media"
)

type FolderNewParams struct {
	// Folder name. Case-insensitively unique within the organization.
	Name string `json:"name" api:"required"`
	// Optional short description for the folder.
	Description param.Opt[string] `json:"description,omitzero"`
	// Optional folder badge color.
	//
	// Any of "slate", "blue", "indigo", "violet", "pink", "red", "orange", "amber",
	// "emerald", "teal", "cyan".
	Color FolderNewParamsColor `json:"color,omitzero"`
	paramObj
}

func (r FolderNewParams) MarshalJSON() (data []byte, err error) {
	type shadow FolderNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *FolderNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Optional folder badge color.
type FolderNewParamsColor string

const (
	FolderNewParamsColorSlate   FolderNewParamsColor = "slate"
	FolderNewParamsColorBlue    FolderNewParamsColor = "blue"
	FolderNewParamsColorIndigo  FolderNewParamsColor = "indigo"
	FolderNewParamsColorViolet  FolderNewParamsColor = "violet"
	FolderNewParamsColorPink    FolderNewParamsColor = "pink"
	FolderNewParamsColorRed     FolderNewParamsColor = "red"
	FolderNewParamsColorOrange  FolderNewParamsColor = "orange"
	FolderNewParamsColorAmber   FolderNewParamsColor = "amber"
	FolderNewParamsColorEmerald FolderNewParamsColor = "emerald"
	FolderNewParamsColorTeal    FolderNewParamsColor = "teal"
	FolderNewParamsColorCyan    FolderNewParamsColor = "cyan"
)

type FolderUpdateParams struct {
	// Updated folder description, or null to clear.
	Description param.Opt[string] `json:"description,omitzero"`
	// Updated folder name. Case-insensitively unique within the organization.
	Name param.Opt[string] `json:"name,omitzero"`
	// Updated folder badge color, or null to clear.
	//
	// Any of "slate", "blue", "indigo", "violet", "pink", "red", "orange", "amber",
	// "emerald", "teal", "cyan".
	Color FolderUpdateParamsColor `json:"color,omitzero"`
	paramObj
}

func (r FolderUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow FolderUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *FolderUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Updated folder badge color, or null to clear.
type FolderUpdateParamsColor string

const (
	FolderUpdateParamsColorSlate   FolderUpdateParamsColor = "slate"
	FolderUpdateParamsColorBlue    FolderUpdateParamsColor = "blue"
	FolderUpdateParamsColorIndigo  FolderUpdateParamsColor = "indigo"
	FolderUpdateParamsColorViolet  FolderUpdateParamsColor = "violet"
	FolderUpdateParamsColorPink    FolderUpdateParamsColor = "pink"
	FolderUpdateParamsColorRed     FolderUpdateParamsColor = "red"
	FolderUpdateParamsColorOrange  FolderUpdateParamsColor = "orange"
	FolderUpdateParamsColorAmber   FolderUpdateParamsColor = "amber"
	FolderUpdateParamsColorEmerald FolderUpdateParamsColor = "emerald"
	FolderUpdateParamsColorTeal    FolderUpdateParamsColor = "teal"
	FolderUpdateParamsColorCyan    FolderUpdateParamsColor = "cyan"
)

type FolderMoveParams struct {
	// Folder to move the items into, or null to take them out of their folder.
	FolderID param.Opt[string] `json:"folderId,omitzero" api:"required" format:"uuid"`
	// IDs of the items to move, 1 to 100.
	EntityIDs []string `json:"entityIds,omitzero" api:"required"`
	// What the items are. One call moves one kind. Use `map` for locations and `media`
	// for videos.
	//
	// Any of "source", "destination", "experiment", "featureFlag", "dashboard", "map",
	// "media".
	EntityKind FolderMoveParamsEntityKind `json:"entityKind,omitzero" api:"required"`
	paramObj
}

func (r FolderMoveParams) MarshalJSON() (data []byte, err error) {
	type shadow FolderMoveParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *FolderMoveParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// What the items are. One call moves one kind. Use `map` for locations and `media`
// for videos.
type FolderMoveParamsEntityKind string

const (
	FolderMoveParamsEntityKindSource      FolderMoveParamsEntityKind = "source"
	FolderMoveParamsEntityKindDestination FolderMoveParamsEntityKind = "destination"
	FolderMoveParamsEntityKindExperiment  FolderMoveParamsEntityKind = "experiment"
	FolderMoveParamsEntityKindFeatureFlag FolderMoveParamsEntityKind = "featureFlag"
	FolderMoveParamsEntityKindDashboard   FolderMoveParamsEntityKind = "dashboard"
	FolderMoveParamsEntityKindMap         FolderMoveParamsEntityKind = "map"
	FolderMoveParamsEntityKindMedia       FolderMoveParamsEntityKind = "media"
)
