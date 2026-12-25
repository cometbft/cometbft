package privval

import (
	"bytes"
	"fmt"
	"time"

	"github.com/cosmos/gogoproto/proto"

	"github.com/cometbft/cometbft/crypto"
	cmterrors "github.com/cometbft/cometbft/types/errors"

	cryptoenc "github.com/cometbft/cometbft/crypto/encoding"
	privvalproto "github.com/cometbft/cometbft/proto/tendermint/privval"
	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	"github.com/cometbft/cometbft/types"
)

const fieldResponse = "response"

// SignerClient implements PrivValidator.
// Handles remote validator connections that provide signing services
type SignerClient struct {
	endpoint *SignerListenerEndpoint
	chainID  string
}

var _ types.PrivValidator = (*SignerClient)(nil)

// NewSignerClient returns an instance of SignerClient.
// it will start the endpoint (if not already started)
func NewSignerClient(endpoint *SignerListenerEndpoint, chainID string) (*SignerClient, error) {
	if !endpoint.IsRunning() {
		if err := endpoint.Start(); err != nil {
			return nil, fmt.Errorf("failed to start listener endpoint: %w", err)
		}
	}

	return &SignerClient{endpoint: endpoint, chainID: chainID}, nil
}

// Close closes the underlying connection
func (sc *SignerClient) Close() error {
	return sc.endpoint.Close()
}

// IsConnected indicates with the signer is connected to a remote signing service
func (sc *SignerClient) IsConnected() bool {
	return sc.endpoint.IsConnected()
}

// WaitForConnection waits maxWait for a connection or returns a timeout error
func (sc *SignerClient) WaitForConnection(maxWait time.Duration) error {
	return sc.endpoint.WaitForConnection(maxWait)
}

//--------------------------------------------------------
// Implement PrivValidator

// Ping sends a ping request to the remote signer
func (sc *SignerClient) Ping() error {
	response, err := sc.endpoint.SendRequest(mustWrapMsg(&privvalproto.PingRequest{}))
	if err != nil {
		sc.endpoint.Logger.Error("SignerClient::Ping", "err", err)
		return nil
	}

	pb := response.GetPingResponse()
	if pb == nil {
		return err
	}

	return nil
}

// GetPubKey retrieves a public key from a remote signer
// returns an error if client is not able to provide the key
func (sc *SignerClient) GetPubKey() (crypto.PubKey, error) {
	response, err := sc.endpoint.SendRequest(mustWrapMsg(&privvalproto.PubKeyRequest{ChainId: sc.chainID}))
	if err != nil {
		return nil, fmt.Errorf("send: %w", err)
	}

	resp := response.GetPubKeyResponse()
	if resp == nil {
		return nil, cmterrors.ErrRequiredField{Field: fieldResponse}
	}
	if resp.Error != nil {
		return nil, &RemoteSignerError{Code: int(resp.Error.Code), Description: resp.Error.Description}
	}

	pk, err := cryptoenc.PubKeyFromProto(resp.PubKey)
	if err != nil {
		return nil, err
	}

	return pk, nil
}

// SignVote requests a remote signer to sign a vote
func (sc *SignerClient) SignVote(chainID string, vote *cmtproto.Vote) error {
	response, err := sc.endpoint.SendRequest(mustWrapMsg(&privvalproto.SignVoteRequest{Vote: vote, ChainId: chainID}))
	if err != nil {
		return err
	}

	resp := response.GetSignedVoteResponse()
	if resp == nil {
		return cmterrors.ErrRequiredField{Field: fieldResponse}
	}
	if resp.Error != nil {
		return &RemoteSignerError{Code: int(resp.Error.Code), Description: resp.Error.Description}
	}
	if err := checkSignedVote(vote, &resp.Vote); err != nil {
		return err
	}

	*vote = resp.Vote

	return nil
}

// checkSignedVote rejects a signed vote that is not the vote we asked to have
// signed. The signer may only fill in the signatures, and replace the
// timestamp: a FilePV that already signed this height/round/step before
// crashing returns its earlier signature together with the timestamp it was
// made over.
func checkSignedVote(sent, signed *cmtproto.Vote) error {
	switch {
	case signed.Type != sent.Type,
		signed.Height != sent.Height,
		signed.Round != sent.Round,
		signed.ValidatorIndex != sent.ValidatorIndex,
		!bytes.Equal(signed.ValidatorAddress, sent.ValidatorAddress),
		!bytes.Equal(signed.Extension, sent.Extension),
		!proto.Equal(&signed.BlockID, &sent.BlockID):
		return fmt.Errorf("%w: sent %v/%v/%v for block %X, got %v/%v/%v for block %X",
			ErrSignedMsgMismatch,
			sent.Height, sent.Round, sent.Type, sent.BlockID.Hash,
			signed.Height, signed.Round, signed.Type, signed.BlockID.Hash)
	}
	return nil
}

// SignProposal requests a remote signer to sign a proposal
func (sc *SignerClient) SignProposal(chainID string, proposal *cmtproto.Proposal) error {
	response, err := sc.endpoint.SendRequest(mustWrapMsg(
		&privvalproto.SignProposalRequest{Proposal: proposal, ChainId: chainID},
	))
	if err != nil {
		return err
	}

	resp := response.GetSignedProposalResponse()
	if resp == nil {
		return cmterrors.ErrRequiredField{Field: fieldResponse}
	}
	if resp.Error != nil {
		return &RemoteSignerError{Code: int(resp.Error.Code), Description: resp.Error.Description}
	}
	if err := checkSignedProposal(proposal, &resp.Proposal); err != nil {
		return err
	}

	*proposal = resp.Proposal

	return nil
}

// checkSignedProposal rejects a signed proposal that is not the proposal we
// asked to have signed. As in checkSignedVote, only the signature and the
// timestamp may come back changed.
func checkSignedProposal(sent, signed *cmtproto.Proposal) error {
	switch {
	case signed.Type != sent.Type,
		signed.Height != sent.Height,
		signed.Round != sent.Round,
		signed.PolRound != sent.PolRound,
		!proto.Equal(&signed.BlockID, &sent.BlockID):
		return fmt.Errorf("%w: sent %v/%v/%v for block %X, got %v/%v/%v for block %X",
			ErrSignedMsgMismatch,
			sent.Height, sent.Round, sent.PolRound, sent.BlockID.Hash,
			signed.Height, signed.Round, signed.PolRound, signed.BlockID.Hash)
	}
	return nil
}
