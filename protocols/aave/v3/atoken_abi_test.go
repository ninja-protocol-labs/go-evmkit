package v3

import (
	"fmt"
	"math/big"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestATokenFunctionSelectors(t *testing.T) {
	for _, tc := range []struct {
		name string
		fn   *abi.Function
		want string
	}{
		{"underlyingAssetAddressFn", underlyingAssetAddressFn, "0xb16a19de"},
		{"reserveTreasuryAddressFn", reserveTreasuryAddressFn, "0xae167335"},
		{"getIncentivesControllerFn", getIncentivesControllerFn, "0x75d26413"},
		{"scaledBalanceOfFn", scaledBalanceOfFn, "0x1da24f3e"},
		{"getScaledUserBalanceAndSupplyFn", getScaledUserBalanceAndSupplyFn, "0x0afbcdc9"},
		{"scaledTotalSupplyFn", scaledTotalSupplyFn, "0xb1bf962d"},
		{"getPreviousIndexFn", getPreviousIndexFn, "0xe0753986"},
	} {
		sel := tc.fn.Selector()
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(sel[:]), tc.name)
	}
}

func TestATokenEventTopics(t *testing.T) {
	for _, tc := range []struct {
		name  string
		event *abi.Event
		want  string
		count int
	}{
		{"balanceTransferEvent", balanceTransferEvent, "0x4beccb90f994c31aced7a23b5611020728a23d8ec5cddd1a3e9d97b96fda8666", 3},
		{"scaledMintEvent", scaledMintEvent, "0x458f5fa412d0f69b08dd84872b0215675cc67bc1d5b6fd93300a1c3878b86196", 3},
		{"scaledBurnEvent", scaledBurnEvent, "0x4cf25bc1d991c17529c25213d3cc0cda295eeaad5f13f361969b12ea48015f90", 3},
	} {
		topic0, ok := tc.event.Topic0()
		require.True(t, ok, tc.name)
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(topic0[:]), tc.name)
		require.Equal(t, tc.count, tc.event.TopicCount(), tc.name)
	}
}

func TestATokenCalldata(t *testing.T) {
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	word := "000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52"

	require.Equal(t, "0xb16a19de", encoding.Hex.EncodePrefixed(EncodeUnderlyingAssetAddress()))
	require.Equal(t, "0xae167335", encoding.Hex.EncodePrefixed(EncodeReserveTreasuryAddress()))
	require.Equal(t, "0x75d26413", encoding.Hex.EncodePrefixed(EncodeGetIncentivesController()))
	require.Equal(t, "0xb1bf962d", encoding.Hex.EncodePrefixed(EncodeScaledTotalSupply()))
	require.Equal(t, "0x7535d246", encoding.Hex.EncodePrefixed(EncodeProtocolPool()))

	for _, tc := range []struct {
		name   string
		encode func(*types.Address) ([]byte, error)
		want   string
	}{
		{"encodeScaledBalanceOf", EncodeScaledBalanceOf, "0x1da24f3e"},
		{"encodeGetScaledUserBalanceAndSupply", EncodeGetScaledUserBalanceAndSupply, "0x0afbcdc9"},
		{"encodeGetPreviousIndex", EncodeGetPreviousIndex, "0xe0753986"},
	} {
		data, err := tc.encode(user)
		require.NoError(t, err, tc.name)
		require.Equal(t, tc.want+word, encoding.Hex.EncodePrefixed(data), tc.name)
		data, err = tc.encode(nil)
		require.Nil(t, data, tc.name)
		require.ErrorContains(t, err, "aavev3: "+tc.name+": ", tc.name)
	}
}

func TestDecodeATokenResults(t *testing.T) {
	asset := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
	addrWord, err := abi.Pack(abi.NewTypes(abi.Address), asset)
	require.NoError(t, err)
	ray, ok := new(big.Int).SetString("1000000000000000000000000000", 10)
	require.True(t, ok)
	intWord, err := abi.Pack(abi.NewTypes(abi.Uint256), ray)
	require.NoError(t, err)
	pair, err := abi.Pack(getScaledUserBalanceAndSupplyFn.Outputs, big.NewInt(5), big.NewInt(9))
	require.NoError(t, err)

	for name, decode := range map[string]func([]byte) (*types.Address, error){
		"decodeUnderlyingAssetAddress":  DecodeUnderlyingAssetAddress,
		"decodeReserveTreasuryAddress":  DecodeReserveTreasuryAddress,
		"decodeGetIncentivesController": DecodeGetIncentivesController,
	} {
		got, err := decode(addrWord)
		require.NoError(t, err, name)
		require.True(t, got.Equal(asset), name)
		got, err = decode(addrWord[:31])
		require.Nil(t, got, name)
		require.ErrorContains(t, err, "aavev3: "+name+": ", name)
		got, err = decode(append([]byte{0x01}, addrWord[1:]...))
		require.Nil(t, got, name)
		require.ErrorContains(t, err, "aavev3: "+name+": ", name)
	}
	for name, decode := range map[string]func([]byte) (*big.Int, error){
		"decodeScaledBalanceOf":   DecodeScaledBalanceOf,
		"decodeScaledTotalSupply": DecodeScaledTotalSupply,
		"decodeGetPreviousIndex":  DecodeGetPreviousIndex,
	} {
		got, err := decode(intWord)
		require.NoError(t, err, name)
		require.Zero(t, got.Cmp(ray), name)
		got, err = decode(intWord[:31])
		require.Nil(t, got, name)
		require.ErrorContains(t, err, "aavev3: "+name+": ", name)
	}

	got, err := DecodeGetScaledUserBalanceAndSupply(pair)
	require.NoError(t, err)
	require.Equal(t, "5 9", fmt.Sprint(got.ScaledBalance, got.ScaledTotalSupply))
	got, err = DecodeGetScaledUserBalanceAndSupply(pair[:63])
	require.Nil(t, got)
	require.ErrorContains(t, err, "aavev3: decodeGetScaledUserBalanceAndSupply: ")
}

func TestExtractATokenEvents(t *testing.T) {
	aToken := types.MustNewAddressFromHex("0x96e32dE4B1d1617B8c2AE13a88B9cC287239b13f")
	from := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	to := types.MustNewAddressFromHex("0x0A985E1558491B44D2de10c4D212A501FfD6840E")
	transferTopic, ok := balanceTransferEvent.Topic0()
	require.True(t, ok)
	mintTopic, ok := scaledMintEvent.Topic0()
	require.True(t, ok)
	burnTopic, ok := scaledBurnEvent.Topic0()
	require.True(t, ok)
	pair, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256), big.NewInt(100), big.NewInt(1_050))
	require.NoError(t, err)
	triple, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256, abi.Uint256), big.NewInt(100), big.NewInt(3), big.NewInt(1_050))
	require.NoError(t, err)

	logs := []core.Log{
		{Address: aToken, Topics: []*types.Hash{types.NewHashFromBytes([]byte(strings.Repeat("\x11", 32)))}, Data: pair},
		{Address: aToken, Topics: []*types.Hash{types.NewHashFromBytes(transferTopic[:]), types.NewHashFromBytes(from.Bytes()), types.NewHashFromBytes(to.Bytes())}, Data: pair},
		{Address: aToken, Topics: []*types.Hash{types.NewHashFromBytes(mintTopic[:]), types.NewHashFromBytes(from.Bytes()), types.NewHashFromBytes(to.Bytes())}, Data: triple},
		{Address: aToken, Topics: []*types.Hash{types.NewHashFromBytes(burnTopic[:]), types.NewHashFromBytes(from.Bytes()), types.NewHashFromBytes(to.Bytes())}, Data: triple},
		{Address: aToken, Topics: []*types.Hash{types.NewHashFromBytes(transferTopic[:]), types.NewHashFromBytes(from.Bytes())}, Data: pair},
		{Address: aToken},
	}

	transfers, err := ExtractBalanceTransfers(logs)
	require.NoError(t, err)
	require.Len(t, transfers, 1)
	require.True(t, transfers[0].Contract.Equal(aToken))
	require.True(t, transfers[0].From.Equal(from))
	require.True(t, transfers[0].To.Equal(to))
	require.Equal(t, "100 1050", fmt.Sprint(transfers[0].Value, transfers[0].Index))

	mints, err := ExtractScaledMints(logs)
	require.NoError(t, err)
	require.Len(t, mints, 1)
	require.True(t, mints[0].Caller.Equal(from))
	require.True(t, mints[0].OnBehalfOf.Equal(to))
	require.Equal(t, "100 3 1050", fmt.Sprint(mints[0].Value, mints[0].BalanceIncrease, mints[0].Index))

	burns, err := ExtractScaledBurns(logs)
	require.NoError(t, err)
	require.Len(t, burns, 1)
	require.True(t, burns[0].From.Equal(from))
	require.True(t, burns[0].Target.Equal(to))
	require.Equal(t, "100 3 1050", fmt.Sprint(burns[0].Value, burns[0].BalanceIncrease, burns[0].Index))

	logs[1].Data = pair[:32]
	logs[2].Data = triple[:64]
	logs[3].Data = nil
	_, err = ExtractBalanceTransfers(logs)
	require.ErrorContains(t, err, "aavev3: extractBalanceTransfers: logs[1]: ")
	_, err = ExtractScaledMints(logs)
	require.ErrorContains(t, err, "aavev3: extractScaledMints: logs[2]: ")
	_, err = ExtractScaledBurns(logs)
	require.ErrorContains(t, err, "aavev3: extractScaledBurns: logs[3]: ")
}
