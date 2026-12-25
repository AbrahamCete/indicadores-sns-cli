package inclasns

import (
	"context"
	"crypto/tls"
	"errors"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/AbrahamCete/indicadores-sns-cli/internal/inclasnstest"
)

func newTestClient(t *testing.T) (*Client, *inclasnstest.Server) {
	t.Helper()
	srv := inclasnstest.New(t)
	return NewClient(WithBaseURL(srv.URL), WithRetryDelay(0)), srv
}

func fetchErr(c *Client) error {
	_, _, _, err := c.messages(context.Background())
	return err
}

func TestValidateLoopbackBaseURL(t *testing.T) {
	good := map[string]string{
		"http://localhost:8080":     "http://localhost:8080",
		"http://LOCALHOST:8080/":    "http://localhost:8080",
		" http://127.0.0.1:1 ":      "http://127.0.0.1:1",
		"https://[::1]:443":         "https://[::1]:443",
		"http://[::ffff:127.0.0.1]": "http://127.0.0.1",
	}
	for in, want := range good {
		if got, err := ValidateLoopbackBaseURL(in); err != nil || got != want {
			t.Errorf("%q = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, in := range []string{
		"", "  ", "localhost:80", "ftp://localhost", "http://example.com", "http://localhost.example.com",
		"http://127.0.0.1.nip.io", "http://user:pw@localhost", "http://localhost/path", "http://localhost?x=1",
		"http://localhost#f", "http://localhost:", "http://localhost:0", "http://localhost:99999", "http://10.0.0.1",
		"http://0.0.0.0", "http://loc\u202ealhost", "http://\u212aocalhost", "https://inclasns.sanidad.gob.es",
	} {
		var bad *ValidationError
		if got, err := ValidateLoopbackBaseURL(in); !errors.As(err, &bad) {
			t.Errorf("%q accepted as %q", in, got)
		}
	}
}

func TestInvalidBaseURLOptionFailsClosed(t *testing.T) {
	var bad *ValidationError
	if err := fetchErr(NewClient(WithBaseURL("http://example.com"))); !errors.As(err, &bad) {
		t.Fatalf("err = %v", err)
	}
}

func TestRequestShape(t *testing.T) {
	c, srv := newTestClient(t)
	srv.Before = func(w http.ResponseWriter, r *http.Request) bool {
		if r.Method != http.MethodGet || r.Header.Get("User-Agent") != UserAgent || r.Header.Get("Accept-Encoding") != "identity" || r.Header.Get("Cookie") != "" {
			t.Errorf("request = %s %v", r.Method, r.Header)
		}
		http.SetCookie(w, &http.Cookie{Name: "cookiesession1", Value: "x"})
		return false
	}
	if _, err := c.Indicators(context.Background(), IndicatorsQuery{Limit: 1}); err != nil {
		t.Fatal(err)
	}
}

func TestLoopbackIgnoresProxyAndAcceptsMixedCaseLocalhost(t *testing.T) {
	var proxied atomic.Int32
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		proxied.Add(1)
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer proxy.Close()
	t.Setenv("HTTP_PROXY", proxy.URL)
	t.Setenv("NO_PROXY", "")
	srv := inclasnstest.New(t)
	u, _ := url.Parse(srv.URL)
	c := NewClient(WithBaseURL("http://LOCALHOST:" + u.Port()))
	if tr := c.transport; tr.Proxy != nil {
		t.Error("loopback transport has a proxy")
	}
	if err := fetchErr(c); err != nil || proxied.Load() != 0 {
		t.Fatalf("err = %v, proxied = %d", err, proxied.Load())
	}
}

func TestLoopbackDialerRefusesOtherHosts(t *testing.T) {
	dial := makeLoopbackDialContext(nil)
	for _, addr := range []string{"example.com:80", "10.0.0.1:80", "bad"} {
		if conn, err := dial(context.Background(), "tcp", addr); err == nil {
			conn.Close()
			t.Errorf("dialed %s", addr)
		}
	}
}

func TestStatusAndRetryPolicy(t *testing.T) {
	overflow := "99999999999999999999"
	tests := []struct {
		name       string
		status     int
		retryAfter []string
		hits       int32
		blocked    bool
	}{
		{"403", 403, nil, 1, true},
		{"429", 429, []string{"1"}, 1, true},
		{"400", 400, nil, 1, false},
		{"404", 404, nil, 1, false},
		{"500", 500, nil, 1, false},
		{"502", 502, nil, 1, false},
		{"504", 504, nil, 1, false},
		{"204", 204, nil, 1, false},
		{"503 without hint", 503, nil, 2, false},
		{"503 with zero", 503, []string{"0"}, 2, false},
		{"503 repeated equal", 503, []string{"0", "0"}, 2, false},
		{"503 past date", 503, []string{"Mon, 02 Jan 2006 15:04:05 GMT"}, 2, false},
		{"503 blank", 503, []string{""}, 1, false},
		{"503 conflicting", 503, []string{"0", "1"}, 1, false},
		{"503 too long", 503, []string{"6"}, 1, false},
		{"503 int64 overflow", 503, []string{overflow}, 1, false},
		{"503 duration overflow", 503, []string{"9223372036854775807"}, 1, false},
		{"503 negative", 503, []string{"-1"}, 1, false},
		{"503 fraction", 503, []string{"0.5"}, 1, false},
		{"503 far date", 503, []string{"Fri, 01 Jan 2100 00:00:00 GMT"}, 1, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, srv := newTestClient(t)
			srv.Before = func(w http.ResponseWriter, _ *http.Request) bool {
				for _, v := range tt.retryAfter {
					w.Header().Add("Retry-After", v)
				}
				w.WriteHeader(tt.status)
				return true
			}
			err := fetchErr(c)
			var up *UpstreamError
			if !errors.As(err, &up) || up.StatusCode != tt.status || up.Blocked != tt.blocked {
				t.Fatalf("err = %#v", err)
			}
			if srv.Hits.Load() != tt.hits {
				t.Errorf("hits = %d, want %d", srv.Hits.Load(), tt.hits)
			}
		})
	}
}

func Test503ThenSuccess(t *testing.T) {
	c, srv := newTestClient(t)
	srv.Before = func(w http.ResponseWriter, _ *http.Request) bool {
		if srv.Hits.Load() == 1 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return true
		}
		return false
	}
	if _, err := c.Indicators(context.Background(), IndicatorsQuery{Limit: 1}); err != nil {
		t.Fatal(err)
	}
}

func TestNetworkFailuresAreNotRetried(t *testing.T) {
	quiet := log.New(io.Discard, "", 0)
	t.Run("dropped connection", func(t *testing.T) {
		c, srv := newTestClient(t)
		srv.Before = func(http.ResponseWriter, *http.Request) bool { panic(http.ErrAbortHandler) }
		if err := fetchErr(c); err == nil || srv.Hits.Load() != 1 {
			t.Fatalf("err = %v, hits = %d", err, srv.Hits.Load())
		}
	})
	t.Run("TLS", func(t *testing.T) {
		var conns atomic.Int32
		srv := httptest.NewUnstartedServer(http.NotFoundHandler())
		srv.Config.ErrorLog = quiet
		srv.StartTLS()
		defer srv.Close()
		c := NewClient(WithBaseURL(srv.URL))
		tr := c.transport
		dial := tr.DialContext
		tr.DialContext = countingDial(dial, &conns)
		err := fetchErr(c)
		if err == nil || !strings.Contains(err.Error(), "TLS") || conns.Load() != 1 {
			t.Fatalf("err = %v, connections = %d", err, conns.Load())
		}
	})
}

func TestBodyLimitsAndEncoding(t *testing.T) {
	body := inclasnstest.New(t).Messages()
	for name, tt := range map[string]struct {
		limit   int64
		chunked bool
		encoded bool
		want    string
	}{
		"exact limit":         {int64(len(body)), false, false, ""},
		"exact limit chunked": {int64(len(body)), true, false, ""},
		"too long by header":  {int64(len(body)) - 1, false, false, "size safety limit"},
		"too long by reading": {int64(len(body)) - 1, true, false, "size safety limit"},
		"encoded":             {int64(len(body)), false, true, "content encoding"},
	} {
		t.Run(name, func(t *testing.T) {
			c, srv := newTestClient(t)
			c.maxBody = tt.limit
			srv.Before = func(w http.ResponseWriter, _ *http.Request) bool {
				if tt.encoded {
					w.Header().Set("Content-Encoding", "gzip")
				}
				if tt.chunked {
					w.(http.Flusher).Flush()
				}
				return false
			}
			err := fetchErr(c)
			if tt.want == "" && err != nil || tt.want != "" && (err == nil || !strings.Contains(err.Error(), tt.want)) {
				t.Fatalf("err = %v, want %q", err, tt.want)
			}
			if srv.Hits.Load() != 1 {
				t.Errorf("hits = %d", srv.Hits.Load())
			}
		})
	}
}

func TestErrorsDoNotLeakURLs(t *testing.T) {
	c, srv := newTestClient(t)
	srv.Close()
	if err := fetchErr(c); err == nil || strings.Contains(err.Error(), "127.0.0.1") {
		t.Fatalf("err = %v", err)
	}
}

func TestDeadlineAndCancellation(t *testing.T) {
	c, srv := newTestClient(t)
	srv.Before = func(_ http.ResponseWriter, r *http.Request) bool { <-r.Context().Done(); return true }
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if _, err := c.Indicators(ctx, IndicatorsQuery{Limit: 1}); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v", err)
	}
	ctx2, cancel2 := context.WithCancel(context.Background())
	time.AfterFunc(50*time.Millisecond, cancel2)
	if _, err := c.Indicators(ctx2, IndicatorsQuery{Limit: 1}); !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v", err)
	}
}

func TestCacheCoalescesConcurrentRequests(t *testing.T) {
	c, srv := newTestClient(t)
	release := make(chan struct{})
	srv.Before = func(http.ResponseWriter, *http.Request) bool { <-release; return false }
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := fetchErr(c); err != nil {
				t.Error(err)
			}
		}()
	}
	time.Sleep(50 * time.Millisecond)
	close(release)
	wg.Wait()
	if srv.Hits.Load() != 1 {
		t.Fatalf("hits = %d", srv.Hits.Load())
	}
	res, err := c.Indicators(context.Background(), IndicatorsQuery{Limit: 1})
	if err != nil || !res.Source.Cached {
		t.Fatalf("second read is not marked as cached: %+v, %v", res, err)
	}
}

func TestCacheSkipsErrorsAndMalformedBodies(t *testing.T) {
	c, srv := newTestClient(t)
	srv.SetBody(inclasnstest.MessagesPath, "<html>blocked</html>")
	if fetchErr(c) == nil {
		t.Fatal("malformed body accepted")
	}
	srv.SetBody(inclasnstest.MessagesPath, "")
	if err := fetchErr(c); err != nil || srv.Hits.Load() != 2 {
		t.Fatalf("err = %v, hits = %d", err, srv.Hits.Load())
	}
}

func TestCacheWaitersSurviveACanceledOwner(t *testing.T) {
	c, srv := newTestClient(t)
	started := make(chan struct{})
	srv.Before = func(_ http.ResponseWriter, r *http.Request) bool {
		if srv.Hits.Load() == 1 {
			close(started)
			<-r.Context().Done()
			return true
		}
		return false
	}
	ownerCtx, cancelOwner := context.WithCancel(context.Background())
	owner, waiter := make(chan error, 1), make(chan error, 1)
	go func() { _, err := c.Indicators(ownerCtx, IndicatorsQuery{Limit: 1}); owner <- err }()
	<-started
	go func() { waiter <- fetchErr(c) }()
	time.Sleep(30 * time.Millisecond)
	cancelOwner()
	if err := <-owner; !errors.Is(err, context.Canceled) {
		t.Errorf("owner: %v", err)
	}
	if err := <-waiter; err != nil || srv.Hits.Load() != 2 {
		t.Errorf("waiter: %v after %d requests", err, srv.Hits.Load())
	}
}

func TestUnrequested304IsAnError(t *testing.T) {
	c, srv := newTestClient(t)
	srv.Before = func(w http.ResponseWriter, _ *http.Request) bool { w.WriteHeader(http.StatusNotModified); return true }
	if err := fetchErr(c); err == nil {
		t.Fatal("304 without a cached copy was accepted")
	}
}

func TestTransportOffersOnlyHTTP1(t *testing.T) {
	for name, c := range map[string]*Client{"official": NewClient(), "loopback": NewClient(WithBaseURL("https://127.0.0.1:1"))} {
		tr := c.transport
		if tr.TLSClientConfig == nil || !slices.Equal(tr.TLSClientConfig.NextProtos, []string{"http/1.1"}) {
			t.Errorf("%s: TLS configuration = %+v", name, tr.TLSClientConfig)
		}
		// A nil map would let net/http enable HTTP/2 by itself.
		if tr.TLSNextProto == nil || len(tr.TLSNextProto) != 0 || tr.ForceAttemptHTTP2 {
			t.Errorf("%s: TLSNextProto = %v, ForceAttemptHTTP2 = %v", name, tr.TLSNextProto, tr.ForceAttemptHTTP2)
		}
	}
}

// TestServerThatPrefersHTTP2 covers a server that picks h2 whenever the client offers it,
// as many public portals do. The client disables HTTP/2, so it must not offer it.
func TestServerThatPrefersHTTP2(t *testing.T) {
	fake := inclasnstest.New(t)
	var proto atomic.Value
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		proto.Store(r.Proto)
		fake.Config.Handler.ServeHTTP(w, r)
	}))
	srv.EnableHTTP2 = true
	srv.StartTLS()
	defer srv.Close()
	c := NewClient(WithBaseURL(srv.URL))
	if c.transport.TLSClientConfig == nil {
		c.transport.TLSClientConfig = &tls.Config{}
	}
	c.transport.TLSClientConfig.RootCAs = srv.Client().Transport.(*http.Transport).TLSClientConfig.RootCAs
	if err := fetchErr(c); err != nil || proto.Load() != "HTTP/1.1" {
		t.Fatalf("err = %v, protocol = %v", err, proto.Load())
	}
}

// TestRedirectGuard uses the export, because its address has a query that must survive.
func TestRedirectGuard(t *testing.T) {
	other := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Error("cross-origin redirect was followed")
	}))
	defer other.Close()
	q := dataRequest{indicators: []int{160}, areas: []int{43, 50}, years: []int{94}, sex: sexTotalID}
	target := q.path()
	path, _, _ := strings.Cut(target, "?")
	tests := []struct {
		name, location string
		ok             bool
	}{
		{"same address", target, true},
		{"cross origin", other.URL + target, false},
		{"encoded commas", strings.ReplaceAll(target, ",", "%2c"), true},
		{"other path", MessagesPath, false},
		{"lost query", path, false},
		{"other region", strings.Replace(target, "43", "39", 1), false},
		{"added query", target + "&x=1", false},
		{"fragment", target + "#x", false},
		{"encoded slash", strings.Replace(target, "/data", "%2Fdata", 1), false},
		{"dot segments", "/x/.." + target, false},
		{"credentials", "http://user:pw@{host}" + target, false},
		{"other scheme", "https://{host}" + target, false},
		{"malformed", "http://[::1", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, srv := newTestClient(t)
			redirected := false
			srv.Before = func(w http.ResponseWriter, r *http.Request) bool {
				if r.URL.RequestURI() != target || redirected {
					return false
				}
				redirected = true
				w.Header().Set("Location", strings.Replace(tt.location, "{host}", r.Host, 1))
				w.WriteHeader(http.StatusFound)
				return true
			}
			_, _, _, err := fetch(context.Background(), c, target, "the values", dataTTL, q.parse)
			if (err == nil) != tt.ok {
				t.Fatalf("err = %v", err)
			}
			if !tt.ok && srv.Hits.Load() != 1 {
				t.Errorf("hits = %d", srv.Hits.Load())
			}
		})
	}

	t.Run("loop", func(t *testing.T) {
		c, srv := newTestClient(t)
		srv.Before = func(w http.ResponseWriter, r *http.Request) bool {
			w.Header().Set("Location", r.URL.String())
			w.WriteHeader(http.StatusFound)
			return true
		}
		if err := fetchErr(c); err == nil || srv.Hits.Load() != maxRedirects+1 {
			t.Fatalf("err = %v, hits = %d", err, srv.Hits.Load())
		}
	})
}

func TestCacheExpiryAndLimits(t *testing.T) {
	now := time.Unix(0, 0)
	cache := newResponseCache(2, 10, func() time.Time { return now })
	get := func(key string, size int) bool {
		_, cached, err := cache.get(context.Background(), key, time.Hour, func(context.Context) (payload, error) {
			return payload{size: size}, nil
		})
		if err != nil {
			t.Fatal(err)
		}
		return cached
	}
	get("a", 4)
	now = now.Add(time.Minute)
	get("b", 4)
	now = now.Add(time.Minute)
	if !get("a", 4) {
		t.Error("a is not cached")
	}
	now = now.Add(time.Minute)
	get("c", 4) // evicts b, the least recently used
	if !get("a", 4) || get("b", 4) {
		t.Error("wrong entry evicted")
	}
	get("huge", 11)
	if get("huge", 11) || len(cache.entries) > 2 || cache.totalBytes > 10 {
		t.Errorf("limits broken: %d entries, %d bytes", len(cache.entries), cache.totalBytes)
	}
	now = now.Add(time.Hour)
	if get("b", 4) {
		t.Error("expired entry served")
	}
	if cache.totalBytes > 10 {
		t.Errorf("replacing an entry leaks its size: %d bytes", cache.totalBytes)
	}
}

func TestCacheOwnerPanicReleasesWaiters(t *testing.T) {
	cache := newResponseCache(2, 10, time.Now)
	func() {
		defer func() { _ = recover() }()
		_, _, _ = cache.get(context.Background(), "k", time.Hour, func(context.Context) (payload, error) { panic("boom") })
	}()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if _, _, err := cache.get(ctx, "k", time.Hour, func(context.Context) (payload, error) { return payload{}, nil }); err != nil {
		t.Fatalf("key is still locked: %v", err)
	}
}

func TestTextsStayLongerInTheCache(t *testing.T) {
	var clock atomic.Int64
	srv := inclasnstest.New(t)
	c := NewClient(WithBaseURL(srv.URL), WithNowFunc(func() time.Time { return time.Unix(1_800_000_000+clock.Load(), 0) }))
	for _, step := range []struct {
		wait time.Duration
		want int32
	}{{0, 2}, {0, 0}, {dataTTL + time.Second, 1}, {messagesTTL, 2}} {
		clock.Add(int64(step.wait / time.Second))
		before := srv.Hits.Load()
		if _, err := c.WaitingLists(context.Background(), WaitingListsQuery{}); err != nil {
			t.Fatal(err)
		}
		if n := srv.Hits.Load() - before; n != step.want {
			t.Errorf("after %v: %d requests, want %d", step.wait, n, step.want)
		}
	}
}

func TestEqualSelectionsShareTheCache(t *testing.T) {
	c, srv := newTestClient(t)
	for _, regions := range []string{"madrid,ES", "España, MD", "MD,madrid,ES"} {
		if _, err := c.WaitingLists(context.Background(), WaitingListsQuery{Regions: regions}); err != nil {
			t.Fatal(err)
		}
	}
	if srv.Hits.Load() != 2 {
		t.Errorf("hits = %d", srv.Hits.Load())
	}
}

// TestValuesFailureDoesNotWaitForTexts covers a query whose two requests end differently.
func TestValuesFailureDoesNotWaitForTexts(t *testing.T) {
	c, srv := newTestClient(t)
	srv.Before = func(w http.ResponseWriter, r *http.Request) bool {
		if r.URL.Path == MessagesPath {
			<-r.Context().Done()
		} else {
			w.WriteHeader(http.StatusInternalServerError)
		}
		return true
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var up *UpstreamError
	if _, err := c.WaitingLists(ctx, WaitingListsQuery{}); !errors.As(err, &up) || up.StatusCode != 500 {
		t.Fatalf("err = %v", err)
	}
}

func TestFailedTextsFailTheQuery(t *testing.T) {
	c, srv := newTestClient(t)
	srv.SetBody(MessagesPath, `"indicator.name.8200=x"`)
	if res, err := c.WaitingLists(context.Background(), WaitingListsQuery{}); err == nil || !strings.Contains(err.Error(), "too few indicator names") {
		t.Fatalf("result = %+v, %v", res, err)
	}
}

func TestContextReaderStops(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	r := contextReader{ctx, strings.NewReader("abc")}
	if n, err := r.Read(make([]byte, 1)); n != 1 || err != nil {
		t.Fatal(n, err)
	}
	cancel()
	if _, err := r.Read(make([]byte, 1)); !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v", err)
	}
}
