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

func TestAudienceListWithOptionalParams(t *testing.T) {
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
	_, err := client.Audiences.List(context.TODO(), oursprivacy.AudienceListParams{
		Cursor: oursprivacy.String("cursor"),
		Limit:  oursprivacy.Int(25),
		Search: oursprivacy.String("search"),
	})
	if err != nil {
		var apierr *oursprivacy.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestAudienceNewWithOptionalParams(t *testing.T) {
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
	_, err := client.Audiences.New(context.TODO(), oursprivacy.AudienceNewParams{
		Name: "x",
		EventPerformedLogic: oursprivacy.AudienceNewParamsEventPerformedLogic{
			And: []map[string]oursprivacy.AudienceNewParamsEventPerformedLogicAndUnion{{
				"foo": {
					OfString: oursprivacy.String("string"),
				},
			}},
			EventPerformedCondition: oursprivacy.AudienceNewParamsEventPerformedLogicEventPerformedCondition{
				Count:         0,
				CountOperator: "Is",
				EventName:     "eventName",
				Conditions: oursprivacy.AudienceNewParamsEventPerformedLogicEventPerformedConditionConditions{
					And: []map[string]oursprivacy.AudienceNewParamsEventPerformedLogicEventPerformedConditionConditionsAndUnion{{
						"foo": {
							OfString: oursprivacy.String("string"),
						},
					}},
					Condition: oursprivacy.AudienceNewParamsEventPerformedLogicEventPerformedConditionConditionsCondition{
						Operator: "Is",
						Property: "property",
						Value:    "value",
					},
					Not: map[string]oursprivacy.AudienceNewParamsEventPerformedLogicEventPerformedConditionConditionsNotUnion{
						"foo": {
							OfString: oursprivacy.String("string"),
						},
					},
					Or: []map[string]oursprivacy.AudienceNewParamsEventPerformedLogicEventPerformedConditionConditionsOrUnion{{
						"foo": {
							OfString: oursprivacy.String("string"),
						},
					}},
				},
				InLastDays: oursprivacy.Int(1),
			},
			Not: map[string]oursprivacy.AudienceNewParamsEventPerformedLogicNotUnion{
				"foo": {
					OfString: oursprivacy.String("string"),
				},
			},
			Or: []map[string]oursprivacy.AudienceNewParamsEventPerformedLogicOrUnion{{
				"foo": {
					OfString: oursprivacy.String("string"),
				},
			}},
		},
		ExportName: oursprivacy.String("x"),
		VisitorLogic: oursprivacy.AudienceNewParamsVisitorLogic{
			And: []map[string]oursprivacy.AudienceNewParamsVisitorLogicAndUnion{{
				"foo": {
					OfString: oursprivacy.String("string"),
				},
			}},
			Condition: oursprivacy.AudienceNewParamsVisitorLogicCondition{
				Operator: "Is",
				Property: "property",
				Value:    "value",
			},
			Not: map[string]oursprivacy.AudienceNewParamsVisitorLogicNotUnion{
				"foo": {
					OfString: oursprivacy.String("string"),
				},
			},
			Or: []map[string]oursprivacy.AudienceNewParamsVisitorLogicOrUnion{{
				"foo": {
					OfString: oursprivacy.String("string"),
				},
			}},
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

func TestAudienceGet(t *testing.T) {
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
	_, err := client.Audiences.Get(context.TODO(), "id")
	if err != nil {
		var apierr *oursprivacy.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestAudienceUpdateWithOptionalParams(t *testing.T) {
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
	_, err := client.Audiences.Update(
		context.TODO(),
		"id",
		oursprivacy.AudienceUpdateParams{
			EventPerformedLogic: oursprivacy.AudienceUpdateParamsEventPerformedLogic{
				And: []map[string]oursprivacy.AudienceUpdateParamsEventPerformedLogicAndUnion{{
					"foo": {
						OfString: oursprivacy.String("string"),
					},
				}},
				EventPerformedCondition: oursprivacy.AudienceUpdateParamsEventPerformedLogicEventPerformedCondition{
					Count:         0,
					CountOperator: "Is",
					EventName:     "eventName",
					Conditions: oursprivacy.AudienceUpdateParamsEventPerformedLogicEventPerformedConditionConditions{
						And: []map[string]oursprivacy.AudienceUpdateParamsEventPerformedLogicEventPerformedConditionConditionsAndUnion{{
							"foo": {
								OfString: oursprivacy.String("string"),
							},
						}},
						Condition: oursprivacy.AudienceUpdateParamsEventPerformedLogicEventPerformedConditionConditionsCondition{
							Operator: "Is",
							Property: "property",
							Value:    "value",
						},
						Not: map[string]oursprivacy.AudienceUpdateParamsEventPerformedLogicEventPerformedConditionConditionsNotUnion{
							"foo": {
								OfString: oursprivacy.String("string"),
							},
						},
						Or: []map[string]oursprivacy.AudienceUpdateParamsEventPerformedLogicEventPerformedConditionConditionsOrUnion{{
							"foo": {
								OfString: oursprivacy.String("string"),
							},
						}},
					},
					InLastDays: oursprivacy.Int(1),
				},
				Not: map[string]oursprivacy.AudienceUpdateParamsEventPerformedLogicNotUnion{
					"foo": {
						OfString: oursprivacy.String("string"),
					},
				},
				Or: []map[string]oursprivacy.AudienceUpdateParamsEventPerformedLogicOrUnion{{
					"foo": {
						OfString: oursprivacy.String("string"),
					},
				}},
			},
			ExportName:         oursprivacy.String("x"),
			Name:               oursprivacy.String("x"),
			SyncDestinationIDs: []string{"x"},
			VisitorLogic: oursprivacy.AudienceUpdateParamsVisitorLogic{
				And: []map[string]oursprivacy.AudienceUpdateParamsVisitorLogicAndUnion{{
					"foo": {
						OfString: oursprivacy.String("string"),
					},
				}},
				Condition: oursprivacy.AudienceUpdateParamsVisitorLogicCondition{
					Operator: "Is",
					Property: "property",
					Value:    "value",
				},
				Not: map[string]oursprivacy.AudienceUpdateParamsVisitorLogicNotUnion{
					"foo": {
						OfString: oursprivacy.String("string"),
					},
				},
				Or: []map[string]oursprivacy.AudienceUpdateParamsVisitorLogicOrUnion{{
					"foo": {
						OfString: oursprivacy.String("string"),
					},
				}},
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

func TestAudienceDelete(t *testing.T) {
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
	_, err := client.Audiences.Delete(context.TODO(), "id")
	if err != nil {
		var apierr *oursprivacy.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestAudienceDuplicate(t *testing.T) {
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
	_, err := client.Audiences.Duplicate(context.TODO(), "id")
	if err != nil {
		var apierr *oursprivacy.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}
