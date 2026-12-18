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

// LocationService contains methods and other services that help with interacting
// with the ours-privacy-platform API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewLocationService] method instead.
type LocationService struct {
	Options []option.RequestOption
}

// NewLocationService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewLocationService(opts ...option.RequestOption) (r LocationService) {
	r = LocationService{}
	r.Options = opts
	return
}

// List every location for this account. Not paginated — each account has a small
// map-count limit (single digits in practice) so the response always fits in a
// single page. Requires API-key scope or current OAuth user permission: maps:list
func (r *LocationService) List(ctx context.Context, query LocationListParams, opts ...option.RequestOption) (res *LocationListResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "rest/v1/locations"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Create a new location (map embed). All address fields are optional and can be
// filled in later via PATCH. Returns the slim entity with the server-assigned `id`
// so callers can immediately request `GET /rest/v1/locations/{id}/embed-code`.
// Requires API-key scope or current OAuth user permission: maps:create
func (r *LocationService) New(ctx context.Context, body LocationNewParams, opts ...option.RequestOption) (res *LocationNewResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "rest/v1/locations"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Retrieve a location and its address and map configuration by id. Requires
// API-key scope or current OAuth user permission: maps:find
func (r *LocationService) Get(ctx context.Context, id string, opts ...option.RequestOption) (res *LocationGetResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/locations/%s", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Partially update a location. Only the fields you send are changed.
// `additionalAddresses` is replaced wholesale when sent — partial item updates are
// not merged. The map's computed center is recalculated from the latest
// coordinates unless you send `center` explicitly. Requires API-key scope or
// current OAuth user permission: maps:update
func (r *LocationService) Update(ctx context.Context, id string, body LocationUpdateParams, opts ...option.RequestOption) (res *LocationUpdateResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/locations/%s", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, body, &res, opts...)
	return res, err
}

// Generate the paste-ready HTML embed snippet for a location. The response is a
// single self-contained HTML string (a `<style>` block + `<div>` wrapping an
// `<iframe>` pointed at the Ours Privacy maps CDN, plus an optional JSON-LD
// `<script>`). Customize the render with the optional query params (`color`,
// `theme`, `colorScheme`, `mapStyle`, `includeAddressBox`, `zoom`,
// `includeControls`, `includeSEOSchema`); all have sane defaults. Requires API-key
// scope or current OAuth user permission: maps:find
func (r *LocationService) EmbedCode(ctx context.Context, id string, query LocationEmbedCodeParams, opts ...option.RequestOption) (res *LocationEmbedCodeResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/locations/%s/embed-code", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

type LocationListResponse struct {
	// Locations visible to this account.
	Entities []LocationListResponseEntity `json:"entities" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Entities    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r LocationListResponse) RawJSON() string { return r.JSON.raw }
func (r *LocationListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type LocationListResponseEntity struct {
	// Unique id of the location.
	ID string `json:"id" api:"required" format:"uuid"`
	// Account that owns the location.
	AccountID           string                                        `json:"accountId" api:"required"`
	AdditionalAddresses []LocationListResponseEntityAdditionalAddress `json:"additionalAddresses" api:"nullable"`
	// Center point used to display the map.
	Center LocationListResponseEntityCenter `json:"center" api:"nullable"`
	// City.
	City string `json:"city" api:"nullable"`
	// Country.
	Country string `json:"country" api:"nullable"`
	// When the location was created.
	CreatedAt string `json:"createdAt" api:"nullable"`
	// Custom domain used by the map embed.
	CustomDomain string `json:"customDomain" api:"nullable"`
	// Organization folder this location is filed in, or `null` when unassigned. Filter
	// the list by it with `folder`.
	FolderID string `json:"folderId" api:"nullable"`
	// Latitude coordinate.
	Latitude float64 `json:"latitude" api:"nullable"`
	// First address line.
	Line1 string `json:"line1" api:"nullable"`
	// Second address line.
	Line2 string `json:"line2" api:"nullable"`
	// Longitude coordinate.
	Longitude float64 `json:"longitude" api:"nullable"`
	// Name of the map.
	MapName string `json:"mapName" api:"nullable"`
	// Name of the location.
	Name string `json:"name" api:"nullable"`
	// Phone number for the location.
	PhoneNumber string `json:"phoneNumber" api:"nullable"`
	// State or region.
	State string `json:"state" api:"nullable"`
	// When the location was last updated.
	UpdatedAt string `json:"updatedAt" api:"nullable"`
	// Link text for the website URL.
	WebsiteLinkText string `json:"websiteLinkText" api:"nullable"`
	// Website URL for the location.
	WebsiteURL string `json:"websiteUrl" api:"nullable"`
	// Postal code.
	Zip string `json:"zip" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                  respjson.Field
		AccountID           respjson.Field
		AdditionalAddresses respjson.Field
		Center              respjson.Field
		City                respjson.Field
		Country             respjson.Field
		CreatedAt           respjson.Field
		CustomDomain        respjson.Field
		FolderID            respjson.Field
		Latitude            respjson.Field
		Line1               respjson.Field
		Line2               respjson.Field
		Longitude           respjson.Field
		MapName             respjson.Field
		Name                respjson.Field
		PhoneNumber         respjson.Field
		State               respjson.Field
		UpdatedAt           respjson.Field
		WebsiteLinkText     respjson.Field
		WebsiteURL          respjson.Field
		Zip                 respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r LocationListResponseEntity) RawJSON() string { return r.JSON.raw }
func (r *LocationListResponseEntity) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type LocationListResponseEntityAdditionalAddress struct {
	// City.
	City string `json:"city" api:"nullable"`
	// Country.
	Country string `json:"country" api:"nullable"`
	// Latitude coordinate.
	Latitude float64 `json:"latitude" api:"nullable"`
	// First address line.
	Line1 string `json:"line1" api:"nullable"`
	// Second address line.
	Line2 string `json:"line2" api:"nullable"`
	// Longitude coordinate.
	Longitude float64 `json:"longitude" api:"nullable"`
	// Name of this address.
	Name string `json:"name" api:"nullable"`
	// Phone number for this address.
	PhoneNumber string `json:"phoneNumber" api:"nullable"`
	// State or region.
	State string `json:"state" api:"nullable"`
	// Link text for the website URL.
	WebsiteLinkText string `json:"websiteLinkText" api:"nullable"`
	// Website URL for this address.
	WebsiteURL string `json:"websiteUrl" api:"nullable"`
	// Postal code.
	Zip string `json:"zip" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		City            respjson.Field
		Country         respjson.Field
		Latitude        respjson.Field
		Line1           respjson.Field
		Line2           respjson.Field
		Longitude       respjson.Field
		Name            respjson.Field
		PhoneNumber     respjson.Field
		State           respjson.Field
		WebsiteLinkText respjson.Field
		WebsiteURL      respjson.Field
		Zip             respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r LocationListResponseEntityAdditionalAddress) RawJSON() string { return r.JSON.raw }
func (r *LocationListResponseEntityAdditionalAddress) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Center point used to display the map.
type LocationListResponseEntityCenter struct {
	// Latitude coordinate.
	Latitude float64 `json:"latitude" api:"required"`
	// Longitude coordinate.
	Longitude float64 `json:"longitude" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Latitude    respjson.Field
		Longitude   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r LocationListResponseEntityCenter) RawJSON() string { return r.JSON.raw }
func (r *LocationListResponseEntityCenter) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type LocationNewResponse struct {
	// Unique id of the location.
	ID string `json:"id" api:"required" format:"uuid"`
	// Account that owns the location.
	AccountID           string                                 `json:"accountId" api:"required"`
	AdditionalAddresses []LocationNewResponseAdditionalAddress `json:"additionalAddresses" api:"nullable"`
	// Center point used to display the map.
	Center LocationNewResponseCenter `json:"center" api:"nullable"`
	// City.
	City string `json:"city" api:"nullable"`
	// Country.
	Country string `json:"country" api:"nullable"`
	// When the location was created.
	CreatedAt string `json:"createdAt" api:"nullable"`
	// Custom domain used by the map embed.
	CustomDomain string `json:"customDomain" api:"nullable"`
	// Organization folder this location is filed in, or `null` when unassigned. Filter
	// the list by it with `folder`.
	FolderID string `json:"folderId" api:"nullable"`
	// Latitude coordinate.
	Latitude float64 `json:"latitude" api:"nullable"`
	// First address line.
	Line1 string `json:"line1" api:"nullable"`
	// Second address line.
	Line2 string `json:"line2" api:"nullable"`
	// Longitude coordinate.
	Longitude float64 `json:"longitude" api:"nullable"`
	// Name of the map.
	MapName string `json:"mapName" api:"nullable"`
	// Name of the location.
	Name string `json:"name" api:"nullable"`
	// Phone number for the location.
	PhoneNumber string `json:"phoneNumber" api:"nullable"`
	// State or region.
	State string `json:"state" api:"nullable"`
	// When the location was last updated.
	UpdatedAt string `json:"updatedAt" api:"nullable"`
	// Link text for the website URL.
	WebsiteLinkText string `json:"websiteLinkText" api:"nullable"`
	// Website URL for the location.
	WebsiteURL string `json:"websiteUrl" api:"nullable"`
	// Postal code.
	Zip string `json:"zip" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                  respjson.Field
		AccountID           respjson.Field
		AdditionalAddresses respjson.Field
		Center              respjson.Field
		City                respjson.Field
		Country             respjson.Field
		CreatedAt           respjson.Field
		CustomDomain        respjson.Field
		FolderID            respjson.Field
		Latitude            respjson.Field
		Line1               respjson.Field
		Line2               respjson.Field
		Longitude           respjson.Field
		MapName             respjson.Field
		Name                respjson.Field
		PhoneNumber         respjson.Field
		State               respjson.Field
		UpdatedAt           respjson.Field
		WebsiteLinkText     respjson.Field
		WebsiteURL          respjson.Field
		Zip                 respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r LocationNewResponse) RawJSON() string { return r.JSON.raw }
func (r *LocationNewResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type LocationNewResponseAdditionalAddress struct {
	// City.
	City string `json:"city" api:"nullable"`
	// Country.
	Country string `json:"country" api:"nullable"`
	// Latitude coordinate.
	Latitude float64 `json:"latitude" api:"nullable"`
	// First address line.
	Line1 string `json:"line1" api:"nullable"`
	// Second address line.
	Line2 string `json:"line2" api:"nullable"`
	// Longitude coordinate.
	Longitude float64 `json:"longitude" api:"nullable"`
	// Name of this address.
	Name string `json:"name" api:"nullable"`
	// Phone number for this address.
	PhoneNumber string `json:"phoneNumber" api:"nullable"`
	// State or region.
	State string `json:"state" api:"nullable"`
	// Link text for the website URL.
	WebsiteLinkText string `json:"websiteLinkText" api:"nullable"`
	// Website URL for this address.
	WebsiteURL string `json:"websiteUrl" api:"nullable"`
	// Postal code.
	Zip string `json:"zip" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		City            respjson.Field
		Country         respjson.Field
		Latitude        respjson.Field
		Line1           respjson.Field
		Line2           respjson.Field
		Longitude       respjson.Field
		Name            respjson.Field
		PhoneNumber     respjson.Field
		State           respjson.Field
		WebsiteLinkText respjson.Field
		WebsiteURL      respjson.Field
		Zip             respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r LocationNewResponseAdditionalAddress) RawJSON() string { return r.JSON.raw }
func (r *LocationNewResponseAdditionalAddress) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Center point used to display the map.
type LocationNewResponseCenter struct {
	// Latitude coordinate.
	Latitude float64 `json:"latitude" api:"required"`
	// Longitude coordinate.
	Longitude float64 `json:"longitude" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Latitude    respjson.Field
		Longitude   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r LocationNewResponseCenter) RawJSON() string { return r.JSON.raw }
func (r *LocationNewResponseCenter) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type LocationGetResponse struct {
	// Unique id of the location.
	ID string `json:"id" api:"required" format:"uuid"`
	// Account that owns the location.
	AccountID           string                                 `json:"accountId" api:"required"`
	AdditionalAddresses []LocationGetResponseAdditionalAddress `json:"additionalAddresses" api:"nullable"`
	// Center point used to display the map.
	Center LocationGetResponseCenter `json:"center" api:"nullable"`
	// City.
	City string `json:"city" api:"nullable"`
	// Country.
	Country string `json:"country" api:"nullable"`
	// When the location was created.
	CreatedAt string `json:"createdAt" api:"nullable"`
	// Custom domain used by the map embed.
	CustomDomain string `json:"customDomain" api:"nullable"`
	// Organization folder this location is filed in, or `null` when unassigned. Filter
	// the list by it with `folder`.
	FolderID string `json:"folderId" api:"nullable"`
	// Latitude coordinate.
	Latitude float64 `json:"latitude" api:"nullable"`
	// First address line.
	Line1 string `json:"line1" api:"nullable"`
	// Second address line.
	Line2 string `json:"line2" api:"nullable"`
	// Longitude coordinate.
	Longitude float64 `json:"longitude" api:"nullable"`
	// Name of the map.
	MapName string `json:"mapName" api:"nullable"`
	// Name of the location.
	Name string `json:"name" api:"nullable"`
	// Phone number for the location.
	PhoneNumber string `json:"phoneNumber" api:"nullable"`
	// State or region.
	State string `json:"state" api:"nullable"`
	// When the location was last updated.
	UpdatedAt string `json:"updatedAt" api:"nullable"`
	// Link text for the website URL.
	WebsiteLinkText string `json:"websiteLinkText" api:"nullable"`
	// Website URL for the location.
	WebsiteURL string `json:"websiteUrl" api:"nullable"`
	// Postal code.
	Zip string `json:"zip" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                  respjson.Field
		AccountID           respjson.Field
		AdditionalAddresses respjson.Field
		Center              respjson.Field
		City                respjson.Field
		Country             respjson.Field
		CreatedAt           respjson.Field
		CustomDomain        respjson.Field
		FolderID            respjson.Field
		Latitude            respjson.Field
		Line1               respjson.Field
		Line2               respjson.Field
		Longitude           respjson.Field
		MapName             respjson.Field
		Name                respjson.Field
		PhoneNumber         respjson.Field
		State               respjson.Field
		UpdatedAt           respjson.Field
		WebsiteLinkText     respjson.Field
		WebsiteURL          respjson.Field
		Zip                 respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r LocationGetResponse) RawJSON() string { return r.JSON.raw }
func (r *LocationGetResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type LocationGetResponseAdditionalAddress struct {
	// City.
	City string `json:"city" api:"nullable"`
	// Country.
	Country string `json:"country" api:"nullable"`
	// Latitude coordinate.
	Latitude float64 `json:"latitude" api:"nullable"`
	// First address line.
	Line1 string `json:"line1" api:"nullable"`
	// Second address line.
	Line2 string `json:"line2" api:"nullable"`
	// Longitude coordinate.
	Longitude float64 `json:"longitude" api:"nullable"`
	// Name of this address.
	Name string `json:"name" api:"nullable"`
	// Phone number for this address.
	PhoneNumber string `json:"phoneNumber" api:"nullable"`
	// State or region.
	State string `json:"state" api:"nullable"`
	// Link text for the website URL.
	WebsiteLinkText string `json:"websiteLinkText" api:"nullable"`
	// Website URL for this address.
	WebsiteURL string `json:"websiteUrl" api:"nullable"`
	// Postal code.
	Zip string `json:"zip" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		City            respjson.Field
		Country         respjson.Field
		Latitude        respjson.Field
		Line1           respjson.Field
		Line2           respjson.Field
		Longitude       respjson.Field
		Name            respjson.Field
		PhoneNumber     respjson.Field
		State           respjson.Field
		WebsiteLinkText respjson.Field
		WebsiteURL      respjson.Field
		Zip             respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r LocationGetResponseAdditionalAddress) RawJSON() string { return r.JSON.raw }
func (r *LocationGetResponseAdditionalAddress) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Center point used to display the map.
type LocationGetResponseCenter struct {
	// Latitude coordinate.
	Latitude float64 `json:"latitude" api:"required"`
	// Longitude coordinate.
	Longitude float64 `json:"longitude" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Latitude    respjson.Field
		Longitude   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r LocationGetResponseCenter) RawJSON() string { return r.JSON.raw }
func (r *LocationGetResponseCenter) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type LocationUpdateResponse struct {
	// Unique id of the location.
	ID string `json:"id" api:"required" format:"uuid"`
	// Account that owns the location.
	AccountID           string                                    `json:"accountId" api:"required"`
	AdditionalAddresses []LocationUpdateResponseAdditionalAddress `json:"additionalAddresses" api:"nullable"`
	// Center point used to display the map.
	Center LocationUpdateResponseCenter `json:"center" api:"nullable"`
	// City.
	City string `json:"city" api:"nullable"`
	// Country.
	Country string `json:"country" api:"nullable"`
	// When the location was created.
	CreatedAt string `json:"createdAt" api:"nullable"`
	// Custom domain used by the map embed.
	CustomDomain string `json:"customDomain" api:"nullable"`
	// Organization folder this location is filed in, or `null` when unassigned. Filter
	// the list by it with `folder`.
	FolderID string `json:"folderId" api:"nullable"`
	// Latitude coordinate.
	Latitude float64 `json:"latitude" api:"nullable"`
	// First address line.
	Line1 string `json:"line1" api:"nullable"`
	// Second address line.
	Line2 string `json:"line2" api:"nullable"`
	// Longitude coordinate.
	Longitude float64 `json:"longitude" api:"nullable"`
	// Name of the map.
	MapName string `json:"mapName" api:"nullable"`
	// Name of the location.
	Name string `json:"name" api:"nullable"`
	// Phone number for the location.
	PhoneNumber string `json:"phoneNumber" api:"nullable"`
	// State or region.
	State string `json:"state" api:"nullable"`
	// When the location was last updated.
	UpdatedAt string `json:"updatedAt" api:"nullable"`
	// Link text for the website URL.
	WebsiteLinkText string `json:"websiteLinkText" api:"nullable"`
	// Website URL for the location.
	WebsiteURL string `json:"websiteUrl" api:"nullable"`
	// Postal code.
	Zip string `json:"zip" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                  respjson.Field
		AccountID           respjson.Field
		AdditionalAddresses respjson.Field
		Center              respjson.Field
		City                respjson.Field
		Country             respjson.Field
		CreatedAt           respjson.Field
		CustomDomain        respjson.Field
		FolderID            respjson.Field
		Latitude            respjson.Field
		Line1               respjson.Field
		Line2               respjson.Field
		Longitude           respjson.Field
		MapName             respjson.Field
		Name                respjson.Field
		PhoneNumber         respjson.Field
		State               respjson.Field
		UpdatedAt           respjson.Field
		WebsiteLinkText     respjson.Field
		WebsiteURL          respjson.Field
		Zip                 respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r LocationUpdateResponse) RawJSON() string { return r.JSON.raw }
func (r *LocationUpdateResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type LocationUpdateResponseAdditionalAddress struct {
	// City.
	City string `json:"city" api:"nullable"`
	// Country.
	Country string `json:"country" api:"nullable"`
	// Latitude coordinate.
	Latitude float64 `json:"latitude" api:"nullable"`
	// First address line.
	Line1 string `json:"line1" api:"nullable"`
	// Second address line.
	Line2 string `json:"line2" api:"nullable"`
	// Longitude coordinate.
	Longitude float64 `json:"longitude" api:"nullable"`
	// Name of this address.
	Name string `json:"name" api:"nullable"`
	// Phone number for this address.
	PhoneNumber string `json:"phoneNumber" api:"nullable"`
	// State or region.
	State string `json:"state" api:"nullable"`
	// Link text for the website URL.
	WebsiteLinkText string `json:"websiteLinkText" api:"nullable"`
	// Website URL for this address.
	WebsiteURL string `json:"websiteUrl" api:"nullable"`
	// Postal code.
	Zip string `json:"zip" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		City            respjson.Field
		Country         respjson.Field
		Latitude        respjson.Field
		Line1           respjson.Field
		Line2           respjson.Field
		Longitude       respjson.Field
		Name            respjson.Field
		PhoneNumber     respjson.Field
		State           respjson.Field
		WebsiteLinkText respjson.Field
		WebsiteURL      respjson.Field
		Zip             respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r LocationUpdateResponseAdditionalAddress) RawJSON() string { return r.JSON.raw }
func (r *LocationUpdateResponseAdditionalAddress) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Center point used to display the map.
type LocationUpdateResponseCenter struct {
	// Latitude coordinate.
	Latitude float64 `json:"latitude" api:"required"`
	// Longitude coordinate.
	Longitude float64 `json:"longitude" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Latitude    respjson.Field
		Longitude   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r LocationUpdateResponseCenter) RawJSON() string { return r.JSON.raw }
func (r *LocationUpdateResponseCenter) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type LocationEmbedCodeResponse struct {
	// Paste-ready HTML snippet containing the map iframe and optional JSON-LD.
	EmbedCode string `json:"embedCode" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		EmbedCode   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r LocationEmbedCodeResponse) RawJSON() string { return r.JSON.raw }
func (r *LocationEmbedCodeResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type LocationListParams struct {
	// Optional folder filter: a folder ID lists only the locations in that folder, and
	// `__unassigned` lists the locations in no folder. Empty values apply no filter.
	Folder LocationListParamsFolder `query:"folder,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [LocationListParams]'s query parameters as `url.Values`.
func (r LocationListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Optional folder filter: a folder ID lists only the locations in that folder, and
// `__unassigned` lists the locations in no folder. Empty values apply no filter.
type LocationListParamsFolder string

const (
	LocationListParamsFolder_Unassigned LocationListParamsFolder = "__unassigned"
	LocationListParamsFolderEmpty       LocationListParamsFolder = ""
)

type LocationNewParams struct {
	// City.
	City param.Opt[string] `json:"city,omitzero"`
	// Country.
	Country param.Opt[string] `json:"country,omitzero"`
	// Custom domain used by the map embed.
	CustomDomain param.Opt[string] `json:"customDomain,omitzero"`
	// Latitude coordinate.
	Latitude param.Opt[float64] `json:"latitude,omitzero"`
	// First address line.
	Line1 param.Opt[string] `json:"line1,omitzero"`
	// Second address line.
	Line2 param.Opt[string] `json:"line2,omitzero"`
	// Longitude coordinate.
	Longitude param.Opt[float64] `json:"longitude,omitzero"`
	// Name of the map.
	MapName param.Opt[string] `json:"mapName,omitzero"`
	// Name of the location.
	Name param.Opt[string] `json:"name,omitzero"`
	// Phone number for the location.
	PhoneNumber param.Opt[string] `json:"phoneNumber,omitzero"`
	// State or region.
	State param.Opt[string] `json:"state,omitzero"`
	// Link text for the website URL.
	WebsiteLinkText param.Opt[string] `json:"websiteLinkText,omitzero"`
	// Website URL for the location.
	WebsiteURL param.Opt[string] `json:"websiteUrl,omitzero"`
	// Postal code.
	Zip param.Opt[string] `json:"zip,omitzero"`
	// Additional map locations.
	AdditionalAddresses []LocationNewParamsAdditionalAddress `json:"additionalAddresses,omitzero"`
	// Center point used to display the map.
	Center LocationNewParamsCenter `json:"center,omitzero"`
	paramObj
}

func (r LocationNewParams) MarshalJSON() (data []byte, err error) {
	type shadow LocationNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *LocationNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Latitude, Longitude are required.
type LocationNewParamsAdditionalAddress struct {
	// Latitude coordinate.
	Latitude float64 `json:"latitude" api:"required"`
	// Longitude coordinate.
	Longitude float64 `json:"longitude" api:"required"`
	// City.
	City param.Opt[string] `json:"city,omitzero"`
	// Country.
	Country param.Opt[string] `json:"country,omitzero"`
	// First address line.
	Line1 param.Opt[string] `json:"line1,omitzero"`
	// Second address line.
	Line2 param.Opt[string] `json:"line2,omitzero"`
	// Name of this address.
	Name param.Opt[string] `json:"name,omitzero"`
	// Phone number for this address.
	PhoneNumber param.Opt[string] `json:"phoneNumber,omitzero"`
	// State or region.
	State param.Opt[string] `json:"state,omitzero"`
	// Link text for the website URL.
	WebsiteLinkText param.Opt[string] `json:"websiteLinkText,omitzero"`
	// Website URL for this address.
	WebsiteURL param.Opt[string] `json:"websiteUrl,omitzero"`
	// Postal code.
	Zip param.Opt[string] `json:"zip,omitzero"`
	paramObj
}

func (r LocationNewParamsAdditionalAddress) MarshalJSON() (data []byte, err error) {
	type shadow LocationNewParamsAdditionalAddress
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *LocationNewParamsAdditionalAddress) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Center point used to display the map.
//
// The properties Latitude, Longitude are required.
type LocationNewParamsCenter struct {
	// Latitude coordinate.
	Latitude float64 `json:"latitude" api:"required"`
	// Longitude coordinate.
	Longitude float64 `json:"longitude" api:"required"`
	paramObj
}

func (r LocationNewParamsCenter) MarshalJSON() (data []byte, err error) {
	type shadow LocationNewParamsCenter
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *LocationNewParamsCenter) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type LocationUpdateParams struct {
	// City.
	City param.Opt[string] `json:"city,omitzero"`
	// Country.
	Country param.Opt[string] `json:"country,omitzero"`
	// Custom domain used by the map embed.
	CustomDomain param.Opt[string] `json:"customDomain,omitzero"`
	// Latitude coordinate.
	Latitude param.Opt[float64] `json:"latitude,omitzero"`
	// First address line.
	Line1 param.Opt[string] `json:"line1,omitzero"`
	// Second address line.
	Line2 param.Opt[string] `json:"line2,omitzero"`
	// Longitude coordinate.
	Longitude param.Opt[float64] `json:"longitude,omitzero"`
	// Name of the map.
	MapName param.Opt[string] `json:"mapName,omitzero"`
	// Name of the location.
	Name param.Opt[string] `json:"name,omitzero"`
	// Phone number for the location.
	PhoneNumber param.Opt[string] `json:"phoneNumber,omitzero"`
	// State or region.
	State param.Opt[string] `json:"state,omitzero"`
	// Link text for the website URL.
	WebsiteLinkText param.Opt[string] `json:"websiteLinkText,omitzero"`
	// Website URL for the location.
	WebsiteURL param.Opt[string] `json:"websiteUrl,omitzero"`
	// Postal code.
	Zip param.Opt[string] `json:"zip,omitzero"`
	// Additional map locations.
	AdditionalAddresses []LocationUpdateParamsAdditionalAddress `json:"additionalAddresses,omitzero"`
	// Center point used to display the map.
	Center LocationUpdateParamsCenter `json:"center,omitzero"`
	paramObj
}

func (r LocationUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow LocationUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *LocationUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Latitude, Longitude are required.
type LocationUpdateParamsAdditionalAddress struct {
	// Latitude coordinate.
	Latitude float64 `json:"latitude" api:"required"`
	// Longitude coordinate.
	Longitude float64 `json:"longitude" api:"required"`
	// City.
	City param.Opt[string] `json:"city,omitzero"`
	// Country.
	Country param.Opt[string] `json:"country,omitzero"`
	// First address line.
	Line1 param.Opt[string] `json:"line1,omitzero"`
	// Second address line.
	Line2 param.Opt[string] `json:"line2,omitzero"`
	// Name of this address.
	Name param.Opt[string] `json:"name,omitzero"`
	// Phone number for this address.
	PhoneNumber param.Opt[string] `json:"phoneNumber,omitzero"`
	// State or region.
	State param.Opt[string] `json:"state,omitzero"`
	// Link text for the website URL.
	WebsiteLinkText param.Opt[string] `json:"websiteLinkText,omitzero"`
	// Website URL for this address.
	WebsiteURL param.Opt[string] `json:"websiteUrl,omitzero"`
	// Postal code.
	Zip param.Opt[string] `json:"zip,omitzero"`
	paramObj
}

func (r LocationUpdateParamsAdditionalAddress) MarshalJSON() (data []byte, err error) {
	type shadow LocationUpdateParamsAdditionalAddress
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *LocationUpdateParamsAdditionalAddress) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Center point used to display the map.
//
// The properties Latitude, Longitude are required.
type LocationUpdateParamsCenter struct {
	// Latitude coordinate.
	Latitude float64 `json:"latitude" api:"required"`
	// Longitude coordinate.
	Longitude float64 `json:"longitude" api:"required"`
	paramObj
}

func (r LocationUpdateParamsCenter) MarshalJSON() (data []byte, err error) {
	type shadow LocationUpdateParamsCenter
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *LocationUpdateParamsCenter) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type LocationEmbedCodeParams struct {
	// Brand color used in the embedded map UI. Any CSS color string.
	Color param.Opt[string] `query:"color,omitzero" json:"-"`
	// Render the address sidebar overlay next to the map. Send false to hide it.
	IncludeAddressBox param.Opt[bool] `query:"includeAddressBox,omitzero" json:"-"`
	// Emit a schema.org Place JSON-LD block alongside the iframe.
	IncludeSeoSchema param.Opt[bool] `query:"includeSEOSchema,omitzero" json:"-"`
	// Initial map zoom level from 1 to 20.
	Zoom param.Opt[int64] `query:"zoom,omitzero" json:"-"`
	// Light or dark color scheme.
	//
	// Any of "light", "dark".
	ColorScheme LocationEmbedCodeParamsColorScheme `query:"colorScheme,omitzero" json:"-"`
	// Whether map controls appear; accessible enables keyboard navigation.
	//
	// Any of "yes", "no", "accessible".
	IncludeControls LocationEmbedCodeParamsIncludeControls `query:"includeControls,omitzero" json:"-"`
	// Base map style.
	//
	// Any of "Standard", "Monochrome".
	MapStyle LocationEmbedCodeParamsMapStyle `query:"mapStyle,omitzero" json:"-"`
	// Visual theme variant.
	//
	// Any of "default", "modern".
	Theme LocationEmbedCodeParamsTheme `query:"theme,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [LocationEmbedCodeParams]'s query parameters as
// `url.Values`.
func (r LocationEmbedCodeParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Light or dark color scheme.
type LocationEmbedCodeParamsColorScheme string

const (
	LocationEmbedCodeParamsColorSchemeLight LocationEmbedCodeParamsColorScheme = "light"
	LocationEmbedCodeParamsColorSchemeDark  LocationEmbedCodeParamsColorScheme = "dark"
)

// Whether map controls appear; accessible enables keyboard navigation.
type LocationEmbedCodeParamsIncludeControls string

const (
	LocationEmbedCodeParamsIncludeControlsYes        LocationEmbedCodeParamsIncludeControls = "yes"
	LocationEmbedCodeParamsIncludeControlsNo         LocationEmbedCodeParamsIncludeControls = "no"
	LocationEmbedCodeParamsIncludeControlsAccessible LocationEmbedCodeParamsIncludeControls = "accessible"
)

// Base map style.
type LocationEmbedCodeParamsMapStyle string

const (
	LocationEmbedCodeParamsMapStyleStandard   LocationEmbedCodeParamsMapStyle = "Standard"
	LocationEmbedCodeParamsMapStyleMonochrome LocationEmbedCodeParamsMapStyle = "Monochrome"
)

// Visual theme variant.
type LocationEmbedCodeParamsTheme string

const (
	LocationEmbedCodeParamsThemeDefault LocationEmbedCodeParamsTheme = "default"
	LocationEmbedCodeParamsThemeModern  LocationEmbedCodeParamsTheme = "modern"
)
