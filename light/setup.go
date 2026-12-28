package light

import (
	"context"
	"time"

	"github.com/cometbft/cometbft/light/provider"
	"github.com/cometbft/cometbft/light/provider/http"
	"github.com/cometbft/cometbft/light/store"
)

// NewHTTPClient initiates an instance of a light client using HTTP addresses
// for both the primary provider and witnesses of the light client. A trusted
// header and hash must be passed to initialize the client.
//
// See all Option(s) for the additional configuration.
// See NewClient.
func NewHTTPClient(
	ctx context.Context,
	chainID string,
	trustOptions TrustOptions,
	primaryAddress string,
	witnessesAddresses []string,
	trustedStore store.Store,
	options ...Option,
) (*Client, error) {
	providers, err := providersFromAddresses(append(witnessesAddresses, primaryAddress), chainID, trustedStore, trustOptions.RequirePaired)
	if err != nil {
		return nil, err
	}

	return NewClient(
		ctx,
		chainID,
		trustOptions,
		providers[len(providers)-1],
		providers[:len(providers)-1],
		trustedStore,
		options...)
}

// NewHTTPClientFromTrustedStore initiates an instance of a light client using
// HTTP addresses for both the primary provider and witnesses and uses a
// trusted store as the root of trust.
//
// See all Option(s) for the additional configuration.
// See NewClientFromTrustedStore.
func NewHTTPClientFromTrustedStore(
	chainID string,
	trustingPeriod time.Duration,
	primaryAddress string,
	witnessesAddresses []string,
	trustedStore store.Store,
	options ...Option,
) (*Client, error) {
	providers, err := providersFromAddresses(append(witnessesAddresses, primaryAddress), chainID, trustedStore, false)
	if err != nil {
		return nil, err
	}

	return NewClientFromTrustedStore(
		chainID,
		trustingPeriod,
		providers[len(providers)-1],
		providers[:len(providers)-1],
		trustedStore,
		options...)
}

func providersFromAddresses(addrs []string, chainID string, trustedStore store.Store, paired bool) ([]provider.Provider, error) {
	// Stay on the native endpoints when resuming a paired checkpoint.
	if !paired {
		height, err := trustedStore.LastLightBlockHeight()
		if err != nil {
			return nil, err
		}
		if height > 0 {
			block, err := trustedStore.LightBlock(height)
			if err != nil {
				return nil, err
			}
			paired = block.ValidatorSet.IsPaired()
		}
	}
	newProvider := http.New
	if paired {
		newProvider = http.NewPaired
	}
	providers := make([]provider.Provider, len(addrs))
	for idx, address := range addrs {
		p, err := newProvider(chainID, address)
		if err != nil {
			return nil, err
		}
		providers[idx] = p
	}
	return providers, nil
}
