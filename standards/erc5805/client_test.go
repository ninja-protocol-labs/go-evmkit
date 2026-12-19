package erc5805

import (
	"context"
	"encoding/json/jsontext"
	"math/big"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc6372"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestReadsSendCallAndDecode(t *testing.T) {
	token := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	account := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	delegatee := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")
	opts := bind.NewCallOptions().WithFrom(account).WithBlock("0x1b4")
	word := "0x000000000000000000000000000000000000000000000000000000000000002a"
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	sig, err := NewDelegation(delegatee, big.NewInt(0), big.NewInt(1800000000)).Sign(eip712.NewDomain("evmkit votes", DefaultVersion, big.NewInt(1), token, nil), key)
	require.NoError(t, err)

	getVotes, err := EncodeGetVotes(account)
	require.NoError(t, err)
	getPastVotes, err := EncodeGetPastVotes(account, big.NewInt(0x1b3))
	require.NoError(t, err)
	getPastTotalSupply, err := EncodeGetPastTotalSupply(big.NewInt(0x1b3))
	require.NoError(t, err)
	delegates, err := EncodeDelegates(account)
	require.NoError(t, err)
	nonces, err := EncodeNonces(account)
	require.NoError(t, err)
	delegate, err := EncodeDelegate(delegatee)
	require.NoError(t, err)
	delegateBySig, err := EncodeDelegateBySig(delegatee, big.NewInt(0), big.NewInt(1800000000), sig)
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		calldata []byte
		result   string
		call     func(e *ERC5805) (string, error)
		want     string
	}{
		{"getVotes", getVotes, word, func(e *ERC5805) (string, error) {
			out, err := e.GetVotes(t.Context(), opts, NewGetVotesRequest(token, account))
			if err != nil {
				return "", err
			}
			return out.String(), nil
		}, "42"},
		{"getPastVotes", getPastVotes, word, func(e *ERC5805) (string, error) {
			out, err := e.GetPastVotes(t.Context(), opts, NewGetPastVotesRequest(token, account, big.NewInt(0x1b3)))
			if err != nil {
				return "", err
			}
			return out.String(), nil
		}, "42"},
		{"getPastTotalSupply", getPastTotalSupply, word, func(e *ERC5805) (string, error) {
			out, err := e.GetPastTotalSupply(t.Context(), opts, NewGetPastTotalSupplyRequest(token, big.NewInt(0x1b3)))
			if err != nil {
				return "", err
			}
			return out.String(), nil
		}, "42"},
		{"delegates", delegates, "0x0000000000000000000000003333333333333333333333333333333333333333", func(e *ERC5805) (string, error) {
			out, err := e.Delegates(t.Context(), opts, NewDelegatesRequest(token, account))
			if err != nil {
				return "", err
			}
			return out.String(), nil
		}, delegatee.String()},
		{"nonces", nonces, word, func(e *ERC5805) (string, error) {
			out, err := e.Nonces(t.Context(), opts, NewNoncesRequest(token, account))
			if err != nil {
				return "", err
			}
			return out.String(), nil
		}, "42"},
		{"callDelegate", delegate, "0x", func(e *ERC5805) (string, error) {
			return "ok", e.CallDelegate(t.Context(), opts, NewDelegateRequest(token, delegatee))
		}, "ok"},
		{"callDelegateBySig", delegateBySig, "0x", func(e *ERC5805) (string, error) {
			return "ok", e.CallDelegateBySig(t.Context(), opts, NewDelegateBySigRequest(token, delegatee, big.NewInt(0), big.NewInt(1800000000), sig))
		}, "ok"},
		{"clock promoted", erc6372.EncodeClock(), "0x00000000000000000000000000000000000000000000000000000000000001b4", func(e *ERC5805) (string, error) {
			out, err := e.Clock(t.Context(), opts, erc6372.NewClockRequest(token))
			if err != nil {
				return "", err
			}
			return big.NewInt(int64(out)).String(), nil
		}, "436"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				require.Equal(t, rpc.MethodETHCall, e.Method)
				params := e.Params.([]any)
				call := params[0].(*rpc.CallArgs)
				require.Equal(t, token.String(), call.To)
				require.Equal(t, account.String(), call.From)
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
	token := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	delegatee := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")
	sig, err := NewDelegation(delegatee, big.NewInt(3), big.NewInt(1800000000)).Sign(eip712.NewDomain("evmkit votes", DefaultVersion, big.NewInt(1), token, nil), key)
	require.NoError(t, err)

	delegate, err := EncodeDelegate(delegatee)
	require.NoError(t, err)
	delegateBySig, err := EncodeDelegateBySig(delegatee, big.NewInt(3), big.NewInt(1800000000), sig)
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		calldata []byte
		send     func(e *ERC5805, opts *bind.TransactOptions) (core.Transaction, error)
	}{
		{"delegate", delegate, func(e *ERC5805, opts *bind.TransactOptions) (core.Transaction, error) {
			return e.Delegate(t.Context(), opts, NewDelegateRequest(token, delegatee))
		}},
		{"delegateBySig", delegateBySig, func(e *ERC5805, opts *bind.TransactOptions) (core.Transaction, error) {
			return e.DelegateBySig(t.Context(), opts, NewDelegateBySigRequest(token, delegatee, big.NewInt(3), big.NewInt(1800000000), sig))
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
			require.True(t, dyn.To.Equal(token))
			require.Equal(t, tc.calldata, dyn.Data)
			from, err := decoded.Sender()
			require.NoError(t, err)
			require.True(t, from.Equal(sender))
		})
	}
}

func TestCallsMapReverts(t *testing.T) {
	token := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	account := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	word := "000000000000000000000000000000000000000000000000000000000000002a"
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	sig, err := NewDelegation(account, big.NewInt(0), big.NewInt(1)).Sign(eip712.NewDomain("evmkit votes", DefaultVersion, big.NewInt(1), token, nil), key)
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xecd3f81e` + word + word + `"`)}).Once()
	votes, err := NewERC5805Reader(c).GetPastVotes(t.Context(), nil, NewGetPastVotesRequest(token, account, big.NewInt(42)))
	require.ErrorIs(t, err, ErrFutureLookup)
	require.ErrorContains(t, err, "erc5805: getPastVotes: ")
	require.Nil(t, votes)

	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xecd3f81e` + word + word + `"`)}).Once()
	supply, err := NewERC5805Reader(c).GetPastTotalSupply(t.Context(), nil, NewGetPastTotalSupplyRequest(token, big.NewInt(42)))
	require.ErrorIs(t, err, ErrFutureLookup)
	require.Nil(t, supply)

	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x4683af0e` + word + `"`)}).Once()
	err = NewERC5805Reader(c).CallDelegateBySig(t.Context(), nil, NewDelegateBySigRequest(token, account, big.NewInt(0), big.NewInt(1), sig))
	require.ErrorIs(t, err, ErrExpiredSignature)
	require.ErrorContains(t, err, "erc5805: callDelegateBySig: ")

	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x6ff07140"`)}).Once()
	mode, err := New(c).ClockMode(t.Context(), nil, erc6372.NewClockModeRequest(token))
	require.ErrorIs(t, err, erc6372.ErrInconsistentClock, "the promoted ClockMode maps through erc6372")
	require.Empty(t, mode)

	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xdeadbeef"`)}).Once()
	err = NewERC5805Reader(c).CallDelegate(t.Context(), nil, NewDelegateRequest(token, account))
	require.ErrorIs(t, err, ErrUnknown)
	require.ErrorContains(t, err, "erc5805: callDelegate: ")
}

func TestReadsAndWritesRejectInvalidRequest(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	token := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	account := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	e := New(mocks.NewClient(t))

	votes, err := e.GetVotes(t.Context(), nil, NewGetVotesRequest(token, nil))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.Nil(t, votes)

	past, err := e.GetPastVotes(t.Context(), nil, NewGetPastVotesRequest(token, account, big.NewInt(-1)))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.Nil(t, past)

	supply, err := e.GetPastTotalSupply(t.Context(), nil, nil)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.Nil(t, supply)

	delegate, err := e.Delegates(t.Context(), nil, NewDelegatesRequest(nil, account))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.Nil(t, delegate)

	nonce, err := e.Nonces(t.Context(), nil, NewNoncesRequest(token, nil))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.Nil(t, nonce)

	require.ErrorIs(t, e.CallDelegate(t.Context(), nil, NewDelegateRequest(token, nil)), bind.ErrInvalidRequest)
	require.ErrorIs(t, e.CallDelegateBySig(t.Context(), nil, NewDelegateBySigRequest(token, account, big.NewInt(0), big.NewInt(1), nil)), bind.ErrInvalidRequest)

	signed, err := e.Delegate(t.Context(), bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewDelegateRequest(nil, account))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.Nil(t, signed)

	signed, err = e.DelegateBySig(t.Context(), bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewDelegateBySigRequest(token, account, nil, big.NewInt(1), nil))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.Nil(t, signed)
}

func TestReadsRejectMalformedResult(t *testing.T) {
	token := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	account := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")

	for _, result := range []string{"0x", "0x01", "0xzz"} {
		t.Run(result, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				*e.Result.(*string) = result
				return nil
			}).Times(3)
			e := New(c)

			votes, err := e.GetVotes(t.Context(), nil, NewGetVotesRequest(token, account))
			require.ErrorContains(t, err, "erc5805: getVotes: ")
			require.Nil(t, votes)

			delegate, err := e.Delegates(t.Context(), nil, NewDelegatesRequest(token, account))
			require.ErrorContains(t, err, "erc5805: delegates: ")
			require.Nil(t, delegate)

			clock, err := e.Clock(t.Context(), nil, erc6372.NewClockRequest(token))
			require.ErrorContains(t, err, "erc6372: clock: ")
			require.Zero(t, clock)
		})
	}
}
