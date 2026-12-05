package erc4906

import (
	"context"
	"math/big"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc721"
)

func TestEmbeddedERC721MetadataAndERC165ArePromoted(t *testing.T) {
	token := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call := e.Params.([]any)[0].(map[string]any)
		require.Equal(t, token.String(), call["to"])
		switch call["data"] {
		case "0x01ffc9a74906490600000000000000000000000000000000000000000000000000000000":
			*e.Result.(*string) = "0x0000000000000000000000000000000000000000000000000000000000000001"
		case "0xc87b56dd0000000000000000000000000000000000000000000000000000000000000001":
			*e.Result.(*string) = "0x" +
				"0000000000000000000000000000000000000000000000000000000000000020" +
				"0000000000000000000000000000000000000000000000000000000000000014" +
				"697066733a2f2f626173652f6f6e652e6a736f6e000000000000000000000000"
		default:
			t.Fatalf("unexpected calldata %v", call["data"])
		}
		return nil
	}).Twice()

	var client IERC4906 = New(c)
	supported, err := client.SupportsInterface(t.Context(), nil, erc165.NewSupportsInterfaceRequest(token, InterfaceID))
	require.NoError(t, err)
	require.True(t, supported)

	uri, err := client.TokenURI(t.Context(), nil, erc721.NewTokenURIRequest(token, big.NewInt(1)))
	require.NoError(t, err)
	require.Equal(t, "ipfs://base/one.json", uri)
}
