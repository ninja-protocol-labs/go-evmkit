package erc3009

import (
	"context"
	"encoding/json/jsontext"
	"errors"
	"math/big"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// go test -run '^$' -fuzz '^FuzzHashesMatchSpecConstruction$' -fuzztime=10s ./standards/erc3009
func FuzzHashesMatchSpecConstruction(f *testing.F) {
	f.Add(make([]byte, 20), make([]byte, 20), make([]byte, 20), []byte{}, []byte{}, []byte{1}, make([]byte, 32), "USD Coin", "2", []byte{1})
	f.Add([]byte{0xde, 0xad}, []byte{0xff}, make([]byte, 40), make([]byte, 40), []byte{0xff, 0xff}, []byte{0xff, 0xff, 0xff}, []byte{0x01}, "", "", make([]byte, 40))

	f.Fuzz(func(t *testing.T, fromRaw, toRaw, contractRaw, valueRaw, validAfterRaw, validBeforeRaw, nonceRaw []byte, name, version string, chainIDRaw []byte) {
		if len(valueRaw) > 32 {
			valueRaw = valueRaw[len(valueRaw)-32:]
		}
		if len(validAfterRaw) > 31 {
			validAfterRaw = validAfterRaw[len(validAfterRaw)-31:]
		}
		if len(validBeforeRaw) > 32 {
			validBeforeRaw = validBeforeRaw[len(validBeforeRaw)-32:]
		}
		if len(chainIDRaw) > 32 {
			chainIDRaw = chainIDRaw[len(chainIDRaw)-32:]
		}
		from := types.NewAddressFromBytes(fromRaw)
		to := types.NewAddressFromBytes(toRaw)
		contract := types.NewAddressFromBytes(contractRaw)
		value := new(big.Int).SetBytes(valueRaw)
		validAfter := new(big.Int).SetBytes(validAfterRaw)
		validBefore := new(big.Int).SetBytes(validBeforeRaw)
		if validBefore.Cmp(validAfter) <= 0 {
			validBefore = new(big.Int).Add(validAfter, big.NewInt(1))
		}
		if name == "" {
			name = "x"
		}
		if version == "" {
			version = "1"
		}
		nonce := types.NewHashFromBytes(nonceRaw)
		chainID := new(big.Int).SetBytes(chainIDRaw)
		domain := eip712.NewDomain(name, version, chainID, contract, nil)

		domainWord, err := abi.Pack(abi.NewTypes(abi.Bytes32, abi.Bytes32, abi.Bytes32, abi.Uint256, abi.Address), core.Keccak256([]byte("EIP712Domain(string name,string version,uint256 chainId,address verifyingContract)")).Bytes(), core.Keccak256([]byte(name)).Bytes(), core.Keccak256([]byte(version)).Bytes(), chainID, contract)
		require.NoError(t, err)
		separator := core.Keccak256(domainWord)
		transferStruct, err := abi.Pack(abi.NewTypes(abi.Bytes32, abi.Address, abi.Address, abi.Uint256, abi.Uint256, abi.Uint256, abi.Bytes32), TransferWithAuthorizationTypehash().Bytes(), from, to, value, validAfter, validBefore, nonce.Bytes())
		require.NoError(t, err)
		receiveStruct, err := abi.Pack(abi.NewTypes(abi.Bytes32, abi.Address, abi.Address, abi.Uint256, abi.Uint256, abi.Uint256, abi.Bytes32), ReceiveWithAuthorizationTypehash().Bytes(), from, to, value, validAfter, validBefore, nonce.Bytes())
		require.NoError(t, err)
		cancelStruct, err := abi.Pack(abi.NewTypes(abi.Bytes32, abi.Address, abi.Bytes32), CancelAuthorizationTypehash().Bytes(), from, nonce.Bytes())
		require.NoError(t, err)

		gotTransfer, err := NewTransferWithAuthorization(from, to, value, validAfter, validBefore, nonce).Hash(domain)
		require.NoError(t, err)
		require.True(t, core.Keccak256(append(append([]byte{0x19, 0x01}, separator.Bytes()...), core.Keccak256(transferStruct).Bytes()...)).Equal(gotTransfer))
		gotReceive, err := NewReceiveWithAuthorization(from, to, value, validAfter, validBefore, nonce).Hash(domain)
		require.NoError(t, err)
		require.True(t, core.Keccak256(append(append([]byte{0x19, 0x01}, separator.Bytes()...), core.Keccak256(receiveStruct).Bytes()...)).Equal(gotReceive))
		gotCancel, err := NewCancelAuthorization(from, nonce).Hash(domain)
		require.NoError(t, err)
		require.True(t, core.Keccak256(append(append([]byte{0x19, 0x01}, separator.Bytes()...), core.Keccak256(cancelStruct).Bytes()...)).Equal(gotCancel))
		require.False(t, gotTransfer.Equal(gotReceive))
	})
}

// go test -run '^$' -fuzz '^FuzzSignRecoversAuthorizerThroughCalldata$' -fuzztime=10s ./standards/erc3009
func FuzzSignRecoversAuthorizerThroughCalldata(f *testing.F) {
	f.Add([]byte{0x0a, 0x11, 0xce}, make([]byte, 20), []byte{1}, []byte{}, []byte{1}, make([]byte, 32), uint64(1))
	f.Add(make([]byte, 33), []byte{0xff}, make([]byte, 33), []byte{0xff}, []byte{0xff, 0xff}, []byte{0x7f}, uint64(8453))

	f.Fuzz(func(t *testing.T, keyRaw, toRaw, valueRaw, validAfterRaw, validBeforeRaw, nonceRaw []byte, chainID uint64) {
		if len(keyRaw) > 32 {
			keyRaw = keyRaw[len(keyRaw)-32:]
		}
		if len(valueRaw) > 32 {
			valueRaw = valueRaw[len(valueRaw)-32:]
		}
		if len(validAfterRaw) > 31 {
			validAfterRaw = validAfterRaw[len(validAfterRaw)-31:]
		}
		if len(validBeforeRaw) > 32 {
			validBeforeRaw = validBeforeRaw[len(validBeforeRaw)-32:]
		}
		key, err := types.NewPrivateKeyFromBig(new(big.Int).SetBytes(keyRaw))
		if err != nil {
			t.Skip()
		}
		authorizer := core.PubkeyToAddress(key.PublicKey())
		to := types.NewAddressFromBytes(toRaw)
		value := new(big.Int).SetBytes(valueRaw)
		validAfter := new(big.Int).SetBytes(validAfterRaw)
		validBefore := new(big.Int).SetBytes(validBeforeRaw)
		if validBefore.Cmp(validAfter) <= 0 {
			validBefore = new(big.Int).Add(validAfter, big.NewInt(1))
		}
		nonce := types.NewHashFromBytes(nonceRaw)
		domain := eip712.NewDomain("Token", "1", new(big.Int).SetUint64(chainID), to, nil)

		transfer := NewTransferWithAuthorization(authorizer, to, value, validAfter, validBefore, nonce)
		receive := NewReceiveWithAuthorization(authorizer, to, value, validAfter, validBefore, nonce)
		cancel := NewCancelAuthorization(authorizer, nonce)
		transferSig, err := transfer.Sign(domain, key)
		require.NoError(t, err)
		receiveSig, err := receive.Sign(domain, key)
		require.NoError(t, err)
		cancelSig, err := cancel.Sign(domain, key)
		require.NoError(t, err)
		transferDigest, err := transfer.Hash(domain)
		require.NoError(t, err)
		receiveDigest, err := receive.Hash(domain)
		require.NoError(t, err)
		cancelDigest, err := cancel.Hash(domain)
		require.NoError(t, err)

		transferData, err := EncodeTransferWithAuthorization(transfer, transferSig)
		require.NoError(t, err)
		receiveData, err := EncodeReceiveWithAuthorization(receive, receiveSig)
		require.NoError(t, err)
		cancelData, err := EncodeCancelAuthorization(cancel, cancelSig)
		require.NoError(t, err)
		transferVals, err := transferWithAuthorizationFn.DecodeCall(transferData)
		require.NoError(t, err)
		receiveVals, err := receiveWithAuthorizationFn.DecodeCall(receiveData)
		require.NoError(t, err)
		cancelVals, err := cancelAuthorizationFn.DecodeCall(cancelData)
		require.NoError(t, err)

		for _, tc := range []struct {
			digest *types.Hash
			v      any
			r, s   any
		}{
			{transferDigest, transferVals[6], transferVals[7], transferVals[8]},
			{receiveDigest, receiveVals[6], receiveVals[7], receiveVals[8]},
			{cancelDigest, cancelVals[2], cancelVals[3], cancelVals[4]},
		} {
			v := tc.v.(uint8)
			require.Contains(t, []uint8{27, 28}, v)
			sig, err := types.NewSignatureFromBytes(append(append(append([]byte{}, tc.r.([]byte)...), tc.s.([]byte)...), v-27))
			require.NoError(t, err)
			pub, err := sig.ECRecover(tc.digest)
			require.NoError(t, err)
			require.True(t, core.PubkeyToAddress(pub).Equal(authorizer))
		}
	})
}

// go test -run '^$' -fuzz '^FuzzEncodeWritesRoundTrip$' -fuzztime=10s ./standards/erc3009
func FuzzEncodeWritesRoundTrip(f *testing.F) {
	f.Add(make([]byte, 20), make([]byte, 20), []byte{}, []byte{}, []byte{1}, make([]byte, 32), make([]byte, 65))
	f.Add([]byte{0xff}, []byte{0xee}, make([]byte, 32), []byte{0x01}, []byte{0x02}, []byte{0xaa}, []byte{0x01})

	f.Fuzz(func(t *testing.T, fromRaw, toRaw, valueRaw, validAfterRaw, validBeforeRaw, nonceRaw, sigRaw []byte) {
		if len(valueRaw) > 32 {
			valueRaw = valueRaw[len(valueRaw)-32:]
		}
		if len(validAfterRaw) > 31 {
			validAfterRaw = validAfterRaw[len(validAfterRaw)-31:]
		}
		if len(validBeforeRaw) > 32 {
			validBeforeRaw = validBeforeRaw[len(validBeforeRaw)-32:]
		}
		padded := make([]byte, 65)
		copy(padded, sigRaw)
		padded[64] &= 0x01
		sig, err := types.NewSignatureFromBytes(padded)
		if err != nil {
			t.Skip()
		}
		from := types.NewAddressFromBytes(fromRaw)
		to := types.NewAddressFromBytes(toRaw)
		value := new(big.Int).SetBytes(valueRaw)
		validAfter := new(big.Int).SetBytes(validAfterRaw)
		validBefore := new(big.Int).SetBytes(validBeforeRaw)
		if validBefore.Cmp(validAfter) <= 0 {
			validBefore = new(big.Int).Add(validAfter, big.NewInt(1))
		}
		nonce := types.NewHashFromBytes(nonceRaw)

		transferData, err := EncodeTransferWithAuthorization(NewTransferWithAuthorization(from, to, value, validAfter, validBefore, nonce), sig)
		require.NoError(t, err)
		receiveData, err := EncodeReceiveWithAuthorization(NewReceiveWithAuthorization(from, to, value, validAfter, validBefore, nonce), sig)
		require.NoError(t, err)
		require.Len(t, transferData, 4+9*32)
		require.Equal(t, transferData[4:], receiveData[4:])

		vals, err := transferWithAuthorizationFn.DecodeCall(transferData)
		require.NoError(t, err)
		require.True(t, vals[0].(*types.Address).Equal(from))
		require.True(t, vals[1].(*types.Address).Equal(to))
		require.Zero(t, value.Cmp(vals[2].(*big.Int)))
		require.Zero(t, validAfter.Cmp(vals[3].(*big.Int)))
		require.Zero(t, validBefore.Cmp(vals[4].(*big.Int)))
		require.Equal(t, nonce.Bytes(), vals[5])
		require.Equal(t, uint8(sig.LegacyV().Uint64()), vals[6])
		require.Equal(t, sig.R().FillBytes(make([]byte, 32)), vals[7])
		require.Equal(t, sig.S().FillBytes(make([]byte, 32)), vals[8])

		cancelData, err := EncodeCancelAuthorization(NewCancelAuthorization(from, nonce), sig)
		require.NoError(t, err)
		require.Len(t, cancelData, 4+5*32)
		cancelVals, err := cancelAuthorizationFn.DecodeCall(cancelData)
		require.NoError(t, err)
		require.True(t, cancelVals[0].(*types.Address).Equal(from))
		require.Equal(t, nonce.Bytes(), cancelVals[1])
		require.Equal(t, transferData[4+6*32:], cancelData[4+2*32:])
	})
}

// go test -run '^$' -fuzz '^FuzzAuthorizationValidate$' -fuzztime=10s ./standards/erc3009
func FuzzAuthorizationValidate(f *testing.F) {
	f.Add(true, true, true, true, true, true, uint64(0), uint64(1))
	f.Add(false, true, true, true, true, true, uint64(5), uint64(5))
	f.Add(true, true, true, true, true, false, uint64(9), uint64(1))

	f.Fuzz(func(t *testing.T, hasFrom, hasTo, hasValue, hasAfter, hasBefore, hasNonce bool, after, before uint64) {
		address := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")
		transfer := &TransferWithAuthorization{}
		receive := &ReceiveWithAuthorization{}
		if hasFrom {
			transfer.From, receive.From = address, address
		}
		if hasTo {
			transfer.To, receive.To = address, address
		}
		if hasValue {
			transfer.Value, receive.Value = big.NewInt(1), big.NewInt(1)
		}
		if hasAfter {
			transfer.ValidAfter, receive.ValidAfter = new(big.Int).SetUint64(after), new(big.Int).SetUint64(after)
		}
		if hasBefore {
			transfer.ValidBefore, receive.ValidBefore = new(big.Int).SetUint64(before), new(big.Int).SetUint64(before)
		}
		if hasNonce {
			transfer.Nonce, receive.Nonce = types.NewHashFromBytes([]byte{1}), types.NewHashFromBytes([]byte{1})
		}

		want := ""
		switch {
		case !hasFrom:
			want = "invalid request: from is nil"
		case !hasTo:
			want = "invalid request: to is nil"
		case !hasValue:
			want = "invalid request: value is nil"
		case !hasAfter:
			want = "invalid request: validAfter is nil"
		case !hasBefore:
			want = "invalid request: validBefore is nil"
		case after >= before:
			want = "invalid request: validAfter " + new(big.Int).SetUint64(after).String() + " is not before validBefore " + new(big.Int).SetUint64(before).String()
		case !hasNonce:
			want = "invalid request: nonce is nil"
		}

		for _, err := range []error{transfer.Validate(), receive.Validate()} {
			if want == "" {
				require.NoError(t, err)
				continue
			}
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, want)
		}
	})
}

// go test -run '^$' -fuzz '^FuzzDecodeAuthorizationState$' -fuzztime=10s ./standards/erc3009
func FuzzDecodeAuthorizationState(f *testing.F) {
	f.Add([]byte{})
	f.Add(make([]byte, 32))
	f.Add(append(make([]byte, 31), 0x01))
	f.Add(append(make([]byte, 31), 0x02))
	f.Add(make([]byte, 64))

	f.Fuzz(func(t *testing.T, data []byte) {
		got, err := DecodeAuthorizationState(data)
		if err != nil {
			require.False(t, got)
			require.ErrorContains(t, err, "erc3009: decodeAuthorizationState: ")
			return
		}
		require.GreaterOrEqual(t, len(data), 32)
		for _, b := range data[:31] {
			require.Zero(t, b)
		}
		require.Equal(t, data[31] == 1, got)
		require.LessOrEqual(t, data[31], byte(1))
	})
}

// go test -run '^$' -fuzz '^FuzzExtractRoundTrip$' -fuzztime=10s ./standards/erc3009
func FuzzExtractRoundTrip(f *testing.F) {
	f.Add(make([]byte, 20), make([]byte, 20), make([]byte, 32), true)
	f.Add([]byte{0xff}, []byte{0x83, 0x35}, []byte{0x01}, false)

	f.Fuzz(func(t *testing.T, contractRaw, authorizerRaw, nonceRaw []byte, canceled bool) {
		contract := types.NewAddressFromBytes(contractRaw)
		authorizer := types.NewAddressFromBytes(authorizerRaw)
		nonce := types.NewHashFromBytes(nonceRaw)
		topic0 := types.MustNewHashFromHex("0x98de503528ee59b575ef0c0a2576a82497bfc029a5685b209e9ec333479b10a5")
		if canceled {
			topic0 = types.MustNewHashFromHex("0x1cdd46ff242716cdaa72d159d339a485b3438398348d68f09d7c8c0a59353d81")
		}
		logs := []core.Log{{
			Address: contract,
			Topics:  []types.Hash{*topic0, *types.NewHashFromBytes(append(make([]byte, 12), authorizer.Bytes()...)), *nonce},
		}}

		used, err := ExtractAuthorizationUsed(logs)
		require.NoError(t, err)
		cancels, err := ExtractAuthorizationCanceled(logs)
		require.NoError(t, err)
		if canceled {
			require.Empty(t, used)
			require.Len(t, cancels, 1)
			require.True(t, cancels[0].Contract.Equal(contract))
			require.True(t, cancels[0].Authorizer.Equal(authorizer))
			require.True(t, cancels[0].Nonce.Equal(nonce))
			return
		}
		require.Empty(t, cancels)
		require.Len(t, used, 1)
		require.True(t, used[0].Contract.Equal(contract))
		require.True(t, used[0].Authorizer.Equal(authorizer))
		require.True(t, used[0].Nonce.Equal(nonce))
	})
}

// go test -run '^$' -fuzz '^FuzzExtractCrashSafety$' -fuzztime=10s ./standards/erc3009
func FuzzExtractCrashSafety(f *testing.F) {
	f.Add([]byte{}, []byte{}, uint8(0), false)
	f.Add(make([]byte, 64), []byte{0x01}, uint8(3), true)
	f.Add(make([]byte, 96), make([]byte, 32), uint8(4), false)

	f.Fuzz(func(t *testing.T, topicsRaw, data []byte, count uint8, matchTopic0 bool) {
		count %= 6
		topics := make([]types.Hash, count)
		for i := range topics {
			word := make([]byte, 32)
			if len(topicsRaw) > 0 {
				copy(word, topicsRaw[(i*32)%len(topicsRaw):])
			}
			topics[i] = *types.NewHashFromBytes(word)
		}
		if matchTopic0 && count > 0 {
			topics[0] = *types.MustNewHashFromHex("0x98de503528ee59b575ef0c0a2576a82497bfc029a5685b209e9ec333479b10a5")
		}
		logs := []core.Log{{Address: types.NewAddressFromBytes(topicsRaw), Topics: topics, Data: data}}

		used, err := ExtractAuthorizationUsed(logs)
		if err != nil {
			require.Nil(t, used)
			require.ErrorContains(t, err, "erc3009: extractAuthorizationUsed: logs[0]: ")
		} else if !matchTopic0 || count != 3 {
			require.Empty(t, used)
		}
		canceled, err := ExtractAuthorizationCanceled(logs)
		if err == nil && matchTopic0 {
			require.Empty(t, canceled)
		}
	})
}

// go test -run '^$' -fuzz '^FuzzMapRevertErrorKeepsOriginal$' -fuzztime=10s ./standards/erc3009
func FuzzMapRevertErrorKeepsOriginal(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{0xde, 0xad, 0xbe, 0xef})
	invalidSel := errInvalidSignature.Selector()
	f.Add(invalidSel[:])
	usedSel := errUsedAuthorization.Selector()
	f.Add(append(usedSel[:], make([]byte, 64)...))

	f.Fuzz(func(t *testing.T, revert []byte) {
		raw := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"` + encoding.Hex.EncodePrefixed(revert) + `"`)}

		got := MapRevertError(raw)
		if len(revert) < 4 {
			require.Same(t, raw, got)
			return
		}
		require.ErrorIs(t, got, raw)
		matched := 0
		for _, sentinel := range []error{ErrInvalidSignature, ErrInvalidAuthorizationTime, ErrUsedAuthorization, ErrUnknown} {
			if errors.Is(got, sentinel) {
				matched++
			}
		}
		require.LessOrEqual(t, matched, 1)
	})
}

// go test -run '^$' -fuzz '^FuzzTransferWithAuthorizationThroughClient$' -fuzztime=10s ./standards/erc3009
func FuzzTransferWithAuthorizationThroughClient(f *testing.F) {
	f.Add(make([]byte, 20), []byte{1}, []byte{}, []byte{1}, make([]byte, 32), uint64(0))
	f.Add([]byte{0xff}, make([]byte, 32), []byte{0x05}, []byte{0xff, 0xff, 0xff, 0xff}, []byte{0xab}, uint64(77))

	f.Fuzz(func(t *testing.T, toRaw, valueRaw, validAfterRaw, validBeforeRaw, nonceRaw []byte, txNonce uint64) {
		txNonce = min(txNonce, ^uint64(0)-1)
		if len(valueRaw) > 32 {
			valueRaw = valueRaw[len(valueRaw)-32:]
		}
		if len(validAfterRaw) > 31 {
			validAfterRaw = validAfterRaw[len(validAfterRaw)-31:]
		}
		if len(validBeforeRaw) > 32 {
			validBeforeRaw = validBeforeRaw[len(validBeforeRaw)-32:]
		}
		authorizerKey, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
		require.NoError(t, err)
		relayerKey, err := types.NewPrivateKeyFromBig(big.NewInt(0xb0b))
		require.NoError(t, err)
		contract := types.MustNewAddressFromHex("0x833589fcd6edb6e08f4c7c32d4f71b54bda02913")
		validAfter := new(big.Int).SetBytes(validAfterRaw)
		validBefore := new(big.Int).SetBytes(validBeforeRaw)
		if validBefore.Cmp(validAfter) <= 0 {
			validBefore = new(big.Int).Add(validAfter, big.NewInt(1))
		}
		authorization := NewTransferWithAuthorization(core.PubkeyToAddress(authorizerKey.PublicKey()), types.NewAddressFromBytes(toRaw), new(big.Int).SetBytes(valueRaw), validAfter, validBefore, types.NewHashFromBytes(nonceRaw))
		sig, err := authorization.Sign(eip712.NewDomain("Token", "1", big.NewInt(1), contract, nil), authorizerKey)
		require.NoError(t, err)

		tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
			WithChainID(big.NewInt(1)).
			WithNonce(txNonce).
			WithGasLimit(90_000).
			WithGasFeeCap(big.NewInt(30_000_000_000)).
			WithGasTipCap(big.NewInt(1_000_000_000))

		var raw []byte
		c := mocks.NewClient(t)
		c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
			raw, err = encoding.Hex.Decode(e.Params.([]any)[0].(string))
			require.NoError(t, err)
			*e.Result.(*string) = core.Keccak256(raw).String()
			return nil
		}).Once()

		signed, err := NewERC3009Writer(c).TransferWithAuthorization(t.Context(), bind.NewTransactOptions(relayerKey, tmpl), NewTransferWithAuthorizationRequest(contract, authorization, sig))
		require.NoError(t, err)
		hash, err := signed.Hash()
		require.NoError(t, err)
		require.True(t, hash.Equal(core.Keccak256(raw)))
		require.Equal(t, txNonce, signed.AddressNonce())

		decoded, err := core.DecodeTransaction(raw)
		require.NoError(t, err)
		want, err := EncodeTransferWithAuthorization(authorization, sig)
		require.NoError(t, err)
		require.Equal(t, want, decoded.(*core.DynamicFeeTx).Data)
		sender, err := decoded.Sender()
		require.NoError(t, err)
		require.True(t, sender.Equal(core.PubkeyToAddress(relayerKey.PublicKey())))
	})
}

// go test -run '^$' -fuzz '^FuzzAuthorizationStateSurvivesArbitraryResult$' -fuzztime=10s ./standards/erc3009
func FuzzAuthorizationStateSurvivesArbitraryResult(f *testing.F) {
	f.Add("0x")
	f.Add("0x0000000000000000000000000000000000000000000000000000000000000001")
	f.Add("not hex")
	f.Add("0xzz")

	f.Fuzz(func(t *testing.T, result string) {
		c := mocks.NewClient(t)
		c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
			*e.Result.(*string) = result
			return nil
		}).Once()

		got, err := NewERC3009Reader(c).AuthorizationState(t.Context(), nil, NewAuthorizationStateRequest(types.MustNewAddressFromHex("0x833589fcd6edb6e08f4c7c32d4f71b54bda02913"), types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f"), types.NewHashFromBytes([]byte{1})))
		if err != nil {
			require.False(t, got)
			require.ErrorContains(t, err, "erc3009: authorizationState: ")
		}
	})
}
