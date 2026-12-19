package erc7598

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
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc3009"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// go test -run '^$' -fuzz '^FuzzWithSignatureCalldataRoundTrip$' -fuzztime=10s ./standards/erc7598
func FuzzWithSignatureCalldataRoundTrip(f *testing.F) {
	f.Add(make([]byte, 20), make([]byte, 20), []byte{1}, []byte{}, []byte{1}, make([]byte, 32), []byte{0x01})
	f.Add([]byte{0xde, 0xad}, []byte{0xff}, make([]byte, 33), []byte{0xff}, []byte{0xff, 0xff}, []byte{0x7f}, make([]byte, 65))
	f.Add(make([]byte, 40), make([]byte, 40), []byte{0xff, 0xff}, make([]byte, 31), make([]byte, 32), make([]byte, 40), make([]byte, 1000))

	f.Fuzz(func(t *testing.T, fromRaw, toRaw, valueRaw, validAfterRaw, validBeforeRaw, nonceRaw, signature []byte) {
		if len(valueRaw) > 32 {
			valueRaw = valueRaw[len(valueRaw)-32:]
		}
		if len(validAfterRaw) > 31 {
			validAfterRaw = validAfterRaw[len(validAfterRaw)-31:]
		}
		if len(validBeforeRaw) > 32 {
			validBeforeRaw = validBeforeRaw[len(validBeforeRaw)-32:]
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

		transferData, transferErr := EncodeTransferWithSignature(erc3009.NewTransferWithAuthorization(from, to, value, validAfter, validBefore, nonce), signature)
		receiveData, receiveErr := EncodeReceiveWithSignature(erc3009.NewReceiveWithAuthorization(from, to, value, validAfter, validBefore, nonce), signature)
		cancelData, cancelErr := EncodeCancelWithSignature(erc3009.NewCancelAuthorization(from, nonce), signature)
		if len(signature) == 0 {
			require.EqualError(t, transferErr, "erc7598: encodeTransferWithSignature: signature is empty")
			require.EqualError(t, receiveErr, "erc7598: encodeReceiveWithSignature: signature is empty")
			require.EqualError(t, cancelErr, "erc7598: encodeCancelWithSignature: signature is empty")
			return
		}
		require.NoError(t, transferErr)
		require.NoError(t, receiveErr)
		require.NoError(t, cancelErr)
		padded := (len(signature) + 31) / 32 * 32
		require.Len(t, transferData, 4+8*32+padded)
		require.Len(t, cancelData, 4+4*32+padded)
		require.Equal(t, transferData[4:], receiveData[4:])

		for _, tc := range []struct {
			fn   *abi.Function
			data []byte
		}{
			{transferWithSignatureFn, transferData},
			{receiveWithSignatureFn, receiveData},
		} {
			vals, err := tc.fn.DecodeCall(tc.data)
			require.NoError(t, err)
			require.True(t, vals[0].(*types.Address).Equal(from))
			require.True(t, vals[1].(*types.Address).Equal(to))
			require.Zero(t, value.Cmp(vals[2].(*big.Int)))
			require.Zero(t, validAfter.Cmp(vals[3].(*big.Int)))
			require.Zero(t, validBefore.Cmp(vals[4].(*big.Int)))
			require.Equal(t, nonce.Bytes(), vals[5])
			require.Equal(t, signature, vals[6])
		}
		vals, err := cancelWithSignatureFn.DecodeCall(cancelData)
		require.NoError(t, err)
		require.True(t, vals[0].(*types.Address).Equal(from))
		require.Equal(t, nonce.Bytes(), vals[1])
		require.Equal(t, signature, vals[2])
	})
}

// go test -run '^$' -fuzz '^FuzzEOASignatureRecoversAuthorizerThroughCalldata$' -fuzztime=10s ./standards/erc7598
func FuzzEOASignatureRecoversAuthorizerThroughCalldata(f *testing.F) {
	f.Add([]byte{0x0a, 0x11, 0xce}, make([]byte, 20), []byte{1}, make([]byte, 32), uint64(1))
	f.Add(make([]byte, 33), []byte{0xff}, make([]byte, 33), []byte{0x7f}, uint64(11155111))

	f.Fuzz(func(t *testing.T, keyRaw, toRaw, valueRaw, nonceRaw []byte, chainID uint64) {
		if len(keyRaw) > 32 {
			keyRaw = keyRaw[len(keyRaw)-32:]
		}
		if len(valueRaw) > 32 {
			valueRaw = valueRaw[len(valueRaw)-32:]
		}
		key, err := types.NewPrivateKeyFromBig(new(big.Int).SetBytes(keyRaw))
		if err != nil {
			t.Skip()
		}
		authorizer := core.PubkeyToAddress(key.PublicKey())
		to := types.NewAddressFromBytes(toRaw)
		nonce := types.NewHashFromBytes(nonceRaw)
		domain := eip712.NewDomain("USDC", "2", new(big.Int).SetUint64(chainID), to, nil)
		transfer := erc3009.NewTransferWithAuthorization(authorizer, to, new(big.Int).SetBytes(valueRaw), big.NewInt(0), big.NewInt(1_900_000_000), nonce)
		cancel := erc3009.NewCancelAuthorization(authorizer, nonce)
		transferSig, err := transfer.Sign(domain, key)
		require.NoError(t, err)
		cancelSig, err := cancel.Sign(domain, key)
		require.NoError(t, err)
		transferDigest, err := transfer.Hash(domain)
		require.NoError(t, err)
		cancelDigest, err := cancel.Hash(domain)
		require.NoError(t, err)

		transferData, err := EncodeTransferWithSignature(transfer, transferSig.LegacyBytes())
		require.NoError(t, err)
		cancelData, err := EncodeCancelWithSignature(cancel, cancelSig.LegacyBytes())
		require.NoError(t, err)
		transferVals, err := transferWithSignatureFn.DecodeCall(transferData)
		require.NoError(t, err)
		cancelVals, err := cancelWithSignatureFn.DecodeCall(cancelData)
		require.NoError(t, err)

		for _, tc := range []struct {
			digest *types.Hash
			packed []byte
		}{
			{transferDigest, transferVals[6].([]byte)},
			{cancelDigest, cancelVals[2].([]byte)},
		} {
			require.Len(t, tc.packed, 65)
			require.Contains(t, []byte{27, 28}, tc.packed[64])
			sig, err := types.NewSignatureFromBytes(tc.packed)
			require.NoError(t, err)
			pub, err := sig.ECRecover(tc.digest)
			require.NoError(t, err)
			require.True(t, core.PubkeyToAddress(pub).Equal(authorizer))
		}
	})
}

// go test -run '^$' -fuzz '^FuzzRequestsValidate$' -fuzztime=10s ./standards/erc7598
func FuzzRequestsValidate(f *testing.F) {
	f.Add(true, true, true, true, []byte{0x01})
	f.Add(false, true, true, true, []byte{})
	f.Add(true, false, false, false, make([]byte, 65))

	f.Fuzz(func(t *testing.T, hasContract, hasAuthorization, hasTo, hasNonce bool, signature []byte) {
		a := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")
		var contract, to *types.Address
		var nonce *types.Hash
		if hasContract {
			contract = types.MustNewAddressFromHex("0x1c7d4b196cb0c7b01d743fbc6116a902379c7238")
		}
		if hasTo {
			to = a
		}
		if hasNonce {
			nonce = types.MustNewHashFromHex("0xaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa")
		}
		var transfer *erc3009.TransferWithAuthorization
		var receive *erc3009.ReceiveWithAuthorization
		var cancel *erc3009.CancelAuthorization
		if hasAuthorization {
			transfer = erc3009.NewTransferWithAuthorization(a, to, big.NewInt(1), big.NewInt(0), big.NewInt(1), nonce)
			receive = erc3009.NewReceiveWithAuthorization(a, to, big.NewInt(1), big.NewInt(0), big.NewInt(1), nonce)
			cancel = erc3009.NewCancelAuthorization(a, nonce)
		}

		transferErr := NewTransferWithSignatureRequest(contract, transfer, signature).Validate()
		receiveErr := NewReceiveWithSignatureRequest(contract, receive, signature).Validate()
		cancelErr := NewCancelWithSignatureRequest(contract, cancel, signature).Validate()

		transferValid := hasContract && hasAuthorization && hasTo && hasNonce && len(signature) > 0
		cancelValid := hasContract && hasAuthorization && hasNonce && len(signature) > 0
		require.Equal(t, transferValid, transferErr == nil, transferErr)
		require.Equal(t, transferValid, receiveErr == nil, receiveErr)
		require.Equal(t, cancelValid, cancelErr == nil, cancelErr)
		for _, err := range []error{transferErr, receiveErr, cancelErr} {
			if err != nil {
				require.ErrorIs(t, err, bind.ErrInvalidRequest)
			}
		}
		if !hasContract {
			require.EqualError(t, transferErr, "invalid request: contract is nil")
			require.EqualError(t, cancelErr, "invalid request: contract is nil")
		}
		if hasContract && hasAuthorization && hasTo && hasNonce && len(signature) == 0 {
			require.EqualError(t, transferErr, "invalid request: signature is empty")
		}
	})
}

// go test -run '^$' -fuzz '^FuzzMapRevertErrorReason$' -fuzztime=10s ./standards/erc7598
func FuzzMapRevertErrorReason(f *testing.F) {
	f.Add("FiatTokenV2: invalid signature")
	f.Add("Pausable: paused")
	f.Add("")
	f.Add("FiatTokenV2: authorization is used or canceled\x00")

	f.Fuzz(func(t *testing.T, reason string) {
		revert, err := abi.NewFunction("Error", abi.NewTypes(abi.String), nil).EncodeCall(reason)
		require.NoError(t, err)
		raw := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"` + encoding.Hex.EncodePrefixed(revert) + `"`)}

		got := MapRevertError(raw)
		require.ErrorIs(t, got, raw)
		matched := 0
		for _, sentinel := range []error{erc3009.ErrInvalidSignature, erc3009.ErrInvalidAuthorizationTime, erc3009.ErrUsedAuthorization, erc3009.ErrUnknown, erc20.ErrInvalidReceiver, erc20.ErrInvalidSender, erc20.ErrInsufficientBalance, ErrPaused, ErrBlacklisted} {
			if errors.Is(got, sentinel) {
				matched++
			}
		}
		require.Equal(t, 1, matched, reason)
		switch reason {
		case reasonInvalidSignature, reasonECRecoverInvalidLength, reasonECRecoverInvalidS, reasonECRecoverInvalidV, reasonECRecoverInvalid:
			require.ErrorIs(t, got, erc3009.ErrInvalidSignature)
		case reasonPaused:
			require.ErrorIs(t, got, ErrPaused)
		case reasonNotYetValid, reasonExpired, reasonUsedAuthorization, reasonCallerMustBePayee, reasonTransferExceedsBalance, reasonTransferFromZeroAddress, reasonTransferToZeroAddress, reasonAccountBlacklisted, reasonBalanceAccountBlacklisted:
			require.NotErrorIs(t, got, erc3009.ErrUnknown)
		default:
			require.ErrorIs(t, got, erc3009.ErrUnknown)
		}
	})
}

// go test -run '^$' -fuzz '^FuzzTypehashGettersArbitraryResult$' -fuzztime=10s ./standards/erc7598
func FuzzTypehashGettersArbitraryResult(f *testing.F) {
	f.Add("0x7c7c6cdb67a18743f49ec6fa9b35f50d52ed05cbed4cc592e13b44501c1a2267")
	f.Add("0x")
	f.Add("garbage")

	f.Fuzz(func(t *testing.T, result string) {
		contract := types.MustNewAddressFromHex("0x1c7d4b196cb0c7b01d743fbc6116a902379c7238")
		c := mocks.NewClient(t)
		c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
			*e.Result.(*string) = result
			return nil
		}).Once()

		got, err := NewERC7598Reader(c).TransferWithAuthorizationTypehash(t.Context(), nil, NewTransferWithAuthorizationTypehashRequest(contract))
		data, decErr := encoding.Hex.Decode(result)
		if decErr != nil || len(data) < 32 {
			require.Error(t, err)
			require.Nil(t, got)
			return
		}
		if err == nil {
			require.Equal(t, data[:32], got.Bytes())
		}
	})
}

// go test -run '^$' -fuzz '^FuzzWritesSendExactCalldata$' -fuzztime=10s ./standards/erc7598
func FuzzWritesSendExactCalldata(f *testing.F) {
	f.Add([]byte{0x01}, uint64(0))
	f.Add(make([]byte, 65), uint64(7))
	f.Add(make([]byte, 300), uint64(1<<40))

	f.Fuzz(func(t *testing.T, signature []byte, txNonce uint64) {
		txNonce = min(txNonce, ^uint64(0)-1)
		if len(signature) == 0 {
			signature = []byte{0x00}
		}
		key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
		require.NoError(t, err)
		authorizer := core.PubkeyToAddress(key.PublicKey())
		contract := types.MustNewAddressFromHex("0x1c7d4b196cb0c7b01d743fbc6116a902379c7238")
		nonce := types.MustNewHashFromHex("0x0102030405060708091011121314151617181920212223242526272829303132")
		transfer := erc3009.NewTransferWithAuthorization(authorizer, contract, big.NewInt(1), big.NewInt(0), big.NewInt(1), nonce)
		want, err := EncodeTransferWithSignature(transfer, signature)
		require.NoError(t, err)

		tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
			WithChainID(big.NewInt(1)).
			WithNonce(txNonce).
			WithGasLimit(1_000_000).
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

		signed, err := NewERC7598Writer(c).TransferWithSignature(t.Context(), bind.NewTransactOptions(key, tmpl), NewTransferWithSignatureRequest(contract, transfer, signature))
		require.NoError(t, err)
		hash, err := signed.Hash()
		require.NoError(t, err)
		require.True(t, hash.Equal(core.Keccak256(raw)))
		require.Equal(t, txNonce, signed.AddressNonce())
		decoded, err := core.DecodeTransaction(raw)
		require.NoError(t, err)
		require.Equal(t, want, decoded.(*core.DynamicFeeTx).Data)
	})
}
