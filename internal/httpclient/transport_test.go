package httpclient

import (
	"compress/gzip"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestGetFollowsRedirects(t *testing.T) {
	target := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		_, _ = writer.Write([]byte("final"))
	}))
	defer target.Close()

	redirector := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, r *http.Request) {
		http.Redirect(writer, r, target.URL, http.StatusFound)
	}))
	defer redirector.Close()

	body, err := newTestClient().Get(context.Background(), redirector.URL)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}

	if string(body) != "final" {
		t.Errorf("body = %q", body)
	}
}

func TestGetRedirectLoopFails(t *testing.T) {
	var srv *httptest.Server

	srv = httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, r *http.Request) {
		http.Redirect(writer, r, srv.URL, http.StatusFound)
	}))
	defer srv.Close()

	client := newTestClient()
	client.Timeout = 2 * time.Second // plenty for the 10-hop redirect limit

	_, err := client.Get(context.Background(), srv.URL)
	if err == nil {
		t.Fatal("want an error for a redirect loop")
	}
}

func TestGetDecodesGzip(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			t.Errorf("Accept-Encoding = %q", r.Header.Get("Accept-Encoding"))
		}

		writer.Header().Set("Content-Encoding", "gzip")

		gz := gzip.NewWriter(writer)
		_, _ = gz.Write([]byte("compressed payload"))
		_ = gz.Close()
	}))
	defer srv.Close()

	body, err := newTestClient().Get(context.Background(), srv.URL)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}

	if string(body) != "compressed payload" {
		t.Errorf("body = %q, want the decompressed payload", body)
	}
}

func TestStatusErrorBodyTruncated(t *testing.T) {
	big := strings.Repeat("x", maxErrorBodyBytes*3)

	var calls atomic.Int64

	srv := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		writer.WriteHeader(http.StatusInternalServerError)
		_, _ = writer.Write([]byte(big))
	}))
	defer srv.Close()

	_, err := newTestClient().Get(context.Background(), srv.URL)

	statusErr, ok := errors.AsType[*StatusError](err)
	if !ok {
		t.Fatalf("error %v is not a *StatusError", err)
	}

	if len(statusErr.Body) != maxErrorBodyBytes {
		t.Errorf("retained body = %d bytes, want %d", len(statusErr.Body), maxErrorBodyBytes)
	}

	if len(statusErr.Error()) > 600 {
		t.Errorf("message length = %d, want compact", len(statusErr.Error()))
	}

	if got := calls.Load(); got != 1 {
		t.Errorf("requests = %d, want 1", got)
	}
}
