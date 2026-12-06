package vatsim

import (
	"net/http"
	"testing"
	"time"
)

func TestOptions(t *testing.T) {
	httpClient := &http.Client{Timeout: time.Second}
	client := NewClient(
		WithHTTPClient(httpClient),
		WithTimeout(3*time.Second),
		WithRetry(3, 250*time.Millisecond),
		WithDataFeedURL("https://feed.example.test/data.json"),
		WithSlurperURL("https://slurper.example.test/"),
	)

	if client.http.HTTP != httpClient {
		t.Error("WithHTTPClient did not install the client")
	}

	if client.http.Timeout != 3*time.Second {
		t.Errorf("Timeout = %s", client.http.Timeout)
	}

	if client.http.Retries != 3 || client.http.RetryDelay != 250*time.Millisecond {
		t.Errorf("retry settings = %d/%s", client.http.Retries, client.http.RetryDelay)
	}

	if client.dataFeedURL != "https://feed.example.test/data.json" {
		t.Errorf("dataFeedURL = %q", client.dataFeedURL)
	}

	if client.slurperURL != "https://slurper.example.test/" {
		t.Errorf("slurperURL = %q", client.slurperURL)
	}
}

func TestOptionsClampNegativeValues(t *testing.T) {
	client := NewClient(WithRetry(-5, -time.Second), WithHTTPClient(nil), WithTimeout(0))
	if client.http.Retries != 0 || client.http.RetryDelay != 0 {
		t.Errorf("retry settings = %d/%s, want 0/0", client.http.Retries, client.http.RetryDelay)
	}

	if client.http.HTTP == nil {
		t.Error("WithHTTPClient(nil) removed the client")
	}

	if client.http.Timeout != 0 {
		t.Errorf("Timeout = %s, want 0", client.http.Timeout)
	}
}
