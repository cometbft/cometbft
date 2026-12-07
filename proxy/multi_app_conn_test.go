package proxy

import (
	"errors"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	abcicli "github.com/cometbft/cometbft/abci/client"
	abcimocks "github.com/cometbft/cometbft/abci/client/mocks"
	"github.com/cometbft/cometbft/proxy/mocks"
)

func TestAppConns_Start_Stop(t *testing.T) {
	quitCh := make(<-chan struct{})

	clientCreatorMock := &mocks.ClientCreator{}

	clientMock := &abcimocks.Client{}
	clientMock.On("SetLogger", mock.Anything).Return().Times(4)
	clientMock.On("Start").Return(nil).Times(4)
	clientMock.On("Stop").Return(nil).Times(4)
	clientMock.On("Quit").Return(quitCh).Times(4)

	clientCreatorMock.On("NewABCIClient").Return(clientMock, nil).Times(4)

	appConns := NewAppConns(clientCreatorMock, NopMetrics())

	err := appConns.Start()
	require.NoError(t, err)

	time.Sleep(100 * time.Millisecond)

	err = appConns.Stop()
	require.NoError(t, err)

	clientMock.AssertExpectations(t)
}

// A clean stop must not call cmtos.Kill, even though the stopped clients
// report an error.
func TestAppConns_StopDoesNotKill(t *testing.T) {
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGTERM)
	t.Cleanup(func() { signal.Stop(sigCh) })

	quitCh := make(chan struct{})
	var recvQuitCh <-chan struct{} = quitCh
	var closeQuit sync.Once

	clientCreatorMock := &mocks.ClientCreator{}

	clientMock := &abcimocks.Client{}
	clientMock.On("SetLogger", mock.Anything).Return()
	clientMock.On("Start").Return(nil)
	clientMock.On("Stop").Run(func(mock.Arguments) {
		closeQuit.Do(func() { close(quitCh) })
	}).Return(nil)
	clientMock.On("Quit").Return(recvQuitCh)
	clientMock.On("Error").Return(abcicli.ErrClientStopped).Maybe()

	clientCreatorMock.On("NewABCIClient").Return(clientMock, nil)

	appConns := NewAppConns(clientCreatorMock, NopMetrics())
	require.NoError(t, appConns.Start())
	require.NoError(t, appConns.Stop())

	select {
	case <-sigCh:
		t.Fatal("a clean stop sent SIGTERM")
	case <-time.After(500 * time.Millisecond):
	}
}

// Upon failure, we call cmtos.Kill
func TestAppConns_Failure(t *testing.T) {
	ok := make(chan struct{})
	c := make(chan os.Signal, 1)
	signal.Notify(c, syscall.SIGTERM)
	go func() {
		for range c {
			close(ok)
		}
	}()

	quitCh := make(chan struct{})
	var recvQuitCh <-chan struct{} = quitCh

	clientCreatorMock := &mocks.ClientCreator{}

	clientMock := &abcimocks.Client{}
	clientMock.On("SetLogger", mock.Anything).Return()
	clientMock.On("Start").Return(nil)
	clientMock.On("Stop").Return(nil)

	clientMock.On("Quit").Return(recvQuitCh)
	clientMock.On("Error").Return(errors.New("EOF")).Once()

	clientCreatorMock.On("NewABCIClient").Return(clientMock, nil)

	appConns := NewAppConns(clientCreatorMock, NopMetrics())

	err := appConns.Start()
	require.NoError(t, err)
	t.Cleanup(func() {
		if err := appConns.Stop(); err != nil {
			t.Error(err)
		}
	})

	// simulate failure
	close(quitCh)

	select {
	case <-ok:
		t.Log("SIGTERM successfully received")
	case <-time.After(5 * time.Second):
		t.Fatal("expected process to receive SIGTERM signal")
	}
}
