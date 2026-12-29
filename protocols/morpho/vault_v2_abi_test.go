package morpho

import (
	"errors"
	"fmt"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestVaultV2SelectorsMatchCast(t *testing.T) {
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	adapter := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	id := types.NewHashFromBytes(make([]byte, 32))
	selector := abi.Selector{0x12, 0x34, 0x56, 0x78}
	pending := []byte{0xde, 0xad, 0xbe, 0xef}
	enc19, err := EncodeVaultV2IsSentinel(user)
	require.NoError(t, err)
	enc20, err := EncodeVaultV2IsAllocator(user)
	require.NoError(t, err)
	enc21, err := EncodeVaultV2IsAdapter(user)
	require.NoError(t, err)
	enc22, err := EncodeVaultV2CanSendShares(user)
	require.NoError(t, err)
	enc23, err := EncodeVaultV2CanReceiveShares(user)
	require.NoError(t, err)
	enc24, err := EncodeVaultV2CanSendAssets(user)
	require.NoError(t, err)
	enc25, err := EncodeVaultV2CanReceiveAssets(user)
	require.NoError(t, err)
	enc26, err := EncodeVaultV2Allocation(id)
	require.NoError(t, err)
	enc27, err := EncodeVaultV2AbsoluteCap(id)
	require.NoError(t, err)
	enc28, err := EncodeVaultV2RelativeCap(id)
	require.NoError(t, err)
	enc29, err := EncodeVaultV2Adapter(big.NewInt(3))
	require.NoError(t, err)
	enc30, err := EncodeVaultV2ForceDeallocatePenalty(adapter)
	require.NoError(t, err)
	enc31, err := EncodeVaultV2Timelock(selector)
	require.NoError(t, err)
	enc32, err := EncodeVaultV2IsAbdicated(selector)
	require.NoError(t, err)
	enc33, err := EncodeVaultV2ExecutableAt(pending)
	require.NoError(t, err)
	forceDeallocate, err := EncodeVaultV2ForceDeallocate(adapter, pending, big.NewInt(1), user)
	require.NoError(t, err)
	multicall, err := EncodeVaultV2Multicall([][]byte{pending})
	require.NoError(t, err)
	isVaultV2, err := EncodeIsVaultV2(user)
	require.NoError(t, err)

	for _, tc := range []struct {
		got  []byte
		want string
	}{
		{EncodeVaultV2VirtualShares(), "0xc719946c"},
		{EncodeVaultV2Owner(), "0x8da5cb5b"},
		{EncodeVaultV2Curator(), "0xe66f53b7"},
		{EncodeVaultV2ReceiveSharesGate(), "0x7e729ac4"},
		{EncodeVaultV2SendSharesGate(), "0x93ab2ab7"},
		{EncodeVaultV2ReceiveAssetsGate(), "0x54cde13e"},
		{EncodeVaultV2SendAssetsGate(), "0x8eede801"},
		{EncodeVaultV2AdapterRegistry(), "0x50b5c16a"},
		{EncodeVaultV2FirstTotalAssets(), "0xf73f8f31"},
		{EncodeVaultV2StoredTotalAssets(), "0xce04bebb"},
		{EncodeVaultV2LastUpdate(), "0xc0463711"},
		{EncodeVaultV2MaxRate(), "0xece1d6e5"},
		{EncodeVaultV2AdaptersLength(), "0x5aa22bc8"},
		{EncodeVaultV2LiquidityAdapter(), "0xad468d11"},
		{EncodeVaultV2LiquidityData(), "0x2e029228"},
		{EncodeVaultV2PerformanceFee(), "0x87788782"},
		{EncodeVaultV2PerformanceFeeRecipient(), "0xed27f7c9"},
		{EncodeVaultV2ManagementFee(), "0xa6f7f5d6"},
		{EncodeVaultV2ManagementFeeRecipient(), "0x6d9a3010"},
		{enc19[:4], "0xba03a75f"},
		{enc20[:4], "0x4dedf20e"},
		{enc21[:4], "0x68c18beb"},
		{enc22[:4], "0x8e511e4d"},
		{enc23[:4], "0x98c9b49c"},
		{enc24[:4], "0x20fe8d58"},
		{enc25[:4], "0x0d326b18"},
		{enc26[:4], "0xc69507dd"},
		{enc27[:4], "0xbc0dd374"},
		{enc28[:4], "0xa68bafa3"},
		{enc29[:4], "0x4ef501ac"},
		{enc30[:4], "0x99e99183"},
		{enc31[:4], "0xe78ab14e"},
		{enc32[:4], "0xe470b8bc"},
		{enc33[:4], "0x8639fb07"},
		{EncodeVaultV2AccrueInterestView(), "0x60a38ac1"},
		{EncodeVaultV2AccrueInterest(), "0xa6afed95"},
		{forceDeallocate[:4], "0xe4d38cd8"},
		{multicall[:4], "0xac9650d8"},
		{EncodeAdapterRealAssets(), "0x56c07573"},
		{isVaultV2[:4], "0x5edec50d"},
	} {
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(tc.got))
	}
}

func TestVaultV2CalldataMatchesCast(t *testing.T) {
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	adapter := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")

	forceDeallocate, err := EncodeVaultV2ForceDeallocate(adapter, []byte{0xde, 0xad, 0xbe, 0xef}, big.NewInt(1000), user)
	require.NoError(t, err)
	require.Equal(t, "0xe4d38cd80000000000000000000000001111111111111111111111111111111111111111000000000000000000000000000000000000000000000000000000000000008000000000000000000000000000000000000000000000000000000000000003e8000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d520000000000000000000000000000000000000000000000000000000000000004deadbeef00000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(forceDeallocate))

	multicall, err := EncodeVaultV2Multicall([][]byte{{0x01, 0x02, 0x03, 0x04}, {0xaa, 0xbb, 0xcc, 0xdd, 0xee}})
	require.NoError(t, err)
	require.Equal(t, "0xac9650d80000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000400000000000000000000000000000000000000000000000000000000000000080000000000000000000000000000000000000000000000000000000000000000401020304000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000005aabbccddee000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(multicall))

	timelock, err := EncodeVaultV2Timelock(abi.Selector{0x12, 0x34, 0x56, 0x78})
	require.NoError(t, err)
	require.Equal(t, "0xe78ab14e1234567800000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(timelock))

	allocation, err := EncodeVaultV2Allocation(types.MustNewHashFromHex("0x00000000000000000000000000000000000000000000000000000000000000ff"))
	require.NoError(t, err)
	require.Equal(t, "0xc69507dd00000000000000000000000000000000000000000000000000000000000000ff", encoding.Hex.EncodePrefixed(allocation))

	_, err = EncodeVaultV2Allocation(nil)
	require.EqualError(t, err, "morpho: encodeVaultV2Allocation: id is nil")
	_, err = EncodeVaultV2ForceDeallocate(adapter, nil, new(big.Int).Lsh(big.NewInt(1), 256), user)
	require.ErrorContains(t, err, "morpho: encodeVaultV2ForceDeallocate: ")
}

func TestVaultV2Decoders(t *testing.T) {
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	addrWord, err := abi.Pack(abi.NewTypes(abi.Address), user)
	require.NoError(t, err)
	amountWord, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(1990))
	require.NoError(t, err)
	trueWord, err := abi.Pack(abi.NewTypes(abi.Bool), true)
	require.NoError(t, err)
	accrued, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256, abi.Uint256), big.NewInt(5), big.NewInt(6), big.NewInt(7))
	require.NoError(t, err)

	for name, decode := range map[string]func([]byte) (*big.Int, error){
		"decodeVaultV2VirtualShares":     DecodeVaultV2VirtualShares,
		"decodeVaultV2StoredTotalAssets": DecodeVaultV2StoredTotalAssets,
		"decodeVaultV2Allocation":        DecodeVaultV2Allocation,
		"decodeVaultV2ForceDeallocate":   DecodeVaultV2ForceDeallocate,
		"decodeAdapterRealAssets":        DecodeAdapterRealAssets,
	} {
		got, err := decode(amountWord)
		require.NoError(t, err, name)
		require.Equal(t, "1990", got.String(), name)
		for _, bad := range [][]byte{nil, {0x01}, amountWord[:31]} {
			got, err = decode(bad)
			require.Nil(t, got, name)
			require.ErrorContains(t, err, "morpho: "+name+": ", name)
		}
	}

	tooWide, err := abi.Pack(abi.NewTypes(abi.Uint256), new(big.Int).Lsh(big.NewInt(1), 128))
	require.NoError(t, err)
	_, err = DecodeVaultV2StoredTotalAssets(tooWide)
	require.ErrorContains(t, err, "morpho: decodeVaultV2StoredTotalAssets: ")
	_, err = DecodeVaultV2MaxRate(tooWide)
	require.ErrorContains(t, err, "morpho: decodeVaultV2MaxRate: ")
	rate, err := DecodeVaultV2MaxRate(amountWord)
	require.NoError(t, err)
	require.Equal(t, uint64(1990), rate)

	owner, err := DecodeVaultV2Owner(addrWord)
	require.NoError(t, err)
	require.True(t, owner.Equal(user))
	_, err = DecodeVaultV2Owner(append([]byte{0x01}, addrWord[1:]...))
	require.ErrorContains(t, err, "morpho: decodeVaultV2Owner: ")

	can, err := DecodeVaultV2CanSendAssets(trueWord)
	require.NoError(t, err)
	require.True(t, can)
	isVault, err := DecodeIsVaultV2(trueWord)
	require.NoError(t, err)
	require.True(t, isVault)
	_, err = DecodeIsVaultV2(amountWord)
	require.ErrorContains(t, err, "morpho: decodeIsVaultV2: ")

	view, err := DecodeVaultV2AccrueInterestView(accrued)
	require.NoError(t, err)
	require.Equal(t, []string{"5", "6", "7"}, []string{view.NewTotalAssets.String(), view.PerformanceFeeShares.String(), view.ManagementFeeShares.String()})
	_, err = DecodeVaultV2AccrueInterestView(accrued[:64])
	require.ErrorContains(t, err, "morpho: decodeVaultV2AccrueInterestView: ")
}

func TestVaultV2DecodeErrorMapsEveryCustomError(t *testing.T) {
	require.Len(t, revertErrors, 39)
	for selector, sentinel := range revertErrors {
		require.ErrorIs(t, DecodeError(selector[:]), sentinel)
		require.False(t, errors.Is(DecodeError(selector[:]), ErrUnknown))
	}

	cannot := errCannotSendAssetsV2.Selector()
	require.Equal(t, "0x515b7cd9", encoding.Hex.EncodePrefixed(cannot[:]))
	unauthorized := errUnauthorizedV2.Selector()
	require.Equal(t, "0x82b42900", encoding.Hex.EncodePrefixed(unauthorized[:]))

	reason, err := abi.NewError("Error", abi.NewTypes(abi.String)).Encode("boom")
	require.NoError(t, err)
	require.EqualError(t, DecodeError(reason), "unknown revert: boom")
	require.EqualError(t, DecodeError([]byte{0xde, 0xad, 0xbe, 0xef}), "unknown revert: 0xdeadbeef")
	require.ErrorIs(t, DecodeError(nil), ErrUnknown)
}

func TestVaultV2MapRevertErrorKeepsTheRPCError(t *testing.T) {
	cannot := errCannotSendSharesV2.Selector()
	rpcErr := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: []byte(`"` + encoding.Hex.EncodePrefixed(cannot[:]) + `"`)}
	wrapped := fmt.Errorf("rpc: eth_call: %w", rpcErr)

	err := MapRevertError(wrapped)
	require.ErrorIs(t, err, ErrCannotSendShares)
	var got *rpc.ResponseError
	require.ErrorAs(t, err, &got)

	dial := errors.New("dial tcp: connection refused")
	require.Equal(t, dial, MapRevertError(dial))
	require.Equal(t, dial, mapVaultV2RevertError(dial))

	var nilErr *rpc.ResponseError
	require.NoError(t, MapRevertError(nilErr))

	insufficient, err := abi.NewError("ERC20InsufficientBalance", abi.NewTypes(abi.Address, abi.Uint256, abi.Uint256)).Encode(types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52"), big.NewInt(1), big.NewInt(2))
	require.NoError(t, err)
	assetErr := fmt.Errorf("rpc: eth_call: %w", &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: []byte(`"` + encoding.Hex.EncodePrefixed(insufficient) + `"`)})
	require.ErrorIs(t, MapRevertError(assetErr), ErrUnknown)
	require.ErrorIs(t, mapVaultV2RevertError(assetErr), erc20.ErrInsufficientBalance)
	require.False(t, errors.Is(mapVaultV2RevertError(assetErr), ErrUnknown))
}
