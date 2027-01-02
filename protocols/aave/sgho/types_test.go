package sgho

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
)

func TestRequestsValidate(t *testing.T) {
	vault := types.MustNewAddressFromHex("0xE1753F2e00940cC31213dd92013cF019DFE4ca1d")
	receiver := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	r, _ := new(big.Int).SetString("1111111111111111111111111111111111111111111111111111111111111111", 16)
	s, _ := new(big.Int).SetString("2222222222222222222222222222222222222222222222222222222222222222", 16)
	sig, err := types.NewSignatureFromRSV(r, s, 0)
	require.NoError(t, err)
	wide := new(big.Int).Lsh(big.NewInt(1), 256)

	require.NoError(t, NewSGhoRequest(vault).Validate())
	require.EqualError(t, (*SGhoRequest)(nil).Validate(), "invalid request: request is nil")
	require.EqualError(t, NewSGhoRequest(nil).Validate(), "invalid request: contract is nil")

	require.NoError(t, NewDepositWithPermitRequest(vault, big.NewInt(1), receiver, big.NewInt(1), sig).Validate())
	for _, tc := range []struct {
		req  *DepositWithPermitRequest
		want string
	}{
		{nil, "invalid request: request is nil"},
		{NewDepositWithPermitRequest(nil, big.NewInt(1), receiver, big.NewInt(1), sig), "invalid request: contract is nil"},
		{NewDepositWithPermitRequest(types.ZeroAddress(), big.NewInt(1), receiver, big.NewInt(1), sig), "invalid request: contract is the zero address"},
		{NewDepositWithPermitRequest(vault, nil, receiver, big.NewInt(1), sig), "invalid request: assets is nil"},
		{NewDepositWithPermitRequest(vault, wide, receiver, big.NewInt(1), sig), "invalid request: assets is out of uint256 range"},
		{NewDepositWithPermitRequest(vault, big.NewInt(-1), receiver, big.NewInt(1), sig), "invalid request: assets is out of uint256 range"},
		{NewDepositWithPermitRequest(vault, big.NewInt(1), nil, big.NewInt(1), sig), "invalid request: receiver is nil"},
		{NewDepositWithPermitRequest(vault, big.NewInt(1), types.ZeroAddress(), big.NewInt(1), sig), "invalid request: receiver is the zero address"},
		{NewDepositWithPermitRequest(vault, big.NewInt(1), receiver, nil, sig), "invalid request: deadline is nil"},
		{NewDepositWithPermitRequest(vault, big.NewInt(1), receiver, wide, sig), "invalid request: deadline is out of uint256 range"},
		{NewDepositWithPermitRequest(vault, big.NewInt(1), receiver, big.NewInt(1), nil), "invalid request: signature is nil or empty"},
	} {
		err := tc.req.Validate()
		require.ErrorIs(t, err, bind.ErrInvalidRequest, tc.want)
		require.EqualError(t, err, tc.want)
	}
}

func TestYieldCheckpointIndexAtMatchesMainnet(t *testing.T) {
	index, _ := new(big.Int).SetString("1026886422995191777865973592", 10)
	want, _ := new(big.Int).SetString("1028071064685255924044107622", 10)
	checkpoint := NewYieldCheckpoint(index, big.NewInt(1798065743), big.NewInt(441))

	got, err := checkpoint.IndexAt(big.NewInt(1798890227))
	require.NoError(t, err)
	require.Zero(t, got.Cmp(want), got)
	same, err := checkpoint.IndexAt(big.NewInt(1798065743))
	require.NoError(t, err)
	require.Zero(t, same.Cmp(index))
	flat, err := NewYieldCheckpoint(index, big.NewInt(1), big.NewInt(0)).IndexAt(big.NewInt(1798890227))
	require.NoError(t, err)
	require.Zero(t, flat.Cmp(index))
	flat.SetInt64(1)
	require.Equal(t, "1026886422995191777865973592", index.String())
}

func TestYieldCheckpointIndexAtRejectsBadInput(t *testing.T) {
	index, _ := new(big.Int).SetString("1026886422995191777865973592", 10)

	_, err := NewYieldCheckpoint(index, big.NewInt(100), big.NewInt(441)).IndexAt(big.NewInt(99))
	require.EqualError(t, err, "sgho: indexAt: timestamp 99 is before the checkpoint at 100")
	_, err = NewYieldCheckpoint(index, big.NewInt(1), big.NewInt(5000)).IndexAt(big.NewInt(1_324_512_002))
	require.ErrorIs(t, err, ErrYieldIndexOverflow)
	_, err = NewYieldCheckpoint(new(big.Int).Lsh(big.NewInt(1), 120), big.NewInt(1), big.NewInt(1)).IndexAt(big.NewInt(2))
	require.EqualError(t, err, "sgho: indexAt: checkpoint is out of its uint120, uint40 or uint16 range")
	_, err = NewYieldCheckpoint(index, big.NewInt(1), big.NewInt(1<<16)).IndexAt(big.NewInt(2))
	require.EqualError(t, err, "sgho: indexAt: checkpoint is out of its uint120, uint40 or uint16 range")
	_, err = NewYieldCheckpoint(index, nil, big.NewInt(1)).IndexAt(big.NewInt(2))
	require.EqualError(t, err, "sgho: indexAt: checkpoint or timestamp is nil")
	_, err = (*YieldCheckpoint)(nil).IndexAt(big.NewInt(2))
	require.EqualError(t, err, "sgho: indexAt: checkpoint or timestamp is nil")
	_, err = NewYieldCheckpoint(new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 120), big.NewInt(1)), big.NewInt(1), big.NewInt(5000)).IndexAt(big.NewInt(100_000_000))
	require.ErrorIs(t, err, ErrValueOutOfRange)
}

func TestPendingTargetRateScheduled(t *testing.T) {
	require.True(t, NewPendingTargetRate(big.NewInt(441), big.NewInt(1798065743)).Scheduled())
	require.False(t, NewPendingTargetRate(big.NewInt(0), big.NewInt(0)).Scheduled())
	require.False(t, NewPendingTargetRate(nil, nil).Scheduled())
	require.False(t, (*PendingTargetRate)(nil).Scheduled())
}

func TestNewDomainMatchesMainnetSeparator(t *testing.T) {
	vault := types.MustNewAddressFromHex("0xE1753F2e00940cC31213dd92013cF019DFE4ca1d")

	separator, err := eip712.DomainSeparator(NewDomain(big.NewInt(1), vault))
	require.NoError(t, err)
	require.Equal(t, "0x067a7ab4f1a26ed4cf4f65592341e48a2a777b0a3de09c2a8031c8d5805b228b", separator.String())
}
