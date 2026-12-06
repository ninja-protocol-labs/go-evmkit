package erc2309

import (
	"context"
	"math/big"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc721"
)

func TestEmbeddedERC721IsPromoted(t *testing.T) {
	token := types.MustNewAddressFromHex("0x38930aae699c4cd99d1d794df9db41111b13092b")
	owner := types.MustNewAddressFromHex("0x4e142fe48c71092e78be1f1082fa8ce0cb15c354")
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call := e.Params.([]any)[0].(map[string]any)
		require.Equal(t, token.String(), call["to"])
		switch call["data"] {
		case "0x6352211e00000000000000000000000000000000000000000000000000000000000003e8":
			*e.Result.(*string) = "0x0000000000000000000000004e142fe48c71092e78be1f1082fa8ce0cb15c354"
		case "0x70a082310000000000000000000000004e142fe48c71092e78be1f1082fa8ce0cb15c354":
			*e.Result.(*string) = "0x00000000000000000000000000000000000000000000000000000000000003e8"
		default:
			t.Fatalf("unexpected calldata %v", call["data"])
		}
		return nil
	}).Twice()

	var client IERC2309 = New(c)
	got, err := client.OwnerOf(t.Context(), nil, erc721.NewOwnerOfRequest(token, big.NewInt(1000)))
	require.NoError(t, err)
	require.True(t, got.Equal(owner))
	balance, err := client.BalanceOf(t.Context(), nil, erc721.NewBalanceOfRequest(token, owner))
	require.NoError(t, err)
	require.Equal(t, "1000", balance.String())
}
