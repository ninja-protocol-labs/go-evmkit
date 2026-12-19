package erc6492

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
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc1271"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestValidateSigOffchainSendsDeploylessCall(t *testing.T) {
	signer := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	hash := [32]byte{0xaa}
	signature := append(make([]byte, 64), 0x1c)
	code, err := EncodeValidateSigOffchain(signer, hash, signature)
	require.NoError(t, err)

	for _, tc := range []struct {
		name   string
		result string
		want   bool
	}{
		{"valid", "0x01", true},
		{"invalid", "0x00", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				require.Equal(t, rpc.MethodETHCall, e.Method)
				params := e.Params.([]any)
				require.Len(t, params, 2)
				require.Equal(t, rpc.NewCallArgs("", "", encoding.Hex.EncodePrefixed(code)), params[0])
				require.Equal(t, rpc.BlockTagLatest, params[1])
				*e.Result.(*string) = tc.result
				return nil
			}).Once()

			ok, err := NewERC6492Reader(c).ValidateSigOffchain(t.Context(), nil, NewValidateSigOffchainRequest(signer, hash, signature))
			require.NoError(t, err)
			require.Equal(t, tc.want, ok)
		})
	}
}

func TestValidateSigOffchainForwardsBlockAndOverrideOnly(t *testing.T) {
	signer := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	override := rpc.NewStateOverride().WithCode(signer, []byte{0x00})
	opts := bind.NewCallOptions().WithFrom(signer).WithValue(big.NewInt(1)).WithBlock("0x1b4").WithStateOverride(override)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		params := e.Params.([]any)
		require.Len(t, params, 3)
		call := params[0].(*rpc.CallArgs)
		require.Empty(t, call.To)
		require.Empty(t, call.From)
		require.Empty(t, call.Value)
		require.Equal(t, "0x1b4", params[1])
		require.Same(t, override, params[2])
		*e.Result.(*string) = "0x01"
		return nil
	}).Once()

	ok, err := NewERC6492Reader(c).ValidateSigOffchain(t.Context(), opts, NewValidateSigOffchainRequest(signer, [32]byte{}, make([]byte, 65)))
	require.NoError(t, err)
	require.True(t, ok)
}

func TestValidateSigOffchainRejectsNonBoolResult(t *testing.T) {
	signer := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")

	for _, result := range []string{"0x", "0x02", "0x0001", "0xzz"} {
		t.Run(result, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				*e.Result.(*string) = result
				return nil
			}).Once()

			ok, err := NewERC6492Reader(c).ValidateSigOffchain(t.Context(), nil, NewValidateSigOffchainRequest(signer, [32]byte{}, make([]byte, 65)))
			require.Error(t, err)
			require.ErrorContains(t, err, "erc6492: validateSigOffchain: ")
			require.False(t, ok)
		})
	}
}

func TestValidateSigOffchainMapsReverts(t *testing.T) {
	signer := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")

	for _, tc := range []struct {
		name   string
		revert string
		want   error
	}{
		{"deploy failed", "0x9d0d6e2d" + "0000000000000000000000000000000000000000000000000000000000000020" + "0000000000000000000000000000000000000000000000000000000000000000", ErrDeployFailed},
		{"erc1271 revert", "0x6f2a9599" + "0000000000000000000000000000000000000000000000000000000000000020" + "0000000000000000000000000000000000000000000000000000000000000000", ErrERC1271Revert},
		{"empty revert", "0x", erc1271.ErrNotImplementedERC1271},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"` + tc.revert + `"`)}).Once()

			ok, err := NewERC6492Reader(c).ValidateSigOffchain(t.Context(), nil, NewValidateSigOffchainRequest(signer, [32]byte{}, make([]byte, 65)))
			require.ErrorIs(t, err, tc.want)
			require.False(t, ok)
		})
	}

	transport := errors.New("dial tcp: connection refused")
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(transport).Once()
	ok, err := NewERC6492Reader(c).ValidateSigOffchain(t.Context(), nil, NewValidateSigOffchainRequest(signer, [32]byte{}, make([]byte, 65)))
	require.ErrorIs(t, err, transport)
	require.NotErrorIs(t, err, erc1271.ErrNotImplementedERC1271)
	require.False(t, ok)
}

func TestValidateSigOffchainRejectsInvalidRequestAndOptions(t *testing.T) {
	signer := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	e := NewERC6492Reader(mocks.NewClient(t))

	ok, err := e.ValidateSigOffchain(t.Context(), nil, NewValidateSigOffchainRequest(nil, [32]byte{}, make([]byte, 65)))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.False(t, ok)

	ok, err = e.ValidateSigOffchain(t.Context(), nil, NewValidateSigOffchainRequest(types.MustNewAddressFromHex("0x0000000000000000000000000000000000000000"), [32]byte{}, make([]byte, 65)))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.False(t, ok)

	ok, err = e.ValidateSigOffchain(t.Context(), nil, NewValidateSigOffchainRequest(signer, [32]byte{}, make([]byte, 31)))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.False(t, ok)

	ok, err = e.ValidateSigOffchain(t.Context(), bind.NewCallOptions().WithStateOverride(rpc.NewStateOverride().WithCode(nil, []byte{0x00})), NewValidateSigOffchainRequest(signer, [32]byte{}, make([]byte, 65)))
	require.ErrorIs(t, err, bind.ErrInvalidOptions)
	require.False(t, ok)
}

func TestEmbeddedERC1271IsPromoted(t *testing.T) {
	account := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call := e.Params.([]any)[0].(*rpc.CallArgs)
		require.Equal(t, account.String(), call.To)
		*e.Result.(*string) = "0x1626ba7e00000000000000000000000000000000000000000000000000000000"
		return nil
	}).Once()

	ok, err := New(c).IsValidSignature(t.Context(), nil, erc1271.NewIsValidSignatureRequest(account, [32]byte{}, []byte{0x01}))
	require.NoError(t, err)
	require.True(t, ok)
}

func TestSingletonCallsSendCallToContract(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	signer := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	hash := [32]byte{0xaa}
	signature := make([]byte, 65)
	isValidSigData, err := EncodeIsValidSig(signer, hash, signature)
	require.NoError(t, err)
	withSideEffectsData, err := EncodeIsValidSigWithSideEffects(signer, hash, signature)
	require.NoError(t, err)
	implData, err := EncodeIsValidSigImpl(signer, hash, signature, true, true)
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		calldata []byte
		call     func(e *ERC6492) (bool, error)
	}{
		{"isValidSig", isValidSigData, func(e *ERC6492) (bool, error) {
			return e.CallIsValidSig(t.Context(), nil, NewIsValidSigRequest(contract, signer, hash, signature))
		}},
		{"isValidSigWithSideEffects", withSideEffectsData, func(e *ERC6492) (bool, error) {
			return e.CallIsValidSigWithSideEffects(t.Context(), nil, NewIsValidSigWithSideEffectsRequest(contract, signer, hash, signature))
		}},
		{"isValidSigImpl", implData, func(e *ERC6492) (bool, error) {
			return e.CallIsValidSigImpl(t.Context(), nil, NewIsValidSigImplRequest(contract, signer, hash, signature, true, true))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				require.Equal(t, rpc.MethodETHCall, e.Method)
				call := e.Params.([]any)[0].(*rpc.CallArgs)
				require.Equal(t, contract.String(), call.To)
				require.Equal(t, encoding.Hex.EncodePrefixed(tc.calldata), call.Data)
				*e.Result.(*string) = "0x0000000000000000000000000000000000000000000000000000000000000001"
				return nil
			}).Once()

			ok, err := tc.call(New(c))
			require.NoError(t, err)
			require.True(t, ok)
		})
	}
}

func TestCallIsValidSigImplReadsRevertedResult(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	signer := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")

	for _, tc := range []struct {
		revert string
		want   bool
	}{
		{"0x01", true},
		{"0x00", false},
	} {
		t.Run(tc.revert, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"` + tc.revert + `"`)}).Once()

			ok, err := NewERC6492Reader(c).CallIsValidSigImpl(t.Context(), nil, NewIsValidSigImplRequest(contract, signer, [32]byte{}, make([]byte, 65), false, false))
			require.NoError(t, err)
			require.Equal(t, tc.want, ok)
		})
	}

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x9d0d6e2d0000000000000000000000000000000000000000000000000000000000000020"`)}).Once()
	ok, err := NewERC6492Reader(c).CallIsValidSigImpl(t.Context(), nil, NewIsValidSigImplRequest(contract, signer, [32]byte{}, make([]byte, 65), false, false))
	require.ErrorIs(t, err, ErrDeployFailed)
	require.False(t, ok)
}

func TestCallIsValidSigImplKeepsNonResultErrors(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	signer := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x01"`)}).Once()
	ok, err := NewERC6492Reader(c).CallIsValidSigImpl(t.Context(), nil, NewIsValidSigImplRequest(contract, signer, [32]byte{}, make([]byte, 65), true, false))
	require.Error(t, err)
	require.False(t, ok)
	rpcErr, isRPC := errors.AsType[*rpc.ResponseError](err)
	require.True(t, isRPC)
	require.Equal(t, 3, rpcErr.Code)

	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: -32000, Message: "internal error", Data: jsontext.Value(`"0x01"`)}).Once()
	ok, err = NewERC6492Reader(c).CallIsValidSigImpl(t.Context(), nil, NewIsValidSigImplRequest(contract, signer, [32]byte{}, make([]byte, 65), false, false))
	require.Error(t, err)
	require.False(t, ok)
	rpcErr, isRPC = errors.AsType[*rpc.ResponseError](err)
	require.True(t, isRPC)
	require.Equal(t, -32000, rpcErr.Code)
	require.Equal(t, "internal error", rpcErr.Message)

	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: -32603, Message: "request timed out", Data: jsontext.Value(`"0x00"`)}).Once()
	ok, err = NewERC6492Reader(c).CallIsValidSigImpl(t.Context(), nil, NewIsValidSigImplRequest(contract, signer, [32]byte{}, make([]byte, 65), false, false))
	require.Error(t, err)
	require.False(t, ok)
	rpcErr, isRPC = errors.AsType[*rpc.ResponseError](err)
	require.True(t, isRPC)
	require.Equal(t, -32603, rpcErr.Code)
}

func TestSingletonCallsRejectInvalidRequest(t *testing.T) {
	signer := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	e := NewERC6492Reader(mocks.NewClient(t))

	ok, err := e.CallIsValidSig(t.Context(), nil, NewIsValidSigRequest(nil, signer, [32]byte{}, make([]byte, 65)))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.False(t, ok)
	ok, err = e.CallIsValidSigWithSideEffects(t.Context(), nil, NewIsValidSigWithSideEffectsRequest(nil, signer, [32]byte{}, make([]byte, 65)))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.False(t, ok)
	ok, err = e.CallIsValidSigImpl(t.Context(), nil, NewIsValidSigImplRequest(nil, signer, [32]byte{}, make([]byte, 65), false, false))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.False(t, ok)

	contract := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	zero := types.MustNewAddressFromHex("0x0000000000000000000000000000000000000000")
	ok, err = e.CallIsValidSig(t.Context(), nil, NewIsValidSigRequest(contract, zero, [32]byte{}, make([]byte, 65)))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.False(t, ok)
	ok, err = e.CallIsValidSigWithSideEffects(t.Context(), nil, NewIsValidSigWithSideEffectsRequest(contract, zero, [32]byte{}, make([]byte, 65)))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.False(t, ok)
	ok, err = e.CallIsValidSigImpl(t.Context(), nil, NewIsValidSigImplRequest(contract, zero, [32]byte{}, make([]byte, 65), false, false))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.False(t, ok)
}

func TestSingletonWritesSignAndSend(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	sender := core.PubkeyToAddress(key.PublicKey())
	contract := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	signer := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	hash := [32]byte{0xaa}
	signature := make([]byte, 65)
	isValidSigData, err := EncodeIsValidSig(signer, hash, signature)
	require.NoError(t, err)
	withSideEffectsData, err := EncodeIsValidSigWithSideEffects(signer, hash, signature)
	require.NoError(t, err)
	implData, err := EncodeIsValidSigImpl(signer, hash, signature, true, false)
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		calldata []byte
		send     func(e *ERC6492, opts *bind.TransactOptions) (core.Transaction, error)
	}{
		{"isValidSig", isValidSigData, func(e *ERC6492, opts *bind.TransactOptions) (core.Transaction, error) {
			return e.IsValidSig(t.Context(), opts, NewIsValidSigRequest(contract, signer, hash, signature))
		}},
		{"isValidSigWithSideEffects", withSideEffectsData, func(e *ERC6492, opts *bind.TransactOptions) (core.Transaction, error) {
			return e.IsValidSigWithSideEffects(t.Context(), opts, NewIsValidSigWithSideEffectsRequest(contract, signer, hash, signature))
		}},
		{"isValidSigImpl", implData, func(e *ERC6492, opts *bind.TransactOptions) (core.Transaction, error) {
			return e.IsValidSigImpl(t.Context(), opts, NewIsValidSigImplRequest(contract, signer, hash, signature, true, false))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
				WithChainID(big.NewInt(1)).
				WithNonce(7).
				WithGasLimit(200_000).
				WithGasFeeCap(big.NewInt(30_000_000_000)).
				WithGasTipCap(big.NewInt(1_000_000_000))

			var raw []byte
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				require.Equal(t, rpc.MethodETHSendRawTransaction, e.Method)
				rawHex := e.Params.([]any)[0].(string)
				var decErr error
				raw, decErr = encoding.Hex.Decode(rawHex)
				require.NoError(t, decErr)
				*e.Result.(*string) = core.Keccak256(raw).String()
				return nil
			}).Once()

			signed, err := tc.send(New(c), bind.NewTransactOptions(key, tmpl))
			require.NoError(t, err)
			sent, err := signed.Hash()
			require.NoError(t, err)
			require.True(t, sent.Equal(core.Keccak256(raw)))
			require.Equal(t, uint64(7), signed.AddressNonce())

			decoded, err := core.DecodeTransaction(raw)
			require.NoError(t, err)
			dyn, ok := decoded.(*core.DynamicFeeTx)
			require.True(t, ok)
			require.True(t, dyn.To.Equal(contract))
			require.Equal(t, tc.calldata, dyn.Data)
			from, err := decoded.Sender()
			require.NoError(t, err)
			require.True(t, from.Equal(sender))
		})
	}
}

func TestSingletonWritesRejectInvalidRequest(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	signer := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	e := NewERC6492Writer(mocks.NewClient(t))
	opts := bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil))

	signed, err := e.IsValidSig(t.Context(), opts, NewIsValidSigRequest(nil, signer, [32]byte{}, make([]byte, 65)))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.Nil(t, signed)
	signed, err = e.IsValidSigWithSideEffects(t.Context(), opts, NewIsValidSigWithSideEffectsRequest(nil, signer, [32]byte{}, make([]byte, 65)))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.Nil(t, signed)
	signed, err = e.IsValidSigImpl(t.Context(), opts, NewIsValidSigImplRequest(nil, signer, [32]byte{}, make([]byte, 65), false, false))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.Nil(t, signed)
}
