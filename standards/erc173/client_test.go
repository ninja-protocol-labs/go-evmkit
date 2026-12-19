package erc173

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
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc5313"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestOwnerAndSupportsInterfaceArePromoted(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x38930aae699c4cd99d1d794df9db41111b13092b")
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call := e.Params.([]any)[0].(*rpc.CallArgs)
		require.Equal(t, contract.String(), call.To)
		switch call.Data {
		case "0x8da5cb5b":
			*e.Result.(*string) = "0x000000000000000000000000538c4f2afa012911851dadf0655cb61377e7a8eb"
		case "0x01ffc9a77f5828d000000000000000000000000000000000000000000000000000000000":
			*e.Result.(*string) = "0x0000000000000000000000000000000000000000000000000000000000000001"
		default:
			t.Fatalf("unexpected calldata %v", call.Data)
		}
		return nil
	}).Twice()

	var client IERC173 = New(c)
	owner, err := client.Owner(t.Context(), nil, erc5313.NewOwnerRequest(contract))
	require.NoError(t, err)
	require.True(t, owner.Equal(types.MustNewAddressFromHex("0x538c4f2afa012911851dadf0655cb61377e7a8eb")))
	supported, err := client.SupportsInterface(t.Context(), nil, erc165.NewSupportsInterfaceRequest(contract, InterfaceID))
	require.NoError(t, err)
	require.True(t, supported)
}

func TestTransferOwnershipSendsCalldata(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")

	for _, tc := range []struct {
		name     string
		newOwner *types.Address
		calldata string
	}{
		{"transfer", types.MustNewAddressFromHex("0x000000000000000000000000000000000000beef"), "0xf2fde38b000000000000000000000000000000000000000000000000000000000000beef"},
		{"renounce", types.MustNewAddressFromHex("0x0000000000000000000000000000000000000000"), "0xf2fde38b0000000000000000000000000000000000000000000000000000000000000000"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
				WithChainID(big.NewInt(1)).
				WithNonce(7).
				WithGasLimit(40_000).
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

			signed, err := NewERC173Writer(c).TransferOwnership(t.Context(), bind.NewTransactOptions(key, tmpl), NewTransferOwnershipRequest(contract, tc.newOwner))
			require.NoError(t, err)
			hash, err := signed.Hash()
			require.NoError(t, err)
			require.Equal(t, uint64(7), signed.AddressNonce())
			require.Equal(t, core.Keccak256(raw).String(), hash.String())

			decoded, err := core.DecodeTransaction(raw)
			require.NoError(t, err)
			require.True(t, decoded.(*core.DynamicFeeTx).To.Equal(contract))
			require.Equal(t, tc.calldata, encoding.Hex.EncodePrefixed(decoded.(*core.DynamicFeeTx).Data))
		})
	}
}

func TestTransferOwnershipMapsOwnableReverts(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	zero := types.MustNewAddressFromHex("0x0000000000000000000000000000000000000000")

	for _, tc := range []struct {
		name   string
		revert string
		want   error
	}{
		{"not the owner", "0x118cdaa7000000000000000000000000000000000000000000000000000000000000beef", ErrUnauthorizedAccount},
		{"zero owner rejected", "0x1e4fbdf70000000000000000000000000000000000000000000000000000000000000000", ErrInvalidOwner},
		{"other", "0xdeadbeef", ErrUnknown},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
				WithChainID(big.NewInt(1)).
				WithNonce(3).
				WithGasFeeCap(big.NewInt(30_000_000_000)).
				WithGasTipCap(big.NewInt(1_000_000_000))

			c := mocks.NewClient(t)
			c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
				require.Equal(t, rpc.MethodETHEstimateGas, elems.GetMethod(0))
				return fmt.Errorf("rpc: %s: %w", rpc.MethodETHEstimateGas, &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"` + tc.revert + `"`)})
			}).Once()

			signed, err := NewERC173Writer(c).TransferOwnership(t.Context(), bind.NewTransactOptions(key, tmpl), NewTransferOwnershipRequest(contract, zero))
			require.ErrorIs(t, err, tc.want)
			require.ErrorContains(t, err, "erc173: transferOwnership: ")
			var rpcErr *rpc.ResponseError
			require.ErrorAs(t, err, &rpcErr)
			require.Nil(t, signed)
		})
	}
}

func TestTransferOwnershipReturnsSignedTxOnBroadcastFailure(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(1)).
		WithNonce(11).
		WithGasLimit(40_000).
		WithGasFeeCap(big.NewInt(30_000_000_000)).
		WithGasTipCap(big.NewInt(1_000_000_000))

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: -32000, Message: "nonce too low"}).Twice()

	signed, err := NewERC173Writer(c).TransferOwnership(t.Context(), bind.NewTransactOptions(key, tmpl), NewTransferOwnershipRequest(types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111"), types.MustNewAddressFromHex("0x000000000000000000000000000000000000beef")))
	require.ErrorContains(t, err, "erc173: transferOwnership: ")
	require.ErrorContains(t, err, "nonce too low")
	require.NotErrorIs(t, err, ErrUnknown)
	require.NotNil(t, signed)
	require.Equal(t, uint64(11), signed.AddressNonce())
}

func TestTransferOwnershipRejectsInvalidRequestWithoutRPC(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	client := NewERC173Writer(mocks.NewClient(t))
	opts := bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil))

	for _, req := range []*TransferOwnershipRequest{nil, NewTransferOwnershipRequest(nil, types.MustNewAddressFromHex("0x000000000000000000000000000000000000beef")), NewTransferOwnershipRequest(types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111"), nil)} {
		signed, err := client.TransferOwnership(t.Context(), opts, req)
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
		require.ErrorContains(t, err, "erc173: transferOwnership: ")
		require.Nil(t, signed)
	}
}
