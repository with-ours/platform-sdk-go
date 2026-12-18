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

// DestinationService contains methods and other services that help with
// interacting with the ours-privacy-platform API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewDestinationService] method instead.
type DestinationService struct {
	Options []option.RequestOption
}

// NewDestinationService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewDestinationService(opts ...option.RequestOption) (r DestinationService) {
	r = DestinationService{}
	r.Options = opts
	return
}

// List all destinations. Requires API-key scope or current OAuth user permission:
// destination:list
func (r *DestinationService) List(ctx context.Context, query DestinationListParams, opts ...option.RequestOption) (res *pagination.Cursor[DestinationListResponse], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "rest/v1/destinations"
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

// List all destinations. Requires API-key scope or current OAuth user permission:
// destination:list
func (r *DestinationService) ListAutoPaging(ctx context.Context, query DestinationListParams, opts ...option.RequestOption) *pagination.CursorAutoPager[DestinationListResponse] {
	return pagination.NewCursorAutoPager(r.List(ctx, query, opts...))
}

// Create a new destination. Requires API-key scope or current OAuth user
// permission: destination:create
func (r *DestinationService) New(ctx context.Context, body DestinationNewParams, opts ...option.RequestOption) (res *DestinationNewResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "rest/v1/destinations"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Find a single destination by ID. Requires API-key scope or current OAuth user
// permission: destination:find
func (r *DestinationService) Get(ctx context.Context, id string, opts ...option.RequestOption) (res *DestinationGetResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/destinations/%s", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Partially update a destination. Only the fields you send are changed; omitted
// fields are unchanged. The `settings` object is patch-only: omitted keys keep
// their current value, and send `null` to clear a specific setting. Requires
// API-key scope or current OAuth user permission: destination:update
func (r *DestinationService) Update(ctx context.Context, id string, body DestinationUpdateParams, opts ...option.RequestOption) (res *DestinationUpdateResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/destinations/%s", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, body, &res, opts...)
	return res, err
}

// Delete a destination. Requires API-key scope or current OAuth user permission:
// destination:delete
func (r *DestinationService) Delete(ctx context.Context, id string, opts ...option.RequestOption) (res *bool, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/destinations/%s", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &res, opts...)
	return res, err
}

// Clone a destination, optionally into another type. Same-type clones copy
// mappings, allowed events, and settings by default. Cross-type clones copy
// allowed events and supported renames, create the target default mapping, and
// omit source mappings, settings, and credentials. The clone starts Disabled and
// needs type-specific setup. Requires permission to find the source, create a
// destination, and create or update allowed events. Requires API-key scope or
// current OAuth user permission: destination:create, destination:find,
// allowedEvent:create, allowedEvent:update
func (r *DestinationService) Clone(ctx context.Context, id string, body DestinationCloneParams, opts ...option.RequestOption) (res *DestinationCloneResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/destinations/%s/clone", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Lists every destination type the platform supports, with its human-readable
// label, capability flags (oauth, listsAccounts, supportsRenamedEvents), and the
// settings descriptor used to configure a destination of that type.
// Account-agnostic — the response is the same for every API key. Filter
// client-side to find a specific type (e.g. `Klaviyo`, `Facebook`). Requires
// API-key scope or current OAuth user permission: destination:list
func (r *DestinationService) Types(ctx context.Context, opts ...option.RequestOption) (res *DestinationTypesResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "rest/v1/destinations/types"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Snapshot of dispatch health for this destination over the trailing 24 hours:
// counts of succeeded, failed, and intentionally stopped/blocked dispatches, plus
// a derived `status`. Requires API-key scope or current OAuth user permission:
// destination:find
func (r *DestinationService) Health(ctx context.Context, id string, opts ...option.RequestOption) (res *DestinationHealthResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("rest/v1/destinations/%s/health", url.PathEscape(id))
	err = requestconfig.CheckPathSegments(path)
	if err != nil {
		return nil, err
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

type DestinationListResponse struct {
	ID        string `json:"id" api:"required"`
	CreatedAt string `json:"createdAt" api:"required"`
	// Any of "Disabled", "Enabled".
	Status DestinationListResponseStatus `json:"status" api:"required"`
	// Destination type. Read responses may include warehouse, cloud-storage, and
	// audience-sync types that are not creatable through POST /rest/v1/destinations.
	//
	// Any of "AWSEventBridge", "AWSKinesis", "AWSLambda", "AWSS3", "AWSSNS",
	// "ActiveCampaignApi", "AdRollCAPI", "Admitad", "AdobeAnalytics", "Affiliatly",
	// "AmazonDSP", "Amplitude", "AppLovin", "ArtsAI", "Attentive", "Audiohook",
	// "AzureBlob", "BasisPostback", "BeeswaxPostback", "BingAds", "BingAdsWeb",
	// "BingRest", "Braze", "BrazeAudience", "ConvertABTestingEvent", "Customerio",
	// "DatabricksWarehouse", "DomoWarehouse", "Everflow", "Facebook",
	// "FacebookAudience", "FloodlightSGTM", "FullContact", "Fullstory", "G4Analytics",
	// "GA4MeasurementProtocol", "GA4ServerProxy", "Google", "GoogleAds360",
	// "GoogleAdsServerContainer", "GoogleAudience", "GoogleBigQuery",
	// "GoogleBigQueryWarehouse", "GoogleDataManagerEventIngest", "GooglePubSub",
	// "GoogleStorage", "GravityCAPI", "GrowthChannel", "HTTPCustomRequest",
	// "HTTPDestination", "Hubspot", "IHeartMediaMagellan", "Impact", "Iterable",
	// "Katalys", "Klaviyo", "LeadSquared", "LinkedInAdsCAPI", "LiveIntent",
	// "LiveRampWarehouse", "MNTN", "MNTNAudience", "Mailchimp", "MailchimpAudience",
	// "MicrosoftAdsAudience", "MicrosoftCAPI", "Mixpanel", "NextdoorAds", "OpenAIAds",
	// "OursSyntheticData", "Outbrain", "Partnerize", "Pinterest", "Plausible",
	// "Podscribe", "PostHog", "QuantcastCAPI", "QuoraAds", "Reddit", "RedditCapiV3",
	// "Renshu", "Rokt", "RokuCAPI", "SnapchatAdsCapi", "Spotify", "StackAdaptAPI",
	// "Taboola", "Tatari", "TatariCAPI", "TheTradeDesk", "TikTok", "Trybe",
	// "UniversalAds", "VWO", "Viant", "ViantCAPI", "Vibe", "VibeAudience", "Woopra",
	// "Workflow", "XAds", "XAdsV2", "YelpCAPI", "Zendesk", "ZohoCRM", "ZoomInfo".
	Type DestinationListResponseType `json:"type" api:"required"`
	// Organization folder this destination is filed in, or `null` when unassigned.
	// Filter the list by it with `folder`.
	FolderID           string   `json:"folderId" api:"nullable"`
	HashingSalt        string   `json:"hashingSalt" api:"nullable"`
	LimitedToSourceIDs []string `json:"limitedToSourceIds" api:"nullable"`
	Name               string   `json:"name" api:"nullable"`
	// Derived, read-only credential state.
	ResolvedValues DestinationListResponseResolvedValues          `json:"resolvedValues" api:"nullable"`
	Settings       map[string]DestinationListResponseSettingUnion `json:"settings" api:"nullable"`
	UpdatedAt      string                                         `json:"updatedAt" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                 respjson.Field
		CreatedAt          respjson.Field
		Status             respjson.Field
		Type               respjson.Field
		FolderID           respjson.Field
		HashingSalt        respjson.Field
		LimitedToSourceIDs respjson.Field
		Name               respjson.Field
		ResolvedValues     respjson.Field
		Settings           respjson.Field
		UpdatedAt          respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r DestinationListResponse) RawJSON() string { return r.JSON.raw }
func (r *DestinationListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DestinationListResponseStatus string

const (
	DestinationListResponseStatusDisabled DestinationListResponseStatus = "Disabled"
	DestinationListResponseStatusEnabled  DestinationListResponseStatus = "Enabled"
)

// Destination type. Read responses may include warehouse, cloud-storage, and
// audience-sync types that are not creatable through POST /rest/v1/destinations.
type DestinationListResponseType string

const (
	DestinationListResponseTypeAwsEventBridge               DestinationListResponseType = "AWSEventBridge"
	DestinationListResponseTypeAwsKinesis                   DestinationListResponseType = "AWSKinesis"
	DestinationListResponseTypeAwsLambda                    DestinationListResponseType = "AWSLambda"
	DestinationListResponseTypeAwss3                        DestinationListResponseType = "AWSS3"
	DestinationListResponseTypeAwssns                       DestinationListResponseType = "AWSSNS"
	DestinationListResponseTypeActiveCampaignAPI            DestinationListResponseType = "ActiveCampaignApi"
	DestinationListResponseTypeAdRollCapi                   DestinationListResponseType = "AdRollCAPI"
	DestinationListResponseTypeAdmitad                      DestinationListResponseType = "Admitad"
	DestinationListResponseTypeAdobeAnalytics               DestinationListResponseType = "AdobeAnalytics"
	DestinationListResponseTypeAffiliatly                   DestinationListResponseType = "Affiliatly"
	DestinationListResponseTypeAmazonDsp                    DestinationListResponseType = "AmazonDSP"
	DestinationListResponseTypeAmplitude                    DestinationListResponseType = "Amplitude"
	DestinationListResponseTypeAppLovin                     DestinationListResponseType = "AppLovin"
	DestinationListResponseTypeArtsAI                       DestinationListResponseType = "ArtsAI"
	DestinationListResponseTypeAttentive                    DestinationListResponseType = "Attentive"
	DestinationListResponseTypeAudiohook                    DestinationListResponseType = "Audiohook"
	DestinationListResponseTypeAzureBlob                    DestinationListResponseType = "AzureBlob"
	DestinationListResponseTypeBasisPostback                DestinationListResponseType = "BasisPostback"
	DestinationListResponseTypeBeeswaxPostback              DestinationListResponseType = "BeeswaxPostback"
	DestinationListResponseTypeBingAds                      DestinationListResponseType = "BingAds"
	DestinationListResponseTypeBingAdsWeb                   DestinationListResponseType = "BingAdsWeb"
	DestinationListResponseTypeBingRest                     DestinationListResponseType = "BingRest"
	DestinationListResponseTypeBraze                        DestinationListResponseType = "Braze"
	DestinationListResponseTypeBrazeAudience                DestinationListResponseType = "BrazeAudience"
	DestinationListResponseTypeConvertAbTestingEvent        DestinationListResponseType = "ConvertABTestingEvent"
	DestinationListResponseTypeCustomerio                   DestinationListResponseType = "Customerio"
	DestinationListResponseTypeDatabricksWarehouse          DestinationListResponseType = "DatabricksWarehouse"
	DestinationListResponseTypeDomoWarehouse                DestinationListResponseType = "DomoWarehouse"
	DestinationListResponseTypeEverflow                     DestinationListResponseType = "Everflow"
	DestinationListResponseTypeFacebook                     DestinationListResponseType = "Facebook"
	DestinationListResponseTypeFacebookAudience             DestinationListResponseType = "FacebookAudience"
	DestinationListResponseTypeFloodlightSgtm               DestinationListResponseType = "FloodlightSGTM"
	DestinationListResponseTypeFullContact                  DestinationListResponseType = "FullContact"
	DestinationListResponseTypeFullstory                    DestinationListResponseType = "Fullstory"
	DestinationListResponseTypeG4Analytics                  DestinationListResponseType = "G4Analytics"
	DestinationListResponseTypeGa4MeasurementProtocol       DestinationListResponseType = "GA4MeasurementProtocol"
	DestinationListResponseTypeGa4ServerProxy               DestinationListResponseType = "GA4ServerProxy"
	DestinationListResponseTypeGoogle                       DestinationListResponseType = "Google"
	DestinationListResponseTypeGoogleAds360                 DestinationListResponseType = "GoogleAds360"
	DestinationListResponseTypeGoogleAdsServerContainer     DestinationListResponseType = "GoogleAdsServerContainer"
	DestinationListResponseTypeGoogleAudience               DestinationListResponseType = "GoogleAudience"
	DestinationListResponseTypeGoogleBigQuery               DestinationListResponseType = "GoogleBigQuery"
	DestinationListResponseTypeGoogleBigQueryWarehouse      DestinationListResponseType = "GoogleBigQueryWarehouse"
	DestinationListResponseTypeGoogleDataManagerEventIngest DestinationListResponseType = "GoogleDataManagerEventIngest"
	DestinationListResponseTypeGooglePubSub                 DestinationListResponseType = "GooglePubSub"
	DestinationListResponseTypeGoogleStorage                DestinationListResponseType = "GoogleStorage"
	DestinationListResponseTypeGravityCapi                  DestinationListResponseType = "GravityCAPI"
	DestinationListResponseTypeGrowthChannel                DestinationListResponseType = "GrowthChannel"
	DestinationListResponseTypeHTTPCustomRequest            DestinationListResponseType = "HTTPCustomRequest"
	DestinationListResponseTypeHTTPDestination              DestinationListResponseType = "HTTPDestination"
	DestinationListResponseTypeHubspot                      DestinationListResponseType = "Hubspot"
	DestinationListResponseTypeIHeartMediaMagellan          DestinationListResponseType = "IHeartMediaMagellan"
	DestinationListResponseTypeImpact                       DestinationListResponseType = "Impact"
	DestinationListResponseTypeIterable                     DestinationListResponseType = "Iterable"
	DestinationListResponseTypeKatalys                      DestinationListResponseType = "Katalys"
	DestinationListResponseTypeKlaviyo                      DestinationListResponseType = "Klaviyo"
	DestinationListResponseTypeLeadSquared                  DestinationListResponseType = "LeadSquared"
	DestinationListResponseTypeLinkedInAdsCapi              DestinationListResponseType = "LinkedInAdsCAPI"
	DestinationListResponseTypeLiveIntent                   DestinationListResponseType = "LiveIntent"
	DestinationListResponseTypeLiveRampWarehouse            DestinationListResponseType = "LiveRampWarehouse"
	DestinationListResponseTypeMntn                         DestinationListResponseType = "MNTN"
	DestinationListResponseTypeMntnAudience                 DestinationListResponseType = "MNTNAudience"
	DestinationListResponseTypeMailchimp                    DestinationListResponseType = "Mailchimp"
	DestinationListResponseTypeMailchimpAudience            DestinationListResponseType = "MailchimpAudience"
	DestinationListResponseTypeMicrosoftAdsAudience         DestinationListResponseType = "MicrosoftAdsAudience"
	DestinationListResponseTypeMicrosoftCapi                DestinationListResponseType = "MicrosoftCAPI"
	DestinationListResponseTypeMixpanel                     DestinationListResponseType = "Mixpanel"
	DestinationListResponseTypeNextdoorAds                  DestinationListResponseType = "NextdoorAds"
	DestinationListResponseTypeOpenAIAds                    DestinationListResponseType = "OpenAIAds"
	DestinationListResponseTypeOursSyntheticData            DestinationListResponseType = "OursSyntheticData"
	DestinationListResponseTypeOutbrain                     DestinationListResponseType = "Outbrain"
	DestinationListResponseTypePartnerize                   DestinationListResponseType = "Partnerize"
	DestinationListResponseTypePinterest                    DestinationListResponseType = "Pinterest"
	DestinationListResponseTypePlausible                    DestinationListResponseType = "Plausible"
	DestinationListResponseTypePodscribe                    DestinationListResponseType = "Podscribe"
	DestinationListResponseTypePostHog                      DestinationListResponseType = "PostHog"
	DestinationListResponseTypeQuantcastCapi                DestinationListResponseType = "QuantcastCAPI"
	DestinationListResponseTypeQuoraAds                     DestinationListResponseType = "QuoraAds"
	DestinationListResponseTypeReddit                       DestinationListResponseType = "Reddit"
	DestinationListResponseTypeRedditCapiV3                 DestinationListResponseType = "RedditCapiV3"
	DestinationListResponseTypeRenshu                       DestinationListResponseType = "Renshu"
	DestinationListResponseTypeRokt                         DestinationListResponseType = "Rokt"
	DestinationListResponseTypeRokuCapi                     DestinationListResponseType = "RokuCAPI"
	DestinationListResponseTypeSnapchatAdsCapi              DestinationListResponseType = "SnapchatAdsCapi"
	DestinationListResponseTypeSpotify                      DestinationListResponseType = "Spotify"
	DestinationListResponseTypeStackAdaptAPI                DestinationListResponseType = "StackAdaptAPI"
	DestinationListResponseTypeTaboola                      DestinationListResponseType = "Taboola"
	DestinationListResponseTypeTatari                       DestinationListResponseType = "Tatari"
	DestinationListResponseTypeTatariCapi                   DestinationListResponseType = "TatariCAPI"
	DestinationListResponseTypeTheTradeDesk                 DestinationListResponseType = "TheTradeDesk"
	DestinationListResponseTypeTikTok                       DestinationListResponseType = "TikTok"
	DestinationListResponseTypeTrybe                        DestinationListResponseType = "Trybe"
	DestinationListResponseTypeUniversalAds                 DestinationListResponseType = "UniversalAds"
	DestinationListResponseTypeVwo                          DestinationListResponseType = "VWO"
	DestinationListResponseTypeViant                        DestinationListResponseType = "Viant"
	DestinationListResponseTypeViantCapi                    DestinationListResponseType = "ViantCAPI"
	DestinationListResponseTypeVibe                         DestinationListResponseType = "Vibe"
	DestinationListResponseTypeVibeAudience                 DestinationListResponseType = "VibeAudience"
	DestinationListResponseTypeWoopra                       DestinationListResponseType = "Woopra"
	DestinationListResponseTypeWorkflow                     DestinationListResponseType = "Workflow"
	DestinationListResponseTypeXAds                         DestinationListResponseType = "XAds"
	DestinationListResponseTypeXAdsV2                       DestinationListResponseType = "XAdsV2"
	DestinationListResponseTypeYelpCapi                     DestinationListResponseType = "YelpCAPI"
	DestinationListResponseTypeZendesk                      DestinationListResponseType = "Zendesk"
	DestinationListResponseTypeZohoCRM                      DestinationListResponseType = "ZohoCRM"
	DestinationListResponseTypeZoomInfo                     DestinationListResponseType = "ZoomInfo"
)

// Derived, read-only credential state.
type DestinationListResponseResolvedValues struct {
	// Keys of the secrets that hold a stored value. A nested source secret uses its
	// full path, such as `settings.clientSecret`. Secret values are masked in
	// responses. On PATCH, send the mask back unchanged to keep a secret, a new value
	// to replace it, or `null` to clear it.
	ConfiguredSecretKeys []string `json:"configuredSecretKeys" api:"required"`
	// Last-four previews for configured secrets with at least 12 printable ASCII
	// characters. An encrypted secret saved before hints were recorded has none, nor
	// does a value with whitespace; use `configuredSecretKeys` for state.
	SecretHints []DestinationListResponseResolvedValuesSecretHint `json:"secretHints" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ConfiguredSecretKeys respjson.Field
		SecretHints          respjson.Field
		ExtraFields          map[string]respjson.Field
		raw                  string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r DestinationListResponseResolvedValues) RawJSON() string { return r.JSON.raw }
func (r *DestinationListResponseResolvedValues) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DestinationListResponseResolvedValuesSecretHint struct {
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
func (r DestinationListResponseResolvedValuesSecretHint) RawJSON() string { return r.JSON.raw }
func (r *DestinationListResponseResolvedValuesSecretHint) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// DestinationListResponseSettingUnion contains all possible properties and values
// from [string], [float64], [bool], [[]any], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfDestinationListResponseSettingMapItem]
type DestinationListResponseSettingUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfDestinationListResponseSettingMapItem any `json:",inline"`
	JSON                                    struct {
		OfString                                respjson.Field
		OfFloat                                 respjson.Field
		OfBool                                  respjson.Field
		OfAnyArray                              respjson.Field
		OfDestinationListResponseSettingMapItem respjson.Field
		raw                                     string
	} `json:"-"`
}

func (u DestinationListResponseSettingUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u DestinationListResponseSettingUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u DestinationListResponseSettingUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u DestinationListResponseSettingUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u DestinationListResponseSettingUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u DestinationListResponseSettingUnion) RawJSON() string { return u.JSON.raw }

func (r *DestinationListResponseSettingUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DestinationNewResponse struct {
	ID        string `json:"id" api:"required"`
	CreatedAt string `json:"createdAt" api:"required"`
	// Any of "Disabled", "Enabled".
	Status DestinationNewResponseStatus `json:"status" api:"required"`
	// Destination type. Read responses may include warehouse, cloud-storage, and
	// audience-sync types that are not creatable through POST /rest/v1/destinations.
	//
	// Any of "AWSEventBridge", "AWSKinesis", "AWSLambda", "AWSS3", "AWSSNS",
	// "ActiveCampaignApi", "AdRollCAPI", "Admitad", "AdobeAnalytics", "Affiliatly",
	// "AmazonDSP", "Amplitude", "AppLovin", "ArtsAI", "Attentive", "Audiohook",
	// "AzureBlob", "BasisPostback", "BeeswaxPostback", "BingAds", "BingAdsWeb",
	// "BingRest", "Braze", "BrazeAudience", "ConvertABTestingEvent", "Customerio",
	// "DatabricksWarehouse", "DomoWarehouse", "Everflow", "Facebook",
	// "FacebookAudience", "FloodlightSGTM", "FullContact", "Fullstory", "G4Analytics",
	// "GA4MeasurementProtocol", "GA4ServerProxy", "Google", "GoogleAds360",
	// "GoogleAdsServerContainer", "GoogleAudience", "GoogleBigQuery",
	// "GoogleBigQueryWarehouse", "GoogleDataManagerEventIngest", "GooglePubSub",
	// "GoogleStorage", "GravityCAPI", "GrowthChannel", "HTTPCustomRequest",
	// "HTTPDestination", "Hubspot", "IHeartMediaMagellan", "Impact", "Iterable",
	// "Katalys", "Klaviyo", "LeadSquared", "LinkedInAdsCAPI", "LiveIntent",
	// "LiveRampWarehouse", "MNTN", "MNTNAudience", "Mailchimp", "MailchimpAudience",
	// "MicrosoftAdsAudience", "MicrosoftCAPI", "Mixpanel", "NextdoorAds", "OpenAIAds",
	// "OursSyntheticData", "Outbrain", "Partnerize", "Pinterest", "Plausible",
	// "Podscribe", "PostHog", "QuantcastCAPI", "QuoraAds", "Reddit", "RedditCapiV3",
	// "Renshu", "Rokt", "RokuCAPI", "SnapchatAdsCapi", "Spotify", "StackAdaptAPI",
	// "Taboola", "Tatari", "TatariCAPI", "TheTradeDesk", "TikTok", "Trybe",
	// "UniversalAds", "VWO", "Viant", "ViantCAPI", "Vibe", "VibeAudience", "Woopra",
	// "Workflow", "XAds", "XAdsV2", "YelpCAPI", "Zendesk", "ZohoCRM", "ZoomInfo".
	Type DestinationNewResponseType `json:"type" api:"required"`
	// Organization folder this destination is filed in, or `null` when unassigned.
	// Filter the list by it with `folder`.
	FolderID           string   `json:"folderId" api:"nullable"`
	HashingSalt        string   `json:"hashingSalt" api:"nullable"`
	LimitedToSourceIDs []string `json:"limitedToSourceIds" api:"nullable"`
	Name               string   `json:"name" api:"nullable"`
	// Derived, read-only credential state.
	ResolvedValues DestinationNewResponseResolvedValues          `json:"resolvedValues" api:"nullable"`
	Settings       map[string]DestinationNewResponseSettingUnion `json:"settings" api:"nullable"`
	UpdatedAt      string                                        `json:"updatedAt" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                 respjson.Field
		CreatedAt          respjson.Field
		Status             respjson.Field
		Type               respjson.Field
		FolderID           respjson.Field
		HashingSalt        respjson.Field
		LimitedToSourceIDs respjson.Field
		Name               respjson.Field
		ResolvedValues     respjson.Field
		Settings           respjson.Field
		UpdatedAt          respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r DestinationNewResponse) RawJSON() string { return r.JSON.raw }
func (r *DestinationNewResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DestinationNewResponseStatus string

const (
	DestinationNewResponseStatusDisabled DestinationNewResponseStatus = "Disabled"
	DestinationNewResponseStatusEnabled  DestinationNewResponseStatus = "Enabled"
)

// Destination type. Read responses may include warehouse, cloud-storage, and
// audience-sync types that are not creatable through POST /rest/v1/destinations.
type DestinationNewResponseType string

const (
	DestinationNewResponseTypeAwsEventBridge               DestinationNewResponseType = "AWSEventBridge"
	DestinationNewResponseTypeAwsKinesis                   DestinationNewResponseType = "AWSKinesis"
	DestinationNewResponseTypeAwsLambda                    DestinationNewResponseType = "AWSLambda"
	DestinationNewResponseTypeAwss3                        DestinationNewResponseType = "AWSS3"
	DestinationNewResponseTypeAwssns                       DestinationNewResponseType = "AWSSNS"
	DestinationNewResponseTypeActiveCampaignAPI            DestinationNewResponseType = "ActiveCampaignApi"
	DestinationNewResponseTypeAdRollCapi                   DestinationNewResponseType = "AdRollCAPI"
	DestinationNewResponseTypeAdmitad                      DestinationNewResponseType = "Admitad"
	DestinationNewResponseTypeAdobeAnalytics               DestinationNewResponseType = "AdobeAnalytics"
	DestinationNewResponseTypeAffiliatly                   DestinationNewResponseType = "Affiliatly"
	DestinationNewResponseTypeAmazonDsp                    DestinationNewResponseType = "AmazonDSP"
	DestinationNewResponseTypeAmplitude                    DestinationNewResponseType = "Amplitude"
	DestinationNewResponseTypeAppLovin                     DestinationNewResponseType = "AppLovin"
	DestinationNewResponseTypeArtsAI                       DestinationNewResponseType = "ArtsAI"
	DestinationNewResponseTypeAttentive                    DestinationNewResponseType = "Attentive"
	DestinationNewResponseTypeAudiohook                    DestinationNewResponseType = "Audiohook"
	DestinationNewResponseTypeAzureBlob                    DestinationNewResponseType = "AzureBlob"
	DestinationNewResponseTypeBasisPostback                DestinationNewResponseType = "BasisPostback"
	DestinationNewResponseTypeBeeswaxPostback              DestinationNewResponseType = "BeeswaxPostback"
	DestinationNewResponseTypeBingAds                      DestinationNewResponseType = "BingAds"
	DestinationNewResponseTypeBingAdsWeb                   DestinationNewResponseType = "BingAdsWeb"
	DestinationNewResponseTypeBingRest                     DestinationNewResponseType = "BingRest"
	DestinationNewResponseTypeBraze                        DestinationNewResponseType = "Braze"
	DestinationNewResponseTypeBrazeAudience                DestinationNewResponseType = "BrazeAudience"
	DestinationNewResponseTypeConvertAbTestingEvent        DestinationNewResponseType = "ConvertABTestingEvent"
	DestinationNewResponseTypeCustomerio                   DestinationNewResponseType = "Customerio"
	DestinationNewResponseTypeDatabricksWarehouse          DestinationNewResponseType = "DatabricksWarehouse"
	DestinationNewResponseTypeDomoWarehouse                DestinationNewResponseType = "DomoWarehouse"
	DestinationNewResponseTypeEverflow                     DestinationNewResponseType = "Everflow"
	DestinationNewResponseTypeFacebook                     DestinationNewResponseType = "Facebook"
	DestinationNewResponseTypeFacebookAudience             DestinationNewResponseType = "FacebookAudience"
	DestinationNewResponseTypeFloodlightSgtm               DestinationNewResponseType = "FloodlightSGTM"
	DestinationNewResponseTypeFullContact                  DestinationNewResponseType = "FullContact"
	DestinationNewResponseTypeFullstory                    DestinationNewResponseType = "Fullstory"
	DestinationNewResponseTypeG4Analytics                  DestinationNewResponseType = "G4Analytics"
	DestinationNewResponseTypeGa4MeasurementProtocol       DestinationNewResponseType = "GA4MeasurementProtocol"
	DestinationNewResponseTypeGa4ServerProxy               DestinationNewResponseType = "GA4ServerProxy"
	DestinationNewResponseTypeGoogle                       DestinationNewResponseType = "Google"
	DestinationNewResponseTypeGoogleAds360                 DestinationNewResponseType = "GoogleAds360"
	DestinationNewResponseTypeGoogleAdsServerContainer     DestinationNewResponseType = "GoogleAdsServerContainer"
	DestinationNewResponseTypeGoogleAudience               DestinationNewResponseType = "GoogleAudience"
	DestinationNewResponseTypeGoogleBigQuery               DestinationNewResponseType = "GoogleBigQuery"
	DestinationNewResponseTypeGoogleBigQueryWarehouse      DestinationNewResponseType = "GoogleBigQueryWarehouse"
	DestinationNewResponseTypeGoogleDataManagerEventIngest DestinationNewResponseType = "GoogleDataManagerEventIngest"
	DestinationNewResponseTypeGooglePubSub                 DestinationNewResponseType = "GooglePubSub"
	DestinationNewResponseTypeGoogleStorage                DestinationNewResponseType = "GoogleStorage"
	DestinationNewResponseTypeGravityCapi                  DestinationNewResponseType = "GravityCAPI"
	DestinationNewResponseTypeGrowthChannel                DestinationNewResponseType = "GrowthChannel"
	DestinationNewResponseTypeHTTPCustomRequest            DestinationNewResponseType = "HTTPCustomRequest"
	DestinationNewResponseTypeHTTPDestination              DestinationNewResponseType = "HTTPDestination"
	DestinationNewResponseTypeHubspot                      DestinationNewResponseType = "Hubspot"
	DestinationNewResponseTypeIHeartMediaMagellan          DestinationNewResponseType = "IHeartMediaMagellan"
	DestinationNewResponseTypeImpact                       DestinationNewResponseType = "Impact"
	DestinationNewResponseTypeIterable                     DestinationNewResponseType = "Iterable"
	DestinationNewResponseTypeKatalys                      DestinationNewResponseType = "Katalys"
	DestinationNewResponseTypeKlaviyo                      DestinationNewResponseType = "Klaviyo"
	DestinationNewResponseTypeLeadSquared                  DestinationNewResponseType = "LeadSquared"
	DestinationNewResponseTypeLinkedInAdsCapi              DestinationNewResponseType = "LinkedInAdsCAPI"
	DestinationNewResponseTypeLiveIntent                   DestinationNewResponseType = "LiveIntent"
	DestinationNewResponseTypeLiveRampWarehouse            DestinationNewResponseType = "LiveRampWarehouse"
	DestinationNewResponseTypeMntn                         DestinationNewResponseType = "MNTN"
	DestinationNewResponseTypeMntnAudience                 DestinationNewResponseType = "MNTNAudience"
	DestinationNewResponseTypeMailchimp                    DestinationNewResponseType = "Mailchimp"
	DestinationNewResponseTypeMailchimpAudience            DestinationNewResponseType = "MailchimpAudience"
	DestinationNewResponseTypeMicrosoftAdsAudience         DestinationNewResponseType = "MicrosoftAdsAudience"
	DestinationNewResponseTypeMicrosoftCapi                DestinationNewResponseType = "MicrosoftCAPI"
	DestinationNewResponseTypeMixpanel                     DestinationNewResponseType = "Mixpanel"
	DestinationNewResponseTypeNextdoorAds                  DestinationNewResponseType = "NextdoorAds"
	DestinationNewResponseTypeOpenAIAds                    DestinationNewResponseType = "OpenAIAds"
	DestinationNewResponseTypeOursSyntheticData            DestinationNewResponseType = "OursSyntheticData"
	DestinationNewResponseTypeOutbrain                     DestinationNewResponseType = "Outbrain"
	DestinationNewResponseTypePartnerize                   DestinationNewResponseType = "Partnerize"
	DestinationNewResponseTypePinterest                    DestinationNewResponseType = "Pinterest"
	DestinationNewResponseTypePlausible                    DestinationNewResponseType = "Plausible"
	DestinationNewResponseTypePodscribe                    DestinationNewResponseType = "Podscribe"
	DestinationNewResponseTypePostHog                      DestinationNewResponseType = "PostHog"
	DestinationNewResponseTypeQuantcastCapi                DestinationNewResponseType = "QuantcastCAPI"
	DestinationNewResponseTypeQuoraAds                     DestinationNewResponseType = "QuoraAds"
	DestinationNewResponseTypeReddit                       DestinationNewResponseType = "Reddit"
	DestinationNewResponseTypeRedditCapiV3                 DestinationNewResponseType = "RedditCapiV3"
	DestinationNewResponseTypeRenshu                       DestinationNewResponseType = "Renshu"
	DestinationNewResponseTypeRokt                         DestinationNewResponseType = "Rokt"
	DestinationNewResponseTypeRokuCapi                     DestinationNewResponseType = "RokuCAPI"
	DestinationNewResponseTypeSnapchatAdsCapi              DestinationNewResponseType = "SnapchatAdsCapi"
	DestinationNewResponseTypeSpotify                      DestinationNewResponseType = "Spotify"
	DestinationNewResponseTypeStackAdaptAPI                DestinationNewResponseType = "StackAdaptAPI"
	DestinationNewResponseTypeTaboola                      DestinationNewResponseType = "Taboola"
	DestinationNewResponseTypeTatari                       DestinationNewResponseType = "Tatari"
	DestinationNewResponseTypeTatariCapi                   DestinationNewResponseType = "TatariCAPI"
	DestinationNewResponseTypeTheTradeDesk                 DestinationNewResponseType = "TheTradeDesk"
	DestinationNewResponseTypeTikTok                       DestinationNewResponseType = "TikTok"
	DestinationNewResponseTypeTrybe                        DestinationNewResponseType = "Trybe"
	DestinationNewResponseTypeUniversalAds                 DestinationNewResponseType = "UniversalAds"
	DestinationNewResponseTypeVwo                          DestinationNewResponseType = "VWO"
	DestinationNewResponseTypeViant                        DestinationNewResponseType = "Viant"
	DestinationNewResponseTypeViantCapi                    DestinationNewResponseType = "ViantCAPI"
	DestinationNewResponseTypeVibe                         DestinationNewResponseType = "Vibe"
	DestinationNewResponseTypeVibeAudience                 DestinationNewResponseType = "VibeAudience"
	DestinationNewResponseTypeWoopra                       DestinationNewResponseType = "Woopra"
	DestinationNewResponseTypeWorkflow                     DestinationNewResponseType = "Workflow"
	DestinationNewResponseTypeXAds                         DestinationNewResponseType = "XAds"
	DestinationNewResponseTypeXAdsV2                       DestinationNewResponseType = "XAdsV2"
	DestinationNewResponseTypeYelpCapi                     DestinationNewResponseType = "YelpCAPI"
	DestinationNewResponseTypeZendesk                      DestinationNewResponseType = "Zendesk"
	DestinationNewResponseTypeZohoCRM                      DestinationNewResponseType = "ZohoCRM"
	DestinationNewResponseTypeZoomInfo                     DestinationNewResponseType = "ZoomInfo"
)

// Derived, read-only credential state.
type DestinationNewResponseResolvedValues struct {
	// Keys of the secrets that hold a stored value. A nested source secret uses its
	// full path, such as `settings.clientSecret`. Secret values are masked in
	// responses. On PATCH, send the mask back unchanged to keep a secret, a new value
	// to replace it, or `null` to clear it.
	ConfiguredSecretKeys []string `json:"configuredSecretKeys" api:"required"`
	// Last-four previews for configured secrets with at least 12 printable ASCII
	// characters. An encrypted secret saved before hints were recorded has none, nor
	// does a value with whitespace; use `configuredSecretKeys` for state.
	SecretHints []DestinationNewResponseResolvedValuesSecretHint `json:"secretHints" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ConfiguredSecretKeys respjson.Field
		SecretHints          respjson.Field
		ExtraFields          map[string]respjson.Field
		raw                  string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r DestinationNewResponseResolvedValues) RawJSON() string { return r.JSON.raw }
func (r *DestinationNewResponseResolvedValues) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DestinationNewResponseResolvedValuesSecretHint struct {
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
func (r DestinationNewResponseResolvedValuesSecretHint) RawJSON() string { return r.JSON.raw }
func (r *DestinationNewResponseResolvedValuesSecretHint) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// DestinationNewResponseSettingUnion contains all possible properties and values
// from [string], [float64], [bool], [[]any], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfDestinationNewResponseSettingMapItem]
type DestinationNewResponseSettingUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfDestinationNewResponseSettingMapItem any `json:",inline"`
	JSON                                   struct {
		OfString                               respjson.Field
		OfFloat                                respjson.Field
		OfBool                                 respjson.Field
		OfAnyArray                             respjson.Field
		OfDestinationNewResponseSettingMapItem respjson.Field
		raw                                    string
	} `json:"-"`
}

func (u DestinationNewResponseSettingUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u DestinationNewResponseSettingUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u DestinationNewResponseSettingUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u DestinationNewResponseSettingUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u DestinationNewResponseSettingUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u DestinationNewResponseSettingUnion) RawJSON() string { return u.JSON.raw }

func (r *DestinationNewResponseSettingUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DestinationGetResponse struct {
	ID        string `json:"id" api:"required"`
	CreatedAt string `json:"createdAt" api:"required"`
	// Any of "Disabled", "Enabled".
	Status DestinationGetResponseStatus `json:"status" api:"required"`
	// Destination type. Read responses may include warehouse, cloud-storage, and
	// audience-sync types that are not creatable through POST /rest/v1/destinations.
	//
	// Any of "AWSEventBridge", "AWSKinesis", "AWSLambda", "AWSS3", "AWSSNS",
	// "ActiveCampaignApi", "AdRollCAPI", "Admitad", "AdobeAnalytics", "Affiliatly",
	// "AmazonDSP", "Amplitude", "AppLovin", "ArtsAI", "Attentive", "Audiohook",
	// "AzureBlob", "BasisPostback", "BeeswaxPostback", "BingAds", "BingAdsWeb",
	// "BingRest", "Braze", "BrazeAudience", "ConvertABTestingEvent", "Customerio",
	// "DatabricksWarehouse", "DomoWarehouse", "Everflow", "Facebook",
	// "FacebookAudience", "FloodlightSGTM", "FullContact", "Fullstory", "G4Analytics",
	// "GA4MeasurementProtocol", "GA4ServerProxy", "Google", "GoogleAds360",
	// "GoogleAdsServerContainer", "GoogleAudience", "GoogleBigQuery",
	// "GoogleBigQueryWarehouse", "GoogleDataManagerEventIngest", "GooglePubSub",
	// "GoogleStorage", "GravityCAPI", "GrowthChannel", "HTTPCustomRequest",
	// "HTTPDestination", "Hubspot", "IHeartMediaMagellan", "Impact", "Iterable",
	// "Katalys", "Klaviyo", "LeadSquared", "LinkedInAdsCAPI", "LiveIntent",
	// "LiveRampWarehouse", "MNTN", "MNTNAudience", "Mailchimp", "MailchimpAudience",
	// "MicrosoftAdsAudience", "MicrosoftCAPI", "Mixpanel", "NextdoorAds", "OpenAIAds",
	// "OursSyntheticData", "Outbrain", "Partnerize", "Pinterest", "Plausible",
	// "Podscribe", "PostHog", "QuantcastCAPI", "QuoraAds", "Reddit", "RedditCapiV3",
	// "Renshu", "Rokt", "RokuCAPI", "SnapchatAdsCapi", "Spotify", "StackAdaptAPI",
	// "Taboola", "Tatari", "TatariCAPI", "TheTradeDesk", "TikTok", "Trybe",
	// "UniversalAds", "VWO", "Viant", "ViantCAPI", "Vibe", "VibeAudience", "Woopra",
	// "Workflow", "XAds", "XAdsV2", "YelpCAPI", "Zendesk", "ZohoCRM", "ZoomInfo".
	Type DestinationGetResponseType `json:"type" api:"required"`
	// Organization folder this destination is filed in, or `null` when unassigned.
	// Filter the list by it with `folder`.
	FolderID           string   `json:"folderId" api:"nullable"`
	HashingSalt        string   `json:"hashingSalt" api:"nullable"`
	LimitedToSourceIDs []string `json:"limitedToSourceIds" api:"nullable"`
	Name               string   `json:"name" api:"nullable"`
	// Derived, read-only credential state.
	ResolvedValues DestinationGetResponseResolvedValues          `json:"resolvedValues" api:"nullable"`
	Settings       map[string]DestinationGetResponseSettingUnion `json:"settings" api:"nullable"`
	UpdatedAt      string                                        `json:"updatedAt" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                 respjson.Field
		CreatedAt          respjson.Field
		Status             respjson.Field
		Type               respjson.Field
		FolderID           respjson.Field
		HashingSalt        respjson.Field
		LimitedToSourceIDs respjson.Field
		Name               respjson.Field
		ResolvedValues     respjson.Field
		Settings           respjson.Field
		UpdatedAt          respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r DestinationGetResponse) RawJSON() string { return r.JSON.raw }
func (r *DestinationGetResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DestinationGetResponseStatus string

const (
	DestinationGetResponseStatusDisabled DestinationGetResponseStatus = "Disabled"
	DestinationGetResponseStatusEnabled  DestinationGetResponseStatus = "Enabled"
)

// Destination type. Read responses may include warehouse, cloud-storage, and
// audience-sync types that are not creatable through POST /rest/v1/destinations.
type DestinationGetResponseType string

const (
	DestinationGetResponseTypeAwsEventBridge               DestinationGetResponseType = "AWSEventBridge"
	DestinationGetResponseTypeAwsKinesis                   DestinationGetResponseType = "AWSKinesis"
	DestinationGetResponseTypeAwsLambda                    DestinationGetResponseType = "AWSLambda"
	DestinationGetResponseTypeAwss3                        DestinationGetResponseType = "AWSS3"
	DestinationGetResponseTypeAwssns                       DestinationGetResponseType = "AWSSNS"
	DestinationGetResponseTypeActiveCampaignAPI            DestinationGetResponseType = "ActiveCampaignApi"
	DestinationGetResponseTypeAdRollCapi                   DestinationGetResponseType = "AdRollCAPI"
	DestinationGetResponseTypeAdmitad                      DestinationGetResponseType = "Admitad"
	DestinationGetResponseTypeAdobeAnalytics               DestinationGetResponseType = "AdobeAnalytics"
	DestinationGetResponseTypeAffiliatly                   DestinationGetResponseType = "Affiliatly"
	DestinationGetResponseTypeAmazonDsp                    DestinationGetResponseType = "AmazonDSP"
	DestinationGetResponseTypeAmplitude                    DestinationGetResponseType = "Amplitude"
	DestinationGetResponseTypeAppLovin                     DestinationGetResponseType = "AppLovin"
	DestinationGetResponseTypeArtsAI                       DestinationGetResponseType = "ArtsAI"
	DestinationGetResponseTypeAttentive                    DestinationGetResponseType = "Attentive"
	DestinationGetResponseTypeAudiohook                    DestinationGetResponseType = "Audiohook"
	DestinationGetResponseTypeAzureBlob                    DestinationGetResponseType = "AzureBlob"
	DestinationGetResponseTypeBasisPostback                DestinationGetResponseType = "BasisPostback"
	DestinationGetResponseTypeBeeswaxPostback              DestinationGetResponseType = "BeeswaxPostback"
	DestinationGetResponseTypeBingAds                      DestinationGetResponseType = "BingAds"
	DestinationGetResponseTypeBingAdsWeb                   DestinationGetResponseType = "BingAdsWeb"
	DestinationGetResponseTypeBingRest                     DestinationGetResponseType = "BingRest"
	DestinationGetResponseTypeBraze                        DestinationGetResponseType = "Braze"
	DestinationGetResponseTypeBrazeAudience                DestinationGetResponseType = "BrazeAudience"
	DestinationGetResponseTypeConvertAbTestingEvent        DestinationGetResponseType = "ConvertABTestingEvent"
	DestinationGetResponseTypeCustomerio                   DestinationGetResponseType = "Customerio"
	DestinationGetResponseTypeDatabricksWarehouse          DestinationGetResponseType = "DatabricksWarehouse"
	DestinationGetResponseTypeDomoWarehouse                DestinationGetResponseType = "DomoWarehouse"
	DestinationGetResponseTypeEverflow                     DestinationGetResponseType = "Everflow"
	DestinationGetResponseTypeFacebook                     DestinationGetResponseType = "Facebook"
	DestinationGetResponseTypeFacebookAudience             DestinationGetResponseType = "FacebookAudience"
	DestinationGetResponseTypeFloodlightSgtm               DestinationGetResponseType = "FloodlightSGTM"
	DestinationGetResponseTypeFullContact                  DestinationGetResponseType = "FullContact"
	DestinationGetResponseTypeFullstory                    DestinationGetResponseType = "Fullstory"
	DestinationGetResponseTypeG4Analytics                  DestinationGetResponseType = "G4Analytics"
	DestinationGetResponseTypeGa4MeasurementProtocol       DestinationGetResponseType = "GA4MeasurementProtocol"
	DestinationGetResponseTypeGa4ServerProxy               DestinationGetResponseType = "GA4ServerProxy"
	DestinationGetResponseTypeGoogle                       DestinationGetResponseType = "Google"
	DestinationGetResponseTypeGoogleAds360                 DestinationGetResponseType = "GoogleAds360"
	DestinationGetResponseTypeGoogleAdsServerContainer     DestinationGetResponseType = "GoogleAdsServerContainer"
	DestinationGetResponseTypeGoogleAudience               DestinationGetResponseType = "GoogleAudience"
	DestinationGetResponseTypeGoogleBigQuery               DestinationGetResponseType = "GoogleBigQuery"
	DestinationGetResponseTypeGoogleBigQueryWarehouse      DestinationGetResponseType = "GoogleBigQueryWarehouse"
	DestinationGetResponseTypeGoogleDataManagerEventIngest DestinationGetResponseType = "GoogleDataManagerEventIngest"
	DestinationGetResponseTypeGooglePubSub                 DestinationGetResponseType = "GooglePubSub"
	DestinationGetResponseTypeGoogleStorage                DestinationGetResponseType = "GoogleStorage"
	DestinationGetResponseTypeGravityCapi                  DestinationGetResponseType = "GravityCAPI"
	DestinationGetResponseTypeGrowthChannel                DestinationGetResponseType = "GrowthChannel"
	DestinationGetResponseTypeHTTPCustomRequest            DestinationGetResponseType = "HTTPCustomRequest"
	DestinationGetResponseTypeHTTPDestination              DestinationGetResponseType = "HTTPDestination"
	DestinationGetResponseTypeHubspot                      DestinationGetResponseType = "Hubspot"
	DestinationGetResponseTypeIHeartMediaMagellan          DestinationGetResponseType = "IHeartMediaMagellan"
	DestinationGetResponseTypeImpact                       DestinationGetResponseType = "Impact"
	DestinationGetResponseTypeIterable                     DestinationGetResponseType = "Iterable"
	DestinationGetResponseTypeKatalys                      DestinationGetResponseType = "Katalys"
	DestinationGetResponseTypeKlaviyo                      DestinationGetResponseType = "Klaviyo"
	DestinationGetResponseTypeLeadSquared                  DestinationGetResponseType = "LeadSquared"
	DestinationGetResponseTypeLinkedInAdsCapi              DestinationGetResponseType = "LinkedInAdsCAPI"
	DestinationGetResponseTypeLiveIntent                   DestinationGetResponseType = "LiveIntent"
	DestinationGetResponseTypeLiveRampWarehouse            DestinationGetResponseType = "LiveRampWarehouse"
	DestinationGetResponseTypeMntn                         DestinationGetResponseType = "MNTN"
	DestinationGetResponseTypeMntnAudience                 DestinationGetResponseType = "MNTNAudience"
	DestinationGetResponseTypeMailchimp                    DestinationGetResponseType = "Mailchimp"
	DestinationGetResponseTypeMailchimpAudience            DestinationGetResponseType = "MailchimpAudience"
	DestinationGetResponseTypeMicrosoftAdsAudience         DestinationGetResponseType = "MicrosoftAdsAudience"
	DestinationGetResponseTypeMicrosoftCapi                DestinationGetResponseType = "MicrosoftCAPI"
	DestinationGetResponseTypeMixpanel                     DestinationGetResponseType = "Mixpanel"
	DestinationGetResponseTypeNextdoorAds                  DestinationGetResponseType = "NextdoorAds"
	DestinationGetResponseTypeOpenAIAds                    DestinationGetResponseType = "OpenAIAds"
	DestinationGetResponseTypeOursSyntheticData            DestinationGetResponseType = "OursSyntheticData"
	DestinationGetResponseTypeOutbrain                     DestinationGetResponseType = "Outbrain"
	DestinationGetResponseTypePartnerize                   DestinationGetResponseType = "Partnerize"
	DestinationGetResponseTypePinterest                    DestinationGetResponseType = "Pinterest"
	DestinationGetResponseTypePlausible                    DestinationGetResponseType = "Plausible"
	DestinationGetResponseTypePodscribe                    DestinationGetResponseType = "Podscribe"
	DestinationGetResponseTypePostHog                      DestinationGetResponseType = "PostHog"
	DestinationGetResponseTypeQuantcastCapi                DestinationGetResponseType = "QuantcastCAPI"
	DestinationGetResponseTypeQuoraAds                     DestinationGetResponseType = "QuoraAds"
	DestinationGetResponseTypeReddit                       DestinationGetResponseType = "Reddit"
	DestinationGetResponseTypeRedditCapiV3                 DestinationGetResponseType = "RedditCapiV3"
	DestinationGetResponseTypeRenshu                       DestinationGetResponseType = "Renshu"
	DestinationGetResponseTypeRokt                         DestinationGetResponseType = "Rokt"
	DestinationGetResponseTypeRokuCapi                     DestinationGetResponseType = "RokuCAPI"
	DestinationGetResponseTypeSnapchatAdsCapi              DestinationGetResponseType = "SnapchatAdsCapi"
	DestinationGetResponseTypeSpotify                      DestinationGetResponseType = "Spotify"
	DestinationGetResponseTypeStackAdaptAPI                DestinationGetResponseType = "StackAdaptAPI"
	DestinationGetResponseTypeTaboola                      DestinationGetResponseType = "Taboola"
	DestinationGetResponseTypeTatari                       DestinationGetResponseType = "Tatari"
	DestinationGetResponseTypeTatariCapi                   DestinationGetResponseType = "TatariCAPI"
	DestinationGetResponseTypeTheTradeDesk                 DestinationGetResponseType = "TheTradeDesk"
	DestinationGetResponseTypeTikTok                       DestinationGetResponseType = "TikTok"
	DestinationGetResponseTypeTrybe                        DestinationGetResponseType = "Trybe"
	DestinationGetResponseTypeUniversalAds                 DestinationGetResponseType = "UniversalAds"
	DestinationGetResponseTypeVwo                          DestinationGetResponseType = "VWO"
	DestinationGetResponseTypeViant                        DestinationGetResponseType = "Viant"
	DestinationGetResponseTypeViantCapi                    DestinationGetResponseType = "ViantCAPI"
	DestinationGetResponseTypeVibe                         DestinationGetResponseType = "Vibe"
	DestinationGetResponseTypeVibeAudience                 DestinationGetResponseType = "VibeAudience"
	DestinationGetResponseTypeWoopra                       DestinationGetResponseType = "Woopra"
	DestinationGetResponseTypeWorkflow                     DestinationGetResponseType = "Workflow"
	DestinationGetResponseTypeXAds                         DestinationGetResponseType = "XAds"
	DestinationGetResponseTypeXAdsV2                       DestinationGetResponseType = "XAdsV2"
	DestinationGetResponseTypeYelpCapi                     DestinationGetResponseType = "YelpCAPI"
	DestinationGetResponseTypeZendesk                      DestinationGetResponseType = "Zendesk"
	DestinationGetResponseTypeZohoCRM                      DestinationGetResponseType = "ZohoCRM"
	DestinationGetResponseTypeZoomInfo                     DestinationGetResponseType = "ZoomInfo"
)

// Derived, read-only credential state.
type DestinationGetResponseResolvedValues struct {
	// Keys of the secrets that hold a stored value. A nested source secret uses its
	// full path, such as `settings.clientSecret`. Secret values are masked in
	// responses. On PATCH, send the mask back unchanged to keep a secret, a new value
	// to replace it, or `null` to clear it.
	ConfiguredSecretKeys []string `json:"configuredSecretKeys" api:"required"`
	// Last-four previews for configured secrets with at least 12 printable ASCII
	// characters. An encrypted secret saved before hints were recorded has none, nor
	// does a value with whitespace; use `configuredSecretKeys` for state.
	SecretHints []DestinationGetResponseResolvedValuesSecretHint `json:"secretHints" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ConfiguredSecretKeys respjson.Field
		SecretHints          respjson.Field
		ExtraFields          map[string]respjson.Field
		raw                  string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r DestinationGetResponseResolvedValues) RawJSON() string { return r.JSON.raw }
func (r *DestinationGetResponseResolvedValues) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DestinationGetResponseResolvedValuesSecretHint struct {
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
func (r DestinationGetResponseResolvedValuesSecretHint) RawJSON() string { return r.JSON.raw }
func (r *DestinationGetResponseResolvedValuesSecretHint) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// DestinationGetResponseSettingUnion contains all possible properties and values
// from [string], [float64], [bool], [[]any], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfDestinationGetResponseSettingMapItem]
type DestinationGetResponseSettingUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfDestinationGetResponseSettingMapItem any `json:",inline"`
	JSON                                   struct {
		OfString                               respjson.Field
		OfFloat                                respjson.Field
		OfBool                                 respjson.Field
		OfAnyArray                             respjson.Field
		OfDestinationGetResponseSettingMapItem respjson.Field
		raw                                    string
	} `json:"-"`
}

func (u DestinationGetResponseSettingUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u DestinationGetResponseSettingUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u DestinationGetResponseSettingUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u DestinationGetResponseSettingUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u DestinationGetResponseSettingUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u DestinationGetResponseSettingUnion) RawJSON() string { return u.JSON.raw }

func (r *DestinationGetResponseSettingUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DestinationUpdateResponse struct {
	ID        string `json:"id" api:"required"`
	CreatedAt string `json:"createdAt" api:"required"`
	// Any of "Disabled", "Enabled".
	Status DestinationUpdateResponseStatus `json:"status" api:"required"`
	// Destination type. Read responses may include warehouse, cloud-storage, and
	// audience-sync types that are not creatable through POST /rest/v1/destinations.
	//
	// Any of "AWSEventBridge", "AWSKinesis", "AWSLambda", "AWSS3", "AWSSNS",
	// "ActiveCampaignApi", "AdRollCAPI", "Admitad", "AdobeAnalytics", "Affiliatly",
	// "AmazonDSP", "Amplitude", "AppLovin", "ArtsAI", "Attentive", "Audiohook",
	// "AzureBlob", "BasisPostback", "BeeswaxPostback", "BingAds", "BingAdsWeb",
	// "BingRest", "Braze", "BrazeAudience", "ConvertABTestingEvent", "Customerio",
	// "DatabricksWarehouse", "DomoWarehouse", "Everflow", "Facebook",
	// "FacebookAudience", "FloodlightSGTM", "FullContact", "Fullstory", "G4Analytics",
	// "GA4MeasurementProtocol", "GA4ServerProxy", "Google", "GoogleAds360",
	// "GoogleAdsServerContainer", "GoogleAudience", "GoogleBigQuery",
	// "GoogleBigQueryWarehouse", "GoogleDataManagerEventIngest", "GooglePubSub",
	// "GoogleStorage", "GravityCAPI", "GrowthChannel", "HTTPCustomRequest",
	// "HTTPDestination", "Hubspot", "IHeartMediaMagellan", "Impact", "Iterable",
	// "Katalys", "Klaviyo", "LeadSquared", "LinkedInAdsCAPI", "LiveIntent",
	// "LiveRampWarehouse", "MNTN", "MNTNAudience", "Mailchimp", "MailchimpAudience",
	// "MicrosoftAdsAudience", "MicrosoftCAPI", "Mixpanel", "NextdoorAds", "OpenAIAds",
	// "OursSyntheticData", "Outbrain", "Partnerize", "Pinterest", "Plausible",
	// "Podscribe", "PostHog", "QuantcastCAPI", "QuoraAds", "Reddit", "RedditCapiV3",
	// "Renshu", "Rokt", "RokuCAPI", "SnapchatAdsCapi", "Spotify", "StackAdaptAPI",
	// "Taboola", "Tatari", "TatariCAPI", "TheTradeDesk", "TikTok", "Trybe",
	// "UniversalAds", "VWO", "Viant", "ViantCAPI", "Vibe", "VibeAudience", "Woopra",
	// "Workflow", "XAds", "XAdsV2", "YelpCAPI", "Zendesk", "ZohoCRM", "ZoomInfo".
	Type DestinationUpdateResponseType `json:"type" api:"required"`
	// Organization folder this destination is filed in, or `null` when unassigned.
	// Filter the list by it with `folder`.
	FolderID           string   `json:"folderId" api:"nullable"`
	HashingSalt        string   `json:"hashingSalt" api:"nullable"`
	LimitedToSourceIDs []string `json:"limitedToSourceIds" api:"nullable"`
	Name               string   `json:"name" api:"nullable"`
	// Derived, read-only credential state.
	ResolvedValues DestinationUpdateResponseResolvedValues          `json:"resolvedValues" api:"nullable"`
	Settings       map[string]DestinationUpdateResponseSettingUnion `json:"settings" api:"nullable"`
	UpdatedAt      string                                           `json:"updatedAt" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                 respjson.Field
		CreatedAt          respjson.Field
		Status             respjson.Field
		Type               respjson.Field
		FolderID           respjson.Field
		HashingSalt        respjson.Field
		LimitedToSourceIDs respjson.Field
		Name               respjson.Field
		ResolvedValues     respjson.Field
		Settings           respjson.Field
		UpdatedAt          respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r DestinationUpdateResponse) RawJSON() string { return r.JSON.raw }
func (r *DestinationUpdateResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DestinationUpdateResponseStatus string

const (
	DestinationUpdateResponseStatusDisabled DestinationUpdateResponseStatus = "Disabled"
	DestinationUpdateResponseStatusEnabled  DestinationUpdateResponseStatus = "Enabled"
)

// Destination type. Read responses may include warehouse, cloud-storage, and
// audience-sync types that are not creatable through POST /rest/v1/destinations.
type DestinationUpdateResponseType string

const (
	DestinationUpdateResponseTypeAwsEventBridge               DestinationUpdateResponseType = "AWSEventBridge"
	DestinationUpdateResponseTypeAwsKinesis                   DestinationUpdateResponseType = "AWSKinesis"
	DestinationUpdateResponseTypeAwsLambda                    DestinationUpdateResponseType = "AWSLambda"
	DestinationUpdateResponseTypeAwss3                        DestinationUpdateResponseType = "AWSS3"
	DestinationUpdateResponseTypeAwssns                       DestinationUpdateResponseType = "AWSSNS"
	DestinationUpdateResponseTypeActiveCampaignAPI            DestinationUpdateResponseType = "ActiveCampaignApi"
	DestinationUpdateResponseTypeAdRollCapi                   DestinationUpdateResponseType = "AdRollCAPI"
	DestinationUpdateResponseTypeAdmitad                      DestinationUpdateResponseType = "Admitad"
	DestinationUpdateResponseTypeAdobeAnalytics               DestinationUpdateResponseType = "AdobeAnalytics"
	DestinationUpdateResponseTypeAffiliatly                   DestinationUpdateResponseType = "Affiliatly"
	DestinationUpdateResponseTypeAmazonDsp                    DestinationUpdateResponseType = "AmazonDSP"
	DestinationUpdateResponseTypeAmplitude                    DestinationUpdateResponseType = "Amplitude"
	DestinationUpdateResponseTypeAppLovin                     DestinationUpdateResponseType = "AppLovin"
	DestinationUpdateResponseTypeArtsAI                       DestinationUpdateResponseType = "ArtsAI"
	DestinationUpdateResponseTypeAttentive                    DestinationUpdateResponseType = "Attentive"
	DestinationUpdateResponseTypeAudiohook                    DestinationUpdateResponseType = "Audiohook"
	DestinationUpdateResponseTypeAzureBlob                    DestinationUpdateResponseType = "AzureBlob"
	DestinationUpdateResponseTypeBasisPostback                DestinationUpdateResponseType = "BasisPostback"
	DestinationUpdateResponseTypeBeeswaxPostback              DestinationUpdateResponseType = "BeeswaxPostback"
	DestinationUpdateResponseTypeBingAds                      DestinationUpdateResponseType = "BingAds"
	DestinationUpdateResponseTypeBingAdsWeb                   DestinationUpdateResponseType = "BingAdsWeb"
	DestinationUpdateResponseTypeBingRest                     DestinationUpdateResponseType = "BingRest"
	DestinationUpdateResponseTypeBraze                        DestinationUpdateResponseType = "Braze"
	DestinationUpdateResponseTypeBrazeAudience                DestinationUpdateResponseType = "BrazeAudience"
	DestinationUpdateResponseTypeConvertAbTestingEvent        DestinationUpdateResponseType = "ConvertABTestingEvent"
	DestinationUpdateResponseTypeCustomerio                   DestinationUpdateResponseType = "Customerio"
	DestinationUpdateResponseTypeDatabricksWarehouse          DestinationUpdateResponseType = "DatabricksWarehouse"
	DestinationUpdateResponseTypeDomoWarehouse                DestinationUpdateResponseType = "DomoWarehouse"
	DestinationUpdateResponseTypeEverflow                     DestinationUpdateResponseType = "Everflow"
	DestinationUpdateResponseTypeFacebook                     DestinationUpdateResponseType = "Facebook"
	DestinationUpdateResponseTypeFacebookAudience             DestinationUpdateResponseType = "FacebookAudience"
	DestinationUpdateResponseTypeFloodlightSgtm               DestinationUpdateResponseType = "FloodlightSGTM"
	DestinationUpdateResponseTypeFullContact                  DestinationUpdateResponseType = "FullContact"
	DestinationUpdateResponseTypeFullstory                    DestinationUpdateResponseType = "Fullstory"
	DestinationUpdateResponseTypeG4Analytics                  DestinationUpdateResponseType = "G4Analytics"
	DestinationUpdateResponseTypeGa4MeasurementProtocol       DestinationUpdateResponseType = "GA4MeasurementProtocol"
	DestinationUpdateResponseTypeGa4ServerProxy               DestinationUpdateResponseType = "GA4ServerProxy"
	DestinationUpdateResponseTypeGoogle                       DestinationUpdateResponseType = "Google"
	DestinationUpdateResponseTypeGoogleAds360                 DestinationUpdateResponseType = "GoogleAds360"
	DestinationUpdateResponseTypeGoogleAdsServerContainer     DestinationUpdateResponseType = "GoogleAdsServerContainer"
	DestinationUpdateResponseTypeGoogleAudience               DestinationUpdateResponseType = "GoogleAudience"
	DestinationUpdateResponseTypeGoogleBigQuery               DestinationUpdateResponseType = "GoogleBigQuery"
	DestinationUpdateResponseTypeGoogleBigQueryWarehouse      DestinationUpdateResponseType = "GoogleBigQueryWarehouse"
	DestinationUpdateResponseTypeGoogleDataManagerEventIngest DestinationUpdateResponseType = "GoogleDataManagerEventIngest"
	DestinationUpdateResponseTypeGooglePubSub                 DestinationUpdateResponseType = "GooglePubSub"
	DestinationUpdateResponseTypeGoogleStorage                DestinationUpdateResponseType = "GoogleStorage"
	DestinationUpdateResponseTypeGravityCapi                  DestinationUpdateResponseType = "GravityCAPI"
	DestinationUpdateResponseTypeGrowthChannel                DestinationUpdateResponseType = "GrowthChannel"
	DestinationUpdateResponseTypeHTTPCustomRequest            DestinationUpdateResponseType = "HTTPCustomRequest"
	DestinationUpdateResponseTypeHTTPDestination              DestinationUpdateResponseType = "HTTPDestination"
	DestinationUpdateResponseTypeHubspot                      DestinationUpdateResponseType = "Hubspot"
	DestinationUpdateResponseTypeIHeartMediaMagellan          DestinationUpdateResponseType = "IHeartMediaMagellan"
	DestinationUpdateResponseTypeImpact                       DestinationUpdateResponseType = "Impact"
	DestinationUpdateResponseTypeIterable                     DestinationUpdateResponseType = "Iterable"
	DestinationUpdateResponseTypeKatalys                      DestinationUpdateResponseType = "Katalys"
	DestinationUpdateResponseTypeKlaviyo                      DestinationUpdateResponseType = "Klaviyo"
	DestinationUpdateResponseTypeLeadSquared                  DestinationUpdateResponseType = "LeadSquared"
	DestinationUpdateResponseTypeLinkedInAdsCapi              DestinationUpdateResponseType = "LinkedInAdsCAPI"
	DestinationUpdateResponseTypeLiveIntent                   DestinationUpdateResponseType = "LiveIntent"
	DestinationUpdateResponseTypeLiveRampWarehouse            DestinationUpdateResponseType = "LiveRampWarehouse"
	DestinationUpdateResponseTypeMntn                         DestinationUpdateResponseType = "MNTN"
	DestinationUpdateResponseTypeMntnAudience                 DestinationUpdateResponseType = "MNTNAudience"
	DestinationUpdateResponseTypeMailchimp                    DestinationUpdateResponseType = "Mailchimp"
	DestinationUpdateResponseTypeMailchimpAudience            DestinationUpdateResponseType = "MailchimpAudience"
	DestinationUpdateResponseTypeMicrosoftAdsAudience         DestinationUpdateResponseType = "MicrosoftAdsAudience"
	DestinationUpdateResponseTypeMicrosoftCapi                DestinationUpdateResponseType = "MicrosoftCAPI"
	DestinationUpdateResponseTypeMixpanel                     DestinationUpdateResponseType = "Mixpanel"
	DestinationUpdateResponseTypeNextdoorAds                  DestinationUpdateResponseType = "NextdoorAds"
	DestinationUpdateResponseTypeOpenAIAds                    DestinationUpdateResponseType = "OpenAIAds"
	DestinationUpdateResponseTypeOursSyntheticData            DestinationUpdateResponseType = "OursSyntheticData"
	DestinationUpdateResponseTypeOutbrain                     DestinationUpdateResponseType = "Outbrain"
	DestinationUpdateResponseTypePartnerize                   DestinationUpdateResponseType = "Partnerize"
	DestinationUpdateResponseTypePinterest                    DestinationUpdateResponseType = "Pinterest"
	DestinationUpdateResponseTypePlausible                    DestinationUpdateResponseType = "Plausible"
	DestinationUpdateResponseTypePodscribe                    DestinationUpdateResponseType = "Podscribe"
	DestinationUpdateResponseTypePostHog                      DestinationUpdateResponseType = "PostHog"
	DestinationUpdateResponseTypeQuantcastCapi                DestinationUpdateResponseType = "QuantcastCAPI"
	DestinationUpdateResponseTypeQuoraAds                     DestinationUpdateResponseType = "QuoraAds"
	DestinationUpdateResponseTypeReddit                       DestinationUpdateResponseType = "Reddit"
	DestinationUpdateResponseTypeRedditCapiV3                 DestinationUpdateResponseType = "RedditCapiV3"
	DestinationUpdateResponseTypeRenshu                       DestinationUpdateResponseType = "Renshu"
	DestinationUpdateResponseTypeRokt                         DestinationUpdateResponseType = "Rokt"
	DestinationUpdateResponseTypeRokuCapi                     DestinationUpdateResponseType = "RokuCAPI"
	DestinationUpdateResponseTypeSnapchatAdsCapi              DestinationUpdateResponseType = "SnapchatAdsCapi"
	DestinationUpdateResponseTypeSpotify                      DestinationUpdateResponseType = "Spotify"
	DestinationUpdateResponseTypeStackAdaptAPI                DestinationUpdateResponseType = "StackAdaptAPI"
	DestinationUpdateResponseTypeTaboola                      DestinationUpdateResponseType = "Taboola"
	DestinationUpdateResponseTypeTatari                       DestinationUpdateResponseType = "Tatari"
	DestinationUpdateResponseTypeTatariCapi                   DestinationUpdateResponseType = "TatariCAPI"
	DestinationUpdateResponseTypeTheTradeDesk                 DestinationUpdateResponseType = "TheTradeDesk"
	DestinationUpdateResponseTypeTikTok                       DestinationUpdateResponseType = "TikTok"
	DestinationUpdateResponseTypeTrybe                        DestinationUpdateResponseType = "Trybe"
	DestinationUpdateResponseTypeUniversalAds                 DestinationUpdateResponseType = "UniversalAds"
	DestinationUpdateResponseTypeVwo                          DestinationUpdateResponseType = "VWO"
	DestinationUpdateResponseTypeViant                        DestinationUpdateResponseType = "Viant"
	DestinationUpdateResponseTypeViantCapi                    DestinationUpdateResponseType = "ViantCAPI"
	DestinationUpdateResponseTypeVibe                         DestinationUpdateResponseType = "Vibe"
	DestinationUpdateResponseTypeVibeAudience                 DestinationUpdateResponseType = "VibeAudience"
	DestinationUpdateResponseTypeWoopra                       DestinationUpdateResponseType = "Woopra"
	DestinationUpdateResponseTypeWorkflow                     DestinationUpdateResponseType = "Workflow"
	DestinationUpdateResponseTypeXAds                         DestinationUpdateResponseType = "XAds"
	DestinationUpdateResponseTypeXAdsV2                       DestinationUpdateResponseType = "XAdsV2"
	DestinationUpdateResponseTypeYelpCapi                     DestinationUpdateResponseType = "YelpCAPI"
	DestinationUpdateResponseTypeZendesk                      DestinationUpdateResponseType = "Zendesk"
	DestinationUpdateResponseTypeZohoCRM                      DestinationUpdateResponseType = "ZohoCRM"
	DestinationUpdateResponseTypeZoomInfo                     DestinationUpdateResponseType = "ZoomInfo"
)

// Derived, read-only credential state.
type DestinationUpdateResponseResolvedValues struct {
	// Keys of the secrets that hold a stored value. A nested source secret uses its
	// full path, such as `settings.clientSecret`. Secret values are masked in
	// responses. On PATCH, send the mask back unchanged to keep a secret, a new value
	// to replace it, or `null` to clear it.
	ConfiguredSecretKeys []string `json:"configuredSecretKeys" api:"required"`
	// Last-four previews for configured secrets with at least 12 printable ASCII
	// characters. An encrypted secret saved before hints were recorded has none, nor
	// does a value with whitespace; use `configuredSecretKeys` for state.
	SecretHints []DestinationUpdateResponseResolvedValuesSecretHint `json:"secretHints" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ConfiguredSecretKeys respjson.Field
		SecretHints          respjson.Field
		ExtraFields          map[string]respjson.Field
		raw                  string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r DestinationUpdateResponseResolvedValues) RawJSON() string { return r.JSON.raw }
func (r *DestinationUpdateResponseResolvedValues) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DestinationUpdateResponseResolvedValuesSecretHint struct {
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
func (r DestinationUpdateResponseResolvedValuesSecretHint) RawJSON() string { return r.JSON.raw }
func (r *DestinationUpdateResponseResolvedValuesSecretHint) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// DestinationUpdateResponseSettingUnion contains all possible properties and
// values from [string], [float64], [bool], [[]any], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfDestinationUpdateResponseSettingMapItem]
type DestinationUpdateResponseSettingUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfDestinationUpdateResponseSettingMapItem any `json:",inline"`
	JSON                                      struct {
		OfString                                  respjson.Field
		OfFloat                                   respjson.Field
		OfBool                                    respjson.Field
		OfAnyArray                                respjson.Field
		OfDestinationUpdateResponseSettingMapItem respjson.Field
		raw                                       string
	} `json:"-"`
}

func (u DestinationUpdateResponseSettingUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u DestinationUpdateResponseSettingUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u DestinationUpdateResponseSettingUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u DestinationUpdateResponseSettingUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u DestinationUpdateResponseSettingUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u DestinationUpdateResponseSettingUnion) RawJSON() string { return u.JSON.raw }

func (r *DestinationUpdateResponseSettingUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DestinationCloneResponse struct {
	ID        string `json:"id" api:"required"`
	CreatedAt string `json:"createdAt" api:"required"`
	// Any of "Disabled", "Enabled".
	Status DestinationCloneResponseStatus `json:"status" api:"required"`
	// Destination type. Read responses may include warehouse, cloud-storage, and
	// audience-sync types that are not creatable through POST /rest/v1/destinations.
	//
	// Any of "AWSEventBridge", "AWSKinesis", "AWSLambda", "AWSS3", "AWSSNS",
	// "ActiveCampaignApi", "AdRollCAPI", "Admitad", "AdobeAnalytics", "Affiliatly",
	// "AmazonDSP", "Amplitude", "AppLovin", "ArtsAI", "Attentive", "Audiohook",
	// "AzureBlob", "BasisPostback", "BeeswaxPostback", "BingAds", "BingAdsWeb",
	// "BingRest", "Braze", "BrazeAudience", "ConvertABTestingEvent", "Customerio",
	// "DatabricksWarehouse", "DomoWarehouse", "Everflow", "Facebook",
	// "FacebookAudience", "FloodlightSGTM", "FullContact", "Fullstory", "G4Analytics",
	// "GA4MeasurementProtocol", "GA4ServerProxy", "Google", "GoogleAds360",
	// "GoogleAdsServerContainer", "GoogleAudience", "GoogleBigQuery",
	// "GoogleBigQueryWarehouse", "GoogleDataManagerEventIngest", "GooglePubSub",
	// "GoogleStorage", "GravityCAPI", "GrowthChannel", "HTTPCustomRequest",
	// "HTTPDestination", "Hubspot", "IHeartMediaMagellan", "Impact", "Iterable",
	// "Katalys", "Klaviyo", "LeadSquared", "LinkedInAdsCAPI", "LiveIntent",
	// "LiveRampWarehouse", "MNTN", "MNTNAudience", "Mailchimp", "MailchimpAudience",
	// "MicrosoftAdsAudience", "MicrosoftCAPI", "Mixpanel", "NextdoorAds", "OpenAIAds",
	// "OursSyntheticData", "Outbrain", "Partnerize", "Pinterest", "Plausible",
	// "Podscribe", "PostHog", "QuantcastCAPI", "QuoraAds", "Reddit", "RedditCapiV3",
	// "Renshu", "Rokt", "RokuCAPI", "SnapchatAdsCapi", "Spotify", "StackAdaptAPI",
	// "Taboola", "Tatari", "TatariCAPI", "TheTradeDesk", "TikTok", "Trybe",
	// "UniversalAds", "VWO", "Viant", "ViantCAPI", "Vibe", "VibeAudience", "Woopra",
	// "Workflow", "XAds", "XAdsV2", "YelpCAPI", "Zendesk", "ZohoCRM", "ZoomInfo".
	Type DestinationCloneResponseType `json:"type" api:"required"`
	// Organization folder this destination is filed in, or `null` when unassigned.
	// Filter the list by it with `folder`.
	FolderID           string   `json:"folderId" api:"nullable"`
	HashingSalt        string   `json:"hashingSalt" api:"nullable"`
	LimitedToSourceIDs []string `json:"limitedToSourceIds" api:"nullable"`
	Name               string   `json:"name" api:"nullable"`
	// Derived, read-only credential state.
	ResolvedValues DestinationCloneResponseResolvedValues          `json:"resolvedValues" api:"nullable"`
	Settings       map[string]DestinationCloneResponseSettingUnion `json:"settings" api:"nullable"`
	UpdatedAt      string                                          `json:"updatedAt" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                 respjson.Field
		CreatedAt          respjson.Field
		Status             respjson.Field
		Type               respjson.Field
		FolderID           respjson.Field
		HashingSalt        respjson.Field
		LimitedToSourceIDs respjson.Field
		Name               respjson.Field
		ResolvedValues     respjson.Field
		Settings           respjson.Field
		UpdatedAt          respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r DestinationCloneResponse) RawJSON() string { return r.JSON.raw }
func (r *DestinationCloneResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DestinationCloneResponseStatus string

const (
	DestinationCloneResponseStatusDisabled DestinationCloneResponseStatus = "Disabled"
	DestinationCloneResponseStatusEnabled  DestinationCloneResponseStatus = "Enabled"
)

// Destination type. Read responses may include warehouse, cloud-storage, and
// audience-sync types that are not creatable through POST /rest/v1/destinations.
type DestinationCloneResponseType string

const (
	DestinationCloneResponseTypeAwsEventBridge               DestinationCloneResponseType = "AWSEventBridge"
	DestinationCloneResponseTypeAwsKinesis                   DestinationCloneResponseType = "AWSKinesis"
	DestinationCloneResponseTypeAwsLambda                    DestinationCloneResponseType = "AWSLambda"
	DestinationCloneResponseTypeAwss3                        DestinationCloneResponseType = "AWSS3"
	DestinationCloneResponseTypeAwssns                       DestinationCloneResponseType = "AWSSNS"
	DestinationCloneResponseTypeActiveCampaignAPI            DestinationCloneResponseType = "ActiveCampaignApi"
	DestinationCloneResponseTypeAdRollCapi                   DestinationCloneResponseType = "AdRollCAPI"
	DestinationCloneResponseTypeAdmitad                      DestinationCloneResponseType = "Admitad"
	DestinationCloneResponseTypeAdobeAnalytics               DestinationCloneResponseType = "AdobeAnalytics"
	DestinationCloneResponseTypeAffiliatly                   DestinationCloneResponseType = "Affiliatly"
	DestinationCloneResponseTypeAmazonDsp                    DestinationCloneResponseType = "AmazonDSP"
	DestinationCloneResponseTypeAmplitude                    DestinationCloneResponseType = "Amplitude"
	DestinationCloneResponseTypeAppLovin                     DestinationCloneResponseType = "AppLovin"
	DestinationCloneResponseTypeArtsAI                       DestinationCloneResponseType = "ArtsAI"
	DestinationCloneResponseTypeAttentive                    DestinationCloneResponseType = "Attentive"
	DestinationCloneResponseTypeAudiohook                    DestinationCloneResponseType = "Audiohook"
	DestinationCloneResponseTypeAzureBlob                    DestinationCloneResponseType = "AzureBlob"
	DestinationCloneResponseTypeBasisPostback                DestinationCloneResponseType = "BasisPostback"
	DestinationCloneResponseTypeBeeswaxPostback              DestinationCloneResponseType = "BeeswaxPostback"
	DestinationCloneResponseTypeBingAds                      DestinationCloneResponseType = "BingAds"
	DestinationCloneResponseTypeBingAdsWeb                   DestinationCloneResponseType = "BingAdsWeb"
	DestinationCloneResponseTypeBingRest                     DestinationCloneResponseType = "BingRest"
	DestinationCloneResponseTypeBraze                        DestinationCloneResponseType = "Braze"
	DestinationCloneResponseTypeBrazeAudience                DestinationCloneResponseType = "BrazeAudience"
	DestinationCloneResponseTypeConvertAbTestingEvent        DestinationCloneResponseType = "ConvertABTestingEvent"
	DestinationCloneResponseTypeCustomerio                   DestinationCloneResponseType = "Customerio"
	DestinationCloneResponseTypeDatabricksWarehouse          DestinationCloneResponseType = "DatabricksWarehouse"
	DestinationCloneResponseTypeDomoWarehouse                DestinationCloneResponseType = "DomoWarehouse"
	DestinationCloneResponseTypeEverflow                     DestinationCloneResponseType = "Everflow"
	DestinationCloneResponseTypeFacebook                     DestinationCloneResponseType = "Facebook"
	DestinationCloneResponseTypeFacebookAudience             DestinationCloneResponseType = "FacebookAudience"
	DestinationCloneResponseTypeFloodlightSgtm               DestinationCloneResponseType = "FloodlightSGTM"
	DestinationCloneResponseTypeFullContact                  DestinationCloneResponseType = "FullContact"
	DestinationCloneResponseTypeFullstory                    DestinationCloneResponseType = "Fullstory"
	DestinationCloneResponseTypeG4Analytics                  DestinationCloneResponseType = "G4Analytics"
	DestinationCloneResponseTypeGa4MeasurementProtocol       DestinationCloneResponseType = "GA4MeasurementProtocol"
	DestinationCloneResponseTypeGa4ServerProxy               DestinationCloneResponseType = "GA4ServerProxy"
	DestinationCloneResponseTypeGoogle                       DestinationCloneResponseType = "Google"
	DestinationCloneResponseTypeGoogleAds360                 DestinationCloneResponseType = "GoogleAds360"
	DestinationCloneResponseTypeGoogleAdsServerContainer     DestinationCloneResponseType = "GoogleAdsServerContainer"
	DestinationCloneResponseTypeGoogleAudience               DestinationCloneResponseType = "GoogleAudience"
	DestinationCloneResponseTypeGoogleBigQuery               DestinationCloneResponseType = "GoogleBigQuery"
	DestinationCloneResponseTypeGoogleBigQueryWarehouse      DestinationCloneResponseType = "GoogleBigQueryWarehouse"
	DestinationCloneResponseTypeGoogleDataManagerEventIngest DestinationCloneResponseType = "GoogleDataManagerEventIngest"
	DestinationCloneResponseTypeGooglePubSub                 DestinationCloneResponseType = "GooglePubSub"
	DestinationCloneResponseTypeGoogleStorage                DestinationCloneResponseType = "GoogleStorage"
	DestinationCloneResponseTypeGravityCapi                  DestinationCloneResponseType = "GravityCAPI"
	DestinationCloneResponseTypeGrowthChannel                DestinationCloneResponseType = "GrowthChannel"
	DestinationCloneResponseTypeHTTPCustomRequest            DestinationCloneResponseType = "HTTPCustomRequest"
	DestinationCloneResponseTypeHTTPDestination              DestinationCloneResponseType = "HTTPDestination"
	DestinationCloneResponseTypeHubspot                      DestinationCloneResponseType = "Hubspot"
	DestinationCloneResponseTypeIHeartMediaMagellan          DestinationCloneResponseType = "IHeartMediaMagellan"
	DestinationCloneResponseTypeImpact                       DestinationCloneResponseType = "Impact"
	DestinationCloneResponseTypeIterable                     DestinationCloneResponseType = "Iterable"
	DestinationCloneResponseTypeKatalys                      DestinationCloneResponseType = "Katalys"
	DestinationCloneResponseTypeKlaviyo                      DestinationCloneResponseType = "Klaviyo"
	DestinationCloneResponseTypeLeadSquared                  DestinationCloneResponseType = "LeadSquared"
	DestinationCloneResponseTypeLinkedInAdsCapi              DestinationCloneResponseType = "LinkedInAdsCAPI"
	DestinationCloneResponseTypeLiveIntent                   DestinationCloneResponseType = "LiveIntent"
	DestinationCloneResponseTypeLiveRampWarehouse            DestinationCloneResponseType = "LiveRampWarehouse"
	DestinationCloneResponseTypeMntn                         DestinationCloneResponseType = "MNTN"
	DestinationCloneResponseTypeMntnAudience                 DestinationCloneResponseType = "MNTNAudience"
	DestinationCloneResponseTypeMailchimp                    DestinationCloneResponseType = "Mailchimp"
	DestinationCloneResponseTypeMailchimpAudience            DestinationCloneResponseType = "MailchimpAudience"
	DestinationCloneResponseTypeMicrosoftAdsAudience         DestinationCloneResponseType = "MicrosoftAdsAudience"
	DestinationCloneResponseTypeMicrosoftCapi                DestinationCloneResponseType = "MicrosoftCAPI"
	DestinationCloneResponseTypeMixpanel                     DestinationCloneResponseType = "Mixpanel"
	DestinationCloneResponseTypeNextdoorAds                  DestinationCloneResponseType = "NextdoorAds"
	DestinationCloneResponseTypeOpenAIAds                    DestinationCloneResponseType = "OpenAIAds"
	DestinationCloneResponseTypeOursSyntheticData            DestinationCloneResponseType = "OursSyntheticData"
	DestinationCloneResponseTypeOutbrain                     DestinationCloneResponseType = "Outbrain"
	DestinationCloneResponseTypePartnerize                   DestinationCloneResponseType = "Partnerize"
	DestinationCloneResponseTypePinterest                    DestinationCloneResponseType = "Pinterest"
	DestinationCloneResponseTypePlausible                    DestinationCloneResponseType = "Plausible"
	DestinationCloneResponseTypePodscribe                    DestinationCloneResponseType = "Podscribe"
	DestinationCloneResponseTypePostHog                      DestinationCloneResponseType = "PostHog"
	DestinationCloneResponseTypeQuantcastCapi                DestinationCloneResponseType = "QuantcastCAPI"
	DestinationCloneResponseTypeQuoraAds                     DestinationCloneResponseType = "QuoraAds"
	DestinationCloneResponseTypeReddit                       DestinationCloneResponseType = "Reddit"
	DestinationCloneResponseTypeRedditCapiV3                 DestinationCloneResponseType = "RedditCapiV3"
	DestinationCloneResponseTypeRenshu                       DestinationCloneResponseType = "Renshu"
	DestinationCloneResponseTypeRokt                         DestinationCloneResponseType = "Rokt"
	DestinationCloneResponseTypeRokuCapi                     DestinationCloneResponseType = "RokuCAPI"
	DestinationCloneResponseTypeSnapchatAdsCapi              DestinationCloneResponseType = "SnapchatAdsCapi"
	DestinationCloneResponseTypeSpotify                      DestinationCloneResponseType = "Spotify"
	DestinationCloneResponseTypeStackAdaptAPI                DestinationCloneResponseType = "StackAdaptAPI"
	DestinationCloneResponseTypeTaboola                      DestinationCloneResponseType = "Taboola"
	DestinationCloneResponseTypeTatari                       DestinationCloneResponseType = "Tatari"
	DestinationCloneResponseTypeTatariCapi                   DestinationCloneResponseType = "TatariCAPI"
	DestinationCloneResponseTypeTheTradeDesk                 DestinationCloneResponseType = "TheTradeDesk"
	DestinationCloneResponseTypeTikTok                       DestinationCloneResponseType = "TikTok"
	DestinationCloneResponseTypeTrybe                        DestinationCloneResponseType = "Trybe"
	DestinationCloneResponseTypeUniversalAds                 DestinationCloneResponseType = "UniversalAds"
	DestinationCloneResponseTypeVwo                          DestinationCloneResponseType = "VWO"
	DestinationCloneResponseTypeViant                        DestinationCloneResponseType = "Viant"
	DestinationCloneResponseTypeViantCapi                    DestinationCloneResponseType = "ViantCAPI"
	DestinationCloneResponseTypeVibe                         DestinationCloneResponseType = "Vibe"
	DestinationCloneResponseTypeVibeAudience                 DestinationCloneResponseType = "VibeAudience"
	DestinationCloneResponseTypeWoopra                       DestinationCloneResponseType = "Woopra"
	DestinationCloneResponseTypeWorkflow                     DestinationCloneResponseType = "Workflow"
	DestinationCloneResponseTypeXAds                         DestinationCloneResponseType = "XAds"
	DestinationCloneResponseTypeXAdsV2                       DestinationCloneResponseType = "XAdsV2"
	DestinationCloneResponseTypeYelpCapi                     DestinationCloneResponseType = "YelpCAPI"
	DestinationCloneResponseTypeZendesk                      DestinationCloneResponseType = "Zendesk"
	DestinationCloneResponseTypeZohoCRM                      DestinationCloneResponseType = "ZohoCRM"
	DestinationCloneResponseTypeZoomInfo                     DestinationCloneResponseType = "ZoomInfo"
)

// Derived, read-only credential state.
type DestinationCloneResponseResolvedValues struct {
	// Keys of the secrets that hold a stored value. A nested source secret uses its
	// full path, such as `settings.clientSecret`. Secret values are masked in
	// responses. On PATCH, send the mask back unchanged to keep a secret, a new value
	// to replace it, or `null` to clear it.
	ConfiguredSecretKeys []string `json:"configuredSecretKeys" api:"required"`
	// Last-four previews for configured secrets with at least 12 printable ASCII
	// characters. An encrypted secret saved before hints were recorded has none, nor
	// does a value with whitespace; use `configuredSecretKeys` for state.
	SecretHints []DestinationCloneResponseResolvedValuesSecretHint `json:"secretHints" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ConfiguredSecretKeys respjson.Field
		SecretHints          respjson.Field
		ExtraFields          map[string]respjson.Field
		raw                  string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r DestinationCloneResponseResolvedValues) RawJSON() string { return r.JSON.raw }
func (r *DestinationCloneResponseResolvedValues) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DestinationCloneResponseResolvedValuesSecretHint struct {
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
func (r DestinationCloneResponseResolvedValuesSecretHint) RawJSON() string { return r.JSON.raw }
func (r *DestinationCloneResponseResolvedValuesSecretHint) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// DestinationCloneResponseSettingUnion contains all possible properties and values
// from [string], [float64], [bool], [[]any], [map[string]any].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfAnyArray
// OfDestinationCloneResponseSettingMapItem]
type DestinationCloneResponseSettingUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfDestinationCloneResponseSettingMapItem any `json:",inline"`
	JSON                                     struct {
		OfString                                 respjson.Field
		OfFloat                                  respjson.Field
		OfBool                                   respjson.Field
		OfAnyArray                               respjson.Field
		OfDestinationCloneResponseSettingMapItem respjson.Field
		raw                                      string
	} `json:"-"`
}

func (u DestinationCloneResponseSettingUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u DestinationCloneResponseSettingUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u DestinationCloneResponseSettingUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u DestinationCloneResponseSettingUnion) AsAnyArray() (v []any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u DestinationCloneResponseSettingUnion) AsAnyMap() (v map[string]any) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u DestinationCloneResponseSettingUnion) RawJSON() string { return u.JSON.raw }

func (r *DestinationCloneResponseSettingUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DestinationTypesResponse struct {
	Entities []DestinationTypesResponseEntity `json:"entities" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Entities    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r DestinationTypesResponse) RawJSON() string { return r.JSON.raw }
func (r *DestinationTypesResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DestinationTypesResponseEntity struct {
	// Any of "Audiohook", "BasisPostback", "Outbrain", "OursSyntheticData",
	// "FullContact", "ZoomInfo", "TheTradeDesk", "Braze", "LiveIntent",
	// "ConvertABTestingEvent", "Customerio", "BingAds", "BingRest", "BingAdsWeb",
	// "MicrosoftCAPI", "HTTPDestination", "Woopra", "HTTPCustomRequest", "Google",
	// "GoogleAdsServerContainer", "G4Analytics", "GA4ServerProxy",
	// "GA4MeasurementProtocol", "GoogleAds360", "Facebook", "Mixpanel", "Amplitude",
	// "TikTok", "Reddit", "RedditCapiV3", "Podscribe", "Pinterest", "Mailchimp",
	// "AWSKinesis", "AWSEventBridge", "AWSLambda", "AWSSNS", "GooglePubSub",
	// "LinkedInAdsCAPI", "ActiveCampaignApi", "StackAdaptAPI", "Hubspot", "Klaviyo",
	// "XAds", "XAdsV2", "QuoraAds", "SnapchatAdsCapi", "Partnerize", "NextdoorAds",
	// "Tatari", "TatariCAPI", "Viant", "ViantCAPI", "Impact", "Spotify", "Taboola",
	// "AmazonDSP", "AppLovin", "IHeartMediaMagellan", "Vibe",
	// "GoogleDataManagerEventIngest", "Zendesk", "Iterable", "ArtsAI",
	// "QuantcastCAPI", "FloodlightSGTM", "VWO", "Attentive", "Admitad", "Plausible",
	// "PostHog", "RokuCAPI", "Everflow", "BeeswaxPostback", "AdobeAnalytics",
	// "UniversalAds", "OpenAIAds", "YelpCAPI", "AdRollCAPI", "MNTN", "ZohoCRM",
	// "Rokt", "Fullstory", "GravityCAPI", "LeadSquared", "Trybe", "Affiliatly",
	// "Katalys", "GrowthChannel", "Renshu".
	ID           string                                       `json:"id" api:"required"`
	Capabilities DestinationTypesResponseEntityCapabilities   `json:"capabilities" api:"required"`
	Label        string                                       `json:"label" api:"required"`
	Settings     []DestinationTypesResponseEntitySettingUnion `json:"settings" api:"required"`
	// Any of "deprecated", "ga".
	Status string `json:"status" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID           respjson.Field
		Capabilities respjson.Field
		Label        respjson.Field
		Settings     respjson.Field
		Status       respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r DestinationTypesResponseEntity) RawJSON() string { return r.JSON.raw }
func (r *DestinationTypesResponseEntity) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DestinationTypesResponseEntityCapabilities struct {
	ListsAccounts         bool `json:"listsAccounts" api:"required"`
	OAuth                 bool `json:"oauth" api:"required"`
	SupportsRenamedEvents bool `json:"supportsRenamedEvents" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ListsAccounts         respjson.Field
		OAuth                 respjson.Field
		SupportsRenamedEvents respjson.Field
		ExtraFields           map[string]respjson.Field
		raw                   string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r DestinationTypesResponseEntityCapabilities) RawJSON() string { return r.JSON.raw }
func (r *DestinationTypesResponseEntityCapabilities) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// DestinationTypesResponseEntitySettingUnion contains all possible properties and
// values from [DestinationTypesResponseEntitySettingObject],
// [DestinationTypesResponseEntitySettingObject2],
// [DestinationTypesResponseEntitySettingObject3],
// [DestinationTypesResponseEntitySettingObject4],
// [DestinationTypesResponseEntitySettingObject5].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type DestinationTypesResponseEntitySettingUnion struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Type  string `json:"type"`
	// This field is from variant [DestinationTypesResponseEntitySettingObject2].
	Options []DestinationTypesResponseEntitySettingObject2Option `json:"options"`
	// This field is a union of [string], [bool]
	DefaultValue DestinationTypesResponseEntitySettingUnionDefaultValue `json:"defaultValue"`
	Required     bool                                                   `json:"required"`
	Sublabel     string                                                 `json:"sublabel"`
	// This field is from variant [DestinationTypesResponseEntitySettingObject5].
	Placeholder string `json:"placeholder"`
	JSON        struct {
		Key          respjson.Field
		Label        respjson.Field
		Type         respjson.Field
		Options      respjson.Field
		DefaultValue respjson.Field
		Required     respjson.Field
		Sublabel     respjson.Field
		Placeholder  respjson.Field
		raw          string
	} `json:"-"`
}

func (u DestinationTypesResponseEntitySettingUnion) AsDestinationTypesResponseEntitySettingObject() (v DestinationTypesResponseEntitySettingObject) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u DestinationTypesResponseEntitySettingUnion) AsDestinationTypesResponseEntitySettingObject2() (v DestinationTypesResponseEntitySettingObject2) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u DestinationTypesResponseEntitySettingUnion) AsDestinationTypesResponseEntitySettingObject3() (v DestinationTypesResponseEntitySettingObject3) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u DestinationTypesResponseEntitySettingUnion) AsDestinationTypesResponseEntitySettingObject4() (v DestinationTypesResponseEntitySettingObject4) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u DestinationTypesResponseEntitySettingUnion) AsDestinationTypesResponseEntitySettingObject5() (v DestinationTypesResponseEntitySettingObject5) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u DestinationTypesResponseEntitySettingUnion) RawJSON() string { return u.JSON.raw }

func (r *DestinationTypesResponseEntitySettingUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// DestinationTypesResponseEntitySettingUnionDefaultValue is an implicit subunion
// of [DestinationTypesResponseEntitySettingUnion].
// DestinationTypesResponseEntitySettingUnionDefaultValue provides convenient
// access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [DestinationTypesResponseEntitySettingUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfBool]
type DestinationTypesResponseEntitySettingUnionDefaultValue struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	JSON   struct {
		OfString respjson.Field
		OfBool   respjson.Field
		raw      string
	} `json:"-"`
}

func (r *DestinationTypesResponseEntitySettingUnionDefaultValue) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DestinationTypesResponseEntitySettingObject struct {
	Key string `json:"key" api:"required"`
	// Informational display message only. Do not send this key in POST or PATCH
	// settings.
	Label string `json:"label" api:"required"`
	// Any of "Alert".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Key         respjson.Field
		Label       respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r DestinationTypesResponseEntitySettingObject) RawJSON() string { return r.JSON.raw }
func (r *DestinationTypesResponseEntitySettingObject) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DestinationTypesResponseEntitySettingObject2 struct {
	Key     string                                               `json:"key" api:"required"`
	Label   string                                               `json:"label" api:"required"`
	Options []DestinationTypesResponseEntitySettingObject2Option `json:"options" api:"required"`
	// Any of "Select".
	Type         string `json:"type" api:"required"`
	DefaultValue string `json:"defaultValue" api:"nullable"`
	Required     bool   `json:"required" api:"nullable"`
	Sublabel     string `json:"sublabel" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Key          respjson.Field
		Label        respjson.Field
		Options      respjson.Field
		Type         respjson.Field
		DefaultValue respjson.Field
		Required     respjson.Field
		Sublabel     respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r DestinationTypesResponseEntitySettingObject2) RawJSON() string { return r.JSON.raw }
func (r *DestinationTypesResponseEntitySettingObject2) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DestinationTypesResponseEntitySettingObject2Option struct {
	Label string `json:"label" api:"required"`
	Value string `json:"value" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Label       respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r DestinationTypesResponseEntitySettingObject2Option) RawJSON() string { return r.JSON.raw }
func (r *DestinationTypesResponseEntitySettingObject2Option) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DestinationTypesResponseEntitySettingObject3 struct {
	Key   string `json:"key" api:"required"`
	Label string `json:"label" api:"required"`
	// Any of "Switch".
	Type         string `json:"type" api:"required"`
	DefaultValue bool   `json:"defaultValue" api:"nullable"`
	Required     bool   `json:"required" api:"nullable"`
	Sublabel     string `json:"sublabel" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Key          respjson.Field
		Label        respjson.Field
		Type         respjson.Field
		DefaultValue respjson.Field
		Required     respjson.Field
		Sublabel     respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r DestinationTypesResponseEntitySettingObject3) RawJSON() string { return r.JSON.raw }
func (r *DestinationTypesResponseEntitySettingObject3) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DestinationTypesResponseEntitySettingObject4 struct {
	Key   string `json:"key" api:"required"`
	Label string `json:"label" api:"required"`
	// Any of "GenericOauth".
	Type     string `json:"type" api:"required"`
	Sublabel string `json:"sublabel" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Key         respjson.Field
		Label       respjson.Field
		Type        respjson.Field
		Sublabel    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r DestinationTypesResponseEntitySettingObject4) RawJSON() string { return r.JSON.raw }
func (r *DestinationTypesResponseEntitySettingObject4) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DestinationTypesResponseEntitySettingObject5 struct {
	Key         string `json:"key" api:"required"`
	Label       string `json:"label" api:"required"`
	Placeholder string `json:"placeholder" api:"required"`
	// Any of "Text", "Secret".
	Type     DestinationTypesResponseEntitySettingObject5Type `json:"type" api:"required"`
	Required bool                                             `json:"required" api:"nullable"`
	Sublabel string                                           `json:"sublabel" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Key         respjson.Field
		Label       respjson.Field
		Placeholder respjson.Field
		Type        respjson.Field
		Required    respjson.Field
		Sublabel    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r DestinationTypesResponseEntitySettingObject5) RawJSON() string { return r.JSON.raw }
func (r *DestinationTypesResponseEntitySettingObject5) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DestinationTypesResponseEntitySettingObject5Type string

const (
	DestinationTypesResponseEntitySettingObject5TypeText   DestinationTypesResponseEntitySettingObject5Type = "Text"
	DestinationTypesResponseEntitySettingObject5TypeSecret DestinationTypesResponseEntitySettingObject5Type = "Secret"
)

type DestinationHealthResponse struct {
	FailureCount float64 `json:"failureCount" api:"required"`
	// Dispatches blocked by an account-wide dispatch rule (not a failure).
	GlobalStopCount float64 `json:"globalStopCount" api:"required"`
	// HEALTHY (>=95% of decisive dispatches succeeded), DEGRADED (50-95%), UNHEALTHY
	// (<50%), or NO_DATA (no succeeded/failed dispatches in the window).
	//
	// Any of "DEGRADED", "HEALTHY", "NO_DATA", "UNHEALTHY".
	Status DestinationHealthResponseStatus `json:"status" api:"required"`
	// Dispatches intentionally stopped before send (not a failure).
	StoppedCount float64 `json:"stoppedCount" api:"required"`
	SuccessCount float64 `json:"successCount" api:"required"`
	// All dispatch attempts in the window, including stopped/blocked ones.
	TotalDispatches float64 `json:"totalDispatches" api:"required"`
	// End of the snapshot window (ISO 8601).
	WindowEnd string `json:"windowEnd" api:"required"`
	// Start of the snapshot window (ISO 8601).
	WindowStart string `json:"windowStart" api:"required"`
	// ISO 8601 timestamp of the most recent successful dispatch to this destination
	// within the health window. Null when none succeeded in the window.
	LastDispatchedAt string `json:"lastDispatchedAt" api:"nullable"`
	// successCount / (successCount + failureCount). Null when there were no
	// succeeded/failed dispatches in the window.
	SuccessRate float64 `json:"successRate" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		FailureCount     respjson.Field
		GlobalStopCount  respjson.Field
		Status           respjson.Field
		StoppedCount     respjson.Field
		SuccessCount     respjson.Field
		TotalDispatches  respjson.Field
		WindowEnd        respjson.Field
		WindowStart      respjson.Field
		LastDispatchedAt respjson.Field
		SuccessRate      respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r DestinationHealthResponse) RawJSON() string { return r.JSON.raw }
func (r *DestinationHealthResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// HEALTHY (>=95% of decisive dispatches succeeded), DEGRADED (50-95%), UNHEALTHY
// (<50%), or NO_DATA (no succeeded/failed dispatches in the window).
type DestinationHealthResponseStatus string

const (
	DestinationHealthResponseStatusDegraded  DestinationHealthResponseStatus = "DEGRADED"
	DestinationHealthResponseStatusHealthy   DestinationHealthResponseStatus = "HEALTHY"
	DestinationHealthResponseStatusNoData    DestinationHealthResponseStatus = "NO_DATA"
	DestinationHealthResponseStatusUnhealthy DestinationHealthResponseStatus = "UNHEALTHY"
)

type DestinationListParams struct {
	// Maximum number of destinations to return. Defaults to 25; values below 1 are
	// clamped to 1 and values above 200 are clamped to 200.
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// Opaque pagination cursor from pagination.nextCursor in the previous response. Do
	// not decode or modify it. Malformed cursors return 400 Bad Request.
	Cursor param.Opt[string] `query:"cursor,omitzero" json:"-"`
	// Optional case-insensitive text search matched against destination name, type,
	// ID, and non-secret identifiers such as a pixel ID.
	Search param.Opt[string] `query:"search,omitzero" json:"-"`
	// Optional folder filter: a folder ID lists only the destinations in that folder,
	// and `__unassigned` lists the destinations in no folder. Empty values apply no
	// filter.
	Folder DestinationListParamsFolder `query:"folder,omitzero" json:"-"`
	// Filter destinations by status.
	//
	// Any of "Disabled", "Enabled".
	Status DestinationListParamsStatus `query:"status,omitzero" json:"-"`
	// Filter destinations by destination type.
	//
	// Any of "AWSEventBridge", "AWSKinesis", "AWSLambda", "AWSS3", "AWSSNS",
	// "ActiveCampaignApi", "AdRollCAPI", "Admitad", "AdobeAnalytics", "Affiliatly",
	// "AmazonDSP", "Amplitude", "AppLovin", "ArtsAI", "Attentive", "Audiohook",
	// "AzureBlob", "BasisPostback", "BeeswaxPostback", "BingAds", "BingAdsWeb",
	// "BingRest", "Braze", "BrazeAudience", "ConvertABTestingEvent", "Customerio",
	// "DatabricksWarehouse", "DomoWarehouse", "Everflow", "Facebook",
	// "FacebookAudience", "FloodlightSGTM", "FullContact", "Fullstory", "G4Analytics",
	// "GA4MeasurementProtocol", "GA4ServerProxy", "Google", "GoogleAds360",
	// "GoogleAdsServerContainer", "GoogleAudience", "GoogleBigQuery",
	// "GoogleBigQueryWarehouse", "GoogleDataManagerEventIngest", "GooglePubSub",
	// "GoogleStorage", "GravityCAPI", "GrowthChannel", "HTTPCustomRequest",
	// "HTTPDestination", "Hubspot", "IHeartMediaMagellan", "Impact", "Iterable",
	// "Katalys", "Klaviyo", "LeadSquared", "LinkedInAdsCAPI", "LiveIntent",
	// "LiveRampWarehouse", "MNTN", "MNTNAudience", "Mailchimp", "MailchimpAudience",
	// "MicrosoftAdsAudience", "MicrosoftCAPI", "Mixpanel", "NextdoorAds", "OpenAIAds",
	// "OursSyntheticData", "Outbrain", "Partnerize", "Pinterest", "Plausible",
	// "Podscribe", "PostHog", "QuantcastCAPI", "QuoraAds", "Reddit", "RedditCapiV3",
	// "Renshu", "Rokt", "RokuCAPI", "SnapchatAdsCapi", "Spotify", "StackAdaptAPI",
	// "Taboola", "Tatari", "TatariCAPI", "TheTradeDesk", "TikTok", "Trybe",
	// "UniversalAds", "VWO", "Viant", "ViantCAPI", "Vibe", "VibeAudience", "Woopra",
	// "Workflow", "XAds", "XAdsV2", "YelpCAPI", "Zendesk", "ZohoCRM", "ZoomInfo".
	Type DestinationListParamsType `query:"type,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [DestinationListParams]'s query parameters as `url.Values`.
func (r DestinationListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Optional folder filter: a folder ID lists only the destinations in that folder,
// and `__unassigned` lists the destinations in no folder. Empty values apply no
// filter.
type DestinationListParamsFolder string

const (
	DestinationListParamsFolder_Unassigned DestinationListParamsFolder = "__unassigned"
	DestinationListParamsFolderEmpty       DestinationListParamsFolder = ""
)

// Filter destinations by status.
type DestinationListParamsStatus string

const (
	DestinationListParamsStatusDisabled DestinationListParamsStatus = "Disabled"
	DestinationListParamsStatusEnabled  DestinationListParamsStatus = "Enabled"
)

// Filter destinations by destination type.
type DestinationListParamsType string

const (
	DestinationListParamsTypeAwsEventBridge               DestinationListParamsType = "AWSEventBridge"
	DestinationListParamsTypeAwsKinesis                   DestinationListParamsType = "AWSKinesis"
	DestinationListParamsTypeAwsLambda                    DestinationListParamsType = "AWSLambda"
	DestinationListParamsTypeAwss3                        DestinationListParamsType = "AWSS3"
	DestinationListParamsTypeAwssns                       DestinationListParamsType = "AWSSNS"
	DestinationListParamsTypeActiveCampaignAPI            DestinationListParamsType = "ActiveCampaignApi"
	DestinationListParamsTypeAdRollCapi                   DestinationListParamsType = "AdRollCAPI"
	DestinationListParamsTypeAdmitad                      DestinationListParamsType = "Admitad"
	DestinationListParamsTypeAdobeAnalytics               DestinationListParamsType = "AdobeAnalytics"
	DestinationListParamsTypeAffiliatly                   DestinationListParamsType = "Affiliatly"
	DestinationListParamsTypeAmazonDsp                    DestinationListParamsType = "AmazonDSP"
	DestinationListParamsTypeAmplitude                    DestinationListParamsType = "Amplitude"
	DestinationListParamsTypeAppLovin                     DestinationListParamsType = "AppLovin"
	DestinationListParamsTypeArtsAI                       DestinationListParamsType = "ArtsAI"
	DestinationListParamsTypeAttentive                    DestinationListParamsType = "Attentive"
	DestinationListParamsTypeAudiohook                    DestinationListParamsType = "Audiohook"
	DestinationListParamsTypeAzureBlob                    DestinationListParamsType = "AzureBlob"
	DestinationListParamsTypeBasisPostback                DestinationListParamsType = "BasisPostback"
	DestinationListParamsTypeBeeswaxPostback              DestinationListParamsType = "BeeswaxPostback"
	DestinationListParamsTypeBingAds                      DestinationListParamsType = "BingAds"
	DestinationListParamsTypeBingAdsWeb                   DestinationListParamsType = "BingAdsWeb"
	DestinationListParamsTypeBingRest                     DestinationListParamsType = "BingRest"
	DestinationListParamsTypeBraze                        DestinationListParamsType = "Braze"
	DestinationListParamsTypeBrazeAudience                DestinationListParamsType = "BrazeAudience"
	DestinationListParamsTypeConvertAbTestingEvent        DestinationListParamsType = "ConvertABTestingEvent"
	DestinationListParamsTypeCustomerio                   DestinationListParamsType = "Customerio"
	DestinationListParamsTypeDatabricksWarehouse          DestinationListParamsType = "DatabricksWarehouse"
	DestinationListParamsTypeDomoWarehouse                DestinationListParamsType = "DomoWarehouse"
	DestinationListParamsTypeEverflow                     DestinationListParamsType = "Everflow"
	DestinationListParamsTypeFacebook                     DestinationListParamsType = "Facebook"
	DestinationListParamsTypeFacebookAudience             DestinationListParamsType = "FacebookAudience"
	DestinationListParamsTypeFloodlightSgtm               DestinationListParamsType = "FloodlightSGTM"
	DestinationListParamsTypeFullContact                  DestinationListParamsType = "FullContact"
	DestinationListParamsTypeFullstory                    DestinationListParamsType = "Fullstory"
	DestinationListParamsTypeG4Analytics                  DestinationListParamsType = "G4Analytics"
	DestinationListParamsTypeGa4MeasurementProtocol       DestinationListParamsType = "GA4MeasurementProtocol"
	DestinationListParamsTypeGa4ServerProxy               DestinationListParamsType = "GA4ServerProxy"
	DestinationListParamsTypeGoogle                       DestinationListParamsType = "Google"
	DestinationListParamsTypeGoogleAds360                 DestinationListParamsType = "GoogleAds360"
	DestinationListParamsTypeGoogleAdsServerContainer     DestinationListParamsType = "GoogleAdsServerContainer"
	DestinationListParamsTypeGoogleAudience               DestinationListParamsType = "GoogleAudience"
	DestinationListParamsTypeGoogleBigQuery               DestinationListParamsType = "GoogleBigQuery"
	DestinationListParamsTypeGoogleBigQueryWarehouse      DestinationListParamsType = "GoogleBigQueryWarehouse"
	DestinationListParamsTypeGoogleDataManagerEventIngest DestinationListParamsType = "GoogleDataManagerEventIngest"
	DestinationListParamsTypeGooglePubSub                 DestinationListParamsType = "GooglePubSub"
	DestinationListParamsTypeGoogleStorage                DestinationListParamsType = "GoogleStorage"
	DestinationListParamsTypeGravityCapi                  DestinationListParamsType = "GravityCAPI"
	DestinationListParamsTypeGrowthChannel                DestinationListParamsType = "GrowthChannel"
	DestinationListParamsTypeHTTPCustomRequest            DestinationListParamsType = "HTTPCustomRequest"
	DestinationListParamsTypeHTTPDestination              DestinationListParamsType = "HTTPDestination"
	DestinationListParamsTypeHubspot                      DestinationListParamsType = "Hubspot"
	DestinationListParamsTypeIHeartMediaMagellan          DestinationListParamsType = "IHeartMediaMagellan"
	DestinationListParamsTypeImpact                       DestinationListParamsType = "Impact"
	DestinationListParamsTypeIterable                     DestinationListParamsType = "Iterable"
	DestinationListParamsTypeKatalys                      DestinationListParamsType = "Katalys"
	DestinationListParamsTypeKlaviyo                      DestinationListParamsType = "Klaviyo"
	DestinationListParamsTypeLeadSquared                  DestinationListParamsType = "LeadSquared"
	DestinationListParamsTypeLinkedInAdsCapi              DestinationListParamsType = "LinkedInAdsCAPI"
	DestinationListParamsTypeLiveIntent                   DestinationListParamsType = "LiveIntent"
	DestinationListParamsTypeLiveRampWarehouse            DestinationListParamsType = "LiveRampWarehouse"
	DestinationListParamsTypeMntn                         DestinationListParamsType = "MNTN"
	DestinationListParamsTypeMntnAudience                 DestinationListParamsType = "MNTNAudience"
	DestinationListParamsTypeMailchimp                    DestinationListParamsType = "Mailchimp"
	DestinationListParamsTypeMailchimpAudience            DestinationListParamsType = "MailchimpAudience"
	DestinationListParamsTypeMicrosoftAdsAudience         DestinationListParamsType = "MicrosoftAdsAudience"
	DestinationListParamsTypeMicrosoftCapi                DestinationListParamsType = "MicrosoftCAPI"
	DestinationListParamsTypeMixpanel                     DestinationListParamsType = "Mixpanel"
	DestinationListParamsTypeNextdoorAds                  DestinationListParamsType = "NextdoorAds"
	DestinationListParamsTypeOpenAIAds                    DestinationListParamsType = "OpenAIAds"
	DestinationListParamsTypeOursSyntheticData            DestinationListParamsType = "OursSyntheticData"
	DestinationListParamsTypeOutbrain                     DestinationListParamsType = "Outbrain"
	DestinationListParamsTypePartnerize                   DestinationListParamsType = "Partnerize"
	DestinationListParamsTypePinterest                    DestinationListParamsType = "Pinterest"
	DestinationListParamsTypePlausible                    DestinationListParamsType = "Plausible"
	DestinationListParamsTypePodscribe                    DestinationListParamsType = "Podscribe"
	DestinationListParamsTypePostHog                      DestinationListParamsType = "PostHog"
	DestinationListParamsTypeQuantcastCapi                DestinationListParamsType = "QuantcastCAPI"
	DestinationListParamsTypeQuoraAds                     DestinationListParamsType = "QuoraAds"
	DestinationListParamsTypeReddit                       DestinationListParamsType = "Reddit"
	DestinationListParamsTypeRedditCapiV3                 DestinationListParamsType = "RedditCapiV3"
	DestinationListParamsTypeRenshu                       DestinationListParamsType = "Renshu"
	DestinationListParamsTypeRokt                         DestinationListParamsType = "Rokt"
	DestinationListParamsTypeRokuCapi                     DestinationListParamsType = "RokuCAPI"
	DestinationListParamsTypeSnapchatAdsCapi              DestinationListParamsType = "SnapchatAdsCapi"
	DestinationListParamsTypeSpotify                      DestinationListParamsType = "Spotify"
	DestinationListParamsTypeStackAdaptAPI                DestinationListParamsType = "StackAdaptAPI"
	DestinationListParamsTypeTaboola                      DestinationListParamsType = "Taboola"
	DestinationListParamsTypeTatari                       DestinationListParamsType = "Tatari"
	DestinationListParamsTypeTatariCapi                   DestinationListParamsType = "TatariCAPI"
	DestinationListParamsTypeTheTradeDesk                 DestinationListParamsType = "TheTradeDesk"
	DestinationListParamsTypeTikTok                       DestinationListParamsType = "TikTok"
	DestinationListParamsTypeTrybe                        DestinationListParamsType = "Trybe"
	DestinationListParamsTypeUniversalAds                 DestinationListParamsType = "UniversalAds"
	DestinationListParamsTypeVwo                          DestinationListParamsType = "VWO"
	DestinationListParamsTypeViant                        DestinationListParamsType = "Viant"
	DestinationListParamsTypeViantCapi                    DestinationListParamsType = "ViantCAPI"
	DestinationListParamsTypeVibe                         DestinationListParamsType = "Vibe"
	DestinationListParamsTypeVibeAudience                 DestinationListParamsType = "VibeAudience"
	DestinationListParamsTypeWoopra                       DestinationListParamsType = "Woopra"
	DestinationListParamsTypeWorkflow                     DestinationListParamsType = "Workflow"
	DestinationListParamsTypeXAds                         DestinationListParamsType = "XAds"
	DestinationListParamsTypeXAdsV2                       DestinationListParamsType = "XAdsV2"
	DestinationListParamsTypeYelpCapi                     DestinationListParamsType = "YelpCAPI"
	DestinationListParamsTypeZendesk                      DestinationListParamsType = "Zendesk"
	DestinationListParamsTypeZohoCRM                      DestinationListParamsType = "ZohoCRM"
	DestinationListParamsTypeZoomInfo                     DestinationListParamsType = "ZoomInfo"
)

type DestinationNewParams struct {
	// Event-dispatch destination type to create. Discover valid types and their
	// settings via GET /rest/v1/destinations/types. Warehouse, cloud-storage, and
	// audience-sync destination types may appear on read responses but are not
	// creatable through POST. Audience destinations receive audience membership from
	// Audience Builder on a daily schedule and are configured in the dashboard.
	//
	// Any of "Audiohook", "BasisPostback", "Outbrain", "OursSyntheticData",
	// "FullContact", "ZoomInfo", "TheTradeDesk", "Braze", "LiveIntent",
	// "ConvertABTestingEvent", "Customerio", "BingAds", "BingRest", "BingAdsWeb",
	// "MicrosoftCAPI", "HTTPDestination", "Woopra", "HTTPCustomRequest", "Google",
	// "GoogleAdsServerContainer", "G4Analytics", "GA4ServerProxy",
	// "GA4MeasurementProtocol", "GoogleAds360", "Facebook", "Mixpanel", "Amplitude",
	// "TikTok", "Reddit", "RedditCapiV3", "Podscribe", "Pinterest", "Mailchimp",
	// "AWSKinesis", "AWSEventBridge", "AWSLambda", "AWSSNS", "GooglePubSub",
	// "LinkedInAdsCAPI", "ActiveCampaignApi", "StackAdaptAPI", "Hubspot", "Klaviyo",
	// "XAds", "XAdsV2", "QuoraAds", "SnapchatAdsCapi", "Partnerize", "NextdoorAds",
	// "Tatari", "TatariCAPI", "Viant", "ViantCAPI", "Impact", "Spotify", "Taboola",
	// "AmazonDSP", "AppLovin", "IHeartMediaMagellan", "Vibe",
	// "GoogleDataManagerEventIngest", "Zendesk", "Iterable", "ArtsAI",
	// "QuantcastCAPI", "FloodlightSGTM", "VWO", "Attentive", "Admitad", "Plausible",
	// "PostHog", "RokuCAPI", "Everflow", "BeeswaxPostback", "AdobeAnalytics",
	// "UniversalAds", "OpenAIAds", "YelpCAPI", "AdRollCAPI", "MNTN", "ZohoCRM",
	// "Rokt", "Fullstory", "GravityCAPI", "LeadSquared", "Trybe", "Affiliatly",
	// "Katalys", "GrowthChannel", "Renshu".
	Type DestinationNewParamsType `json:"type,omitzero" api:"required"`
	// Human-readable label shown in dashboards. Defaults to the type name when
	// omitted.
	Name param.Opt[string] `json:"name,omitzero"`
	// Restrict dispatch to these source IDs. Omit on create or send `null` to accept
	// every source. Unknown or other-account source IDs are dropped and duplicates are
	// removed. An empty list, including one left after filtering, receives events from
	// no source.
	LimitedToSourceIDs []string `json:"limitedToSourceIds,omitzero" format:"uuid"`
	// Per-type configuration keys and values. Call GET /rest/v1/destinations/types to
	// discover valid keys. On PATCH, omitted keys are preserved and `null` clears a
	// specific setting.
	Settings map[string]DestinationNewParamsSettingUnion `json:"settings,omitzero"`
	// Initial status. Omit or send `null` for `Disabled`; send `Enabled` to create
	// active.
	//
	// Any of "Enabled", "Disabled".
	Status DestinationNewParamsStatus `json:"status,omitzero"`
	paramObj
}

func (r DestinationNewParams) MarshalJSON() (data []byte, err error) {
	type shadow DestinationNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *DestinationNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Event-dispatch destination type to create. Discover valid types and their
// settings via GET /rest/v1/destinations/types. Warehouse, cloud-storage, and
// audience-sync destination types may appear on read responses but are not
// creatable through POST. Audience destinations receive audience membership from
// Audience Builder on a daily schedule and are configured in the dashboard.
type DestinationNewParamsType string

const (
	DestinationNewParamsTypeAudiohook                    DestinationNewParamsType = "Audiohook"
	DestinationNewParamsTypeBasisPostback                DestinationNewParamsType = "BasisPostback"
	DestinationNewParamsTypeOutbrain                     DestinationNewParamsType = "Outbrain"
	DestinationNewParamsTypeOursSyntheticData            DestinationNewParamsType = "OursSyntheticData"
	DestinationNewParamsTypeFullContact                  DestinationNewParamsType = "FullContact"
	DestinationNewParamsTypeZoomInfo                     DestinationNewParamsType = "ZoomInfo"
	DestinationNewParamsTypeTheTradeDesk                 DestinationNewParamsType = "TheTradeDesk"
	DestinationNewParamsTypeBraze                        DestinationNewParamsType = "Braze"
	DestinationNewParamsTypeLiveIntent                   DestinationNewParamsType = "LiveIntent"
	DestinationNewParamsTypeConvertAbTestingEvent        DestinationNewParamsType = "ConvertABTestingEvent"
	DestinationNewParamsTypeCustomerio                   DestinationNewParamsType = "Customerio"
	DestinationNewParamsTypeBingAds                      DestinationNewParamsType = "BingAds"
	DestinationNewParamsTypeBingRest                     DestinationNewParamsType = "BingRest"
	DestinationNewParamsTypeBingAdsWeb                   DestinationNewParamsType = "BingAdsWeb"
	DestinationNewParamsTypeMicrosoftCapi                DestinationNewParamsType = "MicrosoftCAPI"
	DestinationNewParamsTypeHTTPDestination              DestinationNewParamsType = "HTTPDestination"
	DestinationNewParamsTypeWoopra                       DestinationNewParamsType = "Woopra"
	DestinationNewParamsTypeHTTPCustomRequest            DestinationNewParamsType = "HTTPCustomRequest"
	DestinationNewParamsTypeGoogle                       DestinationNewParamsType = "Google"
	DestinationNewParamsTypeGoogleAdsServerContainer     DestinationNewParamsType = "GoogleAdsServerContainer"
	DestinationNewParamsTypeG4Analytics                  DestinationNewParamsType = "G4Analytics"
	DestinationNewParamsTypeGa4ServerProxy               DestinationNewParamsType = "GA4ServerProxy"
	DestinationNewParamsTypeGa4MeasurementProtocol       DestinationNewParamsType = "GA4MeasurementProtocol"
	DestinationNewParamsTypeGoogleAds360                 DestinationNewParamsType = "GoogleAds360"
	DestinationNewParamsTypeFacebook                     DestinationNewParamsType = "Facebook"
	DestinationNewParamsTypeMixpanel                     DestinationNewParamsType = "Mixpanel"
	DestinationNewParamsTypeAmplitude                    DestinationNewParamsType = "Amplitude"
	DestinationNewParamsTypeTikTok                       DestinationNewParamsType = "TikTok"
	DestinationNewParamsTypeReddit                       DestinationNewParamsType = "Reddit"
	DestinationNewParamsTypeRedditCapiV3                 DestinationNewParamsType = "RedditCapiV3"
	DestinationNewParamsTypePodscribe                    DestinationNewParamsType = "Podscribe"
	DestinationNewParamsTypePinterest                    DestinationNewParamsType = "Pinterest"
	DestinationNewParamsTypeMailchimp                    DestinationNewParamsType = "Mailchimp"
	DestinationNewParamsTypeAwsKinesis                   DestinationNewParamsType = "AWSKinesis"
	DestinationNewParamsTypeAwsEventBridge               DestinationNewParamsType = "AWSEventBridge"
	DestinationNewParamsTypeAwsLambda                    DestinationNewParamsType = "AWSLambda"
	DestinationNewParamsTypeAwssns                       DestinationNewParamsType = "AWSSNS"
	DestinationNewParamsTypeGooglePubSub                 DestinationNewParamsType = "GooglePubSub"
	DestinationNewParamsTypeLinkedInAdsCapi              DestinationNewParamsType = "LinkedInAdsCAPI"
	DestinationNewParamsTypeActiveCampaignAPI            DestinationNewParamsType = "ActiveCampaignApi"
	DestinationNewParamsTypeStackAdaptAPI                DestinationNewParamsType = "StackAdaptAPI"
	DestinationNewParamsTypeHubspot                      DestinationNewParamsType = "Hubspot"
	DestinationNewParamsTypeKlaviyo                      DestinationNewParamsType = "Klaviyo"
	DestinationNewParamsTypeXAds                         DestinationNewParamsType = "XAds"
	DestinationNewParamsTypeXAdsV2                       DestinationNewParamsType = "XAdsV2"
	DestinationNewParamsTypeQuoraAds                     DestinationNewParamsType = "QuoraAds"
	DestinationNewParamsTypeSnapchatAdsCapi              DestinationNewParamsType = "SnapchatAdsCapi"
	DestinationNewParamsTypePartnerize                   DestinationNewParamsType = "Partnerize"
	DestinationNewParamsTypeNextdoorAds                  DestinationNewParamsType = "NextdoorAds"
	DestinationNewParamsTypeTatari                       DestinationNewParamsType = "Tatari"
	DestinationNewParamsTypeTatariCapi                   DestinationNewParamsType = "TatariCAPI"
	DestinationNewParamsTypeViant                        DestinationNewParamsType = "Viant"
	DestinationNewParamsTypeViantCapi                    DestinationNewParamsType = "ViantCAPI"
	DestinationNewParamsTypeImpact                       DestinationNewParamsType = "Impact"
	DestinationNewParamsTypeSpotify                      DestinationNewParamsType = "Spotify"
	DestinationNewParamsTypeTaboola                      DestinationNewParamsType = "Taboola"
	DestinationNewParamsTypeAmazonDsp                    DestinationNewParamsType = "AmazonDSP"
	DestinationNewParamsTypeAppLovin                     DestinationNewParamsType = "AppLovin"
	DestinationNewParamsTypeIHeartMediaMagellan          DestinationNewParamsType = "IHeartMediaMagellan"
	DestinationNewParamsTypeVibe                         DestinationNewParamsType = "Vibe"
	DestinationNewParamsTypeGoogleDataManagerEventIngest DestinationNewParamsType = "GoogleDataManagerEventIngest"
	DestinationNewParamsTypeZendesk                      DestinationNewParamsType = "Zendesk"
	DestinationNewParamsTypeIterable                     DestinationNewParamsType = "Iterable"
	DestinationNewParamsTypeArtsAI                       DestinationNewParamsType = "ArtsAI"
	DestinationNewParamsTypeQuantcastCapi                DestinationNewParamsType = "QuantcastCAPI"
	DestinationNewParamsTypeFloodlightSgtm               DestinationNewParamsType = "FloodlightSGTM"
	DestinationNewParamsTypeVwo                          DestinationNewParamsType = "VWO"
	DestinationNewParamsTypeAttentive                    DestinationNewParamsType = "Attentive"
	DestinationNewParamsTypeAdmitad                      DestinationNewParamsType = "Admitad"
	DestinationNewParamsTypePlausible                    DestinationNewParamsType = "Plausible"
	DestinationNewParamsTypePostHog                      DestinationNewParamsType = "PostHog"
	DestinationNewParamsTypeRokuCapi                     DestinationNewParamsType = "RokuCAPI"
	DestinationNewParamsTypeEverflow                     DestinationNewParamsType = "Everflow"
	DestinationNewParamsTypeBeeswaxPostback              DestinationNewParamsType = "BeeswaxPostback"
	DestinationNewParamsTypeAdobeAnalytics               DestinationNewParamsType = "AdobeAnalytics"
	DestinationNewParamsTypeUniversalAds                 DestinationNewParamsType = "UniversalAds"
	DestinationNewParamsTypeOpenAIAds                    DestinationNewParamsType = "OpenAIAds"
	DestinationNewParamsTypeYelpCapi                     DestinationNewParamsType = "YelpCAPI"
	DestinationNewParamsTypeAdRollCapi                   DestinationNewParamsType = "AdRollCAPI"
	DestinationNewParamsTypeMntn                         DestinationNewParamsType = "MNTN"
	DestinationNewParamsTypeZohoCRM                      DestinationNewParamsType = "ZohoCRM"
	DestinationNewParamsTypeRokt                         DestinationNewParamsType = "Rokt"
	DestinationNewParamsTypeFullstory                    DestinationNewParamsType = "Fullstory"
	DestinationNewParamsTypeGravityCapi                  DestinationNewParamsType = "GravityCAPI"
	DestinationNewParamsTypeLeadSquared                  DestinationNewParamsType = "LeadSquared"
	DestinationNewParamsTypeTrybe                        DestinationNewParamsType = "Trybe"
	DestinationNewParamsTypeAffiliatly                   DestinationNewParamsType = "Affiliatly"
	DestinationNewParamsTypeKatalys                      DestinationNewParamsType = "Katalys"
	DestinationNewParamsTypeGrowthChannel                DestinationNewParamsType = "GrowthChannel"
	DestinationNewParamsTypeRenshu                       DestinationNewParamsType = "Renshu"
)

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type DestinationNewParamsSettingUnion struct {
	OfString param.Opt[string]  `json:",omitzero,inline"`
	OfFloat  param.Opt[float64] `json:",omitzero,inline"`
	OfBool   param.Opt[bool]    `json:",omitzero,inline"`
	paramUnion
}

func (u DestinationNewParamsSettingUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfString, u.OfFloat, u.OfBool)
}
func (u *DestinationNewParamsSettingUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Initial status. Omit or send `null` for `Disabled`; send `Enabled` to create
// active.
type DestinationNewParamsStatus string

const (
	DestinationNewParamsStatusEnabled  DestinationNewParamsStatus = "Enabled"
	DestinationNewParamsStatusDisabled DestinationNewParamsStatus = "Disabled"
)

type DestinationUpdateParams struct {
	// Optional salt used when hashing PII fields before dispatch.
	HashingSalt param.Opt[string] `json:"hashingSalt,omitzero"`
	// Updated human-readable label.
	Name param.Opt[string] `json:"name,omitzero"`
	// Restrict dispatch to these source IDs. Omit on create or send `null` to accept
	// every source. Unknown or other-account source IDs are dropped and duplicates are
	// removed. An empty list, including one left after filtering, receives events from
	// no source.
	LimitedToSourceIDs []string `json:"limitedToSourceIds,omitzero" format:"uuid"`
	// Per-type configuration keys and values. Call GET /rest/v1/destinations/types to
	// discover valid keys. On PATCH, omitted keys are preserved and `null` clears a
	// specific setting.
	Settings map[string]DestinationUpdateParamsSettingUnion `json:"settings,omitzero"`
	// Set `Enabled` to resume dispatch or `Disabled` to pause. Omit or send `null` to
	// keep the current status.
	//
	// Any of "Enabled", "Disabled".
	Status DestinationUpdateParamsStatus `json:"status,omitzero"`
	paramObj
}

func (r DestinationUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow DestinationUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *DestinationUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type DestinationUpdateParamsSettingUnion struct {
	OfString param.Opt[string]  `json:",omitzero,inline"`
	OfFloat  param.Opt[float64] `json:",omitzero,inline"`
	OfBool   param.Opt[bool]    `json:",omitzero,inline"`
	paramUnion
}

func (u DestinationUpdateParamsSettingUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfString, u.OfFloat, u.OfBool)
}
func (u *DestinationUpdateParamsSettingUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Set `Enabled` to resume dispatch or `Disabled` to pause. Omit or send `null` to
// keep the current status.
type DestinationUpdateParamsStatus string

const (
	DestinationUpdateParamsStatusEnabled  DestinationUpdateParamsStatus = "Enabled"
	DestinationUpdateParamsStatusDisabled DestinationUpdateParamsStatus = "Disabled"
)

type DestinationCloneParams struct {
	// Copy allowed event associations. Defaults to true. Cross-type clones always copy
	// allowed events and supported event renames, regardless of this value.
	IncludeAllowedEvents param.Opt[bool] `json:"includeAllowedEvents,omitzero"`
	// Copy the source mappings. Defaults to true for same-type clones. Cross-type
	// clones create the target default mapping and copy supported event renames only,
	// regardless of this value.
	IncludeMappings param.Opt[bool] `json:"includeMappings,omitzero"`
	// Copy source settings. Defaults to true for same-type clones. Cross-type clones
	// never copy settings or credentials, regardless of this value.
	IncludeSettings param.Opt[bool] `json:"includeSettings,omitzero"`
	// Type for the cloned destination. Omit to keep the source type. Call GET
	// /rest/v1/destinations/types to discover supported types. Cross-type clones
	// require organization access and a type that supports event dispatch.
	//
	// Any of "Audiohook", "BasisPostback", "Outbrain", "OursSyntheticData",
	// "FullContact", "ZoomInfo", "TheTradeDesk", "Braze", "LiveIntent",
	// "ConvertABTestingEvent", "Customerio", "BingAds", "BingRest", "BingAdsWeb",
	// "MicrosoftCAPI", "HTTPDestination", "Woopra", "HTTPCustomRequest", "Google",
	// "GoogleAdsServerContainer", "G4Analytics", "GA4ServerProxy",
	// "GA4MeasurementProtocol", "GoogleAds360", "Facebook", "Mixpanel", "Amplitude",
	// "TikTok", "Reddit", "RedditCapiV3", "Podscribe", "Pinterest", "Mailchimp",
	// "AWSKinesis", "AWSEventBridge", "AWSLambda", "AWSSNS", "GooglePubSub",
	// "LinkedInAdsCAPI", "ActiveCampaignApi", "StackAdaptAPI", "Hubspot", "Klaviyo",
	// "XAds", "XAdsV2", "QuoraAds", "SnapchatAdsCapi", "Partnerize", "NextdoorAds",
	// "Tatari", "TatariCAPI", "Viant", "ViantCAPI", "Impact", "Spotify", "Taboola",
	// "AmazonDSP", "AppLovin", "IHeartMediaMagellan", "Vibe",
	// "GoogleDataManagerEventIngest", "Zendesk", "Iterable", "ArtsAI",
	// "QuantcastCAPI", "FloodlightSGTM", "VWO", "Attentive", "Admitad", "Plausible",
	// "PostHog", "RokuCAPI", "Everflow", "BeeswaxPostback", "AdobeAnalytics",
	// "UniversalAds", "OpenAIAds", "YelpCAPI", "AdRollCAPI", "MNTN", "ZohoCRM",
	// "Rokt", "Fullstory", "GravityCAPI", "LeadSquared", "Trybe", "Affiliatly",
	// "Katalys", "GrowthChannel", "Renshu".
	DestinationType DestinationCloneParamsDestinationType `json:"destinationType,omitzero"`
	paramObj
}

func (r DestinationCloneParams) MarshalJSON() (data []byte, err error) {
	type shadow DestinationCloneParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *DestinationCloneParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Type for the cloned destination. Omit to keep the source type. Call GET
// /rest/v1/destinations/types to discover supported types. Cross-type clones
// require organization access and a type that supports event dispatch.
type DestinationCloneParamsDestinationType string

const (
	DestinationCloneParamsDestinationTypeAudiohook                    DestinationCloneParamsDestinationType = "Audiohook"
	DestinationCloneParamsDestinationTypeBasisPostback                DestinationCloneParamsDestinationType = "BasisPostback"
	DestinationCloneParamsDestinationTypeOutbrain                     DestinationCloneParamsDestinationType = "Outbrain"
	DestinationCloneParamsDestinationTypeOursSyntheticData            DestinationCloneParamsDestinationType = "OursSyntheticData"
	DestinationCloneParamsDestinationTypeFullContact                  DestinationCloneParamsDestinationType = "FullContact"
	DestinationCloneParamsDestinationTypeZoomInfo                     DestinationCloneParamsDestinationType = "ZoomInfo"
	DestinationCloneParamsDestinationTypeTheTradeDesk                 DestinationCloneParamsDestinationType = "TheTradeDesk"
	DestinationCloneParamsDestinationTypeBraze                        DestinationCloneParamsDestinationType = "Braze"
	DestinationCloneParamsDestinationTypeLiveIntent                   DestinationCloneParamsDestinationType = "LiveIntent"
	DestinationCloneParamsDestinationTypeConvertAbTestingEvent        DestinationCloneParamsDestinationType = "ConvertABTestingEvent"
	DestinationCloneParamsDestinationTypeCustomerio                   DestinationCloneParamsDestinationType = "Customerio"
	DestinationCloneParamsDestinationTypeBingAds                      DestinationCloneParamsDestinationType = "BingAds"
	DestinationCloneParamsDestinationTypeBingRest                     DestinationCloneParamsDestinationType = "BingRest"
	DestinationCloneParamsDestinationTypeBingAdsWeb                   DestinationCloneParamsDestinationType = "BingAdsWeb"
	DestinationCloneParamsDestinationTypeMicrosoftCapi                DestinationCloneParamsDestinationType = "MicrosoftCAPI"
	DestinationCloneParamsDestinationTypeHTTPDestination              DestinationCloneParamsDestinationType = "HTTPDestination"
	DestinationCloneParamsDestinationTypeWoopra                       DestinationCloneParamsDestinationType = "Woopra"
	DestinationCloneParamsDestinationTypeHTTPCustomRequest            DestinationCloneParamsDestinationType = "HTTPCustomRequest"
	DestinationCloneParamsDestinationTypeGoogle                       DestinationCloneParamsDestinationType = "Google"
	DestinationCloneParamsDestinationTypeGoogleAdsServerContainer     DestinationCloneParamsDestinationType = "GoogleAdsServerContainer"
	DestinationCloneParamsDestinationTypeG4Analytics                  DestinationCloneParamsDestinationType = "G4Analytics"
	DestinationCloneParamsDestinationTypeGa4ServerProxy               DestinationCloneParamsDestinationType = "GA4ServerProxy"
	DestinationCloneParamsDestinationTypeGa4MeasurementProtocol       DestinationCloneParamsDestinationType = "GA4MeasurementProtocol"
	DestinationCloneParamsDestinationTypeGoogleAds360                 DestinationCloneParamsDestinationType = "GoogleAds360"
	DestinationCloneParamsDestinationTypeFacebook                     DestinationCloneParamsDestinationType = "Facebook"
	DestinationCloneParamsDestinationTypeMixpanel                     DestinationCloneParamsDestinationType = "Mixpanel"
	DestinationCloneParamsDestinationTypeAmplitude                    DestinationCloneParamsDestinationType = "Amplitude"
	DestinationCloneParamsDestinationTypeTikTok                       DestinationCloneParamsDestinationType = "TikTok"
	DestinationCloneParamsDestinationTypeReddit                       DestinationCloneParamsDestinationType = "Reddit"
	DestinationCloneParamsDestinationTypeRedditCapiV3                 DestinationCloneParamsDestinationType = "RedditCapiV3"
	DestinationCloneParamsDestinationTypePodscribe                    DestinationCloneParamsDestinationType = "Podscribe"
	DestinationCloneParamsDestinationTypePinterest                    DestinationCloneParamsDestinationType = "Pinterest"
	DestinationCloneParamsDestinationTypeMailchimp                    DestinationCloneParamsDestinationType = "Mailchimp"
	DestinationCloneParamsDestinationTypeAwsKinesis                   DestinationCloneParamsDestinationType = "AWSKinesis"
	DestinationCloneParamsDestinationTypeAwsEventBridge               DestinationCloneParamsDestinationType = "AWSEventBridge"
	DestinationCloneParamsDestinationTypeAwsLambda                    DestinationCloneParamsDestinationType = "AWSLambda"
	DestinationCloneParamsDestinationTypeAwssns                       DestinationCloneParamsDestinationType = "AWSSNS"
	DestinationCloneParamsDestinationTypeGooglePubSub                 DestinationCloneParamsDestinationType = "GooglePubSub"
	DestinationCloneParamsDestinationTypeLinkedInAdsCapi              DestinationCloneParamsDestinationType = "LinkedInAdsCAPI"
	DestinationCloneParamsDestinationTypeActiveCampaignAPI            DestinationCloneParamsDestinationType = "ActiveCampaignApi"
	DestinationCloneParamsDestinationTypeStackAdaptAPI                DestinationCloneParamsDestinationType = "StackAdaptAPI"
	DestinationCloneParamsDestinationTypeHubspot                      DestinationCloneParamsDestinationType = "Hubspot"
	DestinationCloneParamsDestinationTypeKlaviyo                      DestinationCloneParamsDestinationType = "Klaviyo"
	DestinationCloneParamsDestinationTypeXAds                         DestinationCloneParamsDestinationType = "XAds"
	DestinationCloneParamsDestinationTypeXAdsV2                       DestinationCloneParamsDestinationType = "XAdsV2"
	DestinationCloneParamsDestinationTypeQuoraAds                     DestinationCloneParamsDestinationType = "QuoraAds"
	DestinationCloneParamsDestinationTypeSnapchatAdsCapi              DestinationCloneParamsDestinationType = "SnapchatAdsCapi"
	DestinationCloneParamsDestinationTypePartnerize                   DestinationCloneParamsDestinationType = "Partnerize"
	DestinationCloneParamsDestinationTypeNextdoorAds                  DestinationCloneParamsDestinationType = "NextdoorAds"
	DestinationCloneParamsDestinationTypeTatari                       DestinationCloneParamsDestinationType = "Tatari"
	DestinationCloneParamsDestinationTypeTatariCapi                   DestinationCloneParamsDestinationType = "TatariCAPI"
	DestinationCloneParamsDestinationTypeViant                        DestinationCloneParamsDestinationType = "Viant"
	DestinationCloneParamsDestinationTypeViantCapi                    DestinationCloneParamsDestinationType = "ViantCAPI"
	DestinationCloneParamsDestinationTypeImpact                       DestinationCloneParamsDestinationType = "Impact"
	DestinationCloneParamsDestinationTypeSpotify                      DestinationCloneParamsDestinationType = "Spotify"
	DestinationCloneParamsDestinationTypeTaboola                      DestinationCloneParamsDestinationType = "Taboola"
	DestinationCloneParamsDestinationTypeAmazonDsp                    DestinationCloneParamsDestinationType = "AmazonDSP"
	DestinationCloneParamsDestinationTypeAppLovin                     DestinationCloneParamsDestinationType = "AppLovin"
	DestinationCloneParamsDestinationTypeIHeartMediaMagellan          DestinationCloneParamsDestinationType = "IHeartMediaMagellan"
	DestinationCloneParamsDestinationTypeVibe                         DestinationCloneParamsDestinationType = "Vibe"
	DestinationCloneParamsDestinationTypeGoogleDataManagerEventIngest DestinationCloneParamsDestinationType = "GoogleDataManagerEventIngest"
	DestinationCloneParamsDestinationTypeZendesk                      DestinationCloneParamsDestinationType = "Zendesk"
	DestinationCloneParamsDestinationTypeIterable                     DestinationCloneParamsDestinationType = "Iterable"
	DestinationCloneParamsDestinationTypeArtsAI                       DestinationCloneParamsDestinationType = "ArtsAI"
	DestinationCloneParamsDestinationTypeQuantcastCapi                DestinationCloneParamsDestinationType = "QuantcastCAPI"
	DestinationCloneParamsDestinationTypeFloodlightSgtm               DestinationCloneParamsDestinationType = "FloodlightSGTM"
	DestinationCloneParamsDestinationTypeVwo                          DestinationCloneParamsDestinationType = "VWO"
	DestinationCloneParamsDestinationTypeAttentive                    DestinationCloneParamsDestinationType = "Attentive"
	DestinationCloneParamsDestinationTypeAdmitad                      DestinationCloneParamsDestinationType = "Admitad"
	DestinationCloneParamsDestinationTypePlausible                    DestinationCloneParamsDestinationType = "Plausible"
	DestinationCloneParamsDestinationTypePostHog                      DestinationCloneParamsDestinationType = "PostHog"
	DestinationCloneParamsDestinationTypeRokuCapi                     DestinationCloneParamsDestinationType = "RokuCAPI"
	DestinationCloneParamsDestinationTypeEverflow                     DestinationCloneParamsDestinationType = "Everflow"
	DestinationCloneParamsDestinationTypeBeeswaxPostback              DestinationCloneParamsDestinationType = "BeeswaxPostback"
	DestinationCloneParamsDestinationTypeAdobeAnalytics               DestinationCloneParamsDestinationType = "AdobeAnalytics"
	DestinationCloneParamsDestinationTypeUniversalAds                 DestinationCloneParamsDestinationType = "UniversalAds"
	DestinationCloneParamsDestinationTypeOpenAIAds                    DestinationCloneParamsDestinationType = "OpenAIAds"
	DestinationCloneParamsDestinationTypeYelpCapi                     DestinationCloneParamsDestinationType = "YelpCAPI"
	DestinationCloneParamsDestinationTypeAdRollCapi                   DestinationCloneParamsDestinationType = "AdRollCAPI"
	DestinationCloneParamsDestinationTypeMntn                         DestinationCloneParamsDestinationType = "MNTN"
	DestinationCloneParamsDestinationTypeZohoCRM                      DestinationCloneParamsDestinationType = "ZohoCRM"
	DestinationCloneParamsDestinationTypeRokt                         DestinationCloneParamsDestinationType = "Rokt"
	DestinationCloneParamsDestinationTypeFullstory                    DestinationCloneParamsDestinationType = "Fullstory"
	DestinationCloneParamsDestinationTypeGravityCapi                  DestinationCloneParamsDestinationType = "GravityCAPI"
	DestinationCloneParamsDestinationTypeLeadSquared                  DestinationCloneParamsDestinationType = "LeadSquared"
	DestinationCloneParamsDestinationTypeTrybe                        DestinationCloneParamsDestinationType = "Trybe"
	DestinationCloneParamsDestinationTypeAffiliatly                   DestinationCloneParamsDestinationType = "Affiliatly"
	DestinationCloneParamsDestinationTypeKatalys                      DestinationCloneParamsDestinationType = "Katalys"
	DestinationCloneParamsDestinationTypeGrowthChannel                DestinationCloneParamsDestinationType = "GrowthChannel"
	DestinationCloneParamsDestinationTypeRenshu                       DestinationCloneParamsDestinationType = "Renshu"
)
