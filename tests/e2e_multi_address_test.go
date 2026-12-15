//go:build linux || darwin || freebsd

package tests

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/rpc"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	mocklogger "tests/mock"

	"github.com/roadrunner-server/config/v6"
	"github.com/roadrunner-server/endure/v2"
	goridgeRpc "github.com/roadrunner-server/goridge/v4/pkg/rpc"
	"github.com/roadrunner-server/roadrunner/v3/container"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func freeIPv4Addr(t *testing.T) string {
	t.Helper()

	ln, err := new(net.ListenConfig).Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	addr := ln.Addr().String()
	require.NoError(t, ln.Close())
	return addr
}

func freeIPv6Addr(t *testing.T) (string, bool) {
	t.Helper()

	ln, err := new(net.ListenConfig).Listen(t.Context(), "tcp6", "[::1]:0")
	if err != nil {
		return "", false
	}
	addr := ln.Addr().String()
	require.NoError(t, ln.Close())
	return addr, true
}

func assertHTTPGetContains(t *testing.T, client *http.Client, targetURL string, wantStatus int, substr string) {
	t.Helper()

	require.EventuallyWithT(t, func(c *assert.CollectT) {
		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, targetURL, nil)
		if !assert.NoError(c, err) {
			return
		}
		resp, err := client.Do(req)
		if !assert.NoError(c, err) {
			return
		}
		body, readErr := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if !assert.NoError(c, readErr) {
			return
		}
		assert.Equal(c, wantStatus, resp.StatusCode)
		if substr != "" {
			assert.Contains(c, string(body), substr)
		}
	}, 10*time.Second, 50*time.Millisecond)
}

func TestMultiAddressE2E(t *testing.T) {
	dir := t.TempDir()
	sockDir, err := os.MkdirTemp("/tmp", "rr-e2e-multi-")
	require.NoError(t, err)
	t.Cleanup(func() { _ = os.RemoveAll(sockDir) })

	httpAddr1 := freeIPv4Addr(t)
	httpAddr2 := freeIPv4Addr(t)
	httpTCPAddrs := []string{httpAddr1, httpAddr2}
	if v6Addr, ok := freeIPv6Addr(t); ok {
		httpTCPAddrs = append(httpTCPAddrs, v6Addr)
	}

	httpSock := filepath.Join(sockDir, "rr-http.sock")
	httpAddrs := append(slices.Clone(httpTCPAddrs), "unix://"+filepath.ToSlash(httpSock))

	metricsAddr1 := freeIPv4Addr(t)
	metricsAddr2 := freeIPv4Addr(t)

	statusAddr1 := freeIPv4Addr(t)
	statusAddr2 := freeIPv4Addr(t)

	rpcAddr1 := "tcp://" + freeIPv4Addr(t)
	rpcAddr2 := "tcp://" + freeIPv4Addr(t)
	rpcSock := filepath.Join(sockDir, "rr-rpc.sock")
	rpcAddrUnix := "unix://" + filepath.ToSlash(rpcSock)
	rpcAddrs := []string{rpcAddr1, rpcAddr2, rpcAddrUnix}

	var httpYAML strings.Builder
	for _, a := range httpAddrs {
		fmt.Fprintf(&httpYAML, "    - %q\n", a)
	}

	cfgData := fmt.Sprintf(`version: '3'

rpc:
  listen:
    - %q
    - %q
    - %q

server:
  command: "php php_test_files/http/client.php echo pipes"
  relay: pipes

http:
  address:
%s  unix_socket:
    mode: "0660"
  pool:
    num_workers: 1
    allocate_timeout: 10s
    destroy_timeout: 5s

metrics:
  address:
    - %q
    - %q

status:
  address:
    - %q
    - %q
`, rpcAddr1, rpcAddr2, rpcAddrUnix, httpYAML.String(), metricsAddr1, metricsAddr2, statusAddr1, statusAddr2)

	cfgPath := filepath.Join(dir, ".rr.yaml")
	require.NoError(t, os.WriteFile(cfgPath, []byte(cfgData), 0o600))

	cont := endure.New(slog.LevelDebug, endure.GracefulShutdownTimeout(10*time.Second))
	cfg := &config.Plugin{
		Version: "3.2.0",
		Path:    cfgPath,
	}
	l, _ := mocklogger.SlogTestLogger(slog.LevelDebug)
	require.NoError(t, cont.RegisterAll(append(container.Plugins(), cfg, l)...))
	require.NoError(t, cont.Init())

	stopped := false
	t.Cleanup(func() {
		if !stopped {
			assert.NoError(t, cont.Stop())
		}
	})

	results, err := cont.Serve()
	require.NoError(t, err)

	httpClient := &http.Client{Timeout: 5 * time.Second}
	t.Cleanup(httpClient.CloseIdleConnections)

	for _, addr := range httpTCPAddrs {
		assertHTTPGetContains(t, httpClient, "http://"+addr+"/?hello=roadrunner", http.StatusCreated, "ROADRUNNER")
	}

	unixHTTPClient := &http.Client{
		Timeout: 5 * time.Second,
		Transport: &http.Transport{
			DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
				return new(net.Dialer).DialContext(ctx, "unix", httpSock)
			},
		},
	}
	t.Cleanup(unixHTTPClient.CloseIdleConnections)
	assertHTTPGetContains(t, unixHTTPClient, "http://unix/?hello=roadrunner", http.StatusCreated, "ROADRUNNER")

	sockInfo, err := os.Stat(httpSock)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o660), sockInfo.Mode().Perm())

	for _, addr := range []string{metricsAddr1, metricsAddr2} {
		assertHTTPGetContains(t, httpClient, "http://"+addr+"/metrics", http.StatusOK, "# HELP")
	}

	for _, addr := range []string{statusAddr1, statusAddr2} {
		assertHTTPGetContains(t, httpClient, "http://"+addr+"/health?plugin=http", http.StatusOK, "")
		assertHTTPGetContains(t, httpClient, "http://"+addr+"/ready?plugin=http", http.StatusOK, "")
	}

	for _, dsn := range rpcAddrs {
		network, target, ok := strings.Cut(dsn, "://")
		require.True(t, ok)

		conn, dialErr := new(net.Dialer).DialContext(t.Context(), network, target)
		require.NoError(t, dialErr, "dial rpc %s", dsn)

		client := rpc.NewClientWithCodec(goridgeRpc.NewClientCodec(conn))
		var plugins []string
		callErr := client.Call("informer.List", true, &plugins)
		_ = client.Close()
		require.NoError(t, callErr, "informer.List via %s", dsn)
		assert.Contains(t, plugins, "http")
	}

	stopped = true
	require.NoError(t, cont.Stop())

	assert.NoFileExists(t, httpSock)
	assert.NoFileExists(t, rpcSock)

	select {
	case result := <-results:
		require.Nil(t, result, "unexpected plugin error")
	default:
	}
}
