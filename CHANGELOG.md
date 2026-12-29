# CHANGELOG

## UNRELEASED

### DEPENDENCIES

- `[go]` Bump minimum Go version to 1.26.10 ([\#6114](https://github.com/cometbft/cometbft/pull/6114))
- `[go]` Bump `github.com/libp2p/go-libp2p` to v0.52.0, `golang.org/x/crypto` to v0.61.0, `golang.org/x/net` to v0.65.0,
  `google.golang.org/grpc` to v1.85.1 and `github.com/pion/dtls/v3` to v3.1.16 ([\#6212](https://github.com/cometbft/cometbft/pull/6212))
- `[go]` Bump `github.com/klauspost/compress` to v1.20.2 ([\#6218](https://github.com/cometbft/cometbft/pull/6218))

### BUG FIXES

- `[abci/example/kvstore]` skip the punishment of an equivocating validator that is no longer in the validator
  set instead of panicking ([\#6118](https://github.com/cometbft/cometbft/issues/6118))
- `[abci/server]` close the responses channel when a socket connection ends so its `handleResponses` goroutine exits instead of leaking
  ([\#6111](https://github.com/cometbft/cometbft/pull/6111))
- `[abci/types]` support `ml_dsa_65` and `secp256k1eth` keys in `UpdateValidator` instead of panicking with "key type not supported"
  ([\#6207](https://github.com/cometbft/cometbft/pull/6207))
- `[cmd]` reject negative `--v` and `--n` counts in `cometbft testnet` with an error instead of panicking
  ([\#6139](https://github.com/cometbft/cometbft/pull/6139))
- `[crypto/encoding]` encode bls12381 keys that a decoder returned, which are pointers, instead of rejecting them as unsupported
- `[evidence]` mark the evidence of the last block as committed when a node starts. A node that went down
  after it saved a block, but before it applied the block, kept the evidence of that block as pending. It
  then proposed the evidence again, in a block that other nodes reject
  ([\#6118](https://github.com/cometbft/cometbft/issues/6118))
- `[libs/autofile]` unregister the SIGHUP handler in `AutoFile.Close` so a later SIGHUP no longer panics the process with "send on closed channel"
  ([\#6067](https://github.com/cometbft/cometbft/pull/6067))
- `[p2p]` fix a node evicting a connected peer from its peer set, and then redialing it without
  pause, after two connections to that peer raced to be added; `PeerSet.Remove` now removes only
  the peer it is given
  ([\#6101](https://github.com/cometbft/cometbft/issues/6101))
- `[p2p]` make `MultiplexTransport.Close` idempotent so a second call no longer panics with "close of closed channel"
  ([\#6203](https://github.com/cometbft/cometbft/pull/6203))
- `[rpc]` reject out-of-range `/genesis_chunked` indices that wrap to a negative int instead of panicking
  ([\#6070](https://github.com/cometbft/cometbft/pull/6070))
- `[lp2p]` size the system-wide connection limit in custom limits mode from `max_peers` instead of `max_peer_streams`
  ([\#6074](https://github.com/cometbft/cometbft/pull/6074))
- `[lp2p]` fix flaky MsgBytesFilter test by avoiding broadcast race
  ([\#6053](https://github.com/cometbft/cometbft/pull/6053))
- `[rpc]` release WebSocket response contexts after each subscription event,
  preventing cancellation functions from accumulating for long-lived clients
  ([\#6083](https://github.com/cometbft/cometbft/pull/6083))
- `[spec]` fix the inductive invariant `spec/light-client/accountability`
- `[state]` reject `/tx_search` and `/block_search` queries outright when
  they compare `tx.height`/`block.height` against a non-numeric argument,
  instead of silently dropping the condition and widening the results to
  rows the query explicitly excludes
  ([\#PENDING](https://github.com/cometbft/cometbft/pull/PENDING))
- `[state]` keep the tightest bound when a `/tx_search` or `/block_search` query
  has several range conditions on the same key (e.g. `a.b > 10 AND a.b > 3`),
  instead of letting the last condition replace the earlier ones and widen the results
  ([\#6177](https://github.com/cometbft/cometbft/pull/6177))
- `[state]` `LoadValidators` now rebuilds validator sets that are not stored by
  replaying one proposer-priority increment per height, as consensus does,
  instead of a single bulk increment that rescaled priorities only once. This
  can change the proposer priorities returned for such heights, which now match
  the ones the chain used
  ([\#6226](https://github.com/cometbft/cometbft/pull/6226))
- `[types/time]` require cumulative power strictly greater than half of the
  included power in `WeightedMedian`, so a validator with less than 1/3 of the
  power cannot set the median time of a minimum-quorum commit and halt the chain
  ([GHSA-xhmq-g59g-c4cv](https://github.com/cometbft/cometbft/security/advisories/GHSA-xhmq-g59g-c4cv)) (state-breaking)
- `[p2p]` fix `TestSwitchStopPeerForError` panicking on repeated runs
  with a duplicate Prometheus collector registration
  ([\#6132](https://github.com/cometbft/cometbft/pull/6132))
- `[state]` accept a block time that matches either the new median or the
  pre-fix median when validating, while proposers keep using the new median. This
  lets patched nodes replay the block an upgrade stopped at, sync blocks built
  before the upgrade, and follow unpatched proposers during a rolling upgrade
  ([GHSA-xhmq-g59g-c4cv](https://github.com/cometbft/cometbft/security/advisories/GHSA-xhmq-g59g-c4cv))
- `[version]` read `TMCoreSemVer` from the Go build info instead of a constant that is not bumped at release, and remove the release workflow checks that compared tags against it

### IMPROVEMENTS

- `[state]` use fast validator loading for `BlockExecutor` commit-info paths,
  avoiding unnecessary proposer-priority reconstruction on cache misses
  ([\#6039](https://github.com/cometbft/cometbft/pull/6039))
- `[rpc]` use fast validator loading in `/status`, which only reads this node's
  voting power, so it no longer replays proposer priorities from the last
  stored validator set on every call
  ([\#6226](https://github.com/cometbft/cometbft/pull/6226))

### FEATURES

### STATE-BREAKING

- `[evidence]` fix block hash calculation ([\#6138](https://github.com/cometbft/cometbft/pull/6138))

### API-BREAKING

## v0.40.0

*July 27, 2026*

### DEPENDENCIES

### BUG FIXES

- `[blocksync]` tolerate late BlockResponse from honest peers after switching to consensus
  ([\#5959](https://github.com/cometbft/cometbft/pull/5959))
- `[mempool]` include proto framing overhead in AppReactor batch size to prevent peer teardown
  ([\#5956](https://github.com/cometbft/cometbft/pull/5956))
- `[blocksync]` document `adaptive_sync` equivocation risk for validator nodes
  ([\#5953](https://github.com/cometbft/cometbft/pull/5953))
- `[abci]` fix socket transport missing `InsertTx` and `ReapTxs` cases in
  `handleRequest` and `resMatchesReq`, causing `ErrUnexpectedResponse` and
  node self-kill when `mempool.type = "app"` with the default socket transport
  ([\#5958](https://github.com/cometbft/cometbft/pull/5958))
- `[flowrate]` fix flaky `TestWriter` by comparing `Idle` with a duration
  tolerance instead of exact equality
  ([\#5929](https://github.com/cometbft/cometbft/pull/5929))
- `[rpc]` escape the request `Host` in the endpoints listing page so it cannot
  break out of the generated HTML
  ([\#5921](https://github.com/cometbft/cometbft/pull/5921))
- `[consensus]` Fix `double_sign_check_height = 1` performing no double-sign
  checks due to off-by-one error in loop condition (`i < N` should be
  `i <= N`). The value `1` now correctly checks the previous block as intended.
  ([\#5668](https://github.com/cometbft/cometbft/pull/5668))
- `[rpc/jsonrpc]` reject non-finite, fractional, and out-of-int64-range
  numeric IDs in request decoding instead of silently saturating to
  `math.MinInt`, which previously made distinct large IDs collide.
  ([\#5861](https://github.com/cometbft/cometbft/pull/5861))
- `[consensus]` a proposer now self-verifies its own vote extension before
  broadcasting its precommit, so an application whose `ExtendVote` and
  `VerifyVoteExtension` handlers are inconsistent halts the node with a clear
  `CONSENSUS FAILURE` instead of stalling the whole network
  ([\#5204](https://github.com/cometbft/cometbft/issues/5204))
- `[blocksync]` fix deadlock in `AddBlock` caused by holding `pool.mtx` during
  `sendError`
  ([\#5931](https://github.com/cometbft/cometbft/pull/5931))
- `[blocksync]` hold `pool.mtx` and recompute `maxPeerHeight` in `Enable()`
  ([\#5888](https://github.com/cometbft/cometbft/pull/5888))
- `[inspect]` fix flaky `TestInspectRun` and consolidate start/stop handshake
  ([\#5891](https://github.com/cometbft/cometbft/pull/5891))
- `[p2p]` fix flaky switch tests by replacing fixed sleeps with deterministic peer-wait polling
  ([\#5918](https://github.com/cometbft/cometbft/pull/5918))
- `[p2p]` fix race and goroutine leak in `TestTransportMultiplexAcceptNonBlocking` test
  ([\#5878](https://github.com/cometbft/cometbft/pull/5878))
- `[evidence]` fix flaky `TestReactorsGossipNoCommittedEvidence` test
  ([\#5870](https://github.com/cometbft/cometbft/pull/5870))
- `[blocksync]` fix flaky `TestBlockPoolBasic` deadlock under `-race`
  ([\#5867](https://github.com/cometbft/cometbft/pull/5867))
- `[blocksync]` fix removeTimedoutPeers deadlock found via Byzantine prevote gossip race
  ([\#5839](https://github.com/cometbft/cometbft/pull/5839))
- `[mempool]` fix setRecheckFull/setDone race causing spurious ErrRecheckFull.
  ([\#5837](https://github.com/cometbft/cometbft/pull/5837))
- `[abci]` fix deadlock when response callback re-enters the client.
  ([\#5850](https://github.com/cometbft/cometbft/pull/5850))
- `[node]` use kernel-assigned ephemeral ports and fix `OnStart` cleanup
  ([\#5868](https://github.com/cometbft/cometbft/pull/5868))
- `[node]` close partial listeners on startRPC failure
  ([\#5869](https://github.com/cometbft/cometbft/pull/5869))
- `[lp2p]` remove `MaxStreamSize` clamp in `StreamReadSized`
  ([\#5954](https://github.com/cometbft/cometbft/pull/5954))
- `[lp2p]` fallback to conn remote addr when resolving inbound peer
  ([\#5879](https://github.com/cometbft/cometbft/pull/5879))
- `[consensus]` release cs.mtx before sending to statsMsgQueue
  ([\#5813](https://github.com/cometbft/cometbft/pull/5813))
- `[mempool]` truncate proto field number to int32 in filter's ReadTag
  ([\#5948](https://github.com/cometbft/cometbft/pull/5948))
- `[privval]` preempt sleep retries in privval signer client
  ([\#5934](https://github.com/cometbft/cometbft/pull/5934))

### IMPROVEMENTS

- `[blocksync]` replace `numPending int32` with `atomic.Int32` and document `BlockPool` field ownership
  ([\#5889](https://github.com/cometbft/cometbft/pull/5889))
- `[execution]` cache validator set within a block cycle.
  ([\#5834](https://github.com/cometbft/cometbft/pull/5834))
- `[state]` skip the proposer-priority advance when loading validators for the
  block-replay commit-info path (`LoadValidatorsFast`); up to ~900x faster at
  the largest checkpoint offsets.
  ([\#5204](https://github.com/cometbft/cometbft/issues/5204))
- `[consensus]` reuse encode/decode buffers in WALEncoder and WALDecoder.
  ([\#5865](https://github.com/cometbft/cometbft/pull/5865))
- `[blocksync]` validate blocksync response sender and signature count
  ([\#5860](https://github.com/cometbft/cometbft/pull/5860))
- `[autofile]` skip fsync in `FlushAndSync` when no new data was written
  ([\#5866](https://github.com/cometbft/cometbft/pull/5866))
- `[mempool]` Implement `MsgBytesFilter` in Reactor to prevent heap amplification attack
  ([\#5946](https://github.com/cometbft/cometbft/pull/5946))
- `[privval]` Dynamically calculate privval maxRemoteSignerMsgSize.
  ([\#5985](https://github.com/cometbft/cometbft/pull/5985))
- `[types]` Update default max block bytes param to account for increased signature size of mldsa65.
  ([\#5987](https://github.com/cometbft/cometbft/pull/5987))
- `[config]` Update the default max_tx_bytes to account for increased signature size of mlsdsa65.
  ([\#5989](https://github.com/cometbft/cometbft/pull/5989))
- `[crypto]` Add UnmarshalJSON to secp256k1eth key type.
  ([\#5990](https://github.com/cometbft/cometbft/pull/5990))

### FEATURES

- `[config]` Add EventBusBufferCapacity setting.
  ([\#5849](https://github.com/cometbft/cometbft/pull/5849))
- `[abci/server]` Accept pre-bound listener in socket and gRPC servers.
  ([\#5904](https://github.com/cometbft/cometbft/pull/5904))
- `[crypto]` Add ml-dsa-65 keytype.
  ([\#5875](https://github.com/cometbft/cometbft/pull/5875))
- `[crypto]` Add `secp256k1eth` keytype: go-ethereum-compatible secp256k1 signing
  (legacy Keccak-256, 65-byte `[R||S||V]` signatures, 20-byte Ethereum addresses).
  ([\#5907](https://github.com/cometbft/cometbft/pull/5907))

### STATE-BREAKING

- `[crypto]` `secp256k1eth` verification now requires exact 65-byte recoverable
  `[R||S||V]` signatures with canonical `V` in `{0,1}`.
- `[state]` `MedianTime` skips `Nil` and `Absent` precommits, aligning with `VerifyCommit`'s commit tally.
  ([\#5901](https://github.com/cometbft/cometbft/pull/5901))

### API-BREAKING

- `[crypto]` Add ml-dsa-65 keytype.
  ([\#5875](https://github.com/cometbft/cometbft/pull/5875))

## v0.39.3

*May 5, 2026*

### DEPENDENCIES

- Bump pq version to 1.12.0
  ([\#5713](https://github.com/cometbft/cometbft/pull/5713))

### FEATURES

- `[mempool]` Allow CheckTx retries for BroadcastTxSync
  ([\#5802](https://github.com/cometbft/cometbft/pull/5802))

## v0.39.2

*May 4, 2026*

### DEPENDENCIES

- `[build]` Bump `github.com/Masterminds/semver/v3` from `3.4.0` to `3.5.0`
  ([\#5823](https://github.com/cometbft/cometbft/pull/5823))

### BUG FIXES

- `[mempool]` App mempool waits before broadcasting.
  ([\#5800](https://github.com/cometbft/cometbft/pull/5800))
- `[blocksync]` Prevent maxPeerHeight poisoning
  ([\#5803](https://github.com/cometbft/cometbft/pull/5803))
- `[p2p]` Add lp2p reactor panic recovery
  ([\#5816](https://github.com/cometbft/cometbft/pull/5816))
- `[light]` Stop witness comparison after divergence checks
  ([\#5820](https://github.com/cometbft/cometbft/pull/5820))
- `[abci]` fix(abci): prevent panic on unlock in socket server panic recovery
  ([\#5593](https://github.com/cometbft/cometbft/pull/5593))

### IMPROVEMENTS

- `[abci,mempool]` Add Krakatoa app-mempool flow, including ABCI app-connection methods and app mempool/reactor wiring.
  ([`f4a9ba936`](https://github.com/cometbft/cometbft/commit/f4a9ba936), [\#5791](https://github.com/cometbft/cometbft/pull/5791))
- `[e2e]` Introduce app-mempool e2e network fixtures for simple, perturbed, and libp2p scenarios.
  ([`f4a9ba936`](https://github.com/cometbft/cometbft/commit/f4a9ba936))
- `[execution,state]` Add height validation in state execution and consensus paths
  ([\#5804](https://github.com/cometbft/cometbft/pull/5804))
- `[consensus]` perf(consensus): skip fsync for unsigned internal messages (block parts)
  ([\#5695](https://github.com/cometbft/cometbft/pull/5695))

## v0.39.1

*April 14, 2026*

### BUG FIXES

- `[autopool]` Fix autopool worker message handling recovery
  ([\#5775](https://github.com/cometbft/cometbft/pull/5775))
- `[types]` Fix nil vote handling
  ([\#5777](https://github.com/cometbft/cometbft/pull/5777))

### IMPROVEMENTS

- `[node]` do not log experimental warning for libp2p if starting node at height 0
  ([\#5776](https://github.com/cometbft/cometbft/pull/5776))

## v0.39.0

*April 10, 2026*

### BUG FIXES

- `[evidence]` Add validation for Light Client Attack evidence ByzantineValidators
  ([\#5638](https://github.com/cometbft/cometbft/pull/5638))
- `[types]` Fix buffer offset bug in `ProposerPriorityHash` that caused hash collisions when validator priorities differed
  ([\#5613](https://github.com/cometbft/cometbft/pull/5613))
- `[p2p]` fix(privval): Ephemeral Port Exhaustion
  ([\#5433](https://github.com/cometbft/cometbft/pull/5433))
- `[blocksync]` fix(blocksync): `ExtendedCommit` verification via next blocks `LastCommit`
  ([\#5629](https://github.com/cometbft/cometbft/pull/5629))
- [p2p] fix(lp2p): enforce stream max size ([\#5647](https://github.com/cometbft/cometbft/pull/5647))
- `[metrics]` fix(metrics)!: peer_send_queue_size
  ([\#5648](https://github.com/cometbft/cometbft/pull/5648))
- `[statesync]` fix adaptive_sync and streamline stateSync logic
  ([\#5663](https://github.com/cometbft/cometbft/pull/5663))
- `[blocksync]` Modify blocksync to use full commit verification instead of light
  ([\#5663](https://github.com/cometbft/cometbft/pull/5663))
- `[adaptivesync]` Simplify loop, reuse blockExec.ValidateBlock
  ([\#5717](https://github.com/cometbft/cometbft/pull/5717))

### IMPROVEMENTS

- `[consensus]` perf(consensus): skip fsync for unsigned internal messages (block parts) ([\#5695](https://github.com/cometbft/cometbft/pull/5695))
- `[ci]`: add lp2p testnet ([\#5643](https://github.com/cometbft/cometbft/pull/5643))
- `[mempool]` feat!(p2p): introduce follower-mode. Improve lib-p2p integraap access
- `[types]` Add validation for `AuthorityParams.Authority` field in consensus params, enforcing a maximum length of 256 characters ([#5511](https://github.com/cometbft/cometbft/pull/5511))
- `[mempool]` perf(mempool/cache): Optimize LRUTxCache.Remove to reduce lock contention and map access
   ([\#5244](https://github.com/cometbft/cometbft/pull/5244))
- `[e2e]` add support for testing different keytypes, including BLS
  ([\#3513](https://github.com/cometbft/cometbft/pull/3513))
- `[crypto]` Reduce BLS signature size to 48 bytes by increasing pubkey size to
  192 bytes ([\#3624](https://github.com/cometbft/cometbft/issues/3624))
- `[p2p]` feat(lp2p): make reactor queue configurable
  ([\#5662](https://github.com/cometbft/cometbft/pull/5662))
- `[cli]` print lib-p2p peer id
  ([\#5667](https://github.com/cometbft/cometbft/pull/5667))
- `[p2p]` Add warning when go-libp2p transport is enabled, conveying that the setting
  should only be activated if it can be enabled simultaneously for all validators
  and peer IDs have been predetermined and exchanged
  ([\#5692](https://github.com/cometbft/cometbft/pull/5692))
- `[p2p]` feat(p2p): add adaptive sync for comet-p2p
  ([\#5705](https://github.com/cometbft/cometbft/pull/5705))
- `[blocksync]` fix redo event loss, stale event cancellation, and optimize retry timer
  ([\#5592](https://github.com/cometbft/cometbft/pull/5592))

### FEATURES

- `[p2p]` feat(lp2p): implemented resource limiter ([\#5671](https://github.com/cometbft/cometbft/pull/5671))
- `[p2p]` feat(consensus): add adaptive sync blocksync-to-consensus ingestion ([\#5633](https://github.com/cometbft/cometbft/pull/5633))
- `[p2p]` feat(lp2p): implement Peer info methods (`NodeInfo`, `RemoteIP`, `RemoteAddr`, `IsOutbound`)
  for `/net_info` RPC compatibility with libp2p transport ([\#5619](https://github.com/cometbft/cometbft/pull/5619))
- `[p2p]` feat(lp2p): stop/reconnect peers that failed ([\#5618](https://github.com/cometbft/cometbft/pull/5618))
- `[p2p]` Add experimental support for lib-p2p networking ([\#5463](https://github.com/cometbft/cometbft/pull/5463))
- `[crypto]` Add support for BLS12-381 keys. Since the implementation needs
  `cgo` and brings in new dependencies, we use the `bls12381` build flag to
  enable it ([\#2765](https://github.com/cometbft/cometbft/pull/2765))
- `[mempool]` Add a metric (a counter) to measure whether a tx was received more than once.
  ([\#634](https://github.com/cometbft/cometbft/pull/634))
- `[p2p]` Rename `IPeerSet#List` to `Copy`, add `Random`, `ForEach` methods.
   Rename `PeerSet#List` to `Copy`, add `Random`, `ForEach` methods.
   ([\#2246](https://github.com/cometbft/cometbft/pull/2246))
- `[mempool]` When the node is performing block sync or state sync, the mempool
  reactor now discards incoming transactions from peers, and does not propagate
  transactions to peers.
  ([\#785](https://github.com/cometbft/cometbft/issues/785))
- Optimized the PSQL indexer
  ([\#2142](https://github.com/cometbft/cometbft/pull/2142)) thanks to external contributor @k0marov !
- `[p2p]` make `PeerSet.Remove` more efficient (Author: @odeke-em)
  ([\#2246](https://github.com/cometbft/cometbft/pull/2246))
- `[light]` Remove duplicated signature checks in `light.VerifyNonAdjacent`
  ([\#2365](https://github.com/cometbft/cometbft/issues/2365))
- `[state/indexer]` Lower the heap allocation of transaction searches
  ([\#2839](https://github.com/cometbft/cometbft/pull/2839))
- `[libs/json]` Lower the memory overhead of JSON encoding by using JSON encoders internally
  ([\#2846](https://github.com/cometbft/cometbft/pull/2846)).
- `[log]` allow strip out all debug-level code from the binary at compile time using build flags
  ([\#2847](https://github.com/cometbft/cometbft/issues/2847))
- `[types]` Small reduction in memory allocation via swapping Key with Equals in VoteSet
  ([\#1112](https://github.com/cometbft/cometbft/issues/1112))
- `[event-bus]` Remove the debug logs in PublishEventTx, which were noticed production slowdowns.
  ([\#2911](https://github.com/cometbft/cometbft/pull/2911))
- `[state/execution]` Cache the block hash computation inside of the Block Type, so we only compute it once.
  ([\#2924](https://github.com/cometbft/cometbft/pull/2924))
- `[consensus/state]` Remove a redundant `VerifyBlock` call in `FinalizeCommit`
  ([\#2928](https://github.com/cometbft/cometbft/pull/2928))
- `[p2p/channel]` Speedup `ProtoIO` writer creation time, and thereby speedup channel writing by 5%.
  ([\#2949](https://github.com/cometbft/cometbft/pull/2949))
- `[p2p/conn]` Minor speedup (3%) to connection.WritePacketMsgTo, by removing MinInt calls.
  ([\#2952](https://github.com/cometbft/cometbft/pull/2952))
- `[blockstore]` Remove a redundant `Header.ValidateBasic` call in `LoadBlockMeta`, 75% reducing this time.
  ([\#2964](https://github.com/cometbft/cometbft/pull/2964))
- `[p2p]` Lower `flush_throttle_timeout` to 10ms
  ([\#2988](https://github.com/cometbft/cometbft/issues/2988))
- `[types]` Significantly speedup types.MakePartSet and types.AddPart, which are used in creating a block proposal
  ([\#3117](https://github.com/cometbft/cometbft/issues/3117))
- `[types] Make a new method`GetByAddressMut` for `ValSet`, which does not copy the returned validator.
  ([\#3119](https://github.com/cometbft/cometbft/issues/3119))
- `[consensus]` Make Vote messages only take one peerstate mutex
  ([\#3156](https://github.com/cometbft/cometbft/issues/3156))
- `[consensus]` Make the consensus reactor no longer have packets on receive take the consensus lock. Consensus will now update the reactor's view after every relevant change through the existing synchronous event bus subscription.
  ([\#3211](https://github.com/cometbft/cometbft/pull/3211))
- `[p2p/conn]` Speedup secret connection large writes, by buffering the write to the underlying connection.
  ([\#3346](https://github.com/cometbft/cometbft/pull/3346))
- `[consensus]` Make broadcasting `HasVote` and `HasProposalBlockPart` control messages use `TrySend` instead of `Send`. This saves notable amounts of performance, while at the same time those messages are for preventing redundancy, not critical, and may be dropped without risks for the protocol.
  ([\#3151](https://github.com/cometbft/cometbft/issues/3151))
- `[p2p/conn]` Removes several heap allocations per packet send, stemming from how we double-wrap packets prior to proto marshalling them in the connection layer. This change reduces the memory overhead and speeds up the code.
  ([\#3423](https://github.com/cometbft/cometbft/issues/3423))
- `[p2p/conn]` Speedup secret connection large packet reads, by buffering the read to the underlying connection.
  ([\#3419](https://github.com/cometbft/cometbft/pull/3419))
- `[mempool]` In the broadcast routine, get the pointer to the peer's state once, before starting to iterate through the list of transactions.
  ([\#3430](https://github.com/cometbft/cometbft/pull/3430))
- `[consensus]` Make mempool updates asynchronous from consensus Commit's,
  reducing latency for reaching consensus timeouts.
  ([#3008](https://github.com/cometbft/cometbft/pull/3008))
- [consensus] Add peer height metric publication to the consensus reactor's peer state.
  ([#5517](https://github.com/cometbft/cometbft/pull/5517))

### BUG-FIXES

- `[evidence]` Use structured logging for consensus buffer flush error
  ([\#5465](https://github.com/cometbft/cometbft/pull/5465))
- `[mempool]` Fix mutex in `CListMempool.Flush` method, by changing it from read-lock to write-lock
  ([\#2443](https://github.com/cometbft/cometbft/issues/2443)).
- `[crypto/bls12381]` Fix JSON marshal of private key
  ([\#4772](https://github.com/cometbft/cometbft/pull/4772))
- `[crypto/bls12381]` Modify `Sign`, `Verify` to use `dstMinPk`
  ([\#4783](https://github.com/cometbft/cometbft/issues/4783))
- `[cli]` Prevent inadvertent rollover of IPs in `cometbft testnet` config generator
  ([\#5541](https://github.com/cometbft/cometbft/pull/5541))
- `[abci]` fix(abci): prevent panic on unlock in socket server panic recovery
  ([\#5593](https://github.com/cometbft/cometbft/pull/5593))

### API-BREAKING

- `[p2p]` Rename `IPeerSet#List` to `Copy`, add `Random`, `ForEach` methods.
   Rename `PeerSet#List` to `Copy`, add `Random`, `ForEach` methods.
   ([\#2246](https://github.com/cometbft/cometbft/pull/2246))
- `[crypto]` Remove Sr25519 curve
  ([\#3646](https://github.com/cometbft/cometbft/pull/3646))
- `[rpc]` The endpoints `broadcast_tx_*` now return an error when the node is
  performing block sync or state sync.
  ([\#785](https://github.com/cometbft/cometbft/issues/785))

## v0.38.21

*January 23, 2026*

### IMPROVEMENTS

- `[statesync]` Add configurable `max-snapshot-chunks` parameter to validate max amount of chunks in a `SnapshotResponse`.
  ([\#5549](https://github.com/cometbft/cometbft/pull/5549))

## v0.38.20

*December 12, 2025*

## v0.38.19

*October 14, 2025*

This release fixes two security issues, including ([ASA-2025-003](https://github.com/cometbft/cometbft/security/advisories/GHSA-hrhf-2vcr-ghch)).
Users are encouraged to upgrade as soon as possible.

Additionally included is a bug fix to properly prune extended commits (with
vote extensions).

### BUG-FIXES

- `[consensus]` Reject oversized proposals
  ([\#5324](https://github.com/cometbft/cometbft/pull/5324))
- `[store]` Prune extended commits properly
  ([5275](https://github.com/cometbft/cometbft/issues/5275))
- `[bits]` Validate BitArray mismatched Bits and Elems length
  ([ASA-2025-003](https://github.com/cometbft/cometbft/security/advisories/GHSA-hrhf-2vcr-ghch))

## v0.38.18

*July 3, 2025*

Adds precommit metrics and reindex CLI command.

### IMPROVEMENTS

- Adds metrics that emit precommit data; precommit quorum delay from proposal, and precommit vote count and stake weight within timeout commit period.
  ([\#5251](https://github.com/cometbft/cometbft/issues/5251))

## v0.38.17

*February 3, 2025*

This release fixes two security issues (ASA-2025-001, ASA-2025-002). Users are
encouraged to upgrade as soon as possible.

### BUG FIXES

- `[blocksync]` Ban peer if it reports height lower than what was previously reported
  ([ASA-2025-001](https://github.com/cometbft/cometbft/security/advisories/GHSA-22qq-3xwm-r5x4))
- `[types]` Check that `Part.Index` equals `Part.Proof.Index`
  ([ASA-2025-001](https://github.com/cometbft/cometbft/security/advisories/GHSA-r3r4-g7hq-pq4f))

### DEPENDENCIES

- `[go/runtime]` Bump minimum Go version to 1.22.11
  ([\#4891](https://github.com/cometbft/cometbft/pull/4891))

## v0.38.16

*December 20 2024*

This release:

- fixes a bug that caused a node produce errors caused by the sending of next PEX requests too soon.
As a consequence of this incorrect behavior a node would be marked as BAD.
- Adds a proper description of `ExtendedVoteInfo` and `VoteInfo` in the spec.

### BUG FIXES

- `[mocks]` Mockery `v2.49.0` broke the mocks. We had to add a `.mockery.yaml` to
properly handle this change.
  ([\#4521](https://github.com/cometbft/cometbft/pull/4521))

## v0.38.15

*November 6, 2024*

This release supersedes [`v0.38.14`](#v03814), which mistakenly updated the Go version to
`1.23`, introducing an unintended breaking change. It sets the Go version back
to `1.22.7` by reverting [\#4297](https://github.com/cometbft/cometbft/pull/4297).

The release includes the bug fixes, performance improvements, and importantly,
the fix for the security vulnerability in the vote extensions (VE) validation
logic that were part of `v0.38.14`. For more details, please refer to [ASA-2024-011](https://github.com/cometbft/cometbft/security/advisories/GHSA-p7mv-53f2-4cwj).

## v0.38.14

*November 6, 2024*

This release fixes a security vulnerability in the vote extensions (VE)
validation logic. For more details, please refer to
[ASA-2024-011](https://github.com/cometbft/cometbft/security/advisories/GHSA-p7mv-53f2-4cwj).

We recommend upgrading ASAP if you’re using vote extensions (VE).

### BUG FIXES

- `[consensus]` Do not panic if the validator index of a `Vote` message is out
  of bounds, when vote extensions are enabled
  ([\#ABC-0021](https://github.com/cometbft/cometbft/security/advisories/GHSA-p7mv-53f2-4cwj))

### DEPENDENCIES

- Bump cometbft-db version to v0.15.0
  ([\#4297](https://github.com/cometbft/cometbft/pull/4297))
- `[go/runtime]` Bump Go version to 1.23
  ([\#4297](https://github.com/cometbft/cometbft/pull/4297))

### IMPROVEMENTS

- `[p2p]` fix exponential backoff logic to increase reconnect retries close to 24 hours
 ([\#3519](https://github.com/cometbft/cometbft/issues/3519))

## v0.38.13

*October 24, 2024*

This patch release addresses the issue where tx_search was not returning all results, which only arises when upgrading
to CometBFT-DB version 0.13 or later. It includes a fix in the state indexer to resolve this problem. We recommend
upgrading to this patch release if you are affected by this issue.

### BUG FIXES

- `[metrics]` Call unused `rejected_txs` metric in mempool
  ([\#4019](https://github.com/cometbft/cometbft/pull/4019))
- `[state/indexer]` Fix the tx_search results not returning all results by changing the logic in the indexer to copy the key and values instead of reusing an iterator. This issue only arises when upgrading to cometbft-db v0.13 or later.
  ([\#4295](https://github.com/cometbft/cometbft/issues/4295)). Special thanks to @faddat for reporting the issue.

### DEPENDENCIES

- `[go/runtime]` Bump Go version to 1.22
  ([\#4073](https://github.com/cometbft/cometbft/pull/4073))
- Bump cometbft-db version to v0.14.1
  ([\#4321](https://github.com/cometbft/cometbft/pull/4321))

### FEATURES

- `[crypto]` use decred secp256k1 directly ([#4294](https://github.com/cometbft/cometbft/pull/4294))

### IMPROVEMENTS

- `[metrics]` Add `evicted_txs` metric to mempool
  ([\#4019](https://github.com/cometbft/cometbft/pull/4019))
- `[log]` Change "mempool is full" log to debug level
  ([\#4123](https://github.com/cometbft/cometbft/pull/4123)) Special thanks to @yihuang.

## v0.38.12

*September 3, 2024*

This release includes a security fix for the light client and is recommended
for all users.

### BUG FIXES

- `[light]` Cross-check proposer priorities in retrieved validator sets
  ([\#ASA-2024-009](https://github.com/cometbft/cometbft/security/advisories/GHSA-g5xx-c4hv-9ccc))
- `[privval]` Ignore duplicate privval listen when already connected ([\#3828](https://github.com/cometbft/cometbft/issues/3828)

### DEPENDENCIES

- `[crypto/secp256k1]` Adjust to breaking interface changes in
  `btcec/v2` latest release, while avoiding breaking changes to
  local CometBFT functions
  ([\#3728](https://github.com/cometbft/cometbft/pull/3728))
- pinned mockery's version to v2.49.2 to prevent potential
  changes in mocks after each new release of mockery
  ([\#4605](https://github.com/cometbft/cometbft/pull/4605))

### IMPROVEMENTS

- `[types]` Check that proposer is one of the validators in `ValidateBasic`
  ([\#ASA-2024-009](https://github.com/cometbft/cometbft/security/advisories/GHSA-g5xx-c4hv-9ccc))
- `[e2e]` Add `log_level` option to manifest file
  ([#3819](https://github.com/cometbft/cometbft/pull/3819)).
- `[e2e]` Add `log_format` option to manifest file
  ([#3836](https://github.com/cometbft/cometbft/issues/3836)).

## v0.38.11

*August 12, 2024*

This release fixes a panic in consensus where CometBFT would previously panic
if there's no extension signature in non-nil Precommit EVEN IF vote extensions
themselves are disabled.

It also includes a few other bug fixes and performance improvements.

### BUG FIXES

- `[types]` Only check IFF vote is a non-nil Precommit if extensionsEnabled
  types ([\#3565](https://github.com/cometbft/cometbft/issues/3565))

### IMPROVEMENTS

- `[indexer]` Fixed ineffective select break statements; they now
  point to their enclosing for loop label to exit
  ([\#3544](https://github.com/cometbft/cometbft/issues/3544))

## v0.38.10

*July 16, 2024*

This release fixes a bug in `v0.38.x` that prevented ABCI responses from being
correctly read when upgrading from `v0.37.x` or below. It also includes a few other
bug fixes and performance improvements.

### BUG FIXES

- `[p2p]` Node respects configured `max_num_outbound_peers` limit when dialing
  peers provided by a seed node
  ([\#486](https://github.com/cometbft/cometbft/issues/486))
- `[rpc]` Fix an issue where a legacy ABCI response, created on `v0.37` or before, is not returned properly in `v0.38` and up
  on the `/block_results` RPC endpoint.
  ([\#3002](https://github.com/cometbft/cometbft/issues/3002))
- `[blocksync]` Do not stay in blocksync if the node's validator voting power
  is high enough to block the chain while it is not online
  ([\#3406](https://github.com/cometbft/cometbft/pull/3406))

### IMPROVEMENTS

- `[p2p/conn]` Update send monitor, used for sending rate limiting, once per batch of packets sent
  ([\#3382](https://github.com/cometbft/cometbft/pull/3382))
- `[libs/pubsub]` Allow dash (`-`) in event tags
  ([\#3401](https://github.com/cometbft/cometbft/issues/3401))
- `[p2p/conn]` Remove the usage of a synchronous pool of buffers in secret connection, storing instead the buffer in the connection struct. This reduces the synchronization primitive usage, speeding up the code.
  ([\#3403](https://github.com/cometbft/cometbft/issues/3403))

## v0.38.9

*July 1, 2024*

This release reverts the API-breaking change to the Mempool interface introduced in the last patch
release (v0.38.8) while still keeping the performance improvement added to the mempool. It also
includes a minor fix to the RPC endpoints /tx and /tx_search.

### BREAKING CHANGES

- `[mempool]` Revert adding the method `PreUpdate()` to the `Mempool` interface, recently introduced
  in the previous patch release (v0.38.8). Its logic is now moved into the `Lock` method. With this change,
  the `Mempool` interface is the same as in v0.38.7.
  ([\#3361](https://github.com/cometbft/cometbft/pull/3361))

### BUG FIXES

- `[rpc]` Fix nil pointer error in `/tx` and `/tx_search` when block is
  absent ([\#3352](https://github.com/cometbft/cometbft/issues/3352))

## v0.38.8

*June 27, 2024*

This release contains a few bug fixes and performance improvements.

### BREAKING CHANGES

- `[mempool]` Add to the `Mempool` interface a new method `PreUpdate()`. This method should be
  called before acquiring the mempool lock, to signal that a new update is coming. Also add to
  `ErrMempoolIsFull` a new field `RecheckFull`.
  ([\#3314](https://github.com/cometbft/cometbft/pull/3314))

### BUG FIXES

- `[blockstore]` Added peer banning in blockstore
  ([\#ABC-0013](https://github.com/cometbft/cometbft/security/advisories/GHSA-hg58-rf2h-6rr7))
- `[blockstore]` Send correct error message when vote extensions do not align with received packet
  ([\#ABC-0014](https://github.com/cometbft/cometbft/security/advisories/GHSA-hg58-rf2h-6rr7))
- [`mempool`] Fix data race when rechecking with async ABCI client
  ([\#1827](https://github.com/cometbft/cometbft/issues/1827))
- `[consensus]` Fix a race condition in the consensus timeout ticker. Race is caused by two timeouts being scheduled at the same time.
  ([\#3092](https://github.com/cometbft/cometbft/pull/2136))
- `[types]` Do not batch verify a commit if the validator set keys have different
  types. ([\#3195](https://github.com/cometbft/cometbft/issues/3195)

### IMPROVEMENTS

- `[config]` Added `recheck_timeout` mempool parameter to set how much time to wait for recheck
  responses from the app (only applies to non-local ABCI clients).
  ([\#1827](https://github.com/cometbft/cometbft/issues/1827/))
- `[rpc]` Add a configurable maximum batch size for RPC requests.
  ([\#2867](https://github.com/cometbft/cometbft/pull/2867)).
- `[event-bus]` Remove the debug logs in PublishEventTx, which were noticed production slowdowns.
  ([\#2911](https://github.com/cometbft/cometbft/pull/2911))
- `[state/execution]` Cache the block hash computation inside of the Block Type, so we only compute it once.
  ([\#2924](https://github.com/cometbft/cometbft/pull/2924))
- `[consensus/state]` Remove a redundant `VerifyBlock` call in `FinalizeCommit`
  ([\#2928](https://github.com/cometbft/cometbft/pull/2928))
- `[p2p/channel]` Speedup `ProtoIO` writer creation time, and thereby speedup channel writing by 5%.
  ([\#2949](https://github.com/cometbft/cometbft/pull/2949))
- `[p2p/conn]` Minor speedup (3%) to connection.WritePacketMsgTo, by removing MinInt calls.
  ([\#2952](https://github.com/cometbft/cometbft/pull/2952))
- `[internal/bits]` 10x speedup creating initialized bitArrays, which speedsup extendedCommit.BitArray(). This is used in consensus vote gossip.
  ([\#2959](https://github.com/cometbft/cometbft/pull/2841)).
- `[blockstore]` Remove a redundant `Header.ValidateBasic` call in `LoadBlockMeta`, 75% reducing this time.
  ([\#2964](https://github.com/cometbft/cometbft/pull/2964))
- `[p2p/conn]` Speedup connection.WritePacketMsgTo, by reusing internal buffers rather than re-allocating.
  ([\#2986](https://github.com/cometbft/cometbft/pull/2986))
- [`blockstore`] Use LRU caches in blockstore, significiantly improving consensus gossip routine performance
  ([\#3003](https://github.com/cometbft/cometbft/issues/3003)
- [`consensus`] Improve performance of consensus metrics by lowering string operations
  ([\#3017](https://github.com/cometbft/cometbft/issues/3017)
- [`protoio`] Remove one allocation and new object call from `ReadMsg`,
  leading to a 4% p2p message reading performance gain.
  ([\#3018](https://github.com/cometbft/cometbft/issues/3018)
- `[mempool]` Before updating the mempool, consider it as full if rechecking is still in progress.
  This will stop accepting transactions in the mempool if the node can't keep up with re-CheckTx.
  ([\#3314](https://github.com/cometbft/cometbft/pull/3314))

## v0.38.7

*April 26, 2024*

This release contains a few bug fixes and performance improvements.

### BUG FIXES

- [`mempool`] Panic when a CheckTx request to the app returns an error
  ([\#2225](https://github.com/cometbft/cometbft/pull/2225))
- [`bits`] prevent `BitArray.UnmarshalJSON` from crashing on 0 bits
  ([\#2774](https://github.com/cometbft/cometbft/pull/2774))

### FEATURES

- [`node`] Add `BootstrapStateWithGenProvider` to boostrap state using a custom
  genesis doc provider ([\#2793](https://github.com/cometbft/cometbft/pull/2793))

### IMPROVEMENTS

- `[state/indexer]` Lower the heap allocation of transaction searches
  ([\#2839](https://github.com/cometbft/cometbft/pull/2839))
- `[internal/bits]` 10x speedup and remove heap overhead of bitArray.PickRandom (used extensively in consensus gossip)
  ([\#2841](https://github.com/cometbft/cometbft/pull/2841)).
- `[libs/json]` Lower the memory overhead of JSON encoding by using JSON encoders internally
  ([\#2846](https://github.com/cometbft/cometbft/pull/2846)).

## v0.38.6

*March 12, 2024*

This release fixes a security bug in the light client. It also introduces many
improvements to the block sync in collaboration with the
[Osmosis](https://osmosis.zone/) team.

### BUG FIXES

- `[privval]` Retry accepting a connection ([\#2047](https://github.com/cometbft/cometbft/pull/2047))
- `[state]` Fix rollback to a specific height
  ([\#2136](https://github.com/cometbft/cometbft/pull/2136))

### FEATURES

- `[e2e]` Add `block_max_bytes` option to the manifest file.
  ([\#2362](https://github.com/cometbft/cometbft/pull/2362))

### IMPROVEMENTS

- `[blocksync]` Avoid double-calling `types.BlockFromProto` for performance
  reasons ([\#2016](https://github.com/cometbft/cometbft/pull/2016))
- `[e2e]` Add manifest option `load_max_txs` to limit the number of transactions generated by the
  `load` command. ([\#2094](https://github.com/cometbft/cometbft/pull/2094))
- `[jsonrpc]` enable HTTP basic auth in websocket client ([#2434](https://github.com/cometbft/cometbft/pull/2434))
- `[blocksync]` make the max number of downloaded blocks dynamic.
  Previously it was a const 600. Now it's `peersCount * maxPendingRequestsPerPeer (20)`
  [\#2467](https://github.com/cometbft/cometbft/pull/2467)
- `[blocksync]` Request a block from peer B if we are approaching pool's height
  (less than 50 blocks) and the current peer A is slow in sending us the
  block [\#2475](https://github.com/cometbft/cometbft/pull/2475)
- `[blocksync]` Request the block N from peer B immediately after getting
  `NoBlockResponse` from peer A
  [\#2475](https://github.com/cometbft/cometbft/pull/2475)
- `[blocksync]` Sort peers by download rate (the fastest peer is picked first)
  [\#2475](https://github.com/cometbft/cometbft/pull/2475)

## v0.38.5

*January 24, 2024*

This release fixes a problem introduced in `v0.38.3`: if an application
updates the value of ConsensusParam `VoteExtensionsEnableHeight` to the same value
(actually a "noop" update) this is accepted in `v0.38.2` but rejected under some
conditions in `v0.38.3` and `v0.38.4`. Even if rejecting a useless update would make sense
in general, in a point release we should not reject a set of inputs to
a function that was previuosly accepted (unless there is a good reason
for it). The goal of this release is to accept again all "noop" updates, like `v0.38.2` did.

### IMPROVEMENTS

- `[consensus]` Add `chain_size_bytes` metric for measuring the size of the blockchain in bytes
  ([\#2093](https://github.com/cometbft/cometbft/pull/2093))

## v0.38.4

*January 22, 2024*

This release is aimed at those projects that have a dependency on CometBFT,
release line `v0.38.x`, and make use of function `SaveBlockStoreState` in package
`github.com/cometbft/cometbft/store`. This function changed its signature in `v0.38.3`.
This new release reverts the signature change so that upgrading to the latest release
of CometBFT on `v0.38.x` does not require any change in the code depending on CometBFT.

### IMPROVEMENTS

- `[e2e]` Add manifest option `VoteExtensionsUpdateHeight` to test
  vote extension activation via `InitChain` and `FinalizeBlock`.
  Also, extend the manifest generator to produce different values
  of this new option
  ([\#2065](https://github.com/cometbft/cometbft/pull/2065))

## v0.38.3

*January 17, 2024*

This release addresses a high impact security issue reported in advisory
([ASA-2024-001](https://github.com/cometbft/cometbft/security/advisories/GHSA-qr8r-m495-7hc4)).
There are other non-security bugs fixes that have been addressed since
`v0.38.2` was released, as well as some improvements.
Please check the list below for further details.

### BUG FIXES

- `[consensus]` Fix for "Validation of `VoteExtensionsEnableHeight` can cause chain halt"
  ([ASA-2024-001](https://github.com/cometbft/cometbft/security/advisories/GHSA-qr8r-m495-7hc4))
- `[mempool]` Fix data races in `CListMempool` by making atomic the types of `height`, `txsBytes`, and
  `notifiedTxsAvailable`. ([\#642](https://github.com/cometbft/cometbft/pull/642))
- `[mempool]` The calculation method of tx size returned by calling proxyapp should be consistent with that of mempool
  ([\#1687](https://github.com/cometbft/cometbft/pull/1687))
- `[evidence]` When `VerifyCommitLight` & `VerifyCommitLightTrusting` are called as part
  of evidence verification, all signatures present in the evidence must be verified
  ([\#1749](https://github.com/cometbft/cometbft/pull/1749))
- `[crypto]` `SupportsBatchVerifier` returns false
  if public key is nil instead of dereferencing nil.
  ([\#1825](https://github.com/cometbft/cometbft/pull/1825))
- `[blocksync]` wait for `poolRoutine` to stop in `(*Reactor).OnStop`
  ([\#1879](https://github.com/cometbft/cometbft/pull/1879))

### IMPROVEMENTS

- `[types]` Validate `Validator#Address` in `ValidateBasic` ([\#1715](https://github.com/cometbft/cometbft/pull/1715))
- `[abci]` Increase ABCI socket message size limit to 2GB ([\#1730](https://github.com/cometbft/cometbft/pull/1730): @troykessler)
- `[state]` Save the state using a single DB batch ([\#1735](https://github.com/cometbft/cometbft/pull/1735))
- `[store]` Save block using a single DB batch if block is less than 640kB, otherwise each block part is saved individually
  ([\#1755](https://github.com/cometbft/cometbft/pull/1755))
- `[rpc]` Support setting proxy from env to `DefaultHttpClient`.
  ([\#1900](https://github.com/cometbft/cometbft/pull/1900))
- `[rpc]` Use default port for HTTP(S) URLs when there is no explicit port ([\#1903](https://github.com/cometbft/cometbft/pull/1903))
- `[crypto/merkle]` faster calculation of hashes ([#1921](https://github.com/cometbft/cometbft/pull/1921))

## v0.38.2

*November 27, 2023*

This release provides the **nop** mempool for applications that want to build their own mempool.
Using this mempool effectively disables all mempool functionality in CometBFT, including transaction dissemination and the `broadcast_tx_*` endpoints.

Also fixes a small bug in the mempool for an experimental feature.

### BUG FIXES

- `[mempool]` Avoid infinite wait in transaction sending routine when
  using experimental parameters to limiting transaction gossiping to peers
  ([\#1654](https://github.com/cometbft/cometbft/pull/1654))

### FEATURES

- `[mempool]` Add `nop` mempool ([\#1643](https://github.com/cometbft/cometbft/pull/1643))

  If you want to use it, change mempool's `type` to `nop`:

  ```toml
  [mempool]

  # The type of mempool for this node to use.
  #
  # Possible types:
  # - "flood" : concurrent linked list mempool with flooding gossip protocol
  # (default)
  # - "nop"   : nop-mempool (short for no operation; the ABCI app is responsible
  # for storing, disseminating and proposing txs). "create_empty_blocks=false"
  # is not supported.
  type = "nop"
  ```

## v0.38.1

*November 17, 2023*

This release contains, among other things, an opt-in, experimental feature to
help reduce the bandwidth consumption associated with the mempool's transaction
gossip.

### BUG FIXES

- `[state/indexer]` Respect both height params while querying for events
   ([\#1529](https://github.com/cometbft/cometbft/pull/1529))

### FEATURES

- `[metrics]` Add metric for mempool size in bytes `SizeBytes`.
  ([\#1512](https://github.com/cometbft/cometbft/pull/1512))

### IMPROVEMENTS

- `[mempool]` Add experimental feature to limit the number of persistent peers and non-persistent
  peers to which the node gossip transactions.
  ([\#1558](https://github.com/cometbft/cometbft/pull/1558))
  ([\#1584](https://github.com/cometbft/cometbft/pull/1584))
- `[config]` Add mempool parameters `experimental_max_gossip_connections_to_persistent_peers` and
  `experimental_max_gossip_connections_to_non_persistent_peers` for limiting the number of peers to
  which the node gossip transactions.
  ([\#1558](https://github.com/cometbft/cometbft/pull/1558))
  ([\#1584](https://github.com/cometbft/cometbft/pull/1584))

## v0.38.0

*September 12, 2023*

This release includes the second part of ABCI++, called ABCI 2.0.
ABCI 2.0 introduces ABCI methods `ExtendVote` and `VerifyVoteExtension`.
These new methods allow the application to add data (opaque to CometBFT),
called *vote extensions* to precommit votes sent by validators.
These vote extensions are made available to the proposer(s) of the next height.
Additionally, ABCI 2.0 coalesces `BeginBlock`, `DeliverTx`, and `EndBlock`
into one method, `FinalizeBlock`, whose `Request*` and `Response*`
data structures contain the sum of all data previously contained
in the respective `Request*` and `Response*` data structures in
`BeginBlock`, `DeliverTx`, and `EndBlock`.
See the [specification](./spec/abci/) for more details on ABCI 2.0.

### BREAKING CHANGES

- `[mempool]` Remove priority mempool.
  ([\#260](https://github.com/cometbft/cometbft/issues/260))
- `[config]` Remove `Version` field from `MempoolConfig`.
  ([\#260](https://github.com/cometbft/cometbft/issues/260))
- `[protobuf]` Remove fields `sender`, `priority`, and `mempool_error` from
  `ResponseCheckTx`. ([\#260](https://github.com/cometbft/cometbft/issues/260))
- `[crypto/merkle]` Do not allow verification of Merkle Proofs against empty trees (`nil` root). `Proof.ComputeRootHash` now panics when it encounters an error, but `Proof.Verify` does not panic
  ([\#558](https://github.com/cometbft/cometbft/issues/558))
- `[state/kvindexer]` Remove the function type from the event key stored in the database. This should be breaking only
for people who forked CometBFT and interact directly with the indexers kvstore.
  ([\#774](https://github.com/cometbft/cometbft/pull/774))
- `[rpc]` Removed `begin_block_events` and `end_block_events` from `BlockResultsResponse`.
  The events are merged into one field called `finalize_block_events`.
  ([\#9427](https://github.com/tendermint/tendermint/issues/9427))
- `[pubsub]` Added support for big integers and big floats in the pubsub event query system.
  Breaking changes: function `Number` in package `libs/pubsub/query/syntax` changed its return value.
  ([\#797](https://github.com/cometbft/cometbft/pull/797))
- `[kvindexer]` Added support for big integers and big floats in the kvindexer.
  Breaking changes: function `Number` in package `libs/pubsub/query/syntax` changed its return value.
  ([\#797](https://github.com/cometbft/cometbft/pull/797))
- `[mempool]` Application can now set `ConsensusParams.Block.MaxBytes` to -1
  to have visibility on all transactions in the
  mempool at `PrepareProposal` time.
  This means that the total size of transactions sent via `RequestPrepareProposal`
  might exceed `RequestPrepareProposal.max_tx_bytes`.
  If that is the case, the application MUST make sure that the total size of transactions
  returned in `ResponsePrepareProposal.txs` does not exceed `RequestPrepareProposal.max_tx_bytes`,
  otherwise CometBFT will panic.
  ([\#980](https://github.com/cometbft/cometbft/issues/980))
- `[node/state]` Add Go API to bootstrap block store and state store to a height. Make sure block sync starts syncing from bootstrapped height.
  ([\#1057](https://github.com/tendermint/tendermint/pull/#1057)) (@yihuang)
- `[state/store]` Added Go functions to save height at which offline state sync is performed.
  ([\#1057](https://github.com/tendermint/tendermint/pull/#1057)) (@jmalicevic)
- `[p2p]` Remove UPnP functionality
  ([\#1113](https://github.com/cometbft/cometbft/issues/1113))
- `[node]` Removed `ConsensusState()` accessor from `Node`
  struct - all access to consensus state should go via the reactor
  ([\#1120](https://github.com/cometbft/cometbft/pull/1120))
- `[state]` Signature of `ExtendVote` changed in `BlockExecutor`.
  It now includes the block whose precommit will be extended, an the state object.
  ([\#1270](https://github.com/cometbft/cometbft/pull/1270))
- `[state]` Move pruneBlocks from node/state to state/execution.
  ([\#6541](https://github.com/tendermint/tendermint/pull/6541))
- `[abci]` Move `app_hash` parameter from `Commit` to `FinalizeBlock`
  ([\#8664](https://github.com/tendermint/tendermint/pull/8664))
- `[abci]` Introduce `FinalizeBlock` which condenses `BeginBlock`, `DeliverTx`
  and `EndBlock` into a single method call
  ([\#9468](https://github.com/tendermint/tendermint/pull/9468))
- `[p2p]` Remove unused p2p/trust package
  ([\#9625](https://github.com/tendermint/tendermint/pull/9625))
- `[rpc]` Remove global environment and replace with constructor
  ([\#9655](https://github.com/tendermint/tendermint/pull/9655))
- `[node]` Move DBContext and DBProvider from the node package to the config
  package. ([\#9655](https://github.com/tendermint/tendermint/pull/9655))
- `[inspect]` Add a new `inspect` command for introspecting
  the state and block store of a crashed tendermint node.
  ([\#9655](https://github.com/tendermint/tendermint/pull/9655))
- `[metrics]` Move state-syncing and block-syncing metrics to
  their respective packages. Move labels from block_syncing
  -> blocksync_syncing and state_syncing -> statesync_syncing
  ([\#9682](https://github.com/tendermint/tendermint/pull/9682))

### BUG FIXES

- `[kvindexer]` Forward porting the fixes done to the kvindexer in 0.37 in PR \#77
  ([\#423](https://github.com/cometbft/cometbft/pull/423))
- `[consensus]` Unexpected error conditions in `ApplyBlock` are non-recoverable, so ignoring the error and carrying on is a bug. We replaced a `return` that disregarded the error by a `panic`.
  ([\#496](https://github.com/cometbft/cometbft/pull/496))
- `[consensus]` Rename `(*PeerState).ToJSON` to `MarshalJSON` to fix a logging data race
  ([\#524](https://github.com/cometbft/cometbft/pull/524))
- `[light]` Fixed an edge case where a light client would panic when attempting
  to query a node that (1) has started from a non-zero height and (2) does
  not yet have any data. The light client will now, correctly, not panic
  *and* keep the node in its list of providers in the same way it would if
  it queried a node starting from height zero that does not yet have data
  ([\#575](https://github.com/cometbft/cometbft/issues/575))
- `[abci]` Restore the snake_case naming in JSON serialization of
  `ExecTxResult` ([\#855](https://github.com/cometbft/cometbft/issues/855)).
- `[consensus]` Avoid recursive call after rename to (*PeerState).MarshalJSON
  ([\#863](https://github.com/cometbft/cometbft/pull/863))
- `[mempool/clist_mempool]` Prevent a transaction to appear twice in the mempool
  ([\#890](https://github.com/cometbft/cometbft/pull/890): @otrack)
- `[docker]` Ensure Docker image uses consistent version of Go.
  ([\#9462](https://github.com/tendermint/tendermint/pull/9462))
- `[abci-cli]` Fix broken abci-cli help command.
  ([\#9717](https://github.com/tendermint/tendermint/pull/9717))

### DEPRECATIONS

- `[rpc/grpc]` Mark the gRPC broadcast API as deprecated.
  It will be superseded by a broader API as part of
  [\#81](https://github.com/cometbft/cometbft/issues/81)
  ([\#650](https://github.com/cometbft/cometbft/issues/650))

### FEATURES

- `[node/state]` Add Go API to bootstrap block store and state store to a height
  ([\#1057](https://github.com/tendermint/tendermint/pull/#1057)) (@yihuang)
- `[proxy]` Introduce `NewConnSyncLocalClientCreator`, which allows local ABCI
  clients to have the same concurrency model as remote clients (i.e. one mutex
  per client "connection", for each of the four ABCI "connections").
  ([tendermint/tendermint\#9830](https://github.com/tendermint/tendermint/pull/9830)
  and [\#1145](https://github.com/cometbft/cometbft/pull/1145))
- `[proxy]` Introduce `NewUnsyncLocalClientCreator`, which allows local ABCI
  clients to have the same concurrency model as remote clients (i.e. one
  mutex per client "connection", for each of the four ABCI "connections").
  ([\#9830](https://github.com/tendermint/tendermint/pull/9830))
- `[abci]` New ABCI methods `VerifyVoteExtension` and `ExtendVote` allow validators to validate the vote extension data attached to a pre-commit message and allow applications to let their validators do more than just validate within consensus ([\#9836](https://github.com/tendermint/tendermint/pull/9836))

### IMPROVEMENTS

- `[blocksync]` Generate new metrics during BlockSync
  ([\#543](https://github.com/cometbft/cometbft/pull/543))
- `[jsonrpc/client]` Improve the error message for client errors stemming from
  bad HTTP responses.
  ([cometbft/cometbft\#638](https://github.com/cometbft/cometbft/pull/638))
- `[rpc]` Remove response data from response failure logs in order
  to prevent large quantities of log data from being produced
  ([\#654](https://github.com/cometbft/cometbft/issues/654))
- `[pubsub/kvindexer]` Numeric query conditions and event values are represented as big floats with default precision of 125.
  Integers are read as "big ints" and represented with as many bits as they need when converting to floats.
  ([\#797](https://github.com/cometbft/cometbft/pull/797))
- `[node]` Make handshake cancelable ([cometbft/cometbft\#857](https://github.com/cometbft/cometbft/pull/857))
- `[consensus]` New metrics (counters) to track duplicate votes and block parts.
  ([\#896](https://github.com/cometbft/cometbft/pull/896))
- `[mempool]` Application can now set `ConsensusParams.Block.MaxBytes` to -1
  to gain more control on the max size of transactions in a block.
  It also allows the application to have visibility on all transactions in the
  mempool at `PrepareProposal` time.
  ([\#980](https://github.com/cometbft/cometbft/pull/980))
- `[node]` Close evidence.db OnStop ([cometbft/cometbft\#1210](https://github.com/cometbft/cometbft/pull/1210): @chillyvee)
- `[state]` Make logging `block_app_hash` and `app_hash` consistent by logging them both as hex.
  ([\#1264](https://github.com/cometbft/cometbft/pull/1264))
- `[crypto/merkle]` Improve HashAlternatives performance
  ([\#6443](https://github.com/tendermint/tendermint/pull/6443))
- `[p2p/pex]` Improve addrBook.hash performance
  ([\#6509](https://github.com/tendermint/tendermint/pull/6509))
- `[crypto/merkle]` Improve HashAlternatives performance
  ([\#6513](https://github.com/tendermint/tendermint/pull/6513))
- `[pubsub]` Performance improvements for the event query API
  ([\#7319](https://github.com/tendermint/tendermint/pull/7319))

## v0.37.0

*March 6, 2023*

This is the first CometBFT release with ABCI 1.0, which introduces the
`PrepareProposal` and `ProcessProposal` methods, with the aim of expanding the
range of use cases that application developers can address. This is the first
change to ABCI towards ABCI++, and the full range of ABCI++ functionality will
only become available in the next major release with ABCI 2.0. See the
[specification](./spec/abci/) for more details.

In the v0.34.27 release, the CometBFT Go module is still
`github.com/tendermint/tendermint` to facilitate ease of upgrading for users,
but in this release we have changed this to `github.com/cometbft/cometbft`.

Please also see our [upgrading guidelines](./UPGRADING.md) for more details on
upgrading from the v0.34 release series.

Also see our [QA results](https://docs.cometbft.com/v0.37/qa/v037/cometbft) for
the v0.37 release.

We'd love your feedback on this release! Please reach out to us via one of our
communication channels, such as [GitHub
Discussions](https://github.com/cometbft/cometbft/discussions), with any of your
questions, comments and/or concerns.

See below for more details.

### BREAKING CHANGES

- The `TMHOME` environment variable was renamed to `CMTHOME`, and all environment variables starting with `TM_` are instead prefixed with `CMT_`
  ([\#211](https://github.com/cometbft/cometbft/issues/211))
- `[p2p]` Reactor `Send`, `TrySend` and `Receive` renamed to `SendEnvelope`,
  `TrySendEnvelope` and `ReceiveEnvelope` to allow metrics to be appended to
  messages and measure bytes sent/received.
  ([\#230](https://github.com/cometbft/cometbft/pull/230))
- Bump minimum Go version to 1.20
  ([\#385](https://github.com/cometbft/cometbft/issues/385))
- [config] The boolean key `fastsync` is deprecated and replaced by
    `block_sync`. ([\#9259](https://github.com/tendermint/tendermint/pull/9259))
    At the same time, `block_sync` is also deprecated. In the next release,
    BlocSync will always be enabled and `block_sync` will be removed.
    ([\#409](https://github.com/cometbft/cometbft/issues/409))
- `[abci]` Make length delimiter encoding consistent
  (`uint64`) between ABCI and P2P wire-level protocols
  ([\#5783](https://github.com/tendermint/tendermint/pull/5783))
- `[abci]` Change the `key` and `value` fields from
  `[]byte` to `string` in the `EventAttribute` type.
  ([\#6403](https://github.com/tendermint/tendermint/pull/6403))
- `[abci/counter]` Delete counter example app
  ([\#6684](https://github.com/tendermint/tendermint/pull/6684))
- `[abci]` Renamed `EvidenceType` to `MisbehaviorType` and `Evidence`
  to `Misbehavior` as a more accurate label of their contents.
  ([\#8216](https://github.com/tendermint/tendermint/pull/8216))
- `[abci]` Added cli commands for `PrepareProposal` and `ProcessProposal`.
  ([\#8656](https://github.com/tendermint/tendermint/pull/8656))
- `[abci]` Added cli commands for `PrepareProposal` and `ProcessProposal`.
  ([\#8901](https://github.com/tendermint/tendermint/pull/8901))
- `[abci]` Renamed `LastCommitInfo` to `CommitInfo` in preparation for vote
  extensions. ([\#9122](https://github.com/tendermint/tendermint/pull/9122))
- Change spelling from British English to American. Rename
  `Subscription.Cancelled()` to `Subscription.Canceled()` in `libs/pubsub`
  ([\#9144](https://github.com/tendermint/tendermint/pull/9144))
- `[abci]` Removes unused Response/Request `SetOption` from ABCI
  ([\#9145](https://github.com/tendermint/tendermint/pull/9145))
- `[config]` Rename the fastsync section and the
  fast\_sync key blocksync and block\_sync respectively
  ([\#9259](https://github.com/tendermint/tendermint/pull/9259))
- `[types]` Reduce the use of protobuf types in core logic. `ConsensusParams`,
  `BlockParams`, `ValidatorParams`, `EvidenceParams`, `VersionParams` have
  become native types.  They still utilize protobuf when being sent over
  the wire or written to disk.  Moved `ValidateConsensusParams` inside
  (now native type) `ConsensusParams`, and renamed it to `ValidateBasic`.
  ([\#9287](https://github.com/tendermint/tendermint/pull/9287))
- `[abci/params]` Deduplicate `ConsensusParams` and `BlockParams` so
  only `types` proto definitions are use. Remove `TimeIotaMs` and use
  a hard-coded 1 millisecond value to ensure monotonically increasing
  block times. Rename `AppVersion` to `App` so as to not stutter.
  ([\#9287](https://github.com/tendermint/tendermint/pull/9287))
- `[abci]` New ABCI methods `PrepareProposal` and `ProcessProposal` which give
  the app control over transactions proposed and allows for verification of
  proposed blocks. ([\#9301](https://github.com/tendermint/tendermint/pull/9301))

### BUG FIXES

- `[consensus]` Fixed a busy loop that happened when sending of a block part failed by sleeping in case of error.
  ([\#4](https://github.com/informalsystems/tendermint/pull/4))
- `[state/kvindexer]` Fixed the default behaviour of the kvindexer to index and
  query attributes by events in which they occur. In 0.34.25 this was mitigated
  by a separated RPC flag. @jmalicevic
  ([\#77](https://github.com/cometbft/cometbft/pull/77))
- `[state/kvindexer]` Resolved crashes when event values contained slashes,
  introduced after adding event sequences in
  [\#77](https://github.com/cometbft/cometbft/pull/77). @jmalicevic
  ([\#382](https://github.com/cometbft/cometbft/pull/382))
- `[consensus]` ([\#386](https://github.com/cometbft/cometbft/pull/386)) Short-term fix for the case when `needProofBlock` cannot find previous block meta by defaulting to the creation of a new proof block. (@adizere)
    - Special thanks to the [Vega.xyz](https://vega.xyz/) team, and in particular to Zohar (@ze97286), for reporting the problem and working with us to get to a fix.
- `[docker]` enable cross platform build using docker buildx
  ([\#9073](https://github.com/tendermint/tendermint/pull/9073))
- `[consensus]` fix round number of `enterPropose`
  when handling `RoundStepNewRound` timeout.
  ([\#9229](https://github.com/tendermint/tendermint/pull/9229))
- `[docker]` ensure Docker image uses consistent version of Go
  ([\#9462](https://github.com/tendermint/tendermint/pull/9462))
- `[p2p]` prevent peers who have errored from being added to `peer_set`
  ([\#9500](https://github.com/tendermint/tendermint/pull/9500))
- `[blocksync]` handle the case when the sending
  queue is full: retry block request after a timeout
  ([\#9518](https://github.com/tendermint/tendermint/pull/9518))

### FEATURES

- `[abci]` New ABCI methods `PrepareProposal` and `ProcessProposal` which give
  the app control over transactions proposed and allows for verification of
  proposed blocks. ([\#9301](https://github.com/tendermint/tendermint/pull/9301))

### IMPROVEMENTS

- `[e2e]` Add functionality for uncoordinated (minor) upgrades
  ([\#56](https://github.com/tendermint/tendermint/pull/56))
- `[tools/tm-signer-harness]` Remove the folder as it is unused
  ([\#136](https://github.com/cometbft/cometbft/issues/136))
- `[p2p]` Reactor `Send`, `TrySend` and `Receive` renamed to `SendEnvelope`,
  `TrySendEnvelope` and `ReceiveEnvelope` to allow metrics to be appended to
  messages and measure bytes sent/received.
  ([\#230](https://github.com/cometbft/cometbft/pull/230))
- `[abci]` Added `AbciVersion` to `RequestInfo` allowing
  applications to check ABCI version when connecting to CometBFT.
  ([\#5706](https://github.com/tendermint/tendermint/pull/5706))
- `[cli]` add `--hard` flag to rollback command (and a boolean to the `RollbackState` method). This will rollback
   state and remove the last block. This command can be triggered multiple times. The application must also rollback
   state to the same height.
  ([\#9171](https://github.com/tendermint/tendermint/pull/9171))
- `[crypto]` Update to use btcec v2 and the latest btcutil.
  ([\#9250](https://github.com/tendermint/tendermint/pull/9250))
- `[rpc]` Added `header` and `header_by_hash` queries to the RPC client
  ([\#9276](https://github.com/tendermint/tendermint/pull/9276))
- `[proto]` Migrate from `gogo/protobuf` to `cosmos/gogoproto`
  ([\#9356](https://github.com/tendermint/tendermint/pull/9356))
- `[rpc]` Enable caching of RPC responses
  ([\#9650](https://github.com/tendermint/tendermint/pull/9650))
- `[consensus]` Save peer LastCommit correctly to achieve 50% reduction in gossiped precommits.
  ([\#9760](https://github.com/tendermint/tendermint/pull/9760))

## v0.34.27

*Feb 27, 2023*

This is the first official release of CometBFT - a fork of [Tendermint
Core](https://github.com/tendermint/tendermint). This particular release is
intended to be compatible with the Tendermint Core v0.34 release series.

For details as to how to upgrade to CometBFT from Tendermint Core, please see
our [upgrading guidelines](./UPGRADING.md).

If you have any questions, comments, concerns or feedback on this release, we
would love to hear from you! Please contact us via [GitHub
Discussions](https://github.com/cometbft/cometbft/discussions),
[Discord](https://discord.gg/cosmosnetwork) (in the `#cometbft` channel) or
[Telegram](https://t.me/CometBFT).

Special thanks to @wcsiu, @ze97286, @faddat and @JayT106 for their contributions
to this release!

### BREAKING CHANGES

- Rename binary to `cometbft` and Docker image to `cometbft/cometbft`
  ([\#152](https://github.com/cometbft/cometbft/pull/152))
- The `TMHOME` environment variable was renamed to `CMTHOME`, and all
  environment variables starting with `TM_` are instead prefixed with `CMT_`
  ([\#211](https://github.com/cometbft/cometbft/issues/211))
- Use Go 1.19 to build CometBFT, since Go 1.18 has reached end-of-life.
  ([\#360](https://github.com/cometbft/cometbft/issues/360))

### BUG FIXES

- `[consensus]` Fixed a busy loop that happened when sending of a block part
  failed by sleeping in case of error.
  ([\#4](https://github.com/informalsystems/tendermint/pull/4))
- `[state/kvindexer]` Resolved crashes when event values contained slashes,
  introduced after adding event sequences.
  (\#[383](https://github.com/cometbft/cometbft/pull/383): @jmalicevic)
- `[consensus]` Short-term fix for the case when `needProofBlock` cannot find
  previous block meta by defaulting to the creation of a new proof block.
  ([\#386](https://github.com/cometbft/cometbft/pull/386): @adizere)
    - Special thanks to the [Vega.xyz](https://vega.xyz/) team, and in particular
    to Zohar (@ze97286), for reporting the problem and working with us to get to
    a fix.
- `[p2p]` Correctly use non-blocking `TrySendEnvelope` method when attempting to
  send messages, as opposed to the blocking `SendEnvelope` method. It is unclear
  whether this has a meaningful impact on P2P performance, but this patch does
  correct the underlying behaviour to what it should be
  ([tendermint/tendermint\#9936](https://github.com/tendermint/tendermint/pull/9936))

### DEPENDENCIES

- Replace [tm-db](https://github.com/tendermint/tm-db) with
  [cometbft-db](https://github.com/cometbft/cometbft-db)
  ([\#160](https://github.com/cometbft/cometbft/pull/160))
- Bump tm-load-test to v1.3.0 to remove implicit dependency on Tendermint Core
  ([\#165](https://github.com/cometbft/cometbft/pull/165))
- `[crypto]` Update to use btcec v2 and the latest btcutil
  ([tendermint/tendermint\#9787](https://github.com/tendermint/tendermint/pull/9787):
  @wcsiu)

### FEATURES

- `[rpc]` Add `match_event` query parameter to indicate to the RPC that it
  should match events *within* attributes, not only within a height
  ([tendermint/tendermint\#9759](https://github.com/tendermint/tendermint/pull/9759))

### IMPROVEMENTS

- `[e2e]` Add functionality for uncoordinated (minor) upgrades
  ([\#56](https://github.com/tendermint/tendermint/pull/56))
- `[tools/tm-signer-harness]` Remove the folder as it is unused
  ([\#136](https://github.com/cometbft/cometbft/issues/136))
- Append the commit hash to the version of CometBFT being built
  ([\#204](https://github.com/cometbft/cometbft/pull/204))
- `[mempool/v1]` Suppress "rejected bad transaction" in priority mempool logs by
  reducing log level from info to debug
  ([\#314](https://github.com/cometbft/cometbft/pull/314): @JayT106)
- `[consensus]` Add `consensus_block_gossip_parts_received` and
  `consensus_step_duration_seconds` metrics in order to aid in investigating the
  impact of database compaction on consensus performance
  ([tendermint/tendermint\#9733](https://github.com/tendermint/tendermint/pull/9733))
- `[state/kvindexer]` Add `match.event` keyword to support condition evaluation
  based on the event the attributes belong to
  ([tendermint/tendermint\#9759](https://github.com/tendermint/tendermint/pull/9759))
- `[p2p]` Reduce log spam through reducing log level of "Dialing peer" and
  "Added peer" messages from info to debug
  ([tendermint/tendermint\#9764](https://github.com/tendermint/tendermint/pull/9764):
  @faddat)
- `[consensus]` Reduce bandwidth consumption of consensus votes by roughly 50%
  through fixing a small logic bug
  ([tendermint/tendermint\#9776](https://github.com/tendermint/tendermint/pull/9776))

---

CometBFT is a fork of [Tendermint Core](https://github.com/tendermint/tendermint) as of late December 2022.

## Bug bounty

Friendly reminder, we have a [bug bounty program](https://hackerone.com/cosmos).

## Previous changes

For changes released before the creation of CometBFT, please refer to the Tendermint Core [CHANGELOG.md](https://github.com/tendermint/tendermint/blob/a9feb1c023e172b542c972605311af83b777855b/CHANGELOG.md).
