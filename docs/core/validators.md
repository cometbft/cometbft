---
order: 6
---

# Validators

Validators are responsible for committing new blocks in the blockchain.
These validators participate in the consensus protocol by broadcasting
_votes_ which contain cryptographic signatures signed by each
validator's private key.

Some Proof-of-Stake consensus algorithms aim to create a "completely"
decentralized system where all stakeholders (even those who are not always
available online) participate in the committing of blocks. CometBFT has a
different approach to block creation. Validators are expected to be online, and
the set of validators is permissioned/curated by the ABCI application.
Proof-of-stake is not required, but can be implemented on top of CometBFT
consensus. That is, validators may be required to post collateral on-chain,
off-chain, or may not be required to post any collateral at all.

Validators have a cryptographic key-pair and an associated amount of
"voting power". Voting power need not be the same.

## Becoming a Validator

There are two ways to become validator.

1. They can be pre-established in the [genesis state](./using-cometbft.md#genesis)
2. The ABCI app responds to the FinalizeBlock message with changes to the
   existing validator set.

## ML-DSA-65 consensus with legacy IBC clients

The opt-in `ml_dsa_65_ed25519` key type keeps each validator's Ed25519
address, voting power and position in the ordered set. ML-DSA-65 signs
proposals, prevotes, precommits and vote extensions with the FIPS 204
context `cometbft/consensus/v1`. Standalone `ml_dsa_65` keys retain their
existing signature format.

During the compatibility window every non-absent precommit, including a
nil vote, also needs a 64-byte Ed25519 signature over the identical
`VoteSignBytes`. The vote set counts its voting power once. FilePV records
both signatures in one height, round and step decision. The remote signer
returns both in the same signed vote. Duplicate-vote and light-client attack
evidence use the primary consensus signatures.

### Activation and retirement

1. Upgrade full nodes and signers before the first paired validator update.
   Allow `ml_dsa_65_ed25519` in `consensus_params.validator.pub_key_types`
   before the application returns those updates. Existing chains that never
   register paired keys keep their current consensus hashes.
2. Each validator creates an ML-DSA key with `mldsa65.GenPrivKey()` and
   pairs it with its existing Ed25519 key using
   `mldsa65.NewPairedPrivKey(primary, legacy, legacyCommitDisableHeight)`.
   Zero keeps legacy signatures enabled indefinitely. The paired public
   key contains the 1,952-byte ML-DSA key, the 32-byte Ed25519 key and the
   8-byte big-endian disable height, in that order.
3. The application authenticates the registering validator, checks its
   Ed25519 address and verifies the result of `key.ProofOfPossession(chainID)`
   with `pairedPubKey.VerifyProofOfPossession(chainID, proof)`. This proof
   binds the chain and the entire public key using a separate
   `cometbft/registration/v1` context. Authorization and checking the amount
   of ready voting power are application responsibilities.
4. To activate at height H, return the complete change set in
   `FinalizeBlock(H-2)` using `types.TM2PB.NewValidatorUpdate`. All members
   of the resulting set must have distinct ML-DSA keys and agree on the
   disable height. The application can also initialize a chain with a paired
   set. Switch signers to the registered paired keys at H and preserve the
   existing last-sign state. A signer using the wrong key or schedule will
   produce unusable votes.
5. Retire or upgrade legacy IBC clients before the disable height. Set the
   height in the initial registration or schedule a coordinated update of
   all paired keys and signers through application governance. Starting at
   that height nodes reject legacy attachments, and both validator header
   fields use the native roots for sets whose compatibility window has ended.
   The Ed25519-derived addresses stay stable. A paired chain cannot revert
   to an unpaired set or re-enable legacy signatures after retirement.

Budget an additional 66 bytes per participating validator in a dual-signed
commit. Size `block.max_bytes` for the largest commit plus evidence, header
and data. Large light-client attack proofs can exceed the default 1 MiB
`evidence.max_bytes`. Configure this limit before starting the reactors.
Plan retention and counterparty transaction limits for full ML-DSA proofs.

### Verifying the two views

During compatibility, `/commit` and `/validators` serve the Ed25519 view
without the new protobuf fields. Legacy clients retain their Ed25519 trust
assumption. Limit exposure on these channels until they are migrated.

Native clients fetch `/pq_commit` and `/pq_validators`. The same 14-field
header authenticates both views. Starting one block before activation,
`ConsensusHash` is the SHA-256 hash of the protobuf `HashedParams` containing
the block byte and gas limits and the current and next full validator roots.
The native signed header carries this preimage. Each root uses the ordinary
`SimpleValidator` Merkle encoding with the complete key and voting power in
the same index order as the legacy view. Older verifying RPC proxies cannot
check `/consensus_params` during this period.

Pin a checkpoint at or after activation using `cometbft light --require-paired`,
`light.TrustOptions{RequirePaired: true}` with the trusted height, hash and
period, or `require_paired = true` under `[statesync]`. The header hash alone
cannot tell the two RPC views apart. A paired provider rejects a legacy
projection. Adjacent verification checks both next-set commitments. Skipping
verification requires more than the trusted fraction (one third by default)
and more than two thirds of the new voting power. A rotated ML-DSA key
does not count as an overlapping signer merely because its address is unchanged.

## Setting up a Validator

When setting up a validator there are countless ways to configure your setup. This guide is aimed at showing one of them, the sentry node design. This design is mainly for DDoS prevention.

### Network Layout

![ALT Network Layout](../imgs/sentry_layout.png)

The diagram is based on AWS, other cloud providers will have similar solutions to design a solution. Running nodes is not limited to cloud providers, you can run nodes on bare metal systems as well. The architecture will be the same no matter which setup you decide to go with.

The proposed network diagram is similar to the classical backend/frontend separation of services in a corporate environment. The “backend” in this case is the private network of the validator in the data center. The data center network might involve multiple subnets, firewalls and redundancy devices, which is not detailed on this diagram. The important point is that the data center allows direct connectivity to the chosen cloud environment. Amazon AWS has “Direct Connect”, while Google Cloud has “Partner Interconnect”. This is a dedicated connection to the cloud provider (usually directly to your virtual private cloud instance in one of the regions).

All sentry nodes (the “frontend”) connect to the validator using this private connection. The validator does not have a public IP address to provide its services.

Amazon has multiple availability zones within a region. One can install sentry nodes in other regions too. In this case the second, third and further regions need to have a private connection to the validator node. This can be achieved by VPC Peering (“VPC Network Peering” in Google Cloud). In this case, the second, third and further region sentry nodes will be directed to the first region and through the direct connect to the data center, arriving to the validator.

A more persistent solution (not detailed on the diagram) is to have multiple direct connections to different regions from the data center. This way VPC Peering is not mandatory, although still beneficial for the sentry nodes. This overcomes the risk of depending on one region. It is more costly.

### Local Configuration

![ALT Local Configuration](../imgs/sentry_local_config.png)

The validator will only talk to the sentry that are provided, the sentry nodes will communicate to the validator via a secret connection and the rest of the network through a normal connection. The sentry nodes do have the option of communicating with each other as well.

When initializing nodes there are five parameters in the `config.toml` that may need to be altered.

- `pex:` boolean. This turns the peer exchange reactor on or off for a node. When `pex=false`, only the `persistent_peers` list is available for connection.
- `persistent_peers:` a comma separated list of `nodeID@ip:port` values that define a list of peers that are expected to be online at all times. This is necessary at first startup because by setting `pex=false` the node will not be able to join the network.
- `unconditional_peer_ids:` comma separated list of nodeID's. These nodes will be connected to no matter the limits of inbound and outbound peers. This is useful for when sentry nodes have full address books.
- `private_peer_ids:` comma separated list of nodeID's. These nodes will not be gossiped to the network. This is an important field as you do not want your validator IP gossiped to the network.
- `addr_book_strict:` boolean. By default nodes with a routable address will be considered for connection. If this setting is turned off (false), non-routable IP addresses, like addresses in a private network can be added to the address book.
- `double_sign_check_height` int64 height.  How many blocks to look back to check existence of the node's consensus votes before joining consensus When non-zero, the node will panic upon restart if the same consensus key was used to sign `double_sign_check_height` last blocks. So, validators should stop the state machine, wait for some blocks, and then restart the state machine to avoid panic.

#### Validator Node Configuration

| Config Option            | Setting                    |
| ------------------------ | -------------------------- |
| pex                      | false                      |
| persistent_peers         | list of sentry nodes       |
| private_peer_ids         | none                       |
| unconditional_peer_ids   | optionally sentry node IDs |
| addr_book_strict         | false                      |
| double_sign_check_height | 10                         |

The validator node should have `pex=false` so it does not gossip to the entire network. The persistent peers will be your sentry nodes. Private peers can be left empty as the validator is not trying to hide who it is communicating with. Setting unconditional peers is optional for a validator because they will not have a full address books.

#### Sentry Node Configuration

| Config Option          | Setting                                       |
| ---------------------- | --------------------------------------------- |
| pex                    | true                                          |
| persistent_peers       | validator node, optionally other sentry nodes |
| private_peer_ids       | validator node ID                             |
| unconditional_peer_ids | validator node ID, optionally sentry node IDs |
| addr_book_strict       | false                                         |

The sentry nodes should be able to talk to the entire network hence why `pex=true`. The persistent peers of a sentry node will be the validator, and optionally other sentry nodes. The sentry nodes should make sure that they do not gossip the validator's ip, to do this you must put the validators nodeID as a private peer. The unconditional peer IDs will be the validator ID and optionally other sentry nodes.

> Note: Do not forget to secure your node's firewalls when setting them up.

More Information can be found at these links:

- <https://kb.certus.one/>
- <https://forum.cosmos.network/t/sentry-node-architecture-overview/454>

### Validator keys

Protecting a validator's consensus key is the most important factor to take in when designing your setup. The key that a validator is given upon creation of the node is called a consensus key, it has to be online at all times in order to vote on blocks. It is **not recommended** to merely hold your private key in the default json file (`priv_validator_key.json`). Fortunately, the [Interchain Foundation](https://interchain.io) has worked with a team to build a key management server for validators. You can find documentation on how to use it [here](https://github.com/iqlusioninc/tmkms), it is used extensively in production. You are not limited to using this tool, there are also [HSMs](https://safenet.gemalto.com/data-encryption/hardware-security-modules-hsms/), there is not a recommended HSM.

CometBFT validator consensus keys can use any public key type enabled by the
chain's validator parameters, including Ed25519 and `secp256k1eth`. For
`secp256k1eth`, the validator address is the 20-byte Ethereum address derived
from the compressed secp256k1 public key.
