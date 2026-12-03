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
	"github.com/with-ours/platform-sdk-go/v2/internal/requestconfig"
	"github.com/with-ours/platform-sdk-go/v2/option"
	"github.com/with-ours/platform-sdk-go/v2/packages/respjson"
)

// VisitorProfileService contains methods and other services that help with
// interacting with the ours-privacy-platform API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewVisitorProfileService] method instead.
type VisitorProfileService struct {
	Options []option.RequestOption
}

// NewVisitorProfileService generates a new service that applies the given options
// to each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewVisitorProfileService(opts ...option.RequestOption) (r VisitorProfileService) {
	r = VisitorProfileService{}
	r.Options = opts
	return
}

// Read one visitor's current profile by visitor ID: identify traits (email, name,
// phone, address, company), custom visitor properties, the latest consent state,
// and first and last activity. Visitors that share an external ID are merged into
// one profile; `members` lists the merged visitor IDs, most recently seen first,
// and each trait takes the value from the most recently seen visitor that has one.
// To start from an email, name, or external ID, find the visitor ID with
// `GET /rest/v1/query-visitors/profile-search`. A visitor ID this account has
// never seen returns 404. Requires permission to view visitor data. Requires
// API-key scope or current OAuth user permission: report:view-visitor
func (r *VisitorProfileService) Get(ctx context.Context, id string, opts ...option.RequestOption) (res *VisitorProfileGetResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/visitor-profiles/%s", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

type VisitorProfileGetResponse struct {
	// Most recent consent state recorded for the visitor.
	Consent map[string]VisitorProfileGetResponseConsentUnion `json:"consent" api:"required"`
	// Custom visitor properties sent with identify or user properties.
	CustomProperties map[string]VisitorProfileGetResponseCustomPropertyUnion `json:"customProperties" api:"required"`
	// External ID shared by the merged visitors, or null when none was identified.
	ExternalID string `json:"externalId" api:"required"`
	// Earliest activity across the merged visitors.
	FirstSeenAt time.Time `json:"firstSeenAt" api:"required" format:"date-time"`
	// Most recent activity across the merged visitors.
	LastSeenAt time.Time `json:"lastSeenAt" api:"required" format:"date-time"`
	// Visitor IDs merged into the profile, most recently seen first.
	Members []VisitorProfileGetResponseMember `json:"members" api:"required"`
	// True when more visitors share the external ID than the profile merges (20).
	MembersTruncated bool `json:"membersTruncated" api:"required"`
	// Identify traits on the merged profile; each takes the value from the most
	// recently seen visitor that has one.
	Traits VisitorProfileGetResponseTraits `json:"traits" api:"required"`
	// Number of visitor IDs merged into the profile.
	VisitorCount int64 `json:"visitorCount" api:"required"`
	// The visitor ID that was requested.
	VisitorID string `json:"visitorId" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Consent          respjson.Field
		CustomProperties respjson.Field
		ExternalID       respjson.Field
		FirstSeenAt      respjson.Field
		LastSeenAt       respjson.Field
		Members          respjson.Field
		MembersTruncated respjson.Field
		Traits           respjson.Field
		VisitorCount     respjson.Field
		VisitorID        respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VisitorProfileGetResponse) RawJSON() string { return r.JSON.raw }
func (r *VisitorProfileGetResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// VisitorProfileGetResponseConsentUnion contains all possible properties and
// values from [string], [float64], [bool], [[]any], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfVisitorProfileGetResponseConsentMapItem]
type VisitorProfileGetResponseConsentUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfVisitorProfileGetResponseConsentMapItem any `json:",inline"`
	JSON                                      struct {
		OfString                                  respjson.Field
		OfFloat                                   respjson.Field
		OfBool                                    respjson.Field
		OfAnyArray                                respjson.Field
		OfVisitorProfileGetResponseConsentMapItem respjson.Field
		raw                                       string
	} `json:"-"`
}

func (u VisitorProfileGetResponseConsentUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u VisitorProfileGetResponseConsentUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u VisitorProfileGetResponseConsentUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u VisitorProfileGetResponseConsentUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u VisitorProfileGetResponseConsentUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u VisitorProfileGetResponseConsentUnion) RawJSON() string { return u.JSON.raw }

func (r *VisitorProfileGetResponseConsentUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// VisitorProfileGetResponseCustomPropertyUnion contains all possible properties
// and values from [string], [float64], [bool], [[]any], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfVisitorProfileGetResponseCustomPropertyMapItem]
type VisitorProfileGetResponseCustomPropertyUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfVisitorProfileGetResponseCustomPropertyMapItem any `json:",inline"`
	JSON                                             struct {
		OfString                                         respjson.Field
		OfFloat                                          respjson.Field
		OfBool                                           respjson.Field
		OfAnyArray                                       respjson.Field
		OfVisitorProfileGetResponseCustomPropertyMapItem respjson.Field
		raw                                              string
	} `json:"-"`
}

func (u VisitorProfileGetResponseCustomPropertyUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u VisitorProfileGetResponseCustomPropertyUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u VisitorProfileGetResponseCustomPropertyUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u VisitorProfileGetResponseCustomPropertyUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u VisitorProfileGetResponseCustomPropertyUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u VisitorProfileGetResponseCustomPropertyUnion) RawJSON() string { return u.JSON.raw }

func (r *VisitorProfileGetResponseCustomPropertyUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type VisitorProfileGetResponseMember struct {
	// First activity recorded for this visitor ID.
	FirstSeenAt time.Time `json:"firstSeenAt" api:"required" format:"date-time"`
	// Most recent activity recorded for this visitor ID.
	LastSeenAt time.Time `json:"lastSeenAt" api:"required" format:"date-time"`
	// A visitor ID merged into this profile.
	VisitorID string `json:"visitorId" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		FirstSeenAt respjson.Field
		LastSeenAt  respjson.Field
		VisitorID   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VisitorProfileGetResponseMember) RawJSON() string { return r.JSON.raw }
func (r *VisitorProfileGetResponseMember) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identify traits on the merged profile; each takes the value from the most
// recently seen visitor that has one.
type VisitorProfileGetResponseTraits struct {
	// Current city.
	City string `json:"city" api:"required"`
	// Current company name.
	CompanyName string `json:"companyName" api:"required"`
	// Current country.
	Country string `json:"country" api:"required"`
	// Current date of birth, as sent.
	DateOfBirth string `json:"dateOfBirth" api:"required"`
	// Current email.
	Email string `json:"email" api:"required"`
	// Current first name.
	FirstName string `json:"firstName" api:"required"`
	// Current gender.
	Gender string `json:"gender" api:"required"`
	// Current job title.
	JobTitle string `json:"jobTitle" api:"required"`
	// Current last name.
	LastName string `json:"lastName" api:"required"`
	// Current phone number.
	PhoneNumber string `json:"phoneNumber" api:"required"`
	// Current state or region.
	State string `json:"state" api:"required"`
	// Current postal code.
	Zip string `json:"zip" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		City        respjson.Field
		CompanyName respjson.Field
		Country     respjson.Field
		DateOfBirth respjson.Field
		Email       respjson.Field
		FirstName   respjson.Field
		Gender      respjson.Field
		JobTitle    respjson.Field
		LastName    respjson.Field
		PhoneNumber respjson.Field
		State       respjson.Field
		Zip         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VisitorProfileGetResponseTraits) RawJSON() string { return r.JSON.raw }
func (r *VisitorProfileGetResponseTraits) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
