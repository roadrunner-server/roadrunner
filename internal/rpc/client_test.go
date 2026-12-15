package rpc_test

import (
	"fmt"
	"net"
	"os"
	"path/filepath"
	"testing"

	"github.com/roadrunner-server/config/v6"
	"github.com/roadrunner-server/roadrunner/v3/internal/rpc"
	"github.com/stretchr/testify/require"

	"github.com/stretchr/testify/assert"
)

func TestNewClient_RpcServiceDisabled(t *testing.T) {
	cfgPlugin := &config.Plugin{Type: "yaml", ReadInCfg: []byte{}}
	assert.NoError(t, cfgPlugin.Init())

	c, err := rpc.NewClient("test/config_rpc_empty.yaml", nil)

	assert.Nil(t, c)
	assert.EqualError(t, err, "rpc service not specified in the configuration. Tip: add\n rpc:\n\r listen: rr_rpc_address")
}

func TestNewClient_WrongRcpConfiguration(t *testing.T) {
	c, err := rpc.NewClient("test/config_rpc_wrong.yaml", nil)

	assert.Nil(t, c)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid socket DSN")
}

func TestNewClient_ConnectionError(t *testing.T) {
	c, err := rpc.NewClient("test/config_rpc_conn_err.yaml", nil)

	assert.Nil(t, c)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "connection refused")
}

func TestNewClient_SuccessfullyConnected(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:55554") //nolint:noctx
	assert.NoError(t, err)

	defer func() { assert.NoError(t, l.Close()) }()

	c, err := rpc.NewClient("test/config_rpc_ok.yaml", nil)

	assert.NotNil(t, c)
	assert.NoError(t, err)

	defer func() { assert.NoError(t, c.Close()) }()
}

func TestNewClient_WithIncludes(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:6010") //nolint:noctx
	assert.NoError(t, err)

	defer func() { assert.NoError(t, l.Close()) }()

	c, err := rpc.NewClient("test/include1/.rr.yaml", nil)

	assert.NotNil(t, c)
	assert.NoError(t, err)

	assert.NoError(t, c.Close())
}

func TestNewClient_SuccessfullyConnectedOverride(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:55554") //nolint:noctx
	assert.NoError(t, err)

	defer func() { assert.NoError(t, l.Close()) }()

	c, err := rpc.NewClient("test/config_rpc_empty.yaml", []string{"rpc.listen=tcp://127.0.0.1:55554"})

	assert.NotNil(t, c)
	assert.NoError(t, err)

	defer func() { assert.NoError(t, c.Close()) }()
}

// ${} syntax
func TestNewClient_SuccessfullyConnectedEnvDollarSyntax(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:55556") //nolint:noctx
	assert.NoError(t, err)

	defer func() { assert.NoError(t, l.Close()) }()

	require.NoError(t, os.Setenv("RPC", "tcp://127.0.0.1:55556"))
	c, err := rpc.NewClient("test/config_rpc_ok_env.yaml", nil)

	assert.NotNil(t, c)
	assert.NoError(t, err)

	defer func() { assert.NoError(t, c.Close()) }()
}

func TestNewClient_AddressArrayFallback(t *testing.T) {
	closedLn, err := new(net.ListenConfig).Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	closedAddr := closedLn.Addr().String()
	require.NoError(t, closedLn.Close())

	activeLn, err := new(net.ListenConfig).Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { _ = activeLn.Close() })

	cfgPath := filepath.Join(t.TempDir(), ".rr.yaml")
	yaml := fmt.Sprintf(`version: "3"
rpc:
  listen:
    - "tcp://%s"
    - "tcp://%s"
`, closedAddr, activeLn.Addr().String())
	require.NoError(t, os.WriteFile(cfgPath, []byte(yaml), 0o600))

	c, err := rpc.NewClient(cfgPath, nil)
	require.NoError(t, err)
	require.NotNil(t, c)
	require.NoError(t, c.Close())
}

func TestNewClient_EmptyArrayUsesDefault(t *testing.T) {
	l, err := new(net.ListenConfig).Listen(t.Context(), "tcp", "127.0.0.1:6001")
	require.NoError(t, err)
	t.Cleanup(func() { _ = l.Close() })

	accepted := make(chan struct{}, 1)
	go func() {
		conn, acceptErr := l.Accept()
		if acceptErr == nil {
			_ = conn.Close()
			accepted <- struct{}{}
		}
	}()

	cfgPath := filepath.Join(t.TempDir(), ".rr.yaml")
	yaml := "version: \"3\"\nrpc:\n  listen: []\n"
	require.NoError(t, os.WriteFile(cfgPath, []byte(yaml), 0o600))

	c, err := rpc.NewClient(cfgPath, nil)
	require.NoError(t, err)
	require.NotNil(t, c)
	require.NoError(t, c.Close())
	<-accepted
}
