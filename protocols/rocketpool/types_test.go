package rocketpool

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestRocketPoolRequestValidate(t *testing.T) {
	reth := types.MustNewAddressFromHex("0xae78736Cd615f374D3085123A210448E74Fc6393")

	require.Equal(t, &RocketPoolRequest{Contract: reth}, NewRocketPoolRequest(reth))

	for _, tc := range []struct {
		req  *RocketPoolRequest
		want string
	}{
		{nil, "invalid request: request is nil"},
		{&RocketPoolRequest{}, "invalid request: contract is nil"},
	} {
		err := tc.req.Validate()
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
		require.EqualError(t, err, tc.want)
	}

	require.NoError(t, NewRocketPoolRequest(types.ZeroAddress()).Validate())
}

func TestGetAddressRequestValidate(t *testing.T) {
	storage := types.MustNewAddressFromHex("0x1d8f8f00cfa6758d7bE78336684788Fb0ee0Fa46")
	key := ContractAddressKey(ContractTokenRETH)

	require.Equal(t, &GetAddressRequest{Contract: storage, Key: key}, NewGetAddressRequest(storage, key))

	for _, tc := range []struct {
		req  *GetAddressRequest
		want string
	}{
		{nil, "invalid request: request is nil"},
		{&GetAddressRequest{}, "invalid request: contract is nil"},
	} {
		err := tc.req.Validate()
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
		require.EqualError(t, err, tc.want)
	}

	require.NoError(t, NewGetAddressRequest(storage, [32]byte{}).Validate())
}

func TestRethAndEthAmountRequestValidate(t *testing.T) {
	reth := types.MustNewAddressFromHex("0xae78736Cd615f374D3085123A210448E74Fc6393")
	maxUint256 := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))

	require.Equal(t, &RethAmountRequest{Contract: reth, RethAmount: big.NewInt(4)}, NewRethAmountRequest(reth, big.NewInt(4)))
	require.Equal(t, &EthAmountRequest{Contract: reth, EthAmount: big.NewInt(4)}, NewEthAmountRequest(reth, big.NewInt(4)))

	for _, tc := range []struct {
		validate func() error
		want     string
	}{
		{(*RethAmountRequest)(nil).Validate, "invalid request: request is nil"},
		{(&RethAmountRequest{}).Validate, "invalid request: contract is nil"},
		{NewRethAmountRequest(reth, nil).Validate, "invalid request: rethAmount is nil"},
		{NewRethAmountRequest(reth, big.NewInt(-1)).Validate, "invalid request: rethAmount is out of uint256 range"},
		{NewRethAmountRequest(reth, new(big.Int).Lsh(big.NewInt(1), 256)).Validate, "invalid request: rethAmount is out of uint256 range"},
		{(*EthAmountRequest)(nil).Validate, "invalid request: request is nil"},
		{(&EthAmountRequest{}).Validate, "invalid request: contract is nil"},
		{NewEthAmountRequest(reth, nil).Validate, "invalid request: ethAmount is nil"},
		{NewEthAmountRequest(reth, big.NewInt(-1)).Validate, "invalid request: ethAmount is out of uint256 range"},
		{NewEthAmountRequest(reth, new(big.Int).Lsh(big.NewInt(1), 256)).Validate, "invalid request: ethAmount is out of uint256 range"},
	} {
		err := tc.validate()
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
		require.EqualError(t, err, tc.want)
	}

	require.NoError(t, NewRethAmountRequest(types.ZeroAddress(), big.NewInt(0)).Validate())
	require.NoError(t, NewEthAmountRequest(reth, maxUint256).Validate())
}

func TestDepositAndBurnRequestValidate(t *testing.T) {
	pool := types.MustNewAddressFromHex("0xCE15294273CFb9D9b628F4D61636623decDF4fdC")
	reth := types.MustNewAddressFromHex("0xae78736Cd615f374D3085123A210448E74Fc6393")
	maxUint256 := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))

	require.Equal(t, &DepositRequest{Contract: pool, Amount: big.NewInt(4)}, NewDepositRequest(pool, big.NewInt(4)))
	require.Equal(t, &BurnRequest{Contract: reth, RethAmount: big.NewInt(4)}, NewBurnRequest(reth, big.NewInt(4)))

	for _, tc := range []struct {
		validate func() error
		want     string
	}{
		{(*DepositRequest)(nil).Validate, "invalid request: request is nil"},
		{(&DepositRequest{}).Validate, "invalid request: contract is nil"},
		{NewDepositRequest(types.ZeroAddress(), big.NewInt(4)).Validate, "invalid request: contract is the zero address"},
		{NewDepositRequest(pool, nil).Validate, "invalid request: amount is nil"},
		{NewDepositRequest(pool, big.NewInt(-1)).Validate, "invalid request: amount is out of uint256 range"},
		{NewDepositRequest(pool, new(big.Int).Lsh(big.NewInt(1), 256)).Validate, "invalid request: amount is out of uint256 range"},
		{(*BurnRequest)(nil).Validate, "invalid request: request is nil"},
		{(&BurnRequest{}).Validate, "invalid request: contract is nil"},
		{NewBurnRequest(types.ZeroAddress(), big.NewInt(4)).Validate, "invalid request: contract is the zero address"},
		{NewBurnRequest(reth, nil).Validate, "invalid request: rethAmount is nil"},
		{NewBurnRequest(reth, big.NewInt(-1)).Validate, "invalid request: rethAmount is out of uint256 range"},
		{NewBurnRequest(reth, new(big.Int).Lsh(big.NewInt(1), 256)).Validate, "invalid request: rethAmount is out of uint256 range"},
	} {
		err := tc.validate()
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
		require.EqualError(t, err, tc.want)
	}

	require.NoError(t, NewDepositRequest(pool, big.NewInt(0)).Validate())
	require.NoError(t, NewDepositRequest(pool, maxUint256).Validate())
	require.NoError(t, NewBurnRequest(reth, big.NewInt(0)).Validate())
	require.NoError(t, NewBurnRequest(reth, maxUint256).Validate())
}
