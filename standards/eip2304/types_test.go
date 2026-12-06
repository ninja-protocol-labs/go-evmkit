package eip2304

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestRequests(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	node := types.MustNewHashFromHex("0x43fcd34d8589090581e1d2bdcf5dc17feb05b2006401fb1c3fdded335a465b51")
	script := []byte{0x00, 0x14}

	require.Equal(t, &AddrRequest{Contract: contract, Node: node, CoinType: CoinTypeBitcoin}, NewAddrRequest(contract, node, CoinTypeBitcoin))
	require.Equal(t, &SetAddrRequest{Contract: contract, Node: node, CoinType: CoinTypeDogecoin, Addr: script}, NewSetAddrRequest(contract, node, CoinTypeDogecoin, script))
	require.Equal(t, &AddressChangedEvent{Contract: contract, Node: node, CoinType: big.NewInt(60), NewAddress: script}, NewAddressChangedEvent(contract, node, big.NewInt(60), script))
	require.NoError(t, NewAddrRequest(contract, node, ^uint64(0)).Validate())
	require.NoError(t, NewSetAddrRequest(contract, node, CoinTypeEthereum, nil).Validate())

	for _, tc := range []struct {
		req  interface{ Validate() error }
		want string
	}{
		{(*AddrRequest)(nil), "invalid request: request is nil"},
		{NewAddrRequest(nil, node, 0), "invalid request: contract is nil"},
		{NewAddrRequest(contract, nil, 0), "invalid request: node is nil"},
		{(*SetAddrRequest)(nil), "invalid request: request is nil"},
		{NewSetAddrRequest(nil, node, 0, script), "invalid request: contract is nil"},
		{NewSetAddrRequest(contract, nil, 0, script), "invalid request: node is nil"},
	} {
		err := tc.req.Validate()
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
		require.EqualError(t, err, tc.want)
	}
}
