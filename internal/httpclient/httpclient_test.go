package httpclient

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

var errUnrelated = errors.New("unrelated failure")

const okBody = "ok"

func newTestClient() *Client {
	client := New()
	client.RetryDelay = time.Millisecond

	return client
}

func TestGetSuccess(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("User-Agent"); got != userAgent {
			t.Errorf("User-Agent = %q", got)
		}

		if got := r.Header.Get("Accept"); !strings.Contains(got, "application/json") {
			t.Errorf("Accept = %q", got)
		}

		_, _ = writer.Write([]byte("hello"))
	}))
	defer srv.Close()

	body, err := newTestClient().Get(context.Background(), srv.URL)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}

	if string(body) != "hello" {
		t.Errorf("body = %q", body)
	}
}

func TestGetJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		_, _ = writer.Write([]byte(`{"a":1,"b":"two"}`))
	}))
	defer srv.Close()

	var got struct {
		A int    `json:"a"`
		B string `json:"b"`
	}

	err := newTestClient().GetJSON(context.Background(), srv.URL, &got)
	if err != nil {
		t.Fatalf("GetJSON: %v", err)
	}

	if got.A != 1 || got.B != "two" {
		t.Errorf("payload = %+v", got)
	}
}

func TestGetJSONDecodeError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		_, _ = writer.Write([]byte(`{`))
	}))
	defer srv.Close()

	var got struct{}

	err := newTestClient().GetJSON(context.Background(), srv.URL, &got)
	if err == nil {
		t.Fatal("want decode error")
	}
}

func TestGetStatusError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(http.StatusTeapot)
		_, _ = writer.Write([]byte("short\nand stout"))
	}))
	defer srv.Close()

	_, err := newTestClient().Get(context.Background(), srv.URL)

	statusErr, ok := errors.AsType[*StatusError](err)
	if !ok {
		t.Fatalf("error %v is not a *StatusError", err)
	}

	if statusErr.StatusCode != http.StatusTeapot || string(statusErr.Body) != "short\nand stout" {
		t.Errorf("status = %d, body = %q", statusErr.StatusCode, statusErr.Body)
	}

	if !strings.Contains(statusErr.Error(), srv.URL) || !strings.Contains(statusErr.Error(), "short and stout") {
		t.Errorf("message = %q", statusErr.Error())
	}

	if !errors.Is(err, ErrStatus) {
		t.Error("errors.Is(err, ErrStatus) = false")
	}

	if !IsStatus(err, http.StatusTeapot) || IsStatus(err, http.StatusNotFound) {
		t.Error("IsStatus mismatch")
	}
}

func TestIsStatusWithoutCodes(t *testing.T) {
	if IsStatus(nil) || IsStatus(errUnrelated) {
		t.Error("IsStatus must ignore nil and unrelated errors")
	}

	if !IsStatus(&StatusError{StatusCode: 500}) {
		t.Error("IsStatus(status error) = false")
	}

	if !IsStatus(fmt.Errorf("wrapped: %w", &StatusError{StatusCode: 503})) {
		t.Error("IsStatus(wrapped) = false")
	}
}

func TestGetRetriesRetryableStatuses(t *testing.T) {
	for _, status := range []int{408, 429, 500, 502, 503, 504} {
		t.Run(strconv.Itoa(status), func(t *testing.T) {
			var calls atomic.Int64

			srv := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
				if calls.Add(1) < 3 {
					writer.WriteHeader(status)

					return
				}

				_, _ = writer.Write([]byte(okBody))
			}))
			defer srv.Close()

			client := newTestClient()
			client.Retries = 2

			body, err := client.Get(context.Background(), srv.URL)
			if err != nil {
				t.Fatalf("Get: %v", err)
			}

			if string(body) != okBody {
				t.Errorf("body = %q", body)
			}

			if got := calls.Load(); got != 3 {
				t.Errorf("requests = %d, want 3", got)
			}
		})
	}
}

func TestGetDoesNotRetryClientErrors(t *testing.T) {
	for _, status := range []int{400, 401, 403, 404, 410, 422, 501} {
		t.Run(strconv.Itoa(status), func(t *testing.T) {
			var calls atomic.Int64

			srv := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
				calls.Add(1)
				writer.WriteHeader(status)
			}))
			defer srv.Close()

			client := newTestClient()
			client.Retries = 3

			_, err := client.Get(context.Background(), srv.URL)
			if err == nil {
				t.Fatal("want error")
			}

			if got := calls.Load(); got != 1 {
				t.Errorf("requests = %d, want 1", got)
			}
		})
	}
}

func TestGetClampsNegativeRetries(t *testing.T) {
	var calls atomic.Int64

	srv := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		writer.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()

	client := newTestClient()
	client.Retries = -5

	_, err := client.Get(context.Background(), srv.URL)
	if err == nil {
		t.Fatal("want error")
	}

	if got := calls.Load(); got != 1 {
		t.Errorf("requests = %d, want 1", got)
	}
}

func TestGetTransportErrorIsRetried(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {}))
	url := srv.URL
	srv.Close()

	client := newTestClient()
	client.Retries = 1

	_, err := client.Get(context.Background(), url)
	if err == nil {
		t.Fatal("want error")
	}

	if errors.Is(err, ErrStatus) {
		t.Errorf("error = %v, want a transport error", err)
	}
}

func TestGetStopsRetryingWhenContextCancelled(t *testing.T) {
	var calls atomic.Int64

	srv := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		writer.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()

	client := newTestClient()
	client.Retries = 10
	client.RetryDelay = 50 * time.Millisecond

	start := time.Now()

	_, err := client.Get(ctx, srv.URL)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("error = %v, want context.DeadlineExceeded", err)
	}

	if elapsed := time.Since(start); elapsed > time.Second {
		t.Errorf("retry loop ignored the context, took %s", elapsed)
	}

	if got := calls.Load(); got > 2 {
		t.Errorf("requests = %d, retry loop did not stop promptly", got)
	}
}

func TestGetTimeoutPerAttempt(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		time.Sleep(100 * time.Millisecond)

		_, _ = writer.Write([]byte("late"))
	}))
	defer srv.Close()

	client := newTestClient()
	client.Timeout = 10 * time.Millisecond

	_, err := client.Get(context.Background(), srv.URL)
	if err == nil {
		t.Fatal("want timeout error")
	}

	// A zero timeout disables the per-attempt deadline.
	client.Timeout = 0

	body, err := client.Get(context.Background(), srv.URL)
	if err != nil || string(body) != "late" {
		t.Fatalf("Get without timeout = %q, %v", body, err)
	}
}

func TestGetWithNilHTTPClient(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		_, _ = writer.Write([]byte(okBody))
	}))
	defer srv.Close()

	client := newTestClient()
	client.HTTP = nil

	body, err := client.Get(context.Background(), srv.URL)
	if err != nil || string(body) != okBody {
		t.Fatalf("Get = %q, %v", body, err)
	}
}

func TestGetInvalidURL(t *testing.T) {
	_, err := newTestClient().Get(context.Background(), "://bad url")
	if err == nil {
		t.Fatal("want error")
	}
}

func TestSleep(t *testing.T) {
	err := sleep(context.Background(), 0)
	if err != nil {
		t.Errorf("sleep(0) = %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err = sleep(ctx, time.Second)
	if !errors.Is(err, context.Canceled) {
		t.Errorf("sleep(cancelled) = %v", err)
	}

	start := time.Now()

	err = sleep(context.Background(), 5*time.Millisecond)
	if err != nil {
		t.Errorf("sleep = %v", err)
	}

	if elapsed := time.Since(start); elapsed < 5*time.Millisecond {
		t.Errorf("sleep returned after %s", elapsed)
	}
}

func TestSnippet(t *testing.T) {
	if got := snippet([]byte("  a\n\nb  ")); got != "a b" {
		t.Errorf("snippet = %q", got)
	}

	long := strings.Repeat("x", 500)
	if got := snippet([]byte(long)); len(got) != 203 || !strings.HasSuffix(got, "...") {
		t.Errorf("snippet length = %d", len(got))
	}
}

func TestNewDefaults(t *testing.T) {
	client := New()
	if client.HTTP == nil || client.HTTP == http.DefaultClient {
		t.Error("New must use its own http.Client")
	}

	if client.Timeout != DefaultTimeout || client.Retries != 0 || client.RetryDelay != time.Second {
		t.Errorf("defaults = %s/%d/%s", client.Timeout, client.Retries, client.RetryDelay)
	}
}
