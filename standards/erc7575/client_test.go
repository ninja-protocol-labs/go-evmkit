package erc7575

import (
	"context"
	"encoding/json/jsontext"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc4626"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestShareAndVaultSendCallAndDecode(t *testing.T) {
	vault := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	share := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	asset := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")
	opts := bind.NewCallOptions().WithBlock("0x1b4")
	vaultData, err := EncodeVault(asset)
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		to       *types.Address
		calldata []byte
		result   string
		call     func(e *ERC7575) (*types.Address, error)
		want     *types.Address
	}{
		{"share", vault, EncodeShare(), "0x0000000000000000000000002222222222222222222222222222222222222222", func(e *ERC7575) (*types.Address, error) {
			return e.Share(t.Context(), opts, NewShareRequest(vault))
		}, share},
		{"vault", share, vaultData, "0x0000000000000000000000001111111111111111111111111111111111111111", func(e *ERC7575) (*types.Address, error) {
			return e.Vault(t.Context(), opts, NewVaultRequest(share, asset))
		}, vault},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				require.Equal(t, rpc.MethodETHCall, e.Method)
				params := e.Params.([]any)
				call := params[0].(*rpc.CallArgs)
				require.Equal(t, tc.to.String(), call.To)
				require.Equal(t, encoding.Hex.EncodePrefixed(tc.calldata), call.Data)
				require.Equal(t, "0x1b4", params[1])
				*e.Result.(*string) = tc.result
				return nil
			}).Once()

			got, err := tc.call(New(c))
			require.NoError(t, err)
			require.True(t, got.Equal(tc.want))
		})
	}
}

func TestShareAndVaultRejectInvalidRequest(t *testing.T) {
	e := NewERC7575Reader(mocks.NewClient(t))

	got, err := e.Share(t.Context(), nil, NewShareRequest(nil))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.Nil(t, got)

	got, err = e.Vault(t.Context(), nil, NewVaultRequest(types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111"), nil))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.Nil(t, got)
}

func TestShareAndVaultRejectMalformedResult(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")

	for _, result := range []string{"0x", "0x01", "0xzz"} {
		t.Run(result, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				*e.Result.(*string) = result
				return nil
			}).Twice()
			e := NewERC7575Reader(c)

			share, err := e.Share(t.Context(), nil, NewShareRequest(contract))
			require.ErrorContains(t, err, "erc7575: share: ")
			require.Nil(t, share)

			vault, err := e.Vault(t.Context(), nil, NewVaultRequest(contract, contract))
			require.ErrorContains(t, err, "erc7575: vault: ")
			require.Nil(t, vault)
		})
	}
}

func TestShareMapsRevert(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xdeadbeef"`)}).Once()

	got, err := NewERC7575Reader(c).Share(t.Context(), nil, NewShareRequest(contract))
	require.ErrorIs(t, err, erc4626.ErrUnknown)
	require.Nil(t, got)
}

func TestEmbeddedSurfacesArePromoted(t *testing.T) {
	vault := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call := e.Params.([]any)[0].(*rpc.CallArgs)
		require.Equal(t, vault.String(), call.To)
		switch call.Data {
		case encoding.Hex.EncodePrefixed(erc4626.EncodeAsset()):
			*e.Result.(*string) = "0x0000000000000000000000003333333333333333333333333333333333333333"
		case encoding.Hex.EncodePrefixed(erc20.EncodeTotalSupply()):
			*e.Result.(*string) = "0x000000000000000000000000000000000000000000000000000000000000002a"
		default:
			*e.Result.(*string) = "0x0000000000000000000000000000000000000000000000000000000000000001"
		}
		return nil
	}).Times(3)
	e := New(c)

	asset, err := e.Asset(t.Context(), nil, erc4626.NewAssetRequest(vault))
	require.NoError(t, err)
	require.True(t, asset.Equal(types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")))

	supply, err := e.TotalSupply(t.Context(), nil, erc20.NewTotalSupplyRequest(vault))
	require.NoError(t, err)
	require.Equal(t, int64(42), supply.Int64())

	ok, err := e.SupportsInterface(t.Context(), nil, erc165.NewSupportsInterfaceRequest(vault, InterfaceID))
	require.NoError(t, err)
	require.True(t, ok)
}

func TestShareBalanceAndAllowanceTargetShareToken(t *testing.T) {
	vault := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	share := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	owner := types.MustNewAddressFromHex("0x4444444444444444444444444444444444444444")
	balanceData, err := erc20.EncodeBalanceOf(owner)
	require.NoError(t, err)
	allowanceData, err := erc20.EncodeAllowance(owner, vault)
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call := e.Params.([]any)[0].(*rpc.CallArgs)
		switch call.Data {
		case encoding.Hex.EncodePrefixed(EncodeShare()):
			require.Equal(t, vault.String(), call.To)
			*e.Result.(*string) = "0x0000000000000000000000002222222222222222222222222222222222222222"
		case encoding.Hex.EncodePrefixed(balanceData):
			require.Equal(t, share.String(), call.To)
			*e.Result.(*string) = "0x000000000000000000000000000000000000000000000000000000000000002a"
		case encoding.Hex.EncodePrefixed(allowanceData):
			require.Equal(t, share.String(), call.To)
			*e.Result.(*string) = "0x0000000000000000000000000000000000000000000000000000000000000007"
		default:
			t.Fatalf("unexpected calldata %s to %s", call.Data, call.To)
		}
		return nil
	}).Times(3)
	e := New(c)

	shareToken, err := e.Share(t.Context(), nil, NewShareRequest(vault))
	require.NoError(t, err)
	require.True(t, shareToken.Equal(share))
	require.False(t, shareToken.Equal(vault))
	balance, err := e.BalanceOf(t.Context(), nil, erc20.NewBalanceOfRequest(shareToken, owner))
	require.NoError(t, err)
	require.Equal(t, int64(42), balance.Int64())
	allowance, err := e.Allowance(t.Context(), nil, erc20.NewAllowanceRequest(shareToken, owner, vault))
	require.NoError(t, err)
	require.Equal(t, int64(7), allowance.Int64())
}
