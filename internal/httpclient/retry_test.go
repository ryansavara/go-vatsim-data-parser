package httpclient

import (
	"context"
	"crypto/x509"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"
	"unicode/utf8"
)

// trackingReader counts how much of a body the client actually reads.
type trackingReader struct {
	remaining int
	read      int
}

func (r *trackingReader) Read(buf []byte) (int, error) {
	if r.remaining == 0 {
		return 0, io.EOF
	}

	if len(buf) > r.remaining {
		buf = buf[:r.remaining]
	}

	for i := range buf {
		buf[i] = 'x'
	}

	r.remaining -= len(buf)
	r.read += len(buf)

	return len(buf), nil
}

func TestReadBodyCapsErrorResponses(t *testing.T) {
	reader := &trackingReader{remaining: maxErrorBodyBytes * 4}
	resp := &http.Response{StatusCode: http.StatusBadGateway, Body: io.NopCloser(reader)}

	body, err := readBody(resp)
	if err != nil {
		t.Fatalf("readBody: %v", err)
	}

	if len(body) != maxErrorBodyBytes+1 {
		t.Errorf("retained body = %d bytes, want %d", len(body), maxErrorBodyBytes+1)
	}

	if reader.read > maxErrorBodyBytes+1 {
		t.Errorf("read %d bytes from the connection, want at most %d",
			reader.read, maxErrorBodyBytes+1)
	}
}

func TestReadBodyKeepsSuccessResponsesWhole(t *testing.T) {
	const size = maxErrorBodyBytes * 4

	reader := &trackingReader{remaining: size}
	resp := &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(reader)}

	body, err := readBody(resp)
	if err != nil {
		t.Fatalf("readBody: %v", err)
	}

	if len(body) != size {
		t.Errorf("body = %d bytes, want %d", len(body), size)
	}
}

func TestParseRetryAfter(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want time.Duration
	}{
		{name: "empty", raw: "", want: 0},
		{name: "seconds", raw: "7", want: 7 * time.Second},
		{name: "zero seconds", raw: "0", want: 0},
		{name: "negative seconds", raw: "-3", want: 0},
		{name: "garbage", raw: "soon", want: 0},
		{name: "past date", raw: "Mon, 02 Jan 2006 15:04:05 GMT", want: 0},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := parseRetryAfter(tc.raw); got != tc.want {
				t.Errorf("parseRetryAfter(%q) = %s, want %s", tc.raw, got, tc.want)
			}
		})
	}

	future := time.Now().Add(30 * time.Second).UTC().Format(http.TimeFormat)
	if got := parseRetryAfter(future); got <= 0 || got > 30*time.Second {
		t.Errorf("parseRetryAfter(future date) = %s", got)
	}
}

func TestRetryDelayPrefersRetryAfter(t *testing.T) {
	base := 10 * time.Millisecond

	if got := retryDelay(base, errUnrelated); got != base {
		t.Errorf("retryDelay(unrelated) = %s, want %s", got, base)
	}

	statusErr := &StatusError{StatusCode: http.StatusTooManyRequests, RetryAfter: time.Second}
	if got := retryDelay(base, statusErr); got != time.Second {
		t.Errorf("retryDelay(Retry-After) = %s, want 1s", got)
	}

	shortErr := &StatusError{StatusCode: http.StatusTooManyRequests, RetryAfter: time.Millisecond}
	if got := retryDelay(base, shortErr); got != base {
		t.Errorf("retryDelay(short Retry-After) = %s, want %s", got, base)
	}
}

func TestGetHonoursRetryAfter(t *testing.T) {
	var calls atomic.Int64

	srv := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		if calls.Add(1) == 1 {
			writer.Header().Set("Retry-After", "1")
			writer.WriteHeader(http.StatusTooManyRequests)

			return
		}

		_, _ = writer.Write([]byte(okBody))
	}))
	defer srv.Close()

	client := New()
	client.Retries = 1
	client.RetryDelay = time.Millisecond

	start := time.Now()

	body, err := client.Get(context.Background(), srv.URL)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}

	if string(body) != okBody {
		t.Errorf("body = %q", body)
	}

	if elapsed := time.Since(start); elapsed < time.Second {
		t.Errorf("retried after %s, want the 1s Retry-After honoured", elapsed)
	}

	if got := calls.Load(); got != 2 {
		t.Errorf("requests = %d, want 2", got)
	}
}

func TestRetryableClassifiesTransportErrors(t *testing.T) {
	certErr := &url.Error{Op: "Get", URL: "https://example.invalid", Err: x509.UnknownAuthorityError{}}
	if retryable(certErr) {
		t.Error("certificate errors are permanent and must not be retried")
	}

	notFound := &url.Error{Op: "Get", URL: "https://example.invalid",
		Err: &net.DNSError{Err: "no such host", Name: "example.invalid", IsNotFound: true}}
	if retryable(notFound) {
		t.Error("missing host errors are permanent and must not be retried")
	}

	transient := &net.DNSError{Err: "server misbehaving", Name: "example.invalid", IsTemporary: true}
	if !retryable(transient) {
		t.Error("temporary DNS errors are retryable")
	}

	if !retryable(io.ErrUnexpectedEOF) {
		t.Error("malformed responses are retryable")
	}
}

func TestSnippetKeepsValidUTF8(t *testing.T) {
	// Three byte runes straddle the byte limit, so a byte slice would cut one in
	// half.
	got := snippet([]byte(strings.Repeat("航", 300)))

	if !utf8.ValidString(got) {
		t.Errorf("snippet produced invalid UTF-8: %q", got)
	}

	if !strings.HasSuffix(got, "...") {
		t.Errorf("snippet = %q, want a truncated value", got)
	}
}
