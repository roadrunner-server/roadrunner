package tests

import (
	"compress/gzip"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	mocklogger "tests/mock"

	"github.com/andybalholm/brotli"
	"github.com/klauspost/compress/zstd"
	"github.com/roadrunner-server/compression/v6"
	"github.com/roadrunner-server/config/v6"
	"github.com/roadrunner-server/endure/v2"
	httpPlugin "github.com/roadrunner-server/http/v6"
	rrOtel "github.com/roadrunner-server/otel/v6"
	"github.com/roadrunner-server/roadrunner/v3/container"
	rpcPlugin "github.com/roadrunner-server/rpc/v6"
	"github.com/roadrunner-server/server/v6"
	"github.com/roadrunner-server/static/v6"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newHTTPClient returns an HTTP client with a reasonable request timeout for e2e tests.
func newHTTPClient() *http.Client {
	return &http.Client{Timeout: 5 * time.Second}
}

// TestHTTPWithMiddleware checks HTTP middleware in the default container.
func TestHTTPWithMiddleware(t *testing.T) {
	cont := endure.New(slog.LevelDebug)

	cfg := &config.Plugin{
		Version: "2024.1.0",
		Path:    "configs/.rr-http-middleware.yaml",
	}

	l, _ := mocklogger.SlogTestLogger(slog.LevelDebug)

	err := cont.RegisterAll(append(container.Plugins(), cfg, l)...)
	assert.NoError(t, err)

	err = cont.Init()
	if err != nil {
		t.Fatal(err)
	}

	ch, err := cont.Serve()
	if err != nil {
		t.Fatal(err)
	}

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)

	stopCh := make(chan struct{}, 1)
	errCh := make(chan error, 1)

	// Background goroutine handles container lifecycle events.
	// Errors are sent to errCh and checked on the main test goroutine
	// because testing.T.Fatal/FailNow must not be called from non-test goroutines.
	wg := &sync.WaitGroup{}
	wg.Go(func() {
		for {
			select {
			case e := <-ch:
				stopErr := cont.Stop()
				errCh <- errors.Join(fmt.Errorf("vertex %s: %w", e.VertexID, e.Error), stopErr)
				return
			case <-sig:
				if stopErr := cont.Stop(); stopErr != nil {
					errCh <- stopErr
				}
				return
			case <-stopCh:
				if stopErr := cont.Stop(); stopErr != nil {
					errCh <- stopErr
				}
				return
			}
		}
	})

	time.Sleep(time.Second)

	for _, tc := range []struct {
		name           string
		acceptEncoding string
		encoding       string
	}{
		{name: "Gzip", acceptEncoding: "gzip", encoding: "gzip"},
		{name: "Zstd", acceptEncoding: "zstd", encoding: "zstd"},
		{name: "Brotli", acceptEncoding: "br", encoding: "br"},
		{name: "DefaultOrder", acceptEncoding: "gzip, br, zstd", encoding: "zstd"},
		{name: "ClientQuality", acceptEncoding: "gzip;q=0.3, br, zstd;q=0.8", encoding: "br"},
		{name: "FirstValueWins", acceptEncoding: "zstd;q=0, br;q=0.5, zstd", encoding: "br"},
		{name: "Wildcard", acceptEncoding: "zstd;q=0, *", encoding: "br"},
		{name: "AllRefused", acceptEncoding: "gzip;q=0, br;q=0, zstd;q=0"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			payload := strings.Repeat("world", 500)
			req, errReq := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://127.0.0.1:18950/?hello="+payload, nil)
			require.NoError(t, errReq)
			req.Header.Set("Accept-Encoding", tc.acceptEncoding)

			resp, errDo := newHTTPClient().Do(req)
			require.NoError(t, errDo)
			defer func() { _ = resp.Body.Close() }()

			assert.Equal(t, http.StatusCreated, resp.StatusCode)
			assert.Equal(t, "e2e-roadrunner", resp.Header.Get("X-Test"))
			assert.Contains(t, resp.Header.Values("Vary"), "Accept-Encoding")
			require.Equal(t, tc.encoding, resp.Header.Get("Content-Encoding"))

			var reader io.Reader
			switch tc.encoding {
			case "gzip":
				gr, err := gzip.NewReader(resp.Body)
				require.NoError(t, err)
				defer func() { _ = gr.Close() }()
				reader = gr
			case "br":
				reader = brotli.NewReader(resp.Body)
			case "zstd":
				zr, err := zstd.NewReader(resp.Body)
				require.NoError(t, err)
				defer zr.Close()
				reader = zr
			default:
				reader = resp.Body
			}

			body, errRead := io.ReadAll(reader)
			require.NoError(t, errRead)
			assert.Equal(t, strings.Repeat("WORLD", 500), string(body))
		})
	}

	stopCh <- struct{}{}
	wg.Wait()

	select {
	case err := <-errCh:
		t.Fatal(err)
	default:
	}
}

func TestHTTPWithRateLimiter(t *testing.T) {
	cont := endure.New(slog.LevelError, endure.GracefulShutdownTimeout(10*time.Second))
	cfg := &config.Plugin{
		Version: "2024.1.0",
		Path:    "configs/.rr-http-rate-limiter.yaml",
	}
	require.NoError(t, cont.RegisterAll(append(container.Plugins(), cfg)...))
	require.NoError(t, cont.Init())
	t.Cleanup(func() { assert.NoError(t, cont.Stop()) })
	results, err := cont.Serve()
	require.NoError(t, err)

	dialer := net.Dialer{Timeout: time.Second}
	require.Eventually(t, func() bool {
		conn, err := dialer.DialContext(t.Context(), "tcp", "127.0.0.1:18953")
		if err != nil {
			return false
		}
		_ = conn.Close()
		return true
	}, 10*time.Second, 20*time.Millisecond)

	client := newHTTPClient()
	t.Cleanup(client.CloseIdleConnections)
	for _, status := range []int{http.StatusCreated, http.StatusTooManyRequests} {
		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://127.0.0.1:18953/?hello=world", nil)
		require.NoError(t, err)
		resp, err := client.Do(req)
		require.NoError(t, err)
		body, err := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		require.NoError(t, err)
		require.Equal(t, status, resp.StatusCode)
		if status == http.StatusCreated {
			require.Equal(t, "WORLD", string(body))
		} else {
			retryAfter, err := strconv.Atoi(resp.Header.Get("Retry-After"))
			require.NoError(t, err)
			require.GreaterOrEqual(t, retryAfter, 1)
			require.LessOrEqual(t, retryAfter, 3600)
			require.Equal(t, "no-store", resp.Header.Get("Cache-Control"))
		}
	}

	select {
	case result := <-results:
		require.Nil(t, result, "unexpected plugin error")
	default:
	}
}

// TestHTTPWithJWT verifies that the bundled jwt middleware rejects invalid tokens,
// strips spoofed headers on skipped routes, strips Authorization, and propagates PSR-7 attributes.
func TestHTTPWithJWT(t *testing.T) {
	cont := endure.New(slog.LevelError, endure.GracefulShutdownTimeout(10*time.Second))
	cfg := &config.Plugin{
		Version: "2024.1.0",
		Path:    "configs/.rr-http-jwt.yaml",
	}
	require.NoError(t, cont.RegisterAll(append(container.Plugins(), cfg)...))
	require.NoError(t, cont.Init())
	t.Cleanup(func() { assert.NoError(t, cont.Stop()) })
	results, err := cont.Serve()
	require.NoError(t, err)

	dialer := net.Dialer{Timeout: time.Second}
	require.Eventually(t, func() bool {
		conn, err := dialer.DialContext(t.Context(), "tcp", "127.0.0.1:18954")
		if err != nil {
			return false
		}
		_ = conn.Close()
		return true
	}, 10*time.Second, 20*time.Millisecond)

	client := newHTTPClient()
	t.Cleanup(client.CloseIdleConnections)

	// 1. Missing token returns 401 with bare Bearer challenge.
	reqMissing, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://127.0.0.1:18954/api", nil)
	require.NoError(t, err)
	respMissing, err := client.Do(reqMissing)
	require.NoError(t, err)
	_ = respMissing.Body.Close()
	require.Equal(t, http.StatusUnauthorized, respMissing.StatusCode)
	require.Equal(t, "Bearer", respMissing.Header.Get("WWW-Authenticate"))
	require.Equal(t, "no-store", respMissing.Header.Get("Cache-Control"))

	// 2. Invalid token returns 401 with invalid_token challenge.
	reqBad, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://127.0.0.1:18954/api", nil)
	require.NoError(t, err)
	reqBad.Header.Set("Authorization", "Bearer bad.jwt.token")
	respBad, err := client.Do(reqBad)
	require.NoError(t, err)
	_ = respBad.Body.Close()
	require.Equal(t, http.StatusUnauthorized, respBad.StatusCode)
	require.Equal(t, `Bearer error="invalid_token"`, respBad.Header.Get("WWW-Authenticate"))

	// 3. Skipped route strips spoofed X-Auth-Sub before PHP runs.
	type jwtEchoPayload struct {
		Attributes map[string]any      `json:"attributes"`
		Headers    map[string][]string `json:"headers"`
	}

	reqSkip, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://127.0.0.1:18954/health", nil)
	require.NoError(t, err)
	reqSkip.Header.Set("X-Auth-Sub", "spoofed-admin")
	respSkip, err := client.Do(reqSkip)
	require.NoError(t, err)
	skipBody, err := io.ReadAll(respSkip.Body)
	_ = respSkip.Body.Close()
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, respSkip.StatusCode)

	var skipPayload jwtEchoPayload
	require.NoError(t, json.Unmarshal(skipBody, &skipPayload))
	require.Empty(t, skipPayload.Headers["X-Auth-Sub"])
	require.NotContains(t, skipPayload.Attributes, "jwt_sub")

	// 4. Valid HS256 token sets PSR-7 attributes and verified header while stripping Authorization.
	token := signHS256TestJWT(t, "roadrunner-e2e-jwt-secret", map[string]any{
		"sub": "rr-user-1",
		"exp": time.Now().Add(time.Minute).Unix(),
	})
	reqValid, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://127.0.0.1:18954/api", nil)
	require.NoError(t, err)
	reqValid.Header.Set("Authorization", "Bearer "+token)
	reqValid.Header.Set("X-Auth-Sub", "spoofed-admin")
	respValid, err := client.Do(reqValid)
	require.NoError(t, err)
	validBody, err := io.ReadAll(respValid.Body)
	_ = respValid.Body.Close()
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, respValid.StatusCode)

	var validPayload jwtEchoPayload
	require.NoError(t, json.Unmarshal(validBody, &validPayload))
	require.Equal(t, "rr-user-1", validPayload.Attributes["jwt_sub"])
	require.Equal(t, []string{"rr-user-1"}, validPayload.Headers["X-Auth-Sub"])
	require.Empty(t, validPayload.Headers["Authorization"])
	rawClaims, ok := validPayload.Attributes["jwt_claims"].(string)
	require.True(t, ok)
	var decodedClaims map[string]any
	require.NoError(t, json.Unmarshal([]byte(rawClaims), &decodedClaims))
	require.Equal(t, "rr-user-1", decodedClaims["sub"])

	select {
	case result := <-results:
		require.Nil(t, result, "unexpected plugin error")
	default:
	}
}

func signHS256TestJWT(t *testing.T, secret string, claims map[string]any) string {
	t.Helper()
	headerJSON, err := json.Marshal(map[string]string{"alg": "HS256", "typ": "JWT"}, json.Deterministic(true))
	require.NoError(t, err)
	claimsJSON, err := json.Marshal(claims, json.Deterministic(true))
	require.NoError(t, err)

	signingInput := base64.RawURLEncoding.EncodeToString(headerJSON) + "." + base64.RawURLEncoding.EncodeToString(claimsJSON)
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(signingInput))
	return signingInput + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

// TestHTTPStaticFile verifies that the static middleware serves files from disk,
// and that non-static requests fall through to the PHP worker.
func TestHTTPStaticFile(t *testing.T) {
	cont := endure.New(slog.LevelDebug)

	cfg := &config.Plugin{
		Version: "2024.1.0",
		Path:    "configs/.rr-http-static.yaml",
	}

	l, _ := mocklogger.SlogTestLogger(slog.LevelDebug)

	err := cont.RegisterAll(
		cfg,
		&server.Plugin{},
		&rpcPlugin.Plugin{},
		&httpPlugin.Plugin{},
		&static.Plugin{},
		&compression.Plugin{},
		l,
	)
	assert.NoError(t, err)

	err = cont.Init()
	if err != nil {
		t.Fatal(err)
	}

	ch, err := cont.Serve()
	if err != nil {
		t.Fatal(err)
	}

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)

	stopCh := make(chan struct{}, 1)
	errCh := make(chan error, 1)

	// Background goroutine handles container lifecycle events.
	// Errors are sent to errCh and checked on the main test goroutine
	// because testing.T.Fatal/FailNow must not be called from non-test goroutines.
	wg := &sync.WaitGroup{}
	wg.Go(func() {
		for {
			select {
			case e := <-ch:
				stopErr := cont.Stop()
				errCh <- errors.Join(fmt.Errorf("vertex %s: %w", e.VertexID, e.Error), stopErr)
				return
			case <-sig:
				if stopErr := cont.Stop(); stopErr != nil {
					errCh <- stopErr
				}
				return
			case <-stopCh:
				if stopErr := cont.Stop(); stopErr != nil {
					errCh <- stopErr
				}
				return
			}
		}
	})

	time.Sleep(time.Second)

	t.Run("ServeStaticFile", func(t *testing.T) {
		req, errReq := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://127.0.0.1:18951/sample.txt", nil)
		require.NoError(t, errReq)

		resp, errDo := newHTTPClient().Do(req)
		require.NoError(t, errDo)
		defer func() { _ = resp.Body.Close() }()

		assert.Equal(t, http.StatusOK, resp.StatusCode)
		assert.Contains(t, resp.Header.Values("Vary"), "Accept-Encoding")

		body, errRead := io.ReadAll(resp.Body)
		require.NoError(t, errRead)
		assert.Contains(t, string(body), "Hello from RoadRunner e2e static file test!")
	})

	t.Run("FallThroughToPHP", func(t *testing.T) {
		req, errReq := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://127.0.0.1:18951/?hello=world", nil)
		require.NoError(t, errReq)

		resp, errDo := newHTTPClient().Do(req)
		require.NoError(t, errDo)
		defer func() { _ = resp.Body.Close() }()

		assert.Equal(t, http.StatusCreated, resp.StatusCode)

		body, errRead := io.ReadAll(resp.Body)
		require.NoError(t, errRead)
		assert.Equal(t, "WORLD", string(body))
	})

	stopCh <- struct{}{}
	wg.Wait()

	select {
	case err := <-errCh:
		t.Fatal(err)
	default:
	}
}

// TestHTTPWithOtel checks the configured encoding order with the OpenTelemetry stdout exporter.
func TestHTTPWithOtel(t *testing.T) {
	cont := endure.New(slog.LevelDebug)

	cfg := &config.Plugin{
		Version: "2024.1.0",
		Path:    "configs/.rr-http-otel.yaml",
	}

	l, _ := mocklogger.SlogTestLogger(slog.LevelDebug)

	err := cont.RegisterAll(
		cfg,
		&server.Plugin{},
		&rpcPlugin.Plugin{},
		&httpPlugin.Plugin{},
		&compression.Plugin{},
		&rrOtel.Plugin{},
		l,
	)
	assert.NoError(t, err)

	err = cont.Init()
	require.NoError(t, err)

	ch, err := cont.Serve()
	require.NoError(t, err)

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)

	stopCh := make(chan struct{}, 1)
	errCh := make(chan error, 1)

	// Background goroutine handles container lifecycle events.
	// Errors are sent to errCh and checked on the main test goroutine
	// because testing.T.Fatal/FailNow must not be called from non-test goroutines.
	wg := &sync.WaitGroup{}
	wg.Go(func() {
		for {
			select {
			case e := <-ch:
				stopErr := cont.Stop()
				errCh <- errors.Join(fmt.Errorf("vertex %s: %w", e.VertexID, e.Error), stopErr)
				return
			case <-sig:
				if stopErr := cont.Stop(); stopErr != nil {
					errCh <- stopErr
				}
				return
			case <-stopCh:
				if stopErr := cont.Stop(); stopErr != nil {
					errCh <- stopErr
				}
				return
			}
		}
	})

	time.Sleep(time.Second)

	t.Run("EchoWithOtel", func(t *testing.T) {
		req, errReq := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://127.0.0.1:18952/?hello=world", nil)
		require.NoError(t, errReq)
		req.Header.Set("Accept-Encoding", "gzip, zstd;q=0.8, br;q=0.8")

		resp, errDo := newHTTPClient().Do(req)
		require.NoError(t, errDo)
		defer func() { _ = resp.Body.Close() }()

		assert.Equal(t, http.StatusCreated, resp.StatusCode)
		require.Equal(t, "br", resp.Header.Get("Content-Encoding"))
		body, errRead := io.ReadAll(brotli.NewReader(resp.Body))
		require.NoError(t, errRead)
		assert.Equal(t, "WORLD", string(body))
	})

	stopCh <- struct{}{}
	wg.Wait()

	select {
	case err := <-errCh:
		t.Fatal(err)
	default:
	}
}

func TestHTTPShutdownLogsInFlight(t *testing.T) {
	dir := t.TempDir()
	baseLog := filepath.Join(dir, "base.log")
	serverLog := filepath.Join(dir, "server.log")
	httpLog := filepath.Join(dir, "http.log")
	readyFile := filepath.Join(dir, "ready")

	var lc net.ListenConfig
	ln, err := lc.Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	addr := ln.Addr().String()
	require.NoError(t, ln.Close())

	cfgPath := filepath.Join(dir, ".rr.yaml")
	cfgData := fmt.Sprintf(`version: '3'

server:
  command: "php php_test_files/http/client.php slow_stderr pipes"
  relay: pipes

http:
  address: %q
  pool:
    num_workers: 2
    allocate_timeout: 10s
    destroy_timeout: 5s

logs:
  mode: production
  level: warn
  output:
    - %q
  channels:
    server:
      mode: raw
      level: info
      output:
        - %q
    http:
      mode: production
      level: info
      output:
        - %q
`, addr, filepath.ToSlash(baseLog), filepath.ToSlash(serverLog), filepath.ToSlash(httpLog))
	require.NoError(t, os.WriteFile(cfgPath, []byte(cfgData), 0o600))

	cont := endure.New(slog.LevelError, endure.GracefulShutdownTimeout(10*time.Second))
	cfg := &config.Plugin{
		Version: "3.2.0",
		Path:    cfgPath,
	}
	require.NoError(t, cont.RegisterAll(append(container.Plugins(), cfg)...))
	require.NoError(t, cont.Init())

	stopped := false
	t.Cleanup(func() {
		if !stopped {
			assert.NoError(t, cont.Stop())
		}
	})

	results, err := cont.Serve()
	require.NoError(t, err)

	dialer := net.Dialer{Timeout: time.Second}
	require.Eventually(t, func() bool {
		conn, dialErr := dialer.DialContext(t.Context(), "tcp", addr)
		if dialErr != nil {
			return false
		}
		_ = conn.Close()
		return true
	}, 10*time.Second, 20*time.Millisecond)

	client := newHTTPClient()
	t.Cleanup(client.CloseIdleConnections)

	// Warm up the worker pool and verify pre-shutdown access logging.
	okReq, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://"+addr+"/ok", nil)
	require.NoError(t, err)
	okResp, err := client.Do(okReq)
	require.NoError(t, err)
	_, err = io.ReadAll(okResp.Body)
	_ = okResp.Body.Close()
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, okResp.StatusCode)

	type slowResult struct {
		status int
		body   string
		err    error
	}
	slowURI := "/slow?ready=" + url.QueryEscape(readyFile)
	slowCh := make(chan slowResult, 1)
	go func() {
		req, reqErr := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://"+addr+slowURI, nil)
		if reqErr != nil {
			slowCh <- slowResult{err: reqErr}
			return
		}
		resp, doErr := client.Do(req)
		if doErr != nil {
			slowCh <- slowResult{err: doErr}
			return
		}
		body, readErr := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		slowCh <- slowResult{status: resp.StatusCode, body: string(body), err: readErr}
	}()

	root, err := os.OpenRoot(dir)
	require.NoError(t, err)
	t.Cleanup(func() { _ = root.Close() })

	require.Eventually(t, func() bool {
		_, statErr := root.Stat("ready")
		return statErr == nil
	}, 5*time.Second, 20*time.Millisecond)

	stopped = true
	require.NoError(t, cont.Stop())

	slowRes := <-slowCh
	require.NoError(t, slowRes.err)
	require.Equal(t, http.StatusOK, slowRes.status)
	require.Equal(t, "done", slowRes.body)

	serverOutput, err := root.ReadFile("server.log")
	require.NoError(t, err)
	assert.Contains(t, string(serverOutput), `"message":"request finished"`)
	assert.Contains(t, string(serverOutput), `"path":"/slow"`)
	assert.Contains(t, string(serverOutput), "destroy signal received")

	httpOutput, err := root.ReadFile("http.log")
	require.NoError(t, err)
	assert.Contains(t, string(httpOutput), `"URI":"/ok"`)
	assert.Contains(t, string(httpOutput), fmt.Sprintf(`"URI":%q`, slowURI))

	select {
	case result := <-results:
		require.Nil(t, result, "unexpected plugin error")
	default:
	}
}

func assertWorkerLogJSONLines(t *testing.T, content, wantLogger string) []map[string]any {
	t.Helper()

	var records []map[string]any
	for line := range strings.SplitSeq(strings.TrimSpace(content), "\n") {
		if line == "" {
			continue
		}
		var rec map[string]any
		require.NoErrorf(t, json.Unmarshal([]byte(line), &rec), "line is not valid JSON: %s", line)
		if wantLogger != "" {
			assert.Equal(t, wantLogger, rec["logger"])
			assert.NotEmpty(t, rec["level"])
		} else {
			assert.NotContains(t, rec, "logger")
		}
		records = append(records, rec)
	}
	require.NotEmpty(t, records)
	return records
}

func TestHTTPWorkerLogChannel(t *testing.T) {
	cases := []struct {
		name       string
		serverMode string
		workerMode string
		omitWorker bool
	}{
		{
			name:       "separates server production and worker raw",
			serverMode: "production",
			workerMode: "raw",
		},
		{
			name:       "omits worker channel falls back to server",
			serverMode: "raw",
			omitWorker: true,
		},
		{
			name:       "worker channel off silences worker stderr",
			serverMode: "production",
			workerMode: "off",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			baseLog := filepath.Join(dir, "base.log")
			serverLog := filepath.Join(dir, "server.log")
			workerLog := filepath.Join(dir, "worker.log")

			var lc net.ListenConfig
			ln, err := lc.Listen(t.Context(), "tcp", "127.0.0.1:0")
			require.NoError(t, err)
			addr := ln.Addr().String()
			require.NoError(t, ln.Close())

			workerCfg := ""
			if !tc.omitWorker {
				workerCfg = fmt.Sprintf(`    worker:
      mode: %s
      level: info
      output:
        - %q
`, tc.workerMode, filepath.ToSlash(workerLog))
			}

			cfgPath := filepath.Join(dir, ".rr.yaml")
			cfgData := fmt.Sprintf(`version: '3'

server:
  command: "php php_test_files/http/client.php slow_stderr pipes"
  relay: pipes

http:
  address: %q
  pool:
    num_workers: 1
    allocate_timeout: 10s
    destroy_timeout: 5s

logs:
  mode: production
  level: warn
  output:
    - %q
  channels:
    server:
      mode: %s
      level: info
      output:
        - %q
%s`, addr, filepath.ToSlash(baseLog), tc.serverMode, filepath.ToSlash(serverLog), workerCfg)
			require.NoError(t, os.WriteFile(cfgPath, []byte(cfgData), 0o600))

			cont := endure.New(slog.LevelError, endure.GracefulShutdownTimeout(10*time.Second))
			cfg := &config.Plugin{
				Version: "3.4.0",
				Path:    cfgPath,
			}
			require.NoError(t, cont.RegisterAll(append(container.Plugins(), cfg)...))
			require.NoError(t, cont.Init())

			stopped := false
			t.Cleanup(func() {
				if !stopped {
					assert.NoError(t, cont.Stop())
				}
			})

			results, err := cont.Serve()
			require.NoError(t, err)

			dialer := net.Dialer{Timeout: time.Second}
			require.Eventually(t, func() bool {
				conn, dialErr := dialer.DialContext(t.Context(), "tcp", addr)
				if dialErr != nil {
					return false
				}
				_ = conn.Close()
				return true
			}, 10*time.Second, 20*time.Millisecond)

			client := newHTTPClient()
			t.Cleanup(client.CloseIdleConnections)

			req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://"+addr+"/slow", nil)
			require.NoError(t, err)
			resp, err := client.Do(req)
			require.NoError(t, err)
			body, err := io.ReadAll(resp.Body)
			_ = resp.Body.Close()
			require.NoError(t, err)
			require.Equal(t, http.StatusOK, resp.StatusCode)
			require.Equal(t, "done", string(body))

			root, err := os.OpenRoot(dir)
			require.NoError(t, err)
			t.Cleanup(func() { _ = root.Close() })

			switch {
			case tc.omitWorker:
				require.Eventually(t, func() bool {
					data, readErr := root.ReadFile("server.log")
					return readErr == nil && strings.Contains(string(data), `"message":"request finished"`)
				}, 5*time.Second, 20*time.Millisecond)
			case tc.workerMode != "off":
				require.Eventually(t, func() bool {
					data, readErr := root.ReadFile("worker.log")
					return readErr == nil && strings.Contains(string(data), `"message":"request finished"`)
				}, 5*time.Second, 20*time.Millisecond)
			}

			stopped = true
			require.NoError(t, cont.Stop())

			serverOutput, err := root.ReadFile("server.log")
			require.NoError(t, err)
			serverText := string(serverOutput)
			assert.Contains(t, serverText, "destroy signal received")

			workerOutput, workerErr := root.ReadFile("worker.log")
			if workerErr != nil {
				require.ErrorIs(t, workerErr, os.ErrNotExist)
			}
			workerText := string(workerOutput)

			switch {
			case tc.omitWorker:
				assert.Contains(t, serverText, `"message":"request finished"`)
				assert.Empty(t, workerText)
			case tc.workerMode == "off":
				assertWorkerLogJSONLines(t, serverText, "server")
				assert.NotContains(t, serverText, `"message":"request finished"`)
				assert.Empty(t, workerText)
			default:
				assertWorkerLogJSONLines(t, serverText, "server")
				assert.NotContains(t, serverText, `"message":"request finished"`)

				records := assertWorkerLogJSONLines(t, workerText, "")
				assert.NotContains(t, workerText, "destroy signal received")
				assert.Equal(t, "request finished", records[0]["message"])
				assert.Equal(t, "/slow", records[0]["path"])
			}

			select {
			case result := <-results:
				require.Nil(t, result, "unexpected plugin error")
			default:
			}
		})
	}
}
