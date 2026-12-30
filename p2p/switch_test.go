package p2p

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/cosmos/gogoproto/proto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/cometbft/cometbft/config"
	"github.com/cometbft/cometbft/crypto/ed25519"
	"github.com/cometbft/cometbft/libs/log"
	"github.com/cometbft/cometbft/libs/service"
	cmtsync "github.com/cometbft/cometbft/libs/sync"
	"github.com/cometbft/cometbft/p2p/conn"
	p2pproto "github.com/cometbft/cometbft/proto/tendermint/p2p"
)

var cfg *config.P2PConfig

func init() {
	cfg = config.DefaultP2PConfig()
	cfg.PexReactor = true
	cfg.AllowDuplicateIP = true
}

type PeerMessage struct {
	Contents proto.Message
	Counter  int
}

type TestReactor struct {
	BaseReactor

	mtx          cmtsync.Mutex
	channels     []*conn.ChannelDescriptor
	logMessages  bool
	msgsCounter  int
	msgsReceived map[byte][]PeerMessage
}

func NewTestReactor(channels []*conn.ChannelDescriptor, logMessages bool) *TestReactor {
	tr := &TestReactor{
		channels:     channels,
		logMessages:  logMessages,
		msgsReceived: make(map[byte][]PeerMessage),
	}
	tr.BaseReactor = *NewBaseReactor("TestReactor", tr)
	tr.SetLogger(log.TestingLogger())
	return tr
}

func (tr *TestReactor) GetChannels() []*conn.ChannelDescriptor {
	return tr.channels
}

func (tr *TestReactor) AddPeer(Peer) {}

func (tr *TestReactor) RemovePeer(Peer, any) {}

func (tr *TestReactor) Receive(e Envelope) {
	if tr.logMessages {
		tr.mtx.Lock()
		defer tr.mtx.Unlock()
		fmt.Printf("Received: %X, %X\n", e.ChannelID, e.Message)
		tr.msgsReceived[e.ChannelID] = append(tr.msgsReceived[e.ChannelID], PeerMessage{Contents: e.Message, Counter: tr.msgsCounter})
		tr.msgsCounter++
	}
}

func (tr *TestReactor) getMsgs(chID byte) []PeerMessage {
	tr.mtx.Lock()
	defer tr.mtx.Unlock()
	return tr.msgsReceived[chID]
}

//-----------------------------------------------------------------------------

// convenience method for creating two switches connected to each other.
// XXX: note this uses net.Pipe and not a proper TCP conn
func MakeSwitchPair(initSwitch func(int, *Switch) *Switch) (*Switch, *Switch) {
	// Create two switches that will be interconnected.
	switches := MakeConnectedSwitches(cfg, 2, initSwitch, Connect2Switches)
	return switches[0], switches[1]
}

func initSwitchFunc(_ int, sw *Switch) *Switch {
	sw.SetAddrBook(&AddrBookMock{
		Addrs:    make(map[string]struct{}),
		OurAddrs: make(map[string]struct{}),
	})

	// Make two reactors of two channels each
	sw.AddReactor("foo", NewTestReactor([]*conn.ChannelDescriptor{
		{ID: byte(0x00), Priority: 10, MessageType: &p2pproto.Message{}},
		{ID: byte(0x01), Priority: 10, MessageType: &p2pproto.Message{}},
	}, true))
	sw.AddReactor("bar", NewTestReactor([]*conn.ChannelDescriptor{
		{ID: byte(0x02), Priority: 10, MessageType: &p2pproto.Message{}},
		{ID: byte(0x03), Priority: 10, MessageType: &p2pproto.Message{}},
	}, true))

	return sw
}

func TestSwitches(t *testing.T) {
	s1, s2 := MakeSwitchPair(initSwitchFunc)
	t.Cleanup(func() {
		if err := s2.Stop(); err != nil {
			t.Error(err)
		}
		if err := s1.Stop(); err != nil {
			t.Error(err)
		}
	})

	if s1.Peers().Size() != 1 {
		t.Errorf("expected exactly 1 peer in s1, got %v", s1.Peers().Size())
	}
	if s2.Peers().Size() != 1 {
		t.Errorf("expected exactly 1 peer in s2, got %v", s2.Peers().Size())
	}

	// Lets send some messages
	ch0Msg := &p2pproto.PexAddrs{
		Addrs: []p2pproto.NetAddress{
			{
				ID: "1",
			},
		},
	}
	ch1Msg := &p2pproto.PexAddrs{
		Addrs: []p2pproto.NetAddress{
			{
				ID: "1",
			},
		},
	}
	ch2Msg := &p2pproto.PexAddrs{
		Addrs: []p2pproto.NetAddress{
			{
				ID: "2",
			},
		},
	}
	// Test BroadcastAsync and TryBroadcast on different channels in parallel.
	// We have no channel capacity concerns, as each broadcast is on a distinct channel
	s1.BroadcastAsync(Envelope{ChannelID: byte(0x00), Message: ch0Msg})
	s1.BroadcastAsync(Envelope{ChannelID: byte(0x01), Message: ch1Msg})
	s1.TryBroadcast(Envelope{ChannelID: byte(0x02), Message: ch2Msg})

	getReactor := func(name string) *TestReactor {
		r, ok := s2.Reactor(name)
		require.True(t, ok)

		tr, ok := r.(*TestReactor)
		require.True(t, ok)

		return tr
	}

	reactorFoo := getReactor("foo")
	reactorBar := getReactor("bar")

	assertMsgReceivedWithTimeout(t, ch0Msg, byte(0x00), reactorFoo, 200*time.Millisecond, 5*time.Second)
	assertMsgReceivedWithTimeout(t, ch1Msg, byte(0x01), reactorFoo, 200*time.Millisecond, 5*time.Second)
	assertMsgReceivedWithTimeout(t, ch2Msg, byte(0x02), reactorBar, 200*time.Millisecond, 5*time.Second)
}

func assertMsgReceivedWithTimeout(
	t *testing.T,
	msg proto.Message,
	channel byte,
	reactor *TestReactor,
	checkPeriod,
	timeout time.Duration,
) {
	ticker := time.NewTicker(checkPeriod)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			msgs := reactor.getMsgs(channel)
			if len(msgs) == 0 {
				t.Fatalf("expected 1 message in channel %v, got %v", channel, len(msgs))
			}

			expectedBytes, err := proto.Marshal(msgs[0].Contents)
			require.NoError(t, err)
			gotBytes, err := proto.Marshal(msg)
			require.NoError(t, err)
			if len(msgs) > 0 {
				if !bytes.Equal(expectedBytes, gotBytes) {
					t.Fatalf("Unexpected message bytes. Wanted: %X, Got: %X", msg, msgs[0].Counter)
				}
				return
			}

		case <-time.After(timeout):
			t.Fatalf("Expected to have received 1 message in channel #%v, got zero", channel)
		}
	}
}

func TestSwitchFiltersOutItself(t *testing.T) {
	s1 := MakeSwitch(cfg, 1, initSwitchFunc)

	// simulate s1 having a public IP by creating a remote peer with the same ID
	rp := &remotePeer{PrivKey: s1.nodeKey.PrivKey, Config: cfg}
	rp.Start()

	// addr should be rejected in addPeer based on the same ID
	err := s1.DialPeerWithAddress(rp.Addr())
	if assert.Error(t, err) {
		if err, ok := err.(ErrRejected); ok {
			if !err.IsSelf() {
				t.Errorf("expected self to be rejected")
			}
		} else {
			t.Errorf("expected ErrRejected")
		}
	}

	assert.True(t, s1.addrBook.OurAddress(rp.Addr()))
	assert.False(t, s1.addrBook.HasAddress(rp.Addr()))

	rp.Stop()

	assertNoPeersAfterTimeout(t, s1, 100*time.Millisecond)
}

func TestSwitchPeerFilter(t *testing.T) {
	var (
		filters = []PeerFilterFunc{
			func(_ IPeerSet, _ Peer) error { return nil },
			func(_ IPeerSet, _ Peer) error { return fmt.Errorf("denied") },
			func(_ IPeerSet, _ Peer) error { return nil },
		}
		sw = MakeSwitch(
			cfg,
			1,
			initSwitchFunc,
			SwitchPeerFilters(filters...),
		)
	)
	err := sw.Start()
	require.NoError(t, err)
	t.Cleanup(func() {
		if err := sw.Stop(); err != nil {
			t.Error(err)
		}
	})

	// simulate remote peer
	rp := &remotePeer{PrivKey: ed25519.GenPrivKey(), Config: cfg}
	rp.Start()
	t.Cleanup(rp.Stop)

	p, err := sw.transport.Dial(*rp.Addr(), peerConfig{
		chDescs:      sw.chDescs,
		onPeerError:  sw.StopPeerForError,
		isPersistent: sw.IsPeerPersistent,
		reactorsByCh: sw.reactorsByCh,
	})
	if err != nil {
		t.Fatal(err)
	}

	err = sw.addPeer(p)
	if err, ok := err.(ErrRejected); ok {
		if !err.IsFiltered() {
			t.Errorf("expected peer to be filtered")
		}
	} else {
		t.Errorf("expected ErrRejected")
	}
}

func TestSwitchPeerFilterTimeout(t *testing.T) {
	var (
		filters = []PeerFilterFunc{
			func(_ IPeerSet, _ Peer) error {
				time.Sleep(10 * time.Millisecond)
				return nil
			},
		}
		sw = MakeSwitch(
			cfg,
			1,
			initSwitchFunc,
			SwitchFilterTimeout(5*time.Millisecond),
			SwitchPeerFilters(filters...),
		)
	)
	err := sw.Start()
	require.NoError(t, err)
	t.Cleanup(func() {
		if err := sw.Stop(); err != nil {
			t.Log(err)
		}
	})

	// simulate remote peer
	rp := &remotePeer{PrivKey: ed25519.GenPrivKey(), Config: cfg}
	rp.Start()
	defer rp.Stop()

	p, err := sw.transport.Dial(*rp.Addr(), peerConfig{
		chDescs:      sw.chDescs,
		onPeerError:  sw.StopPeerForError,
		isPersistent: sw.IsPeerPersistent,
		reactorsByCh: sw.reactorsByCh,
	})
	if err != nil {
		t.Fatal(err)
	}

	err = sw.addPeer(p)
	if _, ok := err.(ErrFilterTimeout); !ok {
		t.Errorf("expected ErrFilterTimeout")
	}
}

func TestSwitchPeerFilterDuplicate(t *testing.T) {
	sw := MakeSwitch(cfg, 1, initSwitchFunc)
	err := sw.Start()
	require.NoError(t, err)
	t.Cleanup(func() {
		if err := sw.Stop(); err != nil {
			t.Error(err)
		}
	})

	// simulate remote peer
	rp := &remotePeer{PrivKey: ed25519.GenPrivKey(), Config: cfg}
	rp.Start()
	defer rp.Stop()

	p, err := sw.transport.Dial(*rp.Addr(), peerConfig{
		chDescs:      sw.chDescs,
		onPeerError:  sw.StopPeerForError,
		isPersistent: sw.IsPeerPersistent,
		reactorsByCh: sw.reactorsByCh,
	})
	if err != nil {
		t.Fatal(err)
	}

	if err := sw.addPeer(p); err != nil {
		t.Fatal(err)
	}

	err = sw.addPeer(p)
	if errRej, ok := err.(ErrRejected); ok {
		if !errRej.IsDuplicate() {
			t.Errorf("expected peer to be duplicate. got %v", errRej)
		}
	} else {
		t.Errorf("expected ErrRejected, got %v", err)
	}
}

func assertNoPeersAfterTimeout(t *testing.T, sw *Switch, timeout time.Duration) {
	time.Sleep(timeout)
	if sw.Peers().Size() != 0 {
		t.Fatalf("Expected %v to not connect to some peers, got %d", sw, sw.Peers().Size())
	}
}

func TestSwitchStopsNonPersistentPeerOnError(t *testing.T) {
	assert, require := assert.New(t), require.New(t)

	sw := MakeSwitch(cfg, 1, initSwitchFunc)
	err := sw.Start()
	if err != nil {
		t.Error(err)
	}
	t.Cleanup(func() {
		if err := sw.Stop(); err != nil {
			t.Error(err)
		}
	})

	// simulate remote peer
	rp := &remotePeer{PrivKey: ed25519.GenPrivKey(), Config: cfg}
	rp.Start()
	defer rp.Stop()

	p, err := sw.transport.Dial(*rp.Addr(), peerConfig{
		chDescs:      sw.chDescs,
		onPeerError:  sw.StopPeerForError,
		isPersistent: sw.IsPeerPersistent,
		reactorsByCh: sw.reactorsByCh,
	})
	require.Nil(err)

	err = sw.addPeer(p)
	require.Nil(err)

	require.NotNil(sw.Peers().Get(rp.ID()))

	// simulate failure by closing connection
	err = p.(*peer).CloseConn()
	require.NoError(err)

	assertNoPeersAfterTimeout(t, sw, 100*time.Millisecond)
	assert.False(p.IsRunning())
}

// PrometheusMetrics registers with the default registry, which panics on a
// second registration, so the test creates its metrics once (go test -count=N).
var stopPeerForErrorMetrics = sync.OnceValue(func() *Metrics {
	return PrometheusMetrics(config.TestInstrumentationConfig().Namespace)
})

func TestSwitchStopPeerForError(t *testing.T) {
	s := httptest.NewServer(promhttp.Handler())
	defer s.Close()

	scrapeMetrics := func() string {
		resp, err := http.Get(s.URL)
		require.NoError(t, err)
		defer resp.Body.Close()
		buf, _ := io.ReadAll(resp.Body)
		return string(buf)
	}

	namespace, subsystem, name := config.TestInstrumentationConfig().Namespace, MetricsSubsystem, "peers"
	re := regexp.MustCompile(namespace + `_` + subsystem + `_` + name + ` ([0-9\.]+)`)
	peersMetricValue := func() float64 {
		matches := re.FindStringSubmatch(scrapeMetrics())
		f, _ := strconv.ParseFloat(matches[1], 64)
		return f
	}

	p2pMetrics := stopPeerForErrorMetrics()

	// make two connected switches
	sw1, sw2 := MakeSwitchPair(func(i int, sw *Switch) *Switch {
		// set metrics on sw1
		if i == 0 {
			opt := WithMetrics(p2pMetrics)
			opt(sw)
		}
		return initSwitchFunc(i, sw)
	})

	assert.Len(t, sw1.Peers().Copy(), 1)
	assert.EqualValues(t, 1, peersMetricValue())

	// send messages to the peer from sw1
	p := sw1.Peers().Copy()[0]
	p.Send(Envelope{
		ChannelID: 0x1,
		Message:   &p2pproto.Message{},
	})

	// stop sw2. this should cause the p to fail,
	// which results in calling StopPeerForError internally
	t.Cleanup(func() {
		if err := sw2.Stop(); err != nil {
			t.Error(err)
		}
	})

	// now call StopPeerForError explicitly, eg. from a reactor
	sw1.StopPeerForError(p, fmt.Errorf("some err"))

	require.Empty(t, len(sw1.Peers().Copy()), 0)
	assert.EqualValues(t, 0, peersMetricValue())
}

func TestSwitchReconnectsToOutboundPersistentPeer(t *testing.T) {
	sw := MakeSwitch(cfg, 1, initSwitchFunc)
	err := sw.Start()
	require.NoError(t, err)
	t.Cleanup(func() {
		if err := sw.Stop(); err != nil {
			t.Error(err)
		}
	})

	// 1. simulate failure by closing connection
	rp := &remotePeer{PrivKey: ed25519.GenPrivKey(), Config: cfg}
	rp.Start()
	defer rp.Stop()

	err = sw.AddPersistentPeers([]string{rp.Addr().String()})
	require.NoError(t, err)

	err = sw.DialPeerWithAddress(rp.Addr())
	require.Nil(t, err)
	require.NotNil(t, sw.Peers().Get(rp.ID()))

	p := sw.Peers().Copy()[0]
	err = p.(*peer).CloseConn()
	require.NoError(t, err)

	waitUntilSwitchHasAtLeastNPeers(sw, 1)
	assert.False(t, p.IsRunning())        // old peer instance
	assert.Equal(t, 1, sw.Peers().Size()) // new peer instance

	// 2. simulate first time dial failure
	rp = &remotePeer{
		PrivKey: ed25519.GenPrivKey(),
		Config:  cfg,
		// Use different interface to prevent duplicate IP filter, this will break
		// beyond two peers.
		listenAddr: "127.0.0.1:0",
	}
	rp.Start()
	defer rp.Stop()

	conf := config.DefaultP2PConfig()
	conf.TestDialFail = true // will trigger a reconnect
	err = sw.addOutboundPeerWithConfig(rp.Addr(), conf)
	require.NotNil(t, err)
	// DialPeerWithAddress - sw.peerConfig resets the dialer
	waitUntilSwitchHasAtLeastNPeers(sw, 2)
	assert.Equal(t, 2, sw.Peers().Size())
}

func TestSwitchReconnectsToInboundPersistentPeer(t *testing.T) {
	sw := MakeSwitch(cfg, 1, initSwitchFunc)
	err := sw.Start()
	require.NoError(t, err)
	t.Cleanup(func() {
		if err := sw.Stop(); err != nil {
			t.Error(err)
		}
	})

	// 1. simulate failure by closing the connection
	rp := &remotePeer{PrivKey: ed25519.GenPrivKey(), Config: cfg}
	rp.Start()
	defer rp.Stop()

	err = sw.AddPersistentPeers([]string{rp.Addr().String()})
	require.NoError(t, err)

	conn, err := rp.Dial(sw.NetAddress())
	require.NoError(t, err)
	waitUntilSwitchHasAtLeastNPeers(sw, 1)
	require.NotNil(t, sw.Peers().Get(rp.ID()))

	conn.Close()

	waitUntilSwitchHasAtLeastNPeers(sw, 1)
	assert.Equal(t, 1, sw.Peers().Size())
}

func TestSwitchReconnectsAfterTransientError(t *testing.T) {
	// ARRANGE
	// Given a switch
	sw := MakeSwitch(cfg, 1, initSwitchFunc)
	err := sw.Start()
	require.NoError(t, err)
	t.Cleanup(func() { _ = sw.Stop() })

	// Given a non-persistent peer
	rp := &remotePeer{PrivKey: ed25519.GenPrivKey(), Config: cfg}
	rp.Start()
	defer rp.Stop()

	err = sw.DialPeerWithAddress(rp.Addr())
	require.NoError(t, err)

	waitUntilSwitchHasAtLeastNPeers(sw, 1)

	p := sw.Peers().Get(rp.ID())
	require.NotNil(t, p)
	require.False(t, p.IsPersistent())

	// ACT
	sw.StopPeerForError(p, &ErrorTransient{Err: errors.New("transient reactor error")})

	// ASSERT
	waitUntilSwitchHasAtLeastNPeers(sw, 1)

	// old peer instance is stopped
	require.False(t, p.IsRunning())

	// but new peer instance is running
	pNew := sw.Peers().Get(rp.ID())
	require.NotNil(t, pNew)
	require.NotEqual(t, p, pNew)
	require.True(t, pNew.IsRunning())
}

func TestSwitchDialPeersAsync(t *testing.T) {
	if testing.Short() {
		return
	}

	sw := MakeSwitch(cfg, 1, initSwitchFunc)
	err := sw.Start()
	require.NoError(t, err)
	t.Cleanup(func() {
		if err := sw.Stop(); err != nil {
			t.Error(err)
		}
	})

	rp := &remotePeer{PrivKey: ed25519.GenPrivKey(), Config: cfg}
	rp.Start()
	defer rp.Stop()

	err = sw.DialPeersAsync([]string{rp.Addr().String()})
	require.NoError(t, err)
	waitUntilSwitchHasAtLeastNPeers(sw, 1)
	require.NotNil(t, sw.Peers().Get(rp.ID()))
}

func waitUntilSwitchHasAtLeastNPeers(sw *Switch, n int) {
	for i := 0; i < 20; i++ {
		time.Sleep(250 * time.Millisecond)
		has := sw.Peers().Size()
		if has >= n {
			break
		}
	}
}

func TestSwitchFullConnectivity(t *testing.T) {
	switches := MakeConnectedSwitches(cfg, 3, initSwitchFunc, Connect2Switches)
	defer func() {
		for _, sw := range switches {
			t.Cleanup(func() {
				if err := sw.Stop(); err != nil {
					t.Error(err)
				}
			})
		}
	}()

	for i, sw := range switches {
		if sw.Peers().Size() != 2 {
			t.Fatalf("Expected each switch to be connected to 2 other, but %d switch only connected to %d", sw.Peers().Size(), i)
		}
	}
}

func TestSwitchAcceptRoutine(t *testing.T) {
	cfg.MaxNumInboundPeers = 5

	// Create some unconditional peers.
	const unconditionalPeersNum = 2
	var (
		unconditionalPeers   = make([]*remotePeer, unconditionalPeersNum)
		unconditionalPeerIDs = make([]string, unconditionalPeersNum)
	)
	for i := 0; i < unconditionalPeersNum; i++ {
		peer := &remotePeer{PrivKey: ed25519.GenPrivKey(), Config: cfg}
		peer.Start()
		unconditionalPeers[i] = peer
		unconditionalPeerIDs[i] = string(peer.ID())
	}

	// make switch
	sw := MakeSwitch(cfg, 1, initSwitchFunc)
	err := sw.AddUnconditionalPeerIDs(unconditionalPeerIDs)
	require.NoError(t, err)
	err = sw.Start()
	require.NoError(t, err)
	t.Cleanup(func() {
		err := sw.Stop()
		require.NoError(t, err)
	})

	// 0. check there are no peers
	assert.Equal(t, 0, sw.Peers().Size())

	// 1. check we connect up to MaxNumInboundPeers
	peers := make([]*remotePeer, 0)
	for i := 0; i < cfg.MaxNumInboundPeers; i++ {
		peer := &remotePeer{PrivKey: ed25519.GenPrivKey(), Config: cfg}
		peers = append(peers, peer)
		peer.Start()
		c, err := peer.Dial(sw.NetAddress())
		require.NoError(t, err)
		// spawn a reading routine to prevent connection from closing
		go func(c net.Conn) {
			for {
				one := make([]byte, 1)
				_, err := c.Read(one)
				if err != nil {
					return
				}
			}
		}(c)
	}
	waitUntilSwitchHasAtLeastNPeers(sw, cfg.MaxNumInboundPeers)
	assert.Equal(t, cfg.MaxNumInboundPeers, sw.Peers().Size())

	// 2. check we close new connections if we already have MaxNumInboundPeers peers
	peer := &remotePeer{PrivKey: ed25519.GenPrivKey(), Config: cfg}
	peer.Start()
	conn, err := peer.Dial(sw.NetAddress())
	require.NoError(t, err)
	// check conn is closed
	one := make([]byte, 1)
	_ = conn.SetReadDeadline(time.Now().Add(10 * time.Millisecond))
	_, err = conn.Read(one)
	assert.Error(t, err)
	assert.Equal(t, cfg.MaxNumInboundPeers, sw.Peers().Size())
	peer.Stop()

	// 3. check we connect to unconditional peers despite the limit.
	for _, peer := range unconditionalPeers {
		c, err := peer.Dial(sw.NetAddress())
		require.NoError(t, err)
		// spawn a reading routine to prevent connection from closing
		go func(c net.Conn) {
			for {
				one := make([]byte, 1)
				_, err := c.Read(one)
				if err != nil {
					return
				}
			}
		}(c)
	}
	waitUntilSwitchHasAtLeastNPeers(sw, cfg.MaxNumInboundPeers+unconditionalPeersNum)
	assert.Equal(t, cfg.MaxNumInboundPeers+unconditionalPeersNum, sw.Peers().Size())

	for _, peer := range peers {
		peer.Stop()
	}
	for _, peer := range unconditionalPeers {
		peer.Stop()
	}
}

type errorTransport struct {
	acceptErr error
}

func (et errorTransport) NetAddress() NetAddress {
	panic("not implemented")
}

func (et errorTransport) Accept(peerConfig) (Peer, error) {
	return nil, et.acceptErr
}

func (errorTransport) Dial(NetAddress, peerConfig) (Peer, error) {
	panic("not implemented")
}

func (errorTransport) Cleanup(Peer) {
	panic("not implemented")
}

func TestSwitchAcceptRoutineErrorCases(t *testing.T) {
	sw := NewSwitch(cfg, errorTransport{ErrFilterTimeout{}})
	assert.NotPanics(t, func() {
		err := sw.Start()
		require.NoError(t, err)
		err = sw.Stop()
		require.NoError(t, err)
	})

	sw = NewSwitch(cfg, errorTransport{ErrRejected{conn: nil, err: errors.New("filtered"), isFiltered: true}})
	assert.NotPanics(t, func() {
		err := sw.Start()
		require.NoError(t, err)
		err = sw.Stop()
		require.NoError(t, err)
	})
	// TODO(melekes) check we remove our address from addrBook

	sw = NewSwitch(cfg, errorTransport{ErrTransportClosed{}})
	assert.NotPanics(t, func() {
		err := sw.Start()
		require.NoError(t, err)
		err = sw.Stop()
		require.NoError(t, err)
	})
}

// mockReactor checks that InitPeer never called before RemovePeer. If that's
// not true, InitCalledBeforeRemoveFinished will return true.
type mockReactor struct {
	*BaseReactor

	// atomic
	removePeerInProgress           uint32
	initCalledBeforeRemoveFinished uint32
}

func (r *mockReactor) RemovePeer(Peer, any) {
	atomic.StoreUint32(&r.removePeerInProgress, 1)
	defer atomic.StoreUint32(&r.removePeerInProgress, 0)
	time.Sleep(100 * time.Millisecond)
}

func (r *mockReactor) InitPeer(peer Peer) Peer {
	if atomic.LoadUint32(&r.removePeerInProgress) == 1 {
		atomic.StoreUint32(&r.initCalledBeforeRemoveFinished, 1)
	}

	return peer
}

func (r *mockReactor) InitCalledBeforeRemoveFinished() bool {
	return atomic.LoadUint32(&r.initCalledBeforeRemoveFinished) == 1
}

// see stopAndRemovePeer
func TestSwitchInitPeerIsNotCalledBeforeRemovePeer(t *testing.T) {
	// make reactor
	reactor := &mockReactor{}
	reactor.BaseReactor = NewBaseReactor("mockReactor", reactor)

	// make switch
	sw := MakeSwitch(cfg, 1, func(i int, sw *Switch) *Switch {
		sw.AddReactor("mock", reactor)
		return sw
	})
	err := sw.Start()
	require.NoError(t, err)
	t.Cleanup(func() {
		if err := sw.Stop(); err != nil {
			t.Error(err)
		}
	})

	// add peer
	rp := &remotePeer{PrivKey: ed25519.GenPrivKey(), Config: cfg}
	rp.Start()
	defer rp.Stop()
	_, err = rp.Dial(sw.NetAddress())
	require.NoError(t, err)

	// wait till the switch adds rp to the peer set, then stop the peer asynchronously
	for {
		time.Sleep(20 * time.Millisecond)
		if peer := sw.Peers().Get(rp.ID()); peer != nil {
			go sw.StopPeerForError(peer, "test")
			break
		}
	}

	// simulate peer reconnecting to us
	_, err = rp.Dial(sw.NetAddress())
	require.NoError(t, err)
	// wait till the switch adds rp to the peer set
	time.Sleep(50 * time.Millisecond)

	// make sure reactor.RemovePeer is finished before InitPeer is called
	assert.False(t, reactor.InitCalledBeforeRemoveFinished())
}

func makeSwitchForBenchmark(b *testing.B) *Switch {
	b.Helper()
	s1, s2 := MakeSwitchPair(initSwitchFunc)
	b.Cleanup(func() {
		if err := s2.Stop(); err != nil {
			b.Error(err)
		}
		if err := s1.Stop(); err != nil {
			b.Error(err)
		}
	})
	// Allow time for goroutines to boot up
	time.Sleep(1 * time.Second)
	return s1
}

func BenchmarkSwitchBroadcast(b *testing.B) {
	sw := makeSwitchForBenchmark(b)
	chMsg := &p2pproto.PexAddrs{
		Addrs: []p2pproto.NetAddress{
			{
				ID: "1",
			},
		},
	}

	b.ResetTimer()

	// Send random message from foo channel to another
	for i := 0; i < b.N; i++ {
		chID := byte(i % 4)
		sw.BroadcastAsync(Envelope{ChannelID: chID, Message: chMsg})
	}
}

func BenchmarkSwitchTryBroadcast(b *testing.B) {
	sw := makeSwitchForBenchmark(b)
	chMsg := &p2pproto.PexAddrs{
		Addrs: []p2pproto.NetAddress{
			{
				ID: "1",
			},
		},
	}

	b.ResetTimer()

	// Send random message from foo channel to another
	for i := 0; i < b.N; i++ {
		chID := byte(i % 4)
		sw.TryBroadcast(Envelope{ChannelID: chID, Message: chMsg})
	}
}

func TestSwitchRemovalErr(t *testing.T) {
	sw1, sw2 := MakeSwitchPair(initSwitchFunc)

	require.Len(t, sw1.Peers().Copy(), 1)
	p := sw1.Peers().Copy()[0]

	sw2.StopPeerForError(p, fmt.Errorf("peer should error"))

	assert.Equal(t, sw2.peers.Add(p).Error(), ErrPeerRemoval{}.Error())
}

// A duplicate of a connected peer, stopped for an error (the loser of a race between two
// connections to one node), must not take the connected peer out of the switch's set.
func TestSwitchStopPeerForErrorOfDuplicateKeepsPeer(t *testing.T) {
	sw1, sw2 := MakeSwitchPair(initSwitchFunc)
	t.Cleanup(func() {
		_ = sw1.Stop()
		_ = sw2.Stop()
	})
	require.Equal(t, 1, sw1.Peers().Size())
	connected := sw1.Peers().Copy()[0]

	duplicate := &mockPeer{ip: net.IP{127, 0, 0, 1}, id: connected.ID()} // the switches are joined by pipes, which have no IP
	duplicate.BaseService = *service.NewBaseService(nil, "duplicate", duplicate)
	require.NoError(t, duplicate.Start())

	sw1.StopPeerForError(duplicate, errors.New("lost the race to be added"))

	assert.Same(t, connected, sw1.Peers().Get(connected.ID()), "the connected peer left the set")
	assert.True(t, connected.IsRunning())
	assert.False(t, duplicate.IsRunning())
}

// barrierReactor holds every InitPeer call until a given number have arrived, so that
// concurrent addPeer calls for one ID all pass filterPeer's duplicate check before any of
// them reaches peers.Add: the race between an inbound and an outbound connection to one node.
type barrierReactor struct {
	*BaseReactor
	barrier *sync.WaitGroup
}

func (r *barrierReactor) InitPeer(peer Peer) Peer {
	r.barrier.Done()
	r.barrier.Wait()
	return peer
}

func (*barrierReactor) AddPeer(Peer)         {}
func (*barrierReactor) RemovePeer(Peer, any) {}

func TestSwitchDuplicatePeerRaceKeepsWinner(t *testing.T) {
	var barrier sync.WaitGroup
	barrier.Add(2)
	reactor := &barrierReactor{barrier: &barrier}
	reactor.BaseReactor = NewBaseReactor("barrier", reactor)

	sw := MakeSwitch(cfg, 1, func(_ int, sw *Switch) *Switch {
		sw.AddReactor("barrier", reactor)
		return sw
	})
	require.NoError(t, sw.Start())
	t.Cleanup(func() {
		if err := sw.Stop(); err != nil {
			t.Error(err)
		}
	})

	// Two connections from the same node race into addPeer.
	nodeKey := NodeKey{PrivKey: ed25519.GenPrivKey()}
	id := nodeKey.ID()
	type result struct {
		peer *mockPeer
		err  error
	}
	results := make(chan result, 2)
	for i := 0; i < 2; i++ {
		p := &mockPeer{ip: net.IP{127, 0, 0, 1}, id: id}
		p.BaseService = *service.NewBaseService(nil, "racing", p)
		go func() { results <- result{p, sw.addPeer(p)} }()
	}
	var winner, loser *mockPeer
	for i := 0; i < 2; i++ {
		r := <-results
		if r.err == nil {
			winner = r.peer
			continue
		}
		require.ErrorAs(t, r.err, &ErrSwitchDuplicatePeerID{})
		loser = r.peer
	}
	require.NotNil(t, winner, "neither racing peer was added")
	require.NotNil(t, loser, "both racing peers were added")
	require.True(t, loser.IsRunning(), "addPeer starts a peer before adding it")

	// The loser's connection is closed and its error callback stops it, before the add
	// path does.
	sw.StopPeerForError(loser, errors.New("use of closed network connection"))

	require.NotNil(t, sw.Peers().Get(id), "the winner left the peer set")
	assert.Same(t, winner, sw.Peers().Get(id))
	assert.True(t, winner.IsRunning())
	assert.True(t, sw.IsDialingOrExistingAddress(&NetAddress{ID: id, IP: net.IP{127, 0, 0, 1}, Port: 26656}),
		"the switch would dial a node it is connected to")
}

// filteringReactor is a mock reactor that optionally filters messages via the
// MsgByteFilter implementation
type filteringTestReactor struct {
	*TestReactor
	filterCalls atomic.Int32
	rejectErr   error // if non-nil, FilterMsgBytes returns this for matching channel
	channelID   byte
}

func newFilteringTestReactor(channels []*conn.ChannelDescriptor, channelID byte, rejectErr error) *filteringTestReactor {
	return &filteringTestReactor{
		TestReactor: NewTestReactor(channels, true),
		channelID:   channelID,
		rejectErr:   rejectErr,
	}
}

func (r *filteringTestReactor) FilterMsgBytes(chID byte, _ Peer, _ []byte) error {
	if chID != r.channelID {
		return nil
	}
	r.filterCalls.Add(1)
	return r.rejectErr
}

func TestSwitchMsgBytesFilter(t *testing.T) {
	const filterChID = byte(0x00)

	// s1 accepts all bytes and s2 rejects bytes on filterChID
	makeReactor := func(i int) *filteringTestReactor {
		var rejectErr error
		if i == 1 {
			rejectErr = errors.New("rejected by filter for test")
		}
		return newFilteringTestReactor(
			[]*conn.ChannelDescriptor{
				{ID: filterChID, Priority: 10, MessageType: &p2pproto.Message{}},
			},
			filterChID,
			rejectErr,
		)
	}

	reactors := make(map[int]*filteringTestReactor)

	sw1, sw2 := MakeSwitchPair(func(i int, sw *Switch) *Switch {
		sw.SetAddrBook(&AddrBookMock{
			Addrs:    make(map[string]struct{}),
			OurAddrs: make(map[string]struct{}),
		})
		r := makeReactor(i)
		reactors[i] = r
		sw.AddReactor("filterTest", r)
		return sw
	})
	t.Cleanup(func() {
		_ = sw1.Stop()
		_ = sw2.Stop()
	})

	require.Equal(t, 1, sw1.Peers().Size())
	require.Equal(t, 1, sw2.Peers().Size())

	// s1 broadcasts on the rejected channel, s2's filter must drop the message
	// before proto.Unmarshal and disconnect s1 via mconn._recover
	msg := &p2pproto.PexAddrs{Addrs: []p2pproto.NetAddress{{ID: "1"}}}
	sw1.BroadcastAsync(Envelope{ChannelID: filterChID, Message: msg})

	// ensure s2's filter ran
	require.Eventually(t, func() bool {
		return reactors[1].filterCalls.Load() >= 1
	}, 5*time.Second, 50*time.Millisecond)

	// Receive was never called (rejection happened before unmarshal)
	require.Empty(t, reactors[1].getMsgs(filterChID))

	// s2 dropped s1
	require.Eventually(t, func() bool {
		return sw2.Peers().Size() == 0
	}, 5*time.Second, 50*time.Millisecond)
}

// flakyRemote accepts connections and completes the handshake on each. It
// closes the first failures connections right after the handshake, as a node
// does that still holds an earlier connection from the dialer ("duplicate
// ID"), and keeps the following ones open.
type flakyRemote struct {
	rp       *remotePeer
	failures int64
	accepted atomic.Int64
}

func newFlakyRemote(t *testing.T, failures int64) *flakyRemote {
	t.Helper()

	l, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)

	privKey := ed25519.GenPrivKey()
	fr := &flakyRemote{
		rp: &remotePeer{
			PrivKey:  privKey,
			Config:   cfg,
			addr:     NewNetAddress(PubKeyToID(privKey.PubKey()), l.Addr()),
			channels: []byte{testCh},
			listener: l,
		},
		failures: failures,
	}

	var (
		mtx   sync.Mutex
		conns []net.Conn
	)
	t.Cleanup(func() {
		_ = l.Close()
		mtx.Lock()
		defer mtx.Unlock()
		for _, c := range conns {
			_ = c.Close()
		}
	})

	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go func() {
				pc, err := testInboundPeerConn(c, fr.rp.Config, fr.rp.PrivKey)
				if err == nil {
					_, err = handshake(pc.conn, time.Second, fr.rp.nodeInfo())
				}
				if err != nil || fr.accepted.Add(1) <= fr.failures {
					_ = c.Close()
					return
				}
				mtx.Lock()
				conns = append(conns, c)
				mtx.Unlock()
			}()
		}
	}()

	return fr
}

// slowAddPeerReactor takes a while to add a peer, as the reactors of a node do.
type slowAddPeerReactor struct {
	BaseReactor
	delay time.Duration
}

func (*slowAddPeerReactor) GetChannels() []*conn.ChannelDescriptor {
	return []*conn.ChannelDescriptor{{ID: testCh, Priority: 1}}
}

func (r *slowAddPeerReactor) AddPeer(Peer) { time.Sleep(r.delay) }

func makeSwitchWithSlowAddPeer(t *testing.T, persistentPeer *NetAddress) *Switch {
	t.Helper()

	sw := MakeSwitch(cfg, 1, func(_ int, sw *Switch) *Switch {
		r := &slowAddPeerReactor{delay: 100 * time.Millisecond}
		r.BaseReactor = *NewBaseReactor("slow", r)
		sw.AddReactor("slow", r)
		return sw
	})
	require.NoError(t, sw.AddPersistentPeers([]string{persistentPeer.String()}))
	require.NoError(t, sw.Start())
	t.Cleanup(func() { _ = sw.Stop() })

	return sw
}

// A persistent peer that fails while the routine that reconnected to it is
// still adding it must be dialed again.
func TestSwitchReconnectsToPersistentPeerThatFailsWhileBeingAdded(t *testing.T) {
	fr := newFlakyRemote(t, 3)
	sw := makeSwitchWithSlowAddPeer(t, fr.rp.addr)

	go sw.reconnectToPeer(fr.rp.addr)

	// the failing connections are in the peer set for a moment as well. A
	// connection that fails before it is added to the set is a failed dial,
	// which is repeated after reconnectInterval: allow for one.
	require.Eventually(t, func() bool { return fr.accepted.Load() == 4 && sw.Peers().Has(fr.rp.ID()) },
		reconnectInterval+dialRandomizerIntervalMilliseconds*time.Millisecond+5*time.Second, 10*time.Millisecond,
		"persistent peer was not dialed again")

	// the peer stays connected and the reconnect routine ends.
	require.Eventually(t, func() bool { return !sw.reconnecting.Has(string(fr.rp.ID())) },
		time.Second, 10*time.Millisecond)
	require.True(t, sw.Peers().Has(fr.rp.ID()))
	require.EqualValues(t, 4, fr.accepted.Load())
}

// Same as above when the peer was not dialed by reconnectToPeer, but as on
// node start: the reconnect routine finds the address still being dialed.
func TestSwitchReconnectsToPersistentPeerThatFailsDuringFirstDial(t *testing.T) {
	fr := newFlakyRemote(t, 1)
	sw := makeSwitchWithSlowAddPeer(t, fr.rp.addr)

	// the dial returns an error if the peer fails before it is added to the
	// peer set, and nil if it fails after: the peer is reconnected to either way.
	_ = sw.DialPeerWithAddress(fr.rp.addr)

	// reconnectInterval and its randomization pass before the second dial.
	require.Eventually(t, func() bool { return fr.accepted.Load() == 2 && sw.Peers().Has(fr.rp.ID()) },
		reconnectInterval+dialRandomizerIntervalMilliseconds*time.Millisecond+2*time.Second, 10*time.Millisecond,
		"persistent peer was not dialed again")
}
