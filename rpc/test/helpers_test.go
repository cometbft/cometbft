package rpctest

import (
	"net"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/cometbft/cometbft/abci/example/kvstore"
)

func TestStartTendermintRetriesTakenPort(t *testing.T) {
	config := GetConfig(true)
	taken := strings.TrimPrefix(config.RPC.GRPCListenAddress, "tcp://")
	ln, err := net.Listen("tcp", taken)
	require.NoError(t, err)
	defer ln.Close()

	node := StartTendermint(kvstore.NewInMemoryApplication(), SuppressStdout)
	defer StopTendermint(node)

	require.NotEqual(t, "tcp://"+taken, node.Config().RPC.GRPCListenAddress)
}
