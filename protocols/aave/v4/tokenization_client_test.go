package v4

import (
	"context"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"math/big"
	"strings"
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

func TestTokenizationSpokeReadsSendCallAndDecode(t *testing.T) {
	spoke := types.MustNewAddressFromHex("0x01D7f7B7CE2123192fECC20bd1caF3e4d9e4C10D")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	opts := bind.NewCallOptions().WithFrom(user).WithBlock("0x1b4")
	amount := big.NewInt(2_000)
	nonce, err := PackKeyNonce(big.NewInt(5), 3)
	require.NoError(t, err)
	deadline := big.NewInt(1_800_000_000)
	sig := []byte{0xab, 0xcd}
	permit, err := types.NewSignatureFromHex("0x" + strings.Repeat("11", 32) + strings.Repeat("22", 32) + "01")
	require.NoError(t, err)

	addrWord, err := abi.Pack(abi.NewTypes(abi.Address), user)
	require.NoError(t, err)
	hashText := "0xa132a106cd86de51afcfcc5a28926431717abf1ad6c3f1a7d24d52d6b29e3e1d"
	hashWord, err := encoding.Hex.Decode(hashText)
	require.NoError(t, err)
	nonceWord, err := abi.Pack(abi.NewTypes(abi.Uint256), nonce)
	require.NoError(t, err)
	amountWord, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(1_990))
	require.NoError(t, err)
	zeroWord, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(0))
	require.NoError(t, err)
	capWord, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(1_099_511_627_775))
	require.NoError(t, err)
	nonces, err := EncodeNonces(user, big.NewInt(5))
	require.NoError(t, err)
	shareNonces, err := erc2612.EncodeNonces(user)
	require.NoError(t, err)
	deposit, err := EncodeTokenizedDepositWithSig(NewTokenizedDepositIntent(user, amount, user, nonce, deadline), sig)
	require.NoError(t, err)
	mint, err := EncodeTokenizedMintWithSig(NewTokenizedMintIntent(user, amount, user, nonce, deadline), sig)
	require.NoError(t, err)
	withdraw, err := EncodeTokenizedWithdrawWithSig(NewTokenizedWithdrawIntent(user, amount, user, nonce, deadline), sig)
	require.NoError(t, err)
	redeem, err := EncodeTokenizedRedeemWithSig(NewTokenizedRedeemIntent(user, amount, user, nonce, deadline), sig)
	require.NoError(t, err)
	depositWithPermit, err := EncodeDepositWithPermit(amount, user, deadline, permit)
	require.NoError(t, err)
	vaultDeposit, err := erc4626.EncodeDeposit(amount, user)
	require.NoError(t, err)
	vaultMint, err := erc4626.EncodeMint(amount, user)
	require.NoError(t, err)
	vaultWithdraw, err := erc4626.EncodeWithdraw(amount, user, user)
	require.NoError(t, err)
	vaultRedeem, err := erc4626.EncodeRedeem(amount, user, user)
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		calldata []byte
		result   []byte
		call     func(s *TokenizationSpoke) (any, error)
		want     string
	}{
		{"hub", EncodeTokenizationHub(), addrWord, func(s *TokenizationSpoke) (any, error) {
			return s.GetHub(t.Context(), opts, NewTokenizationSpokeRequest(spoke))
		}, user.String()},
		{"assetId", EncodeTokenizationAssetID(), amountWord, func(s *TokenizationSpoke) (any, error) {
			return s.GetAssetID(t.Context(), opts, NewTokenizationSpokeRequest(spoke))
		}, "1990"},
		{"maxAllowedSpokeCap", EncodeMaxAllowedSpokeCap(), capWord, func(s *TokenizationSpoke) (any, error) {
			return s.GetMaxAllowedSpokeCap(t.Context(), opts, NewTokenizationSpokeRequest(spoke))
		}, "1099511627775"},
		{"permitNonceNamespace", EncodePermitNonceNamespace(), zeroWord, func(s *TokenizationSpoke) (any, error) {
			return s.GetPermitNonceNamespace(t.Context(), opts, NewTokenizationSpokeRequest(spoke))
		}, "0"},
		{"permitTypehash", EncodePermitTypehash(), hashWord, func(s *TokenizationSpoke) (any, error) {
			return s.GetPermitTypehash(t.Context(), opts, NewTokenizationSpokeRequest(spoke))
		}, hashText},
		{"depositTypehash", EncodeDepositTypehash(), hashWord, func(s *TokenizationSpoke) (any, error) {
			return s.GetDepositTypehash(t.Context(), opts, NewTokenizationSpokeRequest(spoke))
		}, hashText},
		{"mintTypehash", EncodeMintTypehash(), hashWord, func(s *TokenizationSpoke) (any, error) {
			return s.GetMintTypehash(t.Context(), opts, NewTokenizationSpokeRequest(spoke))
		}, hashText},
		{"withdrawTypehash", EncodeWithdrawTypehash(), hashWord, func(s *TokenizationSpoke) (any, error) {
			return s.GetWithdrawTypehash(t.Context(), opts, NewTokenizationSpokeRequest(spoke))
		}, hashText},
		{"redeemTypehash", EncodeRedeemTypehash(), hashWord, func(s *TokenizationSpoke) (any, error) {
			return s.GetRedeemTypehash(t.Context(), opts, NewTokenizationSpokeRequest(spoke))
		}, hashText},
		{"nonces", nonces, nonceWord, func(s *TokenizationSpoke) (any, error) {
			return s.GetNonces(t.Context(), opts, NewKeyedNonceRequest(spoke, user, big.NewInt(5)))
		}, "92233720368547758083"},
		{"callDepositWithSig", deposit, amountWord, func(s *TokenizationSpoke) (any, error) {
			return s.CallDepositWithSig(t.Context(), opts, NewTokenizedDepositWithSigRequest(spoke, NewTokenizedDepositIntent(user, amount, user, nonce, deadline), sig))
		}, "1990"},
		{"callMintWithSig", mint, amountWord, func(s *TokenizationSpoke) (any, error) {
			return s.CallMintWithSig(t.Context(), opts, NewTokenizedMintWithSigRequest(spoke, NewTokenizedMintIntent(user, amount, user, nonce, deadline), sig))
		}, "1990"},
		{"callWithdrawWithSig", withdraw, amountWord, func(s *TokenizationSpoke) (any, error) {
			return s.CallWithdrawWithSig(t.Context(), opts, NewTokenizedWithdrawWithSigRequest(spoke, NewTokenizedWithdrawIntent(user, amount, user, nonce, deadline), sig))
		}, "1990"},
		{"callRedeemWithSig", redeem, amountWord, func(s *TokenizationSpoke) (any, error) {
			return s.CallRedeemWithSig(t.Context(), opts, NewTokenizedRedeemWithSigRequest(spoke, NewTokenizedRedeemIntent(user, amount, user, nonce, deadline), sig))
		}, "1990"},
		{"callDepositWithPermit", depositWithPermit, amountWord, func(s *TokenizationSpoke) (any, error) {
			return s.CallDepositWithPermit(t.Context(), opts, NewDepositWithPermitRequest(spoke, amount, user, deadline, permit))
		}, "1990"},
		{"callDeposit", vaultDeposit, amountWord, func(s *TokenizationSpoke) (any, error) {
			return s.CallDeposit(t.Context(), opts, erc4626.NewDepositRequest(spoke, amount, user))
		}, "1990"},
		{"callMint", vaultMint, amountWord, func(s *TokenizationSpoke) (any, error) {
			return s.CallMint(t.Context(), opts, erc4626.NewMintRequest(spoke, amount, user))
		}, "1990"},
		{"callWithdraw", vaultWithdraw, amountWord, func(s *TokenizationSpoke) (any, error) {
			return s.CallWithdraw(t.Context(), opts, erc4626.NewWithdrawRequest(spoke, amount, user, user))
		}, "1990"},
		{"callRedeem", vaultRedeem, amountWord, func(s *TokenizationSpoke) (any, error) {
			return s.CallRedeem(t.Context(), opts, erc4626.NewRedeemRequest(spoke, amount, user, user))
		}, "1990"},
		{"erc4626 asset", erc4626.EncodeAsset(), addrWord, func(s *TokenizationSpoke) (any, error) {
			return s.Asset(t.Context(), opts, erc4626.NewAssetRequest(spoke))
		}, user.String()},
		{"erc2612 nonces", shareNonces, zeroWord, func(s *TokenizationSpoke) (any, error) {
			return s.Nonces(t.Context(), opts, erc2612.NewNoncesRequest(spoke, user))
		}, "0"},
		{"erc2612 domainSeparator", erc2612.EncodeDomainSeparator(), hashWord, func(s *TokenizationSpoke) (any, error) {
			return s.DomainSeparator(t.Context(), opts, erc2612.NewDomainSeparatorRequest(spoke))
		}, hashText},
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
				require.Equal(t, spoke.String(), call.To)
				require.Equal(t, user.String(), call.From)
				require.Equal(t, encoding.Hex.EncodePrefixed(tc.calldata), call.Data)
				require.Empty(t, call.Value)
				require.Equal(t, "0x1b4", params[1])
				*e.Result.(*string) = encoding.Hex.EncodePrefixed(tc.result)
				return nil
			}).Once()

			got, err := tc.call(NewTokenizationSpoke(c))
			require.NoError(t, err)
			require.Equal(t, tc.want, fmt.Sprint(got))
		})
	}
}

func TestTokenizationSpokeReadsRejectMalformedResult(t *testing.T) {
	spoke := types.MustNewAddressFromHex("0x01D7f7B7CE2123192fECC20bd1caF3e4d9e4C10D")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	one := big.NewInt(1)
	sig := []byte{1}
	permit, err := types.NewSignatureFromHex("0x" + strings.Repeat("11", 32) + strings.Repeat("22", 32) + "01")
	require.NoError(t, err)

	for _, result := range []string{"0x", "0xzz", "0x01", "not hex"} {
		t.Run(result, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				*e.Result.(*string) = result
				return nil
			}).Times(15)
			r := NewTokenizationSpokeReader(c)
			ctx := t.Context()
			from := bind.NewCallOptions().WithFrom(user)

			for name, call := range map[string]func() (any, error){
				"hub":                  func() (any, error) { return r.GetHub(ctx, nil, NewTokenizationSpokeRequest(spoke)) },
				"assetId":              func() (any, error) { return r.GetAssetID(ctx, nil, NewTokenizationSpokeRequest(spoke)) },
				"maxAllowedSpokeCap":   func() (any, error) { return r.GetMaxAllowedSpokeCap(ctx, nil, NewTokenizationSpokeRequest(spoke)) },
				"permitNonceNamespace": func() (any, error) { return r.GetPermitNonceNamespace(ctx, nil, NewTokenizationSpokeRequest(spoke)) },
				"redeemTypehash":       func() (any, error) { return r.GetRedeemTypehash(ctx, nil, NewTokenizationSpokeRequest(spoke)) },
				"nonces":               func() (any, error) { return r.GetNonces(ctx, nil, NewKeyedNonceRequest(spoke, user, one)) },
				"callDepositWithSig": func() (any, error) {
					return r.CallDepositWithSig(ctx, nil, NewTokenizedDepositWithSigRequest(spoke, NewTokenizedDepositIntent(user, one, user, one, one), sig))
				},
				"callMintWithSig": func() (any, error) {
					return r.CallMintWithSig(ctx, nil, NewTokenizedMintWithSigRequest(spoke, NewTokenizedMintIntent(user, one, user, one, one), sig))
				},
				"callWithdrawWithSig": func() (any, error) {
					return r.CallWithdrawWithSig(ctx, nil, NewTokenizedWithdrawWithSigRequest(spoke, NewTokenizedWithdrawIntent(user, one, user, one, one), sig))
				},
				"callRedeemWithSig": func() (any, error) {
					return r.CallRedeemWithSig(ctx, nil, NewTokenizedRedeemWithSigRequest(spoke, NewTokenizedRedeemIntent(user, one, user, one, one), sig))
				},
				"callDepositWithPermit": func() (any, error) {
					return r.CallDepositWithPermit(ctx, from, NewDepositWithPermitRequest(spoke, one, user, one, permit))
				},
				"callDeposit": func() (any, error) { return r.CallDeposit(ctx, from, erc4626.NewDepositRequest(spoke, one, user)) },
				"callMint":    func() (any, error) { return r.CallMint(ctx, from, erc4626.NewMintRequest(spoke, one, user)) },
				"callWithdraw": func() (any, error) {
					return r.CallWithdraw(ctx, from, erc4626.NewWithdrawRequest(spoke, one, user, user))
				},
				"callRedeem": func() (any, error) { return r.CallRedeem(ctx, from, erc4626.NewRedeemRequest(spoke, one, user, user)) },
			} {
				_, err := call()
				require.ErrorContains(t, err, "aavev4: "+name+": ", name)
			}
		})
	}
}

func TestTokenizationSpokeReadsMapRevertAndTransportErrors(t *testing.T) {
	spoke := types.MustNewAddressFromHex("0x01D7f7B7CE2123192fECC20bd1caF3e4d9e4C10D")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	one := big.NewInt(1)

	args, err := abi.Pack(abi.NewTypes(abi.Address, abi.Uint256), user, big.NewInt(4))
	require.NoError(t, err)
	sel := errInvalidAccountNonce.Selector()
	nonceErr := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"` + encoding.Hex.EncodePrefixed(append(sel[:], args...)) + `"`)}
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: eth_call: %w", nonceErr)).Once()
	out, err := NewTokenizationSpokeReader(c).CallDepositWithSig(t.Context(), nil, NewTokenizedDepositWithSigRequest(spoke, NewTokenizedDepositIntent(user, one, user, one, one), []byte{1}))
	require.Nil(t, out)
	require.ErrorIs(t, err, ErrInvalidAccountNonce)
	var rpcErr *rpc.ResponseError
	require.ErrorAs(t, err, &rpcErr)
	require.ErrorContains(t, err, "aavev4: callDepositWithSig: ")

	sel = errInvalidSignature.Selector()
	sigErr := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"` + encoding.Hex.EncodePrefixed(sel[:]) + `"`)}
	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: eth_call: %w", sigErr)).Once()
	out, err = NewTokenizationSpokeReader(c).CallMintWithSig(t.Context(), nil, NewTokenizedMintWithSigRequest(spoke, NewTokenizedMintIntent(user, one, user, one, one), []byte{1}))
	require.Nil(t, out)
	require.ErrorIs(t, err, ErrInvalidSignature)
	require.ErrorContains(t, err, "aavev4: callMintWithSig: ")

	balanceArgs, err := abi.Pack(abi.NewTypes(abi.Address, abi.Uint256, abi.Uint256), user, big.NewInt(1), big.NewInt(2))
	require.NoError(t, err)
	balanceErr := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"` + encoding.Hex.EncodePrefixed(append(core.Keccak256([]byte("ERC20InsufficientBalance(address,uint256,uint256)")).Bytes()[:4], balanceArgs...)) + `"`)}
	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: eth_call: %w", balanceErr)).Once()
	out, err = NewTokenizationSpokeReader(c).CallRedeemWithSig(t.Context(), nil, NewTokenizedRedeemWithSigRequest(spoke, NewTokenizedRedeemIntent(user, one, user, one, one), []byte{1}))
	require.Nil(t, out)
	require.ErrorIs(t, err, erc20.ErrInsufficientBalance)
	require.False(t, errors.Is(err, ErrUnknown))
	require.ErrorContains(t, err, "aavev4: callRedeemWithSig: ")

	unknownErr := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xdeadbeef"`)}
	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: eth_call: %w", unknownErr)).Once()
	out, err = NewTokenizationSpokeReader(c).CallWithdrawWithSig(t.Context(), nil, NewTokenizedWithdrawWithSigRequest(spoke, NewTokenizedWithdrawIntent(user, one, user, one, one), []byte{1}))
	require.Nil(t, out)
	require.ErrorIs(t, err, ErrUnknown)

	dial := errors.New("dial tcp: connection refused")
	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(dial).Once()
	n, err := NewTokenizationSpokeReader(c).GetNonces(t.Context(), nil, NewKeyedNonceRequest(spoke, user, one))
	require.Nil(t, n)
	require.ErrorIs(t, err, dial)
	require.False(t, errors.Is(err, ErrUnknown))
}

func TestTokenizationSpokeWritesSignAndSend(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	sender := core.PubkeyToAddress(key.PublicKey())
	spoke := types.MustNewAddressFromHex("0x01D7f7B7CE2123192fECC20bd1caF3e4d9e4C10D")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	amount := big.NewInt(1_000_000)
	nonce, err := PackKeyNonce(big.NewInt(5), 3)
	require.NoError(t, err)
	deadline := big.NewInt(1_800_000_000)
	sig := []byte{0xab, 0xcd}
	permit, err := types.NewSignatureFromHex("0x" + strings.Repeat("11", 32) + strings.Repeat("22", 32) + "01")
	require.NoError(t, err)

	deposit, err := EncodeTokenizedDepositWithSig(NewTokenizedDepositIntent(user, amount, user, nonce, deadline), sig)
	require.NoError(t, err)
	mint, err := EncodeTokenizedMintWithSig(NewTokenizedMintIntent(user, amount, user, nonce, deadline), sig)
	require.NoError(t, err)
	withdraw, err := EncodeTokenizedWithdrawWithSig(NewTokenizedWithdrawIntent(user, amount, user, nonce, deadline), sig)
	require.NoError(t, err)
	redeem, err := EncodeTokenizedRedeemWithSig(NewTokenizedRedeemIntent(user, amount, user, nonce, deadline), sig)
	require.NoError(t, err)
	depositWithPermit, err := EncodeDepositWithPermit(amount, user, deadline, permit)
	require.NoError(t, err)
	useNonce, err := EncodeUseNonce(big.NewInt(5))
	require.NoError(t, err)
	renounce, err := EncodeRenounceAllowance(user)
	require.NoError(t, err)
	sharePermit, err := erc2612.EncodePermit(user, sender, amount, deadline, permit)
	require.NoError(t, err)
	vaultDeposit, err := erc4626.EncodeDeposit(amount, user)
	require.NoError(t, err)
	vaultMint, err := erc4626.EncodeMint(amount, user)
	require.NoError(t, err)
	vaultWithdraw, err := erc4626.EncodeWithdraw(amount, user, sender)
	require.NoError(t, err)
	vaultRedeem, err := erc4626.EncodeRedeem(amount, user, sender)
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		calldata []byte
		send     func(s *TokenizationSpoke, opts *bind.TransactOptions) (core.Transaction, error)
	}{
		{"depositWithSig", deposit, func(s *TokenizationSpoke, opts *bind.TransactOptions) (core.Transaction, error) {
			return s.DepositWithSig(t.Context(), opts, NewTokenizedDepositWithSigRequest(spoke, NewTokenizedDepositIntent(user, amount, user, nonce, deadline), sig))
		}},
		{"mintWithSig", mint, func(s *TokenizationSpoke, opts *bind.TransactOptions) (core.Transaction, error) {
			return s.MintWithSig(t.Context(), opts, NewTokenizedMintWithSigRequest(spoke, NewTokenizedMintIntent(user, amount, user, nonce, deadline), sig))
		}},
		{"withdrawWithSig", withdraw, func(s *TokenizationSpoke, opts *bind.TransactOptions) (core.Transaction, error) {
			return s.WithdrawWithSig(t.Context(), opts, NewTokenizedWithdrawWithSigRequest(spoke, NewTokenizedWithdrawIntent(user, amount, user, nonce, deadline), sig))
		}},
		{"redeemWithSig", redeem, func(s *TokenizationSpoke, opts *bind.TransactOptions) (core.Transaction, error) {
			return s.RedeemWithSig(t.Context(), opts, NewTokenizedRedeemWithSigRequest(spoke, NewTokenizedRedeemIntent(user, amount, user, nonce, deadline), sig))
		}},
		{"depositWithPermit", depositWithPermit, func(s *TokenizationSpoke, opts *bind.TransactOptions) (core.Transaction, error) {
			return s.DepositWithPermit(t.Context(), opts, NewDepositWithPermitRequest(spoke, amount, user, deadline, permit))
		}},
		{"useNonce", useNonce, func(s *TokenizationSpoke, opts *bind.TransactOptions) (core.Transaction, error) {
			return s.UseNonce(t.Context(), opts, NewUseNonceRequest(spoke, big.NewInt(5)))
		}},
		{"usePermitNonce", EncodeUsePermitNonce(), func(s *TokenizationSpoke, opts *bind.TransactOptions) (core.Transaction, error) {
			return s.UsePermitNonce(t.Context(), opts, NewTokenizationSpokeRequest(spoke))
		}},
		{"renounceAllowance", renounce, func(s *TokenizationSpoke, opts *bind.TransactOptions) (core.Transaction, error) {
			return s.RenounceAllowance(t.Context(), opts, NewRenounceAllowanceRequest(spoke, user))
		}},
		{"deposit", vaultDeposit, func(s *TokenizationSpoke, opts *bind.TransactOptions) (core.Transaction, error) {
			return s.Deposit(t.Context(), opts, erc4626.NewDepositRequest(spoke, amount, user))
		}},
		{"mint", vaultMint, func(s *TokenizationSpoke, opts *bind.TransactOptions) (core.Transaction, error) {
			return s.Mint(t.Context(), opts, erc4626.NewMintRequest(spoke, amount, user))
		}},
		{"withdraw", vaultWithdraw, func(s *TokenizationSpoke, opts *bind.TransactOptions) (core.Transaction, error) {
			return s.Withdraw(t.Context(), opts, erc4626.NewWithdrawRequest(spoke, amount, user, sender))
		}},
		{"redeem", vaultRedeem, func(s *TokenizationSpoke, opts *bind.TransactOptions) (core.Transaction, error) {
			return s.Redeem(t.Context(), opts, erc4626.NewRedeemRequest(spoke, amount, user, sender))
		}},
		{"erc2612 permit", sharePermit, func(s *TokenizationSpoke, opts *bind.TransactOptions) (core.Transaction, error) {
			return s.Permit(t.Context(), opts, erc2612.NewPermitRequest(spoke, user, sender, amount, deadline, permit))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
				WithChainID(big.NewInt(43114)).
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

			signed, err := tc.send(NewTokenizationSpoke(c), bind.NewTransactOptions(key, tmpl))
			require.NoError(t, err)
			hash, err := signed.Hash()
			require.NoError(t, err)
			require.True(t, hash.Equal(core.Keccak256(raw)))

			decoded, err := core.DecodeTransaction(raw)
			require.NoError(t, err)
			dyn, ok := decoded.(*core.DynamicFeeTx)
			require.True(t, ok)
			require.True(t, dyn.To.Equal(spoke))
			require.Zero(t, dyn.Value.Sign())
			require.Equal(t, tc.calldata, dyn.Data)
			got, err := decoded.Sender()
			require.NoError(t, err)
			require.True(t, got.Equal(sender))
		})
	}
}

func TestTokenizationSpokeWritesMapEstimateRevertToSentinel(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	spoke := types.MustNewAddressFromHex("0x01D7f7B7CE2123192fECC20bd1caF3e4d9e4C10D")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	one := big.NewInt(1)
	sig := []byte{1}

	for _, tc := range []struct {
		name string
		data string
		send func(s *TokenizationSpoke, opts *bind.TransactOptions) (core.Transaction, error)
		want error
	}{
		{"deposit bad signature", encoding.Hex.EncodePrefixed(core.Keccak256([]byte("InvalidSignature()")).Bytes()[:4]), func(s *TokenizationSpoke, opts *bind.TransactOptions) (core.Transaction, error) {
			return s.DepositWithSig(t.Context(), opts, NewTokenizedDepositWithSigRequest(spoke, NewTokenizedDepositIntent(user, one, user, one, one), sig))
		}, ErrInvalidSignature},
		{"withdraw over liquidity", encoding.Hex.EncodePrefixed(core.Keccak256([]byte("InsufficientLiquidity(uint256)")).Bytes()[:4]) + "0000000000000000000000000000000000000000000000000000000000000001", func(s *TokenizationSpoke, opts *bind.TransactOptions) (core.Transaction, error) {
			return s.WithdrawWithSig(t.Context(), opts, NewTokenizedWithdrawWithSigRequest(spoke, NewTokenizedWithdrawIntent(user, one, user, one, one), sig))
		}, ErrInsufficientLiquidity},
		{"mint over cap", encoding.Hex.EncodePrefixed(core.Keccak256([]byte("AddCapExceeded(uint256)")).Bytes()[:4]) + "0000000000000000000000000000000000000000000000000000000000000001", func(s *TokenizationSpoke, opts *bind.TransactOptions) (core.Transaction, error) {
			return s.MintWithSig(t.Context(), opts, NewTokenizedMintWithSigRequest(spoke, NewTokenizedMintIntent(user, one, user, one, one), sig))
		}, ErrAddCapExceeded},
		{"deposit with permit no allowance", encoding.Hex.EncodePrefixed(core.Keccak256([]byte("ERC20InsufficientAllowance(address,uint256,uint256)")).Bytes()[:4]) + "000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52" + "0000000000000000000000000000000000000000000000000000000000000000" + "0000000000000000000000000000000000000000000000000000000000000001", func(s *TokenizationSpoke, opts *bind.TransactOptions) (core.Transaction, error) {
			permit, err := types.NewSignatureFromHex("0x" + strings.Repeat("11", 32) + strings.Repeat("22", 32) + "01")
			require.NoError(t, err)
			return s.DepositWithPermit(t.Context(), opts, NewDepositWithPermitRequest(spoke, one, user, one, permit))
		}, erc20.ErrInsufficientAllowance},
		{"deposit over cap", encoding.Hex.EncodePrefixed(core.Keccak256([]byte("AddCapExceeded(uint256)")).Bytes()[:4]) + "000000000000000000000000000000000000000000000000000000000000002a", func(s *TokenizationSpoke, opts *bind.TransactOptions) (core.Transaction, error) {
			return s.Deposit(t.Context(), opts, erc4626.NewDepositRequest(spoke, one, user))
		}, ErrAddCapExceeded},
		{"vault mint over cap", encoding.Hex.EncodePrefixed(core.Keccak256([]byte("AddCapExceeded(uint256)")).Bytes()[:4]) + "000000000000000000000000000000000000000000000000000000000000002a", func(s *TokenizationSpoke, opts *bind.TransactOptions) (core.Transaction, error) {
			return s.Mint(t.Context(), opts, erc4626.NewMintRequest(spoke, one, user))
		}, ErrAddCapExceeded},
		{"withdraw over liquidity", encoding.Hex.EncodePrefixed(core.Keccak256([]byte("InsufficientLiquidity(uint256)")).Bytes()[:4]) + "0000000000000000000000000000000000000000000000000000000000000001", func(s *TokenizationSpoke, opts *bind.TransactOptions) (core.Transaction, error) {
			return s.Withdraw(t.Context(), opts, erc4626.NewWithdrawRequest(spoke, one, user, user))
		}, ErrInsufficientLiquidity},
		{"redeem asset transfer failed", encoding.Hex.EncodePrefixed(core.Keccak256([]byte("SafeERC20FailedOperation(address)")).Bytes()[:4]) + "000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52", func(s *TokenizationSpoke, opts *bind.TransactOptions) (core.Transaction, error) {
			return s.Redeem(t.Context(), opts, erc4626.NewRedeemRequest(spoke, one, user, user))
		}, erc4626.ErrAssetTransferFailed},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := jsontext.Value(`"` + tc.data + `"`)
			tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
				WithChainID(big.NewInt(43114)).
				WithNonce(7).
				WithGasFeeCap(big.NewInt(30_000_000_000)).
				WithGasTipCap(big.NewInt(1_000_000_000))

			c := mocks.NewClient(t)
			c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
				require.Equal(t, 1, elems.Len())
				require.Equal(t, rpc.MethodETHEstimateGas, elems.GetMethod(0))
				return fmt.Errorf("rpc: %s: %w", rpc.MethodETHEstimateGas, &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: data})
			}).Once()

			signed, err := tc.send(NewTokenizationSpoke(c), bind.NewTransactOptions(key, tmpl))
			require.ErrorIs(t, err, tc.want)
			require.ErrorContains(t, err, "aavev4: ")
			require.Nil(t, signed)
		})
	}
}

func TestTokenizationSpokeMethodsRejectInvalidRequestWithoutRPC(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	spoke := types.MustNewAddressFromHex("0x01D7f7B7CE2123192fECC20bd1caF3e4d9e4C10D")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	s := NewTokenizationSpoke(mocks.NewClient(t))
	ctx := t.Context()
	opts := bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil))
	one := big.NewInt(1)
	sig := []byte{1}

	for name, call := range map[string]func() (any, error){
		"hub":                  func() (any, error) { return s.GetHub(ctx, nil, nil) },
		"assetId":              func() (any, error) { return s.GetAssetID(ctx, nil, NewTokenizationSpokeRequest(nil)) },
		"maxAllowedSpokeCap":   func() (any, error) { return s.GetMaxAllowedSpokeCap(ctx, nil, nil) },
		"permitNonceNamespace": func() (any, error) { return s.GetPermitNonceNamespace(ctx, nil, nil) },
		"permitTypehash":       func() (any, error) { return s.GetPermitTypehash(ctx, nil, nil) },
		"depositTypehash":      func() (any, error) { return s.GetDepositTypehash(ctx, nil, nil) },
		"mintTypehash":         func() (any, error) { return s.GetMintTypehash(ctx, nil, nil) },
		"withdrawTypehash":     func() (any, error) { return s.GetWithdrawTypehash(ctx, nil, nil) },
		"redeemTypehash":       func() (any, error) { return s.GetRedeemTypehash(ctx, nil, nil) },
		"nonces":               func() (any, error) { return s.GetNonces(ctx, nil, NewKeyedNonceRequest(spoke, nil, one)) },
		"callDepositWithSig": func() (any, error) {
			return s.CallDepositWithSig(ctx, nil, NewTokenizedDepositWithSigRequest(spoke, NewTokenizedDepositIntent(user, big.NewInt(0), user, one, one), sig))
		},
		"callMintWithSig": func() (any, error) { return s.CallMintWithSig(ctx, nil, nil) },
		"callWithdrawWithSig": func() (any, error) {
			return s.CallWithdrawWithSig(ctx, nil, NewTokenizedWithdrawWithSigRequest(spoke, nil, sig))
		},
		"callRedeemWithSig": func() (any, error) {
			return s.CallRedeemWithSig(ctx, nil, NewTokenizedRedeemWithSigRequest(nil, nil, sig))
		},
		"callDepositWithPermit": func() (any, error) {
			return s.CallDepositWithPermit(ctx, nil, NewDepositWithPermitRequest(spoke, one, user, one, nil))
		},
		"depositWithSig": func() (any, error) {
			return s.DepositWithSig(ctx, opts, NewTokenizedDepositWithSigRequest(spoke, NewTokenizedDepositIntent(user, one, user, one, one), nil))
		},
		"mintWithSig": func() (any, error) {
			return s.MintWithSig(ctx, opts, NewTokenizedMintWithSigRequest(spoke, NewTokenizedMintIntent(nil, one, user, one, one), sig))
		},
		"withdrawWithSig": func() (any, error) {
			return s.WithdrawWithSig(ctx, opts, NewTokenizedWithdrawWithSigRequest(types.NewAddressFromBytes(nil), NewTokenizedWithdrawIntent(user, one, user, one, one), sig))
		},
		"redeemWithSig": func() (any, error) {
			return s.RedeemWithSig(ctx, opts, NewTokenizedRedeemWithSigRequest(spoke, NewTokenizedRedeemIntent(user, big.NewInt(-1), user, one, one), sig))
		},
		"depositWithPermit": func() (any, error) { return s.DepositWithPermit(ctx, opts, nil) },
		"callDeposit":       func() (any, error) { return s.CallDeposit(ctx, nil, erc4626.NewDepositRequest(spoke, nil, user)) },
		"callMint":          func() (any, error) { return s.CallMint(ctx, nil, nil) },
		"callWithdraw": func() (any, error) {
			return s.CallWithdraw(ctx, nil, erc4626.NewWithdrawRequest(spoke, one, nil, user))
		},
		"callRedeem": func() (any, error) { return s.CallRedeem(ctx, nil, erc4626.NewRedeemRequest(nil, one, user, user)) },
		"deposit": func() (any, error) {
			return s.Deposit(ctx, opts, erc4626.NewDepositRequest(spoke, big.NewInt(-1), user))
		},
		"mint":              func() (any, error) { return s.Mint(ctx, opts, erc4626.NewMintRequest(spoke, one, nil)) },
		"withdraw":          func() (any, error) { return s.Withdraw(ctx, opts, nil) },
		"redeem":            func() (any, error) { return s.Redeem(ctx, opts, erc4626.NewRedeemRequest(spoke, one, user, nil)) },
		"useNonce":          func() (any, error) { return s.UseNonce(ctx, opts, NewUseNonceRequest(spoke, nil)) },
		"usePermitNonce":    func() (any, error) { return s.UsePermitNonce(ctx, opts, NewTokenizationSpokeRequest(nil)) },
		"renounceAllowance": func() (any, error) { return s.RenounceAllowance(ctx, opts, NewRenounceAllowanceRequest(spoke, nil)) },
	} {
		_, err := call()
		require.ErrorIs(t, err, bind.ErrInvalidRequest, name)
		require.ErrorContains(t, err, "aavev4: "+name+": ", name)
	}
}

func TestTokenizationSpokeRejectsValueWithoutRPC(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	spoke := types.MustNewAddressFromHex("0x01D7f7B7CE2123192fECC20bd1caF3e4d9e4C10D")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	ctx := t.Context()
	s := NewTokenizationSpoke(mocks.NewClient(t))
	opts := bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)).WithValue(big.NewInt(1))
	from := bind.NewCallOptions().WithFrom(user).WithValue(big.NewInt(1))
	one := big.NewInt(1)
	sig := []byte{1}
	permit, err := types.NewSignatureFromHex("0x" + strings.Repeat("11", 32) + strings.Repeat("22", 32) + "01")
	require.NoError(t, err)

	for name, send := range map[string]func() (any, error){
		"depositWithSig": func() (any, error) {
			return s.DepositWithSig(ctx, opts, NewTokenizedDepositWithSigRequest(spoke, NewTokenizedDepositIntent(user, one, user, one, one), sig))
		},
		"mintWithSig": func() (any, error) {
			return s.MintWithSig(ctx, opts, NewTokenizedMintWithSigRequest(spoke, NewTokenizedMintIntent(user, one, user, one, one), sig))
		},
		"withdrawWithSig": func() (any, error) {
			return s.WithdrawWithSig(ctx, opts, NewTokenizedWithdrawWithSigRequest(spoke, NewTokenizedWithdrawIntent(user, one, user, one, one), sig))
		},
		"redeemWithSig": func() (any, error) {
			return s.RedeemWithSig(ctx, opts, NewTokenizedRedeemWithSigRequest(spoke, NewTokenizedRedeemIntent(user, one, user, one, one), sig))
		},
		"depositWithPermit": func() (any, error) {
			return s.DepositWithPermit(ctx, opts, NewDepositWithPermitRequest(spoke, one, user, one, permit))
		},
		"useNonce":          func() (any, error) { return s.UseNonce(ctx, opts, NewUseNonceRequest(spoke, one)) },
		"usePermitNonce":    func() (any, error) { return s.UsePermitNonce(ctx, opts, NewTokenizationSpokeRequest(spoke)) },
		"renounceAllowance": func() (any, error) { return s.RenounceAllowance(ctx, opts, NewRenounceAllowanceRequest(spoke, user)) },
		"callDepositWithSig": func() (any, error) {
			return s.CallDepositWithSig(ctx, from, NewTokenizedDepositWithSigRequest(spoke, NewTokenizedDepositIntent(user, one, user, one, one), sig))
		},
		"callMintWithSig": func() (any, error) {
			return s.CallMintWithSig(ctx, from, NewTokenizedMintWithSigRequest(spoke, NewTokenizedMintIntent(user, one, user, one, one), sig))
		},
		"callWithdrawWithSig": func() (any, error) {
			return s.CallWithdrawWithSig(ctx, from, NewTokenizedWithdrawWithSigRequest(spoke, NewTokenizedWithdrawIntent(user, one, user, one, one), sig))
		},
		"callRedeemWithSig": func() (any, error) {
			return s.CallRedeemWithSig(ctx, from, NewTokenizedRedeemWithSigRequest(spoke, NewTokenizedRedeemIntent(user, one, user, one, one), sig))
		},
		"callDepositWithPermit": func() (any, error) {
			return s.CallDepositWithPermit(ctx, from, NewDepositWithPermitRequest(spoke, one, user, one, permit))
		},
		"callDeposit": func() (any, error) { return s.CallDeposit(ctx, from, erc4626.NewDepositRequest(spoke, one, user)) },
		"callMint":    func() (any, error) { return s.CallMint(ctx, from, erc4626.NewMintRequest(spoke, one, user)) },
		"callWithdraw": func() (any, error) {
			return s.CallWithdraw(ctx, from, erc4626.NewWithdrawRequest(spoke, one, user, user))
		},
		"callRedeem": func() (any, error) { return s.CallRedeem(ctx, from, erc4626.NewRedeemRequest(spoke, one, user, user)) },
		"deposit":    func() (any, error) { return s.Deposit(ctx, opts, erc4626.NewDepositRequest(spoke, one, user)) },
		"mint":       func() (any, error) { return s.Mint(ctx, opts, erc4626.NewMintRequest(spoke, one, user)) },
		"withdraw":   func() (any, error) { return s.Withdraw(ctx, opts, erc4626.NewWithdrawRequest(spoke, one, user, user)) },
		"redeem":     func() (any, error) { return s.Redeem(ctx, opts, erc4626.NewRedeemRequest(spoke, one, user, user)) },
	} {
		_, err := send()
		require.ErrorIs(t, err, bind.ErrInvalidRequest, name)
		require.EqualError(t, err, "aavev4: "+name+": invalid request: value 1 sent to a nonpayable function", name)
	}
}

func TestTokenizationSpokeDepositPathsMapTheSameRevert(t *testing.T) {
	spoke := types.MustNewAddressFromHex("0x01D7f7B7CE2123192fECC20bd1caF3e4d9e4C10D")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	from := bind.NewCallOptions().WithFrom(user)
	one := big.NewInt(1)
	permit, err := types.NewSignatureFromHex("0x" + strings.Repeat("11", 32) + strings.Repeat("22", 32) + "01")
	require.NoError(t, err)
	capArgs, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(42))
	require.NoError(t, err)
	sel := errAddCapExceeded.Selector()
	capErr := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"` + encoding.Hex.EncodePrefixed(append(sel[:], capArgs...)) + `"`)}
	dial := errors.New("dial tcp: connection refused")

	for name, call := range map[string]func(s *TokenizationSpoke) (*big.Int, error){
		"callDeposit": func(s *TokenizationSpoke) (*big.Int, error) {
			return s.CallDeposit(t.Context(), from, erc4626.NewDepositRequest(spoke, one, user))
		},
		"callMint": func(s *TokenizationSpoke) (*big.Int, error) {
			return s.CallMint(t.Context(), from, erc4626.NewMintRequest(spoke, one, user))
		},
		"callWithdraw": func(s *TokenizationSpoke) (*big.Int, error) {
			return s.CallWithdraw(t.Context(), from, erc4626.NewWithdrawRequest(spoke, one, user, user))
		},
		"callRedeem": func(s *TokenizationSpoke) (*big.Int, error) {
			return s.CallRedeem(t.Context(), from, erc4626.NewRedeemRequest(spoke, one, user, user))
		},
		"callDepositWithPermit": func(s *TokenizationSpoke) (*big.Int, error) {
			return s.CallDepositWithPermit(t.Context(), from, NewDepositWithPermitRequest(spoke, one, user, one, permit))
		},
	} {
		c := mocks.NewClient(t)
		c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: eth_call: %w", capErr)).Once()
		out, err := call(NewTokenizationSpoke(c))
		require.Nil(t, out, name)
		require.ErrorIs(t, err, ErrAddCapExceeded, name)
		var rpcErr *rpc.ResponseError
		require.ErrorAs(t, err, &rpcErr, name)
		require.ErrorContains(t, err, "aavev4: "+name+": ", name)

		c = mocks.NewClient(t)
		c.EXPECT().Call(mock.Anything, mock.Anything).Return(dial).Once()
		out, err = call(NewTokenizationSpoke(c))
		require.Nil(t, out, name)
		require.ErrorIs(t, err, dial, name)
		require.False(t, errors.Is(err, ErrUnknown), name)
		require.False(t, errors.Is(err, erc4626.ErrUnknown), name)
	}
}

func TestTokenizationSpokeCallsRequireFromWithoutRPC(t *testing.T) {
	spoke := types.MustNewAddressFromHex("0x01D7f7B7CE2123192fECC20bd1caF3e4d9e4C10D")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	one := big.NewInt(1)
	permit, err := types.NewSignatureFromHex("0x" + strings.Repeat("11", 32) + strings.Repeat("22", 32) + "01")
	require.NoError(t, err)
	s := NewTokenizationSpoke(mocks.NewClient(t))
	ctx := t.Context()

	for _, opts := range []*bind.CallOptions{nil, bind.NewCallOptions(), bind.NewCallOptions().WithFrom(types.NewAddressFromBytes(nil)), bind.NewCallOptions().WithBlock("0x1")} {
		for name, call := range map[string]func() (*big.Int, error){
			"callDeposit": func() (*big.Int, error) { return s.CallDeposit(ctx, opts, erc4626.NewDepositRequest(spoke, one, user)) },
			"callMint":    func() (*big.Int, error) { return s.CallMint(ctx, opts, erc4626.NewMintRequest(spoke, one, user)) },
			"callWithdraw": func() (*big.Int, error) {
				return s.CallWithdraw(ctx, opts, erc4626.NewWithdrawRequest(spoke, one, user, user))
			},
			"callRedeem": func() (*big.Int, error) {
				return s.CallRedeem(ctx, opts, erc4626.NewRedeemRequest(spoke, one, user, user))
			},
			"callDepositWithPermit": func() (*big.Int, error) {
				return s.CallDepositWithPermit(ctx, opts, NewDepositWithPermitRequest(spoke, one, user, one, permit))
			},
		} {
			out, err := call()
			require.Nil(t, out, name)
			require.ErrorIs(t, err, bind.ErrInvalidRequest, name)
			require.EqualError(t, err, "aavev4: "+name+": invalid request: opts.From is unset, and the TokenizationSpoke would simulate for the zero address", name)
		}
	}
}

func TestTokenizationSpokeInterfacesReachTheV4Checks(t *testing.T) {
	spoke := types.MustNewAddressFromHex("0x01D7f7B7CE2123192fECC20bd1caF3e4d9e4C10D")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	one := big.NewInt(1)
	ctx := t.Context()
	s := NewTokenizationSpoke(mocks.NewClient(t))

	for name, vault := range map[string]erc4626.IERC4626{"spoke": s, "ITokenizationSpoke": ITokenizationSpoke(s)} {
		for method, call := range map[string]func() (*big.Int, error){
			"callDeposit": func() (*big.Int, error) {
				return vault.CallDeposit(ctx, nil, erc4626.NewDepositRequest(spoke, one, user))
			},
			"callMint": func() (*big.Int, error) { return vault.CallMint(ctx, nil, erc4626.NewMintRequest(spoke, one, user)) },
			"callWithdraw": func() (*big.Int, error) {
				return vault.CallWithdraw(ctx, nil, erc4626.NewWithdrawRequest(spoke, one, user, user))
			},
			"callRedeem": func() (*big.Int, error) {
				return vault.CallRedeem(ctx, nil, erc4626.NewRedeemRequest(spoke, one, user, user))
			},
		} {
			_, err := call()
			require.EqualError(t, err, "aavev4: "+method+": invalid request: opts.From is unset, and the TokenizationSpoke would simulate for the zero address", name)
		}
		for method, call := range map[string]func() (core.Transaction, error){
			"deposit": func() (core.Transaction, error) {
				return vault.Deposit(ctx, nil, erc4626.NewDepositRequest(spoke, one, user))
			},
			"mint": func() (core.Transaction, error) {
				return vault.Mint(ctx, nil, erc4626.NewMintRequest(spoke, one, user))
			},
			"withdraw": func() (core.Transaction, error) {
				return vault.Withdraw(ctx, nil, erc4626.NewWithdrawRequest(spoke, one, user, user))
			},
			"redeem": func() (core.Transaction, error) {
				return vault.Redeem(ctx, nil, erc4626.NewRedeemRequest(spoke, one, user, user))
			},
		} {
			_, err := call()
			require.ErrorContains(t, err, "aavev4: "+method+": ", name)
		}
	}

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(errors.New("dial tcp: connection refused")).Once()
	_, err := NewTokenizationSpoke(c).ERC4626.CallDeposit(ctx, nil, erc4626.NewDepositRequest(spoke, one, user))
	require.ErrorContains(t, err, "erc4626: callDeposit: ")
}
