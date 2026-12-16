// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package oursprivacy_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/with-ours/platform-sdk-go/v2"
	"github.com/with-ours/platform-sdk-go/v2/option"
)

type conformanceCase struct {
	respondStatus   int
	respondHeaders  map[string]string
	respondBody     string
	method          string
	status          int
	json            string
	rawBody         string
	messageExcludes []string
}

func assertStatusError(t *testing.T, want conformanceCase) {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		for name, value := range want.respondHeaders {
			w.Header().Set(name, value)
		}
		w.WriteHeader(want.respondStatus)
		_, _ = io.WriteString(w, want.respondBody)
	}))
	defer server.Close()

	client := oursprivacy.NewClient(
		option.WithAPIKey("My API Key"),
		option.WithBaseURL(server.URL),
		option.WithHTTPClient(server.Client()),
		option.WithMaxRetries(0),
	)
	err := client.Execute(context.Background(), want.method, "conformance", nil, nil)

	var apierr *oursprivacy.Error
	if !errors.As(err, &apierr) {
		t.Fatalf("expected an API error, got %T: %v", err, err)
	}
	if apierr.StatusCode != want.status {
		t.Errorf("got status %d, want %d", apierr.StatusCode, want.status)
	}
	for name, output := range map[string]string{
		"Error":        fmt.Sprintf("%v %+v", err, err),
		"DumpResponse": string(apierr.DumpResponse(true)),
	} {
		for _, text := range want.messageExcludes {
			if strings.Contains(output, text) {
				t.Errorf("%s contains %q:\n%s", name, text, output)
			}
		}
	}
	rawBody, err := io.ReadAll(apierr.Response.Body)
	if err != nil || string(rawBody) != want.rawBody {
		t.Errorf("got raw body %q (%v), want %q", rawBody, err, want.rawBody)
	}
	if want.json == "" {
		if apierr.RawJSON() != "" {
			t.Errorf("got JSON %q from a body that isn't JSON", apierr.RawJSON())
		}
		return
	}
	var gotJSON, wantJSON any
	if err := json.Unmarshal([]byte(apierr.RawJSON()), &gotJSON); err != nil {
		t.Fatalf("parsing %q: %v", apierr.RawJSON(), err)
	}
	if err := json.Unmarshal([]byte(want.json), &wantJSON); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(gotJSON, wantJSON) {
		t.Errorf("got JSON %v, want %v", gotJSON, wantJSON)
	}
}

// GC-E5 an HTML 502 raises the server error and keeps its body
func TestGCE05_AnHTML502RaisesTheServerErrorAndKeepsItsBody(t *testing.T) {
	assertStatusError(t, conformanceCase{
		respondStatus:   502,
		respondHeaders:  map[string]string{"Content-Type": "text/html"},
		respondBody:     "<html>\r\n<head><title>502 Bad Gateway</title></head>\r\n<body><h1>502 Bad Gateway</h1></body>\r\n</html>\r\n",
		method:          "GET",
		status:          502,
		json:            "",
		rawBody:         "<html>\r\n<head><title>502 Bad Gateway</title></head>\r\n<body><h1>502 Bad Gateway</h1></body>\r\n</html>\r\n",
		messageExcludes: []string{},
	})
}

// GC-E5 an empty 500 raises the server error
func TestGCE05_AnEmpty500RaisesTheServerError(t *testing.T) {
	assertStatusError(t, conformanceCase{
		respondStatus:   500,
		respondHeaders:  map[string]string{},
		respondBody:     "",
		method:          "GET",
		status:          500,
		json:            "",
		rawBody:         "",
		messageExcludes: []string{},
	})
}

// GC-E5 a plain-text 401 raises the authentication error without printing its body
func TestGCE05_APlainText401RaisesTheAuthenticationErrorWithoutPrintingItsBody(t *testing.T) {
	assertStatusError(t, conformanceCase{
		respondStatus:   401,
		respondHeaders:  map[string]string{"Content-Type": "text/plain"},
		respondBody:     "Unauthorized: token=SENTINEL_SECRET_DO_NOT_LOG",
		method:          "GET",
		status:          401,
		json:            "",
		rawBody:         "Unauthorized: token=SENTINEL_SECRET_DO_NOT_LOG",
		messageExcludes: []string{"SENTINEL_SECRET_DO_NOT_LOG"},
	})
}

// GC-E7 a JSON 400 raises the bad request error with its parsed and raw body
func TestGCE07_AJSON400RaisesTheBadRequestErrorWithItsParsedAndRawBody(t *testing.T) {
	assertStatusError(t, conformanceCase{
		respondStatus:   400,
		respondHeaders:  map[string]string{"Content-Type": "application/json"},
		respondBody:     "{\"error\":\"Invalid event\",\"details\":\"name is required\"}",
		method:          "GET",
		status:          400,
		json:            "{\"error\":\"Invalid event\",\"details\":\"name is required\"}",
		rawBody:         "{\"error\":\"Invalid event\",\"details\":\"name is required\"}",
		messageExcludes: []string{},
	})
}
