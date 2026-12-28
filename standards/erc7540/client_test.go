package erc7540

import (
	"context"
	"encoding/json/jsontext"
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
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc4626"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc7575"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestReadsSendCallAndDecode(t *testing.T) {
	vault := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	controller := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	operator := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")
	opts := bind.NewCallOptions().WithFrom(controller).WithBlock("0x1b4")
	id := big.NewInt(0)
	word := "0x000000000000000000000000000000000000000000000000000000000000002a"
	trueWord := "0x0000000000000000000000000000000000000000000000000000000000000001"

	pendingDeposit, err := EncodePendingDepositRequest(id, controller)
	require.NoError(t, err)
	claimableDeposit, err := EncodeClaimableDepositRequest(id, controller)
	require.NoError(t, err)
	pendingRedeem, err := EncodePendingRedeemRequest(id, controller)
	require.NoError(t, err)
	claimableRedeem, err := EncodeClaimableRedeemRequest(id, controller)
	require.NoError(t, err)
	isOperator, err := EncodeIsOperator(controller, operator)
	require.NoError(t, err)
	requestDeposit, err := EncodeRequestDeposit(big.NewInt(5), controller, controller)
	require.NoError(t, err)
	requestRedeem, err := EncodeRequestRedeem(big.NewInt(5), controller, controller)
	require.NoError(t, err)
	setOperator, err := EncodeSetOperator(operator, true)
	require.NoError(t, err)
	depositWithController, err := EncodeDepositWithController(big.NewInt(5), operator, controller)
	require.NoError(t, err)
	mintWithController, err := EncodeMintWithController(big.NewInt(5), operator, controller)
	require.NoError(t, err)
	previewDeposit, err := erc4626.EncodePreviewDeposit(big.NewInt(5))
	require.NoError(t, err)
	previewMint, err := erc4626.EncodePreviewMint(big.NewInt(5))
	require.NoError(t, err)
	previewWithdraw, err := erc4626.EncodePreviewWithdraw(big.NewInt(5))
	require.NoError(t, err)
	previewRedeem, err := erc4626.EncodePreviewRedeem(big.NewInt(5))
	require.NoError(t, err)
	deposit, err := erc4626.EncodeDeposit(big.NewInt(5), operator)
	require.NoError(t, err)
	mint, err := erc4626.EncodeMint(big.NewInt(5), operator)
	require.NoError(t, err)
	withdraw, err := erc4626.EncodeWithdraw(big.NewInt(5), operator, controller)
	require.NoError(t, err)
	redeem, err := erc4626.EncodeRedeem(big.NewInt(5), operator, controller)
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		calldata []byte
		result   string
		call     func(e *ERC7540) (string, error)
		want     string
	}{
		{"pendingDepositRequest", pendingDeposit, word, func(e *ERC7540) (string, error) {
			out, err := e.PendingDepositRequest(t.Context(), opts, NewPendingDepositRequestRequest(vault, id, controller))
			if err != nil {
				return "", err
			}
			return out.String(), nil
		}, "42"},
		{"claimableDepositRequest", claimableDeposit, word, func(e *ERC7540) (string, error) {
			out, err := e.ClaimableDepositRequest(t.Context(), opts, NewClaimableDepositRequestRequest(vault, id, controller))
			if err != nil {
				return "", err
			}
			return out.String(), nil
		}, "42"},
		{"pendingRedeemRequest", pendingRedeem, word, func(e *ERC7540) (string, error) {
			out, err := e.PendingRedeemRequest(t.Context(), opts, NewPendingRedeemRequestRequest(vault, id, controller))
			if err != nil {
				return "", err
			}
			return out.String(), nil
		}, "42"},
		{"claimableRedeemRequest", claimableRedeem, word, func(e *ERC7540) (string, error) {
			out, err := e.ClaimableRedeemRequest(t.Context(), opts, NewClaimableRedeemRequestRequest(vault, id, controller))
			if err != nil {
				return "", err
			}
			return out.String(), nil
		}, "42"},
		{"isOperator", isOperator, trueWord, func(e *ERC7540) (string, error) {
			out, err := e.IsOperator(t.Context(), opts, NewIsOperatorRequest(vault, controller, operator))
			if err != nil {
				return "", err
			}
			return fmt.Sprint(out), nil
		}, "true"},
		{"callRequestDeposit", requestDeposit, word, func(e *ERC7540) (string, error) {
			out, err := e.CallRequestDeposit(t.Context(), opts, NewRequestDepositRequest(vault, big.NewInt(5), controller, controller))
			if err != nil {
				return "", err
			}
			return out.String(), nil
		}, "42"},
		{"callRequestRedeem", requestRedeem, word, func(e *ERC7540) (string, error) {
			out, err := e.CallRequestRedeem(t.Context(), opts, NewRequestRedeemRequest(vault, big.NewInt(5), controller, controller))
			if err != nil {
				return "", err
			}
			return out.String(), nil
		}, "42"},
		{"callSetOperator", setOperator, trueWord, func(e *ERC7540) (string, error) {
			out, err := e.CallSetOperator(t.Context(), opts, NewSetOperatorRequest(vault, operator, true))
			if err != nil {
				return "", err
			}
			return fmt.Sprint(out), nil
		}, "true"},
		{"callDepositWithController", depositWithController, word, func(e *ERC7540) (string, error) {
			out, err := e.CallDepositWithController(t.Context(), opts, NewDepositWithControllerRequest(vault, big.NewInt(5), operator, controller))
			if err != nil {
				return "", err
			}
			return out.String(), nil
		}, "42"},
		{"callMintWithController", mintWithController, word, func(e *ERC7540) (string, error) {
			out, err := e.CallMintWithController(t.Context(), opts, NewMintWithControllerRequest(vault, big.NewInt(5), operator, controller))
			if err != nil {
				return "", err
			}
			return out.String(), nil
		}, "42"},
		{"previewDeposit", previewDeposit, word, func(e *ERC7540) (string, error) {
			out, err := e.PreviewDeposit(t.Context(), opts, erc4626.NewPreviewDepositRequest(vault, big.NewInt(5)))
			if err != nil {
				return "", err
			}
			return out.String(), nil
		}, "42"},
		{"previewMint", previewMint, word, func(e *ERC7540) (string, error) {
			out, err := e.PreviewMint(t.Context(), opts, erc4626.NewPreviewMintRequest(vault, big.NewInt(5)))
			if err != nil {
				return "", err
			}
			return out.String(), nil
		}, "42"},
		{"previewWithdraw", previewWithdraw, word, func(e *ERC7540) (string, error) {
			out, err := e.PreviewWithdraw(t.Context(), opts, erc4626.NewPreviewWithdrawRequest(vault, big.NewInt(5)))
			if err != nil {
				return "", err
			}
			return out.String(), nil
		}, "42"},
		{"previewRedeem", previewRedeem, word, func(e *ERC7540) (string, error) {
			out, err := e.PreviewRedeem(t.Context(), opts, erc4626.NewPreviewRedeemRequest(vault, big.NewInt(5)))
			if err != nil {
				return "", err
			}
			return out.String(), nil
		}, "42"},
		{"callDeposit", deposit, word, func(e *ERC7540) (string, error) {
			out, err := e.CallDeposit(t.Context(), opts, erc4626.NewDepositRequest(vault, big.NewInt(5), operator))
			if err != nil {
				return "", err
			}
			return out.String(), nil
		}, "42"},
		{"callMint", mint, word, func(e *ERC7540) (string, error) {
			out, err := e.CallMint(t.Context(), opts, erc4626.NewMintRequest(vault, big.NewInt(5), operator))
			if err != nil {
				return "", err
			}
			return out.String(), nil
		}, "42"},
		{"callWithdraw", withdraw, word, func(e *ERC7540) (string, error) {
			out, err := e.CallWithdraw(t.Context(), opts, erc4626.NewWithdrawRequest(vault, big.NewInt(5), operator, controller))
			if err != nil {
				return "", err
			}
			return out.String(), nil
		}, "42"},
		{"callRedeem", redeem, word, func(e *ERC7540) (string, error) {
			out, err := e.CallRedeem(t.Context(), opts, erc4626.NewRedeemRequest(vault, big.NewInt(5), operator, controller))
			if err != nil {
				return "", err
			}
			return out.String(), nil
		}, "42"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				require.Equal(t, rpc.MethodETHCall, e.Method)
				params := e.Params.([]any)
				call := params[0].(*rpc.CallArgs)
				require.Equal(t, vault.String(), call.To)
				require.Equal(t, controller.String(), call.From)
				require.Equal(t, encoding.Hex.EncodePrefixed(tc.calldata), call.Data)
				require.Equal(t, "0x1b4", params[1])
				*e.Result.(*string) = tc.result
				return nil
			}).Once()

			got, err := tc.call(New(c))
			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}
}

func TestWritesSignAndSend(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	sender := core.PubkeyToAddress(key.PublicKey())
	vault := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	operator := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")
	amount := big.NewInt(12345)

	requestDeposit, err := EncodeRequestDeposit(amount, sender, sender)
	require.NoError(t, err)
	requestRedeem, err := EncodeRequestRedeem(amount, sender, sender)
	require.NoError(t, err)
	setOperator, err := EncodeSetOperator(operator, true)
	require.NoError(t, err)
	depositWithController, err := EncodeDepositWithController(amount, operator, sender)
	require.NoError(t, err)
	mintWithController, err := EncodeMintWithController(amount, operator, sender)
	require.NoError(t, err)
	deposit, err := erc4626.EncodeDeposit(amount, operator)
	require.NoError(t, err)
	mint, err := erc4626.EncodeMint(amount, operator)
	require.NoError(t, err)
	withdraw, err := erc4626.EncodeWithdraw(amount, operator, sender)
	require.NoError(t, err)
	redeem, err := erc4626.EncodeRedeem(amount, operator, sender)
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		calldata []byte
		send     func(e *ERC7540, opts *bind.TransactOptions) (core.Transaction, error)
	}{
		{"requestDeposit", requestDeposit, func(e *ERC7540, opts *bind.TransactOptions) (core.Transaction, error) {
			return e.RequestDeposit(t.Context(), opts, NewRequestDepositRequest(vault, amount, sender, sender))
		}},
		{"requestRedeem", requestRedeem, func(e *ERC7540, opts *bind.TransactOptions) (core.Transaction, error) {
			return e.RequestRedeem(t.Context(), opts, NewRequestRedeemRequest(vault, amount, sender, sender))
		}},
		{"setOperator", setOperator, func(e *ERC7540, opts *bind.TransactOptions) (core.Transaction, error) {
			return e.SetOperator(t.Context(), opts, NewSetOperatorRequest(vault, operator, true))
		}},
		{"depositWithController", depositWithController, func(e *ERC7540, opts *bind.TransactOptions) (core.Transaction, error) {
			return e.DepositWithController(t.Context(), opts, NewDepositWithControllerRequest(vault, amount, operator, sender))
		}},
		{"mintWithController", mintWithController, func(e *ERC7540, opts *bind.TransactOptions) (core.Transaction, error) {
			return e.MintWithController(t.Context(), opts, NewMintWithControllerRequest(vault, amount, operator, sender))
		}},
		{"deposit", deposit, func(e *ERC7540, opts *bind.TransactOptions) (core.Transaction, error) {
			return e.Deposit(t.Context(), opts, erc4626.NewDepositRequest(vault, amount, operator))
		}},
		{"mint", mint, func(e *ERC7540, opts *bind.TransactOptions) (core.Transaction, error) {
			return e.Mint(t.Context(), opts, erc4626.NewMintRequest(vault, amount, operator))
		}},
		{"withdraw", withdraw, func(e *ERC7540, opts *bind.TransactOptions) (core.Transaction, error) {
			return e.Withdraw(t.Context(), opts, erc4626.NewWithdrawRequest(vault, amount, operator, sender))
		}},
		{"redeem", redeem, func(e *ERC7540, opts *bind.TransactOptions) (core.Transaction, error) {
			return e.Redeem(t.Context(), opts, erc4626.NewRedeemRequest(vault, amount, operator, sender))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
				WithChainID(big.NewInt(1)).
				WithNonce(7).
				WithGasLimit(200_000).
				WithGasFeeCap(big.NewInt(30_000_000_000)).
				WithGasTipCap(big.NewInt(1_000_000_000))

			var raw []byte
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				require.Equal(t, rpc.MethodETHSendRawTransaction, e.Method)
				var decErr error
				raw, decErr = encoding.Hex.Decode(e.Params.([]any)[0].(string))
				require.NoError(t, decErr)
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
			require.Equal(t, tc.calldata, dyn.Data)
			from, err := decoded.Sender()
			require.NoError(t, err)
			require.True(t, from.Equal(sender))
		})
	}
}

func TestCallsMapReverts(t *testing.T) {
	vault := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	controller := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	addr := "0000000000000000000000002222222222222222222222222222222222222222"

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xffed6ea3` + addr + addr + `"`)}).Once()
	shares, err := NewERC7540Reader(c).CallDepositWithController(t.Context(), nil, NewDepositWithControllerRequest(vault, big.NewInt(1), controller, controller))
	require.ErrorIs(t, err, ErrInvalidOperator)
	require.Nil(t, shares)

	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xd487041c` + addr + `"`)}).Once()
	ok, err := NewERC7540Reader(c).CallSetOperator(t.Context(), nil, NewSetOperatorRequest(vault, controller, true))
	require.ErrorIs(t, err, ErrInvalidSelfOperator)
	require.False(t, ok)

}

func TestERC4626MethodsMapERC7540Reverts(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	vault := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	controller := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	addr := "0000000000000000000000002222222222222222222222222222222222222222"
	asyncDeposit := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"` + errAsyncDeposit.Selector().String() + `"`)}
	asyncRedeem := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"` + errAsyncRedeem.Selector().String() + `"`)}
	invalidOperator := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xffed6ea3` + addr + addr + `"`)}
	exceededMaxDeposit := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x79012fb2` + addr + "0000000000000000000000000000000000000000000000000000000000000002" + "0000000000000000000000000000000000000000000000000000000000000001" + `"`)}

	for _, tc := range []struct {
		name   string
		revert *rpc.ResponseError
		call   func(e *ERC7540) (*big.Int, error)
		want   error
	}{
		{"previewDeposit", asyncDeposit, func(e *ERC7540) (*big.Int, error) {
			return e.PreviewDeposit(t.Context(), nil, erc4626.NewPreviewDepositRequest(vault, big.NewInt(1)))
		}, ErrAsyncDeposit},
		{"previewMint", asyncDeposit, func(e *ERC7540) (*big.Int, error) {
			return e.PreviewMint(t.Context(), nil, erc4626.NewPreviewMintRequest(vault, big.NewInt(1)))
		}, ErrAsyncDeposit},
		{"previewWithdraw", asyncRedeem, func(e *ERC7540) (*big.Int, error) {
			return e.PreviewWithdraw(t.Context(), nil, erc4626.NewPreviewWithdrawRequest(vault, big.NewInt(1)))
		}, ErrAsyncRedeem},
		{"previewRedeem", asyncRedeem, func(e *ERC7540) (*big.Int, error) {
			return e.PreviewRedeem(t.Context(), nil, erc4626.NewPreviewRedeemRequest(vault, big.NewInt(1)))
		}, ErrAsyncRedeem},
		{"callWithdraw", invalidOperator, func(e *ERC7540) (*big.Int, error) {
			return e.CallWithdraw(t.Context(), nil, erc4626.NewWithdrawRequest(vault, big.NewInt(1), controller, controller))
		}, ErrInvalidOperator},
		{"callRedeem", invalidOperator, func(e *ERC7540) (*big.Int, error) {
			return e.CallRedeem(t.Context(), nil, erc4626.NewRedeemRequest(vault, big.NewInt(1), controller, controller))
		}, ErrInvalidOperator},
		{"callDeposit", exceededMaxDeposit, func(e *ERC7540) (*big.Int, error) {
			return e.CallDeposit(t.Context(), nil, erc4626.NewDepositRequest(vault, big.NewInt(2), controller))
		}, erc4626.ErrExceededMaxDeposit},
		{"callMint", asyncDeposit, func(e *ERC7540) (*big.Int, error) {
			return e.CallMint(t.Context(), nil, erc4626.NewMintRequest(vault, big.NewInt(1), controller))
		}, ErrAsyncDeposit},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).Return(tc.revert).Once()
			out, err := tc.call(New(c))
			require.ErrorIs(t, err, tc.want)
			require.NotErrorIs(t, err, erc4626.ErrUnknown)
			require.Nil(t, out)
		})
	}

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: -32603, Message: "request timed out"}).Once()
	out, err := NewERC7540Reader(c).PreviewDeposit(t.Context(), nil, erc4626.NewPreviewDepositRequest(vault, big.NewInt(1)))
	require.Error(t, err)
	require.NotErrorIs(t, err, ErrAsyncDeposit)
	require.NotErrorIs(t, err, erc4626.ErrUnknown)
	rpcErr, isRPC := errors.AsType[*rpc.ResponseError](err)
	require.True(t, isRPC)
	require.Equal(t, -32603, rpcErr.Code)
	require.Nil(t, out)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(1)).
		WithNonce(7).
		WithGasLimit(200_000).
		WithGasFeeCap(big.NewInt(30_000_000_000)).
		WithGasTipCap(big.NewInt(1_000_000_000))
	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		if e.Method == rpc.MethodETHGetTransactionByHash {
			return nil
		}
		return invalidOperator
	}).Twice()
	signed, err := NewERC7540Writer(c).Withdraw(t.Context(), bind.NewTransactOptions(key, tmpl), erc4626.NewWithdrawRequest(vault, big.NewInt(1), controller, controller))
	require.ErrorIs(t, err, ErrInvalidOperator)
	require.NotErrorIs(t, err, erc4626.ErrUnknown)
	require.NotNil(t, signed)

	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		if e.Method == rpc.MethodETHGetTransactionByHash {
			return nil
		}
		return invalidOperator
	}).Twice()
	signed, err = NewERC7540Writer(c).Redeem(t.Context(), bind.NewTransactOptions(key, tmpl), erc4626.NewRedeemRequest(vault, big.NewInt(1), controller, controller))
	require.ErrorIs(t, err, ErrInvalidOperator)
	require.NotNil(t, signed)
}

func TestReadsAndWritesRejectInvalidRequest(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	controller := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	e := New(mocks.NewClient(t))

	pending, err := e.PendingDepositRequest(t.Context(), nil, NewPendingDepositRequestRequest(nil, big.NewInt(0), controller))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.Nil(t, pending)

	ok, err := e.IsOperator(t.Context(), nil, NewIsOperatorRequest(nil, controller, controller))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.False(t, ok)

	id, err := e.CallRequestRedeem(t.Context(), nil, NewRequestRedeemRequest(nil, big.NewInt(1), controller, controller))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.Nil(t, id)

	signed, err := e.RequestDeposit(t.Context(), bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewRequestDepositRequest(nil, big.NewInt(1), controller, controller))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.Nil(t, signed)
}

func TestRequestLifecycleWithSeparateReceiver(t *testing.T) {
	vault := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	controller := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	receiver := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")
	owner := types.MustNewAddressFromHex("0x4444444444444444444444444444444444444444")
	zero := big.NewInt(0)
	seven := big.NewInt(7)

	requestDeposit, err := EncodeRequestDeposit(big.NewInt(100), controller, owner)
	require.NoError(t, err)
	requestRedeem, err := EncodeRequestRedeem(big.NewInt(30), controller, owner)
	require.NoError(t, err)
	pendingDeposit, err := EncodePendingDepositRequest(zero, controller)
	require.NoError(t, err)
	claimableDeposit, err := EncodeClaimableDepositRequest(zero, controller)
	require.NoError(t, err)
	receiverClaimable, err := EncodeClaimableDepositRequest(zero, receiver)
	require.NoError(t, err)
	pendingRedeem, err := EncodePendingRedeemRequest(seven, controller)
	require.NoError(t, err)
	claimableRedeem, err := EncodeClaimableRedeemRequest(seven, controller)
	require.NoError(t, err)
	pendingRedeemZero, err := EncodePendingRedeemRequest(zero, controller)
	require.NoError(t, err)
	claim, err := EncodeDepositWithController(big.NewInt(40), receiver, controller)
	require.NoError(t, err)
	swapped, err := EncodeDepositWithController(big.NewInt(40), controller, receiver)
	require.NoError(t, err)
	require.NotEqual(t, claim, swapped)

	state := map[string]int64{
		encoding.Hex.EncodePrefixed(requestDeposit):    0,
		encoding.Hex.EncodePrefixed(requestRedeem):     7,
		encoding.Hex.EncodePrefixed(pendingDeposit):    100,
		encoding.Hex.EncodePrefixed(claimableDeposit):  0,
		encoding.Hex.EncodePrefixed(receiverClaimable): 0,
		encoding.Hex.EncodePrefixed(pendingRedeem):     30,
		encoding.Hex.EncodePrefixed(claimableRedeem):   0,
		encoding.Hex.EncodePrefixed(pendingRedeemZero): 0,
		encoding.Hex.EncodePrefixed(claim):             38,
	}
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call := e.Params.([]any)[0].(*rpc.CallArgs)
		require.Equal(t, vault.String(), call.To)
		v, ok := state[call.Data]
		require.True(t, ok, call.Data)
		word, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(v))
		require.NoError(t, err)
		*e.Result.(*string) = encoding.Hex.EncodePrefixed(word)
		return nil
	})
	r := NewERC7540Reader(c)

	id, err := r.CallRequestDeposit(t.Context(), nil, NewRequestDepositRequest(vault, big.NewInt(100), controller, owner))
	require.NoError(t, err)
	require.Zero(t, id.Sign())
	redeemID, err := r.CallRequestRedeem(t.Context(), nil, NewRequestRedeemRequest(vault, big.NewInt(30), controller, owner))
	require.NoError(t, err)
	require.Equal(t, "7", redeemID.String())

	v, err := r.PendingDepositRequest(t.Context(), nil, NewPendingDepositRequestRequest(vault, id, controller))
	require.NoError(t, err)
	require.Equal(t, "100", v.String())
	v, err = r.ClaimableDepositRequest(t.Context(), nil, NewClaimableDepositRequestRequest(vault, id, controller))
	require.NoError(t, err)
	require.Zero(t, v.Sign())
	v, err = r.PendingRedeemRequest(t.Context(), nil, NewPendingRedeemRequestRequest(vault, redeemID, controller))
	require.NoError(t, err)
	require.Equal(t, "30", v.String())
	v, err = r.PendingRedeemRequest(t.Context(), nil, NewPendingRedeemRequestRequest(vault, zero, controller))
	require.NoError(t, err)
	require.Zero(t, v.Sign())
	v, err = r.ClaimableRedeemRequest(t.Context(), nil, NewClaimableRedeemRequestRequest(vault, redeemID, controller))
	require.NoError(t, err)
	require.Zero(t, v.Sign())

	state[encoding.Hex.EncodePrefixed(pendingDeposit)] = 0
	state[encoding.Hex.EncodePrefixed(claimableDeposit)] = 100
	state[encoding.Hex.EncodePrefixed(pendingRedeem)] = 0
	state[encoding.Hex.EncodePrefixed(claimableRedeem)] = 30

	v, err = r.PendingDepositRequest(t.Context(), nil, NewPendingDepositRequestRequest(vault, id, controller))
	require.NoError(t, err)
	require.Zero(t, v.Sign())
	v, err = r.ClaimableDepositRequest(t.Context(), nil, NewClaimableDepositRequestRequest(vault, id, controller))
	require.NoError(t, err)
	require.Equal(t, "100", v.String())
	v, err = r.ClaimableRedeemRequest(t.Context(), nil, NewClaimableRedeemRequestRequest(vault, redeemID, controller))
	require.NoError(t, err)
	require.Equal(t, "30", v.String())

	shares, err := r.CallDepositWithController(t.Context(), nil, NewDepositWithControllerRequest(vault, big.NewInt(40), receiver, controller))
	require.NoError(t, err)
	require.Equal(t, "38", shares.String())
	state[encoding.Hex.EncodePrefixed(claimableDeposit)] = 60

	v, err = r.ClaimableDepositRequest(t.Context(), nil, NewClaimableDepositRequestRequest(vault, id, controller))
	require.NoError(t, err)
	require.Equal(t, "60", v.String())
	v, err = r.ClaimableDepositRequest(t.Context(), nil, NewClaimableDepositRequestRequest(vault, id, receiver))
	require.NoError(t, err)
	require.Zero(t, v.Sign())
}

func TestReadsRejectMalformedResult(t *testing.T) {
	vault := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	controller := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")

	for _, result := range []string{"0x", "0x01", "0xzz"} {
		t.Run(result, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				*e.Result.(*string) = result
				return nil
			}).Twice()
			e := NewERC7540Reader(c)

			claimable, err := e.ClaimableRedeemRequest(t.Context(), nil, NewClaimableRedeemRequestRequest(vault, big.NewInt(0), controller))
			require.ErrorContains(t, err, "erc7540: claimableRedeemRequest: ")
			require.Nil(t, claimable)

			ok, err := e.IsOperator(t.Context(), nil, NewIsOperatorRequest(vault, controller, controller))
			require.ErrorContains(t, err, "erc7540: isOperator: ")
			require.False(t, ok)
		})
	}
}

func TestEmbeddedERC7575IsPromoted(t *testing.T) {
	vault := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call := e.Params.([]any)[0].(*rpc.CallArgs)
		require.Equal(t, vault.String(), call.To)
		if call.Data == encoding.Hex.EncodePrefixed(erc7575.EncodeShare()) {
			*e.Result.(*string) = "0x0000000000000000000000001111111111111111111111111111111111111111"
			return nil
		}
		*e.Result.(*string) = "0x0000000000000000000000000000000000000000000000000000000000000001"
		return nil
	}).Twice()
	e := New(c)

	share, err := e.Share(t.Context(), nil, erc7575.NewShareRequest(vault))
	require.NoError(t, err)
	require.True(t, share.Equal(vault))

	ok, err := e.SupportsInterface(t.Context(), nil, erc165.NewSupportsInterfaceRequest(vault, DepositInterfaceID))
	require.NoError(t, err)
	require.True(t, ok)
}

func TestWritesRejectValueBeforeSigning(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	sender := core.PubkeyToAddress(key.PublicKey())
	vault := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	operator := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")
	amount := big.NewInt(12345)
	e := New(mocks.NewClient(t))
	opts := bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithChainID(big.NewInt(1)).WithNonce(0).WithGasLimit(100_000).WithGasTipCap(big.NewInt(1)).WithGasFeeCap(big.NewInt(2))).WithValue(big.NewInt(1))

	for _, tc := range []struct {
		name string
		send func() (core.Transaction, error)
	}{
		{"requestDeposit", func() (core.Transaction, error) {
			return e.RequestDeposit(t.Context(), opts, NewRequestDepositRequest(vault, amount, sender, sender))
		}},
		{"requestRedeem", func() (core.Transaction, error) {
			return e.RequestRedeem(t.Context(), opts, NewRequestRedeemRequest(vault, amount, sender, sender))
		}},
		{"setOperator", func() (core.Transaction, error) {
			return e.SetOperator(t.Context(), opts, NewSetOperatorRequest(vault, operator, true))
		}},
		{"depositWithController", func() (core.Transaction, error) {
			return e.DepositWithController(t.Context(), opts, NewDepositWithControllerRequest(vault, amount, operator, sender))
		}},
		{"mintWithController", func() (core.Transaction, error) {
			return e.MintWithController(t.Context(), opts, NewMintWithControllerRequest(vault, amount, operator, sender))
		}},
		{"deposit", func() (core.Transaction, error) {
			return e.Deposit(t.Context(), opts, erc4626.NewDepositRequest(vault, amount, operator))
		}},
		{"mint", func() (core.Transaction, error) {
			return e.Mint(t.Context(), opts, erc4626.NewMintRequest(vault, amount, operator))
		}},
		{"withdraw", func() (core.Transaction, error) {
			return e.Withdraw(t.Context(), opts, erc4626.NewWithdrawRequest(vault, amount, operator, sender))
		}},
		{"redeem", func() (core.Transaction, error) {
			return e.Redeem(t.Context(), opts, erc4626.NewRedeemRequest(vault, amount, operator, sender))
		}},
	} {
		signed, err := tc.send()
		require.ErrorIs(t, err, bind.ErrInvalidRequest, tc.name)
		require.EqualError(t, err, "erc7540: "+tc.name+": invalid request: value 1 sent to a nonpayable function", tc.name)
		require.Nil(t, signed, tc.name)
	}
}
