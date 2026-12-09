package erc4337

import (
	"bytes"
	"errors"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// go test -run '^$' -fuzz '^FuzzPackUnpackRoundTrips$' -fuzztime=10s ./standards/erc4337
func FuzzPackUnpackRoundTrips(f *testing.F) {
	f.Add([]byte{0x70}, []byte{0x07}, []byte{0x13}, []byte{0x5f}, []byte{0xb6}, uint64(80000), uint64(150000), uint64(55000), uint64(30000000000), uint64(1000000000), []byte{0x90}, uint64(100000), uint64(50000), []byte{0xde}, []byte{0x12}, false)
	f.Add([]byte{0x70}, []byte{}, []byte{}, []byte{}, []byte{}, uint64(0), uint64(0), uint64(0), uint64(0), uint64(0), []byte{}, uint64(0), uint64(0), []byte{}, []byte{}, true)
	f.Add(bytes.Repeat([]byte{0xff}, 20), bytes.Repeat([]byte{0xff}, 32), bytes.Repeat([]byte{0xff}, 20), []byte{0xc0, 0xff, 0xee}, []byte{}, ^uint64(0), ^uint64(0), ^uint64(0), ^uint64(0), ^uint64(0), bytes.Repeat([]byte{0xff}, 20), ^uint64(0), ^uint64(0), []byte{}, bytes.Repeat([]byte{0xab}, 65), true)
	f.Fuzz(func(t *testing.T, senderBytes, nonceBytes, factoryBytes, factoryData, callData []byte, callGas, verificationGas, preVerificationGas, maxFee, priorityFee uint64, paymasterBytes []byte, paymasterVerificationGas, paymasterPostOpGas uint64, paymasterData, signature []byte, eip7702 bool) {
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
		u := &UserOperation{
			Sender:               types.NewAddressFromBytes(append(make([]byte, 20-len(senderBytes)), senderBytes...)),
			Nonce:                new(big.Int).SetBytes(nonceBytes),
			CallData:             callData,
			CallGasLimit:         new(big.Int).SetUint64(callGas),
			VerificationGasLimit: new(big.Int).SetUint64(verificationGas),
			PreVerificationGas:   new(big.Int).SetUint64(preVerificationGas),
			MaxFeePerGas:         new(big.Int).SetUint64(maxFee),
			MaxPriorityFeePerGas: new(big.Int).SetUint64(priorityFee),
			Signature:            signature,
		}
		if eip7702 {
			u.Factory, u.FactoryData = EIP7702Marker.Copy(), factoryData
		}
		if !eip7702 && len(factoryBytes) != 0 {
			u.Factory, u.FactoryData = types.NewAddressFromBytes(append(make([]byte, 20-len(factoryBytes)), factoryBytes...)), factoryData
		}
		if len(paymasterBytes) != 0 {
			u.Paymaster = types.NewAddressFromBytes(append(make([]byte, 20-len(paymasterBytes)), paymasterBytes...))
			u.PaymasterVerificationGasLimit = new(big.Int).SetUint64(paymasterVerificationGas)
			u.PaymasterPostOpGasLimit = new(big.Int).SetUint64(paymasterPostOpGas)
			u.PaymasterData = paymasterData
		}
		if u.Validate() != nil {
			return
		}

		p, err := u.Pack()
		require.NoError(t, err)
		require.Equal(t, len(callData), len(p.CallData))
		require.Equal(t, u.IsEIP7702(), bytes.HasPrefix(p.InitCode, EIP7702Marker.Bytes()))
		require.True(t, u.Factory == nil || len(p.InitCode) == 20+len(u.FactoryData))
		require.True(t, u.Paymaster == nil || len(p.PaymasterAndData) == PaymasterDataOffset+len(u.PaymasterData))

		got, err := p.Unpack()
		require.NoError(t, err)
		again, err := got.Pack()
		require.NoError(t, err)
		require.Equal(t, p.Sender.String(), again.Sender.String())
		require.Equal(t, 0, p.Nonce.Cmp(again.Nonce))
		require.Equal(t, p.InitCode, again.InitCode)
		require.True(t, bytes.Equal(p.CallData, again.CallData))
		require.Equal(t, p.AccountGasLimits, again.AccountGasLimits)
		require.Equal(t, 0, p.PreVerificationGas.Cmp(again.PreVerificationGas))
		require.Equal(t, p.GasFees, again.GasFees)
		require.Equal(t, p.PaymasterAndData, again.PaymasterAndData)
		require.True(t, bytes.Equal(p.Signature, again.Signature))

		delegate := types.MustNewAddressFromHex("0x4Cd241E8d1510e30b2076397afc7508Ae59C66c9")
		digest, err := u.HashV08(DefaultEntryPointV08, big.NewInt(11155111), delegate)
		require.NoError(t, err)
		unpacked, err := got.HashV08(DefaultEntryPointV08, big.NewInt(11155111), delegate)
		require.NoError(t, err)
		require.True(t, digest.Equal(unpacked))
		got.Signature = append(got.Signature, 0x01)
		unsigned, err := got.HashV08(DefaultEntryPointV08, big.NewInt(11155111), delegate)
		require.NoError(t, err)
		require.True(t, digest.Equal(unsigned))
	})
}

// go test -run '^$' -fuzz '^FuzzUnpackArbitraryFields$' -fuzztime=10s ./standards/erc4337
func FuzzUnpackArbitraryFields(f *testing.F) {
	f.Add([]byte{0x77, 0x02}, make([]byte, 52), make([]byte, 32), make([]byte, 32))
	f.Add(append([]byte{0x77, 0x02}, make([]byte, 21)...), append(bytes.Repeat([]byte{0x90}, 20), make([]byte, 33)...), bytes.Repeat([]byte{0xff}, 32), make([]byte, 32))
	f.Add([]byte{0x77}, make([]byte, 51), []byte{}, []byte{})
	f.Fuzz(func(t *testing.T, initCode, paymasterAndData, accountGasLimits, gasFees []byte) {
		p := &PackedUserOperation{
			Sender:             types.MustNewAddressFromHex("0x70997970C51812dc3A010C7d01b50e0d17dc79C8"),
			Nonce:              big.NewInt(0),
			InitCode:           initCode,
			PreVerificationGas: big.NewInt(0),
			PaymasterAndData:   paymasterAndData,
		}
		copy(p.AccountGasLimits[:], accountGasLimits)
		copy(p.GasFees[:], gasFees)

		u, err := p.Unpack()
		if err != nil {
			require.Nil(t, u)
			return
		}

		again, err := u.Pack()
		require.NoError(t, err)
		require.Equal(t, p.AccountGasLimits, again.AccountGasLimits)
		require.Equal(t, p.GasFees, again.GasFees)
		require.True(t, bytes.Equal(p.PaymasterAndData, again.PaymasterAndData))
		require.True(t, len(initCode) >= 20 && bytes.Equal(initCode, again.InitCode) || len(initCode) < 20 && (len(initCode) == 0 || u.IsEIP7702()))
	})
}

// go test -run '^$' -fuzz '^FuzzDecodeErrorNeverPanics$' -fuzztime=10s ./standards/erc4337
func FuzzDecodeErrorNeverPanics(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{0x22, 0x02, 0x66, 0xb6})
	f.Add([]byte{0x65, 0xc8, 0xfd, 0x4d, 0x00})
	f.Add([]byte{0x08, 0xc3, 0x79, 0xa0})
	f.Add([]byte{0x3e, 0xe5, 0xae, 0xb5})
	f.Add(append([]byte{0x22, 0x02, 0x66, 0xb6}, make([]byte, 96)...))
	f.Fuzz(func(t *testing.T, data []byte) {
		err := DecodeError(data)
		require.Error(t, err)

		failed, decodeErr := DecodeFailedOp(data)
		if decodeErr == nil {
			require.ErrorIs(t, err, ErrFailedOp)
			require.NotNil(t, failed.OpIndex)
			require.True(t, failed.OpIndex.Sign() >= 0)
		}
		if decodeErr != nil {
			require.Nil(t, failed)
		}
		if errors.Is(err, ErrFailedOp) {
			require.NoError(t, decodeErr)
		}

		sender, senderErr := DecodeSenderAddressResult(data)
		require.True(t, senderErr == nil && sender != nil || senderErr != nil && sender == nil)
		result, resultErr := DecodeDelegateAndRevertResult(data)
		require.True(t, resultErr == nil && result != nil || resultErr != nil && result == nil)
	})
}

// go test -run '^$' -fuzz '^FuzzHandleOpsRoundTrips$' -fuzztime=10s ./standards/erc4337
func FuzzHandleOpsRoundTrips(f *testing.F) {
	f.Add(uint8(1), []byte{0x70}, []byte{0x07}, []byte{0xb6, 0x1d}, uint64(80000), []byte{0x12, 0x34}, []byte{0x3c})
	f.Add(uint8(3), bytes.Repeat([]byte{0xff}, 20), bytes.Repeat([]byte{0xff}, 32), []byte{}, ^uint64(0), bytes.Repeat([]byte{0xab}, 65), []byte{})
	f.Fuzz(func(t *testing.T, count uint8, senderBytes, nonceBytes, callData []byte, gas uint64, signature, beneficiaryBytes []byte) {
		if len(senderBytes) > 20 {
			senderBytes = senderBytes[:20]
		}
		if len(nonceBytes) > 32 {
			nonceBytes = nonceBytes[:32]
		}
		if len(beneficiaryBytes) > 20 {
			beneficiaryBytes = beneficiaryBytes[:20]
		}
		n := int(count%4) + 1
		ops := make([]UserOperation, n)
		for i := range ops {
			ops[i] = UserOperation{
				Sender:               types.NewAddressFromBytes(append(make([]byte, 20-len(senderBytes)), senderBytes...)),
				Nonce:                new(big.Int).Add(new(big.Int).SetBytes(nonceBytes), big.NewInt(int64(i))),
				CallData:             callData,
				CallGasLimit:         new(big.Int).SetUint64(gas),
				VerificationGasLimit: new(big.Int).SetUint64(gas / 2),
				PreVerificationGas:   new(big.Int).SetUint64(gas / 3),
				MaxFeePerGas:         new(big.Int).SetUint64(gas / 5),
				MaxPriorityFeePerGas: new(big.Int).SetUint64(gas / 7),
				Signature:            signature,
			}
		}
		beneficiary := types.NewAddressFromBytes(append(make([]byte, 20-len(beneficiaryBytes)), beneficiaryBytes...))

		calldata, err := EncodeHandleOps(ops, beneficiary)
		if err != nil {
			require.Nil(t, calldata)
			return
		}
		packed, gotBeneficiary, err := DecodeHandleOps(calldata)
		require.NoError(t, err)
		require.True(t, beneficiary.Equal(gotBeneficiary))
		require.Len(t, packed, n)

		unpacked := make([]UserOperation, n)
		for i := range packed {
			want, err := ops[i].Pack()
			require.NoError(t, err)
			require.True(t, want.Sender.Equal(packed[i].Sender))
			require.Zero(t, want.Nonce.Cmp(packed[i].Nonce))
			require.Equal(t, want.AccountGasLimits, packed[i].AccountGasLimits)
			require.Equal(t, want.GasFees, packed[i].GasFees)
			require.True(t, bytes.Equal(want.CallData, packed[i].CallData))
			require.True(t, bytes.Equal(want.Signature, packed[i].Signature))
			got, err := packed[i].Unpack()
			require.NoError(t, err)
			unpacked[i] = *got
		}
		again, err := EncodeHandleOps(unpacked, beneficiary)
		require.NoError(t, err)
		require.Equal(t, calldata, again)
	})
}
