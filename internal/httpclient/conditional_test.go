package httpclient

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

const testETag = `"v1"`

func TestGetIfChangedSendsValidators(t *testing.T) {
	var calls atomic.Int64

	var (
		firstETag         string
		firstLastModified string
		secondETag        string
		secondLastMod     string
	)

	srv := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if calls.Add(1) == 1 {
			firstETag = request.Header.Get("If-None-Match")
			firstLastModified = request.Header.Get("If-Modified-Since")
			writer.Header().Set("ETag", testETag)
			writer.Header().Set("Last-Modified", "Tue, 01 Jan 1980 00:00:00 GMT")
			_, _ = writer.Write([]byte("body"))

			return
		}

		secondETag = request.Header.Get("If-None-Match")
		secondLastMod = request.Header.Get("If-Modified-Since")
		// A conforming 304 may omit the validators.
		writer.WriteHeader(http.StatusNotModified)
	}))
	defer srv.Close()

	validators := &Validators{}

	first, err := newTestClient().GetIfChanged(context.Background(), srv.URL, validators)
	if err != nil {
		t.Fatalf("first GetIfChanged: %v", err)
	}

	if first.NotModified || string(first.Body) != "body" {
		t.Errorf("first response = %+v", first)
	}

	if validators.ETag != testETag || validators.LastModified == "" {
		t.Errorf("validators = %+v", validators)
	}

	if firstETag != "" || firstLastModified != "" {
		t.Errorf("unconditional request sent %q / %q", firstETag, firstLastModified)
	}

	second, err := newTestClient().GetIfChanged(context.Background(), srv.URL, validators)
	if err != nil {
		t.Fatalf("second GetIfChanged: %v", err)
	}

	if !second.NotModified {
		t.Errorf("second response = %+v, want NotModified", second)
	}

	if len(second.Body) != 0 {
		t.Errorf("304 carried a body: %q", second.Body)
	}

	if secondETag != testETag || secondLastMod == "" {
		t.Errorf("conditional request sent %q / %q", secondETag, secondLastMod)
	}

	if validators.ETag != testETag || validators.LastModified == "" {
		t.Errorf("validators were not retained across 304: %+v", validators)
	}

	if got := calls.Load(); got != 2 {
		t.Errorf("requests = %d, want 2", got)
	}
}

func TestGetIfChangedWithoutValidators(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if got := request.Header.Get("If-None-Match"); got != "" {
			t.Errorf("If-None-Match = %q, want empty", got)
		}

		if got := request.Header.Get("If-Modified-Since"); got != "" {
			t.Errorf("If-Modified-Since = %q, want empty", got)
		}

		_, _ = writer.Write([]byte(okBody))
	}))
	defer srv.Close()

	resp, err := newTestClient().GetIfChanged(context.Background(), srv.URL, nil)
	if err != nil {
		t.Fatalf("GetIfChanged: %v", err)
	}

	if string(resp.Body) != okBody {
		t.Errorf("body = %q", resp.Body)
	}
}

func TestGetIfChangedNotModifiedIsNotRetried(t *testing.T) {
	var calls atomic.Int64

	srv := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		writer.WriteHeader(http.StatusNotModified)
	}))
	defer srv.Close()

	client := newTestClient()
	client.Retries = 3

	resp, err := client.GetIfChanged(context.Background(), srv.URL, &Validators{ETag: testETag})
	if err != nil {
		t.Fatalf("GetIfChanged: %v", err)
	}

	if !resp.NotModified {
		t.Errorf("response = %+v, want NotModified", resp)
	}

	if got := calls.Load(); got != 1 {
		t.Errorf("requests = %d, want 1", got)
	}
}

func TestGetJSONIfChanged(t *testing.T) {
	var calls atomic.Int64

	srv := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if calls.Add(1) == 1 {
			writer.Header().Set("ETag", testETag)
			_, _ = writer.Write([]byte(`{"a":1}`))

			return
		}

		if got := request.Header.Get("If-None-Match"); got != testETag {
			t.Errorf("If-None-Match = %q", got)
		}

		writer.WriteHeader(http.StatusNotModified)
	}))
	defer srv.Close()

	validators := &Validators{}
	client := newTestClient()

	var target struct {
		A int `json:"a"`
	}

	resp, err := client.GetJSONIfChanged(context.Background(), srv.URL, validators, &target)
	if err != nil {
		t.Fatalf("first GetJSONIfChanged: %v", err)
	}

	if resp.NotModified || target.A != 1 {
		t.Errorf("first call = %+v, target = %+v", resp, target)
	}

	target.A = 42

	resp, err = client.GetJSONIfChanged(context.Background(), srv.URL, validators, &target)
	if err != nil {
		t.Fatalf("second GetJSONIfChanged: %v", err)
	}

	if !resp.NotModified {
		t.Errorf("second call = %+v, want NotModified", resp)
	}

	if target.A != 42 {
		t.Errorf("target was overwritten on 304: %+v", target)
	}
}

func TestGetIfChangedStatusError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(http.StatusNotFound)
		_, _ = writer.Write([]byte("gone"))
	}))
	defer srv.Close()

	_, err := newTestClient().GetIfChanged(context.Background(), srv.URL, &Validators{})
	if !IsStatus(err, http.StatusNotFound) {
		t.Fatalf("error = %v, want 404", err)
	}
}

func TestGetIfChangedNilContext(t *testing.T) {
	//nolint:staticcheck // a nil context is what the caller may pass by mistake.
	_, err := newTestClient().GetIfChanged(nil, "http://example.invalid", nil)
	if err == nil {
		t.Fatal("want error for nil context")
	}
}
