package v3

import (
	"bytes"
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
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestGatewayFunctionSelectors(t *testing.T) {
	for _, tc := range []struct {
		name string
		fn   *abi.Function
		want string
	}{
		{"gatewayWETHFn", gatewayWETHFn, "0xad5c4648"},
		{"gatewayGetWETHAddressFn", gatewayGetWETHAddressFn, "0xaffa8817"},
		{"gatewayDepositETHFn", gatewayDepositETHFn, "0x474cf53d"},
		{"gatewayWithdrawETHFn", gatewayWithdrawETHFn, "0x80500d20"},
		{"gatewayRepayETHFn", gatewayRepayETHFn, "0xbcc3c255"},
		{"gatewayBorrowETHFn", gatewayBorrowETHFn, "0xe74f7b85"},
		{"gatewayWithdrawETHWithPermitFn", gatewayWithdrawETHWithPermitFn, "0xd4c40b6c"},
	} {
		sel := tc.fn.Selector()
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(sel[:]), tc.name)
	}
}

func TestGatewayCalldata(t *testing.T) {
	pool := types.MustNewAddressFromHex("0x8bAB6d1b75f19e9eD9fCe8b9BD338844fF79aE27")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	to := types.MustNewAddressFromHex("0x0A985E1558491B44D2de10c4D212A501FfD6840E")
	sig, err := types.NewSignatureFromBytes(append(append(bytes.Repeat([]byte{0x11}, 32), bytes.Repeat([]byte{0x22}, 32)...), 27))
	require.NoError(t, err)
	amount := big.NewInt(1_000_000_000_000_000)

	require.Equal(t, "0xad5c4648", encoding.Hex.EncodePrefixed(EncodeGatewayWETH()))
	require.Equal(t, "0xaffa8817", encoding.Hex.EncodePrefixed(EncodeGetWETHAddress()))

	deposit, err := EncodeDepositETH(pool, user, 7)
	require.NoError(t, err)
	require.Equal(t, "0x474cf53d0000000000000000000000008bab6d1b75f19e9ed9fce8b9bd338844ff79ae27000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d520000000000000000000000000000000000000000000000000000000000000007", encoding.Hex.EncodePrefixed(deposit))
	withdraw, err := EncodeWithdrawETH(pool, amount, to)
	require.NoError(t, err)
	require.Equal(t, "0x80500d200000000000000000000000008bab6d1b75f19e9ed9fce8b9bd338844ff79ae2700000000000000000000000000000000000000000000000000038d7ea4c680000000000000000000000000000a985e1558491b44d2de10c4d212a501ffd6840e", encoding.Hex.EncodePrefixed(withdraw))
	repay, err := EncodeRepayETH(pool, amount, user)
	require.NoError(t, err)
	require.Equal(t, "0xbcc3c2550000000000000000000000008bab6d1b75f19e9ed9fce8b9bd338844ff79ae2700000000000000000000000000000000000000000000000000038d7ea4c68000000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52", encoding.Hex.EncodePrefixed(repay))
	borrow, err := EncodeBorrowETH(pool, amount, 7)
	require.NoError(t, err)
	require.Equal(t, "0xe74f7b850000000000000000000000008bab6d1b75f19e9ed9fce8b9bd338844ff79ae2700000000000000000000000000000000000000000000000000038d7ea4c680000000000000000000000000000000000000000000000000000000000000000007", encoding.Hex.EncodePrefixed(borrow))
	permit, err := EncodeWithdrawETHWithPermit(pool, amount, to, big.NewInt(1_800_000_000), sig)
	require.NoError(t, err)
	require.Equal(t, "0xd4c40b6c0000000000000000000000008bab6d1b75f19e9ed9fce8b9bd338844ff79ae2700000000000000000000000000000000000000000000000000038d7ea4c680000000000000000000000000000a985e1558491b44d2de10c4d212a501ffd6840e000000000000000000000000000000000000000000000000000000006b49d200000000000000000000000000000000000000000000000000000000000000001b11111111111111111111111111111111111111111111111111111111111111112222222222222222222222222222222222222222222222222222222222222222", encoding.Hex.EncodePrefixed(permit))

	for _, tc := range []struct {
		name   string
		encode func() ([]byte, error)
	}{
		{"encodeDepositETH", func() ([]byte, error) { return EncodeDepositETH(nil, user, 0) }},
		{"encodeWithdrawETH", func() ([]byte, error) { return EncodeWithdrawETH(pool, nil, to) }},
		{"encodeRepayETH", func() ([]byte, error) { return EncodeRepayETH(pool, amount, nil) }},
		{"encodeBorrowETH", func() ([]byte, error) { return EncodeBorrowETH(nil, amount, 0) }},
		{"encodeWithdrawETHWithPermit", func() ([]byte, error) { return EncodeWithdrawETHWithPermit(pool, amount, to, big.NewInt(1), nil) }},
		{"encodeWithdrawETHWithPermit", func() ([]byte, error) { return EncodeWithdrawETHWithPermit(pool, amount, nil, big.NewInt(1), sig) }},
	} {
		data, err := tc.encode()
		require.Nil(t, data, tc.name)
		require.ErrorContains(t, err, "aavev3: "+tc.name+": ", tc.name)
	}
}

func TestDecodeGatewayResults(t *testing.T) {
	weth := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
	word, err := abi.Pack(abi.NewTypes(abi.Address), weth)
	require.NoError(t, err)

	for name, decode := range map[string]func([]byte) (*types.Address, error){
		"decodeGatewayWETH":    DecodeGatewayWETH,
		"decodeGetWETHAddress": DecodeGetWETHAddress,
	} {
		got, err := decode(word)
		require.NoError(t, err, name)
		require.True(t, got.Equal(weth), name)
		got, err = decode(word[:31])
		require.Nil(t, got, name)
		require.ErrorContains(t, err, "aavev3: "+name+": ", name)
		got, err = decode(append([]byte{0x01}, word[1:]...))
		require.Nil(t, got, name)
		require.ErrorContains(t, err, "aavev3: "+name+": ", name)
	}
}

func TestGatewayWritesSignAndSend(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa70))
	require.NoError(t, err)
	sender := core.PubkeyToAddress(key.PublicKey())
	gateway := types.MustNewAddressFromHex("0x0568130e794429D2eEBC4dafE18f25Ff1a1ed8b6")
	pool := types.MustNewAddressFromHex("0x8bAB6d1b75f19e9eD9fCe8b9BD338844fF79aE27")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	sig, err := types.NewSignatureFromBytes(append(append(bytes.Repeat([]byte{0x11}, 32), bytes.Repeat([]byte{0x22}, 32)...), 27))
	require.NoError(t, err)
	amount := big.NewInt(1_000_000_000_000_000)
	deadline := big.NewInt(1_800_000_000)

	depositData, err := EncodeDepositETH(pool, user, 7)
	require.NoError(t, err)
	withdrawData, err := EncodeWithdrawETH(pool, MaxAmount(), user)
	require.NoError(t, err)
	repayData, err := EncodeRepayETH(pool, MaxAmount(), user)
	require.NoError(t, err)
	borrowData, err := EncodeBorrowETH(pool, amount, 0)
	require.NoError(t, err)
	permitData, err := EncodeWithdrawETHWithPermit(pool, amount, user, deadline, sig)
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		calldata []byte
		value    string
		send     func(g *WrappedTokenGateway, opts *bind.TransactOptions) (core.Transaction, error)
	}{
		{"depositETH", depositData, "1000000000000000", func(g *WrappedTokenGateway, opts *bind.TransactOptions) (core.Transaction, error) {
			return g.DepositETH(t.Context(), opts, NewDepositETHRequest(gateway, pool, user, amount, 7))
		}},
		{"withdrawETH", withdrawData, "0", func(g *WrappedTokenGateway, opts *bind.TransactOptions) (core.Transaction, error) {
			return g.WithdrawETH(t.Context(), opts, NewWithdrawETHRequest(gateway, pool, MaxAmount(), user))
		}},
		{"repayETH", repayData, "2000000000000000", func(g *WrappedTokenGateway, opts *bind.TransactOptions) (core.Transaction, error) {
			paying := *opts
			return g.RepayETH(t.Context(), paying.WithValue(big.NewInt(2_000_000_000_000_000)), NewRepayETHRequest(gateway, pool, MaxAmount(), user))
		}},
		{"borrowETH", borrowData, "0", func(g *WrappedTokenGateway, opts *bind.TransactOptions) (core.Transaction, error) {
			return g.BorrowETH(t.Context(), opts, NewBorrowETHRequest(gateway, pool, amount, 0))
		}},
		{"withdrawETHWithPermit", permitData, "0", func(g *WrappedTokenGateway, opts *bind.TransactOptions) (core.Transaction, error) {
			return g.WithdrawETHWithPermit(t.Context(), opts, NewWithdrawETHWithPermitRequest(gateway, pool, amount, user, deadline, sig))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
				WithChainID(big.NewInt(84532)).
				WithNonce(3).
				WithGasLimit(300_000).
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

			opts := bind.NewTransactOptions(key, tmpl)
			signed, err := tc.send(NewWrappedTokenGateway(c), opts)
			require.NoError(t, err)
			require.Nil(t, opts.Value)
			hash, err := signed.Hash()
			require.NoError(t, err)
			require.True(t, hash.Equal(core.Keccak256(raw)))

			decoded, err := core.DecodeTransaction(raw)
			require.NoError(t, err)
			dyn, ok := decoded.(*core.DynamicFeeTx)
			require.True(t, ok)
			require.True(t, dyn.To.Equal(gateway))
			require.Equal(t, tc.value, dyn.Value.String())
			require.Equal(t, tc.calldata, dyn.Data)
			got, err := decoded.Sender()
			require.NoError(t, err)
			require.True(t, got.Equal(sender))
		})
	}
}

func TestGatewayWritesRejectInvalidRequestWithoutRPC(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa70))
	require.NoError(t, err)
	gateway := types.MustNewAddressFromHex("0x0568130e794429D2eEBC4dafE18f25Ff1a1ed8b6")
	pool := types.MustNewAddressFromHex("0x8bAB6d1b75f19e9eD9fCe8b9BD338844fF79aE27")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	sig, err := types.NewSignatureFromBytes(append(append(bytes.Repeat([]byte{0x11}, 32), bytes.Repeat([]byte{0x22}, 32)...), 27))
	require.NoError(t, err)
	one := big.NewInt(1)
	deadline := big.NewInt(1_800_000_000)
	g := NewWrappedTokenGatewayWriter(mocks.NewClient(t))
	ctx := t.Context()
	opts := bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil))
	paying := bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)).WithValue(big.NewInt(1))
	zeroValue := bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)).WithValue(big.NewInt(0))
	negative := bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)).WithValue(big.NewInt(-1))
	wide := bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)).WithValue(new(big.Int).Lsh(big.NewInt(1), 256))

	for _, tc := range []struct {
		name   string
		call   func() (core.Transaction, error)
		target error
		want   string
	}{
		{"depositETH", func() (core.Transaction, error) { return g.DepositETH(ctx, opts, &DepositETHRequest{}) }, bind.ErrInvalidRequest, "contract is nil"},
		{"depositETH", func() (core.Transaction, error) {
			return g.DepositETH(ctx, nil, NewDepositETHRequest(gateway, pool, user, one, 0))
		}, bind.ErrInvalidOptions, "options are nil"},
		{"depositETH", func() (core.Transaction, error) {
			return g.DepositETH(ctx, paying, NewDepositETHRequest(gateway, pool, user, one, 0))
		}, bind.ErrInvalidOptions, "value must be nil, the request amount is sent"},
		{"depositETH", func() (core.Transaction, error) {
			return g.DepositETH(ctx, zeroValue, NewDepositETHRequest(gateway, pool, user, one, 0))
		}, bind.ErrInvalidOptions, "value must be nil, the request amount is sent"},
		{"withdrawETH", func() (core.Transaction, error) { return g.WithdrawETH(ctx, opts, &WithdrawETHRequest{}) }, bind.ErrInvalidRequest, "contract is nil"},
		{"withdrawETH", func() (core.Transaction, error) {
			return g.WithdrawETH(ctx, paying, NewWithdrawETHRequest(gateway, pool, one, user))
		}, bind.ErrInvalidRequest, "value 1 sent to a nonpayable function"},
		{"repayETH", func() (core.Transaction, error) { return g.RepayETH(ctx, paying, &RepayETHRequest{}) }, bind.ErrInvalidRequest, "contract is nil"},
		{"repayETH", func() (core.Transaction, error) {
			return g.RepayETH(ctx, nil, NewRepayETHRequest(gateway, pool, one, user))
		}, bind.ErrInvalidOptions, "value must be positive, it pays the debt"},
		{"repayETH", func() (core.Transaction, error) {
			return g.RepayETH(ctx, opts, NewRepayETHRequest(gateway, pool, one, user))
		}, bind.ErrInvalidOptions, "value must be positive, it pays the debt"},
		{"repayETH", func() (core.Transaction, error) {
			return g.RepayETH(ctx, zeroValue, NewRepayETHRequest(gateway, pool, one, user))
		}, bind.ErrInvalidOptions, "value must be positive, it pays the debt"},
		{"repayETH", func() (core.Transaction, error) {
			return g.RepayETH(ctx, negative, NewRepayETHRequest(gateway, pool, one, user))
		}, bind.ErrInvalidOptions, "value must be positive, it pays the debt"},
		{"repayETH", func() (core.Transaction, error) {
			return g.RepayETH(ctx, wide, NewRepayETHRequest(gateway, pool, one, user))
		}, bind.ErrInvalidOptions, "value exceeds uint256"},
		{"borrowETH", func() (core.Transaction, error) { return g.BorrowETH(ctx, opts, &BorrowETHRequest{}) }, bind.ErrInvalidRequest, "contract is nil"},
		{"borrowETH", func() (core.Transaction, error) {
			return g.BorrowETH(ctx, paying, NewBorrowETHRequest(gateway, pool, one, 0))
		}, bind.ErrInvalidRequest, "value 1 sent to a nonpayable function"},
		{"withdrawETHWithPermit", func() (core.Transaction, error) {
			return g.WithdrawETHWithPermit(ctx, opts, &WithdrawETHWithPermitRequest{})
		}, bind.ErrInvalidRequest, "contract is nil"},
		{"withdrawETHWithPermit", func() (core.Transaction, error) {
			return g.WithdrawETHWithPermit(ctx, paying, NewWithdrawETHWithPermitRequest(gateway, pool, one, user, deadline, sig))
		}, bind.ErrInvalidRequest, "value 1 sent to a nonpayable function"},
	} {
		signed, err := tc.call()
		require.Nil(t, signed, tc.name)
		require.ErrorIs(t, err, tc.target, tc.name)
		require.ErrorContains(t, err, "aavev3: "+tc.name+": ", tc.name)
		require.ErrorContains(t, err, tc.want, tc.name)
	}
}

func TestGatewayWritesMapReverts(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa70))
	require.NoError(t, err)
	gateway := types.MustNewAddressFromHex("0x0568130e794429D2eEBC4dafE18f25Ff1a1ed8b6")
	pool := types.MustNewAddressFromHex("0x8bAB6d1b75f19e9eD9fCe8b9BD338844fF79aE27")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	errorString := abi.NewError("Error", abi.NewTypes(abi.String)).Selector()
	repayLowArgs, err := abi.Pack(abi.NewTypes(abi.String), "msg.value is less than repayment amount")
	require.NoError(t, err)
	repayLow := append(errorString[:], repayLowArgs...)
	transferFailedArgs, err := abi.Pack(abi.NewTypes(abi.String), "ETH_TRANSFER_FAILED")
	require.NoError(t, err)
	transferFailed := append(errorString[:], transferFailedArgs...)
	unknownArgs, err := abi.Pack(abi.NewTypes(abi.String), "Fallback not allowed")
	require.NoError(t, err)
	unknown := append(errorString[:], unknownArgs...)
	allowanceArgs, err := abi.Pack(abi.NewTypes(abi.Address, abi.Uint256, abi.Uint256), gateway, big.NewInt(0), big.NewInt(5))
	require.NoError(t, err)
	allowanceSel := errInsufficientBorrowAllowance.Selector()
	allowance := append(allowanceSel[:], allowanceArgs...)
	erc20AllowanceSel := abi.NewError("ERC20InsufficientAllowance", abi.NewTypes(abi.Address, abi.Uint256, abi.Uint256)).Selector()
	erc20Allowance := append(erc20AllowanceSel[:], allowanceArgs...)

	for _, tc := range []struct {
		name   string
		data   []byte
		target error
		send   func(g *WrappedTokenGateway, opts *bind.TransactOptions) (core.Transaction, error)
	}{
		{"repayETH", repayLow, ErrRepayValueTooLow, func(g *WrappedTokenGateway, opts *bind.TransactOptions) (core.Transaction, error) {
			return g.RepayETH(t.Context(), opts.WithValue(big.NewInt(1)), NewRepayETHRequest(gateway, pool, MaxAmount(), user))
		}},
		{"withdrawETH", transferFailed, ErrETHTransferFailed, func(g *WrappedTokenGateway, opts *bind.TransactOptions) (core.Transaction, error) {
			return g.WithdrawETH(t.Context(), opts, NewWithdrawETHRequest(gateway, pool, big.NewInt(5), user))
		}},
		{"borrowETH", allowance, ErrInsufficientBorrowAllowance, func(g *WrappedTokenGateway, opts *bind.TransactOptions) (core.Transaction, error) {
			return g.BorrowETH(t.Context(), opts, NewBorrowETHRequest(gateway, pool, big.NewInt(5), 0))
		}},
		{"withdrawETH", erc20Allowance, nil, func(g *WrappedTokenGateway, opts *bind.TransactOptions) (core.Transaction, error) {
			return g.WithdrawETH(t.Context(), opts, NewWithdrawETHRequest(gateway, pool, big.NewInt(5), user))
		}},
		{"depositETH", unknown, ErrUnknown, func(g *WrappedTokenGateway, opts *bind.TransactOptions) (core.Transaction, error) {
			return g.DepositETH(t.Context(), opts, NewDepositETHRequest(gateway, pool, user, big.NewInt(5), 0))
		}},
	} {
		t.Run(fmt.Sprintf("%s %x", tc.name, tc.data[:4]), func(t *testing.T) {
			revert := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"` + encoding.Hex.EncodePrefixed(tc.data) + `"`)}
			c := mocks.NewClient(t)
			c.EXPECT().Batch(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: batch: %w", revert)).Once()
			tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithChainID(big.NewInt(84532)).WithNonce(3)

			signed, err := tc.send(NewWrappedTokenGateway(c), bind.NewTransactOptions(key, tmpl))
			require.Nil(t, signed)
			require.ErrorContains(t, err, "aavev3: "+tc.name+": ")
			var rpcErr *rpc.ResponseError
			require.ErrorAs(t, err, &rpcErr)
			if tc.target != nil {
				require.ErrorIs(t, err, tc.target)
				return
			}
			require.ErrorContains(t, err, "insufficient allowance")
			require.False(t, errors.Is(err, ErrUnknown))
		})
	}
}
