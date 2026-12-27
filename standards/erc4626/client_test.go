package erc4626

import (
	"context"
	"encoding/json/jsontext"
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
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestReadsSendCallAndDecode(t *testing.T) {
	vault := types.MustNewAddressFromHex("0x83f20f44975d03b1b09e64809b757c47f942beea")
	asset := types.MustNewAddressFromHex("0x6b175474e89094c44da98b954eedeac495271d0f")
	receiver := types.MustNewAddressFromHex("0xba12222222228d8ba445958a75a0704d566bf2c8")
	owner := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")
	from := types.MustNewAddressFromHex("0x42180d6de102232fa65f8b62d16d7e5c2154d759")
	amount := big.NewInt(1_000_000)
	result := big.NewInt(987_654)

	assetCalldata := EncodeAsset()
	totalAssetsCalldata := EncodeTotalAssets()
	convertToSharesCalldata, err := EncodeConvertToShares(amount)
	require.NoError(t, err)
	convertToAssetsCalldata, err := EncodeConvertToAssets(amount)
	require.NoError(t, err)
	maxDepositCalldata, err := EncodeMaxDeposit(receiver)
	require.NoError(t, err)
	previewDepositCalldata, err := EncodePreviewDeposit(amount)
	require.NoError(t, err)
	maxMintCalldata, err := EncodeMaxMint(receiver)
	require.NoError(t, err)
	previewMintCalldata, err := EncodePreviewMint(amount)
	require.NoError(t, err)
	maxWithdrawCalldata, err := EncodeMaxWithdraw(owner)
	require.NoError(t, err)
	previewWithdrawCalldata, err := EncodePreviewWithdraw(amount)
	require.NoError(t, err)
	maxRedeemCalldata, err := EncodeMaxRedeem(owner)
	require.NoError(t, err)
	previewRedeemCalldata, err := EncodePreviewRedeem(amount)
	require.NoError(t, err)
	depositCalldata, err := EncodeDeposit(amount, receiver)
	require.NoError(t, err)
	mintCalldata, err := EncodeMint(amount, receiver)
	require.NoError(t, err)
	withdrawCalldata, err := EncodeWithdraw(amount, receiver, owner)
	require.NoError(t, err)
	redeemCalldata, err := EncodeRedeem(amount, receiver, owner)
	require.NoError(t, err)

	addressWord, err := abi.Pack(abi.NewTypes(abi.Address), asset)
	require.NoError(t, err)
	amountWord, err := abi.Pack(abi.NewTypes(abi.Uint256), result)
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		calldata []byte
		word     []byte
		want     any
		call     func(e *ERC4626, opts *bind.CallOptions) (any, error)
	}{
		{
			"asset",
			assetCalldata,
			addressWord,
			asset,
			func(e *ERC4626, opts *bind.CallOptions) (any, error) {
				return e.Asset(t.Context(), opts, NewAssetRequest(vault))
			},
		},
		{
			"totalAssets",
			totalAssetsCalldata,
			amountWord,
			result,
			func(e *ERC4626, opts *bind.CallOptions) (any, error) {
				return e.TotalAssets(t.Context(), opts, NewTotalAssetsRequest(vault))
			},
		},
		{
			"convertToShares",
			convertToSharesCalldata,
			amountWord,
			result,
			func(e *ERC4626, opts *bind.CallOptions) (any, error) {
				return e.ConvertToShares(t.Context(), opts, NewConvertToSharesRequest(vault, amount))
			},
		},
		{
			"convertToAssets",
			convertToAssetsCalldata,
			amountWord,
			result,
			func(e *ERC4626, opts *bind.CallOptions) (any, error) {
				return e.ConvertToAssets(t.Context(), opts, NewConvertToAssetsRequest(vault, amount))
			},
		},
		{
			"maxDeposit",
			maxDepositCalldata,
			amountWord,
			result,
			func(e *ERC4626, opts *bind.CallOptions) (any, error) {
				return e.MaxDeposit(t.Context(), opts, NewMaxDepositRequest(vault, receiver))
			},
		},
		{
			"previewDeposit",
			previewDepositCalldata,
			amountWord,
			result,
			func(e *ERC4626, opts *bind.CallOptions) (any, error) {
				return e.PreviewDeposit(t.Context(), opts, NewPreviewDepositRequest(vault, amount))
			},
		},
		{
			"maxMint",
			maxMintCalldata,
			amountWord,
			result,
			func(e *ERC4626, opts *bind.CallOptions) (any, error) {
				return e.MaxMint(t.Context(), opts, NewMaxMintRequest(vault, receiver))
			},
		},
		{
			"previewMint",
			previewMintCalldata,
			amountWord,
			result,
			func(e *ERC4626, opts *bind.CallOptions) (any, error) {
				return e.PreviewMint(t.Context(), opts, NewPreviewMintRequest(vault, amount))
			},
		},
		{
			"maxWithdraw",
			maxWithdrawCalldata,
			amountWord,
			result,
			func(e *ERC4626, opts *bind.CallOptions) (any, error) {
				return e.MaxWithdraw(t.Context(), opts, NewMaxWithdrawRequest(vault, owner))
			},
		},
		{
			"previewWithdraw",
			previewWithdrawCalldata,
			amountWord,
			result,
			func(e *ERC4626, opts *bind.CallOptions) (any, error) {
				return e.PreviewWithdraw(t.Context(), opts, NewPreviewWithdrawRequest(vault, amount))
			},
		},
		{
			"maxRedeem",
			maxRedeemCalldata,
			amountWord,
			result,
			func(e *ERC4626, opts *bind.CallOptions) (any, error) {
				return e.MaxRedeem(t.Context(), opts, NewMaxRedeemRequest(vault, owner))
			},
		},
		{
			"previewRedeem",
			previewRedeemCalldata,
			amountWord,
			result,
			func(e *ERC4626, opts *bind.CallOptions) (any, error) {
				return e.PreviewRedeem(t.Context(), opts, NewPreviewRedeemRequest(vault, amount))
			},
		},
		{
			"callDeposit",
			depositCalldata,
			amountWord,
			result,
			func(e *ERC4626, opts *bind.CallOptions) (any, error) {
				return e.CallDeposit(t.Context(), opts, NewDepositRequest(vault, amount, receiver))
			},
		},
		{
			"callMint",
			mintCalldata,
			amountWord,
			result,
			func(e *ERC4626, opts *bind.CallOptions) (any, error) {
				return e.CallMint(t.Context(), opts, NewMintRequest(vault, amount, receiver))
			},
		},
		{
			"callWithdraw",
			withdrawCalldata,
			amountWord,
			result,
			func(e *ERC4626, opts *bind.CallOptions) (any, error) {
				return e.CallWithdraw(t.Context(), opts, NewWithdrawRequest(vault, amount, receiver, owner))
			},
		},
		{
			"callRedeem",
			redeemCalldata,
			amountWord,
			result,
			func(e *ERC4626, opts *bind.CallOptions) (any, error) {
				return e.CallRedeem(t.Context(), opts, NewRedeemRequest(vault, amount, receiver, owner))
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				require.Equal(t, rpc.MethodETHCall, e.Method)
				params := e.Params.([]any)
				require.Len(t, params, 2)
				call := params[0].(*rpc.CallArgs)
				require.Equal(t, vault.String(), call.To)
				require.Equal(t, from.String(), call.From)
				require.Equal(t, encoding.Hex.EncodePrefixed(tc.calldata), call.Data)
				require.Equal(t, "0x1953059", params[1])
				*e.Result.(*string) = encoding.Hex.EncodePrefixed(tc.word)
				return nil
			}).Once()

			got, err := tc.call(New(c), bind.NewCallOptions().WithFrom(from).WithBlock("0x1953059"))
			require.NoError(t, err)
			require.Equal(t, fmt.Sprint(tc.want), fmt.Sprint(got))
		})
	}
}

func TestReadsMapRevertToSentinel(t *testing.T) {
	vault := types.MustNewAddressFromHex("0x83f20f44975d03b1b09e64809b757c47f942beea")
	receiver := types.MustNewAddressFromHex("0xba12222222228d8ba445958a75a0704d566bf2c8")
	owner := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")
	amount := big.NewInt(2)

	for _, tc := range []struct {
		name string
		e    *abi.Error
		args []any
		want error
		call func(e *ERC4626) (*big.Int, error)
	}{
		{
			"callDeposit",
			errExceededMaxDeposit,
			[]any{receiver, amount, big.NewInt(1)},
			ErrExceededMaxDeposit,
			func(e *ERC4626) (*big.Int, error) {
				return e.CallDeposit(t.Context(), nil, NewDepositRequest(vault, amount, receiver))
			},
		},
		{
			"callMint",
			errExceededMaxMint,
			[]any{receiver, amount, big.NewInt(1)},
			ErrExceededMaxMint,
			func(e *ERC4626) (*big.Int, error) {
				return e.CallMint(t.Context(), nil, NewMintRequest(vault, amount, receiver))
			},
		},
		{
			"callWithdraw",
			errExceededMaxWithdraw,
			[]any{owner, amount, big.NewInt(1)},
			ErrExceededMaxWithdraw,
			func(e *ERC4626) (*big.Int, error) {
				return e.CallWithdraw(t.Context(), nil, NewWithdrawRequest(vault, amount, receiver, owner))
			},
		},
		{
			"callRedeem",
			errExceededMaxRedeem,
			[]any{owner, amount, big.NewInt(1)},
			ErrExceededMaxRedeem,
			func(e *ERC4626) (*big.Int, error) {
				return e.CallRedeem(t.Context(), nil, NewRedeemRequest(vault, amount, receiver, owner))
			},
		},
		{
			"callDeposit asset allowance",
			abi.NewError("ERC20InsufficientAllowance", abi.NewTypes(abi.Address, abi.Uint256, abi.Uint256)),
			[]any{vault, big.NewInt(0), amount},
			erc20.ErrInsufficientAllowance,
			func(e *ERC4626) (*big.Int, error) {
				return e.CallDeposit(t.Context(), nil, NewDepositRequest(vault, amount, receiver))
			},
		},
		{
			"callDeposit asset balance",
			abi.NewError("ERC20InsufficientBalance", abi.NewTypes(abi.Address, abi.Uint256, abi.Uint256)),
			[]any{owner, big.NewInt(0), amount},
			erc20.ErrInsufficientBalance,
			func(e *ERC4626) (*big.Int, error) {
				return e.CallDeposit(t.Context(), nil, NewDepositRequest(vault, amount, receiver))
			},
		},
		{
			"previewDeposit unknown",
			abi.NewError("Paused", nil),
			nil,
			ErrUnknown,
			func(e *ERC4626) (*big.Int, error) {
				return e.PreviewDeposit(t.Context(), nil, NewPreviewDepositRequest(vault, amount))
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			args, err := abi.Pack(tc.e.Inputs(), tc.args...)
			require.NoError(t, err)
			sel := tc.e.Selector()
			revert := append(append([]byte{}, sel[:]...), args...)

			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: %s: %w", rpc.MethodETHCall, &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"` + encoding.Hex.EncodePrefixed(revert) + `"`)})).Once()

			got, err := tc.call(New(c))
			require.ErrorIs(t, err, tc.want)
			require.Nil(t, got)
		})
	}
}

func TestReadsRejectMalformedResult(t *testing.T) {
	vault := types.MustNewAddressFromHex("0x83f20f44975d03b1b09e64809b757c47f942beea")
	owner := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")

	for _, result := range []string{"0x", "0x01", "0xzz", "0x" + "00000000000000000000000000000000000000000000000000000000000001"} {
		c := mocks.NewClient(t)
		c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
			*e.Result.(*string) = result
			return nil
		}).Twice()

		shares, err := NewERC4626Reader(c).MaxRedeem(t.Context(), nil, NewMaxRedeemRequest(vault, owner))
		require.ErrorContains(t, err, "erc4626: maxRedeem: ", result)
		require.Nil(t, shares, result)

		asset, err := NewERC4626Reader(c).Asset(t.Context(), nil, NewAssetRequest(vault))
		require.ErrorContains(t, err, "erc4626: asset: ", result)
		require.Nil(t, asset, result)
	}
}

func TestWritesSignAndSend(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	sender := core.PubkeyToAddress(key.PublicKey())
	vault := types.MustNewAddressFromHex("0x83f20f44975d03b1b09e64809b757c47f942beea")
	receiver := types.MustNewAddressFromHex("0xba12222222228d8ba445958a75a0704d566bf2c8")
	owner := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")
	amount := big.NewInt(12345)

	depositData, err := EncodeDeposit(amount, receiver)
	require.NoError(t, err)
	mintData, err := EncodeMint(amount, receiver)
	require.NoError(t, err)
	withdrawData, err := EncodeWithdraw(amount, receiver, owner)
	require.NoError(t, err)
	redeemData, err := EncodeRedeem(amount, receiver, owner)
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		calldata []byte
		send     func(e *ERC4626, opts *bind.TransactOptions) (core.Transaction, error)
	}{
		{
			"deposit",
			depositData,
			func(e *ERC4626, opts *bind.TransactOptions) (core.Transaction, error) {
				return e.Deposit(t.Context(), opts, NewDepositRequest(vault, amount, receiver))
			},
		},
		{
			"mint",
			mintData,
			func(e *ERC4626, opts *bind.TransactOptions) (core.Transaction, error) {
				return e.Mint(t.Context(), opts, NewMintRequest(vault, amount, receiver))
			},
		},
		{
			"withdraw",
			withdrawData,
			func(e *ERC4626, opts *bind.TransactOptions) (core.Transaction, error) {
				return e.Withdraw(t.Context(), opts, NewWithdrawRequest(vault, amount, receiver, owner))
			},
		},
		{
			"redeem",
			redeemData,
			func(e *ERC4626, opts *bind.TransactOptions) (core.Transaction, error) {
				return e.Redeem(t.Context(), opts, NewRedeemRequest(vault, amount, receiver, owner))
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
				WithChainID(big.NewInt(1)).
				WithNonce(7).
				WithGasLimit(120_000).
				WithGasFeeCap(big.NewInt(30_000_000_000)).
				WithGasTipCap(big.NewInt(1_000_000_000))

			var raw []byte
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				require.Equal(t, rpc.MethodETHSendRawTransaction, e.Method)
				params, ok := e.Params.([]any)
				require.True(t, ok)
				require.Len(t, params, 1)
				rawHex, ok := params[0].(string)
				require.True(t, ok)
				raw, err = encoding.Hex.Decode(rawHex)
				require.NoError(t, err)
				*e.Result.(*string) = core.Keccak256(raw).String()
				return nil
			}).Once()

			signed, err := tc.send(New(c), bind.NewTransactOptions(key, tmpl))
			require.NoError(t, err)
			hash, err := signed.Hash()
			require.NoError(t, err)
			require.True(t, hash.Equal(core.Keccak256(raw)))
			require.Equal(t, uint64(7), signed.AddressNonce())

			decoded, err := core.DecodeTransaction(raw)
			require.NoError(t, err)
			dyn, ok := decoded.(*core.DynamicFeeTx)
			require.True(t, ok)
			require.True(t, dyn.To.Equal(vault))
			require.Zero(t, dyn.Value.Sign())
			require.Equal(t, tc.calldata, dyn.Data)
			from, err := decoded.Sender()
			require.NoError(t, err)
			require.True(t, from.Equal(sender))
		})
	}
}

func TestWritesMapEstimateRevertToSentinel(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	vault := types.MustNewAddressFromHex("0x83f20f44975d03b1b09e64809b757c47f942beea")
	receiver := types.MustNewAddressFromHex("0xba12222222228d8ba445958a75a0704d566bf2c8")
	owner := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")

	for _, tc := range []struct {
		name string
		e    *abi.Error
		args []any
		want error
		send func(e *ERC4626, opts *bind.TransactOptions) (core.Transaction, error)
	}{
		{
			"deposit",
			errExceededMaxDeposit,
			[]any{receiver, big.NewInt(2), big.NewInt(1)},
			ErrExceededMaxDeposit,
			func(e *ERC4626, opts *bind.TransactOptions) (core.Transaction, error) {
				return e.Deposit(t.Context(), opts, NewDepositRequest(vault, big.NewInt(2), receiver))
			},
		},
		{
			"mint",
			errExceededMaxMint,
			[]any{receiver, big.NewInt(2), big.NewInt(1)},
			ErrExceededMaxMint,
			func(e *ERC4626, opts *bind.TransactOptions) (core.Transaction, error) {
				return e.Mint(t.Context(), opts, NewMintRequest(vault, big.NewInt(2), receiver))
			},
		},
		{
			"withdraw",
			errExceededMaxWithdraw,
			[]any{owner, big.NewInt(2), big.NewInt(1)},
			ErrExceededMaxWithdraw,
			func(e *ERC4626, opts *bind.TransactOptions) (core.Transaction, error) {
				return e.Withdraw(t.Context(), opts, NewWithdrawRequest(vault, big.NewInt(2), receiver, owner))
			},
		},
		{
			"redeem",
			errExceededMaxRedeem,
			[]any{owner, big.NewInt(2), big.NewInt(1)},
			ErrExceededMaxRedeem,
			func(e *ERC4626, opts *bind.TransactOptions) (core.Transaction, error) {
				return e.Redeem(t.Context(), opts, NewRedeemRequest(vault, big.NewInt(2), receiver, owner))
			},
		},
		{
			"deposit non-standard asset",
			errSafeERC20FailedOperation,
			[]any{receiver},
			ErrAssetTransferFailed,
			func(e *ERC4626, opts *bind.TransactOptions) (core.Transaction, error) {
				return e.Deposit(t.Context(), opts, NewDepositRequest(vault, big.NewInt(2), receiver))
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			args, err := abi.Pack(tc.e.Inputs(), tc.args...)
			require.NoError(t, err)
			sel := tc.e.Selector()
			revert := append(append([]byte{}, sel[:]...), args...)

			tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
				WithChainID(big.NewInt(1)).
				WithNonce(7).
				WithGasFeeCap(big.NewInt(30_000_000_000)).
				WithGasTipCap(big.NewInt(1_000_000_000))

			c := mocks.NewClient(t)
			c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
				require.Equal(t, 1, elems.Len())
				require.Equal(t, rpc.MethodETHEstimateGas, elems.GetMethod(0))
				return fmt.Errorf("rpc: %s: %w", rpc.MethodETHEstimateGas, &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"` + encoding.Hex.EncodePrefixed(revert) + `"`)})
			}).Once()

			signed, err := tc.send(New(c), bind.NewTransactOptions(key, tmpl))
			require.ErrorIs(t, err, tc.want)
			require.Nil(t, signed)
		})
	}
}

func TestCallsPropagateContext(t *testing.T) {
	type marker struct{}
	ctx := context.WithValue(t.Context(), marker{}, "erc4626")
	vault := types.MustNewAddressFromHex("0x83f20f44975d03b1b09e64809b757c47f942beea")
	receiver := types.MustNewAddressFromHex("0xba12222222228d8ba445958a75a0704d566bf2c8")
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	amountWord, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(1))
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(got context.Context, e rpc.Element) error {
		require.Equal(t, "erc4626", got.Value(marker{}))
		if e.Method == rpc.MethodETHSendRawTransaction {
			raw, err := encoding.Hex.Decode(e.Params.([]any)[0].(string))
			require.NoError(t, err)
			*e.Result.(*string) = core.Keccak256(raw).String()
			return nil
		}
		*e.Result.(*string) = encoding.Hex.EncodePrefixed(amountWord)
		return nil
	}).Twice()

	_, err = NewERC4626Reader(c).PreviewDeposit(ctx, nil, NewPreviewDepositRequest(vault, big.NewInt(1)))
	require.NoError(t, err)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(1)).
		WithNonce(1).
		WithGasLimit(120_000).
		WithGasFeeCap(big.NewInt(2)).
		WithGasTipCap(big.NewInt(1))
	_, err = NewERC4626Writer(c).Deposit(ctx, bind.NewTransactOptions(key, tmpl), NewDepositRequest(vault, big.NewInt(1), receiver))
	require.NoError(t, err)
}

func TestWritesReturnSignedTxOnBroadcastFailure(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	vault := types.MustNewAddressFromHex("0x83f20f44975d03b1b09e64809b757c47f942beea")
	receiver := types.MustNewAddressFromHex("0xba12222222228d8ba445958a75a0704d566bf2c8")

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(1)).
		WithNonce(9).
		WithGasLimit(120_000).
		WithGasFeeCap(big.NewInt(30_000_000_000)).
		WithGasTipCap(big.NewInt(1_000_000_000))

	var raw []byte
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		if e.Method == rpc.MethodETHGetTransactionByHash {
			return nil
		}
		raw, err = encoding.Hex.Decode(e.Params.([]any)[0].(string))
		require.NoError(t, err)
		return &rpc.ResponseError{Code: -32000, Message: "nonce too low"}
	}).Twice()

	signed, err := NewERC4626Writer(c).Redeem(t.Context(), bind.NewTransactOptions(key, tmpl), NewRedeemRequest(vault, big.NewInt(5), receiver, receiver))
	require.ErrorContains(t, err, "erc4626: redeem: ")
	require.ErrorContains(t, err, "nonce too low")
	require.NotErrorIs(t, err, ErrUnknown)
	require.NotNil(t, signed)
	require.Equal(t, uint64(9), signed.AddressNonce())
	signedHash, err := signed.Hash()
	require.NoError(t, err)
	require.True(t, signedHash.Equal(core.Keccak256(raw)))
}

func TestPromotedERC20MethodsUseShareToken(t *testing.T) {
	vault := types.MustNewAddressFromHex("0x83f20f44975d03b1b09e64809b757c47f942beea")
	owner := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")
	word, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(42))
	require.NoError(t, err)
	calldata, err := erc20.EncodeBalanceOf(owner)
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call := e.Params.([]any)[0].(*rpc.CallArgs)
		require.Equal(t, vault.String(), call.To)
		require.Equal(t, encoding.Hex.EncodePrefixed(calldata), call.Data)
		*e.Result.(*string) = encoding.Hex.EncodePrefixed(word)
		return nil
	}).Once()

	var vaultClient IERC4626 = New(c)
	shares, err := vaultClient.BalanceOf(t.Context(), nil, erc20.NewBalanceOfRequest(vault, owner))
	require.NoError(t, err)
	require.Equal(t, "42", shares.String())
}

func TestConvertPreviewAndCallRedeemStayDistinct(t *testing.T) {
	vault := types.MustNewAddressFromHex("0x83f20f44975d03b1b09e64809b757c47f942beea")
	owner := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")
	shares := big.NewInt(1_000)
	convertCalldata, err := EncodeConvertToAssets(shares)
	require.NoError(t, err)
	previewCalldata, err := EncodePreviewRedeem(shares)
	require.NoError(t, err)
	redeemCalldata, err := EncodeRedeem(shares, owner, owner)
	require.NoError(t, err)
	convertZeroCalldata, err := EncodeConvertToAssets(big.NewInt(0))
	require.NoError(t, err)
	previewZeroCalldata, err := EncodePreviewRedeem(big.NewInt(0))
	require.NoError(t, err)
	redeemZeroCalldata, err := EncodeRedeem(big.NewInt(0), owner, owner)
	require.NoError(t, err)
	words := map[string]int64{
		encoding.Hex.EncodePrefixed(convertCalldata):     1_000,
		encoding.Hex.EncodePrefixed(previewCalldata):     990,
		encoding.Hex.EncodePrefixed(redeemCalldata):      989,
		encoding.Hex.EncodePrefixed(convertZeroCalldata): 0,
		encoding.Hex.EncodePrefixed(previewZeroCalldata): 0,
		encoding.Hex.EncodePrefixed(redeemZeroCalldata):  0,
	}

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call := e.Params.([]any)[0].(*rpc.CallArgs)
		require.Equal(t, vault.String(), call.To)
		v, ok := words[call.Data]
		require.True(t, ok, "unexpected calldata %s", call.Data)
		word, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(v))
		require.NoError(t, err)
		*e.Result.(*string) = encoding.Hex.EncodePrefixed(word)
		return nil
	}).Times(6)
	r := NewERC4626Reader(c)
	opts := bind.NewCallOptions().WithFrom(owner)

	converted, err := r.ConvertToAssets(t.Context(), nil, NewConvertToAssetsRequest(vault, shares))
	require.NoError(t, err)
	require.Equal(t, int64(1_000), converted.Int64())
	previewed, err := r.PreviewRedeem(t.Context(), nil, NewPreviewRedeemRequest(vault, shares))
	require.NoError(t, err)
	require.Equal(t, int64(990), previewed.Int64())
	called, err := r.CallRedeem(t.Context(), opts, NewRedeemRequest(vault, shares, owner, owner))
	require.NoError(t, err)
	require.Equal(t, int64(989), called.Int64())

	converted, err = r.ConvertToAssets(t.Context(), nil, NewConvertToAssetsRequest(vault, big.NewInt(0)))
	require.NoError(t, err)
	require.Zero(t, converted.Sign())
	previewed, err = r.PreviewRedeem(t.Context(), nil, NewPreviewRedeemRequest(vault, big.NewInt(0)))
	require.NoError(t, err)
	require.Zero(t, previewed.Sign())
	called, err = r.CallRedeem(t.Context(), opts, NewRedeemRequest(vault, big.NewInt(0), owner, owner))
	require.NoError(t, err)
	require.Zero(t, called.Sign())
}
