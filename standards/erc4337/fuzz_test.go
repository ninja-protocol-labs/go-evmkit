package erc4337

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc7821"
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
			u.Factory, u.FactoryData = EIP7702Marker(), factoryData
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
		require.Equal(t, u.IsEIP7702(), bytes.HasPrefix(p.InitCode, EIP7702Marker().Bytes()))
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
		digest, err := u.HashV08(DefaultEntryPointV08(), big.NewInt(11155111), delegate)
		require.NoError(t, err)
		unpacked, err := got.HashV08(DefaultEntryPointV08(), big.NewInt(11155111), delegate)
		require.NoError(t, err)
		require.True(t, digest.Equal(unpacked))
		got.Signature = append(got.Signature, 0x01)
		unsigned, err := got.HashV08(DefaultEntryPointV08(), big.NewInt(11155111), delegate)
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

// go test -run '^$' -fuzz '^FuzzSimulateResultsRoundTrip$' -fuzztime=10s ./standards/erc4337
func FuzzSimulateResultsRoundTrip(f *testing.F) {
	f.Add(uint64(216736), uint64(580000000000000), []byte{0x01}, []byte{0xc0, 0xff, 0xee}, uint64(1000), uint64(86400), []byte{0x90}, true, []byte{0x08, 0xc3, 0x79, 0xa0})
	f.Add(uint64(0), uint64(0), []byte{}, []byte{}, uint64(0), uint64(0), []byte{}, false, []byte{})
	f.Add(^uint64(0), ^uint64(0), bytes.Repeat([]byte{0xff}, 32), bytes.Repeat([]byte{0xab}, 100), ^uint64(0), ^uint64(0), bytes.Repeat([]byte{0xff}, 20), true, bytes.Repeat([]byte{0x00}, 64))
	f.Fuzz(func(t *testing.T, preOpGas, prefund uint64, validationData, paymasterContext []byte, stake, delay uint64, aggregatorBytes []byte, targetSuccess bool, raw []byte) {
		if len(validationData) > 32 {
			validationData = validationData[:32]
		}
		if len(aggregatorBytes) > 20 {
			aggregatorBytes = aggregatorBytes[:20]
		}
		vd := new(big.Int).SetBytes(validationData)
		aggregator := types.NewAddressFromBytes(aggregatorBytes)
		stakeInfo := []any{new(big.Int).SetUint64(stake), new(big.Int).SetUint64(delay)}

		data, err := abi.Pack(abi.NewTypes(validationResultType), []any{
			[]any{new(big.Int).SetUint64(preOpGas), new(big.Int).SetUint64(prefund), vd, new(big.Int).Rsh(vd, 1), paymasterContext},
			stakeInfo, stakeInfo, stakeInfo,
			[]any{aggregator, stakeInfo},
		})
		require.NoError(t, err)
		validation, err := DecodeSimulateValidation(data)
		require.NoError(t, err)
		require.Equal(t, preOpGas, validation.ReturnInfo.PreOpGas.Uint64())
		require.Equal(t, prefund, validation.ReturnInfo.Prefund.Uint64())
		require.Zero(t, vd.Cmp(validation.ReturnInfo.AccountValidationData))
		require.Zero(t, new(big.Int).Rsh(vd, 1).Cmp(validation.ReturnInfo.PaymasterValidationData))
		require.True(t, bytes.Equal(paymasterContext, validation.ReturnInfo.PaymasterContext))
		for _, info := range []*StakeInfo{validation.SenderInfo, validation.FactoryInfo, validation.PaymasterInfo, validation.AggregatorInfo.StakeInfo} {
			require.Equal(t, stake, info.Stake.Uint64())
			require.Equal(t, delay, info.UnstakeDelaySec.Uint64())
		}
		require.True(t, aggregator.Equal(validation.AggregatorInfo.Aggregator))

		data, err = abi.Pack(abi.NewTypes(executionResultType), []any{new(big.Int).SetUint64(preOpGas), new(big.Int).SetUint64(prefund), vd, new(big.Int), targetSuccess, raw})
		require.NoError(t, err)
		execution, err := DecodeSimulateHandleOp(data)
		require.NoError(t, err)
		require.Equal(t, preOpGas, execution.PreOpGas.Uint64())
		require.Equal(t, prefund, execution.Paid.Uint64())
		require.Zero(t, vd.Cmp(execution.AccountValidationData))
		require.Equal(t, targetSuccess, execution.TargetSuccess)
		require.True(t, bytes.Equal(raw, execution.TargetResult))

		arbitrary, err := DecodeSimulateValidation(raw)
		require.True(t, err == nil && arbitrary != nil || err != nil && arbitrary == nil)
		arbitraryExecution, err := DecodeSimulateHandleOp(raw)
		require.True(t, err == nil && arbitraryExecution != nil || err != nil && arbitraryExecution == nil)
	})
}

// go test -run '^$' -fuzz '^FuzzParseValidationDataRepacks$' -fuzztime=10s ./standards/erc4337
func FuzzParseValidationDataRepacks(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{0x01})
	f.Add(bytes.Repeat([]byte{0xff}, 32))
	f.Add(append([]byte{0x00, 0x00, 0x65, 0x92, 0x00, 0x80, 0x00, 0x00, 0x69, 0x55, 0xb9, 0x00}, bytes.Repeat([]byte{0x90}, 20)...))
	f.Fuzz(func(t *testing.T, word []byte) {
		if len(word) > 32 {
			word = word[:32]
		}
		value := new(big.Int).SetBytes(word)
		got, err := ParseValidationData(value)
		require.NoError(t, err)
		require.LessOrEqual(t, got.ValidAfter, uint64(MaxValidUntil))
		require.LessOrEqual(t, got.ValidUntil, uint64(MaxValidUntil))
		require.NotZero(t, got.ValidUntil)

		padded := value.FillBytes(make([]byte, 32))
		require.True(t, bytes.Equal(padded[12:], got.Aggregator.Bytes()))
		require.Equal(t, new(big.Int).SetBytes(padded[:6]).Uint64(), got.ValidAfter)
		until := new(big.Int).SetBytes(padded[6:12]).Uint64()
		if until == 0 {
			until = MaxValidUntil
		}
		require.Equal(t, until, got.ValidUntil)
		require.Equal(t, new(big.Int).SetBytes(padded[12:]).Cmp(big.NewInt(1)) == 0, got.SigFailed())
	})
}

// go test -run '^$' -fuzz '^FuzzEstimatePreVerificationGasBounds$' -fuzztime=10s ./standards/erc4337
func FuzzEstimatePreVerificationGasBounds(f *testing.F) {
	f.Add([]byte{0xb6, 0x1d, 0x27, 0xf6}, bytes.Repeat([]byte{0x11}, 65), uint64(149395), uint64(4005), uint64(0), true, true, uint8(1))
	f.Add([]byte{0x8d, 0xd7, 0x71, 0x2f, 0x01}, []byte{}, uint64(0), uint64(0), uint64(100000), false, false, uint8(3))
	f.Add(bytes.Repeat([]byte{0x00}, 1000), bytes.Repeat([]byte{0xff}, 200), uint64(1)<<40, uint64(1)<<40, uint64(1)<<30, true, false, uint8(255))
	f.Fuzz(func(t *testing.T, callData, signature []byte, verificationGas, callGas, used uint64, eip7623, paymaster bool, bundleSize uint8) {
		if bundleSize == 0 {
			bundleSize = 1
		}
		verificationGas %= 1 << 48
		callGas %= 1 << 48
		used %= 1 << 48
		op := &UserOperation{
			Sender:               types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111"),
			Nonce:                big.NewInt(0),
			CallData:             callData,
			CallGasLimit:         new(big.Int).SetUint64(callGas),
			VerificationGasLimit: new(big.Int).SetUint64(verificationGas),
			PreVerificationGas:   big.NewInt(21000),
			MaxFeePerGas:         big.NewInt(2),
			MaxPriorityFeePerGas: big.NewInt(1),
			Signature:            signature,
		}
		if paymaster {
			op.Paymaster = types.MustNewAddressFromHex("0x4444444444444444444444444444444444444444")
			op.PaymasterVerificationGasLimit = big.NewInt(50000)
			op.PaymasterPostOpGasLimit = big.NewInt(30000)
		}
		cfg := *DefaultPreVerificationGasConfig()
		cfg.UseEIP7623 = eip7623
		cfg.ExpectedBundleSize = uint64(bundleSize)

		without, err := EstimatePreVerificationGas(op, &cfg, used, false)
		require.NoError(t, err)
		with, err := EstimatePreVerificationGas(op, &cfg, used, true)
		require.NoError(t, err)
		require.Positive(t, without.Sign())
		require.GreaterOrEqual(t, with.Cmp(without), 0)
		require.LessOrEqual(t, new(big.Int).Sub(with, without).Uint64(), cfg.EIP7702AuthGas)
		require.GreaterOrEqual(t, without.Uint64(), cfg.TransactionGasStipend/cfg.ExpectedBundleSize)

		again, err := EstimatePreVerificationGas(op, &cfg, used, false)
		require.NoError(t, err)
		require.Zero(t, without.Cmp(again))
	})
}

// go test -run '^$' -fuzz '^FuzzEstimatePreVerificationGasConfig$' -fuzztime=10s ./standards/erc4337
func FuzzEstimatePreVerificationGasConfig(f *testing.F) {
	f.Add(9.5, 8.2, uint64(4), uint64(10), uint64(4), uint64(1), uint64(0), true)
	f.Add(-1.0, 8.2, uint64(4), uint64(10), uint64(4), uint64(1), uint64(0), false)
	f.Add(math.NaN(), math.Inf(1), uint64(4), uint64(10), uint64(4), uint64(1), uint64(0), true)
	f.Add(math.MaxFloat64, 0.0, ^uint64(0), ^uint64(0), ^uint64(0), uint64(1), ^uint64(0), false)
	f.Fuzz(func(t *testing.T, wordOverhead, executeOverhead float64, standardCost, floorCost, perNonzero, bundleSize, used uint64, eip7623 bool) {
		cfg := *DefaultPreVerificationGasConfig()
		cfg.PerUserOpWordGasOverhead = wordOverhead
		cfg.ExecuteUserOpPerWordGasOverhead = executeOverhead
		cfg.StandardTokenGasCost = standardCost
		cfg.FloorPerTokenGasCost = floorCost
		cfg.TokensPerNonzeroByte = perNonzero
		cfg.ExpectedBundleSize = bundleSize
		cfg.UseEIP7623 = eip7623
		op := &UserOperation{
			Sender:               types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111"),
			Nonce:                big.NewInt(0),
			CallData:             []byte{0xb6, 0x1d, 0x27, 0xf6, 0x01},
			CallGasLimit:         big.NewInt(4005),
			VerificationGasLimit: big.NewInt(149395),
			PreVerificationGas:   big.NewInt(21000),
			MaxFeePerGas:         big.NewInt(2),
			MaxPriorityFeePerGas: big.NewInt(1),
		}

		got, err := EstimatePreVerificationGas(op, &cfg, used, false)
		invalid := bundleSize == 0 || wordOverhead < 0 || math.IsNaN(wordOverhead) || math.IsInf(wordOverhead, 0) || executeOverhead < 0 || math.IsNaN(executeOverhead) || math.IsInf(executeOverhead, 0)
		if err != nil {
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.Nil(t, got)
			return
		}
		require.False(t, invalid)
		require.GreaterOrEqual(t, got.Sign(), 0)
		require.True(t, got.IsUint64())
	})
}

// go test -run '^$' -fuzz '^FuzzWrappedRevertsRoundTrip$' -fuzztime=10s ./standards/erc4337
func FuzzWrappedRevertsRoundTrip(f *testing.F) {
	f.Add(uint64(1), []byte{0x08, 0xc3, 0x79, 0xa0}, []byte{})
	f.Add(uint64(0), []byte{}, []byte{0xad, 0x79, 0x54, 0xbc, 0x00})
	f.Add(uint64(1)<<63, bytes.Repeat([]byte{0xff}, 300), bytes.Repeat([]byte{0x00}, 64))
	f.Fuzz(func(t *testing.T, index uint64, reason, junk []byte) {
		executeArgs, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Bytes), new(big.Int).SetUint64(index), reason)
		require.NoError(t, err)
		executeSelector := errExecuteError.Selector()
		executeError := append(executeSelector[:], executeArgs...)
		gotIndex, gotReason, ok := DecodeExecuteError(executeError)
		require.True(t, ok)
		require.Equal(t, index, gotIndex.Uint64())
		require.True(t, bytes.Equal(reason, gotReason))

		packed, err := abi.Pack(abi.NewTypes(abi.Bytes), reason)
		require.NoError(t, err)
		postOpSelector := errPostOpReverted.Selector()
		postOp := append(postOpSelector[:], packed...)
		inner, ok := DecodePostOpReverted(postOp)
		require.True(t, ok)
		require.True(t, bytes.Equal(reason, inner))

		single, err := DecodeValidateUserOpSignature(packed)
		require.NoError(t, err)
		require.True(t, bytes.Equal(reason, single))
		aggregated, err := DecodeAggregateSignatures(packed)
		require.NoError(t, err)
		require.True(t, bytes.Equal(reason, aggregated))

		DecodeExecuteError(junk)
		DecodePostOpReverted(junk)
		_, _ = DecodeValidateUserOpSignature(junk)
		_, _ = DecodeAggregateSignatures(junk)
	})
}

// go test -run '^$' -fuzz '^FuzzPaymasterSignatureRoundTrips$' -fuzztime=10s ./standards/erc4337
func FuzzPaymasterSignatureRoundTrips(f *testing.F) {
	f.Add([]byte{0xab, 0xcd}, []byte{0x11, 0x22, 0x33, 0x44, 0x55})
	f.Add([]byte{}, []byte{})
	f.Add([]byte{0xab, 0xcd, 0x00, 0x00, 0x22, 0xe3, 0x25, 0xa2, 0x97, 0x43, 0x96, 0x56}, []byte{})
	f.Add([]byte{0xab, 0xcd, 0x00, 0x05, 0x22, 0xe3, 0x25, 0xa2, 0x97, 0x43, 0x96, 0x56}, []byte{})
	f.Add([]byte{0x22, 0xe3, 0x25, 0xa2, 0x97, 0x43, 0x96, 0x56}, bytes.Repeat([]byte{0xaa}, 65))
	f.Fuzz(func(t *testing.T, data, sig []byte) {
		if len(sig) > 1024 {
			sig = sig[:1024]
		}
		u := &UserOperation{
			Sender:                        types.MustNewAddressFromHex("0x70997970C51812dc3A010C7d01b50e0d17dc79C8"),
			Nonce:                         big.NewInt(7),
			CallGasLimit:                  big.NewInt(80000),
			VerificationGasLimit:          big.NewInt(150000),
			PreVerificationGas:            big.NewInt(55000),
			MaxFeePerGas:                  big.NewInt(30000000000),
			MaxPriorityFeePerGas:          big.NewInt(1000000000),
			Paymaster:                     types.MustNewAddressFromHex("0x4444444444444444444444444444444444444444"),
			PaymasterVerificationGasLimit: big.NewInt(50000),
			PaymasterPostOpGasLimit:       big.NewInt(30000),
			PaymasterData:                 data,
			PaymasterSignature:            sig,
		}
		if _, inner := DecodePaymasterData(data); len(sig) > 0 && inner != nil {
			require.ErrorIs(t, u.Validate(), bind.ErrInvalidRequest)
			return
		}
		require.NoError(t, u.Validate())
		p, err := u.Pack()
		require.NoError(t, err)
		want := PaymasterDataOffset + len(data)
		if len(sig) > 0 {
			want += len(sig) + PaymasterSuffixLength
		}
		require.Len(t, p.PaymasterAndData, want)

		got, err := p.Unpack()
		require.NoError(t, err)
		again, err := got.Pack()
		require.NoError(t, err)
		require.Equal(t, p.PaymasterAndData, again.PaymasterAndData)

		hash, err := u.HashV09(DefaultEntryPointV09(), big.NewInt(84532), nil)
		gotHash, gotErr := got.HashV09(DefaultEntryPointV09(), big.NewInt(84532), nil)
		require.Equal(t, err == nil, gotErr == nil)
		if len(sig) > 0 {
			require.NoError(t, err)
			u.PaymasterSignature = []byte{0x01}
			other, err := u.HashV09(DefaultEntryPointV09(), big.NewInt(84532), nil)
			require.NoError(t, err)
			require.True(t, hash.Equal(other))
		}
		if err == nil {
			require.True(t, hash.Equal(gotHash))
		}
		if err != nil {
			require.ErrorIs(t, err, ErrInvalidPaymasterSignatureLength)
		}
	})
}

// go test -run '^$' -fuzz '^FuzzEncodeAccountExecuteBatchRejectsMissingTargets$' -fuzztime=10s ./standards/erc4337
func FuzzEncodeAccountExecuteBatchRejectsMissingTargets(f *testing.F) {
	f.Add([]byte{0x01, 0x00, 0x01}, []byte{0x01, 0x02}, false)
	f.Add([]byte{}, []byte{}, false)
	f.Add([]byte{0x00}, []byte{0x00}, true)
	f.Add(bytes.Repeat([]byte{0x01}, 8), bytes.Repeat([]byte{0xff}, 40), true)
	f.Fuzz(func(t *testing.T, present, valueBytes []byte, negative bool) {
		if len(present) > 16 {
			present = present[:16]
		}
		if len(valueBytes) > 40 {
			valueBytes = valueBytes[:40]
		}
		calls := make([]erc7821.Call, len(present))
		want := -1
		for i := range present {
			value := new(big.Int).SetBytes(valueBytes)
			if negative && i == len(present)-1 {
				value.Neg(value)
			}
			if present[i]&1 == 1 {
				calls[i] = *erc7821.NewCall(types.NewAddressFromBytes([]byte{byte(i + 1)}), value, []byte{byte(i)})
			} else {
				calls[i] = *erc7821.NewCall(nil, value, nil)
			}
			if want < 0 && (calls[i].To == nil || value.Sign() < 0 || value.BitLen() > 256) {
				want = i
			}
		}

		data, err := EncodeAccountExecuteBatch(calls)
		if want >= 0 {
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.ErrorContains(t, err, fmt.Sprintf("calls[%d]: ", want))
			require.Nil(t, data)
			return
		}
		require.NoError(t, err)
		require.Equal(t, accountExecuteBatchFn.SelectorBytes(), data[:4])
	})
}
