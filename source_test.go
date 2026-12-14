// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package oursprivacy_test

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/with-ours/platform-sdk-go/v2"
	"github.com/with-ours/platform-sdk-go/v2/internal/testutil"
	"github.com/with-ours/platform-sdk-go/v2/option"
)

func TestSourceListWithOptionalParams(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := oursprivacy.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Sources.List(context.TODO(), oursprivacy.SourceListParams{
		Cursor: oursprivacy.String("cursor"),
		ExcludeShortLinks: oursprivacy.SourceListParamsExcludeShortLinksUnion{
			OfSourceListsExcludeShortLinksString: oursprivacy.String("true"),
		},
		Folder:       oursprivacy.SourceListParamsFolder_Unassigned,
		Limit:        oursprivacy.Int(25),
		NameContains: oursprivacy.String("nameContains"),
		Search:       oursprivacy.String("checkout"),
		Status:       oursprivacy.SourceListParamsStatusDisabled,
		Type:         oursprivacy.SourceListParamsTypeAlchemerWebhook,
	})
	if err != nil {
		var apierr *oursprivacy.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestSourceNewWithOptionalParams(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := oursprivacy.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Sources.New(context.TODO(), oursprivacy.SourceNewParams{
		Type:        oursprivacy.SourceNewParamsTypeAlchemerWebhook,
		Name:        oursprivacy.String("name"),
		RedirectURL: oursprivacy.String("https://example.com"),
	})
	if err != nil {
		var apierr *oursprivacy.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestSourceGet(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := oursprivacy.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Sources.Get(context.TODO(), "id")
	if err != nil {
		var apierr *oursprivacy.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestSourceUpdateWithOptionalParams(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := oursprivacy.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Sources.Update(
		context.TODO(),
		"id",
		oursprivacy.SourceUpdateParams{
			BotControlMode:        oursprivacy.SourceUpdateParamsBotControlModeAllow,
			BotScoreThreshold:     oursprivacy.Float(0),
			ExcludeRequestContext: oursprivacy.Bool(true),
			ExpiresAt:             oursprivacy.Time(time.Now()),
			Name:                  oursprivacy.String("name"),
			ProbabilisticIdentity: oursprivacy.SourceUpdateParamsProbabilisticIdentity{
				Enabled:            true,
				MatchWindowMinutes: oursprivacy.Int(1),
				MaxMatchesPerIP:    oursprivacy.Int(1),
			},
			ProjectAPIKey:     oursprivacy.String("projectAPIKey"),
			RedirectURL:       oursprivacy.String("https://example.com"),
			SelectedAccountID: oursprivacy.String("selectedAccountId"),
			Settings: map[string]any{
				"foo": "bar",
			},
			Status:           oursprivacy.SourceUpdateParamsStatusDisabled,
			WhitelistDomains: []string{"string"},
			WhitelistIPs:     []string{"string"},
		},
	)
	if err != nil {
		var apierr *oursprivacy.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestSourceDelete(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := oursprivacy.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Sources.Delete(context.TODO(), "id")
	if err != nil {
		var apierr *oursprivacy.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestSourceTokensWithOptionalParams(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := oursprivacy.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Sources.Tokens(
		context.TODO(),
		"id",
		oursprivacy.SourceTokensParams{
			CustomDomain: oursprivacy.String("customDomain"),
		},
	)
	if err != nil {
		var apierr *oursprivacy.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}
