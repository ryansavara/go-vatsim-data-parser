// Package httpclient is the small HTTP helper shared by the vatsim and vnas
// packages: GET only, a caller supplied or default http.Client, optional
// retries, a per-attempt timeout, conditional requests and typed status errors.
package httpclient

import (
	"context"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	// DefaultTimeout is the per-attempt deadline of a new Client.
	DefaultTimeout = 30 * time.Second
	userAgent      = "go-vatsim-data-parser (+https://github.com/ryansavara/go-vatsim-data-parser)"

	// maxErrorBodyBytes caps how much of a failed response is retained on
	// StatusError and how much of it is read from the connection.
	maxErrorBodyBytes = 2048
)

var (
	// ErrStatus is wrapped by every StatusError.
	ErrStatus     = errors.New("httpclient: unexpected status")
	errNilContext = errors.New("httpclient: nil context")
)

type StatusError struct {
	StatusCode int
	Status     string
	URL        string
	// Body holds at most maxErrorBodyBytes of the response body.
	Body []byte
	// RetryAfter is the delay the server asked for through the Retry-After
	// header. Zero when the header is absent or unparsable.
	RetryAfter time.Duration
}

func (e *StatusError) Error() string {
	msg := fmt.Sprintf("GET %s: %s", e.URL, e.Status)

	if body := snippet(e.Body); body != "" {
		msg += ": " + body
	}

	return msg
}

func (e *StatusError) Unwrap() error { return ErrStatus }

// IsStatus reports whether err is a StatusError whose code is one of codes.
// With no codes it reports whether err is any StatusError.
func IsStatus(err error, codes ...int) bool {
	statusErr, ok := errors.AsType[*StatusError](err)
	if !ok {
		return false
	}

	if len(codes) == 0 {
		return true
	}

	return slices.Contains(codes, statusErr.StatusCode)
}

// Validators are the HTTP cache validators of a previous response, used to make
// a request conditional. The zero value sends an unconditional request.
type Validators struct {
	ETag         string
	LastModified string
}

// Response is the result of a request that may be answered with 304 Not
// Modified.
type Response struct {
	Body        []byte
	NotModified bool
	Validators  Validators
}

// Client is a minimal GET-only HTTP client shared by the vatsim and vnas
// packages. The zero value sends unconditional requests with a default
// http.Client and no deadline.
type Client struct {
	// HTTP is the client used for requests. Leave nil to use an empty
	// http.Client, which uses http.DefaultTransport.
	HTTP *http.Client
	// Timeout bounds a single attempt through the request context. Zero
	// disables it.
	Timeout time.Duration
	// Retries is the number of extra attempts after a retryable failure.
	Retries int
	// RetryDelay is the fixed wait between attempts.
	RetryDelay time.Duration
}

func New() *Client {
	return &Client{
		HTTP:       &http.Client{},
		Timeout:    DefaultTimeout,
		RetryDelay: time.Second,
	}
}

// Get performs a GET request and returns the body, retrying transport errors
// and retryable statuses up to Retries times. Context cancellation stops the
// loop immediately.
func (c *Client) Get(ctx context.Context, url string) ([]byte, error) {
	resp, err := c.GetIfChanged(ctx, url, nil)
	if err != nil {
		return nil, err
	}

	return resp.Body, nil
}

// GetIfChanged performs a GET request and reports whether the resource changed.
//
// When validators carries the validators of a previous response they are sent
// as If-None-Match and If-Modified-Since. A 304 response is not an error: it
// returns a Response with NotModified set and an empty body. Any validators
// returned by the server are written back to validators, which must not be
// shared between concurrent callers.
func (c *Client) GetIfChanged(ctx context.Context, url string, validators *Validators) (Response, error) {
	if ctx == nil {
		return Response{}, errNilContext
	}

	err := ctx.Err()
	if err != nil {
		return Response{}, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return Response{}, err
	}

	req.Header.Set("Accept", "application/json, text/plain, */*")
	req.Header.Set("User-Agent", userAgent)
	setConditionalHeaders(req, validators)

	var lastErr error

	for attempt := 0; attempt <= max(c.Retries, 0); attempt++ {
		if attempt > 0 {
			err = sleep(ctx, retryDelay(c.RetryDelay, lastErr))
			if err != nil {
				return Response{}, err
			}
		}

		resp, err := c.attempt(ctx, req)
		if err == nil {
			updateValidators(validators, resp.Validators)

			return resp, nil
		}

		lastErr = err

		if ctx.Err() != nil || !retryable(err) {
			break
		}
	}

	return Response{}, lastErr
}

// GetJSON performs a GET request and decodes the JSON body into target.
func (c *Client) GetJSON(ctx context.Context, url string, target any) error {
	_, err := c.GetJSONIfChanged(ctx, url, nil, target)

	return err
}

// GetJSONIfChanged behaves like GetIfChanged and decodes the body into target
// when the resource changed. On 304 the target is left untouched.
func (c *Client) GetJSONIfChanged(ctx context.Context, url string, validators *Validators, target any) (Response, error) {
	resp, err := c.GetIfChanged(ctx, url, validators)
	if err != nil {
		return Response{}, err
	}

	if resp.NotModified {
		return resp, nil
	}

	err = json.Unmarshal(resp.Body, target)
	if err != nil {
		return Response{}, fmt.Errorf("decode response: %w", err)
	}

	return resp, nil
}

func (c *Client) attempt(ctx context.Context, req *http.Request) (Response, error) {
	if c.Timeout > 0 {
		var cancel context.CancelFunc

		ctx, cancel = context.WithTimeout(ctx, c.Timeout)
		defer cancel()
	}

	httpClient := c.HTTP
	if httpClient == nil {
		httpClient = &http.Client{}
	}

	resp, err := httpClient.Do(req.Clone(ctx))
	if err != nil {
		return Response{}, err
	}
	defer resp.Body.Close()

	body, err := readBody(resp)
	if err != nil {
		return Response{}, err
	}

	result := Response{
		NotModified: resp.StatusCode == http.StatusNotModified,
		Validators: Validators{
			ETag:         resp.Header.Get("ETag"),
			LastModified: resp.Header.Get("Last-Modified"),
		},
	}

	if result.NotModified {
		return result, nil
	}

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		if len(body) > maxErrorBodyBytes {
			body = body[:maxErrorBodyBytes]
		}

		return Response{}, &StatusError{
			StatusCode: resp.StatusCode,
			Status:     resp.Status,
			URL:        resp.Request.URL.String(),
			Body:       body,
			RetryAfter: parseRetryAfter(resp.Header.Get("Retry-After")),
		}
	}

	result.Body = body

	return result, nil
}

// readBody reads the response body. Successful responses are read in full, while
// error responses are capped at maxErrorBodyBytes so a large error page is never
// buffered whole.
func readBody(resp *http.Response) ([]byte, error) {
	var reader io.Reader = resp.Body

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		reader = io.LimitReader(resp.Body, maxErrorBodyBytes+1)
	}

	body, err := io.ReadAll(reader)
	if err != nil {
		return nil, fmt.Errorf("read response body: %w", err)
	}

	return body, nil
}

// parseRetryAfter accepts both forms of the Retry-After header: delay seconds and
// an HTTP date.
func parseRetryAfter(raw string) time.Duration {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0
	}

	seconds, atoiErr := strconv.Atoi(raw)
	if atoiErr == nil {
		if seconds <= 0 {
			return 0
		}

		return time.Duration(seconds) * time.Second
	}

	when, parseErr := http.ParseTime(raw)
	if parseErr != nil {
		return 0
	}

	delay := time.Until(when)
	if delay <= 0 {
		return 0
	}

	return delay
}

// retryDelay prefers a Retry-After the server sent, then falls back to the
// configured delay.
func retryDelay(base time.Duration, err error) time.Duration {
	statusErr, ok := errors.AsType[*StatusError](err)
	if ok && statusErr.RetryAfter > base {
		return statusErr.RetryAfter
	}

	return base
}

func setConditionalHeaders(req *http.Request, validators *Validators) {
	if validators == nil {
		return
	}

	if validators.ETag != "" {
		req.Header.Set("If-None-Match", validators.ETag)
	}

	if validators.LastModified != "" {
		req.Header.Set("If-Modified-Since", validators.LastModified)
	}
}

// updateValidators keeps the previous values when the server omits them, which
// is allowed on 304 responses.
func updateValidators(validators *Validators, latest Validators) {
	if validators == nil {
		return
	}

	if latest.ETag != "" {
		validators.ETag = latest.ETag
	}

	if latest.LastModified != "" {
		validators.LastModified = latest.LastModified
	}
}

func retryable(err error) bool {
	statusErr, ok := errors.AsType[*StatusError](err)
	if ok {
		switch statusErr.StatusCode {
		case http.StatusRequestTimeout, http.StatusTooManyRequests,
			http.StatusInternalServerError, http.StatusBadGateway,
			http.StatusServiceUnavailable, http.StatusGatewayTimeout:
			return true
		}

		return false
	}

	// Transport failures are usually transient, but certificate and missing host
	// errors never succeed on a second attempt.
	if _, ok := errors.AsType[x509.UnknownAuthorityError](err); ok {
		return false
	}

	if _, ok := errors.AsType[x509.HostnameError](err); ok {
		return false
	}

	if _, ok := errors.AsType[x509.CertificateInvalidError](err); ok {
		return false
	}

	dnsErr, isDNSErr := errors.AsType[*net.DNSError](err)
	if isDNSErr && dnsErr.IsNotFound {
		return false
	}

	return true
}

func sleep(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return ctx.Err()
	}

	timer := time.NewTimer(d)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func snippet(body []byte) string {
	const limit = 200

	text := strings.Join(strings.Fields(string(body)), " ")
	if len(text) > limit {
		cut := limit
		for cut > 0 && !utf8.RuneStart(text[cut]) {
			cut--
		}

		text = text[:cut] + "..."
	}

	return text
}
