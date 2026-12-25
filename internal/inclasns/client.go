package inclasns

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"
)

const (
	defaultRetryDelay = 400 * time.Millisecond
	maxRedirects      = 4

	// maxBodyBytes bounds one response. The largest live one has 0.5 MB.
	maxBodyBytes = 4 << 20

	// maxConcurrentDownloads is shared by all calls of a client.
	maxConcurrentDownloads = 3

	// INCLASNS is updated every quarter.
	dataTTL     = time.Hour
	messagesTTL = 6 * time.Hour

	cacheMaxItems = 64
	cacheMaxBytes = 16 << 20
)

// nonRetryableError marks failures raised inside the HTTP transport or redirect guard
// so that their message survives http.Client wrapping.
type nonRetryableError struct{ err error }

func (e *nonRetryableError) Error() string { return e.err.Error() }
func (e *nonRetryableError) Unwrap() error { return e.err }

// localDeadlineError marks a failure that only concerns the caller: its deadline is too
// close to wait for a retry. Other callers of the same response must not receive it.
type localDeadlineError struct{ err *UpstreamError }

func (e *localDeadlineError) Error() string { return e.err.Error() }
func (e *localDeadlineError) Unwrap() error { return e.err }

// Client is a hardened read-only HTTP client for INCLASNS.
type Client struct {
	baseURL    string
	configErr  error
	httpClient *http.Client
	transport  *http.Transport
	slots      chan struct{}
	retryDelay time.Duration
	now        func() time.Time
	cache      *responseCache
	maxBody    int64
}

// ClientOption configures a Client.
type ClientOption func(*Client)

// WithBaseURL points the client at a loopback server. Any other value makes every
// request fail with a ValidationError.
func WithBaseURL(raw string) ClientOption {
	return func(c *Client) { c.baseURL, c.configErr = ValidateLoopbackBaseURL(raw) }
}

// WithRetryDelay overrides the default wait before the single HTTP 503 retry.
func WithRetryDelay(d time.Duration) ClientOption {
	return func(c *Client) { c.retryDelay = max(d, 0) }
}

// WithNowFunc overrides the clock used for cache expiry and Retry-After dates.
func WithNowFunc(fn func() time.Time) ClientOption {
	return func(c *Client) { c.now = fn }
}

// NewClient constructs a hardened read-only client for the official origin, unless
// WithBaseURL selects a loopback server.
func NewClient(opts ...ClientOption) *Client {
	c := &Client{
		baseURL:    DefaultBaseURL,
		slots:      make(chan struct{}, maxConcurrentDownloads),
		retryDelay: defaultRetryDelay,
		now:        time.Now,
		maxBody:    maxBodyBytes,
	}
	for _, opt := range opts {
		opt(c)
	}
	c.cache = newResponseCache(cacheMaxItems, cacheMaxBytes, func() time.Time { return c.now() })

	tr := http.DefaultTransport.(*http.Transport).Clone()
	// net/http replays a request silently when a reused connection fails, which would
	// bypass the retry policy.
	tr.DisableKeepAlives = true
	tr.ForceAttemptHTTP2 = false
	tr.TLSNextProto = map[string]func(string, *tls.Conn) http.RoundTripper{}
	// The cloned TLS configuration still offers h2, and a server that picks it would answer
	// with frames that this transport cannot read.
	if tr.TLSClientConfig == nil {
		tr.TLSClientConfig = &tls.Config{}
	} else {
		tr.TLSClientConfig = tr.TLSClientConfig.Clone()
	}
	tr.TLSClientConfig.MinVersion = tls.VersionTLS12
	tr.TLSClientConfig.NextProtos = []string{"http/1.1"}
	tr.DisableCompression = true
	if c.Loopback() {
		tr.Proxy = nil
		tr.DialContext = makeLoopbackDialContext(tr.DialContext)
	}
	c.transport = tr
	c.httpClient = &http.Client{Transport: tr, CheckRedirect: makeRedirectChecker(c.baseURL)}
	return c
}

// Loopback reports whether the client uses a loopback override instead of the official origin.
func (c *Client) Loopback() bool { return c.baseURL != DefaultBaseURL }

func (c *Client) source(path string, fetchedAt time.Time, cached bool) Source {
	s := Source{
		Provider:    AttributionText,
		Terms:       TermsURL,
		URL:         c.baseURL + path,
		RetrievedAt: fetchedAt.UTC().Format(time.RFC3339),
		UpdateNote:  updateNote,
		Cached:      cached,
	}
	if c.Loopback() {
		s.Transport = TransportLocalLoopbackOverride
	}
	return s
}

// open performs a GET and returns a 200 response, whose body the caller must close. It
// retries once, and only after an HTTP 503 with an acceptable Retry-After.
func (c *Client) open(ctx context.Context, path, label string) (*http.Response, error) {
	for attempt := 0; ; attempt++ {
		resp, err := c.send(ctx, path, label)
		if err != nil {
			return nil, err
		}
		if resp.StatusCode == http.StatusOK {
			return resp, nil
		}
		hint, wait, ok, present := parseRetryAfterHeaders(resp.Header.Values("Retry-After"), c.now())
		resp.Body.Close()
		if resp.StatusCode != http.StatusServiceUnavailable || !ok || attempt > 0 {
			return nil, statusError(resp.StatusCode, hint, label)
		}
		if !present {
			wait = c.retryDelay
		}
		if dl, has := ctx.Deadline(); has && time.Until(dl) <= wait {
			return nil, &localDeadlineError{statusError(resp.StatusCode, hint, label)}
		}
		timer := time.NewTimer(wait)
		select {
		case <-timer.C:
		case <-ctx.Done():
			timer.Stop()
			return nil, ctx.Err()
		}
	}
}

func statusError(status int, retryAfter, label string) *UpstreamError {
	e := &UpstreamError{StatusCode: status}
	switch status {
	case http.StatusForbidden, http.StatusTooManyRequests:
		e.Blocked, e.RetryAfter = true, retryAfter
		e.Message = fmt.Sprintf("INCLASNS blocked or rate-limited %s (HTTP %d)", label, status)
	case http.StatusServiceUnavailable:
		e.RetryAfter = retryAfter
		e.Message = "the INCLASNS service is unavailable for " + label + " (HTTP 503)"
	default:
		e.Message = fmt.Sprintf("INCLASNS returned unexpected HTTP %d for %s", status, label)
	}
	return e
}

func (c *Client) send(ctx context.Context, path, label string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return nil, &UpstreamError{Message: "failed to build the request for " + label}
	}
	req.Header.Set("User-Agent", UserAgent)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Accept-Encoding", "identity")
	resp, err := c.httpClient.Do(req)
	if err == nil {
		return resp, nil
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	var guard *nonRetryableError
	var netErr net.Error
	switch {
	case errors.As(err, &guard):
		return nil, guard.err
	case isMalformedRedirectError(err):
		return nil, &UpstreamError{Message: "upstream returned a malformed redirect target for " + label}
	case isPermanentTLSError(err):
		return nil, &UpstreamError{Message: "TLS verification failed fetching " + label}
	case errors.As(err, &netErr) && netErr.Timeout():
		return nil, context.DeadlineExceeded
	}
	return nil, &UpstreamError{Message: "network error fetching " + label}
}

// fetch returns a parsed response through the in-process cache. parse reads the body as a
// stream; a response is cached only if parse accepts it.
func fetch[T any](ctx context.Context, c *Client, path, label string, ttl time.Duration, parse func(io.Reader) (T, int, error)) (T, time.Time, bool, error) {
	var zero T
	p, cached, err := c.cache.get(ctx, path, ttl, func(ctx context.Context) (payload, error) {
		if c.configErr != nil {
			return payload{}, c.configErr
		}
		select {
		case c.slots <- struct{}{}:
			defer func() { <-c.slots }()
		case <-ctx.Done():
			return payload{}, ctx.Err()
		}
		resp, err := c.open(ctx, path, label)
		if err != nil {
			return payload{}, err
		}
		defer resp.Body.Close()
		if enc := resp.Header.Get("Content-Encoding"); enc != "" && !strings.EqualFold(enc, "identity") {
			return payload{}, &UpstreamError{Message: "INCLASNS returned an unexpected content encoding for " + label}
		}
		if resp.ContentLength > c.maxBody {
			return payload{}, readError(ctx, errBodyTooLarge, label)
		}
		v, size, err := parse(newCappedReader(contextReader{ctx, resp.Body}, c.maxBody))
		if err != nil {
			return payload{}, readError(ctx, err, label)
		}
		return payload{value: v, size: size, fetchedAt: c.now()}, nil
	})
	if err != nil {
		return zero, time.Time{}, false, err
	}
	return p.value.(T), p.fetchedAt, cached, nil
}

// contextReader stops a read loop as soon as its context ends.
type contextReader struct {
	ctx context.Context
	r   io.Reader
}

func (r contextReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.r.Read(p)
}

var errBodyTooLarge = errors.New("body exceeds the safety limit")

// cappedReader fails with errBodyTooLarge, instead of a silent EOF, once the source
// yields more than the cap.
type cappedReader struct{ lr *io.LimitedReader }

func newCappedReader(r io.Reader, limit int64) *cappedReader {
	return &cappedReader{lr: &io.LimitedReader{R: r, N: limit + 1}}
}

func (r *cappedReader) Read(p []byte) (int, error) {
	n, err := r.lr.Read(p)
	if r.lr.N <= 0 {
		return 0, errBodyTooLarge
	}
	return n, err
}

// formatError reports a response that does not have the expected structure.
type formatError struct{ msg string }

func (e *formatError) Error() string { return e.msg }

func formatErrorf(format string, args ...any) error {
	return &formatError{msg: fmt.Sprintf(format, args...)}
}

// readError maps a reading or parsing failure to a public error without echoing details.
func readError(ctx context.Context, err error, label string) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	var up *UpstreamError
	var bad *formatError
	switch {
	case errors.As(err, &up):
		return up
	case errors.As(err, &bad):
		return &UpstreamError{Message: fmt.Sprintf("unexpected format in %s: %s", label, bad.msg)}
	case errors.Is(err, errBodyTooLarge):
		return &UpstreamError{Message: "the INCLASNS response exceeded the size safety limit for " + label}
	}
	return &UpstreamError{Message: "truncated or corrupt response reading " + label}
}
