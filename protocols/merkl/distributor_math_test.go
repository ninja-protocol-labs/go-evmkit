package merkl

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
)

func TestClaimable(t *testing.T) {
	cumulative, ok := new(big.Int).SetString("8890748423144751199811", 10)
	require.True(t, ok)
	claimed, ok := new(big.Int).SetString("8839770207370139577727", 10)
	require.True(t, ok)

	out, err := Claimable(cumulative, claimed)
	require.NoError(t, err)
	require.Equal(t, "50978215774611622084", out.String())

	out, err = Claimable(cumulative, cumulative)
	require.NoError(t, err)
	require.Zero(t, out.Sign())

	_, err = Claimable(claimed, cumulative)
	require.ErrorIs(t, err, ErrCumulativeBelowClaimed)
	require.EqualError(t, err, "merkl: claimable: cumulative amount below claimed: 8839770207370139577727 is below 8890748423144751199811")
	_, err = Claimable(nil, claimed)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = Claimable(cumulative, big.NewInt(-1))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
}
