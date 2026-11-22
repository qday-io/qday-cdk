package aggregator

import (
	"fmt"
	"math/big"
	"strings"

	"github.com/0xPolygon/cdk/aggregator/validatorsign"
	"github.com/0xPolygon/cdk/config/types"
	"github.com/0xPolygon/cdk/log"
	"github.com/0xPolygon/zkevm-ethtx-manager/ethtxmanager"
	syncronizerConfig "github.com/0xPolygonHermez/zkevm-synchronizer-l1/config"
	"github.com/ethereum/go-ethereum/common"
)

// SettlementBackend is the type of the settlement backend
type SettlementBackend string

const (
	// AggLayer settlement backend
	AggLayer SettlementBackend = "agglayer"

	// L1 settlement backend
	L1 SettlementBackend = "l1"

	// TenToThePowerOf18 represents 1000000000000000000
	TenToThePowerOf18 = 1000000000000000000
)

// TokenAmountWithDecimals is a wrapper type that parses token amount with decimals to big int
type TokenAmountWithDecimals struct {
	*big.Int `validate:"required"`
}

// UnmarshalText unmarshal token amount from float string to big int
func (t *TokenAmountWithDecimals) UnmarshalText(data []byte) error {
	amount, ok := new(big.Float).SetString(string(data))
	if !ok {
		return fmt.Errorf("failed to unmarshal string to float")
	}
	coin := new(big.Float).SetInt(big.NewInt(TenToThePowerOf18))
	bigval := new(big.Float).Mul(amount, coin)
	result := new(big.Int)
	bigval.Int(result)
	t.Int = result

	return nil
}

// Config represents the configuration of the aggregator
type Config struct {
	// Host for the grpc server
	Host string `mapstructure:"Host"`
	// Port for the grpc server
	Port int `mapstructure:"Port"`

	// RetryTime is the time the aggregator main loop sleeps if there are no proofs to aggregate
	// or batches to generate proofs. It is also used in the isSynced loop
	RetryTime types.Duration `mapstructure:"RetryTime"`

	// VerifyProofInterval is the interval of time to verify/send an proof in L1
	VerifyProofInterval types.Duration `mapstructure:"VerifyProofInterval"`

	// ProofStatePollingInterval is the interval time to polling the prover about the generation state of a proof
	ProofStatePollingInterval types.Duration `mapstructure:"ProofStatePollingInterval"`

	// IntervalAfterWhichBatchConsolidateAnyway is the interval duration for the main sequencer to check
	// if there are no transactions. If there are no transactions in this interval, the sequencer will
	// consolidate the batch anyway.
	IntervalAfterWhichBatchConsolidateAnyway types.Duration `mapstructure:"IntervalAfterWhichBatchConsolidateAnyway"`

	// BatchProofSanityCheckEnabled is a flag to enable the sanity check of the batch proof
	BatchProofSanityCheckEnabled bool `mapstructure:"BatchProofSanityCheckEnabled"`

	// ChainID is the L2 ChainID provided by the Network Config
	ChainID uint64

	// ForkID is the L2 ForkID provided by the Network Config
	ForkId uint64 `mapstructure:"ForkId"` //nolint:stylecheck

	// SenderAddress defines which private key the eth tx manager needs to use
	// to sign the L1 txs
	SenderAddress string `mapstructure:"SenderAddress"`

	// CleanupLockedProofsInterval is the interval of time to clean up locked proofs.
	CleanupLockedProofsInterval types.Duration `mapstructure:"CleanupLockedProofsInterval"`

	// GeneratingProofCleanupThreshold represents the time interval after
	// which a proof in generating state is considered to be stuck and
	// allowed to be cleared.
	GeneratingProofCleanupThreshold string `mapstructure:"GeneratingProofCleanupThreshold"`

	// GasOffset is the amount of gas to be added to the gas estimation in order
	// to provide an amount that is higher than the estimated one. This is used
	// to avoid the TX getting reverted in case something has changed in the network
	// state after the estimation which can cause the TX to require more gas to be
	// executed.
	//
	// ex:
	// gas estimation: 1000
	// gas offset: 100
	// final gas: 1100
	GasOffset uint64 `mapstructure:"GasOffset"`

	// RPCURL is the URL of the RPC server
	RPCURL string `mapstructure:"RPCURL"`

	// WitnessURL is the URL of the witness server
	WitnessURL string `mapstructure:"WitnessURL"`

	// UseFullWitness is a flag to enable the use of full witness in the aggregator
	UseFullWitness bool `mapstructure:"UseFullWitness"`

	// DBPath is the path to the database
	DBPath string `mapstructure:"DBPath"`

	// EthTxManager is the config for the ethtxmanager
	EthTxManager ethtxmanager.Config `mapstructure:"EthTxManager"`

	// Log is the log configuration
	Log log.Config `mapstructure:"Log"`

	// Synchornizer config
	Synchronizer syncronizerConfig.Config `mapstructure:"Synchronizer"`

	// SettlementBackend configuration defines how a final ZKP should be settled.
	// It can be settled directly to L1 or over Agglayer.
	SettlementBackend SettlementBackend `mapstructure:"SettlementBackend" jsonschema:"enum=agglayer,enum=l1"`

	// Validators confirm an L1-synced batch before it is settled.
	// When SettlementBackend is "l1" and this list is not empty, the aggregator does not
	// use the ZK prover. Each entry has a URL and the address that must sign.
	// The returned signer must equal ValidatorAddress. Settlement continues when
	// accepted signatures reach two thirds of this list, rounded up. SenderAddress
	// then signs the QdayVerifier proof submitted to verifyBatchesTrustedAggregator.
	Validators []Validator `mapstructure:"Validators"`

	// BatchesPerSettlement is the first window of batches to search, counting
	// forward from the latest verified batch. The round uses the highest batch
	// in that window whose accInputHash is not empty. If every hash in the
	// window is empty, the search continues in steps of this size up to the
	// latest virtual batch. Zero searches the whole virtual range at once.
	BatchesPerSettlement uint64 `mapstructure:"BatchesPerSettlement"`

	// SequencerPrivateKey Private key of the trusted sequencer
	SequencerPrivateKey types.KeystoreFileConfig `mapstructure:"SequencerPrivateKey"`

	// AggLayerTxTimeout is the interval time to wait for a tx to be mined from the agglayer
	AggLayerTxTimeout types.Duration `mapstructure:"AggLayerTxTimeout"`

	// AggLayerURL url of the agglayer service
	AggLayerURL string `mapstructure:"AggLayerURL"`

	// SyncModeOnlyEnabled is a flag that activates sync mode exclusively.
	// When enabled, the aggregator will sync data only from L1 and will not generate or read the data stream.
	SyncModeOnlyEnabled bool `mapstructure:"SyncModeOnlyEnabled"`
}

// Validator is one HTTP signer used before L1 settlement.
type Validator struct {
	URL              string `mapstructure:"URL"`
	ValidatorAddress string `mapstructure:"ValidatorAddress"`
}

// ValidatorEndpoints returns validators that have a URL or address set.
// Each returned signer must match ValidatorAddress.
func (c Config) ValidatorEndpoints() ([]validatorsign.Endpoint, error) {
	endpoints := make([]validatorsign.Endpoint, 0, len(c.Validators))
	for _, validator := range c.configuredValidators() {
		url := strings.TrimSpace(validator.URL)
		address := strings.TrimSpace(validator.ValidatorAddress)
		if url == "" || !common.IsHexAddress(address) {
			return nil, fmt.Errorf("validator requires URL and ValidatorAddress, got url=%q address=%q", url, address)
		}
		endpoints = append(endpoints, validatorsign.Endpoint{
			URL:     url,
			Address: common.HexToAddress(address),
		})
	}

	return endpoints, nil
}

func (c Config) configuredValidators() []Validator {
	validators := make([]Validator, 0, len(c.Validators))
	for _, validator := range c.Validators {
		if strings.TrimSpace(validator.URL) == "" && strings.TrimSpace(validator.ValidatorAddress) == "" {
			continue
		}
		validators = append(validators, validator)
	}

	return validators
}

// ValidatorSettlementEnabled reports whether L1 settlement must collect validator
// signatures and skip the ZK prover.
func (c Config) ValidatorSettlementEnabled() bool {
	return c.SettlementBackend == L1 && len(c.configuredValidators()) > 0
}
