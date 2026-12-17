package erc7769

import (
	"bytes"
	"encoding/json/v2"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc4337"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// go test -run '^$' -fuzz '^FuzzUserOperationJSONRoundTrip$' -fuzztime=10s ./standards/erc7769
func FuzzUserOperationJSONRoundTrip(f *testing.F) {
	f.Add([]byte{0x70}, []byte{0x07}, []byte{0x13}, []byte{0x5f}, []byte{0xb6}, uint64(80000), uint64(150000), uint64(55000), uint64(30000000000), uint64(1000000000), []byte{0x88}, uint64(100000), uint64(50000), []byte{0xde}, []byte{0x12}, false, true, uint64(11155111), uint64(7), []byte{0x01}, []byte{0x02}, true)
	f.Add([]byte{0x70}, []byte{}, []byte{}, []byte{}, []byte{}, uint64(0), uint64(0), uint64(0), uint64(0), uint64(0), []byte{}, uint64(0), uint64(0), []byte{}, []byte{}, true, false, uint64(0), uint64(0), []byte{}, []byte{}, false)
	f.Add(bytes.Repeat([]byte{0xff}, 20), bytes.Repeat([]byte{0xff}, 32), bytes.Repeat([]byte{0xff}, 20), []byte{0xc0, 0xff, 0xee}, []byte{}, ^uint64(0), ^uint64(0), ^uint64(0), ^uint64(0), ^uint64(0), bytes.Repeat([]byte{0xff}, 20), ^uint64(0), ^uint64(0), []byte{}, bytes.Repeat([]byte{0xab}, 65), false, true, ^uint64(0), ^uint64(0), bytes.Repeat([]byte{0xff}, 32), bytes.Repeat([]byte{0x7f}, 32), true)
	f.Fuzz(func(t *testing.T, senderBytes, nonceBytes, factoryBytes, factoryData, callData []byte, callGas, verificationGas, preVerificationGas, maxFee, priorityFee uint64, paymasterBytes []byte, paymasterVerificationGas, paymasterPostOpGas uint64, paymasterData, signature []byte, dropGas, withAuth bool, authChainID, authNonce uint64, r, s []byte, yParity bool) {
		if len(senderBytes) > 20 {
			senderBytes = senderBytes[:20]
		}
		if len(nonceBytes) > 32 {
			nonceBytes = nonceBytes[:32]
		}
		if len(factoryBytes) > 20 {
			factoryBytes = factoryBytes[:20]
		}
		if len(paymasterBytes) > 20 {
			paymasterBytes = paymasterBytes[:20]
		}
		if len(r) > 32 {
			r = r[:32]
		}
		if len(s) > 32 {
			s = s[:32]
		}
		op := &erc4337.UserOperation{
			Sender:    types.NewAddressFromBytes(append(make([]byte, 20-len(senderBytes)), senderBytes...)),
			Nonce:     new(big.Int).SetBytes(nonceBytes),
			CallData:  callData,
			Signature: signature,
		}
		if !dropGas {
			op.CallGasLimit = new(big.Int).SetUint64(callGas)
			op.VerificationGasLimit = new(big.Int).SetUint64(verificationGas)
			op.PreVerificationGas = new(big.Int).SetUint64(preVerificationGas)
			op.MaxFeePerGas = new(big.Int).SetUint64(maxFee)
			op.MaxPriorityFeePerGas = new(big.Int).SetUint64(priorityFee)
		}
		if len(factoryBytes) != 0 {
			op.Factory, op.FactoryData = types.NewAddressFromBytes(append(make([]byte, 20-len(factoryBytes)), factoryBytes...)), factoryData
		}
		if len(paymasterBytes) != 0 {
			op.Paymaster, op.PaymasterData = types.NewAddressFromBytes(append(make([]byte, 20-len(paymasterBytes)), paymasterBytes...)), paymasterData
			if !dropGas {
				op.PaymasterVerificationGasLimit = new(big.Int).SetUint64(paymasterVerificationGas)
				op.PaymasterPostOpGasLimit = new(big.Int).SetUint64(paymasterPostOpGas)
			}
		}
		var auth *core.Authorization
		if withAuth {
			auth = core.NewAuthorization(new(big.Int).SetUint64(authChainID), types.NewAddressFromBytes(append(make([]byte, 20-len(factoryBytes)), factoryBytes...)), authNonce)
			sigBytes := make([]byte, types.SignatureLength)
			copy(sigBytes[32-len(r):32], r)
			copy(sigBytes[64-len(s):64], s)
			if yParity {
				sigBytes[64] = 1
			}
			if sig, err := types.NewSignatureFromBytes(sigBytes); err == nil {
				auth.Signature = sig
			}
		}

		encoded, err := newUserOperationJSON(op, auth, false)
		require.NoError(t, err)
		wire, err := json.Marshal(encoded)
		require.NoError(t, err)
		var decoded userOperationJSON
		require.NoError(t, json.Unmarshal(wire, &decoded))
		gotOp, gotAuth, err := decoded.userOperation()
		require.NoError(t, err)
		reencoded, err := newUserOperationJSON(gotOp, gotAuth, false)
		require.NoError(t, err)
		require.Equal(t, encoded, reencoded)

		require.True(t, op.Sender.Equal(gotOp.Sender))
		require.Zero(t, op.Nonce.Cmp(gotOp.Nonce))
		require.Equal(t, op.Factory == nil, gotOp.Factory == nil)
		require.Equal(t, op.Paymaster == nil, gotOp.Paymaster == nil)
		require.Equal(t, op.CallGasLimit == nil, gotOp.CallGasLimit == nil)
		require.True(t, bytes.Equal(op.CallData, gotOp.CallData))
		require.True(t, bytes.Equal(op.Signature, gotOp.Signature))
		require.Equal(t, auth == nil, gotAuth == nil)
		if auth != nil {
			require.Equal(t, auth.Signature == nil, gotAuth.Signature == nil)
			if auth.Signature != nil {
				require.Equal(t, auth.Signature.Bytes(), gotAuth.Signature.Bytes())
			}
		}
	})
}

// go test -run '^$' -fuzz '^FuzzBundlerResponsesNeverPanic$' -fuzztime=10s ./standards/erc7769
func FuzzBundlerResponsesNeverPanic(f *testing.F) {
	f.Add([]byte(`{"userOperation":{"sender":"0x70997970c51812dc3a010c7d01b50e0d17dc79c8","nonce":"0x1","callData":"0x","signature":"0x","eip7702Auth":{"chainId":"0x1","address":"0x4cd241e8d1510e30b2076397afc7508ae59c66c9","nonce":"0x0","yParity":"0x1","r":"0x1","s":"0x2"}},"entryPoint":"0x4337084d9e255ff0702461cf8895ce9e3b5ff108","blockNumber":"0x1","blockHash":"0x4d7b6e388fd8f308af00129bbf24b290504b1497ea8ea3983bd9c64b20d18f70","transactionHash":"0xff36dc7282af0aa1e52acac363f989fb1492726cf678f717d5cc191d095fbf11"}`))
	f.Add([]byte(`{"userOpHash":"0x52ea405e2c022cf590b47bf11ddd3b25c330f452142e17e9a5d3505f76fb9de9","entryPoint":"0x4337084d9e255ff0702461cf8895ce9e3b5ff108","sender":"0x70997970c51812dc3a010c7d01b50e0d17dc79c8","nonce":"0x1","paymaster":"0x0000000000000000000000000000000000000000","actualGasCost":"0x1","actualGasUsed":"0x1","success":true,"reason":"0x","logs":[{"address":"0x4337084d9e255ff0702461cf8895ce9e3b5ff108","topics":[],"data":"0x","blockNumber":"0x1","transactionHash":"0xff36dc7282af0aa1e52acac363f989fb1492726cf678f717d5cc191d095fbf11","logIndex":"0x0"}],"receipt":{"transactionHash":"0xff36dc7282af0aa1e52acac363f989fb1492726cf678f717d5cc191d095fbf11","blockHash":"0x4d7b6e388fd8f308af00129bbf24b290504b1497ea8ea3983bd9c64b20d18f70","blockNumber":"0x1","status":"0x1","gasUsed":"0x1"}}`))
	f.Add([]byte(`{"preVerificationGas":"0x1","verificationGasLimit":"0x2","callGasLimit":"0x3","paymasterVerificationGasLimit":"0x4"}`))
	f.Add([]byte(`{"sender":"0x01","eip7702Auth":{"yParity":"0xff","r":"0x` + string(bytes.Repeat([]byte("f"), 70)) + `"}}`))
	f.Fuzz(func(t *testing.T, data []byte) {
		var byHash userOperationByHashJSON
		if json.Unmarshal(data, &byHash) == nil {
			_, _, _ = byHash.userOperation()
			if byHash.UserOperation != nil {
				_, _, _ = byHash.UserOperation.userOperation()
			}
		}
		var receipt userOperationReceiptJSON
		if json.Unmarshal(data, &receipt) == nil {
			_, _ = receipt.userOperationReceipt()
		}
		var estimate gasEstimateJSON
		_ = json.Unmarshal(data, &estimate)
	})
}

// go test -run '^$' -fuzz '^FuzzPaymasterDataJSONRoundTrip$' -fuzztime=10s ./standards/erc7769
func FuzzPaymasterDataJSONRoundTrip(f *testing.F) {
	f.Add([]byte{0x11, 0x22}, bytes.Repeat([]byte{0x55}, 65), true)
	f.Add([]byte{}, []byte{}, false)
	f.Add([]byte{0x11, 0x00, 0x00, 0x22, 0xe3, 0x25, 0xa2, 0x97, 0x43, 0x96, 0x56}, []byte{}, true)
	f.Add([]byte{0x11, 0x55, 0x00, 0x01, 0x22, 0xe3, 0x25, 0xa2, 0x97, 0x43, 0x96, 0x56}, []byte{0x66}, true)
	f.Fuzz(func(t *testing.T, data, sig []byte, withGas bool) {
		if len(sig) > 1024 {
			sig = sig[:1024]
		}
		op := &erc4337.UserOperation{
			Sender:               types.MustNewAddressFromHex("0x70997970C51812dc3A010C7d01b50e0d17dc79C8"),
			Nonce:                big.NewInt(1),
			CallGasLimit:         big.NewInt(1),
			VerificationGasLimit: big.NewInt(1),
			PreVerificationGas:   big.NewInt(1),
			MaxFeePerGas:         big.NewInt(1),
			MaxPriorityFeePerGas: big.NewInt(1),
			Paymaster:            types.MustNewAddressFromHex("0x4444444444444444444444444444444444444444"),
			PaymasterData:        data,
			PaymasterSignature:   sig,
		}
		if withGas {
			op.PaymasterVerificationGasLimit, op.PaymasterPostOpGasLimit = big.NewInt(2), big.NewInt(3)
		}
		encoded, err := newUserOperationJSON(op, nil, false)
		require.NoError(t, err)
		require.Equal(t, withGas, encoded.PaymasterVerificationGasLimit != "")
		wire, err := encoding.Hex.Decode(encoded.PaymasterData)
		require.NoError(t, err)
		require.Equal(t, op.EncodePaymasterData(), wire)

		got, _, err := encoded.userOperation()
		require.NoError(t, err)
		reencoded, err := newUserOperationJSON(got, nil, false)
		require.NoError(t, err)
		require.Equal(t, encoded.PaymasterData, reencoded.PaymasterData)
		if withGas && op.Validate() == nil {
			packed, err := op.Pack()
			require.NoError(t, err)
			require.Equal(t, packed.PaymasterAndData[erc4337.PaymasterDataOffset:], wire)
		}
	})
}
