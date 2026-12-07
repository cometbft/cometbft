package abcicli_test

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	abcicli "github.com/cometbft/cometbft/abci/client"
	"github.com/cometbft/cometbft/abci/server"
	"github.com/cometbft/cometbft/abci/types"
	cmtrand "github.com/cometbft/cometbft/libs/rand"
	"github.com/cometbft/cometbft/libs/service"
)

func TestCalls(t *testing.T) {
	ctx := t.Context()
	app := types.BaseApplication{}

	_, c := setupClientServer(t, app)

	resp := make(chan error, 1)
	go func() {
		res, err := c.Echo(ctx, "hello")
		require.NoError(t, err)
		require.NotNil(t, res)
		resp <- c.Error()
	}()

	select {
	case <-time.After(time.Second):
		require.Fail(t, "No response arrived")
	case err, ok := <-resp:
		require.True(t, ok, "Must not close channel")
		assert.NoError(t, err, "This should return success")
	}
}

func TestHangingAsyncCalls(t *testing.T) {
	app := slowApp{}

	s, c := setupClientServer(t, app)

	resp := make(chan error, 1)
	go func() {
		// Call CheckTx
		reqres, err := c.CheckTxAsync(context.Background(), &types.RequestCheckTx{})
		require.NoError(t, err)
		// wait 50 ms for all events to travel socket, but
		// no response yet from server
		time.Sleep(50 * time.Millisecond)
		// kill the server, so the connections break
		err = s.Stop()
		require.NoError(t, err)

		// wait for the response from CheckTx
		reqres.Wait()
		resp <- c.Error()
	}()

	select {
	case <-time.After(time.Second):
		require.Fail(t, "No response arrived")
	case err, ok := <-resp:
		require.True(t, ok, "Must not close channel")
		assert.Error(t, err, "We should get EOF error")
	}
}

func TestBulk(t *testing.T) {
	const numTxs = 700000
	// use a socket instead of a port
	socketFile := fmt.Sprintf("test-%08x.sock", rand.Int31n(1<<30))
	defer os.Remove(socketFile)
	socket := fmt.Sprintf("unix://%v", socketFile)
	app := types.NewBaseApplication()
	// Start the listener
	server := server.NewSocketServer(socket, app)
	t.Cleanup(func() {
		if err := server.Stop(); err != nil {
			t.Log(err)
		}
	})
	err := server.Start()
	require.NoError(t, err)

	// Connect to the socket
	client := abcicli.NewSocketClient(socket, false)

	t.Cleanup(func() {
		if err := client.Stop(); err != nil {
			t.Log(err)
		}
	})

	err = client.Start()
	require.NoError(t, err)

	// Construct request
	rfb := &types.RequestFinalizeBlock{Txs: make([][]byte, numTxs)}
	for counter := 0; counter < numTxs; counter++ {
		rfb.Txs[counter] = []byte("test")
	}
	// Send bulk request
	res, err := client.FinalizeBlock(context.Background(), rfb)
	require.NoError(t, err)
	require.Equal(t, numTxs, len(res.TxResults), "Number of txs doesn't match")
	for _, tx := range res.TxResults {
		require.Equal(t, uint32(0), tx.Code, "Tx failed")
	}

	// Send final flush message
	err = client.Flush(context.Background())
	require.NoError(t, err)
}

func setupClientServer(t *testing.T, app types.Application) (
	service.Service, abcicli.Client,
) {
	t.Helper()

	// some port between 20k and 30k
	port := 20000 + cmtrand.Int32()%10000
	addr := fmt.Sprintf("localhost:%d", port)

	s := server.NewSocketServer(addr, app)
	err := s.Start()
	require.NoError(t, err)

	t.Cleanup(func() {
		if err := s.Stop(); err != nil {
			t.Log(err)
		}
	})

	c := abcicli.NewSocketClient(addr, true)
	err = c.Start()
	require.NoError(t, err)

	t.Cleanup(func() {
		if err := c.Stop(); err != nil {
			t.Log(err)
		}
	})

	return s, c
}

func TestInsertTxReapTxsSocket(t *testing.T) {
	ctx := t.Context()
	_, c := setupClientServer(t, types.BaseApplication{})

	insertRes, err := c.InsertTx(ctx, &types.RequestInsertTx{Tx: []byte("test")})
	require.NoError(t, err)
	require.NotNil(t, insertRes)

	reapRes, err := c.ReapTxs(ctx, &types.RequestReapTxs{})
	require.NoError(t, err)
	require.NotNil(t, reapRes)
}

type slowApp struct {
	types.BaseApplication
}

func (slowApp) CheckTx(context.Context, *types.RequestCheckTx) (*types.ResponseCheckTx, error) {
	time.Sleep(time.Second)
	return &types.ResponseCheckTx{}, nil
}

// TestStoppedClientReturnsError ensures that a call in flight when the client
// stops, and a call made after it stops, return an error instead of a nil
// response or a hang.
func TestStoppedClientReturnsError(t *testing.T) {
	ctx := t.Context()
	app := heldCheckTxApp{received: make(chan struct{}), release: make(chan struct{})}
	defer close(app.release)
	_, c := setupClientServer(t, app)

	inFlight := make(chan error, 1)
	go func() {
		_, err := c.CheckTx(ctx, &types.RequestCheckTx{})
		inFlight <- err
	}()
	select {
	case <-app.received:
	case <-time.After(5 * time.Second):
		t.Fatal("server did not receive CheckTx")
	}
	require.NoError(t, c.Stop())

	select {
	case err := <-inFlight:
		require.ErrorIs(t, err, abcicli.ErrClientStopped)
	case <-time.After(5 * time.Second):
		t.Fatal("in-flight call did not return")
	}

	afterStop := make(chan error, 1)
	go func() {
		_, err := c.Echo(ctx, "hello")
		afterStop <- err
	}()
	select {
	case err := <-afterStop:
		require.ErrorIs(t, err, abcicli.ErrClientStopped)
	case <-time.After(5 * time.Second):
		t.Fatal("call after stop did not return")
	}
}

// heldCheckTxApp signals when CheckTx arrives and holds the response until
// release is closed.
type heldCheckTxApp struct {
	types.BaseApplication
	received chan struct{}
	release  chan struct{}
}

func (a heldCheckTxApp) CheckTx(context.Context, *types.RequestCheckTx) (*types.ResponseCheckTx, error) {
	close(a.received)
	<-a.release
	return &types.ResponseCheckTx{}, nil
}

// TestCallbackInvokedWhenSetLate ensures that the callback is invoked when
// set after the client completes the call into the app. Currently this
// test relies on the callback being allowed to be invoked twice if set multiple
// times, once when set early and once when set late.
func TestCallbackInvokedWhenSetLate(t *testing.T) {
	ctx := t.Context()

	wg := &sync.WaitGroup{}
	wg.Add(1)
	app := blockedABCIApplication{
		wg: wg,
	}
	_, c := setupClientServer(t, app)
	reqRes, err := c.CheckTxAsync(ctx, &types.RequestCheckTx{})
	require.NoError(t, err)

	done := make(chan struct{})
	cb := func(_ *types.Response) {
		close(done)
	}
	reqRes.SetCallback(cb)
	app.wg.Done()
	<-done

	var called bool
	cb = func(_ *types.Response) {
		called = true
	}
	reqRes.SetCallback(cb)
	require.True(t, called)
}

type blockedABCIApplication struct {
	wg *sync.WaitGroup
	types.BaseApplication
}

func (b blockedABCIApplication) CheckTxAsync(ctx context.Context, r *types.RequestCheckTx) (*types.ResponseCheckTx, error) {
	b.wg.Wait()
	return b.CheckTx(ctx, r)
}

func TestResponseCallbackNoDeadlock(t *testing.T) {
	ctx := t.Context()
	_, c := setupClientServer(t, types.BaseApplication{})

	var once sync.Once
	done := make(chan struct{})
	c.SetResponseCallback(func(_ *types.Request, _ *types.Response) {
		_ = c.Error() // re-enters cli.mtx; deadlocks without the fix
		once.Do(func() { close(done) })
	})

	_, err := c.CheckTxAsync(ctx, &types.RequestCheckTx{})
	require.NoError(t, err)

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("deadlock: response callback did not complete")
	}
}

func TestResponseCallbackSeesErrorState(t *testing.T) {
	ctx := t.Context()
	_, c := setupClientServer(t, types.BaseApplication{})

	inCallback := make(chan struct{})
	proceed := make(chan struct{})
	cbErrCh := make(chan error, 1)
	var once sync.Once

	c.SetResponseCallback(func(_ *types.Request, _ *types.Response) {
		once.Do(func() {
			close(inCallback)
			<-proceed
			cbErrCh <- c.Error()
		})
	})

	_, err := c.CheckTxAsync(ctx, &types.RequestCheckTx{})
	require.NoError(t, err)

	select {
	case <-inCallback:
	case <-time.After(5 * time.Second):
		t.Fatal("callback did not start")
	}

	type errorSetter interface{ StopForError(error) }
	injected := errors.New("injected test error")
	c.(errorSetter).StopForError(injected)

	close(proceed)

	select {
	case cbErr := <-cbErrCh:
		require.ErrorIs(t, cbErr, injected)
	case <-time.After(5 * time.Second):
		t.Fatal("callback did not complete")
	}
}

// TestCallbackInvokedWhenSetEarly ensures that the callback is invoked when
// set before the client completes the call into the app.
func TestCallbackInvokedWhenSetEarly(t *testing.T) {
	ctx := t.Context()

	wg := &sync.WaitGroup{}
	wg.Add(1)
	app := blockedABCIApplication{
		wg: wg,
	}
	_, c := setupClientServer(t, app)
	reqRes, err := c.CheckTxAsync(ctx, &types.RequestCheckTx{})
	require.NoError(t, err)

	done := make(chan struct{})
	cb := func(_ *types.Response) {
		close(done)
	}
	reqRes.SetCallback(cb)
	app.wg.Done()

	called := func() bool {
		select {
		case <-done:
			return true
		default:
			return false
		}
	}
	require.Eventually(t, called, time.Second, time.Millisecond*25)
}
