package erc4494

import (
	"context"
	"encoding/json/jsontext"
	"fmt"
	"math/big"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc721"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestReadsSendCallAndDecode(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x5555555555555555555555555555555555555555")
	caller := types.MustNewAddressFromHex("0x6666666666666666666666666666666666666666")
	opts := bind.NewCallOptions().WithFrom(caller).WithBlock("0x1b4")

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		require.Equal(t, rpc.MethodETHCall, e.Method)
		params := e.Params.([]any)
		call := params[0].(*rpc.CallArgs)
		require.Equal(t, contract.String(), call.To)
		require.Equal(t, caller.String(), call.From)
		require.Equal(t, "0x141a468c000000000000000000000000000000000000000000000000000000000000002a", call.Data)
		require.Equal(t, "0x1b4", params[1])
		*e.Result.(*string) = "0x0000000000000000000000000000000000000000000000000000000000000003"
		return nil
	}).Once()
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call := e.Params.([]any)[0].(*rpc.CallArgs)
		require.Equal(t, contract.String(), call.To)
		require.Equal(t, "0x3644e515", call.Data)
		*e.Result.(*string) = "0xbac18d7bd9d4ca7792453f50d2f61665d1679e3a0ca311eb17ed233cf50f83e9"
		return nil
	}).Once()
	client := NewERC4494Reader(c)

	nonce, err := client.Nonces(t.Context(), opts, NewNoncesRequest(contract, big.NewInt(42)))
	require.NoError(t, err)
	require.Equal(t, int64(3), nonce.Int64())
	separator, err := client.DomainSeparator(t.Context(), opts, NewDomainSeparatorRequest(contract))
	require.NoError(t, err)
	require.Equal(t, "0xbac18d7bd9d4ca7792453f50d2f61665d1679e3a0ca311eb17ed233cf50f83e9", separator.String())
}

func TestReadsRejectMalformedResult(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x5555555555555555555555555555555555555555")

	for _, result := range []string{"0x", "0x01", "0xzz", "not hex"} {
		t.Run(result, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				*e.Result.(*string) = result
				return nil
			}).Twice()
			client := NewERC4494Reader(c)

			nonce, err := client.Nonces(t.Context(), nil, NewNoncesRequest(contract, big.NewInt(1)))
			require.ErrorContains(t, err, "erc4494: nonces: ")
			require.Nil(t, nonce)
			separator, err := client.DomainSeparator(t.Context(), nil, NewDomainSeparatorRequest(contract))
			require.ErrorContains(t, err, "erc4494: domainSeparator: ")
			require.Nil(t, separator)
		})
	}
}

func TestReadsMapRevert(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x5555555555555555555555555555555555555555")

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x08c379a00000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000000f21554e4b4e4f574e5f544f4b454e210000000000000000000000000000000000"`)}).Once()

	nonce, err := NewERC4494Reader(c).Nonces(t.Context(), nil, NewNoncesRequest(contract, big.NewInt(9)))
	require.ErrorIs(t, err, erc721.ErrNonexistentToken)
	require.ErrorContains(t, err, `erc4494: nonces: nonexistent token: "!UNKNOWN_TOKEN!"`)
	require.Nil(t, nonce)
}

func TestClientMethodsRejectInvalidRequestWithoutRPC(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x5555555555555555555555555555555555555555")
	client := New(mocks.NewClient(t))

	nonce, err := client.Nonces(t.Context(), nil, NewNoncesRequest(contract, nil))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.EqualError(t, err, "erc4494: nonces: invalid request: token id is nil or negative")
	require.Nil(t, nonce)
	separator, err := client.DomainSeparator(t.Context(), nil, &DomainSeparatorRequest{})
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.EqualError(t, err, "erc4494: domainSeparator: invalid request: contract is nil")
	require.Nil(t, separator)
	signed, err := client.Permit(t.Context(), nil, NewPermitRequest(contract, contract, big.NewInt(1), big.NewInt(1), nil))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.EqualError(t, err, "erc4494: permit: invalid request: signature is empty")
	require.Nil(t, signed)
}

func TestPermitRelaysSignedPermit(t *testing.T) {
	ownerKey, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	relayerKey, err := types.NewPrivateKeyFromBig(big.NewInt(0xb0b))
	require.NoError(t, err)
	owner := core.PubkeyToAddress(ownerKey.PublicKey())
	relayer := core.PubkeyToAddress(relayerKey.PublicKey())
	contract := types.MustNewAddressFromHex("0x5555555555555555555555555555555555555555")
	spender := types.MustNewAddressFromHex("0x7777777777777777777777777777777777777777")
	deadline := big.NewInt(1_900_000_000)
	sig, err := NewPermit(spender, big.NewInt(42), big.NewInt(0), deadline).Sign(eip712.NewDomain("evmkit test ERC4494", DefaultVersion, big.NewInt(1), contract, nil), ownerKey)
	require.NoError(t, err)
	compact, err := sig.CompactBytes()
	require.NoError(t, err)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(1)).
		WithNonce(4).
		WithGasLimit(90_000).
		WithGasFeeCap(big.NewInt(30_000_000_000)).
		WithGasTipCap(big.NewInt(1_000_000_000))

	var raw []byte
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		require.Equal(t, rpc.MethodETHSendRawTransaction, e.Method)
		raw, err = encoding.Hex.Decode(e.Params.([]any)[0].(string))
		require.NoError(t, err)
		*e.Result.(*string) = core.Keccak256(raw).String()
		return nil
	}).Once()

	signed, err := NewERC4494Writer(c).Permit(t.Context(), bind.NewTransactOptions(relayerKey, tmpl), NewPermitRequest(contract, spender, big.NewInt(42), deadline, compact))
	require.NoError(t, err)
	hash, err := signed.Hash()
	require.NoError(t, err)
	require.True(t, hash.Equal(core.Keccak256(raw)))
	require.Equal(t, uint64(4), signed.AddressNonce())

	decoded, err := core.DecodeTransaction(raw)
	require.NoError(t, err)
	dyn, ok := decoded.(*core.DynamicFeeTx)
	require.True(t, ok)
	require.True(t, dyn.To.Equal(contract))
	require.Zero(t, dyn.Value.Sign())
	from, err := decoded.Sender()
	require.NoError(t, err)
	require.True(t, from.Equal(relayer))
	require.False(t, from.Equal(owner))

	vals, err := permitFn.DecodeCall(dyn.Data)
	require.NoError(t, err)
	require.True(t, vals[0].(*types.Address).Equal(spender))
	require.Equal(t, int64(42), vals[1].(*big.Int).Int64())
	require.Zero(t, deadline.Cmp(vals[2].(*big.Int)))
	require.Equal(t, compact, vals[3])
}

func TestPermitMapsEstimateRevert(t *testing.T) {
	ownerKey, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	contract := types.MustNewAddressFromHex("0x5555555555555555555555555555555555555555")
	spender := types.MustNewAddressFromHex("0x7777777777777777777777777777777777777777")

	for _, tc := range []struct {
		name   string
		revert string
		want   error
		wantNo error
	}{
		{"expired", "0x08c379a000000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000019215045524d49545f444541444c494e455f455850495245442100000000000000", ErrExpiredPermit, ErrInvalidPermitSignature},
		{"invalid signature", "0x08c379a00000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000001a21494e56414c49445f5045524d49545f5349474e415455524521000000000000", ErrInvalidPermitSignature, ErrExpiredPermit},
		{"oz v5 nonexistent", "0x7e273289000000000000000000000000000000000000000000000000000000000000002a", erc721.ErrNonexistentToken, ErrUnknown},
		{"unknown selector", "0xdeadbeef", erc721.ErrUnknown, ErrExpiredPermit},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
				WithChainID(big.NewInt(1)).
				WithNonce(4).
				WithGasFeeCap(big.NewInt(30_000_000_000)).
				WithGasTipCap(big.NewInt(1_000_000_000))

			c := mocks.NewClient(t)
			c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
				require.Equal(t, 1, elems.Len())
				require.Equal(t, rpc.MethodETHEstimateGas, elems.GetMethod(0))
				return fmt.Errorf("rpc: %s: %w", rpc.MethodETHEstimateGas, &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"` + tc.revert + `"`)})
			}).Once()

			signed, err := NewERC4494Writer(c).Permit(t.Context(), bind.NewTransactOptions(ownerKey, tmpl), NewPermitRequest(contract, spender, big.NewInt(42), big.NewInt(1), []byte{1}))
			require.ErrorIs(t, err, tc.want)
			require.NotErrorIs(t, err, tc.wantNo)
			require.ErrorContains(t, err, "erc4494: permit: ")
			var rpcErr *rpc.ResponseError
			require.ErrorAs(t, err, &rpcErr)
			require.Nil(t, signed)
		})
	}
}

func TestPermitReturnsSignedTxOnBroadcastFailure(t *testing.T) {
	ownerKey, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	contract := types.MustNewAddressFromHex("0x5555555555555555555555555555555555555555")
	spender := types.MustNewAddressFromHex("0x7777777777777777777777777777777777777777")

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(1)).
		WithNonce(11).
		WithGasLimit(90_000).
		WithGasFeeCap(big.NewInt(30_000_000_000)).
		WithGasTipCap(big.NewInt(1_000_000_000))

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: -32000, Message: "nonce too low"}).Twice()

	signed, err := NewERC4494Writer(c).Permit(t.Context(), bind.NewTransactOptions(ownerKey, tmpl), NewPermitRequest(contract, spender, big.NewInt(1), big.NewInt(1), []byte{1}))
	require.ErrorContains(t, err, "erc4494: permit: ")
	require.ErrorContains(t, err, "nonce too low")
	require.NotErrorIs(t, err, ErrUnknown)
	require.NotNil(t, signed)
	require.Equal(t, uint64(11), signed.AddressNonce())
}

func TestERC721AndERC165ArePromoted(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x5555555555555555555555555555555555555555")
	supportsCall, err := erc165.EncodeSupportsInterface(InterfaceID)
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call := e.Params.([]any)[0].(*rpc.CallArgs)
		require.Equal(t, encoding.Hex.EncodePrefixed(supportsCall), call.Data)
		*e.Result.(*string) = "0x0000000000000000000000000000000000000000000000000000000000000001"
		return nil
	}).Once()
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call := e.Params.([]any)[0].(*rpc.CallArgs)
		require.Equal(t, "0x6352211e000000000000000000000000000000000000000000000000000000000000002a", call.Data)
		*e.Result.(*string) = "0x0000000000000000000000007777777777777777777777777777777777777777"
		return nil
	}).Once()

	var client IERC4494 = New(c)
	supported, err := client.SupportsInterface(t.Context(), nil, erc165.NewSupportsInterfaceRequest(contract, InterfaceID))
	require.NoError(t, err)
	require.True(t, supported)
	owner, err := client.OwnerOf(t.Context(), nil, erc721.NewOwnerOfRequest(contract, big.NewInt(42)))
	require.NoError(t, err)
	require.Equal(t, "0x7777777777777777777777777777777777777777", owner.String())
}
