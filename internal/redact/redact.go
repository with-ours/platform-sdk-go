// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package redact

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httputil"
	"net/url"
	"regexp"
	"strings"
)

// Package redact keeps secrets out of debug output. It never changes what is
// sent to the API.
//
// This package is for internal use only.

const placeholder = "***"

// sensitiveFields holds field names in lower case, without underscores or hyphens.
var sensitiveFields = map[string]struct{}{
	"accesstoken":       {},
	"apikey":            {},
	"clientsecret":      {},
	"credentials":       {},
	"ingesturl":         {},
	"installscript":     {},
	"password":          {},
	"projectapikey":     {},
	"refreshtoken":      {},
	"samplecurl":        {},
	"testingesturl":     {},
	"testinstallscript": {},
	"testtoken":         {},
	"token":             {},
	"websdktoken":       {},
}

// sensitiveHeaders holds the header names that aren't field names, in the same form.
var sensitiveHeaders = map[string]struct{}{
	"authorization": {},
	"cookie":        {},
	"setcookie":     {},
	"xapikey":       {},
}

var (
	jsonKey    = regexp.MustCompile(`"((?:[^"\\]|\\.)*)"\s*:\s*`)
	jsonString = regexp.MustCompile(`"(?:[^"\\]|\\.)*"`)

	// pairKey matches the name and separator of key=value, key: value and "key":"value".
	// Its first group is a backslash that may start an escape, as in \ntoken=value.
	pairKey    = regexp.MustCompile(`(\\?)([A-Za-z0-9_-]+)[\[\]]*(?:\\*["'])?[ \t]*[:=]+>?[ \t]*`)
	pairQuote  = regexp.MustCompile(`^\\*["']`)
	authScheme = regexp.MustCompile(`^(?i:basic|bearer)[ \t]+`)
)

var fieldSeparators = strings.NewReplacer("_", "", "-", "")

func isSensitiveHeader(name string) bool {
	_, ok := sensitiveHeaders[fieldSeparators.Replace(strings.ToLower(name))]
	return ok
}

func isSensitive(name string) bool {
	_, ok := sensitiveFields[fieldSeparators.Replace(strings.ToLower(name))]
	return ok || isSensitiveHeader(name)
}

// Headers returns headers with sensitive values replaced, leaving headers unchanged.
func Headers(headers http.Header) http.Header {
	redacted := headers.Clone()
	for name, values := range redacted {
		for i, value := range values {
			if isSensitive(name) {
				values[i] = placeholder
			} else {
				values[i] = String(value)
			}
		}
	}
	return redacted
}

// URL returns a copy of u with the values of sensitive query parameters replaced,
// leaving u unchanged.
func URL(u *url.URL) *url.URL {
	if u == nil || u.RawQuery == "" {
		return u
	}
	params := strings.Split(u.RawQuery, "&")
	for i, param := range params {
		key, value, ok := strings.Cut(param, "=")
		if ok && value != "" && isSensitiveParam(key, value) {
			params[i] = key + "=" + placeholder
		}
	}
	redacted := *u
	redacted.RawQuery = strings.Join(params, "&")
	return &redacted
}

// isSensitiveParam reports whether a query parameter's name, or any part of a name
// like user[token], is sensitive, or its value holds a sensitive pair.
func isSensitiveParam(key string, value string) bool {
	if name, err := url.QueryUnescape(key); err == nil {
		key = name
	}
	if text, err := url.QueryUnescape(value); err == nil {
		value = text
	}
	for _, name := range strings.FieldsFunc(key, func(r rune) bool { return strings.ContainsRune("[].", r) }) {
		if isSensitive(name) {
			return true
		}
	}
	return String(value) != value
}

// Body returns body with sensitive values replaced, leaving body unchanged: in
// JSON, the values of sensitive fields at any depth, and in any text, including
// the strings of a JSON body, the values of key=value and key: value pairs.
// Anything else in body is kept as it is.
func Body(body []byte) []byte {
	return redactBody(body, 0)
}

// maxStringDepth is how many levels of JSON inside JSON strings are read. Each level
// can double the escapes, so a deeper one is replaced instead.
const maxStringDepth = 4

func redactBody(body []byte, depth int) []byte {
	redacted := redactFields(body)
	if !json.Valid(redacted) {
		return redactPairs(redacted)
	}
	if depth > maxStringDepth {
		return []byte(placeholder)
	}
	return jsonString.ReplaceAllFunc(redacted, func(literal []byte) []byte {
		return redactJSONString(literal, depth+1)
	})
}

// String is [Body] for text.
func String(body string) string {
	return string(Body([]byte(body)))
}

// redactFields replaces the values of sensitive JSON fields.
func redactFields(body []byte) []byte {
	var out []byte
	next := 0
	for _, match := range jsonKey.FindAllSubmatchIndex(body, -1) {
		if match[0] < next || !isSensitive(string(body[match[2]:match[3]])) {
			continue
		}
		out = append(out, body[next:match[1]]...)
		out = append(out, '"')
		out = append(out, placeholder...)
		out = append(out, '"')
		next = valueEnd(body, match[1])
	}
	if next == 0 {
		return body
	}
	return append(out, body[next:]...)
}

// redactJSONString redacts the text of a JSON string, which may itself be JSON.
func redactJSONString(literal []byte, depth int) []byte {
	var text string
	if err := json.Unmarshal(literal, &text); err != nil {
		return literal
	}
	redacted := string(redactBody([]byte(text), depth))
	if redacted == text {
		return literal
	}
	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(redacted); err != nil {
		return []byte(`"` + placeholder + `"`)
	}
	return bytes.TrimSpace(out.Bytes())
}

// redactPairs replaces the values of sensitive pairs in text that isn't JSON.
func redactPairs(text []byte) []byte {
	var out []byte
	var ends pairEnds
	next := 0
	for _, match := range pairKey.FindAllSubmatchIndex(text, -1) {
		name := string(text[match[4]:match[5]])
		if !isSensitive(name) && (match[2] == match[3] || !isSensitiveEscaped(name)) {
			continue
		}
		start, end := ends.pairValue(text, match[4], match[1], isSensitiveHeader(name))
		if end <= start || end <= next {
			continue
		}
		// A value that starts inside the previous one extends it.
		if start >= next {
			out = append(out, text[next:start]...)
			out = append(out, placeholder...)
		}
		next = end
	}
	if next == 0 {
		return text
	}
	return append(out, text[next:]...)
}

// isSensitiveEscaped reports whether name is sensitive without the rest of the
// escape it starts with, such as \n or \u0026.
func isSensitiveEscaped(name string) bool {
	// An escaped backslash, as in \u005cntoken.
	for len(name) >= 5 && strings.EqualFold(name[:5], "u005c") {
		name = name[5:]
	}
	for _, escape := range []int{0, 1, 5} {
		if escape < len(name) && isSensitive(name[escape:]) {
			return true
		}
	}
	return false
}

// pairEnds keeps the time linear for text that repeats a name. word and line hold
// where the last such value ended, which is also the end of one that starts inside
// it. scanned counts the bytes scanned for quoted and bracketed values.
type pairEnds struct{ word, line, scanned int }

// maxValueScans is how many times over a text is scanned for quoted and bracketed
// values. Only text built to be slow needs more, and all of it after that point is
// redacted.
const maxValueScans = 8

// pairValue returns where the value that follows a sensitive name starts and ends.
// A quoted value ends at its closing quote. A bare value runs to the end of the line
// when the name is a header's or starts the line, as a header does, and otherwise
// to the next space or separator, so that the rest of a sentence is kept.
func (ends *pairEnds) pairValue(text []byte, name int, start int, header bool) (int, int) {
	value := text[start:]
	quote := pairQuote.Find(value)
	if quote != nil || len(value) > 0 && (value[0] == '{' || value[0] == '[') {
		start += len(quote)
		if ends.scanned > maxValueScans*len(text) {
			return start, len(text)
		}
		var end int
		if quote != nil {
			end = start + quotedEnd(text[start:], quote)
		} else {
			end = valueEnd(text, start)
		}
		ends.scanned += end - start
		return start, end
	}
	end := &ends.word
	stops := " \t\r\n&<\""
	from := start
	if colon := bytes.IndexByte(text[name:start], ':') >= 0; header || colon && startsLine(text[:name]) {
		end = &ends.line
		stops = "\r\n"
	} else if scheme := authScheme.Find(value); scheme != nil {
		from += len(scheme)
	}
	if from >= *end {
		*end = len(text)
		if length := bytes.IndexAny(text[from:], stops); length >= 0 {
			*end = from + length
		}
	}
	return start, *end
}

// startsLine reports whether only spaces separate the end of text from the start of its line.
func startsLine(text []byte) bool {
	text = bytes.TrimRight(text, " \t")
	return len(text) == 0 || text[len(text)-1] == '\n' || text[len(text)-1] == '\r'
}

// quotedEnd returns the length of a quoted value. quote is the quote that opened
// it, with the backslashes before it when the text is an escaped string.
func quotedEnd(value []byte, quote []byte) int {
	depth := len(quote) - 1
	slashes := 0
	for i, c := range value {
		if c == '\\' {
			slashes++
			continue
		}
		// Fewer backslashes end the string around this one, and whole escaped
		// backslashes may come before the closing quote.
		if c == quote[depth] && (slashes <= depth || (slashes-depth)%(2*(depth+1)) == 0) {
			return i - min(slashes, depth)
		}
		slashes = 0
	}
	return len(value)
}

// valueEnd returns the index just past the JSON value starting at start.
func valueEnd(body []byte, start int) int {
	depth := 0
	inString := false
	for i := start; i < len(body); i++ {
		c := body[i]
		switch {
		case inString:
			if c == '\\' {
				i++
			} else if c == '"' {
				inString = false
				if depth == 0 {
					return i + 1
				}
			}
		case c == '"':
			inString = true
		case c == '{' || c == '[':
			depth++
		case c == '}' || c == ']':
			if depth == 0 {
				return i
			}
			depth--
			if depth == 0 {
				return i + 1
			}
		case depth == 0 && (c == ',' || c == ' ' || c == '\t' || c == '\r' || c == '\n'):
			return i
		}
	}
	return len(body)
}

func readBody(body io.ReadCloser) ([]byte, io.ReadCloser, error) {
	data, err := io.ReadAll(body)
	body.Close()
	return data, io.NopCloser(bytes.NewReader(data)), err
}

// redactedRequest returns a copy of req to dump. req keeps a readable body with
// its original bytes.
func redactedRequest(req *http.Request, body bool) (*http.Request, error) {
	redacted := req.Clone(req.Context())
	redacted.URL = URL(req.URL)
	redacted.Header = Headers(req.Header)
	if !body || req.Body == nil || req.Body == http.NoBody {
		return redacted, nil
	}
	data, restored, err := readBody(req.Body)
	req.Body = restored
	if err != nil {
		return nil, err
	}
	data = Body(data)
	redacted.Body = io.NopCloser(bytes.NewReader(data))
	redacted.GetBody = nil
	redacted.ContentLength = int64(len(data))
	return redacted, nil
}

// DumpRequest is [httputil.DumpRequest] with secrets replaced.
func DumpRequest(req *http.Request, body bool) ([]byte, error) {
	redacted, err := redactedRequest(req, body)
	if err != nil {
		return nil, err
	}
	return httputil.DumpRequest(redacted, body)
}

// DumpRequestOut is [httputil.DumpRequestOut] with secrets replaced.
func DumpRequestOut(req *http.Request, body bool) ([]byte, error) {
	redacted, err := redactedRequest(req, body)
	if err != nil {
		return nil, err
	}
	return httputil.DumpRequestOut(redacted, body)
}

// DumpResponse is [httputil.DumpResponse] with secrets replaced. resp keeps a
// readable body with its original bytes.
func DumpResponse(resp *http.Response, body bool) ([]byte, error) {
	redacted := *resp
	redacted.Header = Headers(resp.Header)
	if body && resp.Body != nil && resp.Body != http.NoBody {
		data, restored, err := readBody(resp.Body)
		resp.Body = restored
		if err != nil {
			return nil, err
		}
		data = Body(data)
		redacted.Body = io.NopCloser(bytes.NewReader(data))
		if redacted.ContentLength > 0 {
			redacted.ContentLength = int64(len(data))
		}
	}
	return httputil.DumpResponse(&redacted, body)
}

// WriteParams writes params as JSON with secrets replaced, for the Format methods
// of params that hold a secret. Nothing is written from a value that can't be marshaled.
func WriteParams(w io.Writer, params any) {
	data, err := json.Marshal(params)
	if err != nil {
		io.WriteString(w, "(params omitted: "+placeholder+")")
		return
	}
	w.Write(Body(data))
}
