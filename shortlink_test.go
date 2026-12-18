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

func TestShortLinkListWithOptionalParams(t *testing.T) {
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
	_, err := client.ShortLinks.List(context.TODO(), oursprivacy.ShortLinkListParams{
		Cursor:       oursprivacy.String("cursor"),
		Limit:        oursprivacy.Int(25),
		NameContains: oursprivacy.String("nameContains"),
		Search:       oursprivacy.String("search"),
		Sort:         oursprivacy.ShortLinkListParamsSortNameAsc,
		Status:       oursprivacy.ShortLinkListParamsStatusDisabled,
	})
	if err != nil {
		var apierr *oursprivacy.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestShortLinkNewWithOptionalParams(t *testing.T) {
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
	_, err := client.ShortLinks.New(context.TODO(), oursprivacy.ShortLinkNewParams{
		Code:                    oursprivacy.String("code"),
		ForwardUtmToDestination: oursprivacy.Bool(true),
		Name:                    oursprivacy.String("Spring Sale QR"),
		Qr: oursprivacy.ShortLinkNewParamsQr{
			BgColor:           oursprivacy.String("bgColor"),
			CornerDotStyle:    "square",
			CornerSquareStyle: "square",
			DotStyle:          "square",
			FgColor:           oursprivacy.String("fgColor"),
			FrameShape:        "square",
			Gradient: oursprivacy.ShortLinkNewParamsQrGradient{
				EndColor:   "#2563EB",
				StartColor: "#10B981",
				Type:       "linear",
				Rotation:   oursprivacy.Float(0),
			},
			Logo:                  oursprivacy.String("logo"),
			LogoSizeRatio:         oursprivacy.Float(0),
			Theme:                 oursprivacy.String("theme"),
			TransparentBackground: oursprivacy.Bool(true),
		},
		RedirectURL: oursprivacy.String("https://example.com/spring"),
		Utm: oursprivacy.ShortLinkNewParamsUtm{
			Campaign: oursprivacy.String("spring_sale"),
			Content:  oursprivacy.String("content"),
			Medium:   oursprivacy.String("medium"),
			Source:   oursprivacy.String("source"),
			Term:     oursprivacy.String("term"),
		},
	})
	if err != nil {
		var apierr *oursprivacy.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestShortLinkGet(t *testing.T) {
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
	_, err := client.ShortLinks.Get(context.TODO(), "id")
	if err != nil {
		var apierr *oursprivacy.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestShortLinkUpdateWithOptionalParams(t *testing.T) {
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
	_, err := client.ShortLinks.Update(
		context.TODO(),
		"id",
		oursprivacy.ShortLinkUpdateParams{
			Code:                    oursprivacy.String("code"),
			ExpiresAt:               oursprivacy.Time(time.Now()),
			ForwardUtmToDestination: oursprivacy.Bool(true),
			Name:                    oursprivacy.String("name"),
			Qr: oursprivacy.ShortLinkUpdateParamsQr{
				BgColor:           oursprivacy.String("bgColor"),
				CornerDotStyle:    "square",
				CornerSquareStyle: "square",
				DotStyle:          "square",
				FgColor:           oursprivacy.String("fgColor"),
				FrameShape:        "square",
				Gradient: oursprivacy.ShortLinkUpdateParamsQrGradient{
					EndColor:   "#2563EB",
					StartColor: "#10B981",
					Type:       "linear",
					Rotation:   oursprivacy.Float(0),
				},
				Logo:                  oursprivacy.String("logo"),
				LogoSizeRatio:         oursprivacy.Float(0),
				Theme:                 oursprivacy.String("theme"),
				TransparentBackground: oursprivacy.Bool(true),
			},
			RedirectURL: oursprivacy.String("https://example.com"),
			Status:      oursprivacy.ShortLinkUpdateParamsStatusDisabled,
			Utm: oursprivacy.ShortLinkUpdateParamsUtm{
				Campaign: oursprivacy.String("spring_sale"),
				Content:  oursprivacy.String("content"),
				Medium:   oursprivacy.String("medium"),
				Source:   oursprivacy.String("source"),
				Term:     oursprivacy.String("term"),
			},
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

func TestShortLinkDelete(t *testing.T) {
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
	_, err := client.ShortLinks.Delete(context.TODO(), "id")
	if err != nil {
		var apierr *oursprivacy.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestShortLinkBatch(t *testing.T) {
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
	_, err := client.ShortLinks.Batch(context.TODO(), oursprivacy.ShortLinkBatchParams{
		Links: []oursprivacy.ShortLinkBatchParamsLink{{
			Code:                    oursprivacy.String("code"),
			ForwardUtmToDestination: oursprivacy.Bool(true),
			Name:                    oursprivacy.String("Spring Sale QR"),
			Qr: oursprivacy.ShortLinkBatchParamsLinkQr{
				BgColor:           oursprivacy.String("bgColor"),
				CornerDotStyle:    "square",
				CornerSquareStyle: "square",
				DotStyle:          "square",
				FgColor:           oursprivacy.String("fgColor"),
				FrameShape:        "square",
				Gradient: oursprivacy.ShortLinkBatchParamsLinkQrGradient{
					EndColor:   "#2563EB",
					StartColor: "#10B981",
					Type:       "linear",
					Rotation:   oursprivacy.Float(0),
				},
				Logo:                  oursprivacy.String("logo"),
				LogoSizeRatio:         oursprivacy.Float(0),
				Theme:                 oursprivacy.String("theme"),
				TransparentBackground: oursprivacy.Bool(true),
			},
			RedirectURL: oursprivacy.String("https://example.com/spring"),
			Utm: oursprivacy.ShortLinkBatchParamsLinkUtm{
				Campaign: oursprivacy.String("spring_sale"),
				Content:  oursprivacy.String("content"),
				Medium:   oursprivacy.String("medium"),
				Source:   oursprivacy.String("source"),
				Term:     oursprivacy.String("term"),
			},
		}},
	})
	if err != nil {
		var apierr *oursprivacy.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestShortLinkClone(t *testing.T) {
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
	_, err := client.ShortLinks.Clone(context.TODO(), "id")
	if err != nil {
		var apierr *oursprivacy.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestShortLinkCampaignResultsWithOptionalParams(t *testing.T) {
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
	_, err := client.ShortLinks.CampaignResults(context.TODO(), oursprivacy.ShortLinkCampaignResultsParams{
		Campaign:    "spring_sale",
		From:        "2026-06-01",
		To:          "2026-06-30",
		ExcludeBots: oursprivacy.Bool(true),
		Granularity: oursprivacy.ShortLinkCampaignResultsParamsGranularityDaily,
	})
	if err != nil {
		var apierr *oursprivacy.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestShortLinkResultsWithOptionalParams(t *testing.T) {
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
	_, err := client.ShortLinks.Results(
		context.TODO(),
		"id",
		oursprivacy.ShortLinkResultsParams{
			From:        "2026-06-01",
			To:          "2026-06-30",
			ExcludeBots: oursprivacy.Bool(true),
			Granularity: oursprivacy.ShortLinkResultsParamsGranularityDaily,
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
