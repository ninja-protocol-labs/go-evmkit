package eip2304

import (
	"testing"

	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestSelectorsAndInterfaceID(t *testing.T) {
	require.Equal(t, "addr(bytes32,uint256)", addrFn.Signature())
	require.Equal(t, "0xf1cb7e06", addrFn.Selector().String())
	require.Equal(t, "setAddr(bytes32,uint256,bytes)", setAddrFn.Signature())
	require.Equal(t, "0x8b95dd71", setAddrFn.Selector().String())
	require.Equal(t, "0xf1cb7e06", AddressInterfaceID.String())
	require.Equal(t, erc165.NewInterfaceID(addrFn.Selector()), AddressInterfaceID)
	require.Equal(t, "AddressChanged(bytes32,uint256,bytes)", addressChangedEvent.Signature())
	topic0, ok := addressChangedEvent.Topic0()
	require.True(t, ok)
	require.Equal(t, "0x65412581168e88a1e60c6459d7f44ae83ad0832e670826c05a4e2476b57af752", encoding.Hex.EncodePrefixed(topic0[:]))
}

func TestEncodeCalls(t *testing.T) {
	brantly := types.MustNewHashFromHex("0x43fcd34d8589090581e1d2bdcf5dc17feb05b2006401fb1c3fdded335a465b51")
	eth := types.MustNewHashFromHex("0x93cdeb708b7545dc668eb9280176169d1c33cfd8ed6f04690a0bcc88a93fc4ae")

	bitcoin, err := EncodeAddr(brantly, CoinTypeBitcoin)
	require.NoError(t, err)
	require.Equal(t, "0xf1cb7e0643fcd34d8589090581e1d2bdcf5dc17feb05b2006401fb1c3fdded335a465b510000000000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(bitcoin))
	evm, err := EncodeAddr(eth, 0x8000000a)
	require.NoError(t, err)
	require.Equal(t, "0xf1cb7e0693cdeb708b7545dc668eb9280176169d1c33cfd8ed6f04690a0bcc88a93fc4ae000000000000000000000000000000000000000000000000000000008000000a", encoding.Hex.EncodePrefixed(evm))

	script, err := encoding.Hex.Decode("0x76a91462e907b15cbf27d5425399ebf6f0fb50ebb88f1888ac")
	require.NoError(t, err)
	set, err := EncodeSetAddr(eth, CoinTypeBitcoin, script)
	require.NoError(t, err)
	require.Equal(t, "0x8b95dd7193cdeb708b7545dc668eb9280176169d1c33cfd8ed6f04690a0bcc88a93fc4ae00000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000060000000000000000000000000000000000000000000000000000000000000001976a91462e907b15cbf27d5425399ebf6f0fb50ebb88f1888ac00000000000000", encoding.Hex.EncodePrefixed(set))
	cleared, err := EncodeSetAddr(eth, CoinTypeEthereum, nil)
	require.NoError(t, err)
	require.Equal(t, "0x8b95dd7193cdeb708b7545dc668eb9280176169d1c33cfd8ed6f04690a0bcc88a93fc4ae000000000000000000000000000000000000000000000000000000000000003c00000000000000000000000000000000000000000000000000000000000000600000000000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(cleared))

	_, err = EncodeAddr(nil, CoinTypeBitcoin)
	require.EqualError(t, err, "eip2304: encodeAddr: node is nil")
	_, err = EncodeSetAddr(nil, CoinTypeBitcoin, script)
	require.EqualError(t, err, "eip2304: encodeSetAddr: node is nil")
}

func TestDecodeAddr(t *testing.T) {
	ret, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000001600149010587f8364b964fcaa70687216b53bd2cbd79800000000000000000000")
	require.NoError(t, err)
	addr, err := DecodeAddr(ret)
	require.NoError(t, err)
	require.Equal(t, "00149010587f8364b964fcaa70687216b53bd2cbd798", encoding.Hex.Encode(addr))

	unset, err := encoding.Hex.Decode("0x00000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000000")
	require.NoError(t, err)
	addr, err = DecodeAddr(unset)
	require.NoError(t, err)
	require.Empty(t, addr)

	for _, data := range [][]byte{nil, {}, ret[:31], ret[:64], unset[:32]} {
		_, err = DecodeAddr(data)
		require.ErrorContains(t, err, "eip2304: decodeAddr: ")
	}
}
