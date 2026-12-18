// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package redact

import (
	"bytes"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

const secret = "SENTINEL_SECRET_DO_NOT_LOG"

func TestBodyRedactsAtAnyDepthAndKeepsTheRest(t *testing.T) {
	body := `{"event":"still_visible","token":"` + secret + `","nested":[{"token": ["` + secret + `", {"a":"` + secret + `"}]}],"text":"say \"token\""}`
	got := String(body)
	if strings.Contains(got, secret) {
		t.Fatalf("secret in %s", got)
	}
	want := `{"event":"still_visible","token":"***","nested":[{"token": "***"}],"text":"say \"token\""}`
	if got != want {
		t.Fatalf("got %s, want %s", got, want)
	}
}

func TestBodyHandlesLargeBodies(t *testing.T) {
	padding := strings.Repeat("x", 1<<20)
	escapes := strings.Repeat(`\"`, 1<<16)
	got := String(`{"a":"` + padding + `","b":"` + escapes + `","token":"` + secret + `","c":"` + padding + `"}`)
	if strings.Contains(got, secret) || !strings.Contains(got, `"token":"***"`) || !strings.Contains(got, padding) {
		t.Fatalf("large body was not redacted correctly (%d bytes)", len(got))
	}
}

// A body may echo text that repeats a name, so the time must stay linear in its size.
func TestStringScansRepeatedPairsOnce(t *testing.T) {
	for _, pair := range []string{"token:[", "token=", "cookie:a ", "token: [a "} {
		text := strings.Repeat(pair, 1<<16) + strings.Repeat("]", 1<<16)
		for _, body := range []string{text, `{"message":"` + text + `"}`} {
			start := time.Now()
			got := String(body)
			if elapsed := time.Since(start); elapsed > 5*time.Second {
				t.Fatalf("%d bytes of %q took %s", len(body), pair, elapsed)
			}
			if len(got) >= len(body) {
				t.Fatalf("%q was not redacted", pair)
			}
		}
	}
}

func TestStringScansValuesQuotedAtDifferentDepthsOnce(t *testing.T) {
	var text strings.Builder
	for depth := 1; text.Len() < 1<<24; depth++ {
		text.WriteString("token:" + strings.Repeat(`\`, depth) + `"`)
	}
	start := time.Now()
	got := String(text.String())
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Fatalf("%d bytes took %s", text.Len(), elapsed)
	}
	if len(got) >= text.Len() {
		t.Fatal("the text was not redacted")
	}
}

// Text in a JSON string may be JSON too. Each level can double the escapes, so the
// depth has a limit, past which a string that holds JSON is replaced.
func TestBodyLimitsJSONInsideStrings(t *testing.T) {
	escape := strings.NewReplacer(`"`, `\u0022`, `\`, `\u005c`)
	for _, wrap := range [][2]string{
		{`"`, `"`},
		{`{"a":"`, `"}`},
		// Not JSON until the bare value is replaced.
		{`{"token":x,"a":"`, `"}`},
	} {
		body := "token=" + secret + ` "`
		for level := 1; level <= 16; level++ {
			body = wrap[0] + escape.Replace(body) + wrap[1]
			got := String(body)
			if strings.Contains(got, secret) || !strings.Contains(got, placeholder) || len(got) > 10*len(body) {
				t.Fatalf("%d levels of %s (%d bytes) were redacted to %d bytes", level, wrap[0], len(body), len(got))
			}
		}
	}
}

func TestBodyKeepsNonJSONAndOtherFields(t *testing.T) {
	for _, body := range []string{"", "not json", `{"event":"x"}`, `["a","b"]`} {
		if got := String(body); got != body {
			t.Fatalf("got %s, want %s", got, body)
		}
	}
}

func TestStringRedactsPairsInText(t *testing.T) {
	for text, want := range map[string]string{
		"Unauthorized: token=" + secret:                     "Unauthorized: token=***",
		"a=1&token=" + secret + "&b=2":                      "a=1&token=***&b=2",
		"Headers: token: " + secret + " rejected":           "Headers: token: *** rejected",
		"- token: " + secret:                                "- token: ***",
		"{ token: " + secret + " }":                         "{ token: *** }",
		"{" + `"token": "` + secret + " unterminated":       `{"token": "***"`,
		`'token': 'two ` + secret + `', 'b': 1`:             `'token': '***', 'b': 1`,
		`token="two \" ` + secret + `" kept`:                `token="***" kept`,
		`\"token\":\"two ` + secret + `\",\"b\":1`:          `\"token\":\"***\",\"b\":1`,
		`"token"=>"` + secret + `"`:                         `"token"=>"***"`,
		`x\ntoken=` + secret:                                `x\ntoken=***`,
		`x?a=1\u0026token=` + secret:                        `x?a=1\u0026token=***`,
		`x?a=1\u005cu0026token=` + secret:                   `x?a=1\u005cu0026token=***`,
		`x\u005cu005cntoken=` + secret:                      `x\u005cu005cntoken=***`,
		"ok\n  token: two " + secret + "\nkept":             "ok\n  token: ***\nkept",
		"sent Authorization: Bearer " + secret + "\r\nkept": "sent Authorization: ***\r\nkept",
		"sent Cookie: a=b; c=" + secret:                     "sent Cookie: ***",
		"X-Api-Key: " + secret:                              "X-Api-Key: ***",
		"bad token: Bearer " + secret + " kept":             "bad token: *** kept",
		"token=password=" + secret:                          "token=***",
		"bad token: password = " + secret:                   "bad token: *** = ***",
		"bad token: {a " + secret + "} kept":                "bad token: *** kept",
		`{"error":"bad token=` + secret + `","b":"<i>"}`:    `{"error":"bad token=***","b":"<i>"}`,
		`{"error":"a\ntoken: two ` + secret + `\n<b>"}`:     `{"error":"a\ntoken: ***\n<b>"}`,
		`{"error":"{\"token\":\"` + secret + `\"}"}`:        `{"error":"{\"token\":\"***\"}"}`,
		`"bad token=` + secret + `"`:                        `"bad token=***"`,
	} {
		if got := String(text); got != want {
			t.Errorf("String(%q)\n got %q\nwant %q", text, got, want)
		}
	}
}

func TestStringKeepsOtherText(t *testing.T) {
	for _, text := range []string{
		"Invalid token",
		"The token has expired. Create another one: see the docs.",
		"x_token=kept other-token: kept tokens=kept",
		"token=&a=1",
		`{"error":"missing token:","b":"kept"}`,
		"<html>\r\n<h1>502: Bad Gateway</h1>\r\n</html>",
	} {
		if got := String(text); got != text {
			t.Errorf("String(%q) = %q", text, got)
		}
	}
	// Only the word after a name in the middle of a sentence is taken for its value.
	if got := String("Invalid token: the key was revoked"); got != "Invalid token: *** key was revoked" {
		t.Errorf("got %q", got)
	}
}

func TestURLRedactsTheQuery(t *testing.T) {
	for query, want := range map[string]string{
		"a=1&token=" + secret + "&b=%20": "a=1&token=***&b=%20",
		"user%5Btoken%5D=" + secret:      "user%5Btoken%5D=***",
		"next=%2Fx%3Ftoken%3D" + secret:  "next=***",
		"token=&a":                       "token=&a",
	} {
		u, err := url.Parse("https://example.test/x?" + query)
		if err != nil {
			t.Fatal(err)
		}
		if got := URL(u).RawQuery; got != want {
			t.Errorf("got %s, want %s", got, want)
		}
		if u.RawQuery != query {
			t.Errorf("the original query changed to %s", u.RawQuery)
		}
	}
	if URL(nil) != nil {
		t.Error("expected no URL")
	}
}

func TestDumpsRedactAndKeepTheOriginalBody(t *testing.T) {
	body := `{"event":"still_visible","token":"` + secret + `"}`
	req, err := http.NewRequest("POST", "https://example.test/x?token="+secret, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+secret)

	for name, dump := range map[string]func(*http.Request, bool) ([]byte, error){
		"DumpRequest":    DumpRequest,
		"DumpRequestOut": DumpRequestOut,
	} {
		out, err := dump(req, true)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if bytes.Contains(out, []byte(secret)) || !bytes.Contains(out, []byte("still_visible")) {
			t.Fatalf("%s: %s", name, out)
		}
	}

	sent, err := io.ReadAll(req.Body)
	if err != nil || string(sent) != body {
		t.Fatalf("request body changed to %q: %v", sent, err)
	}
	if req.Header.Get("Authorization") != "Bearer "+secret {
		t.Fatalf("request header changed to %q", req.Header.Get("Authorization"))
	}
}

func TestDumpResponseRedactsAndKeepsTheOriginalBody(t *testing.T) {
	body := `{"event":"still_visible","token":"` + secret + `"}`
	resp := &http.Response{
		StatusCode:    400,
		ProtoMajor:    1,
		ProtoMinor:    1,
		Header:        http.Header{"Set-Cookie": {"session=" + secret}, "Location": {"/x?token=" + secret}},
		Body:          io.NopCloser(strings.NewReader(body)),
		ContentLength: int64(len(body)),
	}
	out, err := DumpResponse(resp, true)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(out, []byte(secret)) || !bytes.Contains(out, []byte("still_visible")) {
		t.Fatalf("%s", out)
	}
	kept, err := io.ReadAll(resp.Body)
	if err != nil || string(kept) != body {
		t.Fatalf("response body changed to %q: %v", kept, err)
	}
}
