package validatorsign

import (
	"encoding/binary"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/stretchr/testify/require"
)

func TestPackVerifyDataMatchesRollupManagerLayout(t *testing.T) {
	in := VerifyData{
		Caller:           common.HexToAddress("0x1000000000000000000000000000000000000001"),
		OldStateRoot:     common.HexToHash("0x11"),
		OldAccInputHash:  common.HexToHash("0x22"),
		InitNumBatch:     4,
		ChainID:          44005,
		ForkID:           12,
		NewStateRoot:     common.HexToHash("0x33"),
		NewAccInputHash:  common.HexToHash("0x44"),
		NewLocalExitRoot: common.HexToHash("0x55"),
		FinalNewBatch:    7,
	}

	raw := PackVerifyData(in)
	require.Len(t, raw, VerifyDataLen)
	require.Equal(t, in.Caller.Bytes(), raw[0:20])
	require.Equal(t, in.OldStateRoot.Bytes(), raw[20:52])
	require.Equal(t, in.OldAccInputHash.Bytes(), raw[52:84])
	require.Equal(t, uint64(4), binary.BigEndian.Uint64(raw[84:92]))
	require.Equal(t, uint64(44005), binary.BigEndian.Uint64(raw[92:100]))
	require.Equal(t, uint64(12), binary.BigEndian.Uint64(raw[100:108]))
	require.Equal(t, in.NewStateRoot.Bytes(), raw[108:140])
	require.Equal(t, in.NewAccInputHash.Bytes(), raw[140:172])
	require.Equal(t, in.NewLocalExitRoot.Bytes(), raw[172:204])
	require.Equal(t, uint64(7), binary.BigEndian.Uint64(raw[204:212]))
}

func TestEncodeQdayProofRecoversAggregator(t *testing.T) {
	key, err := crypto.GenerateKey()
	require.NoError(t, err)
	signer := crypto.PubkeyToAddress(key.PublicKey)
	verifyData := PackVerifyData(VerifyData{
		Caller:           signer,
		OldStateRoot:     common.HexToHash("0x11"),
		OldAccInputHash:  common.HexToHash("0x22"),
		InitNumBatch:     4,
		ChainID:          44005,
		ForkID:           12,
		NewStateRoot:     common.HexToHash("0x33"),
		NewAccInputHash:  common.HexToHash("0x44"),
		NewLocalExitRoot: common.HexToHash("0x55"),
		FinalNewBatch:    7,
	})

	encoded, err := EncodeQdayProof(verifyData, key)
	require.NoError(t, err)
	raw, err := hexutil.Decode(encoded)
	require.NoError(t, err)
	require.Len(t, raw, ProofWords*32)
	require.Equal(t, verifyData, raw[:VerifyDataLen])
	require.Equal(t, make([]byte, 12), raw[VerifyDataLen:7*32])
	require.Equal(t, byte(1), raw[7*32+31])
	require.Equal(t, make([]byte, 13*32), raw[11*32:])

	v := raw[10*32+31]
	require.True(t, v == 27 || v == 28)
	sig := make([]byte, 65)
	copy(sig[:32], raw[8*32:9*32])
	copy(sig[32:64], raw[9*32:10*32])
	sig[64] = v - 27

	hash, err := QdaySignedHash(verifyData)
	require.NoError(t, err)
	pub, err := crypto.SigToPub(hash, sig)
	require.NoError(t, err)
	require.Equal(t, signer, crypto.PubkeyToAddress(*pub))
}

func TestEncodeQdayProofRejectsBadInput(t *testing.T) {
	key, err := crypto.GenerateKey()
	require.NoError(t, err)

	_, err = EncodeQdayProof(make([]byte, VerifyDataLen), nil)
	require.Error(t, err)

	_, err = EncodeQdayProof(make([]byte, 10), key)
	require.Error(t, err)
}
