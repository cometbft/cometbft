package http

import (
	"context"
	"testing"

	"github.com/cometbft/cometbft/libs/service"
	"github.com/stretchr/testify/require"
)

func TestWSEventsSubscribeRejectsNegativeCapacity(t *testing.T) {
	// Start only the service lifecycle, not the websocket transport.
	// A negative capacity must be rejected before touching the transport.
	lifecycle := &service.BaseService{}
	*lifecycle = *service.NewBaseService(nil, "test", lifecycle)
	events := &WSEvents{BaseService: *service.NewBaseService(nil, "WSEvents", lifecycle)}
	require.NoError(t, events.BaseService.Start())
	t.Cleanup(func() { require.NoError(t, events.BaseService.Stop()) })

	out, err := events.Subscribe(context.Background(), "subscriber", "tm.event = 'NewBlock'", -1)
	require.EqualError(t, err, "subscription output capacity must be nonnegative")
	require.Nil(t, out)
	require.Empty(t, events.subscriptions)
}
