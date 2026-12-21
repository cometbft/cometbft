package rpctest

import (
	"net"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/cometbft/cometbft/abci/example/kvstore"
)

func TestStartTendermintRetriesTakenPort(t *testing.T) {
	// Hold a port the OS picked and point the node's gRPC address at it.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer ln.Close()
	taken := ln.Addr().String()
	config := GetConfig(true)
	config.RPC.GRPCListenAddress = "tcp://" + taken

	node := StartTendermint(kvstore.NewInMemoryApplication(), SuppressStdout)
	defer StopTendermint(node)

	require.NotEqual(t, "tcp://"+taken, node.Config().RPC.GRPCListenAddress)
}
