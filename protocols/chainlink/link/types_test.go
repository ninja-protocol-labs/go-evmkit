package link

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestTransferAndCallRequestValidate(t *testing.T) {
	token := types.MustNewAddressFromHex("0xE4aB69C077896252FAFBD49EFD26B5D171A32410")
	to := types.MustNewAddressFromHex("0x000000000000000000000000000000000000bEEF")
	maxUint256 := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))

	require.Equal(t, &TransferAndCallRequest{Contract: token, To: to, Amount: big.NewInt(1), Data: []byte{0x01}}, NewTransferAndCallRequest(token, to, big.NewInt(1), []byte{0x01}))

	for _, tc := range []struct {
		req  *TransferAndCallRequest
		want string
	}{
		{nil, "invalid request: request is nil"},
		{&TransferAndCallRequest{}, "invalid request: contract is nil"},
		{NewTransferAndCallRequest(token, nil, big.NewInt(1), nil), "invalid request: to is nil"},
		{NewTransferAndCallRequest(token, to, nil, nil), "invalid request: amount is nil"},
		{NewTransferAndCallRequest(token, to, big.NewInt(-1), nil), "invalid request: amount is out of uint256 range"},
		{NewTransferAndCallRequest(token, to, new(big.Int).Lsh(big.NewInt(1), 256), nil), "invalid request: amount is out of uint256 range"},
	} {
		err := tc.req.Validate()
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
		require.EqualError(t, err, tc.want)
	}

	require.NoError(t, NewTransferAndCallRequest(token, to, big.NewInt(0), nil).Validate())
	require.NoError(t, NewTransferAndCallRequest(token, to, maxUint256, []byte{}).Validate())
}

func TestNewTransferEvent(t *testing.T) {
	token := types.MustNewAddressFromHex("0xE4aB69C077896252FAFBD49EFD26B5D171A32410")
	from := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	to := types.MustNewAddressFromHex("0x000000000000000000000000000000000000bEEF")

	require.Equal(t, &TransferEvent{Contract: token, From: from, To: to, Value: big.NewInt(3), Data: []byte{0x0a}}, NewTransferEvent(token, from, to, big.NewInt(3), []byte{0x0a}))
}
