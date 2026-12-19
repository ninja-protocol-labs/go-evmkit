package eip2304

import (
	"context"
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
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestAddrSendsCalldataAndDecodes(t *testing.T) {
	resolver := types.MustNewAddressFromHex("0x231b0Ee14048e9dCcD1d247744d114a4EB5E8E63")
	brantly := types.MustNewHashFromHex("0x43fcd34d8589090581e1d2bdcf5dc17feb05b2006401fb1c3fdded335a465b51")
	block := "0x195693e"
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		require.Equal(t, rpc.MethodETHCall, e.Method)
		call := e.Params.([]any)[0].(*rpc.CallArgs)
		require.Equal(t, resolver.String(), call.To)
		switch call.Data {
		case "0xf1cb7e0643fcd34d8589090581e1d2bdcf5dc17feb05b2006401fb1c3fdded335a465b510000000000000000000000000000000000000000000000000000000000000000":
			require.Equal(t, block, e.Params.([]any)[1])
			*e.Result.(*string) = "0x0000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000001600149010587f8364b964fcaa70687216b53bd2cbd79800000000000000000000"
		case "0x01ffc9a7f1cb7e0600000000000000000000000000000000000000000000000000000000":
			*e.Result.(*string) = "0x0000000000000000000000000000000000000000000000000000000000000001"
		default:
			t.Fatalf("unexpected calldata %v", call.Data)
		}
		return nil
	}).Twice()

	var client IEIP2304 = New(c)
	addr, err := client.Addr(t.Context(), bind.NewCallOptions().WithBlock(block), NewAddrRequest(resolver, brantly, CoinTypeBitcoin))
	require.NoError(t, err)
	require.Equal(t, "00149010587f8364b964fcaa70687216b53bd2cbd798", encoding.Hex.Encode(addr))
	text, err := FormatAddress(CoinTypeBitcoin, addr)
	require.NoError(t, err)
	require.Equal(t, "bc1qjqg9slurvjukfl92wp58y94480fvh4uc2pwa6n", text)
	supported, err := client.SupportsInterface(t.Context(), nil, erc165.NewSupportsInterfaceRequest(resolver, AddressInterfaceID))
	require.NoError(t, err)
	require.True(t, supported)
}

func TestAddrErrors(t *testing.T) {
	resolver := types.MustNewAddressFromHex("0x231b0Ee14048e9dCcD1d247744d114a4EB5E8E63")
	node := types.MustNewHashFromHex("0x43fcd34d8589090581e1d2bdcf5dc17feb05b2006401fb1c3fdded335a465b51")

	transport := errors.New("dial tcp: connection refused")
	broken := mocks.NewClient(t)
	broken.EXPECT().Call(mock.Anything, mock.Anything).Return(transport).Once()
	addr, err := NewEIP2304Reader(broken).Addr(t.Context(), nil, NewAddrRequest(resolver, node, CoinTypeBitcoin))
	require.ErrorIs(t, err, transport)
	require.ErrorContains(t, err, "eip2304: addr: ")
	require.Nil(t, addr)

	reverting := mocks.NewClient(t)
	reverting.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: 3, Message: "execution reverted"}).Once()
	_, err = NewEIP2304Reader(reverting).Addr(t.Context(), nil, NewAddrRequest(resolver, node, CoinTypeBitcoin))
	var rpcErr *rpc.ResponseError
	require.ErrorAs(t, err, &rpcErr)

	eoa := mocks.NewClient(t)
	eoa.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*string) = "0x"
		return nil
	}).Once()
	addr, err = NewEIP2304Reader(eoa).Addr(t.Context(), nil, NewAddrRequest(resolver, node, CoinTypeBitcoin))
	require.ErrorContains(t, err, "eip2304: addr: eip2304: decodeAddr: ")
	require.Nil(t, addr)
}

func TestSetAddrSendsCalldata(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	resolver := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	eth := types.MustNewHashFromHex("0x93cdeb708b7545dc668eb9280176169d1c33cfd8ed6f04690a0bcc88a93fc4ae")
	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(1)).
		WithNonce(7).
		WithGasLimit(80_000).
		WithGasFeeCap(big.NewInt(30_000_000_000)).
		WithGasTipCap(big.NewInt(1_000_000_000))
	opts := bind.NewTransactOptions(key, tmpl)

	var raws [][]byte
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		require.Equal(t, rpc.MethodETHSendRawTransaction, e.Method)
		raw, err := encoding.Hex.Decode(e.Params.([]any)[0].(string))
		require.NoError(t, err)
		raws = append(raws, raw)
		*e.Result.(*string) = core.Keccak256(raw).String()
		return nil
	}).Twice()
	client := NewEIP2304Writer(c)

	script, err := ParseAddress(CoinTypeBitcoin, "1A1zP1eP5QGefi2DMPTfTL5SLmv7DivfNa")
	require.NoError(t, err)
	setTx, err := client.SetAddr(t.Context(), opts, NewSetAddrRequest(resolver, eth, CoinTypeBitcoin, script))
	require.NoError(t, err)
	setHash, err := setTx.Hash()
	require.NoError(t, err)
	signed, err := client.SetAddr(t.Context(), opts, NewSetAddrRequest(resolver, eth, CoinTypeEthereum, nil))
	require.NoError(t, err)
	clearHash, err := signed.Hash()
	require.NoError(t, err)
	require.Equal(t, uint64(7), signed.AddressNonce())

	require.Len(t, raws, 2)
	require.Equal(t, core.Keccak256(raws[0]).String(), setHash.String())
	require.Equal(t, core.Keccak256(raws[1]).String(), clearHash.String())
	var calldata []string
	for _, raw := range raws {
		decoded, err := core.DecodeTransaction(raw)
		require.NoError(t, err)
		require.True(t, decoded.(*core.DynamicFeeTx).To.Equal(resolver))
		calldata = append(calldata, encoding.Hex.EncodePrefixed(decoded.(*core.DynamicFeeTx).Data))
	}
	require.Equal(t, []string{
		"0x8b95dd7193cdeb708b7545dc668eb9280176169d1c33cfd8ed6f04690a0bcc88a93fc4ae00000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000060000000000000000000000000000000000000000000000000000000000000001976a91462e907b15cbf27d5425399ebf6f0fb50ebb88f1888ac00000000000000",
		"0x8b95dd7193cdeb708b7545dc668eb9280176169d1c33cfd8ed6f04690a0bcc88a93fc4ae000000000000000000000000000000000000000000000000000000000000003c00000000000000000000000000000000000000000000000000000000000000600000000000000000000000000000000000000000000000000000000000000000",
	}, calldata)
}

func TestSetAddrReturnsSignedTxOnBroadcastFailure(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	resolver := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(1)).
		WithNonce(11).
		WithGasLimit(80_000).
		WithGasFeeCap(big.NewInt(30_000_000_000)).
		WithGasTipCap(big.NewInt(1_000_000_000))

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: -32000, Message: "nonce too low"}).Twice()

	signed, err := NewEIP2304Writer(c).SetAddr(t.Context(), bind.NewTransactOptions(key, tmpl), NewSetAddrRequest(resolver, types.MustNewHashFromHex("0x93cdeb708b7545dc668eb9280176169d1c33cfd8ed6f04690a0bcc88a93fc4ae"), CoinTypeDogecoin, []byte{0x76}))
	require.ErrorContains(t, err, "eip2304: setAddr: ")
	require.ErrorContains(t, err, "nonce too low")
	require.NotNil(t, signed)
	require.Equal(t, uint64(11), signed.AddressNonce())
}

func TestInvalidRequestsDoNotCallRPC(t *testing.T) {
	resolver := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	node := types.MustNewHashFromHex("0x93cdeb708b7545dc668eb9280176169d1c33cfd8ed6f04690a0bcc88a93fc4ae")
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	client := New(mocks.NewClient(t))

	for _, req := range []*AddrRequest{nil, NewAddrRequest(nil, node, 0), NewAddrRequest(resolver, nil, 0)} {
		_, err = client.Addr(t.Context(), nil, req)
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
		require.ErrorContains(t, err, "eip2304: addr: ")
	}
	for _, req := range []*SetAddrRequest{nil, NewSetAddrRequest(nil, node, 0, nil), NewSetAddrRequest(resolver, nil, 0, nil)} {
		signed, err := client.SetAddr(t.Context(), bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), req)
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
		require.ErrorContains(t, err, "eip2304: setAddr: ")
		require.Nil(t, signed)
	}
}
