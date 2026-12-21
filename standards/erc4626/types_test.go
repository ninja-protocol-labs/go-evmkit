package erc4626

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
)

func TestNewDepositEvent(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x83f20f44975d03b1b09e64809b757c47f942beea")
	sender := types.MustNewAddressFromHex("0x42180d6de102232fa65f8b62d16d7e5c2154d759")
	owner := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")
	assets := big.NewInt(10)
	shares := big.NewInt(9)

	ev := NewDepositEvent(contract, sender, owner, assets, shares)
	require.Same(t, contract, ev.Contract)
	require.Same(t, sender, ev.Sender)
	require.Same(t, owner, ev.Owner)
	require.Same(t, assets, ev.Assets)
	require.Same(t, shares, ev.Shares)
}

func TestNewWithdrawEvent(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x83f20f44975d03b1b09e64809b757c47f942beea")
	sender := types.MustNewAddressFromHex("0x42180d6de102232fa65f8b62d16d7e5c2154d759")
	receiver := types.MustNewAddressFromHex("0xba12222222228d8ba445958a75a0704d566bf2c8")
	owner := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")
	assets := big.NewInt(10)
	shares := big.NewInt(9)

	ev := NewWithdrawEvent(contract, sender, receiver, owner, assets, shares)
	require.Same(t, contract, ev.Contract)
	require.Same(t, sender, ev.Sender)
	require.Same(t, receiver, ev.Receiver)
	require.Same(t, owner, ev.Owner)
	require.Same(t, assets, ev.Assets)
	require.Same(t, shares, ev.Shares)
}

func TestNewAssetRequest(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x83f20f44975d03b1b09e64809b757c47f942beea")

	req := NewAssetRequest(contract)
	require.Same(t, contract, req.Contract)
}

func TestAssetRequestValidate(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x83f20f44975d03b1b09e64809b757c47f942beea")

	for _, tc := range []struct {
		name string
		req  *AssetRequest
		want string
	}{
		{"nil request", nil, "invalid request: request is nil"},
		{"empty", &AssetRequest{}, "invalid request: contract is nil"},
		{"nil contract", NewAssetRequest(nil), "invalid request: contract is nil"},
		{"valid", NewAssetRequest(contract), ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.req.Validate()
			if tc.want == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, tc.want)
		})
	}
}

func TestNewTotalAssetsRequest(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x83f20f44975d03b1b09e64809b757c47f942beea")

	req := NewTotalAssetsRequest(contract)
	require.Same(t, contract, req.Contract)
}

func TestTotalAssetsRequestValidate(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x83f20f44975d03b1b09e64809b757c47f942beea")

	for _, tc := range []struct {
		name string
		req  *TotalAssetsRequest
		want string
	}{
		{"nil request", nil, "invalid request: request is nil"},
		{"empty", &TotalAssetsRequest{}, "invalid request: contract is nil"},
		{"nil contract", NewTotalAssetsRequest(nil), "invalid request: contract is nil"},
		{"valid", NewTotalAssetsRequest(contract), ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.req.Validate()
			if tc.want == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, tc.want)
		})
	}
}

func TestNewConvertToSharesRequest(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x83f20f44975d03b1b09e64809b757c47f942beea")
	assets := big.NewInt(1_000)

	req := NewConvertToSharesRequest(contract, assets)
	require.Same(t, contract, req.Contract)
	require.Same(t, assets, req.Assets)
}

func TestConvertToSharesRequestValidate(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x83f20f44975d03b1b09e64809b757c47f942beea")
	maxUint256 := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))

	for _, tc := range []struct {
		name string
		req  *ConvertToSharesRequest
		want string
	}{
		{"nil request", nil, "invalid request: request is nil"},
		{"empty", &ConvertToSharesRequest{}, "invalid request: contract is nil"},
		{"nil contract", NewConvertToSharesRequest(nil, big.NewInt(1_000)), "invalid request: contract is nil"},
		{"nil assets", NewConvertToSharesRequest(contract, nil), "invalid request: assets is nil"},
		{"negative assets", NewConvertToSharesRequest(contract, big.NewInt(-1)), "invalid request: assets is out of uint256 range"},
		{"zero assets", NewConvertToSharesRequest(contract, big.NewInt(0)), ""},
		{"max uint256 assets", NewConvertToSharesRequest(contract, maxUint256), ""},
		{"valid", NewConvertToSharesRequest(contract, big.NewInt(1_000)), ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.req.Validate()
			if tc.want == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, tc.want)
		})
	}
}

func TestNewConvertToAssetsRequest(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x83f20f44975d03b1b09e64809b757c47f942beea")
	shares := big.NewInt(1_000)

	req := NewConvertToAssetsRequest(contract, shares)
	require.Same(t, contract, req.Contract)
	require.Same(t, shares, req.Shares)
}

func TestConvertToAssetsRequestValidate(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x83f20f44975d03b1b09e64809b757c47f942beea")
	maxUint256 := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))

	for _, tc := range []struct {
		name string
		req  *ConvertToAssetsRequest
		want string
	}{
		{"nil request", nil, "invalid request: request is nil"},
		{"empty", &ConvertToAssetsRequest{}, "invalid request: contract is nil"},
		{"nil contract", NewConvertToAssetsRequest(nil, big.NewInt(1_000)), "invalid request: contract is nil"},
		{"nil shares", NewConvertToAssetsRequest(contract, nil), "invalid request: shares is nil"},
		{"negative shares", NewConvertToAssetsRequest(contract, big.NewInt(-1)), "invalid request: shares is out of uint256 range"},
		{"zero shares", NewConvertToAssetsRequest(contract, big.NewInt(0)), ""},
		{"max uint256 shares", NewConvertToAssetsRequest(contract, maxUint256), ""},
		{"valid", NewConvertToAssetsRequest(contract, big.NewInt(1_000)), ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.req.Validate()
			if tc.want == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, tc.want)
		})
	}
}

func TestNewMaxDepositRequest(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x83f20f44975d03b1b09e64809b757c47f942beea")
	receiver := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")

	req := NewMaxDepositRequest(contract, receiver)
	require.Same(t, contract, req.Contract)
	require.Same(t, receiver, req.Receiver)
}

func TestMaxDepositRequestValidate(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x83f20f44975d03b1b09e64809b757c47f942beea")
	receiver := types.MustNewAddressFromHex("0xba12222222228d8ba445958a75a0704d566bf2c8")

	for _, tc := range []struct {
		name string
		req  *MaxDepositRequest
		want string
	}{
		{"nil request", nil, "invalid request: request is nil"},
		{"empty", &MaxDepositRequest{}, "invalid request: contract is nil"},
		{"nil contract", NewMaxDepositRequest(nil, receiver), "invalid request: contract is nil"},
		{"nil receiver", NewMaxDepositRequest(contract, nil), "invalid request: receiver is nil"},
		{"zero address receiver", NewMaxDepositRequest(contract, types.ZeroAddress()), ""},
		{"valid", NewMaxDepositRequest(contract, receiver), ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.req.Validate()
			if tc.want == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, tc.want)
		})
	}
}

func TestNewPreviewDepositRequest(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x83f20f44975d03b1b09e64809b757c47f942beea")
	assets := big.NewInt(1_000)

	req := NewPreviewDepositRequest(contract, assets)
	require.Same(t, contract, req.Contract)
	require.Same(t, assets, req.Assets)
}

func TestPreviewDepositRequestValidate(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x83f20f44975d03b1b09e64809b757c47f942beea")
	maxUint256 := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))

	for _, tc := range []struct {
		name string
		req  *PreviewDepositRequest
		want string
	}{
		{"nil request", nil, "invalid request: request is nil"},
		{"empty", &PreviewDepositRequest{}, "invalid request: contract is nil"},
		{"nil contract", NewPreviewDepositRequest(nil, big.NewInt(1_000)), "invalid request: contract is nil"},
		{"nil assets", NewPreviewDepositRequest(contract, nil), "invalid request: assets is nil"},
		{"negative assets", NewPreviewDepositRequest(contract, big.NewInt(-1)), "invalid request: assets is out of uint256 range"},
		{"zero assets", NewPreviewDepositRequest(contract, big.NewInt(0)), ""},
		{"max uint256 assets", NewPreviewDepositRequest(contract, maxUint256), ""},
		{"valid", NewPreviewDepositRequest(contract, big.NewInt(1_000)), ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.req.Validate()
			if tc.want == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, tc.want)
		})
	}
}

func TestNewDepositRequest(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x83f20f44975d03b1b09e64809b757c47f942beea")
	assets := big.NewInt(1_000)
	receiver := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")

	req := NewDepositRequest(contract, assets, receiver)
	require.Same(t, contract, req.Contract)
	require.Same(t, assets, req.Assets)
	require.Same(t, receiver, req.Receiver)
}

func TestDepositRequestValidate(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x83f20f44975d03b1b09e64809b757c47f942beea")
	receiver := types.MustNewAddressFromHex("0xba12222222228d8ba445958a75a0704d566bf2c8")
	maxUint256 := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))

	for _, tc := range []struct {
		name string
		req  *DepositRequest
		want string
	}{
		{"nil request", nil, "invalid request: request is nil"},
		{"empty", &DepositRequest{}, "invalid request: contract is nil"},
		{"nil contract", NewDepositRequest(nil, big.NewInt(1_000), receiver), "invalid request: contract is nil"},
		{"nil assets", NewDepositRequest(contract, nil, receiver), "invalid request: assets is nil"},
		{"negative assets", NewDepositRequest(contract, big.NewInt(-1), receiver), "invalid request: assets is out of uint256 range"},
		{"zero assets", NewDepositRequest(contract, big.NewInt(0), receiver), ""},
		{"max uint256 assets", NewDepositRequest(contract, maxUint256, receiver), ""},
		{"nil receiver", NewDepositRequest(contract, big.NewInt(1_000), nil), "invalid request: receiver is nil"},
		{"zero address receiver", NewDepositRequest(contract, big.NewInt(1_000), types.ZeroAddress()), ""},
		{"valid", NewDepositRequest(contract, big.NewInt(1_000), receiver), ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.req.Validate()
			if tc.want == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, tc.want)
		})
	}
}

func TestNewMaxMintRequest(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x83f20f44975d03b1b09e64809b757c47f942beea")
	receiver := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")

	req := NewMaxMintRequest(contract, receiver)
	require.Same(t, contract, req.Contract)
	require.Same(t, receiver, req.Receiver)
}

func TestMaxMintRequestValidate(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x83f20f44975d03b1b09e64809b757c47f942beea")
	receiver := types.MustNewAddressFromHex("0xba12222222228d8ba445958a75a0704d566bf2c8")

	for _, tc := range []struct {
		name string
		req  *MaxMintRequest
		want string
	}{
		{"nil request", nil, "invalid request: request is nil"},
		{"empty", &MaxMintRequest{}, "invalid request: contract is nil"},
		{"nil contract", NewMaxMintRequest(nil, receiver), "invalid request: contract is nil"},
		{"nil receiver", NewMaxMintRequest(contract, nil), "invalid request: receiver is nil"},
		{"zero address receiver", NewMaxMintRequest(contract, types.ZeroAddress()), ""},
		{"valid", NewMaxMintRequest(contract, receiver), ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.req.Validate()
			if tc.want == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, tc.want)
		})
	}
}

func TestNewPreviewMintRequest(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x83f20f44975d03b1b09e64809b757c47f942beea")
	shares := big.NewInt(1_000)

	req := NewPreviewMintRequest(contract, shares)
	require.Same(t, contract, req.Contract)
	require.Same(t, shares, req.Shares)
}

func TestPreviewMintRequestValidate(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x83f20f44975d03b1b09e64809b757c47f942beea")
	maxUint256 := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))

	for _, tc := range []struct {
		name string
		req  *PreviewMintRequest
		want string
	}{
		{"nil request", nil, "invalid request: request is nil"},
		{"empty", &PreviewMintRequest{}, "invalid request: contract is nil"},
		{"nil contract", NewPreviewMintRequest(nil, big.NewInt(1_000)), "invalid request: contract is nil"},
		{"nil shares", NewPreviewMintRequest(contract, nil), "invalid request: shares is nil"},
		{"negative shares", NewPreviewMintRequest(contract, big.NewInt(-1)), "invalid request: shares is out of uint256 range"},
		{"zero shares", NewPreviewMintRequest(contract, big.NewInt(0)), ""},
		{"max uint256 shares", NewPreviewMintRequest(contract, maxUint256), ""},
		{"valid", NewPreviewMintRequest(contract, big.NewInt(1_000)), ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.req.Validate()
			if tc.want == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, tc.want)
		})
	}
}

func TestNewMintRequest(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x83f20f44975d03b1b09e64809b757c47f942beea")
	shares := big.NewInt(1_000)
	receiver := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")

	req := NewMintRequest(contract, shares, receiver)
	require.Same(t, contract, req.Contract)
	require.Same(t, shares, req.Shares)
	require.Same(t, receiver, req.Receiver)
}

func TestMintRequestValidate(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x83f20f44975d03b1b09e64809b757c47f942beea")
	receiver := types.MustNewAddressFromHex("0xba12222222228d8ba445958a75a0704d566bf2c8")
	maxUint256 := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))

	for _, tc := range []struct {
		name string
		req  *MintRequest
		want string
	}{
		{"nil request", nil, "invalid request: request is nil"},
		{"empty", &MintRequest{}, "invalid request: contract is nil"},
		{"nil contract", NewMintRequest(nil, big.NewInt(1_000), receiver), "invalid request: contract is nil"},
		{"nil shares", NewMintRequest(contract, nil, receiver), "invalid request: shares is nil"},
		{"negative shares", NewMintRequest(contract, big.NewInt(-1), receiver), "invalid request: shares is out of uint256 range"},
		{"zero shares", NewMintRequest(contract, big.NewInt(0), receiver), ""},
		{"max uint256 shares", NewMintRequest(contract, maxUint256, receiver), ""},
		{"nil receiver", NewMintRequest(contract, big.NewInt(1_000), nil), "invalid request: receiver is nil"},
		{"zero address receiver", NewMintRequest(contract, big.NewInt(1_000), types.ZeroAddress()), ""},
		{"valid", NewMintRequest(contract, big.NewInt(1_000), receiver), ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.req.Validate()
			if tc.want == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, tc.want)
		})
	}
}

func TestNewMaxWithdrawRequest(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x83f20f44975d03b1b09e64809b757c47f942beea")
	owner := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")

	req := NewMaxWithdrawRequest(contract, owner)
	require.Same(t, contract, req.Contract)
	require.Same(t, owner, req.Owner)
}

func TestMaxWithdrawRequestValidate(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x83f20f44975d03b1b09e64809b757c47f942beea")
	owner := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")

	for _, tc := range []struct {
		name string
		req  *MaxWithdrawRequest
		want string
	}{
		{"nil request", nil, "invalid request: request is nil"},
		{"empty", &MaxWithdrawRequest{}, "invalid request: contract is nil"},
		{"nil contract", NewMaxWithdrawRequest(nil, owner), "invalid request: contract is nil"},
		{"nil owner", NewMaxWithdrawRequest(contract, nil), "invalid request: owner is nil"},
		{"zero address owner", NewMaxWithdrawRequest(contract, types.ZeroAddress()), ""},
		{"valid", NewMaxWithdrawRequest(contract, owner), ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.req.Validate()
			if tc.want == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, tc.want)
		})
	}
}

func TestNewPreviewWithdrawRequest(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x83f20f44975d03b1b09e64809b757c47f942beea")
	assets := big.NewInt(1_000)

	req := NewPreviewWithdrawRequest(contract, assets)
	require.Same(t, contract, req.Contract)
	require.Same(t, assets, req.Assets)
}

func TestPreviewWithdrawRequestValidate(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x83f20f44975d03b1b09e64809b757c47f942beea")
	maxUint256 := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))

	for _, tc := range []struct {
		name string
		req  *PreviewWithdrawRequest
		want string
	}{
		{"nil request", nil, "invalid request: request is nil"},
		{"empty", &PreviewWithdrawRequest{}, "invalid request: contract is nil"},
		{"nil contract", NewPreviewWithdrawRequest(nil, big.NewInt(1_000)), "invalid request: contract is nil"},
		{"nil assets", NewPreviewWithdrawRequest(contract, nil), "invalid request: assets is nil"},
		{"negative assets", NewPreviewWithdrawRequest(contract, big.NewInt(-1)), "invalid request: assets is out of uint256 range"},
		{"zero assets", NewPreviewWithdrawRequest(contract, big.NewInt(0)), ""},
		{"max uint256 assets", NewPreviewWithdrawRequest(contract, maxUint256), ""},
		{"valid", NewPreviewWithdrawRequest(contract, big.NewInt(1_000)), ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.req.Validate()
			if tc.want == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, tc.want)
		})
	}
}

func TestNewWithdrawRequest(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x83f20f44975d03b1b09e64809b757c47f942beea")
	assets := big.NewInt(1_000)
	receiver := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")
	owner := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")

	req := NewWithdrawRequest(contract, assets, receiver, owner)
	require.Same(t, contract, req.Contract)
	require.Same(t, assets, req.Assets)
	require.Same(t, receiver, req.Receiver)
	require.Same(t, owner, req.Owner)
}

func TestWithdrawRequestValidate(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x83f20f44975d03b1b09e64809b757c47f942beea")
	receiver := types.MustNewAddressFromHex("0xba12222222228d8ba445958a75a0704d566bf2c8")
	owner := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")
	maxUint256 := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))

	for _, tc := range []struct {
		name string
		req  *WithdrawRequest
		want string
	}{
		{"nil request", nil, "invalid request: request is nil"},
		{"empty", &WithdrawRequest{}, "invalid request: contract is nil"},
		{"nil contract", NewWithdrawRequest(nil, big.NewInt(1_000), receiver, owner), "invalid request: contract is nil"},
		{"nil assets", NewWithdrawRequest(contract, nil, receiver, owner), "invalid request: assets is nil"},
		{"negative assets", NewWithdrawRequest(contract, big.NewInt(-1), receiver, owner), "invalid request: assets is out of uint256 range"},
		{"zero assets", NewWithdrawRequest(contract, big.NewInt(0), receiver, owner), ""},
		{"max uint256 assets", NewWithdrawRequest(contract, maxUint256, receiver, owner), ""},
		{"nil receiver", NewWithdrawRequest(contract, big.NewInt(1_000), nil, owner), "invalid request: receiver is nil"},
		{"zero address receiver", NewWithdrawRequest(contract, big.NewInt(1_000), types.ZeroAddress(), owner), ""},
		{"nil owner", NewWithdrawRequest(contract, big.NewInt(1_000), receiver, nil), "invalid request: owner is nil"},
		{"zero address owner", NewWithdrawRequest(contract, big.NewInt(1_000), receiver, types.ZeroAddress()), ""},
		{"valid", NewWithdrawRequest(contract, big.NewInt(1_000), receiver, owner), ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.req.Validate()
			if tc.want == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, tc.want)
		})
	}
}

func TestNewMaxRedeemRequest(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x83f20f44975d03b1b09e64809b757c47f942beea")
	owner := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")

	req := NewMaxRedeemRequest(contract, owner)
	require.Same(t, contract, req.Contract)
	require.Same(t, owner, req.Owner)
}

func TestMaxRedeemRequestValidate(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x83f20f44975d03b1b09e64809b757c47f942beea")
	owner := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")

	for _, tc := range []struct {
		name string
		req  *MaxRedeemRequest
		want string
	}{
		{"nil request", nil, "invalid request: request is nil"},
		{"empty", &MaxRedeemRequest{}, "invalid request: contract is nil"},
		{"nil contract", NewMaxRedeemRequest(nil, owner), "invalid request: contract is nil"},
		{"nil owner", NewMaxRedeemRequest(contract, nil), "invalid request: owner is nil"},
		{"zero address owner", NewMaxRedeemRequest(contract, types.ZeroAddress()), ""},
		{"valid", NewMaxRedeemRequest(contract, owner), ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.req.Validate()
			if tc.want == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, tc.want)
		})
	}
}

func TestNewPreviewRedeemRequest(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x83f20f44975d03b1b09e64809b757c47f942beea")
	shares := big.NewInt(1_000)

	req := NewPreviewRedeemRequest(contract, shares)
	require.Same(t, contract, req.Contract)
	require.Same(t, shares, req.Shares)
}

func TestPreviewRedeemRequestValidate(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x83f20f44975d03b1b09e64809b757c47f942beea")
	maxUint256 := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))

	for _, tc := range []struct {
		name string
		req  *PreviewRedeemRequest
		want string
	}{
		{"nil request", nil, "invalid request: request is nil"},
		{"empty", &PreviewRedeemRequest{}, "invalid request: contract is nil"},
		{"nil contract", NewPreviewRedeemRequest(nil, big.NewInt(1_000)), "invalid request: contract is nil"},
		{"nil shares", NewPreviewRedeemRequest(contract, nil), "invalid request: shares is nil"},
		{"negative shares", NewPreviewRedeemRequest(contract, big.NewInt(-1)), "invalid request: shares is out of uint256 range"},
		{"zero shares", NewPreviewRedeemRequest(contract, big.NewInt(0)), ""},
		{"max uint256 shares", NewPreviewRedeemRequest(contract, maxUint256), ""},
		{"valid", NewPreviewRedeemRequest(contract, big.NewInt(1_000)), ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.req.Validate()
			if tc.want == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, tc.want)
		})
	}
}

func TestNewRedeemRequest(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x83f20f44975d03b1b09e64809b757c47f942beea")
	shares := big.NewInt(1_000)
	receiver := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")
	owner := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")

	req := NewRedeemRequest(contract, shares, receiver, owner)
	require.Same(t, contract, req.Contract)
	require.Same(t, shares, req.Shares)
	require.Same(t, receiver, req.Receiver)
	require.Same(t, owner, req.Owner)
}

func TestRedeemRequestValidate(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x83f20f44975d03b1b09e64809b757c47f942beea")
	receiver := types.MustNewAddressFromHex("0xba12222222228d8ba445958a75a0704d566bf2c8")
	owner := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")
	maxUint256 := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))

	for _, tc := range []struct {
		name string
		req  *RedeemRequest
		want string
	}{
		{"nil request", nil, "invalid request: request is nil"},
		{"empty", &RedeemRequest{}, "invalid request: contract is nil"},
		{"nil contract", NewRedeemRequest(nil, big.NewInt(1_000), receiver, owner), "invalid request: contract is nil"},
		{"nil shares", NewRedeemRequest(contract, nil, receiver, owner), "invalid request: shares is nil"},
		{"negative shares", NewRedeemRequest(contract, big.NewInt(-1), receiver, owner), "invalid request: shares is out of uint256 range"},
		{"zero shares", NewRedeemRequest(contract, big.NewInt(0), receiver, owner), ""},
		{"max uint256 shares", NewRedeemRequest(contract, maxUint256, receiver, owner), ""},
		{"nil receiver", NewRedeemRequest(contract, big.NewInt(1_000), nil, owner), "invalid request: receiver is nil"},
		{"zero address receiver", NewRedeemRequest(contract, big.NewInt(1_000), types.ZeroAddress(), owner), ""},
		{"nil owner", NewRedeemRequest(contract, big.NewInt(1_000), receiver, nil), "invalid request: owner is nil"},
		{"zero address owner", NewRedeemRequest(contract, big.NewInt(1_000), receiver, types.ZeroAddress()), ""},
		{"valid", NewRedeemRequest(contract, big.NewInt(1_000), receiver, owner), ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.req.Validate()
			if tc.want == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, tc.want)
		})
	}
}

func TestClientMethodsRejectInvalidRequestWithoutRPC(t *testing.T) {
	e := New(mocks.NewClient(t))

	for _, tc := range []struct {
		method string
		call   func() error
	}{
		{
			"asset",
			func() error {
				_, err := e.Asset(t.Context(), nil, &AssetRequest{})
				return err
			},
		},
		{
			"totalAssets",
			func() error {
				_, err := e.TotalAssets(t.Context(), nil, &TotalAssetsRequest{})
				return err
			},
		},
		{
			"convertToShares",
			func() error {
				_, err := e.ConvertToShares(t.Context(), nil, &ConvertToSharesRequest{})
				return err
			},
		},
		{
			"convertToAssets",
			func() error {
				_, err := e.ConvertToAssets(t.Context(), nil, &ConvertToAssetsRequest{})
				return err
			},
		},
		{
			"maxDeposit",
			func() error {
				_, err := e.MaxDeposit(t.Context(), nil, &MaxDepositRequest{})
				return err
			},
		},
		{
			"previewDeposit",
			func() error {
				_, err := e.PreviewDeposit(t.Context(), nil, &PreviewDepositRequest{})
				return err
			},
		},
		{
			"maxMint",
			func() error {
				_, err := e.MaxMint(t.Context(), nil, &MaxMintRequest{})
				return err
			},
		},
		{
			"previewMint",
			func() error {
				_, err := e.PreviewMint(t.Context(), nil, &PreviewMintRequest{})
				return err
			},
		},
		{
			"maxWithdraw",
			func() error {
				_, err := e.MaxWithdraw(t.Context(), nil, &MaxWithdrawRequest{})
				return err
			},
		},
		{
			"previewWithdraw",
			func() error {
				_, err := e.PreviewWithdraw(t.Context(), nil, &PreviewWithdrawRequest{})
				return err
			},
		},
		{
			"maxRedeem",
			func() error {
				_, err := e.MaxRedeem(t.Context(), nil, &MaxRedeemRequest{})
				return err
			},
		},
		{
			"previewRedeem",
			func() error {
				_, err := e.PreviewRedeem(t.Context(), nil, &PreviewRedeemRequest{})
				return err
			},
		},
		{
			"callDeposit",
			func() error {
				_, err := e.CallDeposit(t.Context(), nil, &DepositRequest{})
				return err
			},
		},
		{
			"callMint",
			func() error {
				_, err := e.CallMint(t.Context(), nil, &MintRequest{})
				return err
			},
		},
		{
			"callWithdraw",
			func() error {
				_, err := e.CallWithdraw(t.Context(), nil, &WithdrawRequest{})
				return err
			},
		},
		{
			"callRedeem",
			func() error {
				_, err := e.CallRedeem(t.Context(), nil, &RedeemRequest{})
				return err
			},
		},
		{
			"deposit",
			func() error {
				signed, err := e.Deposit(t.Context(), nil, &DepositRequest{})
				require.Nil(t, signed)
				return err
			},
		},
		{
			"mint",
			func() error {
				signed, err := e.Mint(t.Context(), nil, &MintRequest{})
				require.Nil(t, signed)
				return err
			},
		},
		{
			"withdraw",
			func() error {
				signed, err := e.Withdraw(t.Context(), nil, &WithdrawRequest{})
				require.Nil(t, signed)
				return err
			},
		},
		{
			"redeem",
			func() error {
				signed, err := e.Redeem(t.Context(), nil, &RedeemRequest{})
				require.Nil(t, signed)
				return err
			},
		},
	} {
		err := tc.call()
		require.ErrorIs(t, err, bind.ErrInvalidRequest, tc.method)
		require.EqualError(t, err, "erc4626: "+tc.method+": invalid request: contract is nil", tc.method)
	}
}

func TestRequestsRejectOutOfRangeAmounts(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	to := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	top := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))
	over := new(big.Int).Lsh(big.NewInt(1), 256)

	for _, tc := range []struct {
		msg   string
		build func(x *big.Int) interface{ Validate() error }
	}{
		{"invalid request: assets is out of uint256 range", func(x *big.Int) interface{ Validate() error } { return NewConvertToSharesRequest(contract, x) }},
		{"invalid request: shares is out of uint256 range", func(x *big.Int) interface{ Validate() error } { return NewConvertToAssetsRequest(contract, x) }},
		{"invalid request: assets is out of uint256 range", func(x *big.Int) interface{ Validate() error } { return NewPreviewDepositRequest(contract, x) }},
		{"invalid request: assets is out of uint256 range", func(x *big.Int) interface{ Validate() error } { return NewDepositRequest(contract, x, to) }},
		{"invalid request: shares is out of uint256 range", func(x *big.Int) interface{ Validate() error } { return NewPreviewMintRequest(contract, x) }},
		{"invalid request: shares is out of uint256 range", func(x *big.Int) interface{ Validate() error } { return NewMintRequest(contract, x, to) }},
		{"invalid request: assets is out of uint256 range", func(x *big.Int) interface{ Validate() error } { return NewPreviewWithdrawRequest(contract, x) }},
		{"invalid request: assets is out of uint256 range", func(x *big.Int) interface{ Validate() error } { return NewWithdrawRequest(contract, x, to, to) }},
		{"invalid request: shares is out of uint256 range", func(x *big.Int) interface{ Validate() error } { return NewPreviewRedeemRequest(contract, x) }},
		{"invalid request: shares is out of uint256 range", func(x *big.Int) interface{ Validate() error } { return NewRedeemRequest(contract, x, to, to) }},
	} {
		for _, x := range []*big.Int{big.NewInt(-1), over} {
			r := tc.build(x)
			err := r.Validate()
			require.ErrorIs(t, err, bind.ErrInvalidRequest, "%T %s", r, x)
			require.EqualError(t, err, tc.msg, "%T %s", r, x)
		}
		require.NoError(t, tc.build(top).Validate(), tc.msg)
	}
}
