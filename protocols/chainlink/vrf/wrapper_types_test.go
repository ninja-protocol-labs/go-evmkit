package vrf

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestWrapperRequestsValidate(t *testing.T) {
	wrapper := types.MustNewAddressFromHex("0x7a1BaC17Ccc5b313516C5E16fb24f7659aA5ebed")
	token := types.MustNewAddressFromHex("0xE4aB69C077896252FAFBD49EFD26B5D171A32410")
	zero := types.NewAddressFromBytes(nil)
	one := big.NewInt(1)
	wide := new(big.Int).Lsh(big.NewInt(1), 256)

	require.NoError(t, NewWrapperRequest(wrapper).Validate())
	require.EqualError(t, (*WrapperRequest)(nil).Validate(), "invalid request: request is nil")
	require.EqualError(t, NewWrapperRequest(nil).Validate(), "invalid request: contract is nil")
	require.EqualError(t, NewWrapperRequest(zero).Validate(), "invalid request: contract is the zero address")

	require.NoError(t, NewRequestPriceRequest(wrapper, 200_000, 2).Validate())
	require.EqualError(t, (*RequestPriceRequest)(nil).Validate(), "invalid request: request is nil")
	require.EqualError(t, NewRequestPriceRequest(nil, 1, 1).Validate(), "invalid request: contract is nil")
	require.EqualError(t, NewRequestPriceRequest(zero, 1, 1).Validate(), "invalid request: contract is the zero address")

	require.NoError(t, NewEstimateRequestPriceRequest(wrapper, 200_000, 2, big.NewInt(0)).Validate())
	require.EqualError(t, (*EstimateRequestPriceRequest)(nil).Validate(), "invalid request: request is nil")
	require.EqualError(t, NewEstimateRequestPriceRequest(nil, 1, 1, one).Validate(), "invalid request: contract is nil")
	require.EqualError(t, NewEstimateRequestPriceRequest(zero, 1, 1, one).Validate(), "invalid request: contract is the zero address")
	require.EqualError(t, NewEstimateRequestPriceRequest(wrapper, 1, 1, nil).Validate(), "invalid request: gasPrice is nil")
	require.EqualError(t, NewEstimateRequestPriceRequest(wrapper, 1, 1, wide).Validate(), "invalid request: gasPrice is out of uint256 range")

	require.NoError(t, NewCheckPaymentModeRequest(wrapper, nil, true).Validate())
	require.EqualError(t, (*CheckPaymentModeRequest)(nil).Validate(), "invalid request: request is nil")
	require.EqualError(t, NewCheckPaymentModeRequest(nil, nil, true).Validate(), "invalid request: contract is nil")
	require.EqualError(t, NewCheckPaymentModeRequest(zero, nil, true).Validate(), "invalid request: contract is the zero address")

	require.NoError(t, NewRequestRandomWordsInNativeRequest(wrapper, 200_000, 3, 2, big.NewInt(0)).Validate())
	require.EqualError(t, (*RequestRandomWordsInNativeRequest)(nil).Validate(), "invalid request: request is nil")
	require.EqualError(t, NewRequestRandomWordsInNativeRequest(nil, 1, 1, 1, one).Validate(), "invalid request: contract is nil")
	require.EqualError(t, NewRequestRandomWordsInNativeRequest(zero, 1, 1, 1, one).Validate(), "invalid request: contract is the zero address")
	require.EqualError(t, NewRequestRandomWordsInNativeRequest(wrapper, 1, 1, 1, nil).Validate(), "invalid request: amount is nil")
	require.EqualError(t, NewRequestRandomWordsInNativeRequest(wrapper, 1, 1, 1, big.NewInt(-1)).Validate(), "invalid request: amount is out of uint256 range")

	require.NoError(t, NewRequestRandomWordsWithLinkRequest(wrapper, token, 200_000, 3, 2, one).Validate())
	require.EqualError(t, (*RequestRandomWordsWithLinkRequest)(nil).Validate(), "invalid request: request is nil")
	require.EqualError(t, NewRequestRandomWordsWithLinkRequest(nil, token, 1, 1, 1, one).Validate(), "invalid request: contract is nil")
	require.EqualError(t, NewRequestRandomWordsWithLinkRequest(zero, token, 1, 1, 1, one).Validate(), "invalid request: contract is the zero address")
	require.EqualError(t, NewRequestRandomWordsWithLinkRequest(wrapper, nil, 1, 1, 1, one).Validate(), "invalid request: token is nil")
	require.EqualError(t, NewRequestRandomWordsWithLinkRequest(wrapper, zero, 1, 1, 1, one).Validate(), "invalid request: token is the zero address")
	require.EqualError(t, NewRequestRandomWordsWithLinkRequest(wrapper, token, 1, 1, 1, nil).Validate(), "invalid request: amount is nil")
	require.EqualError(t, NewRequestRandomWordsWithLinkRequest(wrapper, token, 1, 1, 1, wide).Validate(), "invalid request: amount is out of uint256 range")
}
