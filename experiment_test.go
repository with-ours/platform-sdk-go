// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package oursprivacy_test

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/with-ours/platform-sdk-go/v2"
	"github.com/with-ours/platform-sdk-go/v2/internal/testutil"
	"github.com/with-ours/platform-sdk-go/v2/option"
)

func TestExperimentListWithOptionalParams(t *testing.T) {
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
	_, err := client.Experiments.List(context.TODO(), oursprivacy.ExperimentListParams{
		Archived: oursprivacy.Bool(true),
		Cursor:   oursprivacy.String("cursor"),
		Folder:   oursprivacy.ExperimentListParamsFolder_Unassigned,
		Limit:    oursprivacy.Int(25),
		Search:   oursprivacy.String("pricing hero"),
		Sort:     oursprivacy.ExperimentListParamsSortStartedDesc,
		Status:   oursprivacy.ExperimentListParamsStatusCompleted,
		Type:     oursprivacy.ExperimentListParamsTypeAb,
	})
	if err != nil {
		var apierr *oursprivacy.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestExperimentNewWithOptionalParams(t *testing.T) {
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
	_, err := client.Experiments.New(context.TODO(), oursprivacy.ExperimentNewParams{
		ExperimentSettingsID: "settings_01HZX9BB73EY2Q37VGK5A0VW7A",
		Name:                 "Homepage Hero Headline Test",
		AnalysisConfig: oursprivacy.ExperimentNewParamsAnalysisConfig{
			CupedEnabled:      oursprivacy.Bool(true),
			Method:            "BAYESIAN",
			OutcomeWindowDays: oursprivacy.Float(0),
			Planning: oursprivacy.ExperimentNewParamsAnalysisConfigPlanning{
				Mode: "MANUAL_TARGET",
				TargetVisitorsByVariant: []oursprivacy.ExperimentNewParamsAnalysisConfigPlanningTargetVisitorsByVariant{{
					VariantID: "variantId",
					Visitors:  1,
				}},
				Baseline:                oursprivacy.Float(0),
				MinimumDetectableEffect: oursprivacy.Float(0),
				Power:                   oursprivacy.Float(0),
			},
			Sidedness: "GREATER_THAN_CONTROL",
		},
		ControlName:        oursprivacy.String("Standard"),
		ControlWeight:      oursprivacy.Int(34),
		Description:        oursprivacy.String("description"),
		IncludeQueryString: oursprivacy.Bool(true),
		Key:                oursprivacy.String("homepage-hero-headline-test"),
		Metrics: oursprivacy.ExperimentNewParamsMetrics{
			Primary: oursprivacy.ExperimentNewParamsMetricsPrimary{
				EventMatchers: []oursprivacy.ExperimentNewParamsMetricsPrimaryEventMatcher{{
					EventName: "x",
					Filter: oursprivacy.ExperimentNewParamsMetricsPrimaryEventMatcherFilter{
						Filter: oursprivacy.ExperimentNewParamsMetricsPrimaryEventMatcherFilterFilterUnion{
							OfExperimentNewsMetricsPrimaryEventMatcherFilterFilterObject: &oursprivacy.ExperimentNewParamsMetricsPrimaryEventMatcherFilterFilterObject{
								Children: []oursprivacy.ExperimentNewParamsMetricsPrimaryEventMatcherFilterFilterObjectChildUnion{{
									OfExperimentNewsMetricsPrimaryEventMatcherFilterFilterObjectChildObject: &oursprivacy.ExperimentNewParamsMetricsPrimaryEventMatcherFilterFilterObjectChildObject{
										Children: []any{},
										Kind:     "and",
									},
								}},
								Kind: "and",
							},
						},
						Version: 1,
					},
				}},
				EventName:           oursprivacy.String("demo_requested"),
				FunnelID:            oursprivacy.String("funnelId"),
				GoalID:              oursprivacy.String("goalId"),
				ValueMode:           oursprivacy.Bool(true),
				Winsorize:           oursprivacy.Bool(true),
				WinsorizePercentile: oursprivacy.Float(0),
			},
			Secondary: []oursprivacy.ExperimentNewParamsMetricsSecondary{{
				EventMatchers: []oursprivacy.ExperimentNewParamsMetricsSecondaryEventMatcher{{
					EventName: "x",
					Filter: oursprivacy.ExperimentNewParamsMetricsSecondaryEventMatcherFilter{
						Filter: oursprivacy.ExperimentNewParamsMetricsSecondaryEventMatcherFilterFilterUnion{
							OfExperimentNewsMetricsSecondaryEventMatcherFilterFilterObject: &oursprivacy.ExperimentNewParamsMetricsSecondaryEventMatcherFilterFilterObject{
								Children: []oursprivacy.ExperimentNewParamsMetricsSecondaryEventMatcherFilterFilterObjectChildUnion{{
									OfExperimentNewsMetricsSecondaryEventMatcherFilterFilterObjectChildObject: &oursprivacy.ExperimentNewParamsMetricsSecondaryEventMatcherFilterFilterObjectChildObject{
										Children: []any{},
										Kind:     "and",
									},
								}},
								Kind: "and",
							},
						},
						Version: 1,
					},
				}},
				EventName:           oursprivacy.String("demo_requested"),
				FunnelID:            oursprivacy.String("funnelId"),
				GoalID:              oursprivacy.String("goalId"),
				ValueMode:           oursprivacy.Bool(true),
				Winsorize:           oursprivacy.Bool(true),
				WinsorizePercentile: oursprivacy.Float(0),
			}},
		},
		TargetingRules: oursprivacy.ExperimentNewParamsTargetingRules{
			URLPatterns: []string{"/pricing*", "get.example.com/learn-more"},
			AudienceID:  oursprivacy.String("audienceId"),
			QueryParams: []oursprivacy.ExperimentNewParamsTargetingRulesQueryParam{{
				Key:      "utm_campaign",
				Operator: "contains",
				Value:    oursprivacy.String("spring-launch"),
			}},
			VisitorProperties: map[string]any{},
			VisitorStatus:     "any",
		},
		TrafficAllocation: oursprivacy.Float(100),
		Type:              oursprivacy.ExperimentNewParamsTypeAb,
	})
	if err != nil {
		var apierr *oursprivacy.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestExperimentGet(t *testing.T) {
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
	_, err := client.Experiments.Get(context.TODO(), "id")
	if err != nil {
		var apierr *oursprivacy.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestExperimentUpdateWithOptionalParams(t *testing.T) {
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
	_, err := client.Experiments.Update(
		context.TODO(),
		"id",
		oursprivacy.ExperimentUpdateParams{
			AnalysisConfig: oursprivacy.ExperimentUpdateParamsAnalysisConfig{
				CupedEnabled:      oursprivacy.Bool(true),
				Method:            "BAYESIAN",
				OutcomeWindowDays: oursprivacy.Float(0),
				Planning: oursprivacy.ExperimentUpdateParamsAnalysisConfigPlanning{
					Mode: "MANUAL_TARGET",
					TargetVisitorsByVariant: []oursprivacy.ExperimentUpdateParamsAnalysisConfigPlanningTargetVisitorsByVariant{{
						VariantID: "variantId",
						Visitors:  1,
					}},
					Baseline:                oursprivacy.Float(0),
					MinimumDetectableEffect: oursprivacy.Float(0),
					Power:                   oursprivacy.Float(0),
				},
				Sidedness: "GREATER_THAN_CONTROL",
			},
			Description:        oursprivacy.String("description"),
			IncludeQueryString: oursprivacy.Bool(true),
			Key:                oursprivacy.String("key"),
			Metrics: oursprivacy.ExperimentUpdateParamsMetrics{
				Primary: oursprivacy.ExperimentUpdateParamsMetricsPrimary{
					EventMatchers: []oursprivacy.ExperimentUpdateParamsMetricsPrimaryEventMatcher{{
						EventName: "x",
						Filter: oursprivacy.ExperimentUpdateParamsMetricsPrimaryEventMatcherFilter{
							Filter: oursprivacy.ExperimentUpdateParamsMetricsPrimaryEventMatcherFilterFilterUnion{
								OfExperimentUpdatesMetricsPrimaryEventMatcherFilterFilterObject: &oursprivacy.ExperimentUpdateParamsMetricsPrimaryEventMatcherFilterFilterObject{
									Children: []oursprivacy.ExperimentUpdateParamsMetricsPrimaryEventMatcherFilterFilterObjectChildUnion{{
										OfExperimentUpdatesMetricsPrimaryEventMatcherFilterFilterObjectChildObject: &oursprivacy.ExperimentUpdateParamsMetricsPrimaryEventMatcherFilterFilterObjectChildObject{
											Children: []any{},
											Kind:     "and",
										},
									}},
									Kind: "and",
								},
							},
							Version: 1,
						},
					}},
					EventName:           oursprivacy.String("demo_requested"),
					FunnelID:            oursprivacy.String("funnelId"),
					GoalID:              oursprivacy.String("goalId"),
					ValueMode:           oursprivacy.Bool(true),
					Winsorize:           oursprivacy.Bool(true),
					WinsorizePercentile: oursprivacy.Float(0),
				},
				Secondary: []oursprivacy.ExperimentUpdateParamsMetricsSecondary{{
					EventMatchers: []oursprivacy.ExperimentUpdateParamsMetricsSecondaryEventMatcher{{
						EventName: "x",
						Filter: oursprivacy.ExperimentUpdateParamsMetricsSecondaryEventMatcherFilter{
							Filter: oursprivacy.ExperimentUpdateParamsMetricsSecondaryEventMatcherFilterFilterUnion{
								OfExperimentUpdatesMetricsSecondaryEventMatcherFilterFilterObject: &oursprivacy.ExperimentUpdateParamsMetricsSecondaryEventMatcherFilterFilterObject{
									Children: []oursprivacy.ExperimentUpdateParamsMetricsSecondaryEventMatcherFilterFilterObjectChildUnion{{
										OfExperimentUpdatesMetricsSecondaryEventMatcherFilterFilterObjectChildObject: &oursprivacy.ExperimentUpdateParamsMetricsSecondaryEventMatcherFilterFilterObjectChildObject{
											Children: []any{},
											Kind:     "and",
										},
									}},
									Kind: "and",
								},
							},
							Version: 1,
						},
					}},
					EventName:           oursprivacy.String("demo_requested"),
					FunnelID:            oursprivacy.String("funnelId"),
					GoalID:              oursprivacy.String("goalId"),
					ValueMode:           oursprivacy.Bool(true),
					Winsorize:           oursprivacy.Bool(true),
					WinsorizePercentile: oursprivacy.Float(0),
				}},
			},
			Name: oursprivacy.String("name"),
			TargetingRules: oursprivacy.ExperimentUpdateParamsTargetingRules{
				URLPatterns: []string{"/pricing*", "get.example.com/learn-more"},
				AudienceID:  oursprivacy.String("audienceId"),
				QueryParams: []oursprivacy.ExperimentUpdateParamsTargetingRulesQueryParam{{
					Key:      "utm_campaign",
					Operator: "contains",
					Value:    oursprivacy.String("spring-launch"),
				}},
				VisitorProperties: map[string]any{},
				VisitorStatus:     "any",
			},
			TrafficAllocation: oursprivacy.Float(0),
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

func TestExperimentDelete(t *testing.T) {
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
	_, err := client.Experiments.Delete(context.TODO(), "id")
	if err != nil {
		var apierr *oursprivacy.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestExperimentDuplicate(t *testing.T) {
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
	_, err := client.Experiments.Duplicate(context.TODO(), "id")
	if err != nil {
		var apierr *oursprivacy.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestExperimentStartWithOptionalParams(t *testing.T) {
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
	_, err := client.Experiments.Start(
		context.TODO(),
		"id",
		oursprivacy.ExperimentStartParams{
			PublishAfterStart: oursprivacy.Bool(true),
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

func TestExperimentArchive(t *testing.T) {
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
	_, err := client.Experiments.Archive(context.TODO(), "id")
	if err != nil {
		var apierr *oursprivacy.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestExperimentUnarchive(t *testing.T) {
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
	_, err := client.Experiments.Unarchive(context.TODO(), "id")
	if err != nil {
		var apierr *oursprivacy.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestExperimentStopWithOptionalParams(t *testing.T) {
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
	_, err := client.Experiments.Stop(
		context.TODO(),
		"id",
		oursprivacy.ExperimentStopParams{
			RolloutVariantID: oursprivacy.String("var_01HZX8YJH3Z3W1R2Q4M5N6P7Q8"),
			WinnerVariantID:  oursprivacy.String("var_01HZX8YJH3Z3W1R2Q4M5N6P7Q8"),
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

func TestExperimentRollout(t *testing.T) {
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
	_, err := client.Experiments.Rollout(
		context.TODO(),
		"id",
		oursprivacy.ExperimentRolloutParams{
			VariantID: "var_01HZX8YJH3Z3W1R2Q4M5N6P7Q8",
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

func TestExperimentEndRollout(t *testing.T) {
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
	_, err := client.Experiments.EndRollout(context.TODO(), "id")
	if err != nil {
		var apierr *oursprivacy.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestExperimentWinnerWithOptionalParams(t *testing.T) {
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
	_, err := client.Experiments.Winner(
		context.TODO(),
		"id",
		oursprivacy.ExperimentWinnerParams{
			WinnerVariantID: oursprivacy.String("var_01HZX8YJH3Z3W1R2Q4M5N6P7Q8"),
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

func TestExperimentPauseWithOptionalParams(t *testing.T) {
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
	_, err := client.Experiments.Pause(
		context.TODO(),
		"id",
		oursprivacy.ExperimentPauseParams{
			PublishAfterPause: oursprivacy.Bool(true),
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

func TestExperimentResumeWithOptionalParams(t *testing.T) {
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
	_, err := client.Experiments.Resume(
		context.TODO(),
		"id",
		oursprivacy.ExperimentResumeParams{
			PublishAfterResume: oursprivacy.Bool(true),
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

func TestExperimentResultsWithOptionalParams(t *testing.T) {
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
	_, err := client.Experiments.Results(
		context.TODO(),
		"id",
		oursprivacy.ExperimentResultsParams{
			EventName: oursprivacy.String("demo_requested"),
			GoalID:    oursprivacy.String("goal_checkout_complete"),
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

func TestExperimentAnalysisWithOptionalParams(t *testing.T) {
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
	_, err := client.Experiments.Analysis(
		context.TODO(),
		"id",
		oursprivacy.ExperimentAnalysisParams{
			EventName: oursprivacy.String("demo_requested"),
			GoalID:    oursprivacy.String("goal_checkout_complete"),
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

func TestExperimentHealth(t *testing.T) {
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
	_, err := client.Experiments.Health(context.TODO(), "id")
	if err != nil {
		var apierr *oursprivacy.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestExperimentResultsTimeSeriesWithOptionalParams(t *testing.T) {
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
	_, err := client.Experiments.ResultsTimeSeries(
		context.TODO(),
		"id",
		oursprivacy.ExperimentResultsTimeSeriesParams{
			EndDate:   oursprivacy.String("2026-04-30"),
			EventName: oursprivacy.String("demo_requested"),
			GoalID:    oursprivacy.String("goal_checkout_complete"),
			StartDate: oursprivacy.String("2026-04-01"),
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

func TestExperimentSessionReplaysWithOptionalParams(t *testing.T) {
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
	_, err := client.Experiments.SessionReplays(
		context.TODO(),
		"id",
		oursprivacy.ExperimentSessionReplaysParams{
			Cursor:    oursprivacy.String("cursor"),
			Limit:     oursprivacy.Int(25),
			VariantID: oursprivacy.String("var_01HZX8YJH3Z3W1R2Q4M5N6P7Q8"),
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
