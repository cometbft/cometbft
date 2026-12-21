package node

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	dbm "github.com/cometbft/cometbft-db"

	cfg "github.com/cometbft/cometbft/config"
	"github.com/cometbft/cometbft/libs/log"
	"github.com/cometbft/cometbft/p2p"
	proxymocks "github.com/cometbft/cometbft/proxy/mocks"
	sm "github.com/cometbft/cometbft/state"
	"github.com/cometbft/cometbft/statesync"
	ssmocks "github.com/cometbft/cometbft/statesync/mocks"
	"github.com/cometbft/cometbft/store"
)

// blockSyncStub satisfies the blocksyncEnabler assertion in performStateSync.
type blockSyncStub struct{ p2p.Reactor }

func (blockSyncStub) Enable(sm.State) error { return nil }

// The goroutine started by performStateSync must end once the state sync
// reactor is stopped, which is what Node.OnStop does through the switch.
func TestPerformStateSyncStopsWithReactor(t *testing.T) {
	scfg := cfg.DefaultStateSyncConfig()
	scfg.Enable = true
	scfg.DiscoveryTime = 5 * time.Second

	reactor := statesync.NewReactor(*scfg, &proxymocks.AppConnSnapshot{}, &proxymocks.AppConnQuery{}, statesync.NopMetrics())
	reactor.SetLogger(log.TestingLogger())
	reactor.SetSwitch(p2p.MakeSwitch(cfg.DefaultP2PConfig(), 0, func(_ int, sw *p2p.Switch) *p2p.Switch { return sw }))
	require.NoError(t, reactor.Start())

	nodeCfg := cfg.DefaultConfig()
	nodeCfg.StateSync = scfg
	n := &Node{
		config:            nodeCfg,
		stateSyncReactor:  reactor,
		stateSyncProvider: ssmocks.NewStateProvider(t), // never called, only avoids building a light client
		bcReactor:         blockSyncStub{},
		stateStore:        sm.NewStore(dbm.NewMemDB(), sm.StoreOptions{}),
		blockStore:        store.NewBlockStore(dbm.NewMemDB()),
	}

	require.NoError(t, n.performStateSync())
	require.NoError(t, reactor.Stop())
	require.True(t, n.waitStateSync(2*time.Second), "state sync goroutine still running after the reactor was stopped")
}

// A goroutine that ignores cancellation (an ABCI call or state provider that
// blocks regardless of the context) must not hang OnStop forever.
func TestWaitStateSyncTimesOut(t *testing.T) {
	n := &Node{}
	release := make(chan struct{})
	n.stateSyncWG.Add(1)
	go func() {
		defer n.stateSyncWG.Done()
		<-release
	}()

	require.False(t, n.waitStateSync(50*time.Millisecond))

	close(release)
	require.True(t, n.waitStateSync(2*time.Second))
}
