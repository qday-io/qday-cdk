# cdk-node-config.toml - Configuration Reference

## [Common]

Common settings shared across components.

| Field | Type | Default | Description |
|-------|------|---------|-------------|
| `IsValidiumMode` | bool | `false` | Enable Validium mode (uses DAC instead of calldata). Set to `true` for validium chains. |
| `ContractVersions` | string | `"banana"` | zkEVM contract version. Options: `"banana"`, `"elderberry"`. Determines which rollup fork to use. |
| `NetworkID` | uint32 | `1` | CDK network identifier used internally. |

## [Log]

Global logging configuration.

| Field | Type | Default | Description |
|-------|------|---------|-------------|
| `Environment` | string | `"development"` | Log environment. `"development"` adds extra debug output; `"production"` is more concise. |
| `Level` | string | `"info"` | Minimum log level. Options: `"debug"`, `"info"`, `"warn"`, `"error"`, `"fatal"`. |
| `Outputs` | []string | `["stderr"]` | Log output destinations. Supports `"stderr"`, `"stdout"`. |

## [L1Config]

L1 chain and contract addresses. These are **required** and must be filled in after deploying zkEVM contracts.

| Field | Type | Default | Description |
|-------|------|---------|-------------|
| `chainId` | uint64 | `0` | **L1** chain ID (e.g., 1 for Ethereum mainnet, 11155111 for Sepolia). |
| `polygonZkEVMGlobalExitRootAddress` | address | `0x0` | Address of the Global Exit Root Manager contract on L1. |
| `polygonRollupManagerAddress` | address | `0x0` | Address of the Rollup Manager contract on L1. |
| `polTokenAddress` | address | `0x0` | Address of the POL token contract on L1. |
| `polygonZkEVMAddress` | address | `0x0` | Address of the zkEVM (rollup) contract on L1. |

## [NetworkConfig.L1]

> **Note**: This section is **auto-generated** from `[L1Config]` during config rendering (see `config/default.go:322`). You do **not** need to set it in your config file. The renderer maps:
>
> - `L1Config.chainId` → `NetworkConfig.L1.L1ChainID`
> - `L1Config.polTokenAddress` → `NetworkConfig.L1.PolAddr`
> - `L1Config.polygonZkEVMAddress` → `NetworkConfig.L1.ZkEVMAddr`
> - `L1Config.polygonRollupManagerAddress` → `NetworkConfig.L1.RollupManagerAddr`
> - `L1Config.polygonZkEVMGlobalExitRootAddress` → `NetworkConfig.L1.GlobalExitRootManagerAddr`

Only set `[L1Config]` in your config file; `[NetworkConfig.L1]` is populated automatically.

| Field | Type | Default | Description |
|-------|------|---------|-------------|
| `L1ChainID` | uint64 | `0` | L1 chain ID (auto from `L1Config.chainId`). |
| `PolAddr` | address | `0x0` | POL token address (auto from `L1Config.polTokenAddress`). |
| `ZkEVMAddr` | address | `0x0` | zkEVM rollup contract address (auto from `L1Config.polygonZkEVMAddress`). |
| `RollupManagerAddr` | address | `0x0` | Rollup Manager contract address (auto from `L1Config.polygonRollupManagerAddress`). |
| `GlobalExitRootManagerAddr` | address | `0x0` | Global Exit Root Manager contract address (auto from `L1Config.polygonZkEVMGlobalExitRootAddress`). |

## [Etherman]

> **Important**: This section provides the L1 RPC URL used by `runL1ClientIfNeeded()` in `cmd/run.go` to create the shared L1 client. If this is missing, the default `http://localhost:8545` will be used, causing connection errors. **Always set this to your actual L1 RPC URL.**

| Field | Type | Default | Description |
|-------|------|---------|-------------|
| `URL` | string | `"http://localhost:8545"` | **Required**. L1 RPC URL for the shared L1 client. |
| `ForkIDChunkSize` | uint64 | `100` | Max interval for forkID detection calls to L1. |
| `[Etherman.EthermanConfig]` | - | - | Nested etherman config (same as `EthTxManager.Etherman`). |

## [SequenceSender]

Controls how L2 batches are sent to L1.

| Field | Type | Default | Description |
|-------|------|---------|-------------|
| `WaitPeriodSendSequence` | duration | `"15s"` | Interval between batch submission attempts. Higher values reduce L1 gas but increase latency. |
| `LastBatchVirtualizationTimeMaxWaitPeriod` | duration | `"10s"` | Max time to wait for the last batch to be virtualized before forcing. |
| `L1BlockTimestampMargin` | duration | `"30s"` | Safety margin added to L1 block timestamp when submitting batches. |
| `MaxTxSizeForL1` | uint64 | `131072` | Max transaction size in bytes for L1 batch submission. |
| `L2Coinbase` | address | - | L2 sequencer coinbase address (receives L2 fees). |
| `PrivateKey` | keystore | - | Sequencer keystore for signing L1 transactions. `{Path, Password}`. |
| `SequencesTxFileName` | string | `"sequencesender.json"` | Filename for tracking pending sequence transactions across restarts. |
| `GasOffset` | uint64 | `80000` | Additional gas added to the estimated gas limit for L1 transactions. |
| `WaitPeriodPurgeTxFile` | duration | `"15m"` | Interval to purge old entries from the sequence transaction file. |
| `MaxPendingTx` | uint64 | `1` | Max number of pending L1 sequence transactions at any time. |
| `MaxBatchesForL1` | uint64 | `300` | Max batches to include in a single L1 transaction (Validium mode). |
| `BlockFinality` | string | `"FinalizedBlock"` | L1 block finality level to consider safe. Options: `"LatestBlock"`, `"SafeBlock"`, `"PendingBlock"`, `"FinalizedBlock"`. |
| `RPCURL` | string | - | L2 RPC endpoint for fetching closed batches. |
| `GetBatchWaitInterval` | duration | `"10s"` | Wait interval between polling L2 for new batches. |

### [SequenceSender.EthTxManager]

L1 transaction manager for sequence sender.

| Field | Type | Default | Description |
|-------|------|---------|-------------|
| `FrequencyToMonitorTxs` | duration | `"1s"` | How often to poll for transaction status changes. |
| `WaitTxToBeMined` | duration | `"2m"` | Max time to wait for a transaction to be mined. |
| `GetReceiptMaxTime` | duration | `"250ms"` | Timeout for fetching transaction receipts. |
| `GetReceiptWaitInterval` | duration | `"1s"` | Interval between receipt fetch retries. |
| `PrivateKeys` | []keystore | - | List of keystores for L1 transaction signing. |
| `ForcedGas` | uint64 | `0` | Forced gas price (0 = use estimated). |
| `GasPriceMarginFactor` | float64 | `1.0` | Multiplier applied to estimated gas price. |
| `MaxGasPriceLimit` | uint64 | `0` | Cap on gas price (0 = no cap). |
| `StoragePath` | string | - | SQLite DB path for tracking pending transactions. |
| `ReadPendingL1Txs` | bool | `false` | Read pending transactions from DB on startup. |
| `SafeStatusL1NumberOfBlocks` | uint64 | `0` | Number of confirmations before considering a tx "safe". |
| `FinalizedStatusL1NumberOfBlocks` | uint64 | `0` | Number of confirmations before considering a tx "finalized". |

### [SequenceSender.EthTxManager.Etherman]

L1 connection for EthTxManager.

| Field | Type | Default | Description |
|-------|------|---------|-------------|
| `URL` | string | - | L1 RPC URL. |
| `MultiGasProvider` | bool | `false` | Use multiple gas providers for L1 gas estimation. |
| `L1ChainID` | uint64 | `0` | L1 chain ID. |
| `HTTPHeaders` | []header | `[]` | Custom HTTP headers for RPC requests. |

## [Aggregator]

Proof generation and settlement engine.

| Field | Type | Default | Description |
|-------|------|---------|-------------|
| `Host` | string | `"0.0.0.0"` | gRPC server bind address. |
| `Port` | int | `50081` | gRPC server port. |
| `RetryTime` | duration | `"5s"` | Wait time before retrying failed operations. |
| `VerifyProofInterval` | duration | `"10s"` | Interval to check for newly available verified proofs. |
| `ProofStatePollingInterval` | duration | `"5s"` | How often to poll proof state changes. |
| `BatchProofSanityCheckEnabled` | bool | `true` | Run sanity checks on generated batch proofs. |
| `ChainID` | uint64 | auto | L2 chain ID (auto-detected from contracts, 0 = auto). |
| `ForkId` | uint64 | `9` | zkEVM rollup fork ID. Must match the deployed contract fork. |
| `SenderAddress` | address | - | Aggregator address for submitting proofs to L1. For validator settlement this is also the `QdayVerifier` signer and must match the trusted aggregator key in `EthTxManager.PrivateKeys`. |
| `CleanupLockedProofsInterval` | duration | `"2m"` | Interval to clean up stale locked proofs. |
| `GeneratingProofCleanupThreshold` | duration | `"10m"` | Max age before a "generating" proof is considered stale. |
| `GasOffset` | uint64 | `0` | Gas offset for L1 proof settlement transactions. |
| `RPCURL` | string | - | L2 RPC URL for fetching batches and witnesses. |
| `WitnessURL` | string | - | Witness server URL (usually same as L2 RPC). |
| `UseFullWitness` | bool | `false` | Use full witness data instead of compact. |
| `DBPath` | string | - | SQLite database path for aggregator state. |
| `SettlementBackend` | string | `"l1"` | Settlement target. `"l1"` = settle proofs directly on L1; `"agglayer"` = use AggLayer. |
| `Validators` | []table | `[]` | Validators that confirm an L1-synced batch. Each entry is `{URL, ValidatorAddress}`. When `SettlementBackend` is `"l1"` and this list is not empty, the aggregator does not use the ZK prover. It POSTs the synced batch to each URL and accepts the response only when `signer` equals `ValidatorAddress`. Settlement continues when accepted signatures reach two thirds of the list, rounded up. `SenderAddress` then signs the `QdayVerifier` proof passed to `verifyBatchesTrustedAggregator`. See [validator.md](validator.md). |
| `BatchesPerSettlement` | uint64 | `0` | First window of batches to search, counting from the latest verified batch. The round uses the highest batch in that window whose `accInputHash` is not empty. If every hash in the window is empty, the search continues in steps of this size up to the latest virtual batch. `0` searches the whole virtual range at once. |
| `AggLayerTxTimeout` | duration | `"5m"` | Timeout for AggLayer settlement transactions. |
| `AggLayerURL` | string | - | AggLayer API URL (required if SettlementBackend = `"agglayer"`). |
| `SyncModeOnlyEnabled` | bool | `false` | Only sync data without generating proofs (read-only mode). |
| `SequencerPrivateKey` | keystore | `{}` | Sequencer keystore for AggLayer interaction (optional). |

### [Aggregator.Log]

Per-component logging override for aggregator. Same fields as global `[Log]`.

### [Aggregator.EthTxManager]

Same structure as `[SequenceSender.EthTxManager]`, used for aggregator's L1 proof settlement transactions.

### [Aggregator.EthTxManager.Etherman]

Same structure as `[SequenceSender.EthTxManager.Etherman]`.

### [Aggregator.Synchronizer]

L1 synchronization for the aggregator to track sequenced and virtualized batches.

| Field | Type | Default | Description |
|-------|------|---------|-------------|
| `[Aggregator.Synchronizer.SQLDB]` | - | - | Database config for the synchronizer. |
| `DriverName` | string | `"sqlite3"` | Database driver. `"sqlite3"` for local file. (`"postgres"` is deprecated upstream.) |
| `DataSource` | string | - | SQLite file path, e.g. `file:/app/data/aggregator_sync_db.sqlite`. |
| `[Aggregator.Synchronizer.Synchronizer]` | - | - | Sync behavior config. |
| `SyncInterval` | duration | `"10s"` | How often to sync new blocks from L1. |
| `SyncChunkSize` | uint64 | `1000` | Number of blocks to fetch per sync cycle. |
| `GenesisBlockNumber` | uint64 | `0` | **Required**. The block number on L1 where the `createRollup` transaction was mined. The aggregator starts syncing sequenced/virtualized batch events from this block. Use the `createRollupBlockNumber` from the `create_rollup_output.json`. |
| `SyncUpToBlock` | string | `"finalized"` | Which block to sync up to. `"latest"` = sync to the newest L1 block; `"finalized"` = only sync blocks that have been finalized (requires 2 epochs on PoS chains, safer but slower). **Testnet/dev**: use `"latest"` to avoid waiting for finalization on a dev chain that may not produce finalized blocks. **Production**: use `"finalized"` for safety against reorgs. Note: if `GenesisBlockNumber` is far behind, setting this to `"latest"` will sync all blocks at once which may cause a long startup delay. |
| `BlockFinality` | string | `"finalized"` | Determines which L1 block is considered "safe" when reading contract state. `"latest"` = use the latest block (immediate); `"finalized"` = wait for finalization (reorg-safe); `"safe"` = use safe block (one epoch behind). The syncer queries contract events up to this block. This affects how the aggregator reads `SequenceBatches`, `VerifyBatches`, and fork ID change events. **Testnet**: `"latest"` for immediate feedback. **Production**: `"finalized"` to avoid reorg-triggered proof invalidation. |
| `OverrideStorageCheck` | bool | `false` | Skip internal storage consistency checks during sync. When `true`, the syncer trusts its stored state and skips re-verification against L1. Useful when: (1) the syncer DB format has changed between CDK versions and checking old data causes errors, (2) the L1 node returns unexpected block data temporarily, (3) you are resyncing from a known-good state and want to skip redundant checks. **Production**: leave `false` unless troubleshooting sync stall. After a successful sync, revert to `false` for safety. |
| `[Aggregator.Synchronizer.Etherman]` | - | - | L1 connection for the synchronizer. |
| `L1URL` | string | - | L1 RPC URL. |
| `ForkIDChunkSize` | uint64 | `100` | Block chunk size for fork ID detection. |
| `L1ChainID` | uint64 | `0` | L1 chain ID. |
| `ParallelBlockRequest` | bool | `false` | Fetch blocks in parallel. |
| `[Aggregator.Synchronizer.Etherman.Contracts]` | - | - | Contract addresses for sync. |
| `GlobalExitRootManagerAddr` | address | `0x0` | GER Manager address. |
| `RollupManagerAddr` | address | `0x0` | Rollup Manager address. |
| `ZkEVMAddr` | address | `0x0` | zkEVM rollup address. |
| `[Aggregator.Synchronizer.Etherman.Validium]` | - | - | Validium-specific sync config. |
| `Enabled` | bool | `false` | Enable validium mode sync. |
| `TrustedSequencerURL` | string | - | Trusted sequencer URL for DAC data. |
| `RetryOnDACErrorInterval` | duration | `"1m"` | Retry interval on DAC errors. |
| `DataSourcePriority` | []string | `["trusted","external"]` | Data source priority order. |
| `[Aggregator.Synchronizer.Etherman.Validium.Translator]` | - | - | URL translation rules for DAC access. |
| `FullMatchRules` | []rule | `[]` | Full match URL rewrite rules `{Old, New}`. |
| `[Aggregator.Synchronizer.Etherman.Validium.RateLimit]` | - | - | Rate limiting for DAC requests. |
| `NumRequests` | int | `1000` | Number of requests allowed. |
| `Interval` | duration | `"1s"` | Time window for rate limiting. |

## [ReorgDetectorL1] / [ReorgDetectorL2]

Chain reorganization detection for L1 and L2.

| Field | Type | Default | Description |
|-------|------|---------|-------------|
| `DBPath` | string | - | SQLite DB path for storing block history. |
| `CheckReorgsInterval` | duration | - | How often to check for reorgs. |

## [L1InfoTreeSync]

Syncs the L1 Info Tree (Global Exit Roots, L1 Info Tree leaves).

| Field | Type | Default | Description |
|-------|------|---------|-------------|
| `DBPath` | string | - | SQLite DB path. |
| `GlobalExitRootAddr` | address | `0x0` | Global Exit Root Manager contract address. |
| `RollupManagerAddr` | address | `0x0` | Rollup Manager contract address. |
| `URLRPCL1` | string | - | L1 RPC URL for syncing info tree events. |
| `SyncBlockChunkSize` | uint64 | `100` | Blocks to process per sync cycle. |
| `BlockFinality` | string | `"FinalizedBlock"` | Block finality level for synced data. |
| `WaitForNewBlocksPeriod` | duration | `"5s"` | Wait interval when no new blocks are found. |
| `InitialBlock` | uint64 | `0` | **Required**. The block number on L1 where the GlobalExitRoot contract was deployed. The L1 Info Tree syncer starts listening for GER and RollupManager events from this block. Use the **earliest** relevant L1 block — typically the block where the GER contract emits its first `InitL1InfoRootMap` event (which may be **earlier** than the RollupManager deployment block). If set too late, the syncer will miss this initial event, causing the sequence-sender to fail with `"no leaves on L1InfoTree yet"` even after the sync catches up. See [InitialBlock vs GenesisBlockNumber](#initialblock-vs-genesisblocknumber) below for the correct value to use. |
| `RetryAfterErrorPeriod` | duration | `"10s"` | Wait time before retrying after an error. |
| `MaxRetryAttemptsAfterError` | int | `0` | Max retry attempts (0 = unlimited). |

---

## POL Allowance

The sequence-sender submits L2 batches to the L1 rollup contract by calling `sequenceBatches()` on the RollupManager. This function requires the sequencer to have sufficient POL token allowance granted to the **rollup contract** (not just the RollupManager).

### The Problem

When allowance is missing or granted to the wrong contract, the sequence-sender fails with:

```
error estimating gas: execution reverted: ERC20: insufficient allowance
```

### Steps to Fix

1. **Identify the sequencer address** — from config `SequenceSender.L2Coinbase`
2. **Identify the POL token address** — from `L1Config.polTokenAddress` (in contract deployment output)
3. **Identify the rollup contract address** — from `L1Config.polygonZkEVMAddress` (from `create_rollup_output.json`, `rollupAddress` field)
4. **Grant allowance** — authorize the rollup contract to spend POL from the sequencer:

```bash
cast send <POL_TOKEN> "approve(address,uint256)" \
  <ROLLUP_CONTRACT> 115792089237316195423570985008687907853269984665640564039457584007913129639935 \
  --private-key <SEQUENCER_PRIVATE_KEY> \
  --rpc-url <L1_RPC>
```

> **Important**: Allowance must be to the **rollup contract** (`polygonZkEVMAddress` / `rollupAddress`), not the RollupManager. The `sequenceBatches()` call transfers POL from sequencer to rollup, so the rollup needs the allowance.

### Verify

```bash
# Check POL balance
cast call <POL_TOKEN> "balanceOf(address)(uint256)" <SEQUENCER> --rpc-url <L1_RPC>
# Check allowance
cast call <POL_TOKEN> "allowance(address,address)(uint256)" <SEQUENCER> <ROLLUP> --rpc-url <L1_RPC>
```

---

## Use Cases

### sequence-sender only
Run when you only need to submit L2 batches to L1. Used by L2 operators to sequence transactions.

### aggregator only
Run when you only need to generate proofs. Requires an external prover service (gRPC). Handles proof aggregation and L1 settlement.

### sequence-sender + aggregator (combined)
Full CDK node configuration. Suitable for a single operator running both batch submission and proof generation.

### Validium mode
Set `IsValidiumMode = true` and configure `[Aggregator.Synchronizer.Etherman.Validium]` for DAC interaction.

---

## Sync Finality Configuration

Three fields in `[Aggregator.Synchronizer.Synchronizer]` control how the L1 synchronizer tracks chain progress. They are related but serve different purposes:

### Relationship

```
SyncUpToBlock = "finalized"    →  How far to sync (which L1 block is the target)
BlockFinality = "finalized"    →  What "safe" means when reading contract state mid-sync
OverrideStorageCheck = false   →  Whether to re-verify stored data against L1
```

When the syncer processes a batch of L1 blocks, it:
1. Determines the target block range using `SyncUpToBlock` (e.g., stop when the target block is finalized)
2. For each block in the range, queries the RollupManager contract using `BlockFinality` as the block tag
3. Compares the result against the stored DB state — `OverrideStorageCheck` decides if mismatch means an error or is skipped

### Common Scenarios

| Scenario | `SyncUpToBlock` | `BlockFinality` | `OverrideStorageCheck` | Why |
|----------|-----------------|-----------------|------------------------|-----|
| **Testnet / Dev** | `"latest"` | `"latest"` | `true` | Dev L1 may not support `finalized` tag; skip checks for speed |
| **Production** | `"finalized"` | `"finalized"` | `false` | Reorg-safety is critical; re-verify to catch data corruption |
| **Sync stall** (stuck at same block) | Switch to `"latest"` | `"latest"` | `true` | Helps bypass L1 RPC quirks temporarily. Revert after sync catches up |
| **Cross-version upgrade** (newer CDK on old DB) | Keep default | Keep default | `true` | Old DB format may fail new checks; skip them during transition |
| **Resync from clean state** | Keep default | Keep default | `false` | Clean DB has nothing to check against; safe to verify |

### Sync Stall Diagnosis

If the syncer logs show the same `FromBlock` repeatedly (e.g., `FromBlock: 99240` never changes) despite `ToBlock` advancing:

1. **Check L1 block finality**: `curl -X POST -d '{"method":"eth_getBlockByNumber","params":["finalized",false]}' <L1_RPC>`. If the returned block is stale, `SyncUpToBlock = "finalized"` will stall
2. **Check event existence**: Query `eth_getLogs` for the stalled block range to confirm events exist
3. **Short-term fix**: Set `SyncUpToBlock = "latest"` + `OverrideStorageCheck = true` to push through
4. **Long-term fix**: If on a dev/test L1, use `"latest"` permanently. For production, investigate why the L1 node isn't producing finalized blocks

---

## Block Number Reference

Two critical block numbers must be set correctly for the CDK node to sync events from L1. They come from different stages of contract deployment:

| Field | Section | Source | Description |
|-------|---------|--------|-------------|
| `InitialBlock` | `[L1InfoTreeSync]` | **Earliest GER event block** | Block where the GER contract emits its first `InitL1InfoRootMap` event. This is typically the GER contract deployment block, which is **earlier** than `createRollup`. Must be low enough to capture this event, or sequence-sender will fail. |
| `GenesisBlockNumber` | `[Aggregator.Synchronizer.Synchronizer]` | `createRollupBlockNumber` | Block where `createRollup` was called. Aggregator starts syncing batch events here. |

**Timeline:**

```
L1 block:  ... 88220 ......... 88224 .......... 88229 ............
                │               │               │
                │               │               └─ createRollup() mined
                │               │                  → GenesisBlockNumber = 88229
                │               │
                │               └─ RollupManager deployed
                │                  (deploymentRollupManagerBlockNumber = 88224)
                │
                └─ GER InitL1InfoRootMap emitted
                   → InitialBlock MUST be ≤ 88220 to capture this
                   → If InitialBlock = 88224, this event is MISSED
                      and sequence-sender fails with:
                      "error no leaves on L1InfoTree yet and GetInitL1InfoRootMap fails"
```

**Key lesson**: `InitialBlock` should be set to a block **before** the first GER event, not the RollupManager deployment block. The `InitL1InfoRootMap` event may be emitted by the GER contract independently of the RollupManager deployment. Always check the actual L1 event logs to find the earliest relevant event block:

```bash
curl -s -X POST -H 'Content-Type: application/json' \
  -d '{"jsonrpc":"2.0","method":"eth_getLogs","params":[{"fromBlock":"0x0","toBlock":"latest","address":"<GER_ADDRESS>","topics":["0x11f50c71891002839c2637ce302087160298255a87f1ea60d40e8db081383fad"]}],"id":1}' \
  <L1_RPC_URL>
```

### InitialBlock vs GenesisBlockNumber

`InitialBlock` is typically **earlier** than `GenesisBlockNumber` because the GER contract emits `InitL1InfoRootMap` during its own initialization, before `createRollup` creates the actual rollup instance. Setting `InitialBlock` to `deploymentRollupManagerBlockNumber` (88224 in the example) may be too late if the GER event occurred earlier (88220).

If sequence-sender continuously logs `"error no leaves on L1InfoTree yet and GetInitL1InfoRootMap fails"` even though the L1InfoTree sync has completed (Progress 100%), the `InitialBlock` is likely set too high. Fix by:

1. Query L1 logs to find the actual `InitL1InfoRootMap` event block
2. Set `InitialBlock` to that block or a few blocks before it
3. Delete the L1InfoTreeSync database to force a resync:
