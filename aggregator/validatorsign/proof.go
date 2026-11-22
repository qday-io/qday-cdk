package validatorsign

import (
	"crypto/ecdsa"
	"encoding/binary"
	"fmt"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/crypto"
)

const (
	// ProofWords is the bytes32[24] proof argument of verifyBatchesTrustedAggregator.
	ProofWords = 24
	// VerifyDataLen is the payload PolygonRollupManager packs in _getInputSnarkBytes.
	VerifyDataLen = 212

	resultWord = 7
	sigRWord   = 8
	sigSWord   = 9
	sigVWord   = 10
)

// VerifyData is the 212-byte payload QdayVerifier reads back out of the proof.
// The byte order matches PolygonRollupManager._getInputSnarkBytes.
type VerifyData struct {
	Caller           common.Address
	OldStateRoot     common.Hash
	OldAccInputHash  common.Hash
	InitNumBatch     uint64
	ChainID          uint64
	ForkID           uint64
	NewStateRoot     common.Hash
	NewAccInputHash  common.Hash
	NewLocalExitRoot common.Hash
	FinalNewBatch    uint64
}

// PackVerifyData encodes verifyData with abi.encodePacked field widths:
// address is 20 bytes, each bytes32 is 32, and each uint64 is 8.
func PackVerifyData(in VerifyData) []byte {
	out := make([]byte, 0, VerifyDataLen)
	out = append(out, in.Caller.Bytes()...)
	out = append(out, in.OldStateRoot.Bytes()...)
	out = append(out, in.OldAccInputHash.Bytes()...)
	out = append(out, uint64Bytes(in.InitNumBatch)...)
	out = append(out, uint64Bytes(in.ChainID)...)
	out = append(out, uint64Bytes(in.ForkID)...)
	out = append(out, in.NewStateRoot.Bytes()...)
	out = append(out, in.NewAccInputHash.Bytes()...)
	out = append(out, in.NewLocalExitRoot.Bytes()...)
	out = append(out, uint64Bytes(in.FinalNewBatch)...)

	return out
}

// MessageHash is keccak256(verifyData || bytes32(1)).
// QdayVerifier.messageHash returns this value. The aggregator personal-signs it.
func MessageHash(verifyData []byte) (common.Hash, error) {
	if len(verifyData) != VerifyDataLen {
		return common.Hash{}, fmt.Errorf("verify data length %d, want %d", len(verifyData), VerifyDataLen)
	}

	packed := make([]byte, 0, VerifyDataLen+32)
	packed = append(packed, verifyData...)
	packed = append(packed, resultWordBytes()...)

	return crypto.Keccak256Hash(packed), nil
}

// QdaySignedHash is the 32-byte hash passed to secp256k1.
// It is the Ethereum signed-message hash of MessageHash.
func QdaySignedHash(verifyData []byte) ([]byte, error) {
	inner, err := MessageHash(verifyData)
	if err != nil {
		return nil, err
	}

	return accounts.TextHash(inner.Bytes()), nil
}

// EncodeQdayProof builds the bytes32[24] proof QdayVerifier.verifyProof accepts.
//
//	words 0-5 and the high 20 bytes of word 6: verifyData
//	word 7: 1
//	words 8-10: r, s, v (27 or 28)
//	words 11-23: zero
//
// key must be the trusted aggregator configured in QdayVerifier.
func EncodeQdayProof(verifyData []byte, key *ecdsa.PrivateKey) (string, error) {
	hash, err := QdaySignedHash(verifyData)
	if err != nil {
		return "", err
	}
	if key == nil {
		return "", fmt.Errorf("aggregator key is nil")
	}

	sig, err := crypto.Sign(hash, key)
	if err != nil {
		return "", fmt.Errorf("sign qday proof: %w", err)
	}
	sig[64] += 27

	raw := make([]byte, ProofWords*32)
	copy(raw, verifyData)
	copy(raw[resultWord*32:], resultWordBytes())
	copy(raw[sigRWord*32:], sig[:32])
	copy(raw[sigSWord*32:], sig[32:64])
	raw[sigVWord*32+31] = sig[64]

	return hexutil.Encode(raw), nil
}

func resultWordBytes() []byte {
	word := make([]byte, 32)
	word[31] = 1

	return word
}

func uint64Bytes(n uint64) []byte {
	var word [8]byte
	binary.BigEndian.PutUint64(word[:], n)

	return word[:]
}
