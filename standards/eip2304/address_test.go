package eip2304

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestSpecVectors(t *testing.T) {
	for _, v := range []struct {
		coinType  uint64
		text      string
		onchain   string
		canonical string
	}{
		{CoinTypeBitcoin, "1A1zP1eP5QGefi2DMPTfTL5SLmv7DivfNa", "76a91462e907b15cbf27d5425399ebf6f0fb50ebb88f1888ac", "1A1zP1eP5QGefi2DMPTfTL5SLmv7DivfNa"},
		{CoinTypeBitcoin, "3Ai1JZ8pdJb2ksieUV8FsxSNVJCpoPi8W6", "a91462e907b15cbf27d5425399ebf6f0fb50ebb88f1887", "3Ai1JZ8pdJb2ksieUV8FsxSNVJCpoPi8W6"},
		{CoinTypeBitcoin, "BC1QW508D6QEJXTDG4Y5R3ZARVARY0C5XW7KV8F3T4", "0014751e76e8199196d454941c45d1b3a323f1433bd6", "bc1qw508d6qejxtdg4y5r3zarvary0c5xw7kv8f3t4"},
		{CoinTypeLitecoin, "LaMT348PWRnrqeeWArpwQPbuanpXDZGEUz", "76a914a5f4d12ce3685781b227c1f39548ddef429e978388ac", "LaMT348PWRnrqeeWArpwQPbuanpXDZGEUz"},
		{CoinTypeLitecoin, "MQMcJhpWHYVeQArcZR3sBgyPZxxRtnH441", "a914b48297bff5dadecc5f36145cec6a5f20d57c8f9b87", "MQMcJhpWHYVeQArcZR3sBgyPZxxRtnH441"},
		{CoinTypeLitecoin, "ltc1qdp7p2rpx4a2f80h7a4crvppczgg4egmv5c78w8", "0014687c150c26af5493befeed7036043812115ca36c", "ltc1qdp7p2rpx4a2f80h7a4crvppczgg4egmv5c78w8"},
		{CoinTypeDogecoin, "DBXu2kgc3xtvCUWFcxFE3r9hEYgmuaaCyD", "76a9144620b70031f0e9437e374a2100934fba4911046088ac", "DBXu2kgc3xtvCUWFcxFE3r9hEYgmuaaCyD"},
		{CoinTypeDogecoin, "AF8ekvSf6eiSBRspJjnfzK6d1EM6pnPq3G", "a914f8f5d99a9fc21aa676e74d15e7b8134557615bda87", "AF8ekvSf6eiSBRspJjnfzK6d1EM6pnPq3G"},
		{CoinTypeMonacoin, "MHxgS2XMXjeJ4if2PRRbWYcdwZPWfdwaDT", "76a9146e5bb7226a337fe8307b4192ae5c3fab9fa9edf588ac", "MHxgS2XMXjeJ4if2PRRbWYcdwZPWfdwaDT"},
		{CoinTypeEthereum, "0x314159265dD8dbb310642f98f50C066173C1259b", "314159265dd8dbb310642f98f50c066173c1259b", "0x314159265dD8dbb310642f98f50C066173C1259b"},
		{CoinTypeEthereumClassic, "0x314159265dD8dbb310642f98f50C066173C1259b", "314159265dd8dbb310642f98f50c066173c1259b", "0x314159265dD8dbb310642f98f50C066173C1259b"},
		{CoinTypeRootstock, "0x5aaEB6053f3e94c9b9a09f33669435E7ef1bEAeD", "5aaeb6053f3e94c9b9a09f33669435e7ef1beaed", "0x5aaEB6053f3e94c9b9a09f33669435E7ef1bEAeD"},
		{CoinTypeRipple, "rf1BiGeXwwQoi8Z2ueFYTEXSwuJYfV2Jpn", "004b4e9c06f24296074f7bc48f92a97916c6dc5ea9", "rf1BiGeXwwQoi8Z2ueFYTEXSwuJYfV2Jpn"},
		{CoinTypeRipple, "X7qvLs7gSnNoKvZzNWUT2e8st17QPY64PPe7zriLNuJszeg", "05444b4e9c06f24296074f7bc48f92a97916c6dc5ea9000000000000000000", "X7qvLs7gSnNoKvZzNWUT2e8st17QPY64PPe7zriLNuJszeg"},
		{CoinTypeBitcoinCash, "1BpEi6DfDAUFd7GtittLSdBeYJvcoaVggu", "76a91476a04053bda0a88bda5177b86a15c3b29f55987388ac", "bitcoincash:qpm2qsznhks23z7629mms6s4cwef74vcwvy22gdx6a"},
		{CoinTypeBitcoinCash, "bitcoincash:qpm2qsznhks23z7629mms6s4cwef74vcwvy22gdx6a", "76a91476a04053bda0a88bda5177b86a15c3b29f55987388ac", "bitcoincash:qpm2qsznhks23z7629mms6s4cwef74vcwvy22gdx6a"},
		{CoinTypeBitcoinCash, "3CWFddi6m4ndiGyKqzYvsFYagqDLPVMTzC", "a91476a04053bda0a88bda5177b86a15c3b29f55987387", "bitcoincash:ppm2qsznhks23z7629mms6s4cwef74vcwvn0h829pq"},
		{CoinTypeBitcoinCash, "bitcoincash:ppm2qsznhks23z7629mms6s4cwef74vcwvn0h829pq", "a91476a04053bda0a88bda5177b86a15c3b29f55987387", "bitcoincash:ppm2qsznhks23z7629mms6s4cwef74vcwvn0h829pq"},
		{CoinTypeBinance, "bnb1grpf0955h0ykzq3ar5nmum7y6gdfl6lxfn46h2", "40c2979694bbc961023d1d27be6fc4d21a9febe6", "bnb1grpf0955h0ykzq3ar5nmum7y6gdfl6lxfn46h2"},
	} {
		onchain, err := ParseAddress(v.coinType, v.text)
		require.NoError(t, err, v.text)
		require.Equal(t, v.onchain, encoding.Hex.Encode(onchain), v.text)
		text, err := FormatAddress(v.coinType, onchain)
		require.NoError(t, err, v.text)
		require.Equal(t, v.canonical, text)
	}
}

func TestSegwitVersionsFollowBIP350(t *testing.T) {
	for _, v := range []struct {
		text    string
		onchain string
	}{
		{"bc1qrp33g0q5c5txsp9arysrx4k6zdkfs4nce4xj0gdcccefvpysxf3qccfmv3", "00201863143c14c5166804bd19203356da136c985678cd4d27a1b8c6329604903262"},
		{"bc1pw508d6qejxtdg4y5r3zarvary0c5xw7kw508d6qejxtdg4y5r3zarvary0c5xw7kt5nd6y", "5128751e76e8199196d454941c45d1b3a323f1433bd6751e76e8199196d454941c45d1b3a323f1433bd6"},
		{"BC1SW50QGDZ25J", "6002751e"},
		{"bc1zw508d6qejxtdg4y5r3zarvaryvaxxpcs", "5210751e76e8199196d454941c45d1b3a323"},
		{"bc1p0xlxvlhemja6c4dqv22uapctqupfhlxm9h8z3k2e72q4k9hcz7vqzk5jj0", "512079be667ef9dcbbac55a06295ce870b07029bfcdb2dce28d959f2815b16f81798"},
	} {
		onchain, err := ParseAddress(CoinTypeBitcoin, v.text)
		require.NoError(t, err, v.text)
		require.Equal(t, v.onchain, encoding.Hex.Encode(onchain), v.text)
		text, err := FormatAddress(CoinTypeBitcoin, onchain)
		require.NoError(t, err)
		require.Equal(t, strings.ToLower(v.text), text)
	}
}

func TestParseAddressRejects(t *testing.T) {
	for _, v := range []struct {
		coinType uint64
		text     string
	}{
		{CoinTypeEthereum, "0x314159265dD8dbb310642f98f50C066173C1259B"},
		{CoinTypeRootstock, "0x314159265dD8dbb310642f98f50C066173C1259b"},
		{CoinTypeEthereum, "0X314159265DD8DBB310642F98F50C066173C1259B"},
		{CoinTypeEthereum, "314159265dd8dbb310642f98f50c066173c1259b"},
		{CoinTypeEthereum, "0x314159265dd8dbb310642f98f50c066173c125"},
		{CoinTypeEthereum, "0x314159265dd8dbb310642f98f50c066173c1259g"},
		{CoinTypeBitcoin, "bc1p0xlxvlhemja6c4dqv22uapctqupfhlxm9h8z3k2e72q4k9hcz7vqh2y7hd"},
		{CoinTypeBitcoin, "bc1qw508d6qejxtdg4y5r3zarvary0c5xw7kemeawh"},
		{CoinTypeBitcoin, "BC130XLXVLHEMJA6C4DQV22UAPCTQUPFHLXM9H8Z3K2E72Q4K9HCZ7VQ7ZWS8R"},
		{CoinTypeBitcoin, "bc1pw5dgrnzv"},
		{CoinTypeBitcoin, "BC1QR508D6QEJXTDG4Y5R3ZARVARYV98GJ9P"},
		{CoinTypeBitcoin, "bc1qw508d6qejxtdg4y5r3zarvary0c5xw7kv8f3t5"},
		{CoinTypeBitcoin, "bC1qw508d6qejxtdg4y5r3zarvary0c5xw7kv8f3t4"},
		{CoinTypeBitcoin, "tb1qw508d6qejxtdg4y5r3zarvary0c5xw7kxpjzsx"},
		{CoinTypeBitcoin, "1A1zP1eP5QGefi2DMPTfTL5SLmv7DivfNb"},
		{CoinTypeBitcoin, "LaMT348PWRnrqeeWArpwQPbuanpXDZGEUz"},
		{CoinTypeBitcoin, ""},
		{CoinTypeDogecoin, "bc1qw508d6qejxtdg4y5r3zarvary0c5xw7kv8f3t4"},
		{CoinTypeMonacoin, "DBXu2kgc3xtvCUWFcxFE3r9hEYgmuaaCyD"},
		{CoinTypeRipple, "rf1BiGeXwwQoi8Z2ueFYTEXSwuJYfV2Jp0"},
		{CoinTypeRipple, "rf1BiGeXwwQoi8Z2ueFYTEXSwuJYfV2Jpm"},
		{CoinTypeRipple, "1A1zP1eP5QGefi2DMPTfTL5SLmv7DivfNa"},
		{CoinTypeBitcoinCash, "bitcoincash:qpm2qsznhks23z7629mms6s4cwef74vcwvy22gdx6b"},
		{CoinTypeBitcoinCash, "bchtest:qpm2qsznhks23z7629mms6s4cwef74vcwvy22gdx6a"},
		{CoinTypeBitcoinCash, "bitcoincash:Qpm2qsznhks23z7629mms6s4cwef74vcwvy22gdx6a"},
		{CoinTypeBitcoinCash, "bitcoincash:"},
		{CoinTypeBitcoinCash, "bitcoincash:qpm2qsznhks23z7629mms6s4cwef74vcwvy22gdx6o"},
		{CoinTypeBinance, "bc1qw508d6qejxtdg4y5r3zarvary0c5xw7kv8f3t4"},
		{CoinTypeBinance, "bnb1grpf0955h0ykzq3ar5nmum7y6gdfl6lxfn46h3"},
	} {
		onchain, err := ParseAddress(v.coinType, v.text)
		require.ErrorIs(t, err, ErrInvalidAddress, v.text)
		require.Nil(t, onchain, v.text)
	}

	for _, coinType := range []uint64{1, 9999, 0x8000000a, ^uint64(0)} {
		_, err := ParseAddress(coinType, "0x314159265dD8dbb310642f98f50C066173C1259b")
		require.ErrorIs(t, err, ErrUnsupportedCoinType)
		require.NotErrorIs(t, err, ErrInvalidAddress)
	}
}

func TestParseAddressAcceptsSingleCaseHex(t *testing.T) {
	lower, err := ParseAddress(CoinTypeEthereum, "0x314159265dd8dbb310642f98f50c066173c1259b")
	require.NoError(t, err)
	upper, err := ParseAddress(CoinTypeEthereum, "0x314159265DD8DBB310642F98F50C066173C1259B")
	require.NoError(t, err)
	require.Equal(t, lower, upper)
	rootstock, err := ParseAddress(CoinTypeRootstock, "0x5AAEB6053F3E94C9B9A09F33669435E7EF1BEAED")
	require.NoError(t, err)
	require.Equal(t, "5aaeb6053f3e94c9b9a09f33669435e7ef1beaed", encoding.Hex.Encode(rootstock))

	ethereum, err := FormatAddress(CoinTypeEthereum, rootstock)
	require.NoError(t, err)
	require.Equal(t, "0x5aAeb6053F3E94C9b9A09f33669435E7Ef1BeAed", ethereum)
	checksummed, err := FormatAddress(CoinTypeRootstock, rootstock)
	require.NoError(t, err)
	require.Equal(t, "0x5aaEB6053f3e94c9b9a09f33669435E7ef1bEAeD", checksummed)
	require.NotEqual(t, ethereum, checksummed)
}

func TestParseCashAddrWithoutPrefix(t *testing.T) {
	bare, err := ParseAddress(CoinTypeBitcoinCash, "qpm2qsznhks23z7629mms6s4cwef74vcwvy22gdx6a")
	require.NoError(t, err)
	upper, err := ParseAddress(CoinTypeBitcoinCash, "BITCOINCASH:QPM2QSZNHKS23Z7629MMS6S4CWEF74VCWVY22GDX6A")
	require.NoError(t, err)
	require.Equal(t, "76a91476a04053bda0a88bda5177b86a15c3b29f55987388ac", encoding.Hex.Encode(bare))
	require.Equal(t, bare, upper)
}

func TestFormatAddressRejects(t *testing.T) {
	for _, v := range []struct {
		coinType uint64
		onchain  string
	}{
		{CoinTypeEthereum, "314159265dd8dbb310642f98f50c066173c125"},
		{CoinTypeEthereum, ""},
		{CoinTypeRootstock, "00314159265dd8dbb310642f98f50c066173c1259b"},
		{CoinTypeBinance, "40c2979694bbc961023d1d27be6fc4d21a9feb"},
		{CoinTypeRipple, "4b4e9c06f24296074f7bc48f92a97916c6dc5ea9"},
		{CoinTypeRipple, "014b4e9c06f24296074f7bc48f92a97916c6dc5ea9"},
		{CoinTypeBitcoin, "76a91462e907b15cbf27d5425399ebf6f0fb50ebb88f1888ad"},
		{CoinTypeBitcoin, "a91362e907b15cbf27d5425399ebf6f0fb50ebb88f1887"},
		{CoinTypeBitcoin, "0013751e76e8199196d454941c45d1b3a323f1433bd6"},
		{CoinTypeBitcoin, "0010751e76e8199196d454941c45d1b3a323"},
		{CoinTypeBitcoin, "6101751e"},
		{CoinTypeBitcoin, "5101aa"},
		{CoinTypeBitcoin, ""},
		{CoinTypeDogecoin, "0014751e76e8199196d454941c45d1b3a323f1433bd6"},
		{CoinTypeBitcoinCash, "0014751e76e8199196d454941c45d1b3a323f1433bd6"},
	} {
		onchain, err := encoding.Hex.Decode(v.onchain)
		require.NoError(t, err)
		text, err := FormatAddress(v.coinType, onchain)
		require.ErrorIs(t, err, ErrInvalidAddress, v.onchain)
		require.Empty(t, text)
	}

	_, err := FormatAddress(0x8000000a, make([]byte, 20))
	require.ErrorIs(t, err, ErrUnsupportedCoinType)
}

func TestLitecoinFormatsItsOwnP2SHVersion(t *testing.T) {
	legacy, err := ParseAddress(CoinTypeLitecoin, "3CWFddi6m4ndiGyKqzYvsFYagqDLPVMTzC")
	require.NoError(t, err)
	require.Equal(t, "a91476a04053bda0a88bda5177b86a15c3b29f55987387", encoding.Hex.Encode(legacy))
	text, err := FormatAddress(CoinTypeLitecoin, legacy)
	require.NoError(t, err)
	require.Equal(t, byte('M'), text[0])
	again, err := ParseAddress(CoinTypeLitecoin, text)
	require.NoError(t, err)
	require.Equal(t, legacy, again)
}
