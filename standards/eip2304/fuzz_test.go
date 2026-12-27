package eip2304

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// go test -run '^$' -fuzz '^FuzzParseAddressRoundTrips$' -fuzztime=10s ./standards/eip2304
func FuzzParseAddressRoundTrips(f *testing.F) {
	for _, seed := range []struct {
		coinType uint64
		text     string
	}{
		{CoinTypeBitcoin, "1A1zP1eP5QGefi2DMPTfTL5SLmv7DivfNa"},
		{CoinTypeBitcoin, "bc1p0xlxvlhemja6c4dqv22uapctqupfhlxm9h8z3k2e72q4k9hcz7vqzk5jj0"},
		{CoinTypeLitecoin, "MQMcJhpWHYVeQArcZR3sBgyPZxxRtnH441"},
		{CoinTypeEthereum, "0x314159265dD8dbb310642f98f50C066173C1259b"},
		{CoinTypeRootstock, "0x5aaEB6053f3e94c9b9a09f33669435E7ef1bEAeD"},
		{CoinTypeRipple, "X7qvLs7gSnNoKvZzNWUT2e8st17QPY64PPe7zriLNuJszeg"},
		{CoinTypeBitcoinCash, "bitcoincash:ppm2qsznhks23z7629mms6s4cwef74vcwvn0h829pq"},
		{CoinTypeBinance, "bnb1grpf0955h0ykzq3ar5nmum7y6gdfl6lxfn46h2"},
		{9999, ""},
	} {
		f.Add(seed.coinType, seed.text)
	}

	f.Fuzz(func(t *testing.T, coinType uint64, text string) {
		onchain, err := ParseAddress(coinType, text)
		if err != nil {
			require.Nil(t, onchain)
			return
		}
		canonical, err := FormatAddress(coinType, onchain)
		require.NoError(t, err, "%d %q -> %x", coinType, text, onchain)
		again, err := ParseAddress(coinType, canonical)
		require.NoError(t, err, canonical)
		require.Equal(t, onchain, again)
	})
}

// go test -run '^$' -fuzz '^FuzzFormatAddressRoundTrips$' -fuzztime=10s ./standards/eip2304
func FuzzFormatAddressRoundTrips(f *testing.F) {
	for _, seed := range []struct {
		coinType uint64
		onchain  []byte
	}{
		{CoinTypeBitcoin, []byte{0x76, 0xa9, 0x14, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 0x88, 0xac}},
		{CoinTypeBitcoin, []byte{0x51, 0x02, 0xab, 0xcd}},
		{CoinTypeBitcoinCash, []byte{0xa9, 0x14, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 0x87}},
		{CoinTypeRootstock, make([]byte, 20)},
		{CoinTypeRipple, make([]byte, 21)},
		{CoinTypeBinance, make([]byte, 20)},
	} {
		f.Add(seed.coinType, seed.onchain)
	}

	f.Fuzz(func(t *testing.T, coinType uint64, onchain []byte) {
		text, err := FormatAddress(coinType, onchain)
		if err != nil {
			require.Empty(t, text)
			return
		}
		parsed, err := ParseAddress(coinType, text)
		require.NoError(t, err, "%d %x -> %q", coinType, onchain, text)
		require.Equal(t, onchain, parsed)
	})
}

// go test -run '^$' -fuzz '^FuzzSetAddrCalldataRoundTrips$' -fuzztime=10s ./standards/eip2304
func FuzzSetAddrCalldataRoundTrips(f *testing.F) {
	f.Add(make([]byte, 32), uint64(0), []byte{0x00, 0x14})
	f.Add([]byte{0x01}, ^uint64(0), []byte{})

	f.Fuzz(func(t *testing.T, nodeWord []byte, coinType uint64, addr []byte) {
		node := types.NewHashFromBytes(nodeWord)
		calldata, err := EncodeSetAddr(node, coinType, addr)
		require.NoError(t, err)
		require.Equal(t, setAddrFn.SelectorBytes(), calldata[:4])
		args, err := abi.Unpack(setAddrFn.Inputs(), calldata[4:])
		require.NoError(t, err)
		require.Equal(t, node.Bytes(), args[0])
		decodedCoinType, ok := args[1].(*big.Int)
		require.True(t, ok)
		require.Zero(t, decodedCoinType.Cmp(new(big.Int).SetUint64(coinType)))
		require.Equal(t, len(addr), len(args[2].([]byte)))
		require.Equal(t, encoding.Hex.Encode(addr), encoding.Hex.Encode(args[2].([]byte)))

		ret, err := abi.Pack(addrFn.Outputs(), addr)
		require.NoError(t, err)
		decoded, err := DecodeAddr(ret)
		require.NoError(t, err)
		require.Equal(t, encoding.Hex.Encode(addr), encoding.Hex.Encode(decoded))
	})
}
