package morpho

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc2612"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc4626"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestVaultV2ReadsSendCallAndDecode(t *testing.T) {
	vault := types.MustNewAddressFromHex("0xBEEF01735c132Ada46AA9aA4c54623cAA92A64CB")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	adapter := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	id := types.MustNewHashFromHex("0x00000000000000000000000000000000000000000000000000000000000000ff")
	selector := abi.Selector{0x12, 0x34, 0x56, 0x78}
	pending := []byte{0xde, 0xad, 0xbe, 0xef}
	opts := bind.NewCallOptions().WithFrom(user).WithBlock("0x1b4")
	amount := big.NewInt(2_000)

	addrWord, err := abi.Pack(abi.NewTypes(abi.Address), user)
	require.NoError(t, err)
	amountWord, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(1_990))
	require.NoError(t, err)
	trueWord, err := abi.Pack(abi.NewTypes(abi.Bool), true)
	require.NoError(t, err)
	bytesWord, err := abi.Pack(abi.NewTypes(abi.Bytes), []byte{0xab, 0xcd})
	require.NoError(t, err)
	accrued, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256, abi.Uint256), big.NewInt(5), big.NewInt(6), big.NewInt(7))
	require.NoError(t, err)
	cd19, err := EncodeVaultV2IsSentinel(user)
	require.NoError(t, err)
	cd20, err := EncodeVaultV2IsAllocator(user)
	require.NoError(t, err)
	cd21, err := EncodeVaultV2IsAdapter(user)
	require.NoError(t, err)
	cd22, err := EncodeVaultV2CanSendShares(user)
	require.NoError(t, err)
	cd23, err := EncodeVaultV2CanReceiveShares(user)
	require.NoError(t, err)
	cd24, err := EncodeVaultV2CanSendAssets(user)
	require.NoError(t, err)
	cd25, err := EncodeVaultV2CanReceiveAssets(user)
	require.NoError(t, err)
	cd26, err := EncodeVaultV2Allocation(id)
	require.NoError(t, err)
	cd27, err := EncodeVaultV2AbsoluteCap(id)
	require.NoError(t, err)
	cd28, err := EncodeVaultV2RelativeCap(id)
	require.NoError(t, err)
	cd29, err := EncodeVaultV2Adapter(big.NewInt(3))
	require.NoError(t, err)
	cd30, err := EncodeVaultV2ForceDeallocatePenalty(adapter)
	require.NoError(t, err)
	cd31, err := EncodeVaultV2Timelock(selector)
	require.NoError(t, err)
	cd32, err := EncodeVaultV2IsAbdicated(selector)
	require.NoError(t, err)
	cd33, err := EncodeVaultV2ExecutableAt(pending)
	require.NoError(t, err)
	isVaultV2, err := EncodeIsVaultV2(user)
	require.NoError(t, err)
	vaultDeposit, err := erc4626.EncodeDeposit(amount, user)
	require.NoError(t, err)
	vaultMint, err := erc4626.EncodeMint(amount, user)
	require.NoError(t, err)
	vaultWithdraw, err := erc4626.EncodeWithdraw(amount, user, user)
	require.NoError(t, err)
	vaultRedeem, err := erc4626.EncodeRedeem(amount, user, user)
	require.NoError(t, err)
	forceDeallocate, err := EncodeVaultV2ForceDeallocate(adapter, pending, amount, user)
	require.NoError(t, err)
	shareNonces, err := erc2612.EncodeNonces(user)
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		calldata []byte
		result   []byte
		call     func(v *VaultV2) (any, error)
		want     string
	}{
		{"virtualShares", EncodeVaultV2VirtualShares(), amountWord, func(v *VaultV2) (any, error) {
			return v.GetVirtualShares(t.Context(), opts, NewVaultV2Request(vault))
		}, "1990"},
		{"owner", EncodeVaultV2Owner(), addrWord, func(v *VaultV2) (any, error) {
			return v.GetOwner(t.Context(), opts, NewVaultV2Request(vault))
		}, user.String()},
		{"curator", EncodeVaultV2Curator(), addrWord, func(v *VaultV2) (any, error) {
			return v.GetCurator(t.Context(), opts, NewVaultV2Request(vault))
		}, user.String()},
		{"receiveSharesGate", EncodeVaultV2ReceiveSharesGate(), addrWord, func(v *VaultV2) (any, error) {
			return v.GetReceiveSharesGate(t.Context(), opts, NewVaultV2Request(vault))
		}, user.String()},
		{"sendSharesGate", EncodeVaultV2SendSharesGate(), addrWord, func(v *VaultV2) (any, error) {
			return v.GetSendSharesGate(t.Context(), opts, NewVaultV2Request(vault))
		}, user.String()},
		{"receiveAssetsGate", EncodeVaultV2ReceiveAssetsGate(), addrWord, func(v *VaultV2) (any, error) {
			return v.GetReceiveAssetsGate(t.Context(), opts, NewVaultV2Request(vault))
		}, user.String()},
		{"sendAssetsGate", EncodeVaultV2SendAssetsGate(), addrWord, func(v *VaultV2) (any, error) {
			return v.GetSendAssetsGate(t.Context(), opts, NewVaultV2Request(vault))
		}, user.String()},
		{"adapterRegistry", EncodeVaultV2AdapterRegistry(), addrWord, func(v *VaultV2) (any, error) {
			return v.GetAdapterRegistry(t.Context(), opts, NewVaultV2Request(vault))
		}, user.String()},
		{"firstTotalAssets", EncodeVaultV2FirstTotalAssets(), amountWord, func(v *VaultV2) (any, error) {
			return v.GetFirstTotalAssets(t.Context(), opts, NewVaultV2Request(vault))
		}, "1990"},
		{"_totalAssets", EncodeVaultV2StoredTotalAssets(), amountWord, func(v *VaultV2) (any, error) {
			return v.GetStoredTotalAssets(t.Context(), opts, NewVaultV2Request(vault))
		}, "1990"},
		{"lastUpdate", EncodeVaultV2LastUpdate(), amountWord, func(v *VaultV2) (any, error) {
			return v.GetLastUpdate(t.Context(), opts, NewVaultV2Request(vault))
		}, "1990"},
		{"maxRate", EncodeVaultV2MaxRate(), amountWord, func(v *VaultV2) (any, error) {
			return v.GetMaxRate(t.Context(), opts, NewVaultV2Request(vault))
		}, "1990"},
		{"adaptersLength", EncodeVaultV2AdaptersLength(), amountWord, func(v *VaultV2) (any, error) {
			return v.GetAdaptersLength(t.Context(), opts, NewVaultV2Request(vault))
		}, "1990"},
		{"liquidityAdapter", EncodeVaultV2LiquidityAdapter(), addrWord, func(v *VaultV2) (any, error) {
			return v.GetLiquidityAdapter(t.Context(), opts, NewVaultV2Request(vault))
		}, user.String()},
		{"liquidityData", EncodeVaultV2LiquidityData(), bytesWord, func(v *VaultV2) (any, error) {
			return v.GetLiquidityData(t.Context(), opts, NewVaultV2Request(vault))
		}, "[171 205]"},
		{"performanceFee", EncodeVaultV2PerformanceFee(), amountWord, func(v *VaultV2) (any, error) {
			return v.GetPerformanceFee(t.Context(), opts, NewVaultV2Request(vault))
		}, "1990"},
		{"performanceFeeRecipient", EncodeVaultV2PerformanceFeeRecipient(), addrWord, func(v *VaultV2) (any, error) {
			return v.GetPerformanceFeeRecipient(t.Context(), opts, NewVaultV2Request(vault))
		}, user.String()},
		{"managementFee", EncodeVaultV2ManagementFee(), amountWord, func(v *VaultV2) (any, error) {
			return v.GetManagementFee(t.Context(), opts, NewVaultV2Request(vault))
		}, "1990"},
		{"managementFeeRecipient", EncodeVaultV2ManagementFeeRecipient(), addrWord, func(v *VaultV2) (any, error) {
			return v.GetManagementFeeRecipient(t.Context(), opts, NewVaultV2Request(vault))
		}, user.String()},
		{"isSentinel", cd19, trueWord, func(v *VaultV2) (any, error) {
			return v.IsSentinel(t.Context(), opts, NewVaultV2AccountRequest(vault, user))
		}, "true"},
		{"isAllocator", cd20, trueWord, func(v *VaultV2) (any, error) {
			return v.IsAllocator(t.Context(), opts, NewVaultV2AccountRequest(vault, user))
		}, "true"},
		{"isAdapter", cd21, trueWord, func(v *VaultV2) (any, error) {
			return v.IsAdapter(t.Context(), opts, NewVaultV2AccountRequest(vault, user))
		}, "true"},
		{"canSendShares", cd22, trueWord, func(v *VaultV2) (any, error) {
			return v.CanSendShares(t.Context(), opts, NewVaultV2AccountRequest(vault, user))
		}, "true"},
		{"canReceiveShares", cd23, trueWord, func(v *VaultV2) (any, error) {
			return v.CanReceiveShares(t.Context(), opts, NewVaultV2AccountRequest(vault, user))
		}, "true"},
		{"canSendAssets", cd24, trueWord, func(v *VaultV2) (any, error) {
			return v.CanSendAssets(t.Context(), opts, NewVaultV2AccountRequest(vault, user))
		}, "true"},
		{"canReceiveAssets", cd25, trueWord, func(v *VaultV2) (any, error) {
			return v.CanReceiveAssets(t.Context(), opts, NewVaultV2AccountRequest(vault, user))
		}, "true"},
		{"allocation", cd26, amountWord, func(v *VaultV2) (any, error) {
			return v.GetAllocation(t.Context(), opts, NewVaultV2IDRequest(vault, id))
		}, "1990"},
		{"absoluteCap", cd27, amountWord, func(v *VaultV2) (any, error) {
			return v.GetAbsoluteCap(t.Context(), opts, NewVaultV2IDRequest(vault, id))
		}, "1990"},
		{"relativeCap", cd28, amountWord, func(v *VaultV2) (any, error) {
			return v.GetRelativeCap(t.Context(), opts, NewVaultV2IDRequest(vault, id))
		}, "1990"},
		{"adapters", cd29, addrWord, func(v *VaultV2) (any, error) {
			return v.GetAdapter(t.Context(), opts, NewVaultV2IndexRequest(vault, big.NewInt(3)))
		}, user.String()},
		{"forceDeallocatePenalty", cd30, amountWord, func(v *VaultV2) (any, error) {
			return v.GetForceDeallocatePenalty(t.Context(), opts, NewVaultV2AdapterRequest(vault, adapter))
		}, "1990"},
		{"timelock", cd31, amountWord, func(v *VaultV2) (any, error) {
			return v.GetTimelock(t.Context(), opts, NewVaultV2SelectorRequest(vault, selector))
		}, "1990"},
		{"abdicated", cd32, trueWord, func(v *VaultV2) (any, error) {
			return v.IsAbdicated(t.Context(), opts, NewVaultV2SelectorRequest(vault, selector))
		}, "true"},
		{"executableAt", cd33, amountWord, func(v *VaultV2) (any, error) {
			return v.GetExecutableAt(t.Context(), opts, NewVaultV2DataRequest(vault, pending))
		}, "1990"},
		{"accrueInterestView", EncodeVaultV2AccrueInterestView(), accrued, func(v *VaultV2) (any, error) {
			got, err := v.GetAccrueInterestView(t.Context(), opts, NewVaultV2Request(vault))
			if err != nil {
				return nil, err
			}
			return []*big.Int{got.NewTotalAssets, got.PerformanceFeeShares, got.ManagementFeeShares}, nil
		}, "[5 6 7]"},
		{"realAssets", EncodeAdapterRealAssets(), amountWord, func(v *VaultV2) (any, error) {
			return v.GetAdapterRealAssets(t.Context(), opts, NewVaultV2Request(vault))
		}, "1990"},
		{"isVaultV2", isVaultV2, trueWord, func(v *VaultV2) (any, error) {
			return v.IsVaultV2(t.Context(), opts, NewIsVaultV2Request(vault, user))
		}, "true"},
		{"callDeposit", vaultDeposit, amountWord, func(v *VaultV2) (any, error) {
			return v.CallDeposit(t.Context(), opts, erc4626.NewDepositRequest(vault, amount, user))
		}, "1990"},
		{"callMint", vaultMint, amountWord, func(v *VaultV2) (any, error) {
			return v.CallMint(t.Context(), opts, erc4626.NewMintRequest(vault, amount, user))
		}, "1990"},
		{"callWithdraw", vaultWithdraw, amountWord, func(v *VaultV2) (any, error) {
			return v.CallWithdraw(t.Context(), opts, erc4626.NewWithdrawRequest(vault, amount, user, user))
		}, "1990"},
		{"callRedeem", vaultRedeem, amountWord, func(v *VaultV2) (any, error) {
			return v.CallRedeem(t.Context(), opts, erc4626.NewRedeemRequest(vault, amount, user, user))
		}, "1990"},
		{"callForceDeallocate", forceDeallocate, amountWord, func(v *VaultV2) (any, error) {
			return v.CallForceDeallocate(t.Context(), opts, NewForceDeallocateRequest(vault, adapter, pending, amount, user))
		}, "1990"},
		{"erc4626 asset", erc4626.EncodeAsset(), addrWord, func(v *VaultV2) (any, error) {
			return v.Asset(t.Context(), opts, erc4626.NewAssetRequest(vault))
		}, user.String()},
		{"erc2612 nonces", shareNonces, amountWord, func(v *VaultV2) (any, error) {
			return v.Nonces(t.Context(), opts, erc2612.NewNoncesRequest(vault, user))
		}, "1990"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				require.Equal(t, rpc.MethodETHCall, e.Method)
				params, ok := e.Params.([]any)
				require.True(t, ok)
				require.Len(t, params, 2)
				call, ok := params[0].(*rpc.CallArgs)
				require.True(t, ok)
				require.Equal(t, vault.String(), call.To)
				require.Equal(t, user.String(), call.From)
				require.Equal(t, encoding.Hex.EncodePrefixed(tc.calldata), call.Data)
				require.Empty(t, call.Value)
				require.Equal(t, "0x1b4", params[1])
				*e.Result.(*string) = encoding.Hex.EncodePrefixed(tc.result)
				return nil
			}).Once()

			got, err := tc.call(NewVaultV2(c))
			require.NoError(t, err)
			require.Equal(t, tc.want, fmt.Sprint(got))
		})
	}
}

func TestVaultV2WritesSignAndSend(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	sender := core.PubkeyToAddress(key.PublicKey())
	vault := types.MustNewAddressFromHex("0xBEEF01735c132Ada46AA9aA4c54623cAA92A64CB")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	adapter := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	amount := big.NewInt(1_000_000)
	pending := []byte{0xde, 0xad, 0xbe, 0xef}

	vaultDeposit, err := erc4626.EncodeDeposit(amount, user)
	require.NoError(t, err)
	vaultMint, err := erc4626.EncodeMint(amount, user)
	require.NoError(t, err)
	vaultWithdraw, err := erc4626.EncodeWithdraw(amount, user, sender)
	require.NoError(t, err)
	vaultRedeem, err := erc4626.EncodeRedeem(amount, user, sender)
	require.NoError(t, err)
	forceDeallocate, err := EncodeVaultV2ForceDeallocate(adapter, pending, amount, sender)
	require.NoError(t, err)
	exit, err := EncodeVaultV2Multicall([][]byte{forceDeallocate, vaultWithdraw})
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		calldata []byte
		send     func(v *VaultV2, opts *bind.TransactOptions) (core.Transaction, error)
	}{
		{"deposit", vaultDeposit, func(v *VaultV2, opts *bind.TransactOptions) (core.Transaction, error) {
			return v.Deposit(t.Context(), opts, erc4626.NewDepositRequest(vault, amount, user))
		}},
		{"mint", vaultMint, func(v *VaultV2, opts *bind.TransactOptions) (core.Transaction, error) {
			return v.Mint(t.Context(), opts, erc4626.NewMintRequest(vault, amount, user))
		}},
		{"withdraw", vaultWithdraw, func(v *VaultV2, opts *bind.TransactOptions) (core.Transaction, error) {
			return v.Withdraw(t.Context(), opts, erc4626.NewWithdrawRequest(vault, amount, user, sender))
		}},
		{"redeem", vaultRedeem, func(v *VaultV2, opts *bind.TransactOptions) (core.Transaction, error) {
			return v.Redeem(t.Context(), opts, erc4626.NewRedeemRequest(vault, amount, user, sender))
		}},
		{"forceDeallocate", forceDeallocate, func(v *VaultV2, opts *bind.TransactOptions) (core.Transaction, error) {
			return v.ForceDeallocate(t.Context(), opts, NewForceDeallocateRequest(vault, adapter, pending, amount, sender))
		}},
		{"accrueInterest", EncodeVaultV2AccrueInterest(), func(v *VaultV2, opts *bind.TransactOptions) (core.Transaction, error) {
			return v.AccrueInterest(t.Context(), opts, NewVaultV2Request(vault))
		}},
		{"multicall", exit, func(v *VaultV2, opts *bind.TransactOptions) (core.Transaction, error) {
			return v.Multicall(t.Context(), opts, NewVaultV2MulticallRequest(vault, [][]byte{forceDeallocate, vaultWithdraw}))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
				WithChainID(big.NewInt(8453)).
				WithNonce(7).
				WithGasLimit(400_000).
				WithGasFeeCap(big.NewInt(30_000_000_000)).
				WithGasTipCap(big.NewInt(1_000_000_000))

			var raw []byte
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				require.Equal(t, rpc.MethodETHSendRawTransaction, e.Method)
				raw, err = encoding.Hex.Decode(e.Params.([]any)[0].(string))
				require.NoError(t, err)
				*e.Result.(*string) = core.Keccak256(raw).String()
				return nil
			}).Once()

			signed, err := tc.send(NewVaultV2(c), bind.NewTransactOptions(key, tmpl))
			require.NoError(t, err)
			hash, err := signed.Hash()
			require.NoError(t, err)
			require.True(t, hash.Equal(core.Keccak256(raw)))

			decoded, err := core.DecodeTransaction(raw)
			require.NoError(t, err)
			dyn, ok := decoded.(*core.DynamicFeeTx)
			require.True(t, ok)
			require.True(t, dyn.To.Equal(vault))
			require.Zero(t, dyn.Value.Sign())
			require.Equal(t, tc.calldata, dyn.Data)
		})
	}
}

func TestVaultV2RejectsBadInputWithoutRPC(t *testing.T) {
	vault := types.MustNewAddressFromHex("0xBEEF01735c132Ada46AA9aA4c54623cAA92A64CB")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	one := big.NewInt(1)
	ctx := t.Context()
	v := NewVaultV2(mocks.NewClient(t))

	for _, opts := range []*bind.CallOptions{nil, bind.NewCallOptions(), bind.NewCallOptions().WithFrom(types.NewAddressFromBytes(nil))} {
		for name, call := range map[string]func() (*big.Int, error){
			"callDeposit": func() (*big.Int, error) { return v.CallDeposit(ctx, opts, erc4626.NewDepositRequest(vault, one, user)) },
			"callMint":    func() (*big.Int, error) { return v.CallMint(ctx, opts, erc4626.NewMintRequest(vault, one, user)) },
			"callWithdraw": func() (*big.Int, error) {
				return v.CallWithdraw(ctx, opts, erc4626.NewWithdrawRequest(vault, one, user, user))
			},
			"callRedeem": func() (*big.Int, error) {
				return v.CallRedeem(ctx, opts, erc4626.NewRedeemRequest(vault, one, user, user))
			},
			"callForceDeallocate": func() (*big.Int, error) {
				return v.CallForceDeallocate(ctx, opts, NewForceDeallocateRequest(vault, user, nil, one, user))
			},
		} {
			out, err := call()
			require.Nil(t, out, name)
			require.ErrorIs(t, err, bind.ErrInvalidRequest, name)
			require.ErrorContains(t, err, "morpho: "+name+": invalid request: opts.From is unset", name)
		}
	}

	valued := bind.NewCallOptions().WithFrom(user).WithValue(one)
	_, err := v.CallDeposit(ctx, valued, erc4626.NewDepositRequest(vault, one, user))
	require.EqualError(t, err, "morpho: callDeposit: invalid request: value 1 sent to a nonpayable function")

	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	sendValue := bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)).WithValue(one)
	_, err = v.Deposit(ctx, sendValue, erc4626.NewDepositRequest(vault, one, user))
	require.EqualError(t, err, "morpho: deposit: invalid request: value 1 sent to a nonpayable function")
	_, err = v.Multicall(ctx, sendValue, NewVaultV2MulticallRequest(vault, [][]byte{{0x01, 0x02, 0x03, 0x04}}))
	require.EqualError(t, err, "morpho: multicall: invalid request: value 1 sent to a nonpayable function")

	for name, call := range map[string]func() error{
		"owner": func() error {
			_, err := v.GetOwner(ctx, nil, nil)
			return err
		},
		"canSendAssets": func() error {
			_, err := v.CanSendAssets(ctx, nil, NewVaultV2AccountRequest(vault, nil))
			return err
		},
		"allocation": func() error {
			_, err := v.GetAllocation(ctx, nil, NewVaultV2IDRequest(vault, nil))
			return err
		},
		"adapters": func() error {
			_, err := v.GetAdapter(ctx, nil, NewVaultV2IndexRequest(vault, big.NewInt(-1)))
			return err
		},
		"isVaultV2": func() error {
			_, err := v.IsVaultV2(ctx, nil, NewIsVaultV2Request(nil, user))
			return err
		},
		"forceDeallocate": func() error {
			_, err := v.ForceDeallocate(ctx, nil, NewForceDeallocateRequest(vault, user, nil, one, types.NewAddressFromBytes(nil)))
			return err
		},
		"multicall": func() error {
			_, err := v.Multicall(ctx, nil, NewVaultV2MulticallRequest(vault, [][]byte{{0x01}}))
			return err
		},
	} {
		err := call()
		require.ErrorIs(t, err, bind.ErrInvalidRequest, name)
		require.ErrorContains(t, err, "morpho: "+name+": invalid request: ", name)
	}
}

func TestVaultV2MapsVaultAndAssetReverts(t *testing.T) {
	vault := types.MustNewAddressFromHex("0xBEEF01735c132Ada46AA9aA4c54623cAA92A64CB")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	from := bind.NewCallOptions().WithFrom(user)
	one := big.NewInt(1)
	cannot := errCannotSendAssetsV2.Selector()
	gateErr := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: []byte(`"` + encoding.Hex.EncodePrefixed(cannot[:]) + `"`)}
	balance, err := abi.NewError("ERC20InsufficientBalance", abi.NewTypes(abi.Address, abi.Uint256, abi.Uint256)).Encode(user, one, one)
	require.NoError(t, err)
	assetErr := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: []byte(`"` + encoding.Hex.EncodePrefixed(balance) + `"`)}
	dial := errors.New("dial tcp: connection refused")

	for _, tc := range []struct {
		rpcErr   error
		sentinel error
	}{
		{fmt.Errorf("rpc: eth_call: %w", gateErr), ErrCannotSendAssets},
		{fmt.Errorf("rpc: eth_call: %w", assetErr), erc20.ErrInsufficientBalance},
		{dial, dial},
	} {
		c := mocks.NewClient(t)
		c.EXPECT().Call(mock.Anything, mock.Anything).Return(tc.rpcErr).Once()
		out, err := NewVaultV2(c).CallDeposit(t.Context(), from, erc4626.NewDepositRequest(vault, one, user))
		require.Nil(t, out)
		require.ErrorIs(t, err, tc.sentinel)
		require.ErrorContains(t, err, "morpho: callDeposit: ")
	}

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: eth_call: %w", gateErr)).Once()
	_, err = NewVaultV2(c).GetOwner(t.Context(), nil, NewVaultV2Request(vault))
	require.ErrorIs(t, err, ErrCannotSendAssets)
}

func TestVaultV2InterfacesReachTheVaultV2Checks(t *testing.T) {
	vault := types.MustNewAddressFromHex("0xBEEF01735c132Ada46AA9aA4c54623cAA92A64CB")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	one := big.NewInt(1)
	ctx := t.Context()
	v := NewVaultV2(mocks.NewClient(t))

	for name, vault4626 := range map[string]erc4626.IERC4626{"vault": v, "IVaultV2": IVaultV2(v)} {
		_, err := vault4626.CallDeposit(ctx, nil, erc4626.NewDepositRequest(vault, one, user))
		require.ErrorContains(t, err, "morpho: callDeposit: ", name)
		_, err = vault4626.CallRedeem(ctx, nil, erc4626.NewRedeemRequest(vault, one, user, user))
		require.ErrorContains(t, err, "morpho: callRedeem: ", name)
	}

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(errors.New("dial tcp: connection refused")).Once()
	_, err := NewVaultV2(c).ERC4626.CallDeposit(ctx, nil, erc4626.NewDepositRequest(vault, one, user))
	require.ErrorContains(t, err, "erc4626: callDeposit: ")
}
