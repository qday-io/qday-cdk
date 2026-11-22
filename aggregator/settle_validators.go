package aggregator

import (
	"context"
	"crypto/ecdsa"
	"fmt"
	"math/big"
	"strings"
	"time"

	ethmanTypes "github.com/0xPolygon/cdk/aggregator/ethmantypes"
	"github.com/0xPolygon/cdk/aggregator/prover"
	"github.com/0xPolygon/cdk/aggregator/validatorsign"
	cdkcommon "github.com/0xPolygon/cdk/common"
	"github.com/0xPolygon/cdk/config/types"
	rpctypes "github.com/0xPolygon/cdk/rpc/types"
	ethtxtypes "github.com/0xPolygon/zkevm-ethtx-manager/types"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

// configureValidatorSettlement installs the HTTP confirmer and the key that
// signs the QdayVerifier proof. It runs only when SettlementBackend is "l1"
// and Validators is non-empty. That path does not start the ZK prover.
// The key's address must be SenderAddress, which is the trusted aggregator
// deployed into QdayVerifier and the account that sends verifyBatchesTrustedAggregator.
func (a *Aggregator) configureValidatorSettlement() error {
	if !a.cfg.ValidatorSettlementEnabled() {
		return nil
	}
	key, err := senderKey(a.cfg)
	if err != nil {
		return fmt.Errorf("validator settlement signer: %w", err)
	}
	a.aggregatorKey = key
	a.validatorConfirmer = validatorsign.NewClient(nil)
	a.logger.Info("validator settlement enabled; ZK prover will not be used")

	return nil
}

// settleSyncedBatchesWithValidators repeats settlement on a fixed interval.
// A missing accInputHash, a validator rejection, or a tx send error is logged,
// then the same batch range is retried after the wait. There is no retry limit.
// The wait is VerifyProofInterval, or RetryTime when that interval is unset or zero.
func (a *Aggregator) settleSyncedBatchesWithValidators() {
	interval := a.cfg.VerifyProofInterval.Duration
	if interval <= 0 {
		interval = a.cfg.RetryTime.Duration
	}

	for {
		select {
		case <-a.ctx.Done():
			return
		default:
		}

		// One round: choose a final batch inside the configured window, collect
		// validator confirmations, and submit verifyBatchesTrustedAggregator.
		if err := a.settleNextSyncedRange(a.ctx); err != nil {
			a.logger.Errorf("failed to settle L1-synced batches with validator signatures: %v", err)
		}

		select {
		case <-a.ctx.Done():
			return
		case <-time.After(interval):
		}
	}
}

// settleNextSyncedRange settles the current virtualized batch range.
// A nil error and no transaction means there is nothing new, or the previous
// settlement is still waiting to show up on L1.
func (a *Aggregator) settleNextSyncedRange(ctx context.Context) error {
	// 1. Read the verified batch through the latest virtual batch and pick a final batch.
	req, ok, err := a.syncedBatchSettlement(ctx)
	if err != nil || !ok {
		return err
	}
	if a.validatorConfirmer == nil {
		return fmt.Errorf("validator confirmer is not configured")
	}

	// 2. POST each validator URL. A response counts only when its signer equals
	//    that validator's ValidatorAddress and the signature recovers to it.
	//    The returned set must reach two thirds of the configured validators,
	//    rounded up. Fewer than that fails the round; the loop retries after
	//    the interval. These signatures authorize the round off-chain.
	//    QdayVerifier checks the trusted aggregator's signature over verifyData.
	validators, err := a.cfg.ValidatorEndpoints()
	if err != nil {
		return err
	}
	confirmations, err := a.validatorConfirmer.Confirm(ctx, validators, *req)
	if err != nil {
		return err
	}
	need := validatorsign.Quorum(len(validators))
	if len(confirmations) < need {
		return fmt.Errorf("validator confirmations %d are below the 2/3 threshold %d", len(confirmations), need)
	}
	if len(confirmations) < len(validators) {
		a.logger.Infof(
			"accepted %d of %d validator confirmations, threshold %d",
			len(confirmations), len(validators), need,
		)
	}
	if a.aggregatorKey == nil {
		return fmt.Errorf("aggregator key is not configured")
	}

	// 3. Read the 212-byte verifyData the rollup manager will hash inside
	//    verifyBatchesTrustedAggregator, then sign it with the trusted aggregator
	//    key. QdayVerifier checks that signature. Word 0 through the high 20
	//    bytes of word 6 hold verifyData, word 7 is 1, then r, s, and v.
	caller := common.HexToAddress(a.cfg.SenderAddress)
	verifyData, err := a.etherman.GetQdayVerifyData(
		ctx, caller, req.InitNumBatch, req.FinalNewBatch, req.NewLocalExitRoot, req.NewStateRoot,
	)
	if err != nil {
		return fmt.Errorf("build qday verify data: %w", err)
	}
	proof, err := validatorsign.EncodeQdayProof(verifyData, a.aggregatorKey)
	if err != nil {
		return err
	}

	// 4. Call the existing verifyBatchesTrustedAggregator. beneficiary is
	//    SenderAddress. initNumBatch is the current verified batch.
	//    finalNewBatch is the last virtual batch in this round. stateRoot and
	//    localExitRoot come from that last batch. The rollup manager reads the
	//    accumulated input hashes itself and checks them against the proof.
	beneficiary := common.HexToAddress(a.cfg.SenderAddress)
	inputs := &ethmanTypes.FinalProofInputs{
		FinalProof:       &prover.FinalProof{Proof: proof},
		NewLocalExitRoot: req.NewLocalExitRoot.Bytes(),
		NewStateRoot:     req.NewStateRoot.Bytes(),
	}
	to, data, err := a.etherman.BuildTrustedVerifyBatchesTxData(
		req.InitNumBatch, req.FinalNewBatch, inputs, beneficiary,
	)
	if err != nil {
		return fmt.Errorf("build validator settlement tx: %w", err)
	}

	// 5. Hand the calldata to the tx manager. Record the final batch first so the
	//    same range is not submitted again before the contract state updates.
	if _, err := a.ethTxManager.Add(ctx, to, big.NewInt(0), data, a.cfg.GasOffset, nil); err != nil {
		return fmt.Errorf("add validator settlement tx: %w", err)
	}
	a.pendingValidatorBatch.Store(req.FinalNewBatch)

	// 6. Wait until the tx is mined or fails. On failure, clear the pending mark
	//    and drop the monitored tx so the next round can resubmit.
	a.ethTxManager.ProcessPendingMonitoredTxs(ctx, func(result ethtxtypes.MonitoredTxResult) {
		if result.Status == ethtxtypes.MonitoredTxStatusFailed {
			a.logger.Errorf(
				"validator settlement tx %s failed for batches %d-%d",
				result.ID.Hex(), req.InitNumBatch, req.FinalNewBatch,
			)
			a.pendingValidatorBatch.Store(0)
			if err := a.ethTxManager.Remove(ctx, result.ID); err != nil {
				a.logger.Errorf("failed to remove validator settlement tx %s: %v", result.ID.Hex(), err)
			}

			return
		}
		a.logger.Infof(
			"validator settlement tx %s status %s for batches %d-%d",
			result.ID.Hex(), result.Status, req.InitNumBatch, req.FinalNewBatch,
		)
	})

	return nil
}

// syncedBatchSettlement loads the batch range for this round.
// (nil, false, nil) means wait for the next round: nothing new, a previous tx is
// still pending, a sequenced batch has an empty state root, or no accInputHash
// exists through the latest virtual batch.
// A non-nil error is an RPC or contract read failure. The outer loop retries after the interval.
func (a *Aggregator) syncedBatchSettlement(ctx context.Context) (*validatorsign.Request, bool, error) {
	// 1. Read the latest batch already verified on the contract.
	//    The new range starts at lastVerified+1.
	lastVerified, err := a.etherman.GetLatestVerifiedBatchNum()
	if err != nil {
		return nil, false, fmt.Errorf("get latest verified batch: %w", err)
	}

	// 2. If the previous settlement's final batch is still ahead of the contract,
	//    that tx has not been applied yet. Wait for the next round.
	if pending := a.pendingValidatorBatch.Load(); pending > lastVerified {
		a.logger.Debugf("validator settlement for batch %d is still pending on L1", pending)
		return nil, false, nil
	}
	// The contract has caught up, so the pending mark is no longer needed.
	a.pendingValidatorBatch.Store(0)

	// 3. Read the newest virtual batch known to the synchronizer.
	latestVirtual, err := a.l1Syncr.GetLastestVirtualBatchNumber(ctx)
	if err != nil {
		return nil, false, fmt.Errorf("get latest virtual batch: %w", err)
	}
	// Nothing new has been virtualized since the last verified batch.
	if latestVirtual <= lastVerified {
		return nil, false, nil
	}

	// 4. The contract call carries one final batch. Search windows of
	//    BatchesPerSettlement. A window whose accInputHashes are all empty
	//    extends the limit. An RPC error or an empty state root waits for the next round.
	finalBatch, accInputHash, ok, err := a.settlementFinalBatch(ctx, lastVerified, latestVirtual)
	if err != nil || !ok {
		return nil, false, err
	}

	// 5. Build the payload validators sign: rollup id, the batch range, and the
	//    final batch's local exit root, state root, and accInputHash.
	return &validatorsign.Request{
		RollupID:         a.etherman.GetRollupId(),
		InitNumBatch:     lastVerified,
		FinalNewBatch:    finalBatch.BatchNumber(),
		NewLocalExitRoot: finalBatch.LocalExitRoot(),
		NewStateRoot:     finalBatch.StateRoot(),
		AccInputHash:     accInputHash,
	}, true, nil
}

// settlementLimit is the highest batch number of one search window.
// batchesPerSettlement counts forward from floor. Zero uses latestVirtual.
func settlementLimit(floor, latestVirtual, batchesPerSettlement uint64) uint64 {
	remaining := latestVirtual - floor
	if batchesPerSettlement == 0 || remaining <= batchesPerSettlement {
		return latestVirtual
	}

	return floor + batchesPerSettlement
}

type settlementScan int

const (
	settlementHashesEmpty settlementScan = iota
	settlementFound
	settlementReadError
	settlementStateRootNotReady
)

// settlementFinalBatch selects the final batch for this round.
// Each window is BatchesPerSettlement long. Inside a window the highest batch
// with a non-empty accInputHash is the candidate.
// An RPC or contract error, or an empty state root, stops the round so the
// outer loop can retry the same range. A window of empty accInputHashes raises
// the limit by another BatchesPerSettlement and the search continues, up to latestVirtual.
func (a *Aggregator) settlementFinalBatch(
	ctx context.Context, lastVerified, latestVirtual uint64,
) (*rpctypes.RPCBatch, common.Hash, bool, error) {
	floor := lastVerified
	limit := settlementLimit(floor, latestVirtual, a.cfg.BatchesPerSettlement)
	for {
		batch, accInputHash, scan, err := a.scanSettlementWindow(ctx, floor, limit)
		switch scan {
		case settlementFound:
			return batch, accInputHash, true, nil
		case settlementReadError:
			return nil, common.Hash{}, false, err
		case settlementStateRootNotReady:
			return nil, common.Hash{}, false, nil
		default:
			if limit >= latestVirtual {
				a.logger.Infof("no acc input hash from batch %d through %d", lastVerified+1, latestVirtual)
				return nil, common.Hash{}, false, nil
			}
			a.logger.Infof("no acc input hash from batch %d through %d; raising the limit", floor+1, limit)
			floor = limit
			limit = settlementLimit(floor, latestVirtual, a.cfg.BatchesPerSettlement)
		}
	}
}

// scanSettlementWindow walks one window from limit down to floor+1.
func (a *Aggregator) scanSettlementWindow(
	ctx context.Context, floor, limit uint64,
) (*rpctypes.RPCBatch, common.Hash, settlementScan, error) {
	for batchNumber := limit; batchNumber > floor; batchNumber-- {
		accInputHash, err := a.etherman.GetBatchAccInputHash(ctx, batchNumber)
		if err != nil {
			return nil, common.Hash{}, settlementReadError, fmt.Errorf("get acc input hash for batch %d: %w", batchNumber, err)
		}
		if accInputHash == (common.Hash{}) {
			a.logger.Infof("batch %d acc input hash is empty", batchNumber)
			continue
		}

		rpcBatch, err := a.rpcClient.GetBatch(batchNumber)
		if err != nil {
			return nil, common.Hash{}, settlementReadError, fmt.Errorf("get batch %d from RPC: %w", batchNumber, err)
		}
		if rpcBatch.StateRoot() == (common.Hash{}) {
			a.logger.Infof("batch %d state root is not ready", batchNumber)
			return nil, common.Hash{}, settlementStateRootNotReady, nil
		}

		return rpcBatch, accInputHash, settlementFound, nil
	}

	return nil, common.Hash{}, settlementHashesEmpty, nil
}

// senderKey loads the local keystore whose address is SenderAddress.
// That address sends verifyBatchesTrustedAggregator and signs the QdayVerifier proof.
func senderKey(cfg Config) (*ecdsa.PrivateKey, error) {
	want := common.HexToAddress(cfg.SenderAddress)
	if want == (common.Address{}) {
		return nil, fmt.Errorf("sender address is empty")
	}

	for _, signerCfg := range cfg.EthTxManager.PrivateKeys {
		method := strings.TrimSpace(string(signerCfg.Method))
		if method != "" && !strings.EqualFold(method, "local") {
			continue
		}
		path := configString(signerCfg.Config, "path")
		if path == "" {
			continue
		}
		key, err := cdkcommon.NewKeyFromKeystore(types.KeystoreFileConfig{
			Path:     path,
			Password: configString(signerCfg.Config, "password"),
		})
		if err != nil {
			return nil, fmt.Errorf("load keystore %s: %w", path, err)
		}
		if key != nil && crypto.PubkeyToAddress(key.PublicKey) == want {
			return key, nil
		}
	}

	return nil, fmt.Errorf("no local keystore for sender %s", want.Hex())
}

func configString(fields map[string]any, key string) string {
	for name, value := range fields {
		if strings.EqualFold(name, key) {
			text, _ := value.(string)
			return text
		}
	}

	return ""
}
